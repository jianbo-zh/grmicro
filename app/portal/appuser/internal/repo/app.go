package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/appversion"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
)

type App struct {
	db    *database.Database
	cache *cache.Cache
	log   *log.Helper
}

func NewAppRepo(db *database.Database, cache *cache.Cache, logger log.Logger) IAppRepo {
	return &App{
		db:    db,
		cache: cache,
		log:   log.NewHelper(logger),
	}
}

func (r *App) Tx(ctx context.Context) (IAppRepo, error) {
	txdb, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	return &App{
		db:    txdb,
		cache: r.cache,
		log:   r.log,
	}, nil
}

func (r *App) Rollback() error {
	return r.db.Rollback()
}

func (r *App) Commit() error {
	return r.db.Commit()
}

func (r *App) GetLatestVersion(ctx context.Context, req *GetLatestVersionReq) (*ent.AppVersion, error) {
	return r.db.MainDB().AppVersion.Query().
		Where(appversion.PlatformEQ(req.Platform)).
		Where(appversion.AppNameEQ(req.AppName)).
		Where(appversion.StateIn(req.States...)).
		Where(appversion.PublishTimeLTE(time.Now())).
		Order(appversion.ByID(sql.OrderDesc())).
		First(ctx)
}
