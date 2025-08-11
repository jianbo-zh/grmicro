package biz

import (
	"grmicro/app/portal/webadmin/internal/repo"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"

	"context"
	"fmt"
	"time"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/setime"
)

type StatsOverview struct {
	UserCount                   int
	CarCount                    int
	OrderCount                  int
	UsingOrderCount             int
	OrderAmount                 int
	OrderDuration               int
	OperationDuration           int
	DrivingMileage              int
	AvgNoFaultOperationDuration int
	CarUsageRate                float32
}

func (s *AdminBiz) GetStatsOverview(ctx context.Context, scenicAreaIDs []int) (*StatsOverview, error) {
	var (
		stats StatsOverview
		err   error
		stime time.Time
		etime time.Time
	)
	stats.UserCount, err = s.repo.GetUserCount(ctx, scenicAreaIDs, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetUserCount error: %w", err)
	}

	stats.CarCount, err = s.repo.GetActivatedCarCount(ctx, scenicAreaIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarCount error: %w", err)
	}
	stats.OrderCount, err = s.repo.GetFormalOrderCount(ctx, scenicAreaIDs, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrderCount error: %w", err)
	}
	stats.UsingOrderCount, err = s.repo.GetUsingFormalOrderCount(ctx, scenicAreaIDs, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetUsingOrderCount error: %w", err)
	}
	stats.OrderAmount, err = s.repo.GetFinishOrderAmount(ctx, scenicAreaIDs, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFinishOrderAmount error: %w", err)
	}
	stats.OrderDuration, err = s.repo.GetOrderDuration(ctx, scenicAreaIDs, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrderDuration error: %w", err)
	}

	carIDs, err := s.repo.GetScenicAreasCarIDs(ctx, scenicAreaIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreasCarIDs error: %w", err)
	}

	cumulatives, err := s.repo.GetCarCumulatives(ctx, carIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarCumulatives error: %w", err)
	}

	nowtime := time.Now()
	var (
		operationDuration   int
		operationFaultTimes int
		drivingMileage      int
	)
	for _, cumulative := range cumulatives {
		operationDuration += int(cumulative.OperationLockDuration + cumulative.OperationManualDuration + cumulative.OperationAutoDuration)
		operationFaultTimes += int(cumulative.OperationFaultTimes)
		drivingMileage += int(cumulative.OperationManualMileage + cumulative.OperationAutoMileage +
			cumulative.MaintainManualMileage + cumulative.MaintainAutoMileage + cumulative.MaintainRemoteMileage)

	}

	stats.OperationDuration = operationDuration
	stats.DrivingMileage = drivingMileage

	if operationFaultTimes > 0 {
		stats.AvgNoFaultOperationDuration = operationDuration / operationFaultTimes
	} else {
		stats.AvgNoFaultOperationDuration = operationDuration
	}

	// 车辆使用率统计
	{
		dayZero := time.Date(nowtime.Year(), nowtime.Month(), nowtime.Day(), 0, 0, 0, 0, time.Local)
		dailyStats, err := s.repo.GetScenicAreaDailyStats(ctx, scenicAreaIDs, typec.PROJT_STIME, dayZero, 0)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaDailyStats error: %w", err)
		}
		allOperationDuration := dailyStats.CarOperationDuration

		hourlyStats, err := s.repo.GetScenicAreaHourlyStats(ctx, scenicAreaIDs, dayZero, nowtime, 0)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaHourlyStats error: %w", err)
		}
		allOperationDuration += hourlyStats.CarOperationDuration

		if allOperationDuration > 0 {
			stats.CarUsageRate = float32(stats.OrderDuration) / float32(allOperationDuration)
		}
	}

	return &stats, nil
}

type GetScenicAreaStats struct {
	OrderAmount              int
	OrderDuration            int
	OrderCountFinish         int
	OrderCountCancel         int
	CarMileage               float32
	CarDurationOperation     float32
	CarCountOperation        int // 累积运营数量
	CarFaultTimes            int
	CarFaultTimesOperation   int
	DayCount                 int
	CarDurationOperationAuto float32 // 自动驾驶时长
	RefundAmountAdmin        int     // 管理员退款金额
	RevenueAmount            int     // 实际营收金额
}

func (s *AdminBiz) GetScenicAreaStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (*GetScenicAreaStats, error) {

	var result GetScenicAreaStats

	dayZero, _ := setime.GetSETimeCurrentDay()

	if stime.Before(dayZero) {
		stime1 := util.IfThen(dayZero.Before(etime), dayZero, etime)
		dailyStats, err := s.repo.GetScenicAreaDailyStats(ctx, scenicAreaIDs, stime, stime1, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaDailyStats error: %w", err)
		}

		result.DayCount = dailyStats.Days
		result.OrderAmount = dailyStats.OrderAmount
		result.OrderDuration = dailyStats.OrderDuration
		result.OrderCountFinish = dailyStats.OrderCountFinish
		result.OrderCountCancel = dailyStats.OrderCountCancel
		result.CarMileage = dailyStats.CarOperationMileage + dailyStats.CarMaintainMileage
		result.CarCountOperation = dailyStats.CarCountOperation
		result.CarDurationOperation = dailyStats.CarOperationDuration
		result.CarDurationOperationAuto = dailyStats.CarOperationAutoDuration
		result.CarFaultTimes = dailyStats.CarOperationFaultTimes + dailyStats.CarMaintainFaultTimes
		result.CarFaultTimesOperation = dailyStats.CarOperationFaultTimes
	}

	if etime.After(dayZero) {
		stime1 := util.IfThen(dayZero.After(stime), dayZero, stime)
		hourlyStats, err := s.repo.GetScenicAreaHourlyStats(ctx, scenicAreaIDs, stime1, etime, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaDailyStats error: %w", err)
		}

		result.DayCount += 1
		result.OrderAmount += hourlyStats.OrderAmount
		result.OrderDuration += hourlyStats.OrderDuration
		result.OrderCountFinish += hourlyStats.OrderCountFinish
		result.OrderCountCancel += hourlyStats.OrderCountCancel
		result.CarMileage += hourlyStats.CarOperationMileage + hourlyStats.CarMaintainMileage
		result.CarDurationOperation += hourlyStats.CarOperationDuration
		result.CarDurationOperationAuto += hourlyStats.CarOperationAutoDuration
		result.CarFaultTimes += hourlyStats.CarOperationFaultTimes + hourlyStats.CarMaintainFaultTimes
		result.CarFaultTimesOperation += hourlyStats.CarOperationFaultTimes

		operationCarCount, err := s.GetScenicAreaOperationCarCount(ctx, scenicAreaIDs, dayZero, etime, period)
		if err != nil {
			return nil, fmt.Errorf("GetScenicAreaOperationCarCount error: %w", err)
		}

		result.CarCountOperation += operationCarCount
	}

	refundAmount, err := s.repo.GetOrderRefundAmount(ctx, scenicAreaIDs, fieldtype.OrderRefundType_Manual, stime, etime)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrderRefundAmount error: %w", err)
	}
	result.RefundAmountAdmin = refundAmount
	result.RevenueAmount = result.OrderAmount - result.RefundAmountAdmin

	return &result, nil
}

func (s *AdminBiz) GetScenicAreaOperationCarCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (int, error) {
	carHourlyStats, err := s.repo.GetScenicAreaCarHourlyStats(ctx, scenicAreaIDs, stime, etime, period)
	if err != nil {
		return 0, fmt.Errorf("repo.GetScenicAreaCarHourlyStats error: %w", err)
	}
	var count int
	for _, val := range carHourlyStats {
		if val.OperationLockDuration+val.OperationManualDuration+val.OperationAutoDuration > typec.CarOperationSec {
			count += 1
		}
	}

	return count, nil
}

func (s *AdminBiz) GetScenicAreaSalesTrends(ctx context.Context, scenicAreaIDs []int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KV, error) {

	var kvs []*KV

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaMonthOrderAmountTrend(ctx, scenicAreaIDs, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d月", val.M),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaDayOrderAmountTrend(ctx, scenicAreaIDs, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaDayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d日", val.D),
				Val: val.Sum,
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetScenicAreaWeekdayOrderAmountTrend(ctx, scenicAreaIDs, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaWeekdayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("周%d", val.Weekday),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetScenicAreaHourOrderAmountTrend(ctx, scenicAreaIDs, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d时", val.H),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetScenicAreaYearOrderAmountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaYearOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%d年", val.Y),
					Val: val.Sum,
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetScenicAreaMonthOrderAmountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val: val.Sum,
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetScenicAreaDayOrderAmountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetDayOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val: val.Sum,
				})
			}
		} else {
			results, err := s.repo.GetScenicAreaHourOrderAmountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetHourOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val: val.Sum,
				})
			}
		}
	}

	return kvs, nil
}

type KF struct {
	Key string
	Val float32
}

// GetScenicAreaSalesAvgs 平均销售额
func (s *AdminBiz) GetScenicAreaSalesAvgs(ctx context.Context, scenicAreaIDs []int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KF, error) {

	var kvs []*KF

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaMonthOrderAmountAvg(ctx, scenicAreaIDs, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d月", val.M),
				Val: float32(val.Sum) / float32(val.Count),
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaDayOrderAmountAvg(ctx, scenicAreaIDs, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaDayOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d日", val.D),
				Val: float32(val.Sum) / float32(val.Count),
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetScenicAreaWeekdayOrderAmountAvg(ctx, scenicAreaIDs, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaWeekdayOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("周%d", val.Weekday),
				Val: float32(val.Sum) / float32(val.Count),
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetScenicAreaHourOrderAmountAvg(ctx, scenicAreaIDs, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaHourOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d时", val.H),
				Val: float32(val.Sum) / float32(val.Count),
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetScenicAreaYearOrderAmountAvg2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaYearOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%d年", val.Y),
					Val: float32(val.Sum) / float32(val.Count),
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetScenicAreaMonthOrderAmountAvg2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val: float32(val.Sum) / float32(val.Count),
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetScenicAreaDayOrderAmountAvg2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaDayOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val: float32(val.Sum) / float32(val.Count),
				})
			}
		} else {
			results, err := s.repo.GetScenicAreaHourOrderAmountAvg2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaHourOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val: float32(val.Sum) / float32(val.Count),
				})
			}
		}
	}

	return kvs, nil
}

type KV2 struct {
	Key  string
	Val1 int
	Val2 int
}

func (s *AdminBiz) GetScenicAreaOrderCounts(ctx context.Context, scenicAreaIDs []int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KV2, error) {

	var kvs []*KV2

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaMonthOrderCountTrend(ctx, scenicAreaIDs, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d月", val.M),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetScenicAreaDayOrderCountTrend(ctx, scenicAreaIDs, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetDayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d日", val.D),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetScenicAreaWeekdayOrderCountTrend(ctx, scenicAreaIDs, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetWeekdayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("周%d", val.Weekday),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetScenicAreaHourOrderCountTrend(ctx, scenicAreaIDs, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d时", val.H),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetScenicAreaYearOrderCountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaYearOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%d年", val.Y),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetScenicAreaMonthOrderCountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetScenicAreaDayOrderCountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetDayOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else {
			results, err := s.repo.GetScenicAreaHourOrderCountTrend2(ctx, scenicAreaIDs, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetHourOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		}
	}

	return kvs, nil
}

type DayOrderStats struct {
	Datetime         string
	OrderAmount      int
	OrderCountFinish int
	OrderCountCancel int
	OrderAmountAvg   float32
}

func (s *AdminBiz) GetScenicAreaDayOrderStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error) {

	total, stats, err := s.repo.GetScenicAreaDayOrderStats(ctx, scenicAreaIDs, stime, etime, period, offset, limit)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetScenicAreaDayOrderStats error: %w", err)
	}

	var result []*DayOrderStats
	for _, val := range stats {
		orderAmountAvg := float32(0)
		if val.OrderCountFinish > 0 {
			orderAmountAvg = float32(val.OrderAmount) / float32(val.OrderCountFinish)
		}

		result = append(result, &DayOrderStats{
			Datetime:         fmt.Sprintf("%d-%d-%d", val.Year, val.Month, val.Day),
			OrderAmount:      val.OrderAmount,
			OrderCountFinish: val.OrderCountFinish,
			OrderCountCancel: val.OrderCountCancel,
			OrderAmountAvg:   orderAmountAvg,
		})
	}

	return total, result, nil
}

func (s *AdminBiz) GetScenicAreaHourOrderCountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*KV, error) {

	results, err := s.repo.GetScenicAreaHourOrderCountStats(ctx, scenicAreaIDs, stime, etime, period)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*KV
	for _, val := range results {
		kvs = append(kvs, &KV{
			Key: fmt.Sprintf("%d时", val.H),
			Val: val.FinishOrderCount + val.CancelOrderCount,
		})
	}

	return kvs, nil
}

func (s *AdminBiz) GetScenicAreaHourOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*KV, error) {
	results, err := s.repo.GetScenicAreaHourOrderAmountStats(ctx, scenicAreaIDs, stime, etime, period)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*KV
	for _, val := range results {
		kvs = append(kvs, &KV{
			Key: fmt.Sprintf("%d时", val.H),
			Val: val.OrderAmount,
		})
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*KV, error) {
	results, err := s.repo.GetCarOrderAmountStats(ctx, scenicAreaIDs, stime, etime, period, 0)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*KV
	for _, val := range results {
		car, err := s.repo.GetCar(ctx, val.CarId)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCar error: %w", err)
		}
		kvs = append(kvs, &KV{
			Key: car.CarName,
			Val: val.Sum,
		})
	}

	return kvs, nil
}

type SalesRank struct {
	CarName     string
	OrderAmount int
}

func (s *AdminBiz) GetCarSalesRanks(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*SalesRank, error) {
	results, err := s.repo.GetCarOrderAmountStats(ctx, scenicAreaIDs, stime, etime, period, 10)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*SalesRank
	for _, val := range results {
		car, err := s.repo.GetCar(ctx, val.CarId)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCar error: %w", err)
		}
		kvs = append(kvs, &SalesRank{
			CarName:     car.CarName,
			OrderAmount: val.Sum,
		})
	}

	return kvs, nil
}

type CarStats struct {
	CarId                int
	DeviceId             string
	CarName              string
	ScenicAreaName       string
	OrderAmount          int
	OrderAmountDayAvg    float32
	OrderCount           int
	OrderAmountCountAvg  float32
	OperationDays        int
	OperationDurationAvg float32
	DrivingMileage       float32
	FaultTimes           int
}

func (s *AdminBiz) GetCarStatisticsList(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*CarStats, error) {

	total, stats, err := s.repo.GetCarsDrivingStats(ctx, scenicAreaIDs, stime, etime, period, offset, limit)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetCarsDrivingStats error: %w", err)
	}

	var list []*CarStats
	for _, val := range stats {
		car, err := s.repo.GetCar(ctx, val.CarId)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetCar error: %w", err)
		}
		scenicArea, err := s.repo.GetScenicArea(ctx, car.ScenicAreaID)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
		}

		orderAmountDayAvg := float32(0)
		orderAmountCountAvg := float32(0)
		operationDurationAvg := float32(0)
		operationDays := int(0)

		if etime.Sub(stime) > 24*time.Hour {
			// 超过24小时，使用日统计
			operationStats, err := s.repo.GetCarOperationStats(ctx, car.ID, stime, etime, period, typec.CarOperationSec)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.GetCarOperationStats error: %w", err)
			}

			if operationStats.Days > 0 {
				orderAmountDayAvg = float32(operationStats.OrderAmount) / float32(operationStats.Days)
			}

			if operationStats.OrderCountFinish > 0 {
				orderAmountCountAvg = float32(operationStats.OrderAmount) / float32(operationStats.OrderCountFinish)
			}

			if operationStats.Days > 0 {
				operationDurationAvg = float32(operationStats.OperationLockDuration+operationStats.OperationManualDuration+operationStats.OperationAutoDuration) / float32(operationStats.Days)
				operationDays = operationStats.Days
			}

		} else {
			// 小于等于24小时，使用时统计
			operationStats, err := s.repo.GetCarOperationStatsHourly(ctx, car.ID, stime, etime, period, typec.CarOperationSec)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.GetCarOperationStats error: %w", err)
			}

			operationDays = 1
			orderAmountDayAvg = float32(operationStats.OrderAmount)
			operationDurationAvg = float32(operationStats.OperationLockDuration + operationStats.OperationManualDuration + operationStats.OperationAutoDuration)

			if operationStats.OrderCountFinish > 0 {
				orderAmountCountAvg = float32(operationStats.OrderAmount) / float32(operationStats.OrderCountFinish)
			}
		}

		list = append(list, &CarStats{
			CarId:                car.ID,
			DeviceId:             car.DeviceID,
			CarName:              car.CarName,
			ScenicAreaName:       scenicArea.Name,
			OrderAmount:          val.OrderAmount,
			OrderAmountDayAvg:    orderAmountDayAvg,
			OrderCount:           val.OrderCountFinish + val.OrderCountCancel,
			OrderAmountCountAvg:  orderAmountCountAvg,
			OperationDays:        operationDays,
			OperationDurationAvg: operationDurationAvg,
			DrivingMileage:       val.OperationManualMileage + val.OperationAutoMileage + val.MaintainManualMileage + val.MaintainAutoMileage + val.MaintainRemoteMileage,
			FaultTimes:           val.OperationFaultTimes + val.MaintainFaultTimes,
		})
	}

	return total, list, nil
}

type CarInfo struct {
	DeviceId        string
	CarName         string
	ModelName       string
	ScenicAreaName  string
	LimitPeople     int
	OperationStatus int
	IsActivated     bool
}

func (s *AdminBiz) GetCarInfo(ctx context.Context, carId int) (*CarInfo, error) {
	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}

	scenicArea, err := s.repo.GetScenicArea(ctx, car.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
	}

	model, err := s.repo.GetModelByID(ctx, car.ModelID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetModelByID error: %w", err)
	}

	return &CarInfo{
		DeviceId:        car.DeviceID,
		CarName:         car.CarName,
		ModelName:       model.ModelName,
		ScenicAreaName:  scenicArea.Name,
		LimitPeople:     car.Passengers,
		OperationStatus: car.UseState,
		IsActivated:     car.State != 1,
	}, nil
}

type GetCarStats struct {
	OrderAmount              int
	OrderDuration            int
	OrderScroeAvg            float32
	OrderCountFinish         int
	OrderCountCancel         int
	OrderAmountDayAvg        float32
	DrivingMileage           float32
	OperationDurationNoFault float32
	FaultTimes               int
	FaultTimesOperation      int
	AlarmTimes               int
	CarOperationDuration     float32
	CarOperationDurationAuto float32
}

func (s *AdminBiz) GetCarStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) (*GetCarStats, error) {
	var (
		result                GetCarStats
		days                  int
		orderScore            int
		operationDuration     float32
		operationDurationAuto float32
		operationFaultTimes   int
	)

	dayZero, _ := setime.GetSETimeCurrentDay()

	// 按天统计
	if stime.Before(dayZero) {
		stime1 := util.IfThen(dayZero.Before(etime), dayZero, etime)
		dailyStats, err := s.repo.GetCarDailyStats(ctx, carId, stime, stime1, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarDailyStats error: %w", err)
		}
		result.OrderAmount = dailyStats.OrderAmount
		result.OrderDuration = dailyStats.OrderDuration
		result.OrderCountFinish = dailyStats.OrderCountFinish
		result.OrderCountCancel = dailyStats.OrderCountCancel
		result.DrivingMileage = dailyStats.OperationManualMileage + dailyStats.OperationAutoMileage + dailyStats.MaintainManualMileage + dailyStats.MaintainAutoMileage + dailyStats.MaintainRemoteMileage
		result.FaultTimes = dailyStats.OperationFaultTimes + dailyStats.MaintainFaultTimes
		result.AlarmTimes = dailyStats.AlarmTimes

		days = dailyStats.Days
		orderScore = dailyStats.OrderScore
		operationDuration = dailyStats.OperationLockDuration + dailyStats.OperationManualDuration + dailyStats.OperationAutoDuration
		operationDurationAuto = dailyStats.OperationAutoDuration
		operationFaultTimes = dailyStats.OperationFaultTimes
	}

	// 按时统计
	if etime.After(dayZero) {
		stime1 := util.IfThen(dayZero.After(stime), dayZero, stime)
		hourlyStats, err := s.repo.GetCarHourlyStats(ctx, carId, stime1, etime, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarHourlyStats error: %w", err)
		}

		result.OrderAmount += hourlyStats.OrderAmount
		result.OrderDuration += hourlyStats.OrderDuration
		result.OrderCountFinish += hourlyStats.OrderCountFinish
		result.OrderCountCancel += hourlyStats.OrderCountCancel
		result.DrivingMileage += hourlyStats.OperationManualMileage + hourlyStats.OperationAutoMileage + hourlyStats.MaintainManualMileage + hourlyStats.MaintainAutoMileage + hourlyStats.MaintainRemoteMileage
		result.FaultTimes += hourlyStats.OperationFaultTimes + hourlyStats.MaintainFaultTimes
		result.AlarmTimes += hourlyStats.AlarmTimes

		days += 1
		orderScore += hourlyStats.OrderScore
		operationDuration += hourlyStats.OperationLockDuration + hourlyStats.OperationManualDuration + hourlyStats.OperationAutoDuration
		operationDurationAuto += hourlyStats.OperationAutoDuration
		operationFaultTimes += hourlyStats.OperationFaultTimes
	}

	orderAmountDayAvg := float32(0)
	if days > 0 {
		orderAmountDayAvg = float32(result.OrderAmount) / float32(days)
	}

	operationDurationNoFault := operationDuration
	if operationFaultTimes > 0 {
		operationDurationNoFault = operationDuration / float32(operationFaultTimes)
	}

	orderScroeAvg := float32(0)
	if result.OrderCountFinish > 0 {
		orderScroeAvg = float32(orderScore) / float32(result.OrderCountFinish)
	}

	result.FaultTimesOperation = operationFaultTimes
	result.CarOperationDuration = operationDuration
	result.CarOperationDurationAuto = operationDurationAuto
	result.OrderAmountDayAvg = orderAmountDayAvg
	result.OperationDurationNoFault = operationDurationNoFault
	result.OrderScroeAvg = orderScroeAvg

	return &result, nil
}

func (s *AdminBiz) GetCarSalesTrends(ctx context.Context, carId int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KV, error) {

	var kvs []*KV

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetCarMonthOrderAmountTrend(ctx, carId, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d月", val.M),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetCarDayOrderAmountTrend(ctx, carId, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetDayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d日", val.D),
				Val: val.Sum,
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetCarWeekdayOrderAmountTrend(ctx, carId, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetWeekdayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("周%d", val.Weekday),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetCarHourOrderAmountTrend(ctx, carId, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV{
				Key: fmt.Sprintf("%d时", val.H),
				Val: val.Sum,
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetCarYearOrderAmountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaYearOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%d年", val.Y),
					Val: val.Sum,
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetCarMonthOrderAmountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val: val.Sum,
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetCarDayOrderAmountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetDayOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val: val.Sum,
				})
			}
		} else {
			results, err := s.repo.GetCarHourOrderAmountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetHourOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV{
					Key: fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val: val.Sum,
				})
			}
		}
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarSalesAvgs(ctx context.Context, carId int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KF, error) {

	var kvs []*KF

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetCarMonthOrderAmountAvg(ctx, carId, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarMonthOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			val2 := float32(0)
			if val.Count > 0 {
				val2 = float32(val.Sum) / float32(val.Count)
			}
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d月", val.M),
				Val: val2,
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetCarDayOrderAmountAvg(ctx, carId, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarDayOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			val2 := float32(0)
			if val.Count > 0 {
				val2 = float32(val.Sum) / float32(val.Count)
			}
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d日", val.D),
				Val: val2,
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetCarWeekdayOrderAmountAvg(ctx, carId, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarWeekdayOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			val2 := float32(0)
			if val.Count > 0 {
				val2 = float32(val.Sum) / float32(val.Count)
			}
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("周%d", val.Weekday),
				Val: val2,
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetCarHourOrderAmountAvg(ctx, carId, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarHourOrderAmountAvg error: %w", err)
		}
		for _, val := range results {
			val2 := float32(0)
			if val.Count > 0 {
				val2 = float32(val.Sum) / float32(val.Count)
			}
			kvs = append(kvs, &KF{
				Key: fmt.Sprintf("%d时", val.H),
				Val: val2,
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetCarYearOrderAmountAvg2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetCarYearOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				val2 := float32(0)
				if val.Count > 0 {
					val2 = float32(val.Sum) / float32(val.Count)
				}
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%d年", val.Y),
					Val: val2,
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetCarMonthOrderAmountAvg2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetCarMonthOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				val2 := float32(0)
				if val.Count > 0 {
					val2 = float32(val.Sum) / float32(val.Count)
				}
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val: val2,
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetCarDayOrderAmountAvg2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetCarDayOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				val2 := float32(0)
				if val.Count > 0 {
					val2 = float32(val.Sum) / float32(val.Count)
				}
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val: val2,
				})
			}
		} else {
			results, err := s.repo.GetCarHourOrderAmountAvg2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetCarHourOrderAmountAvg2 error: %w", err)
			}
			for _, val := range results {
				val2 := float32(0)
				if val.Count > 0 {
					val2 = float32(val.Sum) / float32(val.Count)
				}
				kvs = append(kvs, &KF{
					Key: fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val: val2,
				})
			}
		}
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarOrderCounts(ctx context.Context, carId int, rangeType v1.DateRange_Type, startTime time.Time, endTime time.Time, period int) ([]*KV2, error) {

	var kvs []*KV2

	nowtime := time.Now()

	switch rangeType {
	case v1.DateRange_Year: // year: x-month
		year, _, _ := nowtime.Date()
		results, err := s.repo.GetCarMonthOrderCountTrend(ctx, carId, year, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d月", val.M),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Month: // month: x-day
		year, month, _ := nowtime.Date()
		results, err := s.repo.GetCarDayOrderCountTrend(ctx, carId, year, int(month), period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetDayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d日", val.D),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}

	case v1.DateRange_Week: // week: x-weekday
		year, week := nowtime.ISOWeek()
		results, err := s.repo.GetCarWeekdayOrderCountTrend(ctx, carId, year, week, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetWeekdayOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("周%d", val.Weekday),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Day: // day: x-hour
		year, month, day := nowtime.Date()
		results, err := s.repo.GetCarHourOrderCountTrend(ctx, carId, year, int(month), day, period)
		if err != nil {
			return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
		}
		for _, val := range results {
			kvs = append(kvs, &KV2{
				Key:  fmt.Sprintf("%d时", val.H),
				Val1: val.FinishCount,
				Val2: val.CancelCount,
			})
		}
	case v1.DateRange_Custom: // custom: xxx
		if startTime.IsZero() || endTime.IsZero() {
			return nil, fmt.Errorf("param startTime or endTime is zero")
		}

		dd := endTime.Sub(startTime)
		if dd > 365*24*time.Hour { // > 1年
			results, err := s.repo.GetCarYearOrderCountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaYearOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%d年", val.Y),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else if dd > 30*24*time.Hour { // > 1月
			results, err := s.repo.GetCarMonthOrderCountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetScenicAreaMonthOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%04d年%02d月", val.Y, val.M),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else if dd > 24*time.Hour { // > 1日
			results, err := s.repo.GetCarDayOrderCountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetDayOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%02d月%02d日", val.M, val.D),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		} else {
			results, err := s.repo.GetCarHourOrderCountTrend2(ctx, carId, startTime, endTime, period)
			if err != nil {
				return nil, fmt.Errorf("repo.GetHourOrderAmountTrend2 error: %w", err)
			}
			for _, val := range results {
				kvs = append(kvs, &KV2{
					Key:  fmt.Sprintf("%02d日%02d时", val.D, val.H),
					Val1: val.FinishCount,
					Val2: val.CancelCount,
				})
			}
		}
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarDayOrderStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error) {

	total, stats, err := s.repo.GetCarDayOrderStats(ctx, carId, stime, etime, period, offset, limit)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetScenicAreaDayOrderStats error: %w", err)
	}

	var result []*DayOrderStats
	for _, val := range stats {
		val2 := float32(0)
		if val.OrderCountFinish > 0 {
			val2 = float32(val.OrderAmount) / float32(val.OrderCountFinish)
		}

		result = append(result, &DayOrderStats{
			Datetime:         fmt.Sprintf("%d-%d-%d", val.Year, val.Month, val.Day),
			OrderAmount:      val.OrderAmount,
			OrderCountFinish: val.OrderCountFinish,
			OrderCountCancel: val.OrderCountCancel,
			OrderAmountAvg:   val2,
		})
	}

	return total, result, nil
}

func (s *AdminBiz) GetCarOrderList(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.Order, error) {
	return s.repo.GetCarOrderList(ctx, carId, stime, etime, period, offset, limit)
}

func (s *AdminBiz) GetCarHourOrderCountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*KV, error) {
	results, err := s.repo.GetCarHourOrderCountStats(ctx, carId, stime, etime, period)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*KV
	for _, val := range results {
		kvs = append(kvs, &KV{
			Key: fmt.Sprintf("%d时", val.H),
			Val: val.FinishOrderCount + val.CancelOrderCount,
		})
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarHourOrderAmountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*KV, error) {
	results, err := s.repo.GetCarHourOrderAmountStats(ctx, carId, stime, etime, period)
	if err != nil {
		return nil, fmt.Errorf("repo.GetHourOrderAmountTrend error: %w", err)
	}
	var kvs []*KV
	for _, val := range results {
		kvs = append(kvs, &KV{
			Key: fmt.Sprintf("%d时", val.H),
			Val: val.OrderAmount,
		})
	}

	return kvs, nil
}

func (s *AdminBiz) GetCarAlarmList(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.CarAlarm, error) {
	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetCar error: %w", err)
	}
	return s.repo.GetCarAlarmList(ctx, car.DeviceID, stime, etime, period, offset, limit)
}

type KV struct {
	Key string
	Val int
}

func (s *AdminBiz) GetScenicAreaSalesRanks(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*repo.ScenicOrderAmountStats, error) {
	return s.repo.GetScenicAreaOrderAmountHourly(ctx, scenicAreaIDs, stime, etime, period, 10)
}

type ScenicAreaStats struct {
	ScenicAreaCode          string
	ScenicAreaName          string
	OrderAmount             int
	OrderCountFinish        int
	OrderCountCancel        int
	OrderDuration           int
	CarMileage              float32
	CarCount                int
	CarCountDayAvgOperation float32
}

func (s *AdminBiz) GetScenicAreaStatisticsList(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ScenicAreaStats, error) {

	total, stats, err := s.repo.GetScenicAreasStatsHourly(ctx, scenicAreaIDs, stime, etime, period, offset, limit)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetScenicAreasStats error: %w", err)
	}

	var list []*ScenicAreaStats
	for _, val := range stats {
		scenicArea, err := s.repo.GetScenicArea(ctx, val.ScenicAreaId)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
		}
		carCount, err := s.repo.GetScenicAreaActivedCarCount(ctx, val.ScenicAreaId)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetScenicAreaCarCount error: %w", err)
		}
		avgCount, err := s.repo.GetScenicAreaCarCountDayAvgOperation(ctx, val.ScenicAreaId, stime, etime, period)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetScenicAreaCarCountDayAvgOperation error: %w", err)
		}
		list = append(list, &ScenicAreaStats{
			ScenicAreaCode:          scenicArea.Code,
			ScenicAreaName:          scenicArea.Name,
			OrderAmount:             val.OrderAmount,
			OrderCountFinish:        val.OrderCountFinish,
			OrderCountCancel:        val.OrderCountCancel,
			OrderDuration:           val.OrderDuration,
			CarMileage:              val.CarOperationMileage + val.CarMaintainMileage,
			CarCount:                carCount,
			CarCountDayAvgOperation: avgCount,
		})
	}

	return total, list, nil
}

func (s *AdminBiz) GetCarAlarmLevelRank(ctx context.Context, carId int, stime time.Time, etime time.Time) ([]*repo.AlarmLevelRank, error) {
	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}
	return s.repo.GetCarAlarmLevelRank(ctx, car.DeviceID, stime, etime)
}

func (s *AdminBiz) GetCarAlarmModuleRank(ctx context.Context, carId int, stime time.Time, etime time.Time) ([]*repo.AlarmModuleRank, error) {
	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}
	return s.repo.GetCarAlarmModuleRank(ctx, car.DeviceID, stime, etime)
}

func (s *AdminBiz) GetCarAlarmIDRank(ctx context.Context, carId int, stime time.Time, etime time.Time) ([]*repo.AlarmIDRank, error) {
	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}
	return s.repo.GetCarAlarmIDRank(ctx, car.DeviceID, stime, etime)
}

func (s *AdminBiz) GetCarLogUploadList(ctx context.Context, carId int, offset int, limit int) (int, []*ent.CarLogUpload, error) {
	return s.repo.GetCarLogUploadList(ctx, carId, offset, limit)
}
