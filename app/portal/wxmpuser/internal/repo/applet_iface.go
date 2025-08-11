package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"
)

type IAppletRepo interface {
	// 支持事务
	Tx(ctx context.Context) (IAppletRepo, error)
	Rollback() error
	Commit() error

	GetUserByUsername(ctx context.Context, username string) (*ent.User, error)
	GetUserByOpenID(ctx context.Context, openID string) (*ent.User, error)
	CreateUser(ctx context.Context, req *CreateUser) (*ent.User, error)
	GetUser(ctx context.Context, id int) (*ent.User, error)
	UpdateUser(ctx context.Context, req *UpdateUser) (*ent.User, error)
	UpdatePassword(ctx context.Context, userID int, passwdhash string) (*ent.User, error)
	UpdateUserScenicArea(ctx context.Context, id int, scenicAreaID int) (*ent.User, error)
	GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error)
	GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error)
	GetPOIs(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error)
	GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error)
	GetPoi(ctx context.Context, id int) (*ent.Poi, error)
	GetAliveCars(ctx context.Context, req *GetCars) ([]*ent.Car, error)
	GetCar(ctx context.Context, id int) (*ent.Car, error)
	GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error)
	GetModel(ctx context.Context, id int) (*ent.CarsModels, error)
	GetChargeStrategy(ctx context.Context, req *GetChargeStrategy) (*ent.BillingStrategy, error)
	GetFile(ctx context.Context, id int) (*ent.File, error)
	GetFiles(ctx context.Context, ids []int) ([]*ent.File, error)
	GetOrder(ctx context.Context, id int) (*ent.Order, error)
	GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error)
	UpdateOrderDepositPaid(ctx context.Context, req *UpdateOrderDepositPaid) (*ent.Order, error)
	UpdateCarBooking(ctx context.Context, req *UpdateCarBooking) (*ent.Car, error)
	UpdateCarIdle(ctx context.Context, req *UpdateCarIdle) (*ent.Car, error)
	FindOrderList(ctx context.Context, req *FindOrderList) (int, []*ent.Order, error)
	GetOrderStats(ctx context.Context, userID int) (*OrderStats, error)

	GetNearbyPOIs(ctx context.Context, deviceID string) ([]cache.PoiDis, error)
	AddFeedback(ctx context.Context, userID int, scenicAreaID int, content string) (*ent.Feedback, error)

	UpdateUserLoginTime(ctx context.Context, id int) error

	GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error)
}

type CreateUser struct {
	Origin    fieldtype.UserOrigin
	OpenID    string
	Nickname  string
	AvatarURL string
}

type UpdateUser struct {
	ID        int
	Nickname  string
	Phone     string
	AvatarURL string
}

type GetCars struct {
	ScenicAreaID int
	State        []int
	UseState     []int
	DrivingState []int
}

type GetChargeStrategy struct {
	ScenicAreaID int
	ModelID      int
}

type UpdateOrderDepositPaid struct {
	OrderID       int
	DepositAmount int64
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

type UpdateCarBooking struct {
	CarID   int
	OrderID int
}

type UpdateCarUsing struct {
	CarID   int
	OrderID int
}

type UpdateCarIdle struct {
	OrderID int
	CarID   int
}

type CancelOrder struct {
	OrderID int
	UserID  int
	Remark  string
}

type EndOrderToPay struct {
	OrderID       int
	UserID        int
	OrderAmount   int64 // 订单金额
	PaymentAmount int64 // 支付金额
	Remark        string
}
type EndOrderToRefund struct {
	OrderID      int
	UserID       int
	OrderAmount  int64
	RefundAmount int64
	Remark       string
}
type EndOrderNoPayNoRefund struct {
	OrderID     int
	UserID      int
	OrderAmount int64
}

type UpdateOrderPaid struct {
	OrderID int
}

type UpdateOrderStateUsingCar struct {
	UserID  int
	OrderID int
}

type UpdateOrderRefunded struct {
	OrderID    int
	OrderState int
}

type UpdateOrderEmergency struct {
	OrderID int
}

type FindOrderList struct {
	UserID int
	States []int
	Offset int
	Limit  int
}

type OrderStats struct {
	DoingCount     int
	RefundingCount int
	FinishCount    int
	CancelCount    int
}
