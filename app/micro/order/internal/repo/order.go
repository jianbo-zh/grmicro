package repo

import (
	"context"
	"fmt"

	"time"

	"grmicro/pkg/libs/util"

	"grmicro/pkg/data/database/ent/billingstrategy"
	"grmicro/pkg/data/database/ent/coupon"
	"grmicro/pkg/data/database/ent/orderappeal"
	"grmicro/pkg/data/database/ent/orderextendflight"
	"grmicro/pkg/data/database/ent/poi"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/order"
	"grmicro/pkg/data/database/ent/orderrefund"
	"grmicro/pkg/data/database/ent/ordersharing"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
)

type Order struct {
	db    *database.Database
	cache *cache.Cache
	log   *log.Helper
}

func NewOrder(db *database.Database, cache *cache.Cache, logger log.Logger) IOrderRepo {
	return &Order{
		db:    db,
		cache: cache,
		log:   log.NewHelper(logger),
	}
}

func (r *Order) Tx(ctx context.Context) (IOrderRepo, error) {
	txdb, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	return &Order{
		db:    txdb,
		cache: r.cache,
		log:   r.log,
	}, nil
}

func (r *Order) Rollback() error {
	return r.db.Rollback()
}

func (r *Order) Commit() error {
	return r.db.Commit()
}

func (r *Order) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return r.db.MainDB().User.Get(ctx, id)
}

func (r *Order) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.MainDB().Car.Get(ctx, id)
}

func (r *Order) GetModel(ctx context.Context, id int) (*ent.CarsModels, error) {
	return r.db.MainDB().CarsModels.Get(ctx, id)
}

func (r *Order) GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error) {
	return r.db.MainDB().ScenicArea.Get(ctx, id)
}

func (r *Order) GetChargeStrategy(ctx context.Context, scenicAreaID int, modelID int, mode fieldtype.BillingStrategyMode) (*ent.BillingStrategy, error) {
	return r.db.MainDB().BillingStrategy.Query().
		Where(billingstrategy.ScenicAreaIDEQ(scenicAreaID)).
		Where(billingstrategy.ModelIDEQ(modelID)).
		Where(billingstrategy.MainModeEQ(int(mode))).
		First(ctx)
}

func (r *Order) GetUserOngoingOrder(ctx context.Context, userID int) (*ent.Order, error) {
	return r.db.GetUserOngoingOrder(ctx, userID)
}

func (r *Order) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return r.db.GetOrder(ctx, id)
}

func (r *Order) GetOrderList(ctx context.Context, req *GetOrderList) (int, []*ent.Order, error) {
	query := r.db.MainDB().Order.Query()
	if len(req.ScenicAreaIds) > 0 {
		query.Where(order.ScenicAreaIDIn(req.ScenicAreaIds...))
	}
	if req.OrderNo != "" {
		query.Where(order.OrderNoContains(req.OrderNo))
	}
	if req.UserId > 0 {
		query.Where(order.UserIDEQ(req.UserId))
	}
	if req.OrderType > 0 {
		query.Where(order.TypeEQ(req.OrderType))
	}
	if req.Nickname != "" {
		query.Where(order.NicknameContains(req.Nickname))
	}
	if req.Phone != "" {
		query.Where(order.PhoneEQ(req.Phone))
	}
	if req.CarId > 0 {
		query.Where(order.CarIDEQ(req.CarId))
	}
	if req.CarName != "" {
		query.Where(order.CarNameEQ(req.CarName))
	}
	if len(req.OrderStates) > 0 {
		query.Where(order.OrderStateIn(req.OrderStates...))
	}
	if req.DepositState > 0 {
		query.Where(order.DepositStateEQ(req.DepositState))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(order.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

func (r *Order) GetOrderRefund(ctx context.Context, id int) (*ent.OrderRefund, error) {
	return r.db.GetOrderRefund(ctx, id)
}

func (r *Order) GetOrderSharing(ctx context.Context, id int) (*ent.OrderSharing, error) {
	return r.db.GetOrderSharing(ctx, id)
}

func (r *Order) GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error) {
	return r.db.GetOrderByOrderNo(ctx, orderNo)
}

func (r *Order) GetOrderRefundByRefundNo(ctx context.Context, refundNo string) (*ent.OrderRefund, error) {
	return r.db.GetOrderRefundByRefundNo(ctx, refundNo)
}

func (r *Order) GetOrderBillingByOrderID(ctx context.Context, orderID int) (*ent.OrderBilling, error) {
	return r.db.GetOrderBillingByOrderID(ctx, orderID)
}

func (r *Order) GetOrderRefundByOrderID(ctx context.Context, orderID int) (*ent.OrderRefund, error) {
	return r.db.GetOrderRefundByOrderID(ctx, orderID)
}

func (r *Order) GetEnableProfitReceivers(ctx context.Context, scenicAreaID int) ([]*ent.ProfitReceiver, error) {
	return r.db.GetEnableProfitReceivers(ctx, scenicAreaID)
}

func (r *Order) CreateOrder(ctx context.Context, order *ent.Order) (*ent.Order, error) {
	return r.db.CreateOrder(ctx, order)
}

func (r *Order) CreateOrderBilling(ctx context.Context, orderBilling *ent.OrderBilling) (*ent.OrderBilling, error) {
	return r.db.CreateOrderBilling(ctx, orderBilling)
}

func (r *Order) CreateOrderRefund(ctx context.Context, orderRefund *ent.OrderRefund) (*ent.OrderRefund, error) {
	return r.db.CreateOrderRefund(ctx, orderRefund)
}

func (r *Order) CreateOrderSharing(ctx context.Context, orderRefund *ent.OrderSharing) (*ent.OrderSharing, error) {
	return r.db.CreateOrderSharing(ctx, orderRefund)
}

func (r *Order) CreateOrderFlight(ctx context.Context, extendFlight *ent.OrderExtendFlight) (*ent.OrderExtendFlight, error) {
	return r.db.MainDB().OrderExtendFlight.Create().
		SetOrderID(extendFlight.OrderID).
		SetFlightID(extendFlight.FlightID).
		SetFlightNo(extendFlight.FlightNo).
		SetRouteID(extendFlight.RouteID).
		SetRouteName(extendFlight.RouteName).
		SetStartStopID(extendFlight.StartStopID).
		SetStartStopIndex(extendFlight.StartStopIndex).
		SetEndStopID(extendFlight.EndStopID).
		SetEndStopIndex(extendFlight.EndStopIndex).
		SetTicketCount(extendFlight.TicketCount).
		Save(ctx)
}

func (r *Order) UpdateOrderCancel(ctx context.Context, req *UpdateOrderCancel) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(req.OrderID).
		SetOrderState(fieldstate.OrderState_Cancelled).
		SetUseTimeSecond(req.UseTimeSecond).
		SetUseMileageMeter(req.UseMileageMeter).
		SetRemark(req.Remark).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) AddOrderDepostBill(ctx context.Context, req *AddOrderDepostBill) (*ent.PayTxBill, error) {
	return r.db.MainDB().PayTxBill.Create().
		SetTxID(req.TxID).
		SetOrderID(req.OrderID).
		SetOrderNo(req.OrderNo).
		SetScenicAreaID(req.ScenicAreaID).
		SetScenicAreaName(req.ScenicAreaName).
		SetTxType(int(fieldtype.BillTxType_In)).
		SetTxChannel(int(fieldtype.BillTxChannel_Deposit)).
		SetTxAccount(req.TxAccount).
		SetTxAccountName(req.TxAccountName).
		SetTxAmount(int(req.TxAmount)).
		SetTxTime(req.TxTime).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *Order) AddOrderRefundBill(ctx context.Context, req *AddOrderRefundBill) (*ent.PayTxBill, error) {
	return r.db.MainDB().PayTxBill.Create().
		SetTxID(req.TxID).
		SetOrderID(req.OrderID).
		SetOrderNo(req.OrderNo).
		SetScenicAreaID(req.ScenicAreaID).
		SetScenicAreaName(req.ScenicAreaName).
		SetTxType(int(fieldtype.BillTxType_Out)).
		SetTxChannel(int(fieldtype.BillTxChannel_Refund)).
		SetTxAccount(req.TxAccount).
		SetTxAccountName(req.TxAccountName).
		SetTxAmount(int(req.TxAmount)).
		SetTxTime(req.TxTime).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *Order) AddOrderSharingBill(ctx context.Context, req *AddOrderSharingBill) (*ent.PayTxBill, error) {
	return r.db.MainDB().PayTxBill.Create().
		SetTxID(req.TxID).
		SetOrderID(req.OrderID).
		SetOrderNo(req.OrderNo).
		SetScenicAreaID(req.ScenicAreaID).
		SetScenicAreaName(req.ScenicAreaName).
		SetTxType(int(fieldtype.BillTxType_Out)).
		SetTxChannel(int(fieldtype.BillTxChannel_Sharing)).
		SetTxAccount(req.TxAccount).
		SetTxAccountName(req.TxAccountName).
		SetTxAmount(int(req.TxAmount)).
		SetTxTime(req.TxTime).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *Order) AddOrderRefundTask(ctx context.Context, taskTime time.Time, refundID int) error {
	task, err := r.db.AddOrderRefundTask(ctx, taskTime, refundID)
	if err != nil {
		return fmt.Errorf("db.AddOrderRefundTask error: %w", err)
	}

	return r.cache.AddTaskQueue(ctx, task.ID, taskTime)
}

func (r *Order) AddOrderTimeoutAbortCheckTask(ctx context.Context, taskTime time.Time, orderID int) error {
	task, err := r.db.AddOrderTimeoutAbortCheckTask(ctx, taskTime, orderID)
	if err != nil {
		return fmt.Errorf("db.AddOrderTimeoutAbortCheckTask error: %w", err)
	}

	return r.cache.AddTaskQueue(ctx, task.ID, taskTime)
}

func (r *Order) AddOrderExpiredCloseCheckTask(ctx context.Context, taskTime time.Time, orderID int) error {
	task, err := r.db.AddOrderExpiredCloseCheckTask(ctx, taskTime, orderID)
	if err != nil {
		return fmt.Errorf("db.AddOrderExpiredCloseCheckTask error: %w", err)
	}

	return r.cache.AddTaskQueue(ctx, task.ID, taskTime)
}

func (r *Order) AddOrderProfitSharingResultTask(ctx context.Context, taskTime time.Time, sharingID int) error {
	task, err := r.db.AddOrderProfitSharingResultTask(ctx, taskTime, sharingID)
	if err != nil {
		return fmt.Errorf("db.AddOrderProfitSharingResultTask error: %w", err)
	}

	return r.cache.AddTaskQueue(ctx, task.ID, taskTime)
}

func (r *Order) UpdateCarBooking(ctx context.Context, carID int, orderID int) (*ent.Car, error) {
	return r.db.UpdateCarBooking(ctx, carID, orderID)
}

func (r *Order) UpdateCarUsing(ctx context.Context, carID int, orderID int) (*ent.Car, error) {
	return r.db.UpdateCarUsing(ctx, carID, orderID)
}

func (r *Order) UpdateCarIdle(ctx context.Context, carID int, orderID int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(carID).
		Where(car.UseOrderIDEQ(orderID)).
		SetUseState(fieldstate.CarUseState_Idle).
		SetUseOrderID(0).
		Save(ctx)
}

func (r *Order) UpdateCarIdleOrderFinish(ctx context.Context, carID int, orderID int, orderAmount int, orderDuration int, orderDistance int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(carID).
		Where(car.UseOrderIDEQ(orderID)).
		SetUseState(fieldstate.CarUseState_Idle).
		SetUseOrderID(0).
		AddTotalOrderCount(1).
		AddTotalOrderAmount(orderAmount).
		AddTotalOrderTime(orderDuration).
		AddTotalOrderMileage(orderDistance).
		Save(ctx)
}

func (r *Order) UpdateOrderDepositPaid(ctx context.Context, orderID int, txID string, depositTime time.Time) (*ent.Order, error) {
	return r.db.UpdateOrderDepositPaid(ctx, orderID, txID, depositTime)
}

func (r *Order) UpdateOrderPendingUseCar(ctx context.Context, orderID int, txID string, depositTime time.Time) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingDeposit)).
		SetOrderState(fieldstate.OrderState_PendingUseCar).
		SetWxTxID(txID).
		SetDepositState(fieldstate.DepositState_Paid).
		SetDepositTime(depositTime).
		Save(ctx)
}

func (r *Order) UpdateOrderUsingCar(ctx context.Context, orderID int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingUseCar)).
		SetOrderState(fieldstate.OrderState_UsingCar).
		Save(ctx)
}

func (r *Order) UpdateOrderRefunded(ctx context.Context, orderID int, orderState fieldstate.OrderState) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingRefund)).
		SetOrderState(int(orderState)).
		Save(ctx)
}

func (r *Order) UpdateOrderRefundSuccess(ctx context.Context, orderRefundId int, wxRefundId string) (*ent.OrderRefund, error) {
	return r.db.MainDB().OrderRefund.UpdateOneID(orderRefundId).
		SetWxRefundID(wxRefundId).
		SetState(fieldstate.OrderRefundState_Refunded).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) UpdateOrderRefundedComplete(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingRefund)).
		SetOrderState(fieldstate.OrderState_Completed).
		SetRefundedAmount(refundAmount).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) UpdateOrderRefundedCancel(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingRefund)).
		SetOrderState(fieldstate.OrderState_Cancelled).
		SetRefundedAmount(refundAmount).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) UpdateOrderRefundAmount(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_Completed)).
		AddRefundedAmount(refundAmount).
		Save(ctx)
}

func (r *Order) UpdateOrderShared(ctx context.Context, sharingID int) (*ent.OrderSharing, error) {
	return r.db.MainDB().OrderSharing.UpdateOneID(sharingID).
		Where(ordersharing.StateEQ(fieldstate.OrderSharingState_Initiated)).
		SetState(fieldstate.OrderSharingState_Shared).
		Save(ctx)
}

func (r *Order) UpdateOrderSharingInitiated(ctx context.Context, sharingID int, sharingAmount int) (*ent.OrderSharing, error) {
	return r.db.MainDB().OrderSharing.UpdateOneID(sharingID).
		Where(ordersharing.StateEQ(fieldstate.OrderSharingState_Pending)).
		SetState(fieldstate.OrderSharingState_Initiated).
		SetSharingAmount(sharingAmount).
		Save(ctx)
}

func (r *Order) UpdateOrderSharingCanceled(ctx context.Context, sharingID int, sharingAmount int) (*ent.OrderSharing, error) {
	return r.db.MainDB().OrderSharing.UpdateOneID(sharingID).
		Where(ordersharing.StateEQ(fieldstate.OrderSharingState_Pending)).
		SetState(fieldstate.OrderSharingState_Canceled).
		SetSharingAmount(sharingAmount).
		Save(ctx)
}

func (r *Order) UpdateOrderPendingRefund(ctx context.Context, req *UpdateOrderPendingRefund) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(req.OrderID).
		Where(order.UserIDEQ(req.UserID)).
		Where(order.Or(order.OrderState(fieldstate.OrderState_PendingUseCar),
			order.OrderState(fieldstate.OrderState_UsingCar))).
		SetOrderAmount(req.OrderAmount).
		SetUseTimeSecond(req.UseTimeSecond).
		SetUseMileageMeter(req.UseMileageMeter).
		SetOrderState(fieldstate.OrderState_PendingRefund).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *Order) UpdateOrderComplete(ctx context.Context, req *UpdateOrderComplete) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(req.OrderID).
		Where(order.UserIDEQ(req.UserID)).
		Where(order.OrderState(fieldstate.OrderState_UsingCar)).
		SetOrderAmount(req.OrderAmount).
		SetUseTimeSecond(req.UseTimeSecond).
		SetUseMileageMeter(req.UseMileageMeter).
		SetOrderState(fieldstate.OrderState_Completed).
		SetRemark(req.Remark).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) UpdateOrderEmergency(ctx context.Context, orderID int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderState(fieldstate.OrderState_UsingCar)).
		SetEmergencyState(fieldstate.EmergencyState_Yes).
		Save(ctx)
}

func (r *Order) UpdateOrderEmergencyCancel(ctx context.Context, orderID int) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		SetEmergencyState(fieldstate.EmergencyState_Cancel).
		Save(ctx)
}

func (r *Order) UpdateCarEmergency(ctx context.Context, carID int, orderID int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(carID).
		Where(car.UseOrderID(orderID)).
		SetEmergencyState(fieldstate.CarEmergencyState_Yes).
		Save(ctx)
}

func (r *Order) UpdateCarEmergencyCancel(ctx context.Context, carID int, orderID int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(carID).
		Where(car.UseOrderID(orderID)).
		SetEmergencyState(fieldstate.CarEmergencyState_No).
		Save(ctx)
}

func (r *Order) UpdateOrderAbort(ctx context.Context, orderID int, remark string) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(orderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingDeposit)).
		SetOrderState(fieldstate.OrderState_Cancelled).
		SetIsCancel(true).
		SetRemark(remark).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (r *Order) UpdateOrderPendingRefundWithCancel(ctx context.Context, req *UpdateOrderPendingRefundWithCancel) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(req.OrderID).
		Where(order.Or(order.OrderState(fieldstate.OrderState_PendingUseCar),
			order.OrderState(fieldstate.OrderState_UsingCar))).
		SetOrderState(fieldstate.OrderState_PendingRefund).
		SetUseTimeSecond(req.UseTimeSecond).
		SetUseMileageMeter(req.UseMileageMeter).
		SetIsCancel(true).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *Order) IncrCarBindOrderCount(ctx context.Context, carID int, count int) error {
	return r.db.MainDB().Car.UpdateOneID(carID).
		AddBindOrderCount(count).
		Exec(ctx)
}

func (r *Order) CheckExistsOngoingRefund(ctx context.Context, orderId int) (bool, error) {
	return r.db.MainDB().OrderRefund.Query().
		Where(orderrefund.OrderIDEQ(orderId)).
		Where(orderrefund.StateEQ(fieldstate.OrderRefundState_Pending)).
		Exist(ctx)
}

func (r *Order) GetOrderRefundList(ctx context.Context, orderId int) ([]*ent.OrderRefund, error) {
	return r.db.MainDB().OrderRefund.Query().
		Where(orderrefund.OrderIDEQ(orderId)).
		Order(orderrefund.ByID(sql.OrderDesc())).
		All(ctx)
}

func (r *Order) CommentOrder(ctx context.Context, userId int, orderId int, score int, comment string) error {
	return r.db.MainDB().Order.UpdateOneID(orderId).
		Where(order.UserIDEQ(userId)).
		Where(order.OrderStateIn(fieldstate.OrderState_Completed, fieldstate.OrderState_Cancelled, fieldstate.OrderState_PendingRefund)).
		SetUserScore(score).
		SetUserComment(comment).
		Exec(ctx)
}

func (r *Order) UpdateOrderBillingStart(ctx context.Context, id int) (*ent.OrderBilling, error) {
	return r.db.UpdateOrderBillingStart(ctx, id)
}

func (r *Order) UpdateOrderBillingEnd(ctx context.Context, id int, cumulativeSec int) (*ent.OrderBilling, error) {
	return r.db.UpdateOrderBillingEnd(ctx, id, cumulativeSec)
}

func (r *Order) GetUserCoupons(ctx context.Context, userId int, scenicAreaId int, state int) ([]*ent.Coupon, error) {
	query := r.db.MainDB().Coupon.Query().
		Where(coupon.UserIDEQ(userId)).
		Where(coupon.ValidEndTimeGTE(time.Now()))

	if scenicAreaId > 0 {
		query.Where(coupon.Or(coupon.ScenicAreaIDEQ(scenicAreaId), coupon.ScenicAreaIDIsNil()))
	}

	if state > 0 {
		if state == fieldstate.CouponState_Expired {
			query.Where(coupon.StateEQ(fieldstate.CouponState_Pending))
			query.Where(coupon.ValidEndTimeLT(time.Now()))

		} else {
			query.Where(coupon.StateEQ(state))
		}
	}

	return query.Order(coupon.ByValidEndTime(sql.OrderAsc())).All(ctx)
}

func (r *Order) GetOrderExtendFlight(ctx context.Context, orderId int) (*ent.OrderExtendFlight, error) {
	return r.db.MainDB().OrderExtendFlight.Query().Where(orderextendflight.OrderIDEQ(orderId)).First(ctx)
}

func (r *Order) GetCouponByNo(ctx context.Context, couponNo string) (*ent.Coupon, error) {
	return r.db.MainDB().Coupon.Query().Where(coupon.CouponNoEQ(couponNo)).First(ctx)
}

func (r *Order) UpdateCouponUsed(ctx context.Context, couponId int, orderId int) (*ent.Coupon, error) {
	return r.db.MainDB().Coupon.UpdateOneID(couponId).
		Where(coupon.StateEQ(fieldstate.CouponState_Pending)).
		SetBindOrderID(orderId).
		SetState(fieldstate.CouponState_Used).
		Save(ctx)
}

func (r *Order) UpdateCouponUnused(ctx context.Context, couponId int, orderId int) (*ent.Coupon, error) {
	return r.db.MainDB().Coupon.UpdateOneID(couponId).
		Where(coupon.StateEQ(fieldstate.CouponState_Used)).
		Where(coupon.BindOrderIDEQ(orderId)).
		SetState(fieldstate.CouponState_Pending).
		ClearBindOrderID().
		Save(ctx)
}

func (r *Order) GetOrderExtendFlights(ctx context.Context, req *GetOrderExtendFlights) ([]*ent.OrderExtendFlight, error) {
	query := r.db.MainDB().OrderExtendFlight.Query().Where(orderextendflight.FlightIDEQ(req.FlightId))
	if len(req.StartStopIndex) > 0 {
		query.Where(orderextendflight.StartStopIndexIn(req.StartStopIndex...))
	}
	if len(req.EndStopIndex) > 0 {
		query.Where(orderextendflight.EndStopIndexIn(req.EndStopIndex...))
	}
	return query.All(ctx)
}

func (r *Order) GetOrders(ctx context.Context, req *GetOrders) ([]*ent.Order, error) {
	query := r.db.MainDB().Order.Query().Where(order.IDIn(req.OrderIds...))
	if len(req.OrderStates) > 0 {
		query.Where(order.OrderStateIn(req.OrderStates...))
	}
	return query.All(ctx)
}

func (r *Order) GetPois(ctx context.Context, poiIds []int) ([]*ent.Poi, error) {
	return r.db.MainDB().Poi.Query().Where(poi.IDIn(poiIds...)).All(ctx)
}

func (r *Order) GetOrderAppeal(ctx context.Context, appealId int) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.Get(ctx, appealId)
}

func (r *Order) CreateOrderAppeal(ctx context.Context, req *ent.OrderAppeal) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.Create().
		SetScenicAreaID(req.ScenicAreaID).
		SetUserID(req.UserID).
		SetOrderID(req.OrderID).
		SetOrderNo(req.OrderNo).
		SetType(req.Type).
		SetEndStopID(req.EndStopID).
		SetEndStopIndex(req.EndStopIndex).
		SetEndStopImageID(req.EndStopImageID).
		SetState(req.State).
		SetRefundAmount(req.RefundAmount).
		SetUserComment(req.UserComment).
		SetReviewComment(req.ReviewComment).
		SetNillableRefundTime(req.RefundTime).
		SetNillableReviewTime(req.ReviewTime).
		Save(ctx)
}

func (r *Order) GetPendingReviewOrderAppeal(ctx context.Context, orderId int) (*ent.OrderAppeal, error) {
	orderAppeal, err := r.db.MainDB().OrderAppeal.Query().
		Where(orderappeal.OrderIDEQ(orderId)).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}

	return orderAppeal, err
}

func (r *Order) UpdateOrderAppealCanceled(ctx context.Context, appealId int) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		SetState(fieldstate.OrderAppealState_Canceled).
		Save(ctx)
}

func (r *Order) UpdateOrderAppealFinish(ctx context.Context, appealId int, reviewResult bool, reviewComment string) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		SetState(util.IfThen(reviewResult, fieldstate.OrderAppealState_Success, fieldstate.OrderAppealState_Failed)).
		SetReviewComment(reviewComment).
		Save(ctx)
}

func (r *Order) UpdateOrderAppealPendingRefund(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		SetState(fieldstate.OrderAppealState_PendingRefund).
		SetReviewTime(time.Now()).
		SetReviewComment(reviewComment).
		Save(ctx)
}

func (r *Order) UpdateOrderAppealFailed(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		SetState(fieldstate.OrderAppealState_Failed).
		SetReviewTime(time.Now()).
		SetReviewComment(reviewComment).
		Save(ctx)
}

func (r *Order) UpdateOrderAppealSuccess(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingReview)).
		SetState(fieldstate.OrderAppealState_Success).
		SetReviewTime(time.Now()).
		SetReviewComment(reviewComment).
		Save(ctx)
}

func (r *Order) UpdateOrderAppealRefunded(ctx context.Context, appealId int, refundAmount int, refundTime time.Time) (*ent.OrderAppeal, error) {
	return r.db.MainDB().OrderAppeal.UpdateOneID(appealId).
		Where(orderappeal.StateEQ(fieldstate.OrderAppealState_PendingRefund)).
		SetState(fieldstate.OrderAppealState_Success).
		SetRefundAmount(refundAmount).
		SetRefundTime(refundTime).
		Save(ctx)
}

func (r *Order) GetOrderAppealList(ctx context.Context, req *GetOrderAppealList) (int, []*ent.OrderAppeal, error) {
	query := r.db.MainDB().OrderAppeal.Query().Where(orderappeal.UserIDEQ(int(req.UserId)))
	if req.State > 0 {
		query.Where(orderappeal.StateEQ(int(req.State)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	appeals, err := query.Order(orderappeal.ByID(sql.OrderDesc())).
		Offset(int(req.Offset)).
		Limit(int(req.Limit)).
		All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, appeals, nil
}

func (r *Order) UpdateOrderExtendFlightEndStopId(ctx context.Context, orderExtendFlightId int, endStopId int, endStopIndex int) (*ent.OrderExtendFlight, error) {
	return r.db.MainDB().OrderExtendFlight.UpdateOneID(orderExtendFlightId).
		SetEndStopID(endStopId).
		SetEndStopIndex(endStopIndex).
		Save(ctx)
}

func (r *Order) UpdateOrderBillingCumulativeStops(ctx context.Context, orderBillingId int, cumulateStops int) (*ent.OrderBilling, error) {
	return r.db.MainDB().OrderBilling.UpdateOneID(orderBillingId).
		SetCumulativeStop(cumulateStops).
		Save(ctx)
}

func (r *Order) CreateCoupon(ctx context.Context, req *ent.Coupon) (*ent.Coupon, error) {
	return r.db.MainDB().Coupon.Create().
		SetNillableScenicAreaID(req.ScenicAreaID).
		SetName(req.Name).
		SetCouponNo(req.CouponNo).
		SetUserID(req.UserID).
		SetLimitAmount(req.LimitAmount).
		SetCouponAmount(req.CouponAmount).
		SetState(req.State).
		SetValidStartTime(req.ValidStartTime).
		SetValidEndTime(req.ValidEndTime).
		Save(ctx)
}
