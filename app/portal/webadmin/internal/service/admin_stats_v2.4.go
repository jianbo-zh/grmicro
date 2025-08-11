package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"

	"grmicro/app/portal/webadmin/internal/biz"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/setime"
)

var (
	// 开始运营时间
	STIME = typec.PROJT_STIME
)

func (c *AdminService) readHoliday() (map[string]int, error) {
	cacheFile := "./holiday.cache"
	bs, err := os.ReadFile(cacheFile)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read holiday.cache error: %v", err)
	}

	cached := make(map[string]int)
	if bs != nil {
		if err := json.Unmarshal(bs, &cached); err != nil {
			return nil, fmt.Errorf("json unmarshal error: %v", err)
		}
	}

	return cached, nil
}

func (c *AdminService) GetPeriod(stime time.Time, holidayCache map[string]int) int {

	if period, exists := holidayCache[stime.Format("2006-01-02")]; exists {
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

type CarOrderStats struct {
	OrderCountCreate int
	OrderCountFinish int
	OrderCountCancel int
	OrderAmount      int
	OrderDuration    int
	OrderMileage     int
}

func (s *AdminService) SyncStats24(ctx context.Context, req *v1.SyncStats24Request) (*v1.SyncStats24Reply, error) {
	if req.SyncPasswd != "123456!" {
		return nil, fmt.Errorf("sync password error")
	}

	if req.ScenicAreaId <= 0 {
		return nil, fmt.Errorf("param scenicAreaId error")
	}

	readHoliday, err := s.readHoliday()
	if err != nil {
		return nil, fmt.Errorf("s.readHoliday error: %w", err)
	}

	// 获取旧的统计数据
	results, err := s.biz.GetStatsDaily(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetStatsDaily error: %w", err)
	}

	// 查询新统计数据是否存在
	for _, stats := range results {
		day, err := time.Parse("20060102", stats.Ymd)
		if err != nil {
			return nil, fmt.Errorf("time.Parse error: %w", err)
		}

		_, week := day.ISOWeek()
		weekday := int(day.Weekday())
		if weekday == 0 {
			weekday = 7 // 周几
		}
		period := s.GetPeriod(day, readHoliday)

		day1 := day.Add(24 * time.Hour)

		_, err = s.biz.GetScenicAreaDailyStats2(ctx, stats.ScenicAreaID, day.Year(), int(day.Month()), day.Day())
		if err != nil && ent.IsNotFound(err) {
			// 插入新统计

			carOrders := &CarOrderStats{}

			// 统计已创建订单
			orders0, err := s.biz.GetScenicAreaCreatedOrders(ctx, stats.ScenicAreaID, day, day1)
			if err != nil {
				return nil, fmt.Errorf("biz.GetScenicAreaCreatedOrders error: %v", err)
			}
			carOrders.OrderCountCreate = len(orders0)

			// 统计结束态订单（已完成/已取消）
			orders1, err := s.biz.GetScenicAreaClosedOrders(ctx, stats.ScenicAreaID, day, day1)
			if err != nil {
				return nil, fmt.Errorf("biz.GetScenicAreaClosedOrders error: %v", err)
			}

			for _, order := range orders1 {
				if order.OrderState == fieldstate.OrderState_Completed {
					carOrders.OrderCountFinish += 1

				} else if order.OrderState == fieldstate.OrderState_Cancelled {
					carOrders.OrderCountCancel += 1
				}

				carOrders.OrderAmount += order.OrderAmount
				carOrders.OrderDuration += order.UseTimeSecond
				carOrders.OrderMileage += order.UseMileageMeter
			}

			_, err = s.biz.AddScenicAreaDailyStats(ctx, &ent.StatsDailyScenicArea{
				ScenicAreaID:               stats.ScenicAreaID,
				Y:                          day.Year(),
				M:                          int(day.Month()),
				D:                          day.Day(),
				Week:                       week,
				Weekday:                    weekday,
				Period:                     period,
				UserCountLogin:             stats.RegisterUserCount,
				UserCountRegister:          stats.RegisterUserCount,
				UserCountOrder:             stats.OrderUserCount,
				OrderCountCreate:           carOrders.OrderCountCreate,
				OrderCountFinish:           carOrders.OrderCountFinish,
				OrderCountCancel:           carOrders.OrderCountCancel,
				OrderAmount:                stats.OrderAmount,
				OrderDuration:              stats.OrderDuration,
				OrderMileage:               stats.OrderDistance,
				CarCountDeploy:             stats.OperationCarCount,
				CarCountOperation:          stats.OperationCarCount,
				CarOperationNormalDuration: float32(stats.OperationCarDuration),
				CarOperationFaultDuration:  0,
				CarOperationMileage:        0,
				CarOperationFaultTimes:     0,
				CarMaintainNormalDuration:  0,
				CarMaintainFaultDuration:   0,
				CarMaintainMileage:         0,
				CarMaintainFaultTimes:      0,
				CarAlarmTimes:              0,
				StatsTime:                  day,
			})
			if err != nil {
				return nil, fmt.Errorf("biz.AddScenicAreaDailyStats error: %w", err)
			}
		}
	}

	return &v1.SyncStats24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) statsScenicAreaIDs(ctx context.Context, scenicAreaID int) ([]int, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, fmt.Errorf("from adminer context error")
	}

	if scenicAreaID < 0 {
		return nil, fmt.Errorf("参数 scenicAreaId 不能小于0")

	} else if scenicAreaID > 0 {
		if !adm.IsSuper && !util.InSlice(scenicAreaID, adm.ScenicAreaIDs) {
			return nil, fmt.Errorf("无景区权限")
		}
		return []int{scenicAreaID}, nil
	}

	if len(adm.ScenicAreaIDs) == 0 || adm.IsSuper {
		scenicAreaIDs, err := s.biz.GetAllScenicAreaIDs(ctx)
		if err != nil {
			return nil, fmt.Errorf("biz.GetAllScenicAreaIDs error: %w", err)
		}
		return scenicAreaIDs, nil
	}

	return adm.ScenicAreaIDs, nil
}

// ScenicAreaDataOverview24 景区数据总览
func (s *AdminService) ScenicAreaDataOverview24(ctx context.Context, req *v1.ScenicAreaDataOverview24Request) (*v1.ScenicAreaDataOverview24Reply, error) {
	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	overview, err := s.biz.GetStatsOverview(ctx, scenicAreaIDs)
	if err != nil {
		return nil, fmt.Errorf("biz.GetStatsOverview error: %w", err)
	}

	return &v1.ScenicAreaDataOverview24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.ScenicAreaDataOverview24Reply_Data{
			ScenicAreaCount:                uint32(len(scenicAreaIDs)),
			OrderAmount:                    float32(overview.OrderAmount) / 100,
			OrderCount:                     uint32(overview.OrderCount),
			OrderCountDoing:                uint32(overview.UsingOrderCount),
			UserCount:                      uint32(overview.UserCount),
			CarCount:                       uint32(overview.CarCount),
			CarOperationDuration:           float32(overview.OperationDuration) / 3600,
			CarAvgNoFaultOperationDuration: float32(overview.AvgNoFaultOperationDuration) / 3600,
			CarMileage:                     float32(overview.DrivingMileage) / 1000,
			CarUsageRate:                   float32(overview.CarUsageRate) * 100,
		},
	}, nil
}

func (s *AdminService) validRangeType(dataRange *v1.DateRange) error {
	if dataRange == nil {
		return fmt.Errorf("param rangeType is empty")

	} else if dataRange.Type == v1.DateRange_Custom && (dataRange.CustomStartDate == "" && dataRange.CustomEndDate == "") {
		return fmt.Errorf("param `rangeType.customStartDate` or `rangeType.customEndDate` can't both be empty")

	} else if !util.InSlice(dataRange.Period, []v1.DateRange_Period{v1.DateRange_All, v1.DateRange_Weekdays, v1.DateRange_Weekends, v1.DateRange_Holidays}) {
		return fmt.Errorf("param `rangeType.period` value error")
	}

	return nil
}

// ScenicAreaDataStatistics24 景区数据统计
func (s *AdminService) ScenicAreaDataStatistics24(ctx context.Context, req *v1.ScenicAreaDataStatistics24Request) (*v1.ScenicAreaDataStatistics24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	stats, err := s.biz.GetScenicAreaStats(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaStats error: %w", err)
	}

	orderAmountDayAvg := float32(0)
	if stats.DayCount > 0 {
		orderAmountDayAvg = float32(stats.OrderAmount) / float32(stats.DayCount)
	}

	orderAmountDayAvgCar := float32(0)
	if stats.DayCount > 0 && stats.CarCountOperation > 0 {
		orderAmountDayAvgCar = float32(stats.OrderAmount) / float32(stats.CarCountOperation)
	}

	carCountDayAvgOperation := float32(0)
	if stats.DayCount > 0 {
		carCountDayAvgOperation = float32(stats.CarCountOperation) / float32(stats.DayCount)
	}

	carOperationDurationDayAvgNoFault := float32(0)
	if stats.DayCount > 0 && stats.CarCountOperation > 0 {
		carOperationDurationDayAvgNoFault = stats.CarDurationOperation / float32(stats.CarCountOperation)
	}

	carUsageRate := float32(0)
	if stats.CarDurationOperation > 0 {
		carUsageRate = float32(stats.OrderDuration) / stats.CarDurationOperation
	}

	autoUsageRate := float32(0)
	if stats.OrderDuration > 0 {
		autoUsageRate = stats.CarDurationOperationAuto / float32(stats.OrderDuration)
	}

	return &v1.ScenicAreaDataStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.ScenicAreaDataStatistics24Reply_Data{
			OrderCountFinish:                  uint32(stats.OrderCountFinish),
			OrderCountCancel:                  uint32(stats.OrderCountCancel),
			OrderDuration:                     float32(stats.OrderDuration) / 3600,
			OrderAmount:                       float32(stats.OrderAmount) / 100,
			OrderAmountDayAvg:                 orderAmountDayAvg / 100,
			OrderAmountDayAvgCar:              orderAmountDayAvgCar / 100,
			CarMileage:                        stats.CarMileage / 1000,
			CarCountDayAvgOperation:           carCountDayAvgOperation,
			CarOperationDurationDayAvgNoFault: carOperationDurationDayAvgNoFault / 3600,
			CarFaultTimes:                     uint32(stats.CarFaultTimes),
			CarFaultTimesOperation:            uint32(stats.CarFaultTimesOperation),
			CarUsageRate:                      carUsageRate * 100,
			AutodrivingDuration:               stats.CarDurationOperationAuto / 3600,
			AutodrivingUsageRate:              autoUsageRate * 100,
			RefundAmountAdmin:                 float32(stats.RefundAmountAdmin) / 100,
			RevenueAmount:                     float32(stats.RevenueAmount) / 100,
		},
	}, nil
}

// ScenicAreaSalesTrends24 景区销售额趋势
func (s *AdminService) ScenicAreaSalesTrends24(ctx context.Context, req *v1.ScenicAreaSalesTrends24Request) (*v1.ScenicAreaSalesTrends24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesTrends, err := s.biz.GetScenicAreaSalesTrends(ctx, scenicAreaIDs, rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	dataSalesTrend := &v1.ScenicAreaSalesTrends24Reply_Data{}
	for _, val := range salesTrends {
		dataSalesTrend.Category = append(dataSalesTrend.Category, val.Key)
		dataSalesTrend.Value = append(dataSalesTrend.Value, float32(val.Val)/100)
	}

	return &v1.ScenicAreaSalesTrends24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesTrend,
	}, nil
}

// ScenicAreaSalesTops24 景区销售额排名
func (s *AdminService) ScenicAreaSalesTops24(ctx context.Context, req *v1.ScenicAreaSalesTops24Request) (*v1.ScenicAreaSalesTops24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesRanks, err := s.biz.GetScenicAreaSalesRanks(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesRanks error: %w", err)
	}
	var dataSalesRanks []*v1.ScenicAreaSalesTops24Reply_Data
	for _, val := range salesRanks {
		scenicArea, err := s.biz.GetScenicArea(ctx, val.ScenicAreaId)
		if err != nil {
			return nil, fmt.Errorf("biz.GetScenicArea error: %w", err)
		}
		dataSalesRanks = append(dataSalesRanks, &v1.ScenicAreaSalesTops24Reply_Data{
			ScenicAreaName: scenicArea.Name,
			SalesAmount:    float32(val.Sum) / 100,
		})
	}

	return &v1.ScenicAreaSalesTops24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesRanks,
	}, nil
}

// ScenicAreaStatisticsList24 景区统计列表
func (s *AdminService) ScenicAreaStatisticsList24(ctx context.Context, req *v1.ScenicAreaStatisticsList24Request) (*v1.ScenicAreaStatisticsList24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, list, err := s.biz.GetScenicAreaStatisticsList(ctx, scenicAreaIDs, stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaStatisticsList error: %w", err)
	}

	var stats []*v1.ScenicAreaStatisticsList24Reply_Data
	for _, val := range list {
		stats = append(stats, &v1.ScenicAreaStatisticsList24Reply_Data{
			ScenicAreaCode:          val.ScenicAreaCode,
			ScenicAreaName:          val.ScenicAreaName,
			OrderAmount:             float32(val.OrderAmount) / 100,
			OrderDuration:           float32(val.OrderDuration) / 3600,
			OrderCountFinish:        uint32(val.OrderCountFinish),
			OrderCountCancel:        uint32(val.OrderCountCancel),
			CarMileage:              val.CarMileage / 1000,
			CarCount:                uint32(val.CarCount),
			CarCountDayAvgOperation: val.CarCountDayAvgOperation,
		})
	}

	return &v1.ScenicAreaStatisticsList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       stats,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// ScenicAreaAvgOrderAmount24 景区笔单价
func (s *AdminService) ScenicAreaAvgOrderAmount24(ctx context.Context, req *v1.ScenicAreaAvgOrderAmount24Request) (*v1.ScenicAreaAvgOrderAmount24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesAvgs, err := s.biz.GetScenicAreaSalesAvgs(ctx, scenicAreaIDs, rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaSalesAvgs error: %w", err)
	}
	dataSalesAvg := &v1.ScenicAreaAvgOrderAmount24Reply_Data{}
	for _, val := range salesAvgs {
		dataSalesAvg.Category = append(dataSalesAvg.Category, val.Key)
		dataSalesAvg.Value = append(dataSalesAvg.Value, val.Val/100)
	}

	return &v1.ScenicAreaAvgOrderAmount24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesAvg,
	}, nil
}

// ScenicAreaOrderFinishStatistics24 景区订单完成统计
func (s *AdminService) ScenicAreaOrderFinishStatistics24(ctx context.Context, req *v1.ScenicAreaOrderFinishStatistics24Request) (*v1.ScenicAreaOrderFinishStatistics24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesTrends, err := s.biz.GetScenicAreaOrderCounts(ctx, scenicAreaIDs, rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	countTrend := &v1.ScenicAreaOrderFinishStatistics24Reply_Data{}
	for _, val := range salesTrends {
		countTrend.Category = append(countTrend.Category, val.Key)
		countTrend.ValueFinish = append(countTrend.ValueFinish, int32(val.Val1))
		countTrend.ValueCancel = append(countTrend.ValueCancel, int32(val.Val2))
	}

	return &v1.ScenicAreaOrderFinishStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    countTrend,
	}, nil
}

// ScenicAreaDayOrderStatisticsList24 景区订单统计列表（日期列表）
func (s *AdminService) ScenicAreaDayOrderStatisticsList24(ctx context.Context, req *v1.ScenicAreaDayOrderStatisticsList24Request) (*v1.ScenicAreaDayOrderStatisticsList24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, result, err := s.biz.GetScenicAreaDayOrderStats(ctx, scenicAreaIDs, stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaDayOrderStats error: %w", err)
	}

	var list []*v1.ScenicAreaDayOrderStatisticsList24Reply_Data
	for _, val := range result {
		list = append(list, &v1.ScenicAreaDayOrderStatisticsList24Reply_Data{
			Datetime:         val.Datetime,
			OrderAmount:      float32(val.OrderAmount) / 100,
			OrderCountFinish: uint32(val.OrderCountFinish),
			OrderCountCancel: uint32(val.OrderCountCancel),
			OrderAmountAvg:   float32(val.OrderAmountAvg) / 100,
		})
	}

	return &v1.ScenicAreaDayOrderStatisticsList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// ScenicAreaPeakOrderCountStatistics24 景区峰值订单数量统计
func (s *AdminService) ScenicAreaPeakOrderCountStatistics24(ctx context.Context, req *v1.ScenicAreaPeakOrderCountStatistics24Request) (*v1.ScenicAreaPeakOrderCountStatistics24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetScenicAreaHourOrderCountStats(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	countStats := &v1.ScenicAreaPeakOrderCountStatistics24Reply_Data{}
	for _, val := range results {
		countStats.Category = append(countStats.Category, val.Key)
		countStats.Value = append(countStats.Value, uint32(val.Val))
	}

	return &v1.ScenicAreaPeakOrderCountStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    countStats,
	}, nil
}

// ScenicAreaPeakOrderAmountStatistics24 景区峰值订单金额统计
func (s *AdminService) ScenicAreaPeakOrderAmountStatistics24(ctx context.Context, req *v1.ScenicAreaPeakOrderAmountStatistics24Request) (*v1.ScenicAreaPeakOrderAmountStatistics24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetScenicAreaHourOrderAmountStats(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	amountStats := &v1.ScenicAreaPeakOrderAmountStatistics24Reply_Data{}
	for _, val := range results {
		amountStats.Category = append(amountStats.Category, val.Key)
		amountStats.Value = append(amountStats.Value, float32(val.Val)/100)
	}

	return &v1.ScenicAreaPeakOrderAmountStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    amountStats,
	}, nil
}

// CarOrderAmountStatistics24 车辆订单金额统计
func (s *AdminService) CarOrderAmountStatistics24(ctx context.Context, req *v1.CarOrderAmountStatistics24Request) (*v1.CarOrderAmountStatistics24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetCarOrderAmountStats(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	stats := &v1.CarOrderAmountStatistics24Reply_Data{}
	for _, val := range results {
		stats.Category = append(stats.Category, val.Key)
		stats.Value = append(stats.Value, float32(val.Val)/100)
	}

	return &v1.CarOrderAmountStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    stats,
	}, nil
}

// CarSalesTops24 车辆销售额排名
func (s *AdminService) CarSalesTops24(ctx context.Context, req *v1.CarSalesTops24Request) (*v1.CarSalesTops24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetCarSalesRanks(ctx, scenicAreaIDs, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}

	var dataSalesRanks []*v1.CarSalesTops24Reply_Data
	for _, val := range results {
		dataSalesRanks = append(dataSalesRanks, &v1.CarSalesTops24Reply_Data{
			CarName:     val.CarName,
			SalesAmount: float32(val.OrderAmount) / 100,
		})
	}

	return &v1.CarSalesTops24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesRanks,
	}, nil
}

// CarStatisticsList24 车辆统计列表
func (s *AdminService) CarStatisticsList24(ctx context.Context, req *v1.CarStatisticsList24Request) (*v1.CarStatisticsList24Reply, error) {
	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	scenicAreaIDs, err := s.statsScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("statsScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, list, err := s.biz.GetCarStatisticsList(ctx, scenicAreaIDs, stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarStatisticsList error: %w", err)
	}

	var stats []*v1.CarStatisticsList24Reply_Data
	for _, val := range list {
		stats = append(stats, &v1.CarStatisticsList24Reply_Data{
			CarId:                   int32(val.CarId),
			DeviceId:                val.DeviceId,
			CarName:                 val.CarName,
			ScenicAreaName:          val.ScenicAreaName,
			OrderAmount:             float32(val.OrderAmount) / 100,
			OrderAmountDayAvg:       val.OrderAmountDayAvg / 100,
			OrderCount:              uint32(val.OrderCount),
			OrderAmountAvg:          val.OrderAmountCountAvg / 100,
			OperationDays:           uint32(val.OperationDays),
			OperationDurationDayAvg: val.OperationDurationAvg / 3600,
			CarMileage:              val.DrivingMileage / 1000,
			CarFaultTimes:           float32(val.FaultTimes),
		})
	}

	return &v1.CarStatisticsList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       stats,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CarInfo24 车辆信息
func (s *AdminService) CarInfo24(ctx context.Context, req *v1.CarInfo24Request) (*v1.CarInfo24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}
	carInfo, err := s.biz.GetCarInfo(ctx, int(req.CarId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarInfo error: %w", err)
	}

	return &v1.CarInfo24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.CarInfo24Reply_Data{
			DeviceId:        carInfo.DeviceId,
			CarName:         carInfo.CarName,
			ModelName:       carInfo.ModelName,
			ScenicAreaName:  carInfo.ScenicAreaName,
			LimitPeople:     uint32(carInfo.LimitPeople),
			OperationStatus: uint32(carInfo.OperationStatus),
			BindStatus:      util.IfThen[uint32](carInfo.IsActivated, 1, 0),
		},
	}, nil
}

// CarDataStatistics24 车辆数据统计
func (s *AdminService) CarDataStatistics24(ctx context.Context, req *v1.CarDataStatistics24Request) (*v1.CarDataStatistics24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	stats, err := s.biz.GetCarStats(ctx, int(req.CarId), stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaStats error: %w", err)
	}

	carUsageRate := float32(0)
	if stats.CarOperationDuration > 0 {
		carUsageRate = float32(stats.OrderDuration) / stats.CarOperationDuration
	}

	autoUsageRate := float32(0)
	if stats.OrderDuration > 0 {
		autoUsageRate = stats.CarOperationDurationAuto / float32(stats.OrderDuration)
	}

	return &v1.CarDataStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.CarDataStatistics24Reply_Data{
			OrderAmount:                 float32(stats.OrderAmount) / 100,
			OrderCountFinish:            uint32(stats.OrderCountFinish),
			OrderCountCancel:            uint32(stats.OrderCountCancel),
			OrderDuration:               float32(stats.OrderDuration) / 3600,
			OrderAmountDayAvg:           stats.OrderAmountDayAvg / 100,
			OrderScoreAvg:               stats.OrderScroeAvg,
			CarMileage:                  stats.DrivingMileage / 1000,
			CarOperationDurationNoFault: stats.OperationDurationNoFault / 3600,
			CarFaultTimes:               uint32(stats.FaultTimes),
			CarFaultTimesOperation:      uint32(stats.FaultTimesOperation),
			CarAlertTimes:               uint32(stats.AlarmTimes),
			CarUsageRate:                carUsageRate * 100,
			AutodrivingDuration:         stats.CarOperationDurationAuto / 3600,
			AutodrivingUsageRate:        autoUsageRate * 100,
		},
	}, nil
}

// CarSalesTrends24 车辆销售额趋势
func (s *AdminService) CarSalesTrends24(ctx context.Context, req *v1.CarSalesTrends24Request) (*v1.CarSalesTrends24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesTrends, err := s.biz.GetCarSalesTrends(ctx, int(req.CarId), rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarSalesTrends error: %w", err)
	}
	dataSalesTrend := &v1.CarSalesTrends24Reply_Data{}
	for _, val := range salesTrends {
		dataSalesTrend.Category = append(dataSalesTrend.Category, val.Key)
		dataSalesTrend.Value = append(dataSalesTrend.Value, float32(val.Val)/100)
	}

	return &v1.CarSalesTrends24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesTrend,
	}, nil

}

// CarAvgOrderAmount24 车辆笔单价趋势
func (s *AdminService) CarAvgOrderAmount24(ctx context.Context, req *v1.CarAvgOrderAmount24Request) (*v1.CarAvgOrderAmount24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesAvgs, err := s.biz.GetCarSalesAvgs(ctx, int(req.CarId), rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaSalesAvgs error: %w", err)
	}
	dataSalesAvg := &v1.CarAvgOrderAmount24Reply_Data{}
	for _, val := range salesAvgs {
		dataSalesAvg.Category = append(dataSalesAvg.Category, val.Key)
		dataSalesAvg.Value = append(dataSalesAvg.Value, val.Val/100)
	}

	return &v1.CarAvgOrderAmount24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    dataSalesAvg,
	}, nil
}

// CarOrderFinishStatistics24 车辆订单完成统计
func (s *AdminService) CarOrderFinishStatistics24(ctx context.Context, req *v1.CarOrderFinishStatistics24Request) (*v1.CarOrderFinishStatistics24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	rangeType := req.RangeType.GetType()
	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		rangeType = v1.DateRange_Custom
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	salesTrends, err := s.biz.GetCarOrderCounts(ctx, int(req.CarId), rangeType, stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	countTrend := &v1.CarOrderFinishStatistics24Reply_Data{}
	for _, val := range salesTrends {
		countTrend.Category = append(countTrend.Category, val.Key)
		countTrend.ValueFinish = append(countTrend.ValueFinish, int32(val.Val1))
		countTrend.ValueCancel = append(countTrend.ValueCancel, int32(val.Val2))
	}

	return &v1.CarOrderFinishStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    countTrend,
	}, nil
}

// CarDayOrderStatisticsList24 车辆订单统计列表（日期列表）
func (s *AdminService) CarDayOrderStatisticsList24(ctx context.Context, req *v1.CarDayOrderStatisticsList24Request) (*v1.CarDayOrderStatisticsList24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, result, err := s.biz.GetCarDayOrderStats(ctx, int(req.CarId), stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaDayOrderStats error: %w", err)
	}

	var list []*v1.CarDayOrderStatisticsList24Reply_Data
	for _, val := range result {
		list = append(list, &v1.CarDayOrderStatisticsList24Reply_Data{
			Datetime:         val.Datetime,
			OrderAmount:      float32(val.OrderAmount) / 100,
			OrderCountFinish: uint32(val.OrderCountFinish),
			OrderCountCancel: uint32(val.OrderCountCancel),
			OrderAmountAvg:   float32(val.OrderAmountAvg) / 100,
		})
	}

	return &v1.CarDayOrderStatisticsList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CarOrderList24 车辆订单列表
func (s *AdminService) CarOrderList24(ctx context.Context, req *v1.CarOrderList24Request) (*v1.CarOrderList24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, results, err := s.biz.GetCarOrderList(ctx, int(req.CarId), stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarOrderList error: %w", err)
	}

	var list []*v1.CarOrderList24Reply_Data
	for _, order := range results {
		depositStatus := int32(order.DepositState)
		if (order.OrderState == 5 || order.OrderState == 6) && order.DepositState == 2 {
			depositStatus = 3
		}
		list = append(list, &v1.CarOrderList24Reply_Data{
			Id:            uint32(order.ID),
			OrderNo:       order.OrderNo,
			OrderStatus:   int32(order.OrderState),
			UserName:      order.Nickname,
			Phone:         order.Phone,
			OrderMileage:  float32(order.UseMileageMeter) / 1000,
			OrderDuration: float32(order.UseTimeSecond) / 60,
			OrderAmount:   float32(order.OrderAmount) / 100,
			DepositAmount: float32(order.DepositAmount) / 100,
			UserScore:     uint32(order.UserScore),
			UserComment:   order.UserComment,
			DepositStatus: depositStatus,
			CreateTime:    formatTime(order.CreateTime, 0),
			UpdateTime:    formatTime(order.UpdateTime, 0),
			FinishTime:    formatTime(order.FinishTime, 0),
		})
	}

	return &v1.CarOrderList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CarPeakOrderCountStatistics24 车辆峰值订单数量统计
func (s *AdminService) CarPeakOrderCountStatistics24(ctx context.Context, req *v1.CarPeakOrderCountStatistics24Request) (*v1.CarPeakOrderCountStatistics24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetCarHourOrderCountStats(ctx, int(req.CarId), stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	countStats := &v1.CarPeakOrderCountStatistics24Reply_Data{}
	for _, val := range results {
		countStats.Category = append(countStats.Category, val.Key)
		countStats.Value = append(countStats.Value, uint32(val.Val))
	}

	return &v1.CarPeakOrderCountStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    countStats,
	}, nil
}

// CarPeakOrderAmountStatistics24 车辆峰值订单金额统计
func (s *AdminService) CarPeakOrderAmountStatistics24(ctx context.Context, req *v1.CarPeakOrderAmountStatistics24Request) (*v1.CarPeakOrderAmountStatistics24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	results, err := s.biz.GetCarHourOrderAmountStats(ctx, int(req.CarId), stime, etime, int(period))
	if err != nil {
		return nil, fmt.Errorf("biz.GetSalesTrends error: %w", err)
	}
	amountStats := &v1.CarPeakOrderAmountStatistics24Reply_Data{}
	for _, val := range results {
		amountStats.Category = append(amountStats.Category, val.Key)
		amountStats.Value = append(amountStats.Value, float32(val.Val)/100)
	}

	return &v1.CarPeakOrderAmountStatistics24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    amountStats,
	}, nil
}

// CarAlarmList24 车辆告警列表
func (s *AdminService) CarAlarmList24(ctx context.Context, req *v1.CarAlarmList24Request) (*v1.CarAlarmList24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param car_id error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := int((req.PageNo - 1) * req.PageSize)
	limit := int(req.PageSize)

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	// 0-全部 1-工作日 2-周末 3-节假日
	period := req.RangeType.Period

	total, results, err := s.biz.GetCarAlarmList(ctx, int(req.CarId), stime, etime, int(period), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarAlarmList error: %w", err)
	}

	var amountStats []*v1.CarAlarmList24Reply_Data
	for _, val := range results {
		alarmTime := time.UnixMicro(int64(val.UUID / 1000))
		typeName := ""
		switch val.Type {
		case 0:
			typeName = "产生"
		case 1:
			typeName = "恢复"
		case 2:
			typeName = "事件"
		}

		//0-信息 1-告警 2-错误 3-故障
		levelName := ""
		switch val.Level {
		case 1:
			levelName = "正常"
		case 2:
			levelName = "提示"
		case 3:
			levelName = "警告"
		case 4:
			levelName = "严重"
		case 5:
			levelName = "致命"
		case 6:
			levelName = "离线"
		default:
			levelName = "未知"
		}
		amountStats = append(amountStats, &v1.CarAlarmList24Reply_Data{
			Id:         val.AlarmID,
			Name:       val.ModuleName,
			Type:       typeName,
			Module:     val.ModuleName,
			Content:    val.Desc,
			Level:      levelName,
			CreateTime: formatTime(alarmTime, 0),
		})
	}

	return &v1.CarAlarmList24Reply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       amountStats,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}
