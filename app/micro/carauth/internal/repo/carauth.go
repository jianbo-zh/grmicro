package repo

import (
	"context"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
)

type ICarAuth interface {
	GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error)
	GetOrder(ctx context.Context, orderId int) (*ent.Order, error)
	GetDevops(ctx context.Context, userId int) (*ent.OperationUser, error)
	GetAdmin(ctx context.Context, userId int) (*ent.Account, error)
	GetCarUseRights(ctx context.Context, deviceID string) ([]byte, error)
	SetCarUseRights(ctx context.Context, deviceID string, userRights []byte) error
}

type CarAuth struct {
	db    *database.Database
	cache *cache.Cache
}

func NewCarAuth(db *database.Database, cache *cache.Cache) ICarAuth {
	return &CarAuth{db: db, cache: cache}
}

func (c *CarAuth) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return c.db.MainDB().Car.Query().Where(car.DeviceIDEQ(deviceId)).First(ctx)
}

func (c *CarAuth) GetOrder(ctx context.Context, orderId int) (*ent.Order, error) {
	return c.db.MainDB().Order.Get(ctx, orderId)
}

func (c *CarAuth) GetDevops(ctx context.Context, userId int) (*ent.OperationUser, error) {
	return c.db.MainDB().OperationUser.Get(ctx, userId)
}

func (c *CarAuth) GetAdmin(ctx context.Context, userId int) (*ent.Account, error) {
	return c.db.MainDB().Account.Get(ctx, userId)
}

func (c *CarAuth) GetCarUseRights(ctx context.Context, deviceID string) ([]byte, error) {
	return c.cache.GetCarUseRights(ctx, deviceID)
}

func (c *CarAuth) SetCarUseRights(ctx context.Context, deviceID string, userRights []byte) error {
	return c.cache.SetCarUseRights(ctx, deviceID, userRights)
}
