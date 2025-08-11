package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
)

type ITaskRepo interface {
	AddQueueTask(ctx context.Context, id int, ts time.Time) error
	GetPendingTasks(ctx context.Context) ([]*ent.Task, error)
	GetQueueTasks(ctx context.Context, ts int64, limit int64) ([]int, error)
	DeleteQueueTask(ctx context.Context, id int) error
	GetTask(ctx context.Context, id int) (*ent.Task, error)
	DelayQueueTask(ctx context.Context, id int, delayTime time.Time) error

	UpdateTaskSuccess(ctx context.Context, id int) error
	UpdateTaskFailed(ctx context.Context, req *UpdateTaskFailed) error
	UpdateTaskRetry(ctx context.Context, req *UpdateTaskRetry) error

	AddOrderRefundTask(ctx context.Context, orderID int, remark string) error
	AddOrderTimeoutAbortCheckTask(ctx context.Context, orderID int, ts time.Duration) error

	GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error)
	GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error)
	GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error)

	GetLoginUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error)
	GetRegisterUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error)
	GetOrderUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error)

	GetCarsOfScenicArea(ctx context.Context, scenicAreaID int) ([]*ent.Car, error)
	GetCarStatsHourly(ctx context.Context, scenicAreaID int, carID int, yearl int, monthl int, dayl int, hourl int) (*ent.StatsHourlyCar, error)
	GetCarStatsHourlyPrevious(ctx context.Context, scenicAreaID int, carID int, ltime time.Time) (*ent.StatsHourlyCar, error)

	AddCarStatsHourly(ctx context.Context, carstats *ent.StatsHourlyCar) (*ent.StatsHourlyCar, error)
	GetCarCumulateStats(ctx context.Context, deviceId string) (*ent.CarCumulative, error)

	GetScenicAreaCarHourlyStats(ctx context.Context, scenicAreaId int, year int, month int, day int) ([]*ent.StatsHourlyCar, error)

	AddCarDailyStats(ctx context.Context, carStatsDaily *ent.StatsDailyCar) (*ent.StatsDailyCar, error)
	AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error)
	AddScenicAreaHourlyStats(ctx context.Context, hourlyStats *ent.StatsHourlyScenicArea) (*ent.StatsHourlyScenicArea, error)
	AddDailyStats(ctx context.Context, dailyStats *ent.StatsDaily) (*ent.StatsDaily, error)

	GetAllCarState(ctx context.Context) (map[string]*cache.CarState, error)
	GetCarState(ctx context.Context, deviceID string) (*cache.CarState, error)
	SetCarState(ctx context.Context, deviceID string, carState *cache.CarState) error
	IncrCarCumulativeTime(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, sec float32) error

	GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error)
	GetFirstHourStats(ctx context.Context) (*ent.StatsHourlyCar, error)

	GetAllOrdersBefore(ctx context.Context, stime time.Time) ([]*ent.Order, error)

	GetScenicAreaStatsHourlyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsHourlyScenicArea, error)
	GetScenicAreaHourlyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*StatsScenicAreaTemp, error)
	UpdateScenicAreaHourlyAutoStats(ctx context.Context, id int, stats *StatsScenicAreaTemp) error

	GetScenicAreaStatsDailyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsDailyScenicArea, error)
	GetScenicAreaDailyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*StatsScenicAreaTemp, error)
	UpdateScenicAreaDailyAutoStats(ctx context.Context, id int, stats *StatsScenicAreaTemp) error

	GetPendingOrderSharings(ctx context.Context, lastSharingId int) ([]*ent.OrderSharing, error)
	CheckExistsPendingOrderRefund(ctx context.Context, orderId int) (bool, error)
	GetOrder(ctx context.Context, id int) (*ent.Order, error)

	GetCarsConnected(ctx context.Context) ([]string, error)
	SetYokeeCarDetail(ctx context.Context, deviceId string, detail *cache.YokeeCarDetail) error
	GetCarExtendYokee(ctx context.Context, carId int) (*ent.CarExtendYokee, error)
	GetPoiExtendYokees(ctx context.Context, poiIds []int) ([]*ent.PoiExtendYokee, error)

	GetCarSeatTable(ctx context.Context, deviceId string) ([]bool, error)
}

type UpdateTaskFailed struct {
	TaskID int
	ErrMsg string
}

type UpdateTaskRetry struct {
	TaskID   int
	ErrMsg   string
	NextTime time.Time
}

type FinishOrdersStats struct {
	UseMileageMeter int64 `json:"use_mileage_meter"`
	UseTimeSecond   int64 `json:"use_time_second"`
	OrderAmount     int64 `json:"order_amount"`
}

type StatsScenicAreaTemp struct {
	OperationManualDuration float32 `json:"operation_manual_duration,omitempty"`
	OperationAutoDuration   float32 `json:"operation_auto_duration,omitempty"`
	MaintainManualDuration  float32 `json:"maintain_manual_duration,omitempty"`
	MaintainAutoDuration    float32 `json:"maintain_auto_duration,omitempty"`
}
