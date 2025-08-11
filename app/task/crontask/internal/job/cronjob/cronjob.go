package cronjob

import (
	"context"
	"encoding/json"
	"grmicro/app/task/crontask/internal/biz"
	"grmicro/app/task/crontask/internal/conf"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/robfig/cron/v3"
)

type CronJob struct {
	crontab *cron.Cron

	grpcc grpcc.IClient
	biz   *biz.CronBiz
	log   *log.Helper

	// 最后一次订单分润ID
	lastOrderSharingId int

	cache *cache.Cache

	holidayCache map[string]int
}

func NewCronJob(grpcc grpcc.IClient, biz *biz.CronBiz, cache *cache.Cache, logger log.Logger) *CronJob {
	cron := &CronJob{
		crontab: cron.New(cron.WithSeconds()),
		grpcc:   grpcc,
		biz:     biz,
		log:     log.NewHelper(logger),
		cache:   cache,
	}

	go func() {
		// 同步节假日信息
		cron.syncHoliday(time.Now().AddDate(-1, 0, 0).Year())
		cron.syncHoliday(time.Now().Year())
	}()

	return cron
}

func (c *CronJob) Start(ctx context.Context) {
	c.crontab.AddFunc("TZ=Asia/Shanghai 0 * * * * *", c.statsMinutely)
	c.crontab.AddFunc("TZ=Asia/Shanghai 0 1 * * * *", c.statsHourly)
	c.crontab.AddFunc("TZ=Asia/Shanghai 0 30 1 * * *", c.statsDaily)

	c.crontab.AddFunc("TZ=Asia/Shanghai 0 30 0 * * *", c.launchOrderSharing)                                        // 每天凌晨30分发起分润
	c.crontab.AddFunc("TZ=Asia/Shanghai 0 2 0 1 * *", func() { c.syncHoliday(time.Now().AddDate(0, 1, 0).Year()) }) // 每月1号同步下一个月所在年的节假日

	c.crontab.AddFunc("TZ=Asia/Shanghai */2 * * * * *", c.syncYokeeCar)

	c.crontab.Start()
}

func (c *CronJob) syncYokeeCar() {
	c.log.Infof("sync yokee car start")
	err := c.biz.SyncYokeeCar(context.Background())
	if err != nil {
		c.log.Errorf("biz.SyncYokeeCar error: %v", err)
	}
	c.log.Infof("sync yokee car end")
}

type Holiday struct {
	Date   string `json:"date,omitempty"`
	Year   int    `json:"year,omitempty"`
	Month  int    `json:"month,omitempty"`
	Day    int    `json:"day,omitempty"`
	Status int    `json:"status,omitempty"`
}

func (c *CronJob) syncHoliday(year int) {

	cacheFile := "./holiday.cache"
	bs, err := os.ReadFile(cacheFile)
	if err != nil && !os.IsNotExist(err) {
		c.log.Errorf("read holiday.cache error: %v", err)
		return
	}

	cached := make(map[string]int)
	if bs != nil {
		if err := json.Unmarshal(bs, &cached); err != nil {
			c.log.Errorf("json unmarshal error: %v", err)
			return
		}
	}

	// 更新缓存
	c.holidayCache = cached

	req, _ := http.NewRequest("GET", "http://api.haoshenqi.top/holiday", nil)
	q := req.URL.Query()
	q.Set("date", strconv.Itoa(year))
	req.URL.RawQuery = q.Encode()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.log.Errorf("cli.Do req: %s error: %v", req.URL.String(), err)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.log.Errorf("io.ReadAll body error: %v", err)
		return
	}

	var holidays []Holiday
	err = json.Unmarshal(body, &holidays)
	if err != nil {
		c.log.Errorf("json.Unmarshal error: %v", err)
		return
	}

	for _, holiday := range holidays {
		// 0普通工作日1周末双休日2需要补班的工作日3法定节假日
		// 只保存补班和法定节假日
		if holiday.Status == 2 || holiday.Status == 3 {
			cached[holiday.Date] = holiday.Status
		}
	}

	// 更新缓存
	c.holidayCache = cached

	bs2, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		c.log.Errorf("json.Marshal error: %v", err)
		return
	}

	err = os.WriteFile(cacheFile, bs2, 0644)
	if err != nil {
		c.log.Errorf("os.WriteFile error: %v", err)
		return
	}
}

// 发起订单分润
func (c *CronJob) launchOrderSharing() {
	c.log.Info("start launch order sharing")
	ctx := context.Background()
	results, err := c.biz.GetPendingOrderSharings(ctx, c.lastOrderSharingId)
	if err != nil {
		c.log.Errorf("biz.GetPendingOrderSharings error: %w", err)
		return
	}

	ctxg := metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_TASK_SYSTEM,
		Role:     zzzV1.Operator_ROLE_TASK_SYSTEM,
		UserId:   0,
		ClientIp: "",
	})

	for _, val := range results {
		c.log.Debug("handle sharing id: ", val.ID)
		_, err = c.grpcc.CarOrderGrpc().ExecuteOrderSharing(ctxg, &carorderV1.ExecuteOrderSharingRequest{
			SharingId: int32(val.ID),
		})
		if err != nil {
			c.log.Errorf("grpc.ExecuteOrderSharing error: %w", err)
			return
		}
	}
	c.log.Info("end launch order sharing")
}

// 每分钟统计车辆时长
func (c *CronJob) statsMinutely() {

	ctx := context.Background()
	// 获取所有车辆状态统计
	results, err := c.biz.GetAllCarState(ctx)
	if err != nil {
		c.log.Errorf("biz.GetAllCarState error: %w", err)
		return
	}

	for deviceId, carState := range results {
		car, err := c.biz.GetCarByDeviceID(ctx, deviceId)
		if err != nil {
			c.log.Errorf("biz.GetCarByDeviceID error: %w", err)
			continue
		}

		isOnline := time.Since(car.AliveTime) < conf.CarAliveDuration
		if !isOnline {
			c.log.Warnf("car is offline")
			continue
		}

		nowtime := time.Now()
		err = c.biz.SetCarState(ctx, deviceId, &cache.CarState{
			DrivingState:     carState.DrivingState,
			DrivingStateTime: nowtime,
		})
		if err != nil {
			c.log.Errorf("biz.SetCarState error: %w", err)
			continue
		}

		err = c.biz.IncrCarCumulativeTime(ctx,
			car.ID,
			car.DeviceID,
			fieldstate.DrivingState(carState.DrivingState),
			float32(nowtime.Sub(carState.DrivingStateTime).Seconds()),
		)
		if err != nil {
			c.log.Errorf("biz.IncrCarCumulativeTime error: %w", err)
			continue
		}
	}
}

type CarOrderStats struct {
	OrderCountCreate int
	OrderCountFinish int
	OrderCountCancel int
	OrderAmount      int
	OrderDuration    int
	OrderMileage     int
}

func (c *CronJob) statsHourly() {
	ctx := context.Background()

	statsTime := time.Now().Add(-time.Hour)
	year, month, day := statsTime.Date()
	hour, _, _ := statsTime.Clock()

	_, week := statsTime.ISOWeek()
	weekday := int(statsTime.Weekday())
	if weekday == 0 {
		weekday = 7 // 周几
	}
	period := c.getPeriod(statsTime)

	startTime := time.Date(year, month, day, hour, 0, 0, 0, statsTime.Location())
	endTime := startTime.Add(time.Hour)

	statsTimeLast := startTime.Add(-time.Hour)
	yearl, monthl, dayl := statsTimeLast.Date()
	hourl, _, _ := statsTimeLast.Clock()

	scenicAreas, err := c.biz.GetScenicAreas(ctx)
	if err != nil {
		c.log.Errorf("biz.GetScenicAreas error: %v", err)
		return
	}

	// 所有景区
	for _, scenicArea := range scenicAreas {
		carOrders := make(map[int]*CarOrderStats)

		// 统计已创建订单
		orders0, err := c.biz.GetScenicAreaCreatedOrders(ctx, scenicArea.ID, startTime, endTime)
		if err != nil {
			c.log.Errorf("biz.GetScenicAreaCreatedOrders error: %v", err)
			return
		}
		for _, order := range orders0 {
			if _, exists := carOrders[order.CarID]; !exists {
				carOrders[order.CarID] = &CarOrderStats{}
			}
			carOrders[order.CarID].OrderCountCreate += 1
		}

		// 统计结束态订单（已完成/已取消）
		orders1, err := c.biz.GetScenicAreaClosedOrders(ctx, scenicArea.ID, startTime, endTime)
		if err != nil {
			c.log.Errorf("biz.GetScenicAreaClosedOrders error: %v", err)
			return
		}

		for _, order := range orders1 {
			if _, exists := carOrders[order.CarID]; !exists {
				carOrders[order.CarID] = &CarOrderStats{}
			}

			carStats := carOrders[order.CarID]
			if order.OrderState == fieldstate.OrderState_Completed {
				carStats.OrderCountFinish += 1

			} else if order.OrderState == fieldstate.OrderState_Cancelled {
				carStats.OrderCountCancel += 1
			}

			carStats.OrderAmount += order.OrderAmount
			carStats.OrderDuration += order.UseTimeSecond
			carStats.OrderMileage += order.UseMileageMeter
		}

		statsScenicArea := ent.StatsHourlyScenicArea{
			ScenicAreaID: scenicArea.ID,
			Y:            year,
			M:            int(month),
			D:            day,
			H:            hour,
			Week:         week,
			Weekday:      weekday,
			Period:       period,
			StatsTime:    startTime,
		}

		// 统计所有车辆数据
		cars, err := c.biz.GetCarsOfScenicArea(ctx, scenicArea.ID)
		if err != nil {
			c.log.Errorf("biz.GetCarsOfScenicArea error: %v", err)
			return
		}

		for _, car := range cars {
			lastStats, err := c.biz.GetCarStatsHourly(ctx, scenicArea.ID, car.ID, yearl, int(monthl), dayl, hourl)
			if err != nil {
				if ent.IsNotFound(err) {
					lastStats, err = c.biz.GetCarStatsHourlyPrevious(ctx, scenicArea.ID, car.ID, time.Date(yearl, monthl, dayl, hourl, 0, 0, 0, time.Local))
					if err != nil {
						if ent.IsNotFound(err) {
							lastStats = &ent.StatsHourlyCar{}

						} else {
							c.log.Errorf("biz.GetCarStatsHourlyPrevious error: %w", err)
							return
						}
					}

				} else {
					c.log.Errorf("biz.GetCarStatsHourly error: %w", err)
					return
				}
			}

			cumulateStats, err := c.biz.GetCarCumulateStats(ctx, car.DeviceID)
			if err != nil {
				if ent.IsNotFound(err) {
					cumulateStats = &ent.CarCumulative{}
				} else {
					c.log.Errorf("biz.GetCarCumulateStats error: %w", err)
					return
				}
			}

			carOrder := CarOrderStats{}
			if carOrders[car.ID] != nil {
				carOrder = *carOrders[car.ID]
			}

			carStatsCurr := ent.StatsHourlyCar{
				ScenicAreaID:                      car.ScenicAreaID,
				CarID:                             car.ID,
				Y:                                 year,
				M:                                 int(month),
				D:                                 day,
				H:                                 hour,
				Week:                              week,
				Weekday:                           weekday,
				Period:                            period,
				OrderCountCreate:                  carOrder.OrderCountCreate,
				OrderCountFinish:                  carOrder.OrderCountFinish,
				OrderCountCancel:                  carOrder.OrderCountCancel,
				OrderAmount:                       carOrder.OrderAmount,
				OrderDuration:                     carOrder.OrderDuration,
				OrderMileage:                      carOrder.OrderMileage,
				CumulativeOperationLockDuration:   cumulateStats.OperationLockDuration,
				CumulativeOperationManualDuration: cumulateStats.OperationManualDuration,
				CumulativeOperationAutoDuration:   cumulateStats.OperationAutoDuration,
				CumulativeOperationFaultDuration:  cumulateStats.OperationFaultDuration,
				CumulativeOperationLockTimes:      cumulateStats.OperationLockTimes,
				CumulativeOperationManualTimes:    cumulateStats.OperationManualTimes,
				CumulativeOperationAutoTimes:      cumulateStats.OperationAutoTimes,
				CumulativeOperationFaultTimes:     cumulateStats.OperationFaultTimes,
				CumulativeOperationManualMileage:  cumulateStats.OperationManualMileage,
				CumulativeOperationAutoMileage:    cumulateStats.OperationAutoMileage,
				CumulativeMaintainLockDuration:    cumulateStats.MaintainLockDuration,
				CumulativeMaintainManualDuration:  cumulateStats.MaintainManualDuration,
				CumulativeMaintainAutoDuration:    cumulateStats.MaintainAutoDuration,
				CumulativeMaintainRemoteDuration:  cumulateStats.MaintainRemoteDuration,
				CumulativeMaintainFaultDuration:   cumulateStats.MaintainFaultDuration,
				CumulativeMaintainLockTimes:       cumulateStats.MaintainLockTimes,
				CumulativeMaintainManualTimes:     cumulateStats.MaintainManualTimes,
				CumulativeMaintainAutoTimes:       cumulateStats.MaintainAutoTimes,
				CumulativeMaintainRemoteTimes:     cumulateStats.MaintainRemoteTimes,
				CumulativeMaintainFaultTimes:      cumulateStats.MaintainFaultTimes,
				CumulativeMaintainManualMileage:   cumulateStats.MaintainManualMileage,
				CumulativeMaintainAutoMileage:     cumulateStats.MaintainAutoMileage,
				CumulativeMaintainRemoteMileage:   cumulateStats.MaintainRemoteMileage,
				CumulativeAlarmTimes:              cumulateStats.AlarmTimes,
				OperationLockDuration:             util.IfThen(lastStats.ID > 0, cumulateStats.OperationLockDuration-lastStats.CumulativeOperationLockDuration, cumulateStats.OperationLockDuration),
				OperationManualDuration:           util.IfThen(lastStats.ID > 0, cumulateStats.OperationManualDuration-lastStats.CumulativeOperationManualDuration, cumulateStats.OperationManualDuration),
				OperationAutoDuration:             util.IfThen(lastStats.ID > 0, cumulateStats.OperationAutoDuration-lastStats.CumulativeOperationAutoDuration, cumulateStats.OperationAutoDuration),
				OperationFaultDuration:            util.IfThen(lastStats.ID > 0, cumulateStats.OperationFaultDuration-lastStats.CumulativeOperationFaultDuration, cumulateStats.OperationFaultDuration),
				OperationLockTimes:                util.IfThen(lastStats.ID > 0, cumulateStats.OperationLockTimes-lastStats.CumulativeOperationLockTimes, cumulateStats.OperationLockTimes),
				OperationManualTimes:              util.IfThen(lastStats.ID > 0, cumulateStats.OperationManualTimes-lastStats.CumulativeOperationManualTimes, cumulateStats.OperationManualTimes),
				OperationAutoTimes:                util.IfThen(lastStats.ID > 0, cumulateStats.OperationAutoTimes-lastStats.CumulativeOperationAutoTimes, cumulateStats.OperationAutoTimes),
				OperationFaultTimes:               util.IfThen(lastStats.ID > 0, cumulateStats.OperationFaultTimes-lastStats.CumulativeOperationFaultTimes, cumulateStats.OperationFaultTimes),
				OperationManualMileage:            util.IfThen(lastStats.ID > 0, cumulateStats.OperationManualMileage-lastStats.CumulativeOperationManualMileage, cumulateStats.OperationManualMileage),
				OperationAutoMileage:              util.IfThen(lastStats.ID > 0, cumulateStats.OperationAutoMileage-lastStats.CumulativeOperationAutoMileage, cumulateStats.OperationAutoMileage),
				MaintainLockDuration:              util.IfThen(lastStats.ID > 0, cumulateStats.MaintainLockDuration-lastStats.CumulativeMaintainLockDuration, cumulateStats.MaintainLockDuration),
				MaintainManualDuration:            util.IfThen(lastStats.ID > 0, cumulateStats.MaintainManualDuration-lastStats.CumulativeMaintainManualDuration, cumulateStats.MaintainManualDuration),
				MaintainAutoDuration:              util.IfThen(lastStats.ID > 0, cumulateStats.MaintainAutoDuration-lastStats.CumulativeMaintainAutoDuration, cumulateStats.MaintainAutoDuration),
				MaintainRemoteDuration:            util.IfThen(lastStats.ID > 0, cumulateStats.MaintainRemoteDuration-lastStats.CumulativeMaintainRemoteDuration, cumulateStats.MaintainRemoteDuration),
				MaintainFaultDuration:             util.IfThen(lastStats.ID > 0, cumulateStats.MaintainFaultDuration-lastStats.CumulativeMaintainFaultDuration, cumulateStats.MaintainFaultDuration),
				MaintainLockTimes:                 util.IfThen(lastStats.ID > 0, cumulateStats.MaintainLockTimes-lastStats.CumulativeMaintainLockTimes, cumulateStats.MaintainLockTimes),
				MaintainManualTimes:               util.IfThen(lastStats.ID > 0, cumulateStats.MaintainManualTimes-lastStats.CumulativeMaintainManualTimes, cumulateStats.MaintainManualTimes),
				MaintainAutoTimes:                 util.IfThen(lastStats.ID > 0, cumulateStats.MaintainAutoTimes-lastStats.CumulativeMaintainAutoTimes, cumulateStats.MaintainAutoTimes),
				MaintainRemoteTimes:               util.IfThen(lastStats.ID > 0, cumulateStats.MaintainRemoteTimes-lastStats.CumulativeMaintainRemoteTimes, cumulateStats.MaintainRemoteTimes),
				MaintainFaultTimes:                util.IfThen(lastStats.ID > 0, cumulateStats.MaintainFaultTimes-lastStats.CumulativeMaintainFaultTimes, cumulateStats.MaintainFaultTimes),
				MaintainManualMileage:             util.IfThen(lastStats.ID > 0, cumulateStats.MaintainManualMileage-lastStats.CumulativeMaintainManualMileage, cumulateStats.MaintainManualMileage),
				MaintainAutoMileage:               util.IfThen(lastStats.ID > 0, cumulateStats.MaintainAutoMileage-lastStats.CumulativeMaintainAutoMileage, cumulateStats.MaintainAutoMileage),
				MaintainRemoteMileage:             util.IfThen(lastStats.ID > 0, cumulateStats.MaintainRemoteMileage-lastStats.CumulativeMaintainRemoteMileage, cumulateStats.MaintainRemoteMileage),
				AlarmTimes:                        util.IfThen(lastStats.ID > 0, cumulateStats.AlarmTimes-lastStats.CumulativeAlarmTimes, cumulateStats.AlarmTimes),
				StatsTime:                         startTime,
			}

			_, err = c.biz.AddCarStatsHourly(ctx, &carStatsCurr)
			if err != nil {
				c.log.Errorf("biz.AddCarStatsHourly error: %w", err)
			}

			statsScenicArea.OrderCountCreate += carStatsCurr.OrderCountCreate
			statsScenicArea.OrderCountFinish += carStatsCurr.OrderCountFinish
			statsScenicArea.OrderCountCancel += carStatsCurr.OrderCountCancel
			statsScenicArea.OrderAmount += carStatsCurr.OrderAmount
			statsScenicArea.OrderDuration += carStatsCurr.OrderDuration
			statsScenicArea.OrderMileage += carStatsCurr.OrderMileage

			statsScenicArea.CarOperationManualDuration += carStatsCurr.OperationManualDuration
			statsScenicArea.CarOperationAutoDuration += carStatsCurr.OperationAutoDuration
			statsScenicArea.CarOperationNormalDuration += carStatsCurr.OperationLockDuration + carStatsCurr.OperationManualDuration + carStatsCurr.OperationAutoDuration
			statsScenicArea.CarOperationFaultDuration += carStatsCurr.OperationFaultDuration
			statsScenicArea.CarOperationMileage += carStatsCurr.OperationManualMileage + carStatsCurr.OperationAutoMileage
			statsScenicArea.CarOperationFaultTimes += carStatsCurr.OperationFaultTimes

			statsScenicArea.CarMaintainManualDuration += carStatsCurr.MaintainManualDuration
			statsScenicArea.CarMaintainAutoDuration += carStatsCurr.MaintainAutoDuration
			statsScenicArea.CarMaintainNormalDuration += carStatsCurr.MaintainLockDuration + carStatsCurr.MaintainManualDuration + carStatsCurr.MaintainAutoDuration + carStatsCurr.MaintainRemoteDuration
			statsScenicArea.CarMaintainFaultDuration += carStatsCurr.MaintainFaultDuration
			statsScenicArea.CarMaintainMileage += carStatsCurr.MaintainManualMileage + carStatsCurr.MaintainAutoMileage + carStatsCurr.MaintainRemoteMileage
			statsScenicArea.CarMaintainFaultTimes += carStatsCurr.MaintainFaultTimes

			statsScenicArea.CarAlarmTimes += carStatsCurr.AlarmTimes

			if carStatsCurr.OperationLockDuration+carStatsCurr.OperationManualDuration+carStatsCurr.OperationAutoDuration > typec.CarOperationSec {
				statsScenicArea.CarCountOperation += 1
			}

			statsScenicArea.CarCountDeploy += 1
		}

		// 获取景区昨天的登录用户数
		loginUserIds, err := c.biz.GetLoginUserIds(ctx, scenicArea.ID, startTime, endTime)
		if err != nil {
			c.log.Errorf("biz.GetLoginUserIds error: %v", err)
			return
		}
		statsScenicArea.UserCountLogin = len(loginUserIds)

		// 获取景区昨天注册用户数
		registerUserIds, err := c.biz.GetRegisterUserIds(ctx, scenicArea.ID, startTime, endTime)
		if err != nil {
			c.log.Errorf("biz.GetRegisterUserIds error: %v", err)
			return
		}
		statsScenicArea.UserCountRegister = len(registerUserIds)

		// 获取景区昨天下单用户数
		orderUserIds, err := c.biz.GetOrderUserIds(ctx, scenicArea.ID, startTime, endTime)
		if err != nil {
			c.log.Errorf("biz.GetOrderUserIds error: %w", err)
			return
		}
		statsScenicArea.UserCountOrder = len(orderUserIds)

		// 保存景区日数据
		if _, err = c.biz.AddScenicAreaHourlyStats(ctx, &statsScenicArea); err != nil {
			c.log.Errorf("biz.AddScenicAreaHourlyStats error: %v", err)
			return
		}
	}
}

func (c *CronJob) statsDaily() {
	ctx := context.Background()

	nowtime := time.Now()
	todayZero := time.Date(nowtime.Year(), nowtime.Month(), nowtime.Day(), 0, 0, 0, 0, nowtime.Location())
	yesterdayZero := todayZero.AddDate(0, 0, -1)

	year, month, day := yesterdayZero.Date()
	_, week := yesterdayZero.ISOWeek()
	weekday := int(yesterdayZero.Weekday())
	if weekday == 0 {
		weekday = 7 // 周几
	}

	period := c.getPeriod(yesterdayZero)

	// 获取所有景区列表
	scenicAreas, err := c.biz.GetScenicAreas(ctx)
	if err != nil {
		c.log.Errorf("biz.GetScenicAreas error: %v", err)
		return
	}

	for _, scenicArea := range scenicAreas {

		// 获取景区上一天所有车辆的时统计数据
		carStatsHourlyList, err := c.biz.GetScenicAreaCarHourlyStats(ctx, scenicArea.ID, year, int(month), day)
		if err != nil {
			c.log.Errorf("biz.GetScenicAreaCarHourlyStats error: %w", err)
			return
		}

		// 进行车辆数据聚合
		carStatsDailyMap := make(map[int]*ent.StatsDailyCar)
		for _, carStatsHourly := range carStatsHourlyList {
			if _, exists := carStatsDailyMap[carStatsHourly.CarID]; !exists {
				carStatsDailyMap[carStatsHourly.CarID] = &ent.StatsDailyCar{
					ScenicAreaID: carStatsHourly.ScenicAreaID,
					CarID:        carStatsHourly.CarID,
					Y:            carStatsHourly.Y,
					M:            carStatsHourly.M,
					D:            carStatsHourly.D,
					Week:         carStatsHourly.Week,
					Weekday:      carStatsHourly.Weekday,
					Period:       carStatsHourly.Period,
					StatsTime:    yesterdayZero,
				}
			}

			carStatsDaily := carStatsDailyMap[carStatsHourly.CarID]

			carStatsDaily.OrderCountCreate += carStatsHourly.OrderCountCreate
			carStatsDaily.OrderCountFinish += carStatsHourly.OrderCountFinish
			carStatsDaily.OrderCountCancel += carStatsHourly.OrderCountCancel
			carStatsDaily.OrderAmount += carStatsHourly.OrderAmount
			carStatsDaily.OrderDuration += carStatsHourly.OrderDuration
			carStatsDaily.OrderMileage += carStatsHourly.OrderMileage
			carStatsDaily.OperationLockDuration += carStatsHourly.OperationLockDuration
			carStatsDaily.OperationManualDuration += carStatsHourly.OperationManualDuration
			carStatsDaily.OperationAutoDuration += carStatsHourly.OperationAutoDuration
			carStatsDaily.OperationFaultDuration += carStatsHourly.OperationFaultDuration
			carStatsDaily.OperationLockTimes += carStatsHourly.OperationLockTimes
			carStatsDaily.OperationManualTimes += carStatsHourly.OperationManualTimes
			carStatsDaily.OperationAutoTimes += carStatsHourly.OperationAutoTimes
			carStatsDaily.OperationFaultTimes += carStatsHourly.OperationFaultTimes
			carStatsDaily.OperationManualMileage += carStatsHourly.OperationManualMileage
			carStatsDaily.OperationAutoMileage += carStatsHourly.OperationAutoMileage
			carStatsDaily.MaintainLockDuration += carStatsHourly.MaintainLockDuration
			carStatsDaily.MaintainManualDuration += carStatsHourly.MaintainManualDuration
			carStatsDaily.MaintainAutoDuration += carStatsHourly.MaintainAutoDuration
			carStatsDaily.MaintainRemoteDuration += carStatsHourly.MaintainRemoteDuration
			carStatsDaily.MaintainFaultDuration += carStatsHourly.MaintainFaultDuration
			carStatsDaily.MaintainLockTimes += carStatsHourly.MaintainLockTimes
			carStatsDaily.MaintainManualTimes += carStatsHourly.MaintainManualTimes
			carStatsDaily.MaintainAutoTimes += carStatsHourly.MaintainAutoTimes
			carStatsDaily.MaintainRemoteTimes += carStatsHourly.MaintainRemoteTimes
			carStatsDaily.MaintainFaultTimes += carStatsHourly.MaintainFaultTimes
			carStatsDaily.MaintainManualMileage += carStatsHourly.MaintainManualMileage
			carStatsDaily.MaintainAutoMileage += carStatsHourly.MaintainAutoMileage
			carStatsDaily.MaintainRemoteMileage += carStatsHourly.MaintainRemoteMileage
			carStatsDaily.AlarmTimes += carStatsHourly.AlarmTimes
		}

		// 统计景区日数据
		scenicAreaStatsDaily := &ent.StatsDailyScenicArea{
			ScenicAreaID: scenicArea.ID,
			Y:            year,
			M:            int(month),
			D:            day,
			Week:         week,
			Weekday:      weekday,
			Period:       period,
			StatsTime:    yesterdayZero,
		}

		for _, carStatsDaily := range carStatsDailyMap {
			scenicAreaStatsDaily.OrderCountFinish += carStatsDaily.OrderCountFinish
			scenicAreaStatsDaily.OrderCountCancel += carStatsDaily.OrderCountCancel
			scenicAreaStatsDaily.OrderAmount += carStatsDaily.OrderAmount
			scenicAreaStatsDaily.OrderDuration += carStatsDaily.OrderDuration
			scenicAreaStatsDaily.OrderMileage += carStatsDaily.OrderMileage
			scenicAreaStatsDaily.CarCountDeploy += 1

			scenicAreaStatsDaily.CarOperationManualDuration += carStatsDaily.OperationManualDuration
			scenicAreaStatsDaily.CarOperationAutoDuration += carStatsDaily.OperationAutoDuration
			scenicAreaStatsDaily.CarOperationNormalDuration += carStatsDaily.OperationLockDuration + carStatsDaily.OperationManualDuration + carStatsDaily.OperationAutoDuration
			scenicAreaStatsDaily.CarOperationMileage += carStatsDaily.OperationManualMileage + carStatsDaily.OperationAutoMileage
			scenicAreaStatsDaily.CarOperationFaultTimes += carStatsDaily.OperationFaultTimes

			scenicAreaStatsDaily.CarMaintainManualDuration += carStatsDaily.MaintainManualDuration
			scenicAreaStatsDaily.CarMaintainAutoDuration += carStatsDaily.MaintainAutoDuration
			scenicAreaStatsDaily.CarMaintainNormalDuration += carStatsDaily.MaintainLockDuration + carStatsDaily.MaintainManualDuration + carStatsDaily.MaintainAutoDuration
			scenicAreaStatsDaily.CarMaintainMileage += carStatsDaily.MaintainManualMileage + carStatsDaily.MaintainAutoMileage
			scenicAreaStatsDaily.CarMaintainFaultTimes += carStatsDaily.MaintainFaultTimes

			scenicAreaStatsDaily.CarAlarmTimes += int(carStatsDaily.AlarmTimes)

			if carStatsDaily.OperationLockDuration+carStatsDaily.OperationManualDuration+carStatsDaily.OperationAutoDuration > typec.CarOperationSec {
				scenicAreaStatsDaily.CarCountOperation += 1
			}

			// 保存车辆日统计数据
			_, err := c.biz.AddCarDailyStats(ctx, carStatsDaily)
			if err != nil {
				c.log.Errorf("biz.AddCarDailyStats error: %v", err)
				return
			}
		}

		// 获取景区昨天的登录用户数
		loginUserIds, err := c.biz.GetLoginUserIds(ctx, scenicArea.ID, yesterdayZero, todayZero)
		if err != nil {
			c.log.Errorf("biz.GetLoginUserIds error: %v", err)
			return
		}
		scenicAreaStatsDaily.UserCountLogin = len(loginUserIds)

		// 获取景区昨天注册用户数
		registerUserIds, err := c.biz.GetRegisterUserIds(ctx, scenicArea.ID, yesterdayZero, todayZero)
		if err != nil {
			c.log.Errorf("biz.GetRegisterUserIds error: %v", err)
			return
		}
		scenicAreaStatsDaily.UserCountRegister = len(registerUserIds)

		// 获取景区昨天下单用户数
		orderUserIds, err := c.biz.GetOrderUserIds(ctx, scenicArea.ID, yesterdayZero, todayZero)
		if err != nil {
			c.log.Errorf("biz.GetOrderUserIds error: %w", err)
			return
		}
		scenicAreaStatsDaily.UserCountOrder = len(orderUserIds)

		orderUserIdsMap := make(map[int]bool)
		for _, userId := range orderUserIds {
			orderUserIdsMap[userId] = true
		}
		loginOrderUserCount := 0
		for _, userId := range loginUserIds {
			if orderUserIdsMap[userId] {
				loginOrderUserCount += 1
			}
		}

		scenicAreaStatsDaily.UserCountLoginorder = loginOrderUserCount

		// 保存景区日数据
		if _, err = c.biz.AddScenicAreaDailyStats(ctx, scenicAreaStatsDaily); err != nil {
			c.log.Errorf("biz.AddScenicAreaDailyStats error: %v", err)
			return
		}
	}
}

func (c *CronJob) Stop(ctx context.Context) {
	// nothing
}

func (c *CronJob) getPeriod(stime time.Time) int {
	if period, exists := c.holidayCache[stime.Format("2006-01-02")]; exists {
		// 2需要补班的工作日3法定节假日
		if period == 2 {
			// 调休工作日
			return fieldtype.Period_WorkDay

		} else if period == 3 {
			// 法定节假日
			return fieldtype.Period_Holiday
		}
	}

	weekday := int(stime.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	if weekday == 6 || weekday == 7 {
		// 周末双休
		return fieldtype.Period_Weekend
	}

	// 普通工作日
	return fieldtype.Period_WorkDay
}
