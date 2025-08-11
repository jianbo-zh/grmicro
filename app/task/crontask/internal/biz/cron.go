package biz

import (
	"context"
	"grmicro/app/task/crontask/internal/repo"
	"time"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/metadatac"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type CronBiz struct {
	grpcc   grpcc.IClient
	handler *TaskHandler

	repo repo.ITaskRepo
	log  *log.Helper

	yokeeVehicleName  map[string]string
	yokeeVehicleState map[string]*VehicleState
}

type VehicleState struct {
	DispatchId int
	Status     string
	// YokeeStopId int
	YokeeStopIndex int
}

func NewCronBiz(grpcc grpcc.IClient, handler *TaskHandler, repo repo.ITaskRepo, logger log.Logger) *CronBiz {
	return &CronBiz{
		grpcc:             grpcc,
		handler:           handler,
		repo:              repo,
		log:               log.NewHelper(logger),
		yokeeVehicleName:  make(map[string]string),
		yokeeVehicleState: make(map[string]*VehicleState),
	}
}

// GetScenicAreas 景区列表
func (biz *CronBiz) GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error) {
	return biz.repo.GetScenicAreas(ctx)
}

func (biz *CronBiz) GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return biz.repo.GetScenicAreaCreatedOrders(ctx, scenicAreaID, startTime, endTime)
}

func (biz *CronBiz) GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return biz.repo.GetScenicAreaClosedOrders(ctx, scenicAreaID, startTime, endTime)
}

func (biz *CronBiz) GetLoginUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return biz.repo.GetLoginUserIds(ctx, scenicAreaID, startTime, endTime)
}

func (biz *CronBiz) GetRegisterUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return biz.repo.GetRegisterUserIds(ctx, scenicAreaID, startTime, endTime)
}

func (biz *CronBiz) GetOrderUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return biz.repo.GetOrderUserIds(ctx, scenicAreaID, startTime, endTime)
}

func (biz *CronBiz) GetCarsOfScenicArea(ctx context.Context, scenicAreaID int) ([]*ent.Car, error) {
	return biz.repo.GetCarsOfScenicArea(ctx, scenicAreaID)
}

func (biz *CronBiz) GetCarStatsHourly(ctx context.Context, scenicAreaID int, carID int, year int, month int, day int, hour int) (*ent.StatsHourlyCar, error) {
	return biz.repo.GetCarStatsHourly(ctx, scenicAreaID, carID, year, month, day, hour)
}

func (biz *CronBiz) GetCarStatsHourlyPrevious(ctx context.Context, scenicAreaID int, carID int, ltime time.Time) (*ent.StatsHourlyCar, error) {
	return biz.repo.GetCarStatsHourlyPrevious(ctx, scenicAreaID, carID, ltime)
}

func (biz *CronBiz) GetCarCumulateStats(ctx context.Context, deviceID string) (*ent.CarCumulative, error) {
	return biz.repo.GetCarCumulateStats(ctx, deviceID)
}

func (biz *CronBiz) AddCarStatsHourly(ctx context.Context, carstats *ent.StatsHourlyCar) (*ent.StatsHourlyCar, error) {
	return biz.repo.AddCarStatsHourly(ctx, carstats)
}

func (biz *CronBiz) GetScenicAreaCarHourlyStats(ctx context.Context, scenicAreaID int, year int, month int, day int) ([]*ent.StatsHourlyCar, error) {
	return biz.repo.GetScenicAreaCarHourlyStats(ctx, scenicAreaID, year, month, day)
}

func (biz *CronBiz) AddCarDailyStats(ctx context.Context, carStatsDaily *ent.StatsDailyCar) (*ent.StatsDailyCar, error) {
	return biz.repo.AddCarDailyStats(ctx, carStatsDaily)
}

func (biz *CronBiz) AddDailyStats(ctx context.Context, dailyStats *ent.StatsDaily) (*ent.StatsDaily, error) {
	return biz.repo.AddDailyStats(ctx, dailyStats)
}

func (biz *CronBiz) AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error) {
	return biz.repo.AddScenicAreaDailyStats(ctx, dailyStats)
}

func (biz *CronBiz) AddScenicAreaHourlyStats(ctx context.Context, hourlyStats *ent.StatsHourlyScenicArea) (*ent.StatsHourlyScenicArea, error) {
	return biz.repo.AddScenicAreaHourlyStats(ctx, hourlyStats)
}

func (biz *CronBiz) GetAllCarState(ctx context.Context) (map[string]*cache.CarState, error) {
	return biz.repo.GetAllCarState(ctx)
}

func (biz *CronBiz) SetCarState(ctx context.Context, deviceId string, carState *cache.CarState) error {
	return biz.repo.SetCarState(ctx, deviceId, carState)
}

func (biz *CronBiz) GetCarState(ctx context.Context, deviceId string) (*cache.CarState, error) {
	return biz.repo.GetCarState(ctx, deviceId)
}

func (biz *CronBiz) IncrCarCumulativeTime(ctx context.Context, carId int, deviceId string, drivingState fieldstate.DrivingState, sec float32) error {
	return biz.repo.IncrCarCumulativeTime(ctx, carId, deviceId, drivingState, sec)
}

func (biz *CronBiz) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return biz.repo.GetCarByDeviceID(ctx, deviceId)
}

func (biz *CronBiz) GetFirstHourStats(ctx context.Context) (*ent.StatsHourlyCar, error) {
	return biz.repo.GetFirstHourStats(ctx)
}

func (biz *CronBiz) GetAllOrdersBefore(ctx context.Context, stime time.Time) ([]*ent.Order, error) {
	return biz.repo.GetAllOrdersBefore(ctx, stime)
}

func (biz *CronBiz) GetScenicAreaStatsHourlyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsHourlyScenicArea, error) {
	return biz.repo.GetScenicAreaStatsHourlyAfter(ctx, stime)
}

func (biz *CronBiz) GetScenicAreaHourlyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*repo.StatsScenicAreaTemp, error) {
	return biz.repo.GetScenicAreaHourlyAutoStats(ctx, scenicAreaId, stime)
}

func (biz *CronBiz) UpdateScenicAreaHourlyAutoStats(ctx context.Context, id int, stats *repo.StatsScenicAreaTemp) error {
	return biz.repo.UpdateScenicAreaHourlyAutoStats(ctx, id, stats)
}

func (biz *CronBiz) GetScenicAreaStatsDailyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsDailyScenicArea, error) {
	return biz.repo.GetScenicAreaStatsDailyAfter(ctx, stime)
}

func (biz *CronBiz) GetScenicAreaDailyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*repo.StatsScenicAreaTemp, error) {
	return biz.repo.GetScenicAreaDailyAutoStats(ctx, scenicAreaId, stime)
}

func (biz *CronBiz) UpdateScenicAreaDailyAutoStats(ctx context.Context, id int, stats *repo.StatsScenicAreaTemp) error {
	return biz.repo.UpdateScenicAreaDailyAutoStats(ctx, id, stats)
}

func (biz *CronBiz) GetPendingOrderSharings(ctx context.Context, lastSharingId int) ([]*ent.OrderSharing, error) {
	return biz.repo.GetPendingOrderSharings(ctx, lastSharingId)
}

func (biz *CronBiz) CheckExistsPendingOrderRefund(ctx context.Context, orderId int) (bool, error) {
	return biz.repo.CheckExistsPendingOrderRefund(ctx, orderId)
}

func (biz *CronBiz) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return biz.repo.GetOrder(ctx, id)
}

func (biz *CronBiz) operatorContext(ctx context.Context) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_TASK_SYSTEM,
		Role:     zzzV1.Operator_ROLE_TASK_SYSTEM,
		UserId:   0,
		ClientIp: "",
	})
}
