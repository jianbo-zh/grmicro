package repo

import (
	"context"
	"fmt"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/carsmodelsgroups"
	"grmicro/pkg/data/database/ent/carsmodelsgroupsparams"
	"grmicro/pkg/data/database/ent/order"
	"grmicro/pkg/data/database/ent/scenicarea"
	"grmicro/pkg/data/database/fieldstate"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
)

type Devops struct {
	db    *database.Database
	cache *cache.Cache
	log   *log.Helper
}

// NewDevopsRepo .
func NewDevopsRepo(db *database.Database, cache *cache.Cache, logger log.Logger) DevopsRepo {
	return &Devops{
		db:    db,
		cache: cache,
		log:   log.NewHelper(logger),
	}
}

// GetCar
func (repo *Devops) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return repo.db.GetCar(ctx, id)
}

// GetCarModel
func (repo *Devops) GetCarModel(ctx context.Context, modelId int) (*ent.CarsModels, error) {
	return repo.db.MainDB().CarsModels.Get(ctx, modelId)
}

// GetCarByDeviceID
func (repo *Devops) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	return repo.db.GetCarByDeviceID(ctx, deviceID)
}

// GetOrder
func (repo *Devops) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return repo.db.GetOrder(ctx, id)
}

// GetDevopsUser
func (repo *Devops) GetDevopsUser(ctx context.Context, id int) (*ent.OperationUser, error) {
	return repo.db.GetDevopsUser(ctx, id)
}

// GetDevopsUserByOpenID
func (repo *Devops) GetDevopsUserByOpenID(ctx context.Context, openID string) (*ent.OperationUser, error) {
	return repo.db.GetDevopsUserByOpenID(ctx, openID)
}

// GetDevopsUserByPhone
func (repo *Devops) GetDevopsUserByPhone(ctx context.Context, phone string) (*ent.OperationUser, error) {
	return repo.db.GetDevopsUserByPhone(ctx, phone)
}

// GetScenicArea
func (repo *Devops) GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error) {
	return repo.db.MainDB().ScenicArea.Get(ctx, scenicAreaID)
}

func (repo *Devops) GetScenicAreas(ctx context.Context, scenicAreaIDs []int) ([]*ent.ScenicArea, error) {
	return repo.db.MainDB().ScenicArea.Query().Where(scenicarea.IDIn(scenicAreaIDs...)).All(ctx)
}

// GetScenicAreaCars
func (repo *Devops) GetScenicAreaCars(ctx context.Context, scenicAreaID int, deviceID string) ([]*ent.Car, error) {
	return repo.db.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaID)).
		Where(car.DeviceIDContains(deviceID)).
		Order(car.ByEmergencyState(sql.OrderDesc()), car.ByID(sql.OrderDesc())).
		All(ctx)
}

// GetScenicAreaOrders
func (repo *Devops) GetScenicAreaOrders(ctx context.Context, scenicAreaID int, startTime time.Time, endTime time.Time) ([]*ent.Order, error) {
	return repo.db.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.CreateTimeGTE(startTime)).
		Where(order.CreateTimeLT(endTime)).
		All(ctx)
}

// GetScenicAreaFinishOrders
func (repo *Devops) GetScenicAreaFinishOrders(ctx context.Context, scenicAreaID int, startTime time.Time, endTime time.Time) ([]*ent.Order, error) {
	return repo.db.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.OrderStateEQ(fieldstate.OrderState_Completed)).
		Where(order.FinishTimeGTE(startTime)).
		Where(order.FinishTimeLT(endTime)).
		All(ctx)
}

// GetModelGroups
func (repo *Devops) GetModelGroups(ctx context.Context, modelID int) ([]*ent.CarsModelsGroups, error) {
	return repo.db.MainDB().CarsModelsGroups.Query().
		Where(carsmodelsgroups.ModelIDEQ(modelID)).
		All(ctx)
}

// GetModelGroupParamsByGroupIDs
func (repo *Devops) GetModelGroupParamsByGroupIDs(ctx context.Context, groupIDs []int) ([]*ent.CarsModelsGroupsParams, error) {
	return repo.db.MainDB().CarsModelsGroupsParams.Query().
		Where(carsmodelsgroupsparams.GroupIDIn(groupIDs...)).
		All(ctx)
}

// GetOrderList
func (repo *Devops) GetOrderList(ctx context.Context, req *GetOrderList) (int, []*ent.Order, error) {
	query := repo.db.MainDB().Order.Query().Where(order.ScenicAreaIDEQ(req.ScenicAreaID))
	if len(req.States) > 0 {
		query.Where(order.OrderStateIn(req.States...))
	}
	if len(req.OrderNo) > 0 {
		query.Where(order.OrderNoContains(req.OrderNo))
	}
	if req.CarID > 0 {
		query.Where(order.CarIDEQ(req.CarID))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	orders, err := query.Order(order.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, orders, nil
}

// UpdateDevopsUserOpenID
func (repo *Devops) UpdateDevopsUserOpenID(ctx context.Context, id int, openID string) (*ent.OperationUser, error) {
	return repo.db.UpdateDevopsUserOpenID(ctx, id, openID)
}

// UpdateDevopsUser
func (repo *Devops) UpdateDevopsUser(ctx context.Context, req *UpdateDevopsUser) (*ent.OperationUser, error) {
	update := repo.db.MainDB().OperationUser.UpdateOneID(req.ID)
	if req.Username != "" {
		update.SetUsername(req.Username)
	}
	if req.AvatarURL != "" {
		update.SetAvatarURL(req.AvatarURL)
	}
	if req.Phone != "" {
		update.SetPhone(req.Phone)
	}
	return update.Save(ctx)
}

// UpdateDevopsUserPassword
func (repo *Devops) UpdateDevopsUserPassword(ctx context.Context, id int, passwd string) (*ent.OperationUser, error) {
	return repo.db.UpdateDevopsUserPassword(ctx, id, passwd)
}
