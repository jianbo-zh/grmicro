package repo

import (
	"context"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/influxdb"

	"github.com/go-kratos/kratos/v2/log"
)

type IParkMapRepo interface {
	GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error)
	GetPois(ctx context.Context, scenicAreaID int, levels []int) ([]*ent.Poi, error)
	GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error)
	GetFilesByIDs(ctx context.Context, ids []int) ([]*ent.File, error)
	GetCarsByIDs(ctx context.Context, ids []int) ([]*ent.Car, error)
	GetMapVersion(ctx context.Context, scenicAreaID int, version string) (*ent.MapVersion, error)
	GetMapVersionNewest(ctx context.Context, scenicAreaID int) (*ent.MapVersion, error)
	GetMapVersions(ctx context.Context, scenicAreaIDs []int, name string, offset int, limit int) (int, []*ent.MapVersion, error)

	CreateMapVersion(ctx context.Context, req *ent.MapVersion) (*ent.MapVersion, error)
}

type ParkMapRepo struct {
	mysql    *database.Database
	redis    *cache.Cache
	influxdb *influxdb.InfluxDB
	log      *log.Helper
}

func NewParkMapRepo(mysql *database.Database, redis *cache.Cache, influxdb *influxdb.InfluxDB, logger log.Logger) IParkMapRepo {
	return &ParkMapRepo{
		mysql:    mysql,
		redis:    redis,
		influxdb: influxdb,
		log:      log.NewHelper(logger),
	}
}

func (r *ParkMapRepo) GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error) {
	return r.mysql.GetScenicArea(ctx, id)
}

func (r *ParkMapRepo) GetPois(ctx context.Context, scenicAreaID int, levels []int) ([]*ent.Poi, error) {
	return r.mysql.GetScenicAreaPois(ctx, scenicAreaID, levels)
}

func (r *ParkMapRepo) GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error) {
	return r.mysql.GetScenicAreaMap(ctx, scenicAreaID)
}

func (r *ParkMapRepo) GetFilesByIDs(ctx context.Context, ids []int) ([]*ent.File, error) {
	return r.mysql.GetFilesByIDs(ctx, ids)
}

func (r *ParkMapRepo) GetCarsByIDs(ctx context.Context, ids []int) ([]*ent.Car, error) {
	return r.mysql.GetCarsByIDs(ctx, ids)
}

func (r *ParkMapRepo) GetMapVersion(ctx context.Context, scenicAreaID int, version string) (*ent.MapVersion, error) {
	return r.mysql.GetMapVersion(ctx, scenicAreaID, version)
}

func (r *ParkMapRepo) GetMapVersionNewest(ctx context.Context, scenicAreaID int) (*ent.MapVersion, error) {
	return r.mysql.GetMapVersionNewest(ctx, scenicAreaID)
}

func (r *ParkMapRepo) CreateMapVersion(ctx context.Context, req *ent.MapVersion) (*ent.MapVersion, error) {
	return r.mysql.CreateMapVersion(ctx, req)
}

func (r *ParkMapRepo) GetMapVersions(ctx context.Context, scenicAreaIDs []int, name string, offset int, limit int) (int, []*ent.MapVersion, error) {
	return r.mysql.GetMapVersions(ctx, scenicAreaIDs, name, offset, limit)
}
