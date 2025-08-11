package repo

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/carcumulative"
	"grmicro/pkg/data/database/ent/carextendyokee"
	"grmicro/pkg/data/database/ent/order"
	"grmicro/pkg/data/database/ent/orderrefund"
	"grmicro/pkg/data/database/ent/ordersharing"
	"grmicro/pkg/data/database/ent/poiextendyokee"
	"grmicro/pkg/data/database/ent/statsdailyscenicarea"
	"grmicro/pkg/data/database/ent/statshourlycar"
	"grmicro/pkg/data/database/ent/statshourlyscenicarea"
	"grmicro/pkg/data/database/ent/task"
	"grmicro/pkg/data/database/ent/user"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

type TaskRepo struct {
	mysql *database.Database
	redis *cache.Cache
	log   *log.Helper
}

func NewTaskRepo(mysql *database.Database, redis *cache.Cache, logger log.Logger) ITaskRepo {
	return &TaskRepo{
		mysql: mysql,
		redis: redis,
		log:   log.NewHelper(logger),
	}
}

func (repo *TaskRepo) AddOrderRefundTask(ctx context.Context, orderID int, remark string) error {
	startTime := time.Now().Add(1 * time.Second)
	task, err := repo.mysql.MainDB().Task.Create().
		SetType(fieldtype.TaskType_OrderRefund).
		SetRelID(orderID).
		SetRelData(remark).
		SetStartTime(startTime).
		SetNextTime(startTime).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("task create error: %w", err)
	}

	err = repo.redis.Client().ZAdd(ctx, "taskjob", &redis.Z{
		Score:  float64(startTime.UnixMilli()),
		Member: task.ID,
	}).Err()
	if err != nil {
		return fmt.Errorf("redis.zadd error: %w", err)
	}

	return nil
}

func (repo *TaskRepo) AddOrderTimeoutAbortCheckTask(ctx context.Context, orderID int, ts time.Duration) error {
	startTime := time.Now().Add(ts)
	task, err := repo.mysql.MainDB().Task.Create().
		SetType(fieldtype.TaskType_OrderTimeoutAbortCheck).
		SetRelID(orderID).
		SetRelData(nil).
		SetStartTime(startTime).
		SetNextTime(startTime).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("task create error: %w", err)
	}

	err = repo.redis.Client().ZAdd(ctx, "taskjob", &redis.Z{
		Score:  float64(startTime.UnixMilli()),
		Member: task.ID,
	}).Err()
	if err != nil {
		return fmt.Errorf("redis.zadd error: %w", err)
	}

	return nil
}

func (repo *TaskRepo) GetPendingTasks(ctx context.Context) ([]*ent.Task, error) {
	return repo.mysql.MainDB().Task.Query().
		Where(task.StateEQ(fieldstate.TaskState_Pending)).
		All(ctx)
}

func (repo *TaskRepo) AddQueueTask(ctx context.Context, id int, taskTime time.Time) error {
	return repo.redis.AddTaskQueue(ctx, id, taskTime)
}

func (repo *TaskRepo) GetQueueTasks(ctx context.Context, ts int64, limit int64) ([]int, error) {
	result, err := repo.redis.Client().ZRangeByScore(ctx, "taskjob", &redis.ZRangeBy{
		Min:    "0",
		Max:    strconv.FormatInt(ts, 10),
		Offset: 0,
		Count:  limit,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("client.ZRangeByScore error: %w", err)
	}

	var ids []int
	for _, val := range result {
		id, err := strconv.Atoi(val)
		if err != nil {
			return nil, fmt.Errorf("strconv.Atoi error: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func (repo *TaskRepo) DelayQueueTask(ctx context.Context, id int, delayTime time.Time) error {
	return repo.redis.Client().ZAddXX(ctx, "taskjob", &redis.Z{
		Score:  float64(delayTime.UnixMilli()),
		Member: strconv.Itoa(id),
	}).Err()
}

func (repo *TaskRepo) DeleteQueueTask(ctx context.Context, id int) error {
	return repo.redis.Client().ZRem(ctx, "taskjob", id).Err()
}

func (repo *TaskRepo) GetTask(ctx context.Context, id int) (*ent.Task, error) {
	return repo.mysql.MainDB().Task.Get(ctx, id)
}

func (repo *TaskRepo) UpdateTaskSuccess(ctx context.Context, id int) error {
	return repo.mysql.MainDB().Task.UpdateOneID(id).
		SetState(fieldstate.TaskState_Success).
		SetErrorMsg("").
		AddTryTimes(1).
		Exec(ctx)
}

func (repo *TaskRepo) UpdateTaskFailed(ctx context.Context, req *UpdateTaskFailed) error {
	errmsg := []rune(req.ErrMsg)
	if len(errmsg) > 200 {
		errmsg = errmsg[:200]
	}
	return repo.mysql.MainDB().Task.UpdateOneID(req.TaskID).
		SetState(fieldstate.TaskState_Failed).
		SetErrorMsg(string(errmsg)).
		AddTryTimes(1).
		Exec(ctx)
}

func (repo *TaskRepo) UpdateTaskRetry(ctx context.Context, req *UpdateTaskRetry) error {
	errmsg := []rune(req.ErrMsg)
	if len(errmsg) > 200 {
		errmsg = errmsg[:200]
	}

	return repo.mysql.MainDB().Task.UpdateOneID(req.TaskID).
		SetState(fieldstate.TaskState_Retry).
		SetErrorMsg(string(errmsg)).
		SetNextTime(req.NextTime).
		AddTryTimes(1).
		Exec(ctx)
}

func (repo *TaskRepo) GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error) {
	return repo.mysql.MainDB().ScenicArea.Query().All(ctx)
}

func (repo *TaskRepo) GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return repo.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.CreateTimeGTE(startTime)).
		Where(order.CreateTimeLT(endTime)).
		Where(order.IsTestOrderEQ(false)).
		All(ctx)
}

func (repo *TaskRepo) GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return repo.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.OrderStateIn(fieldstate.OrderState_Completed, fieldstate.OrderState_Cancelled)).
		Where(order.FinishTimeGTE(startTime)).
		Where(order.FinishTimeLT(endTime)).
		Where(order.IsTestOrderEQ(false)).
		All(ctx)
}

func (repo *TaskRepo) GetLoginUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return repo.mysql.MainDB().User.Query().
		Where(user.ScenicAreaIDEQ(scenicAreaID)).
		Where(user.LoginTimeGTE(startTime)).
		Where(user.LoginTimeLT(endTime)).
		Select(user.FieldID).
		Ints(ctx)
}

func (repo *TaskRepo) GetRegisterUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return repo.mysql.MainDB().User.Query().
		Where(user.ScenicAreaIDEQ(scenicAreaID)).
		Where(user.CreateTimeGTE(startTime)).
		Where(user.CreateTimeLT(endTime)).
		Select(user.FieldID).
		Ints(ctx)
}

func (repo *TaskRepo) GetOrderUserIds(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]int, error) {
	return repo.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.CreateTimeGTE(startTime)).
		Where(order.CreateTimeLT(endTime)).
		Where(order.IsTestOrderEQ(false)).
		Unique(true).
		Select(order.FieldUserID).
		Ints(ctx)
}

func (repo *TaskRepo) GetCarsOfScenicArea(ctx context.Context, scenicAreaID int) ([]*ent.Car, error) {
	return repo.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaID)).
		Where(car.RegisterTimeNotNil()).
		All(ctx)
}

func (repo *TaskRepo) GetCarStatsHourly(ctx context.Context, scenicAreaID int, carID int, year int, month int, day int, hour int) (*ent.StatsHourlyCar, error) {
	return repo.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDEQ(scenicAreaID)).
		Where(statshourlycar.CarIDEQ(carID)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day)).
		Where(statshourlycar.HEQ(hour)).
		First(ctx)
}

func (repo *TaskRepo) GetCarStatsHourlyPrevious(ctx context.Context, scenicAreaID int, carID int, ltime time.Time) (*ent.StatsHourlyCar, error) {
	return repo.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDEQ(scenicAreaID)).
		Where(statshourlycar.CarIDEQ(carID)).
		Where(statshourlycar.StatsTimeLT(ltime)).
		Order(statshourlycar.ByStatsTime(sql.OrderDesc())).
		First(ctx)
}

func (repo *TaskRepo) AddCarStatsHourly(ctx context.Context, carstats *ent.StatsHourlyCar) (*ent.StatsHourlyCar, error) {
	return repo.mysql.MainDB().StatsHourlyCar.Create().
		SetScenicAreaID(carstats.ScenicAreaID).
		SetCarID(carstats.CarID).
		SetY(carstats.Y).
		SetM(carstats.M).
		SetD(carstats.D).
		SetH(carstats.H).
		SetWeek(carstats.Week).
		SetWeekday(carstats.Weekday).
		SetPeriod(carstats.Period).
		SetOrderCountCreate(carstats.OrderCountCreate).
		SetOrderCountFinish(carstats.OrderCountFinish).
		SetOrderCountCancel(carstats.OrderCountCancel).
		SetOrderAmount(carstats.OrderAmount).
		SetOrderDuration(carstats.OrderDuration).
		SetOrderMileage(carstats.OrderMileage).
		SetOrderScore(carstats.OrderScore).
		SetCumulativeOperationLockDuration(carstats.CumulativeOperationLockDuration).
		SetCumulativeOperationManualDuration(carstats.CumulativeOperationManualDuration).
		SetCumulativeOperationAutoDuration(carstats.CumulativeOperationAutoDuration).
		SetCumulativeOperationFaultDuration(carstats.CumulativeOperationFaultDuration).
		SetCumulativeOperationLockTimes(carstats.CumulativeOperationLockTimes).
		SetCumulativeOperationManualTimes(carstats.CumulativeOperationManualTimes).
		SetCumulativeOperationAutoTimes(carstats.CumulativeOperationAutoTimes).
		SetCumulativeOperationFaultTimes(carstats.CumulativeOperationFaultTimes).
		SetCumulativeOperationManualMileage(carstats.CumulativeOperationManualMileage).
		SetCumulativeOperationAutoMileage(carstats.CumulativeOperationAutoMileage).
		SetCumulativeMaintainLockDuration(carstats.CumulativeMaintainLockDuration).
		SetCumulativeMaintainManualDuration(carstats.CumulativeMaintainManualDuration).
		SetCumulativeMaintainAutoDuration(carstats.CumulativeMaintainAutoDuration).
		SetCumulativeMaintainRemoteDuration(carstats.CumulativeMaintainRemoteDuration).
		SetCumulativeMaintainFaultDuration(carstats.CumulativeMaintainFaultDuration).
		SetCumulativeMaintainLockTimes(carstats.CumulativeMaintainLockTimes).
		SetCumulativeMaintainManualTimes(carstats.CumulativeMaintainManualTimes).
		SetCumulativeMaintainAutoTimes(carstats.CumulativeMaintainAutoTimes).
		SetCumulativeMaintainRemoteTimes(carstats.CumulativeMaintainRemoteTimes).
		SetCumulativeMaintainFaultTimes(carstats.CumulativeMaintainFaultTimes).
		SetCumulativeMaintainManualMileage(carstats.CumulativeMaintainManualMileage).
		SetCumulativeMaintainAutoMileage(carstats.CumulativeMaintainAutoMileage).
		SetCumulativeMaintainRemoteMileage(carstats.CumulativeMaintainRemoteMileage).
		SetCumulativeAlarmTimes(carstats.CumulativeAlarmTimes).
		SetOperationLockDuration(carstats.OperationLockDuration).
		SetOperationManualDuration(carstats.OperationManualDuration).
		SetOperationAutoDuration(carstats.OperationAutoDuration).
		SetOperationFaultDuration(carstats.OperationFaultDuration).
		SetOperationLockTimes(carstats.OperationLockTimes).
		SetOperationManualTimes(carstats.OperationManualTimes).
		SetOperationAutoTimes(carstats.OperationAutoTimes).
		SetOperationFaultTimes(carstats.OperationFaultTimes).
		SetOperationManualMileage(carstats.OperationManualMileage).
		SetOperationAutoMileage(carstats.OperationAutoMileage).
		SetMaintainLockDuration(carstats.MaintainLockDuration).
		SetMaintainManualDuration(carstats.MaintainManualDuration).
		SetMaintainAutoDuration(carstats.MaintainAutoDuration).
		SetMaintainRemoteDuration(carstats.MaintainRemoteDuration).
		SetMaintainFaultDuration(carstats.MaintainFaultDuration).
		SetMaintainLockTimes(carstats.MaintainLockTimes).
		SetMaintainManualTimes(carstats.MaintainManualTimes).
		SetMaintainAutoTimes(carstats.MaintainAutoTimes).
		SetMaintainRemoteTimes(carstats.MaintainRemoteTimes).
		SetMaintainFaultTimes(carstats.MaintainFaultTimes).
		SetMaintainManualMileage(carstats.MaintainManualMileage).
		SetMaintainAutoMileage(carstats.MaintainAutoMileage).
		SetMaintainRemoteMileage(carstats.MaintainRemoteMileage).
		SetAlarmTimes(carstats.AlarmTimes).
		SetStatsTime(carstats.StatsTime).
		Save(ctx)
}

func (repo *TaskRepo) GetCarCumulateStats(ctx context.Context, deviceId string) (*ent.CarCumulative, error) {
	return repo.mysql.MainDB().CarCumulative.Query().
		Where(carcumulative.DeviceIDEQ(deviceId)).
		First(ctx)
}

func (repo *TaskRepo) GetScenicAreaCarHourlyStats(ctx context.Context, scenicAreaId int, year int, month int, day int) ([]*ent.StatsHourlyCar, error) {
	return repo.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDEQ(scenicAreaId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day)).
		All(ctx)
}

func (repo *TaskRepo) AddCarDailyStats(ctx context.Context, carStatsDaily *ent.StatsDailyCar) (*ent.StatsDailyCar, error) {
	return repo.mysql.MainDB().StatsDailyCar.Create().
		SetScenicAreaID(carStatsDaily.ScenicAreaID).
		SetCarID(carStatsDaily.CarID).
		SetY(carStatsDaily.Y).
		SetM(carStatsDaily.M).
		SetD(carStatsDaily.D).
		SetWeek(carStatsDaily.Week).
		SetWeekday(carStatsDaily.Weekday).
		SetPeriod(carStatsDaily.Period).
		SetOrderCountCreate(carStatsDaily.OrderCountCreate).
		SetOrderCountFinish(carStatsDaily.OrderCountFinish).
		SetOrderCountCancel(carStatsDaily.OrderCountCancel).
		SetOrderAmount(carStatsDaily.OrderAmount).
		SetOrderDuration(carStatsDaily.OrderDuration).
		SetOrderMileage(carStatsDaily.OrderMileage).
		SetOrderScore(carStatsDaily.OrderScore).
		SetOperationLockDuration(carStatsDaily.OperationLockDuration).
		SetOperationManualDuration(carStatsDaily.OperationManualDuration).
		SetOperationAutoDuration(carStatsDaily.OperationAutoDuration).
		SetOperationFaultDuration(carStatsDaily.OperationFaultDuration).
		SetOperationLockTimes(carStatsDaily.OperationLockTimes).
		SetOperationManualTimes(carStatsDaily.OperationManualTimes).
		SetOperationAutoTimes(carStatsDaily.OperationAutoTimes).
		SetOperationFaultTimes(carStatsDaily.OperationFaultTimes).
		SetOperationManualMileage(carStatsDaily.OperationManualMileage).
		SetOperationAutoMileage(carStatsDaily.OperationAutoMileage).
		SetMaintainLockDuration(carStatsDaily.MaintainLockDuration).
		SetMaintainManualDuration(carStatsDaily.MaintainManualDuration).
		SetMaintainAutoDuration(carStatsDaily.MaintainAutoDuration).
		SetMaintainRemoteDuration(carStatsDaily.MaintainRemoteDuration).
		SetMaintainFaultDuration(carStatsDaily.MaintainFaultDuration).
		SetMaintainLockTimes(carStatsDaily.MaintainLockTimes).
		SetMaintainManualTimes(carStatsDaily.MaintainManualTimes).
		SetMaintainAutoTimes(carStatsDaily.MaintainAutoTimes).
		SetMaintainRemoteTimes(carStatsDaily.MaintainRemoteTimes).
		SetMaintainFaultTimes(carStatsDaily.MaintainFaultTimes).
		SetMaintainManualMileage(carStatsDaily.MaintainManualMileage).
		SetMaintainAutoMileage(carStatsDaily.MaintainAutoMileage).
		SetMaintainRemoteMileage(carStatsDaily.MaintainRemoteMileage).
		SetAlarmTimes(carStatsDaily.AlarmTimes).
		SetStatsTime(carStatsDaily.StatsTime).
		Save(ctx)
}

func (repo *TaskRepo) AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error) {
	return repo.mysql.MainDB().StatsDailyScenicArea.Create().
		SetScenicAreaID(dailyStats.ScenicAreaID).
		SetY(dailyStats.Y).
		SetM(dailyStats.M).
		SetD(dailyStats.D).
		SetWeek(dailyStats.Week).
		SetWeekday(dailyStats.Weekday).
		SetPeriod(dailyStats.Period).
		SetUserCountLogin(dailyStats.UserCountLogin).
		SetUserCountRegister(dailyStats.UserCountRegister).
		SetUserCountOrder(dailyStats.UserCountOrder).
		SetUserCountLoginorder(dailyStats.UserCountLoginorder).
		SetOrderCountCreate(dailyStats.OrderCountCreate).
		SetOrderCountFinish(dailyStats.OrderCountFinish).
		SetOrderCountCancel(dailyStats.OrderCountCancel).
		SetOrderAmount(dailyStats.OrderAmount).
		SetOrderDuration(dailyStats.OrderDuration).
		SetOrderMileage(dailyStats.OrderMileage).
		SetCarCountDeploy(dailyStats.CarCountDeploy).
		SetCarCountOperation(dailyStats.CarCountOperation).
		SetCarOperationManualDuration(dailyStats.CarOperationManualDuration).
		SetCarOperationAutoDuration(dailyStats.CarOperationAutoDuration).
		SetCarOperationNormalDuration(dailyStats.CarOperationNormalDuration).
		SetCarOperationFaultDuration(dailyStats.CarOperationFaultDuration).
		SetCarOperationMileage(dailyStats.CarOperationMileage).
		SetCarOperationFaultTimes(dailyStats.CarOperationFaultTimes).
		SetCarMaintainManualDuration(dailyStats.CarMaintainManualDuration).
		SetCarMaintainAutoDuration(dailyStats.CarMaintainAutoDuration).
		SetCarMaintainNormalDuration(dailyStats.CarMaintainNormalDuration).
		SetCarMaintainFaultDuration(dailyStats.CarMaintainFaultDuration).
		SetCarMaintainMileage(dailyStats.CarMaintainMileage).
		SetCarMaintainFaultTimes(dailyStats.CarMaintainFaultTimes).
		SetCarAlarmTimes(dailyStats.CarAlarmTimes).
		SetStatsTime(dailyStats.StatsTime).
		Save(ctx)
}

func (repo *TaskRepo) AddDailyStats(ctx context.Context, dailyStats *ent.StatsDaily) (*ent.StatsDaily, error) {
	return repo.mysql.MainDB().StatsDaily.Create().
		SetScenicAreaID(dailyStats.ScenicAreaID).
		SetY(dailyStats.Y).
		SetYm(dailyStats.Ym).
		SetYmd(dailyStats.Ymd).
		SetOrderAmount(dailyStats.OrderAmount).
		SetOrderCount(dailyStats.OrderCount).
		SetOrderDuration(dailyStats.OrderDuration).
		SetOrderDistance(dailyStats.OrderDistance).
		SetRegisterUserCount(dailyStats.RegisterUserCount).
		SetOrderUserCount(dailyStats.OrderUserCount).
		SetOperationCarCount(dailyStats.OperationCarCount).
		SetOperationCarDuration(dailyStats.OperationCarDuration).
		Save(ctx)
}

func (repo *TaskRepo) AddScenicAreaHourlyStats(ctx context.Context, hourlyStats *ent.StatsHourlyScenicArea) (*ent.StatsHourlyScenicArea, error) {
	return repo.mysql.MainDB().StatsHourlyScenicArea.Create().
		SetScenicAreaID(hourlyStats.ScenicAreaID).
		SetY(hourlyStats.Y).
		SetM(hourlyStats.M).
		SetD(hourlyStats.D).
		SetH(hourlyStats.H).
		SetWeek(hourlyStats.Week).
		SetWeekday(hourlyStats.Weekday).
		SetPeriod(hourlyStats.Period).
		SetUserCountLogin(hourlyStats.UserCountLogin).
		SetUserCountRegister(hourlyStats.UserCountRegister).
		SetUserCountOrder(hourlyStats.UserCountOrder).
		SetOrderCountCreate(hourlyStats.OrderCountCreate).
		SetOrderCountFinish(hourlyStats.OrderCountFinish).
		SetOrderCountCancel(hourlyStats.OrderCountCancel).
		SetOrderAmount(hourlyStats.OrderAmount).
		SetOrderDuration(hourlyStats.OrderDuration).
		SetOrderMileage(hourlyStats.OrderMileage).
		SetCarCountDeploy(hourlyStats.CarCountDeploy).
		SetCarCountOperation(hourlyStats.CarCountOperation).
		SetCarOperationManualDuration(hourlyStats.CarOperationManualDuration).
		SetCarOperationAutoDuration(hourlyStats.CarOperationAutoDuration).
		SetCarOperationNormalDuration(hourlyStats.CarOperationNormalDuration).
		SetCarOperationFaultDuration(hourlyStats.CarOperationFaultDuration).
		SetCarOperationMileage(hourlyStats.CarOperationMileage).
		SetCarOperationFaultTimes(hourlyStats.CarOperationFaultTimes).
		SetCarMaintainManualDuration(hourlyStats.CarMaintainManualDuration).
		SetCarMaintainAutoDuration(hourlyStats.CarMaintainAutoDuration).
		SetCarMaintainNormalDuration(hourlyStats.CarMaintainNormalDuration).
		SetCarMaintainFaultDuration(hourlyStats.CarMaintainFaultDuration).
		SetCarMaintainMileage(hourlyStats.CarMaintainMileage).
		SetCarMaintainFaultTimes(hourlyStats.CarMaintainFaultTimes).
		SetCarAlarmTimes(hourlyStats.CarAlarmTimes).
		SetStatsTime(hourlyStats.StatsTime).
		Save(ctx)
}

func (repo *TaskRepo) GetAllCarState(ctx context.Context) (map[string]*cache.CarState, error) {
	return repo.redis.GetAllCarState(ctx)
}

func (repo *TaskRepo) GetCarState(ctx context.Context, deviceID string) (*cache.CarState, error) {
	return repo.redis.GetCarState(ctx, deviceID)
}

func (repo *TaskRepo) SetCarState(ctx context.Context, deviceID string, carState *cache.CarState) error {
	return repo.redis.SetCarState(ctx, deviceID, carState)
}

func (r *TaskRepo) IncrCarCumulativeTime(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, sec float32) error {
	return r.mysql.IncrCarCumulativeTime(ctx, carID, deviceID, drivingState, sec)
}

func (r *TaskRepo) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return r.mysql.GetCarByDeviceID(ctx, deviceId)
}

func (r *TaskRepo) GetFirstHourStats(ctx context.Context) (*ent.StatsHourlyCar, error) {
	return r.mysql.MainDB().StatsHourlyCar.Query().
		Order(statshourlycar.ByStatsTime(sql.OrderAsc())).
		First(ctx)
}

func (r *TaskRepo) GetAllOrdersBefore(ctx context.Context, stime time.Time) ([]*ent.Order, error) {
	return r.mysql.MainDB().Order.Query().
		Where(order.CreateTimeLT(stime)).
		Where(order.IsTestOrderEQ(false)).
		Order(order.ByCreateTime(sql.OrderAsc())).
		All(ctx)
}

func (r *TaskRepo) GetScenicAreaStatsHourlyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsHourlyScenicArea, error) {
	return r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.StatsTimeGTE(stime)).
		Order(statshourlyscenicarea.ByStatsTime(sql.OrderAsc())).
		All(ctx)
}

func (r *TaskRepo) GetScenicAreaHourlyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*StatsScenicAreaTemp, error) {
	var stats []*StatsScenicAreaTemp

	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDEQ(scenicAreaId)).
		Where(statshourlycar.StatsTimeEQ(stime)).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoDuration), "operation_auto_duration"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainManualDuration), "maintain_manual_duration"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainAutoDuration), "maintain_auto_duration"),
		).
		Scan(ctx, &stats)

	return stats[0], err
}

func (r *TaskRepo) UpdateScenicAreaHourlyAutoStats(ctx context.Context, id int, stats *StatsScenicAreaTemp) error {
	return r.mysql.MainDB().StatsHourlyScenicArea.UpdateOneID(id).
		SetCarOperationManualDuration(stats.OperationManualDuration).
		SetCarOperationAutoDuration(stats.OperationAutoDuration).
		SetCarMaintainManualDuration(stats.MaintainManualDuration).
		SetCarMaintainAutoDuration(stats.MaintainAutoDuration).
		Exec(ctx)
}

func (r *TaskRepo) GetScenicAreaStatsDailyAfter(ctx context.Context, stime time.Time) ([]*ent.StatsDailyScenicArea, error) {
	return r.mysql.MainDB().StatsDailyScenicArea.Query().
		Where(statsdailyscenicarea.StatsTimeGTE(stime)).
		Order(statsdailyscenicarea.ByStatsTime(sql.OrderAsc())).
		All(ctx)
}

func (r *TaskRepo) GetScenicAreaDailyAutoStats(ctx context.Context, scenicAreaId int, stime time.Time) (*StatsScenicAreaTemp, error) {
	var stats []*StatsScenicAreaTemp

	err := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDEQ(scenicAreaId)).
		Where(statshourlyscenicarea.StatsTimeGTE(stime)).
		Where(statshourlyscenicarea.StatsTimeLT(stime.AddDate(0, 0, 1))).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationAutoDuration), "operation_auto_duration"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarMaintainManualDuration), "maintain_manual_duration"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarMaintainAutoDuration), "maintain_auto_duration"),
		).
		Scan(ctx, &stats)

	return stats[0], err
}

func (r *TaskRepo) UpdateScenicAreaDailyAutoStats(ctx context.Context, id int, stats *StatsScenicAreaTemp) error {
	return r.mysql.MainDB().StatsDailyScenicArea.UpdateOneID(id).
		SetCarOperationManualDuration(stats.OperationManualDuration).
		SetCarOperationAutoDuration(stats.OperationAutoDuration).
		SetCarMaintainManualDuration(stats.MaintainManualDuration).
		SetCarMaintainAutoDuration(stats.MaintainAutoDuration).
		Exec(ctx)
}

func (r *TaskRepo) GetPendingOrderSharings(ctx context.Context, lastSharingId int) ([]*ent.OrderSharing, error) {
	return r.mysql.MainDB().OrderSharing.Query().
		Where(ordersharing.IDGT(lastSharingId)).
		Where(ordersharing.StateEQ(fieldstate.OrderSharingState_Pending)).
		All(ctx)
}

func (r *TaskRepo) CheckExistsPendingOrderRefund(ctx context.Context, orderId int) (bool, error) {
	return r.mysql.MainDB().OrderRefund.Query().
		Where(orderrefund.OrderIDEQ(orderId)).
		Where(orderrefund.StateEQ(fieldstate.OrderRefundState_Pending)).
		Exist(ctx)
}

func (r *TaskRepo) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return r.mysql.MainDB().Order.Get(ctx, id)
}

func (r *TaskRepo) GetCarsConnected(ctx context.Context) ([]string, error) {
	return r.redis.GetCarsConnected(ctx)
}

func (r *TaskRepo) SetYokeeCarDetail(ctx context.Context, deviceId string, detail *cache.YokeeCarDetail) error {
	return r.redis.SetYokeeCarDetail(ctx, deviceId, detail)
}

func (r *TaskRepo) GetCarExtendYokee(ctx context.Context, carId int) (*ent.CarExtendYokee, error) {
	return r.mysql.MainDB().CarExtendYokee.Query().Where(carextendyokee.CarIDEQ(carId)).First(ctx)
}

func (r *TaskRepo) GetPoiExtendYokees(ctx context.Context, poiIds []int) ([]*ent.PoiExtendYokee, error) {
	return r.mysql.MainDB().PoiExtendYokee.Query().Where(poiextendyokee.PoiIDIn(poiIds...)).All(ctx)
}

func (r *TaskRepo) GetCarSeatTable(ctx context.Context, deviceId string) ([]bool, error) {
	return r.redis.GetCarSeatTable(ctx, deviceId)
}
