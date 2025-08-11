package biz

import (
	"math"
	"time"

	"grmicro/pkg/libs/util"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"
)

type OrderBilling struct {
	TimeSecond            int // 时长（单位：秒）
	MileageMeter          int // 里程（单位：米）
	TicketCount           int // 购票数量（单位：张）
	StopCount             int // 站数（单位：站）
	OrderAmount           int // 实付金额（单位：分）
	OriginalAmount        int // 订单原价（单位：分）
	CouponId              int // 优惠卷ID
	CouponLimitAmount     int // 优惠卷限制金额
	CouponDeductionAmount int // 优惠卷减免金额
}

// CalcOrderAmount 计算订单费用
func (biz *OrderBiz) CalcOrderAmount(billing *ent.OrderBilling) (*OrderBilling, error) {
	if billing.Type == fieldtype.OrderBillingType_Flight {
		// 按班次计费
		orderAmountPer := 0
		stopCount := billing.CumulativeStop
		if billing.CumulativeStop < billing.StartStopUnit {
			orderAmountPer = billing.StartStopPrice * billing.CumulativeStop
			stopCount = 0
		} else {
			orderAmountPer = billing.StartStopPrice * billing.StartStopUnit
			stopCount = billing.CumulativeStop - billing.StartStopUnit
		}
		if stopCount > 0 && billing.NormalStopUnit > 0 {
			orderAmountPer += billing.NormalStopPrice * ((stopCount + (billing.NormalStopUnit - 1)) / billing.NormalStopUnit)
		}

		isCouponUsed := false
		originalAmount := billing.TicketCount * orderAmountPer
		orderAmount := originalAmount
		if billing.CouponID > 0 && originalAmount >= billing.CouponLimitAmount && originalAmount > 0 {
			orderAmount = originalAmount - billing.CouponDeductionAmount
			isCouponUsed = true
		}

		cappedAmount := billing.CappedAmount * billing.TicketCount
		if orderAmount > cappedAmount {
			orderAmount = cappedAmount

		} else if orderAmount < 0 {
			orderAmount = 0
		}

		return &OrderBilling{
			StopCount:             billing.CumulativeStop,
			TicketCount:           billing.TicketCount,
			OriginalAmount:        originalAmount,
			OrderAmount:           orderAmount,
			CouponId:              util.IfThen(isCouponUsed, billing.CouponID, 0),
			CouponLimitAmount:     util.IfThen(isCouponUsed, billing.CouponLimitAmount, 0),
			CouponDeductionAmount: util.IfThen(isCouponUsed, billing.CouponDeductionAmount, 0),
		}, nil
	}

	useMeter := billing.CumulativeMeter
	useSecond := float64(billing.CumulativeSecond)
	if !billing.StartTime.IsZero() {
		useSecond = useSecond + time.Since(billing.StartTime).Seconds()
	}

	// 封顶价为0 或 未使用
	if billing.CappedAmount <= 0 || useSecond <= 0 {
		return &OrderBilling{
			TimeSecond:     int(useSecond),
			MileageMeter:   int(useMeter),
			OrderAmount:    0,
			OriginalAmount: 0,
		}, nil
	}

	// 起步价
	if useSecond <= float64(billing.StartTimeUnit) {
		return &OrderBilling{
			TimeSecond:     int(useSecond),
			MileageMeter:   int(useMeter),
			OrderAmount:    billing.StartTimePrice,
			OriginalAmount: billing.StartTimePrice,
		}, nil
	}

	// 正常计费：起步价+正常费用
	normalSecond := useSecond - float64(billing.StartTimeUnit)
	totalOrderAmount := billing.StartTimePrice + billing.NormalTimePrice*int(math.Ceil(normalSecond/float64(billing.NormalTimeUnit)))

	if totalOrderAmount > billing.CappedAmount {
		// 封顶价
		return &OrderBilling{
			TimeSecond:     int(useSecond),
			MileageMeter:   int(useMeter),
			OrderAmount:    billing.CappedAmount,
			OriginalAmount: billing.CappedAmount,
		}, nil
	}

	return &OrderBilling{
		TimeSecond:     int(useSecond),
		MileageMeter:   int(useMeter),
		OrderAmount:    totalOrderAmount,
		OriginalAmount: totalOrderAmount,
	}, nil
}
