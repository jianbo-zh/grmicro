package repo

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/util/lonlat"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/schetaskevent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/schema/types"

	"entgo.io/ent/dialect/sql"

	"github.com/go-kratos/kratos/v2/log"
)

type DispatchRepo interface {
	// 支持事务
	Tx(ctx context.Context) (DispatchRepo, error)
	Rollback() error
	Commit() error

	GetCar(ctx context.Context, carID int) (*ent.Car, error)
	GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error)
	AddScheTask(ctx context.Context, task *ent.ScheTask) (*ent.ScheTask, error)
	GetScheTask(ctx context.Context, carId int, taskID int) (*ent.ScheTask, error)
	GetLastScheTask(ctx context.Context, carID int) (*ent.ScheTask, error)
	GetDoingScheTasks(ctx context.Context) ([]*ent.ScheTask, error)
	GetScheTaskEvents(ctx context.Context, req *GetScheTaskEvents) ([]*ent.ScheTaskEvent, error)
	UpdateScheTaskStart(ctx context.Context, taskID int, scheState fieldstate.ScheTaskState, scheAbnormalState fieldstate.ScheTaskAbnormalState, rpath types.RoutingPath) (*ent.ScheTask, error)
	UpdateScheTaskState(ctx context.Context, taskID int, scheState fieldstate.ScheTaskState, scheAbnormalState fieldstate.ScheTaskAbnormalState, remark string, coord *lonlat.Coord) (task *ent.ScheTask, err error)
	UpdateCarDispatchEnd(ctx context.Context, carID int, useState int) (*ent.Car, error)
}

type Dispatch struct {
	db    *database.Database
	cache *cache.Cache
	log   *log.Helper
}

// NewDispatchRepo .
func NewDispatchRepo(db *database.Database, cache *cache.Cache, logger log.Logger) DispatchRepo {
	return &Dispatch{
		db:    db,
		cache: cache,
		log:   log.NewHelper(logger),
	}
}

func (r *Dispatch) Tx(ctx context.Context) (DispatchRepo, error) {
	txdb, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	return &Dispatch{
		db:    txdb,
		cache: r.cache,
		log:   r.log,
	}, nil
}

func (r *Dispatch) Rollback() error {
	return r.db.Rollback()
}

func (r *Dispatch) Commit() error {
	return r.db.Commit()
}

func (d *Dispatch) GetCar(ctx context.Context, carID int) (*ent.Car, error) {
	return d.db.GetCar(ctx, carID)
}

func (d *Dispatch) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	return d.db.GetCarByDeviceID(ctx, deviceID)
}

func (d *Dispatch) AddScheTask(ctx context.Context, task0 *ent.ScheTask) (task *ent.ScheTask, err error) {
	dbTx, err := d.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("db.Begin error: %w", err)
	}
	defer func() {
		if err != nil {
			dbTx.Rollback()
		}
	}()

	task, err = dbTx.AddScheTask(ctx, task0)
	if err != nil {
		return nil, fmt.Errorf("db.AddScheTask error: %w", err)
	}

	// 添加事件
	_, err = dbTx.AddScheTaskEvent(ctx, &ent.ScheTaskEvent{
		ScheTaskID:    task.ID,
		ScenicAreaID:  task.ScenicAreaID,
		CarID:         task.CarID,
		State:         task.State,
		AbnormalState: task.AbnormalState,
		Remark:        "开始调度",
		LonWgs84:      task.StartLon,
		LatWgs84:      task.StartLat,
	})
	if err != nil {
		return nil, fmt.Errorf("db.AddScheTaskEvent error: %w", err)
	}

	// 更新车辆状态：调度中
	_, err = dbTx.UpdateCarDispatching(ctx, task.CarID, task.ID, task.ScheMode)
	if err != nil {
		return nil, fmt.Errorf("db.UpdateCarDispatching error: %w", err)
	}

	if err := dbTx.Commit(); err != nil {
		return nil, fmt.Errorf("db.Commit error: %w", err)
	}

	return task, nil
}

func (d *Dispatch) GetScheTask(ctx context.Context, carId int, taskID int) (*ent.ScheTask, error) {
	return d.db.GetScheTask(ctx, carId, taskID)
}

func (d *Dispatch) GetLastScheTask(ctx context.Context, carID int) (*ent.ScheTask, error) {
	return d.db.GetLastScheTask(ctx, carID)
}
func (d *Dispatch) GetDoingScheTasks(ctx context.Context) ([]*ent.ScheTask, error) {
	return d.db.GetDoingScheTasks(ctx)
}

type GetScheTaskEvents struct {
	ScenicAreaId int
	CarID        int
	ScheTaskID   int
	Limit        int
	LastEventId  int
}

func (d *Dispatch) GetScheTaskEvents(ctx context.Context, req *GetScheTaskEvents) ([]*ent.ScheTaskEvent, error) {
	query := d.db.MainDB().ScheTaskEvent.Query()
	if req.CarID > 0 {
		query.Where(schetaskevent.CarIDEQ(req.CarID))
	}
	if req.ScenicAreaId > 0 {
		query.Where(schetaskevent.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	if req.ScheTaskID > 0 {
		query.Where(schetaskevent.ScheTaskIDEQ(req.ScheTaskID))
	}
	if req.LastEventId > 0 {
		query.Where(schetaskevent.IDLT(req.LastEventId))
	}

	events, err := query.Order(schetaskevent.ByID(sql.OrderDesc())).Limit(req.Limit).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query.All error: %w", err)
	}
	return events, nil
}

func (d *Dispatch) UpdateScheTaskStart(ctx context.Context, taskID int, scheState fieldstate.ScheTaskState, scheAbnormalState fieldstate.ScheTaskAbnormalState, rpath types.RoutingPath) (*ent.ScheTask, error) {
	return d.db.UpdateScheTaskStart(ctx, taskID, scheState, scheAbnormalState, rpath)
}

func (d *Dispatch) UpdateScheTaskState(ctx context.Context, taskID int, scheState fieldstate.ScheTaskState, scheAbnormalState fieldstate.ScheTaskAbnormalState, remark string, coord *lonlat.Coord) (task *ent.ScheTask, err error) {
	dbTx, err := d.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("db.Begin error: %w", err)
	}
	defer func() {
		if err != nil {
			dbTx.Rollback()
		}
	}()

	// 更新状态
	task, err = dbTx.UpdateScheTaskState(ctx, taskID, scheState, scheAbnormalState, remark)
	if err != nil {
		return nil, fmt.Errorf("db.UpdateScheTaskState error: %w", err)
	}

	// 添加事件
	_, err = dbTx.AddScheTaskEvent(ctx, &ent.ScheTaskEvent{
		ScheTaskID:    taskID,
		ScenicAreaID:  task.ScenicAreaID,
		CarID:         task.CarID,
		State:         int(scheState),
		AbnormalState: int(scheAbnormalState),
		LonWgs84:      coord.Lon,
		LatWgs84:      coord.Lat,
		Remark:        remark,
	})
	if err != nil {
		return nil, fmt.Errorf("db.AddScheTaskEvent error: %w", err)
	}

	if err := dbTx.Commit(); err != nil {
		return nil, fmt.Errorf("db.Commit error: %w", err)
	}

	return task, nil
}

func (d *Dispatch) UpdateCarDispatchEnd(ctx context.Context, carID int, useState int) (*ent.Car, error) {
	return d.db.UpdateCarDispatchEnd(ctx, carID, useState)
}
