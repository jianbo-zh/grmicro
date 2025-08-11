package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/order/internal/repo"
	"time"

	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/setime"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"
)

type FlightOrder struct {
	Flight      *carflightV1.Flight
	Order       *ent.Order
	OrderFlight *ent.OrderExtendFlight
}

func (biz *OrderBiz) GetFlightOrder(ctx context.Context, orderId int) (*FlightOrder, error) {
	order, err := biz.repo.GetOrder(ctx, orderId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.Type != fieldtype.OrderType_Flight {
		return nil, fmt.Errorf("order is not flight order")
	}
	orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
	if err != nil {
		return nil, fmt.Errorf("biz.GetOrderExtendFlight error: %w", err)
	}

	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: int32(orderFlight.FlightID),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
	}

	return &FlightOrder{
		Flight:      flight,
		Order:       order,
		OrderFlight: orderFlight,
	}, nil
}

func (biz *OrderBiz) EstimateFlightOrderAmount(ctx context.Context, flightId, stopsNum, ticketCount int32) (int, error) {
	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: int32(flightId),
	})
	if err != nil {
		return 0, fmt.Errorf("grpc.GetFlight error: %w", err)
	}

	car, err := biz.repo.GetCar(ctx, int(flight.CarId))
	if err != nil {
		return 0, fmt.Errorf("repo.GetCar error: %w", err)
	}

	chargestrategy, err := biz.repo.GetChargeStrategy(ctx, car.ScenicAreaID, car.ModelID, fieldtype.BillingStrategyMode_Stop)
	if err != nil {
		return 0, fmt.Errorf("repo.GetChargeStrategy error: %w", err)
	}

	ob, err := biz.CalcOrderAmount(&ent.OrderBilling{
		Type:            fieldtype.OrderBillingType_Flight,
		StartStopPrice:  chargestrategy.StartStopPrice,
		StartStopUnit:   chargestrategy.StartStopUnit,
		NormalStopPrice: chargestrategy.NormalStopPrice,
		NormalStopUnit:  chargestrategy.NormalStopUnit,
		CappedAmount:    chargestrategy.CappedAmount,
		CumulativeStop:  int(stopsNum),
		TicketCount:     int(ticketCount),
	})
	if err != nil {
		return 0, fmt.Errorf("biz.CalcOrderAmount error: %w", err)
	}

	return ob.OrderAmount, nil
}

type CreateFlightOrderRequest struct {
	UserId         int32
	FlightId       int32
	StartStopIndex int32
	EndStopIndex   int32
	TicketCount    int32
	CouponNo       string
}

func (biz *OrderBiz) CreateFlightOrder(ctx context.Context, operator *zzzV1.Operator, req *CreateFlightOrderRequest) (*FlightOrder, error) {
	biz.flightMutex.Lock(req.FlightId)
	defer biz.flightMutex.Unlock(req.FlightId)

	// 检查用户
	user, err := biz.repo.GetUser(ctx, int(req.UserId))
	if err != nil {
		return nil, fmt.Errorf("repo.GetUser error: %w", err)
	}

	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: req.FlightId,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
	}

	if flight.State == int32(fieldstate.CarFlightState_Finish) || flight.State == int32(fieldstate.CarFlightState_Cancel) {
		return nil, fmt.Errorf("car flight state is finish or cancel")
	}

	if flight.CurrStopIndex > req.StartStopIndex {
		return nil, fmt.Errorf("the vehicle has passed the start stop")

	} else if flight.CurrStopIndex > 0 && flight.CurrStopIndex == req.StartStopIndex && flight.State != int32(fieldstate.CarFlightState_Atstop) {
		return nil, fmt.Errorf("the vehicle is not at the start stop")
	}

	// 检查库存是否充足
	carSaleSeats := flight.Stock.SalesSeats
	isCheckStart := false
	isCheckFinish := false
	stopCount := 0
	for index, stopStock := range flight.Stock.StopStocks {
		if index == int(req.StartStopIndex) {
			isCheckStart = true
		}

		if isCheckStart {
			if index == int(req.EndStopIndex) {
				isCheckFinish = true
				break
			} else {
				stopCount += 1
				if carSaleSeats-stopStock.Sales < req.TicketCount {
					break
				}
			}
		}
	}

	if !isCheckStart || !isCheckFinish {
		return nil, fmt.Errorf("start or end stop param error")

	} else if stopCount <= 0 {
		return nil, fmt.Errorf("stop count error")
	}

	car, err := biz.repo.GetCar(ctx, int(flight.CarId))
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}

	model, err := biz.repo.GetModel(ctx, car.ModelID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetModel error: %w", err)
	}

	scenicArea, err := biz.repo.GetScenicArea(ctx, car.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
	}

	chargestrategy, err := biz.repo.GetChargeStrategy(ctx, car.ScenicAreaID, car.ModelID, fieldtype.BillingStrategyMode_Stop)
	if err != nil {
		return nil, fmt.Errorf("repo.GetChargeStrategy error: %w", err)
	}

	orderBilling := &ent.OrderBilling{
		Type:            fieldtype.OrderBillingType_Flight,
		StartStopPrice:  chargestrategy.StartStopPrice,
		StartStopUnit:   chargestrategy.StartStopUnit,
		NormalStopPrice: chargestrategy.NormalStopPrice,
		NormalStopUnit:  chargestrategy.NormalStopUnit,
		CappedAmount:    chargestrategy.CappedAmount,
		TicketCount:     int(req.TicketCount),
		CumulativeStop:  stopCount,
		State:           int(fieldstate.OrderBillingState_End),
	}

	couponId := 0
	couponName := ""
	couponAmount := 0
	orderAmount := 0
	originalAmount := 0
	depositState := fieldstate.DepositState_No
	orderState := fieldstate.OrderState_PendingUseCar

	if chargestrategy.StartStopPrice*chargestrategy.StartStopUnit > 0 ||
		chargestrategy.NormalStopPrice*chargestrategy.NormalStopUnit > 0 {

		tempOrderBilling := &ent.OrderBilling{
			Type:            fieldtype.OrderBillingType_Flight,
			StartStopPrice:  chargestrategy.StartStopPrice,
			StartStopUnit:   chargestrategy.StartStopUnit,
			NormalStopPrice: chargestrategy.NormalStopPrice,
			NormalStopUnit:  chargestrategy.NormalStopUnit,
			CappedAmount:    chargestrategy.CappedAmount,
			TicketCount:     int(req.TicketCount),
			CumulativeStop:  stopCount,
		}

		if req.CouponNo != "" {
			nowtime := time.Now()
			coupon, err := biz.repo.GetCouponByNo(ctx, req.CouponNo)
			if err != nil {
				return nil, fmt.Errorf("repo.GetCoupon error: %w", err)

			} else if coupon.State != fieldstate.CouponState_Pending || coupon.ValidStartTime.After(nowtime) || coupon.ValidEndTime.Before(nowtime) {
				return nil, fmt.Errorf("coupon is not valid")
			}

			tempOrderBilling.CouponID = coupon.ID
			tempOrderBilling.CouponLimitAmount = coupon.LimitAmount
			tempOrderBilling.CouponDeductionAmount = coupon.CouponAmount

			ob, err := biz.CalcOrderAmount(tempOrderBilling)
			if err != nil {
				return nil, fmt.Errorf("biz.CalcOrderAmount error: %w", err)
			}

			if ob.CouponId > 0 {
				// 使用了优惠卷
				couponId = coupon.ID
				couponName = coupon.Name
				couponAmount = coupon.CouponAmount

				orderBilling.CouponID = coupon.ID
				orderBilling.CouponLimitAmount = coupon.LimitAmount
				orderBilling.CouponDeductionAmount = coupon.CouponAmount
			}
			originalAmount = ob.OriginalAmount
			orderAmount = ob.OrderAmount

		} else {
			ob, err := biz.CalcOrderAmount(tempOrderBilling)
			if err != nil {
				return nil, fmt.Errorf("biz.CalcOrderAmount error: %w", err)
			}
			originalAmount = ob.OriginalAmount
			orderAmount = ob.OrderAmount
		}
	}

	if orderAmount > 0 {
		depositState = fieldstate.DepositState_Pending
		orderState = fieldstate.OrderState_PendingDeposit
	}

	isTestOrder := false
	if user.UserCls == int(fieldtype.UserCls_Tester) || chargestrategy.DepositAmount <= int(biz.appConf.OrderTestAmount) {
		isTestOrder = true
	}

	// 更新库存
	_, err = biz.grpcc.CarFlightGrpc().UpdateFlightBooking(ctx, &carflightV1.UpdateFlightBookingRequest{
		FlightId:          flight.Id,
		StartStopIndex:    req.StartStopIndex,
		EndStopIndex:      req.EndStopIndex,
		ChangeTicketCount: req.TicketCount,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.UpdateFlightBooking error: %w", err)
	}

	// 创建订单
	entOrder := &ent.Order{
		Type:            fieldtype.OrderType_Flight,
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
		DepositAmount:   orderAmount, // 预付金额
		OriginalAmount:  originalAmount,
		OrderAmount:     orderAmount,
		OrderState:      orderState,
		DepositState:    depositState,
		EmergencyState:  fieldstate.EmergencyState_No,
		IsCancel:        false,
		IsProfitSharing: false,
		IsTestOrder:     isTestOrder,
		Remark:          "",
		CouponID:        couponId,
		CouponName:      couponName,
		CouponAmount:    couponAmount,
	}

	order, err := biz.repo.CreateOrder(ctx, entOrder)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrder error: %w", err)
	}

	orderFlight, err := biz.repo.CreateOrderFlight(ctx, &ent.OrderExtendFlight{
		OrderID:        order.ID,
		FlightID:       int(flight.Id),
		FlightNo:       flight.FlightNo,
		RouteID:        int(flight.RouteId),
		RouteName:      flight.RouteName,
		StartStopID:    int(flight.StopIds[req.StartStopIndex]),
		StartStopIndex: int(req.StartStopIndex),
		EndStopID:      int(flight.StopIds[req.EndStopIndex]),
		EndStopIndex:   int(req.EndStopIndex),
		TicketCount:    int(req.TicketCount),
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrderFlight error: %w", err)
	}

	// 更新优惠卷使用状态
	if couponId > 0 {
		coupon, err := biz.repo.UpdateCouponUsed(ctx, couponId, order.ID)
		if err != nil {
			return nil, fmt.Errorf("repo.UpdateCouponUsed error: %w", err)

		} else if coupon.BindOrderID == nil || *coupon.BindOrderID != order.ID {
			return nil, fmt.Errorf("use coupon failed")
		}
	}

	// 创建订单计费扩展
	orderBilling.OrderID = order.ID
	_, err = biz.repo.CreateOrderBilling(ctx, orderBilling)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrderBilling error: %w", err)
	}

	if orderState == fieldstate.OrderState_PendingDeposit {
		// 超时支付押金任务检查(延迟3秒过期时间)
		taskTime := time.Now().Add(typec.TaskTimeout_OrderAbortCheck + 3*time.Second)
		if err = biz.repo.AddOrderTimeoutAbortCheckTask(ctx, taskTime, order.ID); err != nil {
			return nil, fmt.Errorf("repo.AddOrderTimeoutAbortCheckTask: %w", err)
		}
	}

	_, closeTime := setime.GetSETimeCurrentDay()
	if err = biz.repo.AddOrderExpiredCloseCheckTask(ctx, closeTime, order.ID); err != nil {
		return nil, fmt.Errorf("repo.AddOrderExpiredCloseCheckTask error: %w", err)
	}

	return &FlightOrder{
		Flight:      flight,
		Order:       order,
		OrderFlight: orderFlight,
	}, nil
}

// CancelUnuseFlightOrders 取消未开始订单
func (biz *OrderBiz) CancelUnuseFlightOrders(ctx context.Context, operator *zzzV1.Operator, carId int, flightId int, startStopIndex []int) error {
	orderExtendFlights, err := biz.repo.GetOrderExtendFlights(ctx, &repo.GetOrderExtendFlights{
		FlightId:       flightId,
		StartStopIndex: startStopIndex,
	})
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlights error: %w", err)
	}
	var orderIds []int
	for _, orderFlight := range orderExtendFlights {
		orderIds = append(orderIds, orderFlight.OrderID)
	}
	orders, err := biz.repo.GetOrders(ctx, &repo.GetOrders{
		OrderIds:    orderIds,
		OrderStates: []int{fieldstate.OrderState_PendingUseCar},
	})

	for _, order := range orders {
		err := biz.cancelFlightOrder(ctx, operator, order, "取消未使用订单")
		if err != nil {
			return fmt.Errorf("biz.cancelFlightOrder error: %w", err)
		}
	}
	return nil
}

// CancelInuseFlightOrders 取消进行中订单
func (biz *OrderBiz) CancelInuseFlightOrders(ctx context.Context, operator *zzzV1.Operator, carId int, flightId int, endStopIndex []int) error {
	orderExtendFlights, err := biz.repo.GetOrderExtendFlights(ctx, &repo.GetOrderExtendFlights{
		FlightId:     flightId,
		EndStopIndex: endStopIndex,
	})
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlights error: %w", err)
	}
	var orderIds []int
	for _, orderFlight := range orderExtendFlights {
		orderIds = append(orderIds, orderFlight.OrderID)
	}
	orders, err := biz.repo.GetOrders(ctx, &repo.GetOrders{
		OrderIds:    orderIds,
		OrderStates: []int{fieldstate.OrderState_UsingCar},
	})

	for _, order := range orders {
		err := biz.cancelFlightOrder(ctx, operator, order, "取消进行中订单")
		if err != nil {
			return fmt.Errorf("biz.cancelFlightOrder error: %w", err)
		}
	}
	return nil
}

// FinishInuseFlightOrders 完成进行中订单
func (biz *OrderBiz) FinishInuseFlightOrders(ctx context.Context, operator *zzzV1.Operator, carId int, flightId int, endStopIndex []int) error {
	orderExtendFlights, err := biz.repo.GetOrderExtendFlights(ctx, &repo.GetOrderExtendFlights{
		FlightId:     flightId,
		EndStopIndex: endStopIndex,
	})
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlights error: %w", err)
	}
	var orderIds []int
	for _, orderFlight := range orderExtendFlights {
		orderIds = append(orderIds, orderFlight.OrderID)
	}
	orders, err := biz.repo.GetOrders(ctx, &repo.GetOrders{
		OrderIds:    orderIds,
		OrderStates: []int{fieldstate.OrderState_UsingCar},
	})

	for _, order := range orders {
		err := biz.finishFlightOrder(ctx, operator, order)
		if err != nil {
			return fmt.Errorf("biz.finishFlightOrder error: %w", err)
		}
	}
	return nil
}

func (biz *OrderBiz) GetUserCoupons(ctx context.Context, userId int, scenicAreaId int, state int) ([]*ent.Coupon, error) {
	return biz.repo.GetUserCoupons(ctx, userId, scenicAreaId, state)
}

func (biz *OrderBiz) GetOrderExtendFlight(ctx context.Context, orderId int) (*ent.OrderExtendFlight, error) {
	return biz.repo.GetOrderExtendFlight(ctx, orderId)
}

type GetFlightOrderList struct {
	UserId int
	State  int
	Offset int
	Limit  int
}

func (biz *OrderBiz) GetFlightOrderList(ctx context.Context, req *GetFlightOrderList) (int, []*FlightOrder, error) {
	var orderStates []int
	if req.State >= 0 {
		orderStates = append(orderStates, req.State)
	}
	total, orders, err := biz.repo.GetOrderList(ctx, &repo.GetOrderList{
		UserId:      req.UserId,
		OrderType:   fieldtype.OrderType_Flight,
		OrderStates: orderStates,
		Offset:      req.Offset,
		Limit:       req.Limit,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetOrderList error: %w", err)
	}
	var flightOrders []*FlightOrder
	for _, order := range orders {
		orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
		}
		flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
			FlightId: int32(orderFlight.FlightID),
		})
		if err != nil {
			return 0, nil, fmt.Errorf("grpc.GetFlight error: %w", err)
		}
		flightOrders = append(flightOrders, &FlightOrder{
			Flight:      flight,
			Order:       order,
			OrderFlight: orderFlight,
		})
	}

	return total, flightOrders, nil
}

func (biz *OrderBiz) cancelFlightPayment(ctx context.Context, operator *zzzV1.Operator, order *ent.Order) error {
	// 更新订单为取消状态
	_, err := biz.repo.UpdateOrderAbort(ctx, order.ID, "取消支付")
	if err != nil {
		return fmt.Errorf("repo.UpdateOrderAbort error: %w", err)
	}
	orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
	}
	// 更新车辆库存
	_, err = biz.grpcc.CarFlightGrpc().UpdateFlightBooking(ctx, &carflightV1.UpdateFlightBookingRequest{
		FlightId:          int32(orderFlight.FlightID),
		StartStopIndex:    int32(orderFlight.StartStopIndex),
		EndStopIndex:      int32(orderFlight.EndStopIndex),
		ChangeTicketCount: int32(-1 * orderFlight.TicketCount),
	})
	if err != nil {
		return fmt.Errorf("grpcc.UpdateFlightBooking error: %w", err)
	}

	if order.CouponID > 0 {
		// 更新优惠卷
		_, err = biz.repo.UpdateCouponUnused(ctx, order.CouponID, order.ID)
		if err != nil {
			return fmt.Errorf("repo.UpdateCouponUnused error: %w", err)
		}
	}

	return nil
}

func (biz *OrderBiz) cancelFlightOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order, remark string) error {

	orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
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

	if order.DepositAmount > 0 {
		// 更新订单为待退款
		if _, txerr = repoTx.UpdateOrderPendingRefundWithCancel(ctx, &repo.UpdateOrderPendingRefundWithCancel{
			OrderID: order.ID,
			Remark:  remark,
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
			OrderID: order.ID,
			Remark:  remark,
		}); txerr != nil {
			return fmt.Errorf("repo.UpdateOrderCancel error: %w", txerr)
		}
	}

	// 回退优惠卷
	if order.CouponID > 0 {
		_, txerr = biz.repo.UpdateCouponUnused(ctx, order.CouponID, order.ID)
		if txerr != nil {
			return fmt.Errorf("repo.UpdateCouponUnused error: %w", txerr)
		}
	}

	// 更新车辆座位库存
	_, txerr = biz.grpcc.CarFlightGrpc().UpdateFlightBooking(ctx, &carflightV1.UpdateFlightBookingRequest{
		FlightId:          int32(orderFlight.FlightID),
		StartStopIndex:    int32(orderFlight.StartStopIndex),
		EndStopIndex:      int32(orderFlight.EndStopIndex),
		ChangeTicketCount: int32(-1 * orderFlight.TicketCount),
	})
	if txerr != nil {
		return fmt.Errorf("grpc.UpdateFlightBooking error: %w", err)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

func (biz *OrderBiz) startFlightOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order) error {
	if order.OrderState != fieldstate.OrderState_PendingUseCar {
		return fmt.Errorf("order state is not pending use car")
	}

	_, err := biz.repo.UpdateOrderUsingCar(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.UpdateOrderUsingCar error: %w", err)
	}

	orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
	}

	//  更新班次座位表
	ctxg := metadatac.WithOperator(context.Background(), operator)
	go func(ctx context.Context, flightId int, deviceId string) {
		_, err := biz.grpcc.CarFlightGrpc().UpdateFlightSeatTable(ctx, &carflightV1.UpdateFlightSeatTableRequest{
			FlightId:      int32(flightId),
			DeviceId:      deviceId,
			ChangeSeatNum: 1,
		})
		if err != nil {
			biz.log.Errorf("grpcc.UpdateFlightSeatTable error: %v", err)
		}

	}(ctxg, orderFlight.FlightID, order.DeviceID)

	return nil
}

// finishFlightOrder 结束订单
func (biz *OrderBiz) finishFlightOrder(ctx context.Context, operator *zzzV1.Operator, order *ent.Order) error {

	if order.OrderState == fieldstate.OrderState_PendingRefund ||
		order.OrderState == fieldstate.OrderState_Completed ||
		order.OrderState == fieldstate.OrderState_Cancelled {
		return nil
	}

	if order.OrderState != fieldstate.OrderState_UsingCar {
		return fmt.Errorf("order state error")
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

	orderAmount := order.OrderAmount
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
			UseTimeSecond:   0,
			UseMileageMeter: 0,
			Remark:          "",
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
			UseTimeSecond:   0,
			UseMileageMeter: 0,
			Remark:          "",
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

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}

func (biz *OrderBiz) GetOrderAppeal(ctx context.Context, appealId int) (*ent.OrderAppeal, error) {
	return biz.repo.GetOrderAppeal(ctx, appealId)
}

type CreateOrderAppeal struct {
	UserId         int32
	OrderId        int32
	AppealType     int32
	EndStopIndex   *int32
	EndStopImageId *int32
	Comment        string
}

func (biz *OrderBiz) CreateOrderAppeal(ctx context.Context, operator *zzzV1.Operator, req *CreateOrderAppeal) (*ent.OrderAppeal, error) {
	if req.AppealType != int32(fieldtype.OrderAppealType_OverPayment) && req.AppealType != int32(fieldtype.OrderAppealType_Other) {
		return nil, fmt.Errorf("unsupport appeal type")
	}

	biz.orderMutex.Lock(req.OrderId)
	defer biz.orderMutex.Unlock(req.OrderId)

	order, err := biz.repo.GetOrder(ctx, int(req.OrderId))
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrder error: %w", err)
	}
	if order.UserID != int(operator.UserId) && operator.Role != zzzV1.Operator_ROLE_USER {
		return nil, fmt.Errorf("user not match")
	}

	loa, err := biz.repo.GetPendingReviewOrderAppeal(ctx, order.ID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPendingReviewOrderAppeal error: %w", err)

	} else if loa != nil {
		return nil, fmt.Errorf("there is already an order waiting to be reviewed")
	}

	oa := &ent.OrderAppeal{
		ScenicAreaID:  order.ScenicAreaID,
		UserID:        int(req.UserId),
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		Type:          int(req.AppealType),
		State:         fieldstate.OrderAppealState_PendingReview,
		RefundAmount:  0,
		UserComment:   req.Comment,
		ReviewComment: "",
	}
	if req.AppealType == int32(fieldtype.OrderAppealType_OverPayment) {
		if req.EndStopIndex != nil {
			oa.EndStopIndex = int(*req.EndStopIndex)

			orderFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
			if err != nil {
				return nil, fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
			}

			flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
				FlightId: int32(orderFlight.FlightID),
			})
			if err != nil {
				return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
			}

			if oa.EndStopIndex < 0 || oa.EndStopIndex >= len(flight.StopIds) {
				return nil, fmt.Errorf("end stop index out of range")
			}

			oa.EndStopID = int(flight.StopIds[oa.EndStopIndex])

		}
		if req.EndStopImageId != nil {
			oa.EndStopImageID = int(*req.EndStopImageId)
		}
	}

	orderAppeal, err := biz.repo.CreateOrderAppeal(ctx, oa)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOrderAppeal error: %w", err)
	}

	// 自动审核通过
	go func(appealId int) {
		ctx := context.Background()
		operator := &zzzV1.Operator{
			Origin:   zzzV1.Operator_ORIGIN_TASK_SYSTEM,
			Role:     zzzV1.Operator_ROLE_TASK_SYSTEM,
			UserId:   0,
			ClientIp: "",
		}
		err := biz.ReviewOrderAppeal(ctx, operator, appealId, true, "审核通过")
		if err != nil {
			biz.log.Errorf("biz.ReviewOrderAppeal error: %w", err)
		}
	}(orderAppeal.ID)

	return orderAppeal, nil
}

func (biz *OrderBiz) CancelOrderAppeal(ctx context.Context, appealId int) error {
	_, err := biz.repo.UpdateOrderAppealCanceled(ctx, appealId)
	if err != nil {
		return fmt.Errorf("repo.UpdateOrderAppealCanceled error: %w", err)
	}
	return nil
}

func (biz *OrderBiz) GetOrderAppealList(ctx context.Context, req *repo.GetOrderAppealList) (int, []*ent.OrderAppeal, error) {
	return biz.repo.GetOrderAppealList(ctx, req)
}

func (biz *OrderBiz) ReviewOrderAppeal(ctx context.Context, operator *zzzV1.Operator, appealId int, reviewResult bool, reviewComment string) error {
	appeal, err := biz.repo.GetOrderAppeal(ctx, appealId)
	if err != nil {
		return fmt.Errorf("repo.GetOrderAppeal error: %w", err)
	}
	if appeal.State != fieldstate.OrderAppealState_PendingReview {
		return fmt.Errorf("order appeal is not pending")
	}

	if appeal.Type == int(fieldtype.OrderAppealType_OverPayment) {
		// 多付款
		if reviewResult == true {
			// 审核通过退款
			order, err := biz.repo.GetOrder(ctx, appeal.OrderID)
			if err != nil {
				return fmt.Errorf("repo.GetOrder error: %w", err)
			}
			orderExtendFlight, err := biz.repo.GetOrderExtendFlight(ctx, order.ID)
			if err != nil {
				return fmt.Errorf("repo.GetOrderExtendFlight error: %w", err)
			}
			flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
				FlightId: int32(orderExtendFlight.FlightID),
			})

			oldStartStopIndex := orderExtendFlight.StartStopIndex
			oldEndStopIndex := orderExtendFlight.EndStopIndex

			appealEndStopIndex := appeal.EndStopIndex
			appealEndStopId := flight.StopIds[appeal.EndStopIndex]

			// appealEndIndex := slices.Index(flight.StopIds, int32(appeal.EndStopID))
			if appealEndStopIndex < oldStartStopIndex || appealEndStopIndex > oldEndStopIndex {
				return fmt.Errorf("appeal end index error")
			}

			orderBilling, err := biz.repo.GetOrderBillingByOrderID(ctx, order.ID)
			if err != nil {
				return fmt.Errorf("repo.GetOrderBillingByOrderID error: %w", err)
			}

			// 更新订单扩展班次下车点
			_, err = biz.repo.UpdateOrderExtendFlightEndStopId(ctx, orderExtendFlight.ID, int(appealEndStopId), appealEndStopIndex)
			if err != nil {
				return fmt.Errorf("repo.UpdateOrderExtendFlightEndStopId error: %w", err)
			}

			// 更新订单计费站点数量
			orderBilling2, err := biz.repo.UpdateOrderBillingCumulativeStops(ctx, orderBilling.ID, appealEndStopIndex-oldStartStopIndex)
			if err != nil {
				return fmt.Errorf("repo.UpdateOrderExtendFlightEndStopId error: %w", err)
			}

			// 计算退费金额
			ob, err := biz.CalcOrderAmount(orderBilling2)
			if err != nil {
				return fmt.Errorf("biz.CalcOrderAmount error: %w", err)
			}

			// 发起退款
			refundAmount := order.OrderAmount - order.RefundedAmount - ob.OrderAmount
			if refundAmount > 0 {
				dayStart, dayEnd := setime.GetSETimeCurrentDay()
				if !(order.CreateTime.After(dayStart) && order.CreateTime.Before(dayEnd)) {
					_, err = biz.repo.UpdateOrderAppealFailed(ctx, appealId, "订单创建时间不在当前日期内，无法退款")
					if err != nil {
						return fmt.Errorf("repo.UpdateOrderAppealFailed error: %w", err)
					}

				} else {
					err = biz.LaunchOrderRefund(ctx, operator, order.ID, refundAmount, reviewComment, &appealId)
					if err != nil {
						return fmt.Errorf("biz.LaunchOrderRefund error: %w", err)
					}
					// 更新申诉待退款
					_, err = biz.repo.UpdateOrderAppealPendingRefund(ctx, appealId, reviewComment)
					if err != nil {
						return fmt.Errorf("repo.UpdateOrderAppealPendingRefund error: %w", err)
					}
				}

			} else {
				// 更新申诉成功
				_, err = biz.repo.UpdateOrderAppealSuccess(ctx, appealId, reviewComment)
				if err != nil {
					return fmt.Errorf("repo.UpdateOrderAppealSuccess error: %w", err)
				}
			}

		} else {
			// 更新申诉失败
			_, err = biz.repo.UpdateOrderAppealFailed(ctx, appealId, reviewComment)
			if err != nil {
				return fmt.Errorf("repo.UpdateOrderAppealFailed error: %w", err)
			}
		}

	} else if appeal.Type == int(fieldtype.OrderAppealType_Other) {
		// 其他申诉，更新成功
		_, err = biz.repo.UpdateOrderAppealSuccess(ctx, appealId, reviewComment)
		if err != nil {
			return fmt.Errorf("repo.UpdateOrderAppealFinish error: %w", err)
		}
	}

	return nil
}

type CreateCoupon struct {
	ScenicAreaId   int
	Name           string
	UserId         int
	LimitAmount    int
	CouponAmount   int
	ValidStartTime time.Time
	ValidEndTime   time.Time
}

func (uc *OrderBiz) CreateCoupon(ctx context.Context, req *CreateCoupon) (*ent.Coupon, error) {
	coupon := &ent.Coupon{
		Name:           req.Name,
		CouponNo:       util.GenIdNo(typec.IDNo_Coupon),
		UserID:         req.UserId,
		LimitAmount:    req.LimitAmount,
		CouponAmount:   req.CouponAmount,
		State:          fieldstate.CouponState_Pending,
		ValidStartTime: req.ValidStartTime,
		ValidEndTime:   req.ValidEndTime,
	}
	if req.ScenicAreaId > 0 {
		coupon.ScenicAreaID = &req.ScenicAreaId
	}
	return uc.repo.CreateCoupon(ctx, coupon)
}
