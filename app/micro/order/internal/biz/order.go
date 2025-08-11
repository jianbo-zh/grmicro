package biz

import (
	"context"
	"fmt"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carauthV1 "grmicro/pkg/pb/micro/carauth/v1"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	"grmicro/app/micro/order/internal/repo"
	"time"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/keymutex"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/setime"
	"grmicro/pkg/libs/wxutil"

	"github.com/go-kratos/kratos/v2/log"
)

// OrderBiz 订单相关业务
type OrderBiz struct {
	repo        repo.IOrderRepo
	log         *log.Helper
	orderMutex  *keymutex.KeyMutex
	flightMutex *keymutex.KeyMutex
	appConf     *configV1.App

	payConf *wxutil.PayConf
	grpcc   grpcc.IClient
}

func NewOrderBiz(appConf *configV1.App, repo repo.IOrderRepo, grpcc grpcc.IClient, logger log.Logger) *OrderBiz {
	return &OrderBiz{
		repo:        repo,
		log:         log.NewHelper(logger),
		orderMutex:  keymutex.NewKeyMutex(),
		flightMutex: keymutex.NewKeyMutex(),
		appConf:     appConf,
		payConf: &wxutil.PayConf{
			MchId:                      appConf.Wxpay.MchId,
			MchCertificateSerialNumber: appConf.Wxpay.MchCertificateSerialNumber,
			MchApiv3Key:                appConf.Wxpay.MchApiv3Key,
			MchPrivateKeyPath:          appConf.Wxpay.MchPrivateKeyPath,
			MchPublicKeyId:             appConf.Wxpay.MchPublicKeyId,
			MchPublicKeyPath:           appConf.Wxpay.MchPublicKeyPath,
			AppId:                      appConf.Wxpay.AppId,
			AppSecret:                  appConf.Wxpay.AppSecret,
			NotifyUrl:                  appConf.Wxpay.NotifyUrl,
		},
		grpcc: grpcc,
	}
}

// CreateOrder 创建订单
func (biz *OrderBiz) CreateOrder(ctx context.Context, operator *zzzV1.Operator, userId int, carID int) (*ent.Order, error) {

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("repo.Tx error: %w", err)
	}

	defer func() {
		// 检查是否需要事务回滚
		if rr := recover(); rr != nil {
			biz.log.Errorf("recover error: %v", rr)
			repoTx.Rollback()

		} else if err != nil {
			repoTx.Rollback()
		}
	}()

	// 检查用户
	user, err := biz.repo.GetUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetUser error: %w", err)
	}

	// 检查车辆条件: 运营中(状态) + 空闲状态(运营状态)
	car, err := biz.repo.GetCar(ctx, carID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)

	} else if car.State != fieldstate.CarState_OnOperating { // 车辆未运营
		return nil, fmt.Errorf("car not in operation %d", car.State)
	}

	// 检查是否在线
	if reply, err := biz.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
		DeviceId: car.DeviceID,
	}); err != nil {
		return nil, fmt.Errorf("grpc.CommonCheckOnline error: %w", err)

	} else if !reply.IsOnline {
		return nil, errc.ErrCarOffline
	}

	// 电量是否充足
	if reply, err := biz.grpcc.CarMeasureGrpc().CarRemainingPower(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	}); err != nil {
		return nil, fmt.Errorf("biz.CarRemainingPower error: %w", err)

	} else if reply.Soc <= float32(car.PowerThreshold) {
		return nil, errc.ErrCarLowPower
	}

	// ctxg := biz.operatorContext(ctx, user.ID)
	// _, err = biz.grpcc.CarAuthGrpc().ApplyUseRights(ctxg, &carauthV1.ApplyUseRightsRequest{
	// 	ActionSet:        carauthV1.ActionSet_USER_RENTAL,
	// 	PrnCallback:      carauthV1.PRNCallback_None,
	// 	PrnCallbackParam: []byte{},
	// 	DeviceId:         car.DeviceID,
	// 	Dryrun:           true, // 只测试申请使用权，不实际占用车辆
	// })
	// if err != nil {
	// 	return nil, fmt.Errorf("grpc.ApplyUseRights error: %w", err)
	// }

	// 检查车辆当前使用状态
	switch car.UseState {
	case fieldstate.CarUseState_Idle:
		// 检查车辆：运营锁车态(运行状态)
		if reply, err := biz.grpcc.CarMeasureGrpc().CarDrivingState(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		}); err != nil {
			return nil, fmt.Errorf("carProxy.CarState error: %w", err)

		} else if reply.VehicleState != int32(fieldstate.DrivingState_Operation_Lock) {
			return nil, fmt.Errorf("car driving state is not locked")
		}

	case fieldstate.CarUseState_Dispatching:
		// 检查调度是否可以揽客
		if reply, err := biz.grpcc.CarDispatchGrpc().GetLastScheTask(ctx, &cardispatchV1.GetLastScheTaskRequest{
			CarId: int32(car.ID),
		}); err != nil {
			return nil, fmt.Errorf("grpc.GetLastScheTask error: %w", err)

		} else if reply.ScheMode != cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers {
			return nil, fmt.Errorf("car is dispatching %d", car.UseState)
		}

		// 暂停调度任务1分30秒
		_, err = biz.grpcc.CarDispatchGrpc().CancelScheTask(ctx, &cardispatchV1.CancelScheTaskRequest{
			CarId: int32(car.ID),
			// PauseDuration: int64(time.Minute + time.Second*30), // 暂停30分钟
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.CancelScheTask error: %w", err)
		}

	default:
		return nil, fmt.Errorf("car not in idle state %d", car.UseState)
	}

	model, err := biz.repo.GetModel(ctx, car.ModelID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetModel error: %w", err)
	}

	scenicArea, err := biz.repo.GetScenicArea(ctx, car.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
	}

	chargestrategy, err := biz.repo.GetChargeStrategy(ctx, car.ScenicAreaID, car.ModelID, fieldtype.BillingStrategyMode_Time)
	if err != nil {
		return nil, fmt.Errorf("repo.GetChargeStrategy error: %w", err)
	}

	orderState := fieldstate.OrderState_PendingDeposit
	depositState := fieldstate.DepositState_Pending
	if chargestrategy.DepositAmount == 0 {
		// 临时处理
		// orderState = fieldstate.OrderState_PendingUseCar
		orderState = fieldstate.OrderState_UsingCar
		depositState = fieldstate.DepositState_No
	}

	isTestOrder := false
	if user.UserCls == int(fieldtype.UserCls_Tester) || chargestrategy.DepositAmount <= int(biz.appConf.OrderTestAmount) {
		isTestOrder = true
	}

	// 创建订单
	order, err := repoTx.CreateOrder(ctx, &ent.Order{
		Type:            fieldtype.OrderType_Rental,
		OrderNo:         util.GenIdNo(typec.IDNo_Order),
		WxTxID:          "",
		MchID:           scenicArea.MchID,
		ScenicAreaID:    scenicArea.ID,
		ScenicAreaName:  scenicArea.Name,
		UserID:          user.ID,
		OpenID:          user.OpenID,
		Nickname:        user.Nickname,
		Phone:           user.Phone,
		CarID:           car.ID,
		DeviceID:        car.DeviceID,
		CarName:         car.CarName,
		CarLicensePlate: car.LicensePlate,
		ModelID:         model.ID,
		ModelName:       model.ModelName,
		UseMileageMeter: 0,
		UseTimeSecond:   0,
		DepositAmount:   chargestrategy.DepositAmount,
		OrderAmount:     0,
		OrderState:      orderState,
		DepositState:    depositState,
		EmergencyState:  fieldstate.EmergencyState_No,
		IsCancel:        false,
		IsProfitSharing: false,
		IsTestOrder:     isTestOrder,
		Remark:          "",
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrder error: %w", err)
	}

	// 创建订单计费扩展
	billing, err := repoTx.CreateOrderBilling(ctx, &ent.OrderBilling{
		OrderID:          order.ID,
		StartTimePrice:   chargestrategy.StartTimePrice,
		StartTimeUnit:    chargestrategy.StartTimeUnit,
		NormalTimePrice:  chargestrategy.NormalTimePrice,
		NormalTimeUnit:   chargestrategy.NormalTimeUnit,
		CappedAmount:     chargestrategy.CappedAmount,
		CumulativeSecond: 0,
		CumulativeMeter:  0,
		State:            int(fieldstate.OrderBillingState_Init),
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrderBilling error: %w", err)
	}

	switch orderState {
	case fieldstate.OrderState_PendingDeposit:
		// 超时支付押金任务检查(延迟3秒过期时间)
		taskTime := time.Now().Add(typec.TaskTimeout_OrderAbortCheck + 3*time.Second)
		if err = repoTx.AddOrderTimeoutAbortCheckTask(ctx, taskTime, order.ID); err != nil {
			return nil, fmt.Errorf("repo.AddOrderTimeoutAbortCheckTask: %w", err)
		}

		// 更新车辆状态为：预约中
		if _, err = repoTx.UpdateCarBooking(ctx, car.ID, order.ID); err != nil {
			return nil, fmt.Errorf("repo.UpdateCarBooking error: %w", err)
		}

		// 临时处理
		// } else if orderState == fieldstate.OrderState_PendingUseCar {
	case fieldstate.OrderState_UsingCar:
		// 订单开始计费
		_, err = repoTx.UpdateOrderBillingStart(ctx, billing.ID)
		if err != nil {
			return nil, fmt.Errorf("repo.UpdateOrderBillingStart error: %w", err)
		}

		// 更新车辆状态为：租用中
		if _, err = repoTx.UpdateCarUsing(ctx, car.ID, order.ID); err != nil {
			return nil, fmt.Errorf("repo.UpdateCarBooking error: %w", err)
		}
	}

	_, closeTime := setime.GetSETimeCurrentDay()
	if err = repoTx.AddOrderExpiredCloseCheckTask(ctx, closeTime, order.ID); err != nil {
		return nil, fmt.Errorf("repo.AddOrderExpiredCloseCheckTask error: %w", err)
	}

	// 增加车辆订单数量
	if err = repoTx.IncrCarBindOrderCount(ctx, car.ID, 1); err != nil {
		return nil, fmt.Errorf("repo.IncrCarOrderCount error: %w", err)
	}

	// 提交事务
	if err = repoTx.Commit(); err != nil {
		return nil, fmt.Errorf("repoTx.Commit error: %w", err)
	}

	return order, nil
}

// CancelPayDeposit 取消支付押金
func (biz *OrderBiz) CancelPayment(ctx context.Context, operator *zzzV1.Operator, orderID int) error {
	if operator.Role != zzzV1.Operator_ROLE_USER {
		return errc.NewError(errc.CodeUserNoAuth, "operator is not user")
	}

	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	if order.UserID != int(operator.UserId) {
		return fmt.Errorf("user is not the order owner")

	} else if order.OrderState != fieldstate.OrderState_PendingDeposit {
		return fmt.Errorf("order state is not pending deposit")
	}

	switch order.Type {
	case fieldtype.OrderType_Rental:
		return biz.cancelRentalPayment(ctx, operator, order)

	case fieldtype.OrderBillingType_Flight:
		return biz.cancelFlightPayment(ctx, operator, order)
	default:
		return fmt.Errorf("unsupport order type")
	}

}

// GetUserOngoingOrder 查找用户进行的订单
func (biz *OrderBiz) GetUserOngoingOrder(ctx context.Context, userID int) (*ent.Order, error) {
	order, err := biz.repo.GetUserOngoingOrder(ctx, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("repo.GetUserOngoingOrder error: %w", err)
	}

	return order, nil
}

// GetOrder 查找订单
func (biz *OrderBiz) GetOrder(ctx context.Context, orderId int) (*ent.Order, error) {
	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrder error: %w", err)
	}
	return order, nil
}

// GetGoingOrder 查找订单
func (biz *OrderBiz) GetGoingOrder(ctx context.Context, userId int) (*ent.Order, error) {
	order, err := biz.repo.GetUserOngoingOrder(ctx, userId)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("repo.GetUserOngoingOrder error: %w", err)
	}
	return order, nil
}

// GetGoingOrder 查找订单
func (biz *OrderBiz) GetOrderList(ctx context.Context, req *repo.GetOrderList) (int, []*ent.Order, error) {
	return biz.repo.GetOrderList(ctx, req)
}

// GetOrder 获取订单信息
func (biz *OrderBiz) GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error) {
	return biz.repo.GetOrderByOrderNo(ctx, orderNo)
}

// GetOrder 查找订单
func (biz *OrderBiz) GetOrderRefundByOrderID(ctx context.Context, orderID int) (*ent.OrderRefund, error) {
	return biz.repo.GetOrderRefundByOrderID(ctx, orderID)
}

// GetOrderBillingByOrderID 订单计费
func (biz *OrderBiz) GetOrderBillingByOrderID(ctx context.Context, orderID int) (*ent.OrderBilling, error) {
	return biz.repo.GetOrderBillingByOrderID(ctx, orderID)
}

// WxPrepayDeposit 微信prepay押金
func (biz *OrderBiz) PrepayOrder(ctx context.Context, operator *zzzV1.Operator, orderID int) (*carorderV1.PayParam, error) {
	if operator.Role != zzzV1.Operator_ROLE_USER {
		return nil, errc.NewError(errc.CodeUserNoAuth, "operator is not user")
	}

	order, err := biz.repo.GetOrder(ctx, int(orderID))
	if err != nil {
		return nil, fmt.Errorf("biz.GetOrder error: %w", err)
	}

	if order.UserID != int(operator.UserId) {
		return nil, fmt.Errorf("user is not order owner")

	} else if order.OrderState != fieldstate.OrderState_PendingDeposit {
		return nil, fmt.Errorf("order state is not pending pay deposit")

	} else if order.DepositAmount <= 0 {
		return nil, fmt.Errorf("deposit amount error")
	}

	prepayReply, err := wxutil.Prepay(ctx, biz.payConf, &wxutil.PrepayRequest{
		SubMchid:        order.MchID,
		OrderNo:         order.OrderNo,
		Description:     "租车押金",
		Attach:          "deposit",
		TotalAmount:     int64(order.DepositAmount),
		OpenID:          order.OpenID,
		IsProfitSharing: order.IsProfitSharing,
		TimeExpire:      order.CreateTime.Add(typec.TaskTimeout_OrderAbortCheck), // 支付超时时间
	})
	if err != nil {
		return nil, fmt.Errorf("wxutil.Prepay error: %w", err)
	}

	return &carorderV1.PayParam{
		OrderId:   int32(order.ID),
		OrderNo:   order.OrderNo,
		PrepayId:  *prepayReply.PrepayId,
		Appid:     *prepayReply.Appid,
		TimeStamp: *prepayReply.TimeStamp,
		NonceStr:  *prepayReply.NonceStr,
		Package:   *prepayReply.Package,
		SignType:  *prepayReply.SignType,
		PaySign:   *prepayReply.PaySign,
	}, nil
}

// PaidOrderDeposit 支付订单押金
func (biz *OrderBiz) PaidOrderDeposit(ctx context.Context, req *wxutil.WxPayData) error {

	// 押金接收时间
	depositTime := time.Now()

	order, err := biz.repo.GetOrderByOrderNo(ctx, req.OutTradeNo)
	if err != nil {
		return fmt.Errorf("repo.GetOrderByDepositNo error: %w", err)
	}
	if order.OrderState != fieldstate.OrderState_PendingDeposit {
		return fmt.Errorf("order state error")

	} else if order.DepositAmount != int(req.Amount.Total) {
		return fmt.Errorf("order deposit amount not equal")
	}

	txTime, err := time.Parse(time.RFC3339, req.SuccessTime)
	if err != nil {
		return fmt.Errorf("time.Parse error: %w", err)
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	// 支付押金账单
	_, txerr = repoTx.AddOrderDepostBill(ctx, &repo.AddOrderDepostBill{
		TxID:           req.TransactionId,
		OrderID:        order.ID,
		OrderNo:        order.OrderNo,
		ScenicAreaID:   order.ScenicAreaID,
		ScenicAreaName: order.ScenicAreaName,
		TxAccount:      req.Payer.SpOpenid,
		TxAccountName:  "",
		TxAmount:       req.Amount.Total,
		TxTime:         txTime,
		Remark:         fmt.Sprintf("支付押金，押金单号：%s", order.OrderNo),
	})
	if txerr != nil {
		return fmt.Errorf("repo.AddOrderDepostBill error: %w", err)
	}

	switch order.Type {
	case fieldtype.OrderType_Rental:
		// 获取车辆使用权
		ctxg := biz.operatorContext(ctx, order.UserID)
		_, err := biz.grpcc.CarAuthGrpc().ApplyUseRights(ctxg, &carauthV1.ApplyUseRightsRequest{
			ActionSet:   carauthV1.ActionSet_USER_RENTAL,
			DeviceId:    order.DeviceID,
			PrnCallback: carauthV1.PRNCallback_None,
		})
		if err != nil {
			return fmt.Errorf("grpc.ApplyUseRights error: %w", err)
		}

		// 更新订单已付押金，订单状态为进行中
		_, txerr = repoTx.UpdateOrderDepositPaid(ctx, order.ID, req.TransactionId, depositTime)
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderDepositPaid error: %w", err)
		}

		// 订单开始计费
		billing, err := biz.repo.GetOrderBillingByOrderID(ctx, order.ID)
		if err != nil {
			return fmt.Errorf("repo.GetOrderBilling error: %w", err)
		}
		_, txerr = repoTx.UpdateOrderBillingStart(ctx, billing.ID)
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderBillingStart error: %w", txerr)
		}

		// 更新车辆为租用中
		_, txerr = repoTx.UpdateCarUsing(ctx, order.CarID, order.ID)
		if txerr != nil {
			return fmt.Errorf("repo.UpdateCarBooking error: %w", txerr)
		}

	case fieldtype.OrderType_Flight:
		// 更新订单已付押金，订单状态为待使用
		_, txerr = repoTx.UpdateOrderPendingUseCar(ctx, order.ID, req.TransactionId, depositTime)
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderPendingUseCar error: %w", err)
		}
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

// orderRefunded 订单已退款
func (biz *OrderBiz) OrderRefunded(ctx context.Context, req *wxutil.WxRefundData) error {

	// refund_status, 退款失败了怎么处理？
	if req.RefundStatus != "SUCCESS" {
		return nil
	}

	orderRefund, err := biz.repo.GetOrderRefundByRefundNo(ctx, req.OutRefundNo)
	if err != nil {
		return fmt.Errorf("repo.GetOrderRefundByRefundNo error: %w", err)

	} else if orderRefund.State == fieldstate.OrderRefundState_Refunded {
		return nil

	} else if orderRefund.RefundAmount != int(req.Amount.Refund) {
		return fmt.Errorf("refund amount not equal")
	}

	order, err := biz.repo.GetOrder(ctx, orderRefund.OrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	// 更新退款成功
	_, txerr = repoTx.UpdateOrderRefundSuccess(ctx, orderRefund.ID, req.TransactionID)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateOrderRefundSuccess error: %w", txerr)
	}

	// 更新申诉退款
	if orderRefund.OrderAppealID != nil {
		_, txerr = repoTx.UpdateOrderAppealRefunded(ctx, *orderRefund.OrderAppealID, orderRefund.RefundAmount, time.Now())
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderAppealRefunded error: %w", txerr)
		}
	}

	// 更新订单数据
	switch order.OrderState {
	case fieldstate.OrderState_PendingRefund:
		// 待退款订单，初次退款

		if order.IsCancel {
			// 取消订单
			if _, txerr = repoTx.UpdateOrderRefundedCancel(ctx, order.ID, orderRefund.RefundAmount); txerr != nil {
				return fmt.Errorf("repo.UpdateOrderRefundedCancel error: %w", txerr)
			}

		} else {
			// 正常完成订单
			if _, txerr = repoTx.UpdateOrderRefundedComplete(ctx, order.ID, orderRefund.RefundAmount); txerr != nil {
				return fmt.Errorf("repo.UpdateOrderRefundedComplete error: %w", txerr)
			}
		}

	case fieldstate.OrderState_Completed:
		// 已完成订单，再次退款
		if _, txerr = repoTx.UpdateOrderRefundAmount(ctx, order.ID, orderRefund.RefundAmount); txerr != nil {
			return fmt.Errorf("repo.UpdateOrderRefundAmount error: %w", txerr)
		}
	}

	// 退款账单
	txTime, txerr := time.Parse(time.RFC3339, req.SuccessTime)
	if txerr != nil {
		return fmt.Errorf("time.Parse error: %w", txerr)
	}
	_, txerr = repoTx.AddOrderRefundBill(ctx, &repo.AddOrderRefundBill{
		TxID:           req.TransactionID,
		OrderID:        order.ID,
		OrderNo:        order.OrderNo,
		ScenicAreaID:   order.ScenicAreaID,
		ScenicAreaName: order.ScenicAreaName,
		TxAccount:      req.UserReceivedAccount,
		TxAccountName:  "",
		TxAmount:       req.Amount.Refund,
		TxTime:         txTime,
		Remark:         fmt.Sprintf("退款单号：%v, %s", req.RefundID, orderRefund.Remark),
	})
	if txerr != nil {
		return fmt.Errorf("repo.AddOrderDepostBill error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

func (biz *OrderBiz) CancelOrder(ctx context.Context, operator *zzzV1.Operator, orderId int, reason string) error {
	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}
	switch order.Type {
	case fieldtype.OrderType_Flight:
		return biz.cancelFlightOrder(ctx, operator, order, reason)

	case fieldtype.OrderType_Rental:
		return biz.cancelRentalOrder(ctx, operator, order, reason)

	default:
		return errc.NewError(errc.CodeUnknowErr, "unsupport order type")
	}
}

// StartOrder 开始订单（订单开锁）
func (biz *OrderBiz) StartOrder(ctx context.Context, operator *zzzV1.Operator, orderID int) error {
	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}
	switch order.Type {
	case fieldtype.OrderType_Rental:
		return biz.startRentalOrder(ctx, operator, order)

	case fieldtype.OrderBillingType_Flight:
		return biz.startFlightOrder(ctx, operator, order)

	default:
		return fmt.Errorf("unsupport order type")
	}
}

// FinishOrder 结束订单
func (biz *OrderBiz) FinishOrder(ctx context.Context, operator *zzzV1.Operator, orderId int, remark string) error {
	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	switch order.Type {
	case fieldtype.OrderType_Rental:
		return biz.finishRentalOrder(ctx, operator, order, remark)

	case fieldtype.OrderBillingType_Flight:
		return biz.finishFlightOrder(ctx, operator, order)

	default:
		return fmt.Errorf("unsupport order type")
	}
}

func (biz *OrderBiz) GetOrderBilling(ctx context.Context, orderID int) (*carorderV1.OrderBilling, error) {
	billing, err := biz.repo.GetOrderBillingByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrderBillingByOrderID error: %w", err)
	}
	return &carorderV1.OrderBilling{
		Id:               int32(billing.ID),
		OrderId:          int32(billing.OrderID),
		StartTimePrice:   int32(billing.StartTimePrice),
		StartTimeUnit:    int32(billing.StartTimeUnit),
		NormalTimePrice:  int32(billing.NormalTimePrice),
		NormalTimeUnit:   int32(billing.NormalTimeUnit),
		CappedAmount:     int32(billing.CappedAmount),
		CumulativeSecond: float32(billing.CumulativeSecond),
		CumulativeMeter:  float32(billing.CumulativeMeter),
		State:            int32(billing.State),
		StartTime:        &timestamppb.Timestamp{},
		FinishTime:       &timestamppb.Timestamp{},
		CreateTime:       &timestamppb.Timestamp{},
		UpdateTime:       &timestamppb.Timestamp{},
	}, nil
}

func (biz *OrderBiz) EmitSOSEvent(ctx context.Context, operator *zzzV1.Operator, orderID int) error {

	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	if operator.Role == zzzV1.Operator_ROLE_USER && order.UserID != int(operator.UserId) {
		return fmt.Errorf("operator is not order owner")

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return fmt.Errorf("order state is not using car")
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	_, txerr = biz.repo.UpdateOrderEmergency(ctx, order.ID)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateOrderEmergency error: %w", txerr)
	}

	_, txerr = biz.repo.UpdateCarEmergency(ctx, order.CarID, order.ID)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateCarEmergency error: %w", txerr)
	}

	biz.grpcc.CarControlGrpc().UserSOSLockCar(metadatac.WithOperator(ctx, operator),
		&zzzV1.UserSOSLockCarRequest{
			DeviceId: order.DeviceID,
		})

	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

func (biz *OrderBiz) CancelSOSEvent(ctx context.Context, operator *zzzV1.Operator, orderID int) error {

	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	if order.OrderState != fieldstate.OrderState_UsingCar {
		return fmt.Errorf("order state is not using car")
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	_, txerr = biz.repo.UpdateOrderEmergencyCancel(ctx, order.ID)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateOrderEmergency error: %w", txerr)
	}

	_, txerr = biz.repo.UpdateCarEmergencyCancel(ctx, order.CarID, order.ID)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateCarEmergencyCancel error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

// CheckOrderTimeoutAbort 检查订单超时中止
func (biz *OrderBiz) CheckOrderTimeoutAbort(ctx context.Context, operator *zzzV1.Operator, orderID int) error {

	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	if order.OrderState == fieldstate.OrderState_PendingDeposit {
		// 主动检查订单是否已支付押金
		trans, err := wxutil.QueryPayment(ctx, biz.payConf, &wxutil.QueryPaymentRequest{
			SubMchid:   order.MchID,
			OutTradeNo: order.OrderNo,
		})
		if err != nil {
			// 只做日志记录，不阻塞后续操作
			biz.log.Errorf("wxutil.QueryPayment error: %w", err)

		} else if *trans.TradeState == "SUCCESS" {
			// 支付成功，则更新订单已支付
			err = biz.PaidOrderDeposit(ctx, &wxutil.WxPayData{
				OutTradeNo:     *trans.OutTradeNo,
				SpMchid:        *trans.SpMchid,
				SpAppid:        *trans.SpAppid,
				SubMchid:       *trans.SubMchid,
				SubAppid:       *trans.SubAppid,
				TransactionId:  *trans.TransactionId,
				TradeType:      *trans.TradeType,
				TradeState:     *trans.TradeState,
				TradeStateDesc: *trans.TradeStateDesc,
				BankType:       *trans.BankType,
				Attach:         *trans.Attach,
				SuccessTime:    *trans.SuccessTime,
				Amount: struct {
					Total         int64  "json:\"total,omitempty\""
					PayerTotal    int64  "json:\"payer_total,omitempty\""
					Currency      string "json:\"currency,omitempty\""
					PayerCurrency string "json:\"payer_currency,omitempty\""
				}{
					Total:         *trans.Amount.Total,
					PayerTotal:    *trans.Amount.PayerTotal,
					Currency:      *trans.Amount.Currency,
					PayerCurrency: *trans.Amount.PayerCurrency,
				},
				Payer: struct {
					SpOpenid  string "json:\"sp_openid,omitempty\""
					SubOpenid string "json:\"sub_openid,omitempty\""
				}{
					SpOpenid:  *trans.Payer.SpOpenid,
					SubOpenid: *trans.Payer.SubOpenid,
				},
			})
			if err != nil {
				return fmt.Errorf("biz.paidOrderDeposit error: %w", err)
			}
			return nil
		}

		// 如果未支付成功则取消订单
		// 开启事务
		repoTx, err := biz.repo.Tx(ctx)
		if err != nil {
			return fmt.Errorf("repo.Tx error: %w", err)
		}

		var txerr error
		defer func() {
			// 检查是否需要事务回滚
			if err := recover(); err != nil {
				biz.log.Errorf("recover error: %w", err)
				repoTx.Rollback()

			} else if txerr != nil {
				repoTx.Rollback()
			}
		}()

		// 超时付押金，则中止订单
		if _, txerr = repoTx.UpdateOrderAbort(ctx, orderID, "超时未支付"); txerr != nil {
			return fmt.Errorf("repo.UpdateOrderAbort error: %w", txerr)
		}

		if order.Type == fieldtype.OrderType_Rental && order.CarID > 0 {
			// 更新车辆为空闲
			if _, txerr = repoTx.UpdateCarIdle(ctx, order.CarID, order.ID); txerr != nil {
				return fmt.Errorf("repo.UpdateCarIdle error: %w", txerr)
			}
		}

		// 提交事务
		if txerr = repoTx.Commit(); txerr != nil {
			return fmt.Errorf("repoTx.Commit error: %w", txerr)
		}
	}

	return nil
}

func (biz *OrderBiz) CheckOrderExpiredClose(ctx context.Context, operator *zzzV1.Operator, orderID int) error {
	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.OrderState == fieldstate.OrderState_UsingCar {
		switch order.Type {
		case fieldtype.OrderType_Rental:
			return biz.finishRentalOrder(ctx, operator, order, "订单过期，系统自动关闭")

		case fieldtype.OrderType_Flight:
			return biz.finishFlightOrder(ctx, operator, order)
		}
	}

	return nil
}

// CheckOrderTimeoutCancel 检查订单超时未使用
func (biz *OrderBiz) CheckOrderTimeoutCancel(ctx context.Context, operator *zzzV1.Operator, orderID int) error {
	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.OrderState == fieldstate.OrderState_PendingUseCar {
		return biz.cancelRentalOrder(ctx, operator, order, "超时未使用，订单自动取消")
	}

	return nil
}

// OrderRefund 发起退款
func (biz *OrderBiz) ExecuteOrderRefund(ctx context.Context, operator *zzzV1.Operator, refundID int) error {
	orderRefund, err := biz.repo.GetOrderRefund(ctx, refundID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderRefund error: %w", err)
	}

	order, err := biz.repo.GetOrder(ctx, orderRefund.OrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	var reason string
	if orderRefund.Type == int(fieldtype.OrderRefundType_Settlement) {
		reason = "结算退费"
	} else if orderRefund.Type == int(fieldtype.OrderRefundType_Manual) {
		reason = "运管退费"
	}

	if orderRefund.State == fieldstate.OrderRefundState_Pending {
		_, err = wxutil.Refund(ctx, biz.payConf, &wxutil.RefundRequest{
			SubMchId:      order.MchID,
			TransactionId: order.WxTxID,
			OrderNo:       order.OrderNo,
			RefundNo:      orderRefund.RefundNo,
			Reason:        reason,
			OrderAmount:   int64(order.DepositAmount),
			RefundAmount:  int64(orderRefund.RefundAmount),
		})
		if err != nil {
			return fmt.Errorf("wxutil.Refund error: %w", err)
		}
	}

	return nil
}

// OrderRefundManual 管理员订单退款
func (biz *OrderBiz) LaunchOrderRefund(ctx context.Context, operator *zzzV1.Operator, orderId int, refundAmount int, refundReason string, appealId *int) (err error) {
	biz.orderMutex.Lock(orderId)
	defer biz.orderMutex.Unlock(orderId)

	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return fmt.Errorf("biz.GetOrder error: %w", err)
	}

	// 订单是否结束
	if order.OrderState != fieldstate.OrderState_Completed {
		return errc.NewError(errc.CodeOrderStateError, "Refunds are only available after order is completed")
	}

	// // 当前内可退款
	// dayStart, dayEnd := setime.GetSETimeCurrentDay()
	// if !(order.CreateTime.After(dayStart) && order.CreateTime.Before(dayEnd)) {
	// 	return errc.NewError(errc.CodeOrderStateError, "The refund time has expired")
	// }

	// 不能有进行中的退款
	exists, err := biz.repo.CheckExistsOngoingRefund(ctx, orderId)
	if err != nil {
		return fmt.Errorf("biz.CheckExistsDoingRefund error: %w", err)

	} else if exists {
		return errc.NewError(errc.CodeOrderStateError, "The last refund was not completed, so a new refund cannot be initiated")
	}

	// 退款金额检查
	refundAmountValid := order.DepositAmount - order.RefundedAmount
	if refundAmount > refundAmountValid {
		return errc.NewError(errc.CodeUnknowErr, "The refund amount is insufficient")
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	defer func() {
		// 检查是否需要事务回滚
		if rr := recover(); rr != nil {
			repoTx.Rollback()
			err = fmt.Errorf("panic: %v", rr)

		} else if err != nil {
			repoTx.Rollback()
		}
	}()

	orderRefund, err := repoTx.CreateOrderRefund(ctx, &ent.OrderRefund{
		Type:          int(fieldtype.OrderRefundType_Manual),
		InitiatorID:   int(operator.UserId),
		ScenicAreaID:  order.ScenicAreaID,
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		RefundNo:      util.GenIdNo(typec.IDNo_Refund),
		WxRefundID:    "",
		RefundAmount:  refundAmount,
		State:         fieldstate.OrderRefundState_Pending,
		Remark:        refundReason,
		OrderAppealID: appealId,
	})
	if err != nil {
		return fmt.Errorf("repo.CreateOrderRefund error: %w", err)
	}

	// 发起退费请求
	taskTime := time.Now().Add(typec.TaskTimeout_OrderRefund)
	if err = repoTx.AddOrderRefundTask(ctx, taskTime, orderRefund.ID); err != nil {
		return fmt.Errorf("taskCreator.AddOrderRefundTask error: %w", err)
	}

	// 提交事务
	if err = repoTx.Commit(); err != nil {
		return fmt.Errorf("repoTx.Commit error: %w", err)
	}

	return nil
}

// GetRefundList 获取退款列表
func (biz *OrderBiz) GetOrderRefunds(ctx context.Context, orderId int) ([]*ent.OrderRefund, error) {
	return biz.repo.GetOrderRefundList(ctx, orderId)
}

// ReviewOrder 评价订单
func (biz *OrderBiz) CommentOrder(ctx context.Context, operator *zzzV1.Operator, orderId int, score int, comment string) error {
	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.OrderState != fieldstate.OrderState_PendingRefund && order.OrderState != fieldstate.OrderState_Completed && order.OrderState != fieldstate.OrderState_Cancelled {
		return fmt.Errorf("order state is not completed")

	} else if order.UserID != int(operator.UserId) {
		return fmt.Errorf("order not match")
	}

	return biz.repo.CommentOrder(ctx, int(operator.UserId), orderId, score, comment)
}

// finishRentalOrder 结束订单
func (biz *OrderBiz) finishRentalOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order, remark string) error {

	if operator.Role == zzzV1.Operator_ROLE_USER && order.UserID != int(operator.UserId) {
		return fmt.Errorf("order not match")
	}

	if order.OrderState == fieldstate.OrderState_PendingRefund ||
		order.OrderState == fieldstate.OrderState_Completed ||
		order.OrderState == fieldstate.OrderState_Cancelled {
		return nil
	}

	if order.OrderState != fieldstate.OrderState_UsingCar {
		return fmt.Errorf("order state error")

	} else if order.EmergencyState == fieldstate.EmergencyState_Yes {
		return fmt.Errorf("order is emergency state")
	}

	car, err := biz.repo.GetCar(ctx, order.CarID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)

	} else if car.UseOrderID != order.ID {
		return fmt.Errorf("car use order not equal")

	} else if car.UseState != fieldstate.CarUseState_Using {
		if car.UseState == fieldstate.CarUseState_Dispatching {
			return errc.NewError(errc.CodeCarIsDispatching, "car is dispatching")
		}
		return fmt.Errorf("car state error")
	}

	// 先计算费用再确定是完成订单还是取消订单
	billing, err := biz.repo.GetOrderBillingByOrderID(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repoTx.GetOrderBillingByOrderID error: %w", err)
	}
	orderBilling, err := biz.CalcOrderAmount(billing)
	if err != nil {
		return fmt.Errorf("biz.calcOrderAmount error: %w", err)
	}

	// 计算订单金额，5分钟内免费
	orderAmount := orderBilling.OrderAmount
	if orderBilling.TimeSecond <= int(biz.appConf.OrderFreeAmountSec) {
		orderAmount = 0
	}

	if orderAmount == 0 {
		return biz.cancelRentalOrder(ctx, operator, order, fmt.Sprintf("%d分钟内用车，免费取消订单", biz.appConf.OrderFreeAmountSec/60))
	}

	carctlCli, err := biz.grpcc.CarControlClient(ctx)
	if err != nil {
		return fmt.Errorf("grpcc.CarControlClient error: %w", err)
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	// 检查是否能还车
	switch operator.Role {
	case zzzV1.Operator_ROLE_ADMIN:
		reply, err := biz.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("grpc.CommonCheckOnline error: %w", err)
		}

		if reply.IsOnline {
			_, txerr = carctlCli.AdminReturnCar(ctx, &zzzV1.AdminReturnCarRequest{
				DeviceId: car.DeviceID,
			})
			if txerr != nil {
				return fmt.Errorf("carProxy.AdminReturnCar error: %w", txerr)
			}
		}

	case zzzV1.Operator_ROLE_DEVOPS:
		reply, err := biz.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("grpc.CommonCheckOnline error: %w", err)
		}

		if reply.IsOnline {
			_, txerr = carctlCli.DevopsReturnCar(ctx, &zzzV1.DevopsReturnCarRequest{
				DeviceId: car.DeviceID,
			})
			if txerr != nil {
				return fmt.Errorf("carProxy.DevopsReturnCar error: %w", txerr)
			}
		}

	case zzzV1.Operator_ROLE_USER:
		_, txerr = carctlCli.UserReturnCar(ctx, &zzzV1.UserReturnCarRequest{
			DeviceId: car.DeviceID,
		})
		if txerr != nil {
			return fmt.Errorf("carProxy.UserReturnCar error: %w", txerr)
		}

	case zzzV1.Operator_ROLE_TASK_SYSTEM:
		reply, err := biz.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("grpc.CommonCheckOnline error: %w", err)
		}

		if reply.IsOnline {
			_, err = carctlCli.TaskSystemReturnCar(ctx, &zzzV1.TaskSystemReturnCarRequest{
				DeviceId: car.DeviceID,
			})
			if err != nil {
				// 失败了不退出，只记录日志
				biz.log.Errorf("carProxy.TaskSystemReturnCar error: %v", err)
			}
		}

	default:
		return fmt.Errorf("unknown role")
	}

	// 更新订单计费结束
	_, err = repoTx.UpdateOrderBillingEnd(ctx, billing.ID, orderBilling.TimeSecond)
	if err != nil {
		return fmt.Errorf("repo.UpdateOrderBillingEnd error: %w", err)
	}

	refundAmount := order.DepositAmount - orderAmount
	switch {
	case refundAmount < 0:
		txerr = fmt.Errorf("refund amount lt 0, exception branch")
		return txerr

	case refundAmount > 0:
		// 结束订单，并退款
		order, txerr = repoTx.UpdateOrderPendingRefund(ctx, &repo.UpdateOrderPendingRefund{
			OrderID:         order.ID,
			UserID:          order.UserID,
			OrderAmount:     orderAmount,
			UseTimeSecond:   orderBilling.TimeSecond,
			UseMileageMeter: orderBilling.MileageMeter,
			Remark:          remark,
		})
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderPendingRefund error: %w", txerr)
		}

		orderRefund, txerr := repoTx.CreateOrderRefund(ctx, &ent.OrderRefund{
			Type:         int(fieldtype.OrderRefundType_Settlement),
			InitiatorID:  0,
			ScenicAreaID: order.ScenicAreaID,
			OrderID:      order.ID,
			OrderNo:      order.OrderNo,
			RefundNo:     util.GenIdNo(typec.IDNo_Refund),
			WxRefundID:   "",
			RefundAmount: refundAmount,
			State:        fieldstate.OrderRefundState_Pending,
			Remark:       "结算退费",
		})
		if txerr != nil {
			return fmt.Errorf("repo.CreateOrderRefund error: %w", err)
		}

		// 发起退费请求
		taskTime := time.Now().Add(typec.TaskTimeout_OrderRefund)
		if txerr = repoTx.AddOrderRefundTask(ctx, taskTime, orderRefund.ID); txerr != nil {
			return fmt.Errorf("taskCreator.AddOrderRefundTask error: %w", txerr)
		}

	case refundAmount == 0:
		// 结束订单，无支付无退款
		order, txerr = repoTx.UpdateOrderComplete(ctx, &repo.UpdateOrderComplete{
			OrderID:         order.ID,
			UserID:          order.UserID,
			OrderAmount:     orderAmount,
			UseTimeSecond:   orderBilling.TimeSecond,
			UseMileageMeter: orderBilling.MileageMeter,
			Remark:          remark,
		})
		if txerr != nil {
			return fmt.Errorf("repo.UpdateOrderComplete error: %w", txerr)
		}
	}

	// 添加分润任务
	if order.IsProfitSharing && orderAmount > 0 {
		var receivers []*ent.ProfitReceiver
		receivers, txerr = repoTx.GetEnableProfitReceivers(ctx, order.ScenicAreaID)
		if txerr != nil {
			return fmt.Errorf("repo.GetProfitShareReceivers error: %w", txerr)
		}

		var orderReceivers []types.OrderSharingReceiver
		for _, receiver := range receivers {
			orderReceivers = append(orderReceivers, types.OrderSharingReceiver{
				Type:         receiver.ReceiverType,
				Account:      receiver.ReceiverAccount,
				Name:         receiver.ReceiverName,
				SharingRatio: receiver.SharingRatio,
			})
		}

		_, txerr = repoTx.CreateOrderSharing(ctx, &ent.OrderSharing{
			OrderID:       order.ID,
			SharingNo:     util.GenIdNo(typec.IDNo_Sharing),
			WxSharingID:   "",
			SharingAmount: order.OrderAmount,
			Receivers:     orderReceivers,
			State:         fieldstate.OrderSharingState_Pending,
			Remark:        "",
		})
		if txerr != nil {
			return fmt.Errorf("repo.CreateOrderSharing error: %w", txerr)
		}
	}

	// 更新车辆空闲
	_, txerr = repoTx.UpdateCarIdleOrderFinish(ctx, car.ID, order.ID, order.OrderAmount, order.UseTimeSecond, order.UseMileageMeter)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateCarIdleOrderFinish error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	// 释放车辆使用权
	ctxg := biz.operatorContext(ctx, order.UserID)
	_, err = biz.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
		ActionSet: carauthV1.ActionSet_USER_RENTAL,
		DeviceId:  order.DeviceID,
	})
	if err != nil {
		biz.log.Errorf("grpc.ReleaseUseRights error: %v", err)
	}

	return nil
}

func (biz *OrderBiz) cancelRentalPayment(ctx context.Context, operator *zzzV1.Operator, order *ent.Order) error {
	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	defer func() {
		// 检查是否需要事务回滚
		if err1 := recover(); err1 != nil {
			biz.log.Errorf("recover error: %w", err1)
			repoTx.Rollback()

		} else if err != nil {
			repoTx.Rollback()
		}
	}()

	// 超时付押金，则中止订单
	if _, err = repoTx.UpdateOrderAbort(ctx, order.ID, "取消支付"); err != nil {
		return fmt.Errorf("repo.UpdateOrderAbort error: %w", err)
	}

	// 更新订单计费结束
	billing, err := biz.repo.GetOrderBillingByOrderID(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderBilling error: %w", err)
	}
	orderBilling, txerr := biz.CalcOrderAmount(billing)
	if txerr != nil {
		return fmt.Errorf("biz.calcOrderAmount error: %w", err)
	}
	if _, err = repoTx.UpdateOrderBillingEnd(ctx, billing.ID, orderBilling.TimeSecond); err != nil {
		return fmt.Errorf("repo.UpdateOrderBillingEnd error: %w", err)
	}

	// 更新车辆为空闲
	if _, err = repoTx.UpdateCarIdle(ctx, order.CarID, order.ID); err != nil {
		return fmt.Errorf("repo.UpdateCarIdle error: %w", err)
	}

	// 提交事务
	if err = repoTx.Commit(); err != nil {
		return fmt.Errorf("repoTx.Commit error: %w", err)
	}

	return nil
}

// todo: 考虑并发问题
func (biz *OrderBiz) cancelRentalOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order, remark string) error {
	if order.EmergencyState == fieldstate.EmergencyState_Yes {
		return fmt.Errorf("order is emergency state")

	} else if order.OrderState == fieldstate.OrderState_PendingRefund ||
		order.OrderState == fieldstate.OrderState_Completed ||
		order.OrderState == fieldstate.OrderState_Cancelled {
		// 处理过了，则不在处理
		return nil
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	if order.OrderState == fieldstate.OrderState_UsingCar {
		car, err := biz.repo.GetCar(ctx, order.CarID)
		if err != nil {
			return fmt.Errorf("repo.GetCar error: %w", err)

		} else if car.UseOrderID != order.ID {
			return fmt.Errorf("car use order not equal")

		} else if car.UseState == fieldstate.CarUseState_Dispatching {
			return errc.NewError(errc.CodeCarIsDispatching, "car is dispatching")
		}

		reply, err := biz.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("grpc.CommonCheckOnline error: %v", err)
		}
		if reply.IsOnline {
			// 在线则检测是否可以还车
			ctxg := metadatac.WithOperator(ctx, operator)
			switch operator.Origin {
			case zzzV1.Operator_ORIGIN_ADMIN:
				_, txerr = biz.grpcc.CarControlGrpc().AdminReturnCar(ctxg,
					&zzzV1.AdminReturnCarRequest{
						DeviceId: order.DeviceID,
					})
				if txerr != nil {
					return fmt.Errorf("carProxyBiz.AdminReturnCar error: %w", txerr)
				}
			case zzzV1.Operator_ORIGIN_USER_APPLET, zzzV1.Operator_ORIGIN_USER_APP, zzzV1.Operator_ORIGIN_CARUI:
				_, txerr = biz.grpcc.CarControlGrpc().UserReturnCar(ctxg,
					&zzzV1.UserReturnCarRequest{
						DeviceId: order.DeviceID,
					})
				if txerr != nil {
					return fmt.Errorf("carProxyBiz.UserReturnCar error: %w", txerr)
				}
			case zzzV1.Operator_ORIGIN_DEVOPS_APPLET:
				_, txerr = biz.grpcc.CarControlGrpc().DevopsReturnCar(ctxg,
					&zzzV1.DevopsReturnCarRequest{
						DeviceId: order.DeviceID,
					})
				if txerr != nil {
					return fmt.Errorf("carProxyBiz.DevopsReturnCar error: %w", txerr)
				}

			case zzzV1.Operator_ORIGIN_TASK_SYSTEM:
				_, err = biz.grpcc.CarControlGrpc().TaskSystemReturnCar(ctxg,
					&zzzV1.TaskSystemReturnCarRequest{
						DeviceId: order.DeviceID,
					})
				// 任务系统缓存，失败只记录不报错
				if err != nil {
					biz.log.Errorf("carProxyBiz.TaskSystemReturnCar error: %w", err)
				}

			default:
				return fmt.Errorf("unknown origin")
			}
		}
	}

	// 订单结束计费
	billing, err := biz.repo.GetOrderBillingByOrderID(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderBilling error: %w", err)
	}
	orderBilling, txerr := biz.CalcOrderAmount(billing)
	if txerr != nil {
		return fmt.Errorf("biz.calcOrderAmount error: %w", err)
	}

	_, txerr = repoTx.UpdateOrderBillingEnd(ctx, billing.ID, orderBilling.TimeSecond)
	if txerr != nil {
		return fmt.Errorf("repo.UpdateOrderBillingEnd error: %w", txerr)
	}

	if order.DepositAmount > 0 {
		// 更新订单为待退款
		if _, txerr = repoTx.UpdateOrderPendingRefundWithCancel(ctx, &repo.UpdateOrderPendingRefundWithCancel{
			OrderID:         order.ID,
			Remark:          remark,
			UseTimeSecond:   orderBilling.TimeSecond,
			UseMileageMeter: orderBilling.MileageMeter,
		}); txerr != nil {
			return fmt.Errorf("repo.UpdateOrderPendingRefundWithCancel error: %w", txerr)
		}

		// 有押金，则退还押金
		orderRefund, txerr := repoTx.GetOrderRefundByOrderID(ctx, order.ID)
		if txerr != nil {
			if !ent.IsNotFound(txerr) {
				return fmt.Errorf("repo.GetOrderRefundByOrderID error: %w", txerr)
			}

			orderRefund, txerr = repoTx.CreateOrderRefund(ctx, &ent.OrderRefund{
				Type:         int(fieldtype.OrderRefundType_Settlement),
				InitiatorID:  0,
				ScenicAreaID: order.ScenicAreaID,
				OrderID:      order.ID,
				OrderNo:      order.OrderNo,
				RefundNo:     util.GenIdNo(typec.IDNo_Refund),
				WxRefundID:   "",
				RefundAmount: order.DepositAmount,
				State:        fieldstate.OrderRefundState_Pending,
				Remark:       remark,
			})
			if txerr != nil {
				return fmt.Errorf("repo.CreateOrderRefund error: %w", txerr)
			}
		}

		// 添加退款任务
		taskTime := time.Now().Add(typec.TaskTimeout_OrderRefund)
		if txerr = repoTx.AddOrderRefundTask(ctx, taskTime, orderRefund.ID); txerr != nil {
			return fmt.Errorf("repo.AddOrderRefundTask error: %w", txerr)
		}

	} else {
		// 更新订单为已取消
		if _, txerr = repoTx.UpdateOrderCancel(ctx, &repo.UpdateOrderCancel{
			OrderID:         order.ID,
			Remark:          remark,
			UseTimeSecond:   orderBilling.TimeSecond,
			UseMileageMeter: orderBilling.MileageMeter,
		}); txerr != nil {
			return fmt.Errorf("repo.UpdateOrderCancel error: %w", txerr)
		}
	}

	// 更新车辆为空闲状态
	if _, txerr = repoTx.UpdateCarIdle(ctx, order.CarID, order.ID); txerr != nil {
		return fmt.Errorf("repo.UpdateCarIdle error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	// 释放车辆使用权
	ctxg := biz.operatorContext(ctx, order.UserID)
	_, err = biz.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
		ActionSet: carauthV1.ActionSet_USER_RENTAL,
		DeviceId:  order.DeviceID,
	})
	if err != nil {
		biz.log.Errorf("grpc.ReleaseUseRights error: %v", err)
	}

	return nil
}

// StartOrder 开始订单（订单开锁）
func (biz *OrderBiz) startRentalOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order) error {
	if order.OrderState != fieldstate.OrderState_PendingUseCar {
		return fmt.Errorf("order state is not pending use car")
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	_, txerr = biz.grpcc.CarControlGrpc().UserUnlockCar(metadatac.WithOperator(ctx, operator),
		&zzzV1.UserUnlockCarRequest{
			DeviceId: order.DeviceID,
		})
	if txerr != nil {
		return fmt.Errorf("carProxyBiz.UserUnlockCar error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

func (biz *OrderBiz) operatorContext(ctx context.Context, userId int) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_ORDER,
		Role:     zzzV1.Operator_ROLE_USER,
		UserId:   int32(userId),
		ClientIp: "",
	})
}
