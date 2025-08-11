package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/database/ent"
)

type DevopsRepo interface {
	GetCar(ctx context.Context, id int) (*ent.Car, error)
	GetCarModel(ctx context.Context, modelId int) (*ent.CarsModels, error)
	GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error)
	GetOrder(ctx context.Context, id int) (*ent.Order, error)
	GetDevopsUser(ctx context.Context, id int) (*ent.OperationUser, error)
	GetDevopsUserByOpenID(ctx context.Context, openID string) (*ent.OperationUser, error)
	GetDevopsUserByPhone(ctx context.Context, phone string) (*ent.OperationUser, error)
	GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error)
	GetScenicAreas(ctx context.Context, scenicAreaIDs []int) ([]*ent.ScenicArea, error)
	GetScenicAreaCars(ctx context.Context, scenicAreaID int, deviceID string) ([]*ent.Car, error)
	GetScenicAreaOrders(ctx context.Context, scenicAreaID int, startTime time.Time, endTime time.Time) ([]*ent.Order, error)
	GetScenicAreaFinishOrders(ctx context.Context, scenicAreaID int, startTime time.Time, endTime time.Time) ([]*ent.Order, error)
	GetModelGroups(ctx context.Context, modelID int) ([]*ent.CarsModelsGroups, error)
	GetModelGroupParamsByGroupIDs(ctx context.Context, groupIDs []int) ([]*ent.CarsModelsGroupsParams, error)
	GetOrderList(ctx context.Context, req *GetOrderList) (int, []*ent.Order, error)

	UpdateDevopsUserOpenID(ctx context.Context, id int, openID string) (*ent.OperationUser, error)
	UpdateDevopsUser(ctx context.Context, req *UpdateDevopsUser) (*ent.OperationUser, error)
	UpdateDevopsUserPassword(ctx context.Context, id int, passwd string) (*ent.OperationUser, error)
}

type UpdateDevopsUser struct {
	ID        int
	Username  string
	Phone     string
	AvatarURL string
}

type GetOrderList struct {
	ScenicAreaID int
	States       []int
	OrderNo      string
	CarID        int
	Offset       int
	Limit        int
}
