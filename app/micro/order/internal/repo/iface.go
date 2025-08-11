package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"
)

type IOrderRepo interface {
	// 支持事务
	Tx(ctx context.Context) (IOrderRepo, error)
	Rollback() error
	Commit() error

	GetUser(ctx context.Context, id int) (*ent.User, error)

	GetCar(ctx context.Context, id int) (*ent.Car, error)
	GetModel(ctx context.Context, id int) (*ent.CarsModels, error)
	GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error)
	GetChargeStrategy(ctx context.Context, scenicAreaID int, modelID int, mode fieldtype.BillingStrategyMode) (*ent.BillingStrategy, error)
	GetUserOngoingOrder(ctx context.Context, userID int) (*ent.Order, error)
	GetOrder(ctx context.Context, id int) (*ent.Order, error)
	GetOrderList(ctx context.Context, req *GetOrderList) (int, []*ent.Order, error)
	GetOrderRefund(ctx context.Context, id int) (*ent.OrderRefund, error)
	GetOrderSharing(ctx context.Context, id int) (*ent.OrderSharing, error)
	GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error)
	GetOrderRefundByRefundNo(ctx context.Context, refundNo string) (*ent.OrderRefund, error)

	GetOrderBillingByOrderID(ctx context.Context, orderID int) (*ent.OrderBilling, error)
	GetOrderRefundByOrderID(ctx context.Context, orderID int) (*ent.OrderRefund, error)

	GetEnableProfitReceivers(ctx context.Context, scenicAreaID int) ([]*ent.ProfitReceiver, error)

	CreateOrder(ctx context.Context, req *ent.Order) (*ent.Order, error)
	CreateOrderBilling(ctx context.Context, req *ent.OrderBilling) (*ent.OrderBilling, error)
	CreateOrderRefund(ctx context.Context, req *ent.OrderRefund) (*ent.OrderRefund, error)
	CreateOrderSharing(ctx context.Context, req *ent.OrderSharing) (*ent.OrderSharing, error)
	CreateOrderFlight(ctx context.Context, req *ent.OrderExtendFlight) (*ent.OrderExtendFlight, error)
	UpdateOrderBillingStart(ctx context.Context, id int) (*ent.OrderBilling, error)
	UpdateOrderBillingEnd(ctx context.Context, id int, cumulativeSec int) (*ent.OrderBilling, error)

	AddOrderDepostBill(ctx context.Context, req *AddOrderDepostBill) (*ent.PayTxBill, error)
	AddOrderRefundBill(ctx context.Context, req *AddOrderRefundBill) (*ent.PayTxBill, error)
	AddOrderSharingBill(ctx context.Context, req *AddOrderSharingBill) (*ent.PayTxBill, error)

	UpdateCarBooking(ctx context.Context, carID int, orderID int) (*ent.Car, error)
	UpdateCarUsing(ctx context.Context, carID int, orderID int) (*ent.Car, error)
	UpdateCarIdle(ctx context.Context, carID int, orderID int) (*ent.Car, error)
	UpdateCarIdleOrderFinish(ctx context.Context, carID int, orderID int, orderAmount int, orderDuration int, orderDistance int) (*ent.Car, error)

	UpdateOrderDepositPaid(ctx context.Context, orderID int, txID string, depositTime time.Time) (*ent.Order, error)
	UpdateOrderPendingUseCar(ctx context.Context, orderID int, txID string, depositTime time.Time) (*ent.Order, error)
	UpdateOrderUsingCar(ctx context.Context, orderID int) (*ent.Order, error)

	UpdateOrderPendingRefund(ctx context.Context, req *UpdateOrderPendingRefund) (*ent.Order, error)
	UpdateOrderComplete(ctx context.Context, req *UpdateOrderComplete) (*ent.Order, error)

	UpdateOrderRefundSuccess(ctx context.Context, orderRefundId int, wxRefundID string) (*ent.OrderRefund, error)

	UpdateOrderRefundedComplete(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error)
	UpdateOrderRefundedCancel(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error)
	UpdateOrderRefundAmount(ctx context.Context, orderID int, refundAmount int) (*ent.Order, error)

	UpdateOrderShared(ctx context.Context, sharingID int) (*ent.OrderSharing, error)
	UpdateOrderSharingInitiated(ctx context.Context, sharingID int, sharingAmount int) (*ent.OrderSharing, error)
	UpdateOrderSharingCanceled(ctx context.Context, sharingID int, sharingAmount int) (*ent.OrderSharing, error)

	UpdateOrderEmergency(ctx context.Context, orderID int) (*ent.Order, error)
	UpdateOrderEmergencyCancel(ctx context.Context, orderID int) (*ent.Order, error)
	UpdateCarEmergency(ctx context.Context, carID int, orderID int) (*ent.Car, error)
	UpdateCarEmergencyCancel(ctx context.Context, carID int, orderID int) (*ent.Car, error)

	UpdateOrderCancel(ctx context.Context, req *UpdateOrderCancel) (*ent.Order, error)
	UpdateOrderAbort(ctx context.Context, orderID int, remark string) (*ent.Order, error)
	UpdateOrderPendingRefundWithCancel(ctx context.Context, req *UpdateOrderPendingRefundWithCancel) (*ent.Order, error)

	AddOrderRefundTask(ctx context.Context, taskTime time.Time, orderID int) error
	AddOrderTimeoutAbortCheckTask(ctx context.Context, taskTime time.Time, orderID int) error
	AddOrderExpiredCloseCheckTask(ctx context.Context, taskTime time.Time, orderID int) error
	AddOrderProfitSharingResultTask(ctx context.Context, taskTime time.Time, sharingID int) error

	IncrCarBindOrderCount(ctx context.Context, carID int, count int) error

	CheckExistsOngoingRefund(ctx context.Context, orderId int) (bool, error)
	GetOrderRefundList(ctx context.Context, orderId int) ([]*ent.OrderRefund, error)
	CommentOrder(ctx context.Context, userId int, orderId int, score int, comment string) error

	GetUserCoupons(ctx context.Context, userId int, scenicAreaId int, state int) ([]*ent.Coupon, error)
	GetOrderExtendFlight(ctx context.Context, orderId int) (*ent.OrderExtendFlight, error)
	GetCouponByNo(ctx context.Context, couponNo string) (*ent.Coupon, error)
	UpdateCouponUsed(ctx context.Context, couponId int, orderId int) (*ent.Coupon, error)
	UpdateCouponUnused(ctx context.Context, couponId int, orderId int) (*ent.Coupon, error)
	GetOrderExtendFlights(ctx context.Context, req *GetOrderExtendFlights) ([]*ent.OrderExtendFlight, error)
	GetOrders(ctx context.Context, req *GetOrders) ([]*ent.Order, error)
	GetPois(ctx context.Context, poiIds []int) ([]*ent.Poi, error)
	GetOrderAppeal(ctx context.Context, appealId int) (*ent.OrderAppeal, error)
	CreateOrderAppeal(ctx context.Context, req *ent.OrderAppeal) (*ent.OrderAppeal, error)
	UpdateOrderAppealCanceled(ctx context.Context, appealId int) (*ent.OrderAppeal, error)
	UpdateOrderAppealPendingRefund(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error)
	UpdateOrderAppealFailed(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error)
	UpdateOrderAppealSuccess(ctx context.Context, appealId int, reviewComment string) (*ent.OrderAppeal, error)
	UpdateOrderAppealRefunded(ctx context.Context, appealId int, refundAmount int, refundTime time.Time) (*ent.OrderAppeal, error)
	GetOrderAppealList(ctx context.Context, req *GetOrderAppealList) (int, []*ent.OrderAppeal, error)
	GetPendingReviewOrderAppeal(ctx context.Context, orderId int) (*ent.OrderAppeal, error)

	UpdateOrderExtendFlightEndStopId(ctx context.Context, orderExtendFlightId int, endStopId int, endStopIndex int) (*ent.OrderExtendFlight, error)
	UpdateOrderBillingCumulativeStops(ctx context.Context, orderBillingId int, cumulateStops int) (*ent.OrderBilling, error)
	CreateCoupon(ctx context.Context, coupon *ent.Coupon) (*ent.Coupon, error)
}

type GetOrderAppealList struct {
	UserId int32
	State  int32
	Offset int32
	Limit  int32
}

type GetOrders struct {
	OrderIds    []int
	OrderStates []int
}

type GetOrderExtendFlights struct {
	FlightId       int
	StartStopIndex []int
	EndStopIndex   []int
}

type GetOrderList struct {
	ScenicAreaIds []int
	OrderNo       string
	UserId        int
	Nickname      string
	Phone         string
	CarId         int
	DeviceId      string
	CarName       string
	OrderStates   []int
	DepositState  int
	OrderType     int
	Offset        int
	Limit         int
}

type AddOrderDepostBill struct {
	TxID           string
	OrderID        int
	OrderNo        string
	ScenicAreaID   int
	ScenicAreaName string
	TxAccount      string
	TxAccountName  string
	TxAmount       int64
	Remark         string
	TxTime         time.Time
}

type AddOrderPaymentBill struct {
	TxID           string
	OrderID        int
	OrderNo        string
	ScenicAreaID   int
	ScenicAreaName string
	TxAccount      string
	TxAccountName  string
	TxAmount       int64
	Remark         string
	TxTime         time.Time
}

type AddOrderRefundBill struct {
	TxID           string
	OrderID        int
	OrderNo        string
	ScenicAreaID   int
	ScenicAreaName string
	TxAccount      string
	TxAccountName  string
	TxAmount       int64
	Remark         string
	TxTime         time.Time
}

type AddOrderSharingBill struct {
	TxID           string
	OrderID        int
	OrderNo        string
	ScenicAreaID   int
	ScenicAreaName string
	TxAccount      string
	TxAccountName  string
	TxAmount       int64
	Remark         string
	TxTime         time.Time
}

type UpdateOrderPendingPayment struct {
	OrderID       int
	UserID        int
	OrderAmount   int64 // 订单金额
	PaymentAmount int64 // 支付金额
	Remark        string
}
type UpdateOrderPendingRefund struct {
	OrderID         int
	UserID          int
	OrderAmount     int
	UseTimeSecond   int
	UseMileageMeter int
	Remark          string
}
type UpdateOrderComplete struct {
	OrderID         int
	UserID          int
	OrderAmount     int
	UseTimeSecond   int
	UseMileageMeter int
	Remark          string
}

type UpdateOrderCancel struct {
	OrderID         int
	UseTimeSecond   int
	UseMileageMeter int
	Remark          string
}

type UpdateOrderPendingRefundWithCancel struct {
	OrderID         int
	UseTimeSecond   int
	UseMileageMeter int
	Remark          string
}
