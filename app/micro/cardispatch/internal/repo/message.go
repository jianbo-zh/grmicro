package repo

import (
	"context"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	"github.com/go-kratos/kratos/v2/log"
)

type IMessageRepo interface {
	CreateAppPush(ctx context.Context, user string, title string, content string) (*ent.AppPush, error)
	UpdateAppPushSuccess(ctx context.Context, appPushId int, remark string) error
	UpdateAppPushFailed(ctx context.Context, appPushId int, remark string) error

	GetUser(ctx context.Context, userID int) (*ent.User, error)
	GetCar(ctx context.Context, carID int) (*ent.Car, error)
}

type MessageRepo struct {
	mysql *database.Database
	redis *cache.Cache
	log   *log.Helper
}

func NewMessageRepo(mysql *database.Database, redis *cache.Cache, logger log.Logger) IMessageRepo {
	return &MessageRepo{
		mysql: mysql,
		redis: redis,
		log:   log.NewHelper(logger),
	}
}

func (r *MessageRepo) CreateAppPush(ctx context.Context, user string, title string, content string) (*ent.AppPush, error) {
	return r.mysql.MainDB().AppPush.Create().
		SetUser(user).
		SetTitle(title).
		SetContent(content).
		SetState(fieldstate.AppPushState_Pending).
		Save(ctx)
}

func (r *MessageRepo) UpdateAppPushSuccess(ctx context.Context, appPushId int, remark string) error {
	return r.mysql.MainDB().AppPush.UpdateOneID(appPushId).
		SetState(fieldstate.AppPushState_Success).
		SetRemark(remark).
		Exec(ctx)
}

func (r *MessageRepo) UpdateAppPushFailed(ctx context.Context, appPushId int, remark string) error {
	return r.mysql.MainDB().AppPush.UpdateOneID(appPushId).
		SetState(fieldstate.AppPushState_Failed).
		SetRemark(remark).
		Exec(ctx)
}

func (r *MessageRepo) GetUser(ctx context.Context, userID int) (*ent.User, error) {
	return r.mysql.GetUser(ctx, userID)
}

func (r *MessageRepo) GetCar(ctx context.Context, carID int) (*ent.Car, error) {
	return r.mysql.GetCar(ctx, carID)
}
