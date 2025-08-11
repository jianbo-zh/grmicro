package biz

import (
	"context"
	repo "grmicro/app/micro/carauth/internal/repo"

	"grmicro/pkg/data/database/ent"

	"github.com/go-kratos/kratos/v2/log"
)

type CarAuthBiz struct {
	repo repo.ICarAuth
	log  *log.Helper
}

func NewCarAuthBiz(repo repo.ICarAuth, logger log.Logger) *CarAuthBiz {
	return &CarAuthBiz{repo: repo, log: log.NewHelper(logger)}
}

func (b *CarAuthBiz) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return b.repo.GetCarByDeviceID(ctx, deviceId)
}

func (b *CarAuthBiz) GetOrder(ctx context.Context, orderId int) (*ent.Order, error) {
	return b.repo.GetOrder(ctx, orderId)
}

func (b *CarAuthBiz) GetDevops(ctx context.Context, userId int) (*ent.OperationUser, error) {
	return b.repo.GetDevops(ctx, userId)
}

func (b *CarAuthBiz) GetAdmin(ctx context.Context, userId int) (*ent.Account, error) {
	return b.repo.GetAdmin(ctx, userId)
}

func (b *CarAuthBiz) GetCarUseRights(ctx context.Context, deviceID string) ([]byte, error) {
	return b.repo.GetCarUseRights(ctx, deviceID)
}

func (b *CarAuthBiz) SetCarUseRights(ctx context.Context, deviceID string, userRights []byte) error {
	return b.repo.SetCarUseRights(ctx, deviceID, userRights)
}
