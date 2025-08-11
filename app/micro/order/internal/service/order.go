package service

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/util"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"grmicro/app/micro/order/internal/biz"
	"grmicro/app/micro/order/internal/repo"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
)

type OrderService struct {
	carorderV1.UnimplementedCarOrderServer

	appConf *configV1.App
	biz     *biz.OrderBiz
	log     *log.Helper
}

func NewOrderService(appConf *configV1.App, biz *biz.OrderBiz, logger log.Logger) *OrderService {
	return &OrderService{
		appConf: appConf,
		biz:     biz,
		log:     log.NewHelper(logger),
	}
}

func (s *OrderService) GetOrder(ctx context.Context, req *carorderV1.GetOrderRequest) (*carorderV1.Order, error) {
	var (
		order *ent.Order
		err   error
	)
	if req.OrderId > 0 {
		order, err = s.biz.GetOrder(ctx, int(req.OrderId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetOrder error: %w", err)
		}
	} else if req.OrderNo != "" {
		order, err = s.biz.GetOrderByOrderNo(ctx, req.OrderNo)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetOrderByOrderNo error: %w", err)
		}
	} else {
		return nil, s.toSvcErrf(ctx, "param orderId and orderNo can not empty at same time")
	}

	pbOrder, err := s.toPbOrder(ctx, order)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "toPbOrder error: %w", err)
	}
	return pbOrder, nil
}

func (s *OrderService) GetGoingOrder(ctx context.Context, req *carorderV1.GetGoingOrderRequest) (*carorderV1.GetGoingOrderReply, error) {
	order, err := s.biz.GetGoingOrder(ctx, int(req.UserId))
	if err != nil {
		return nil, fmt.Errorf("GetGoingOrder error: %w", err)
	}
	var pbOrder *carorderV1.Order
	if order != nil {
		pbOrder, err = s.toPbOrder(ctx, order)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "toPbOrder error: %w", err)
		}
	}
	return &carorderV1.GetGoingOrderReply{
		Order: pbOrder,
	}, nil
}

func (s *OrderService) GetOrderList(ctx context.Context, req *carorderV1.GetOrderListRequest) (*carorderV1.GetOrderListReply, error) {
	page, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))

	total, orders, err := s.biz.GetOrderList(ctx, &repo.GetOrderList{
		ScenicAreaIds: util.IntSlice(req.ScenicAreaIds),
		OrderNo:       req.OrderNo,
		UserId:        int(req.UserId),
		Nickname:      req.Nickname,
		Phone:         req.Phone,
		CarId:         int(req.CarId),
		DeviceId:      req.DeviceId,
		CarName:       req.CarName,
		OrderStates:   util.IntSlice(req.OrderStates),
		DepositState:  int(req.DepositState),
		Offset:        offset,
		Limit:         pageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "GetOrderList error: %w", err)
	}

	var list []*carorderV1.Order
	for _, order := range orders {
		pbOrder, err := s.toPbOrder(ctx, order)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "toPbOrder error: %w", err)
		}
		list = append(list, pbOrder)
	}

	return &carorderV1.GetOrderListReply{
		Orders:     list,
		PageNo:     int32(page),
		PageSize:   int32(pageSize),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

func (s *OrderService) CreateOrder(ctx context.Context, req *carorderV1.CreateOrderRequest) (*carorderV1.Order, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	order, err := s.biz.CreateOrder(ctx, operator, int(req.UserId), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CreateOrder error: %w", err)
	}

	pbOrder, err := s.toPbOrder(ctx, order)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "toPbOrder error: %w", err)
	}

	return pbOrder, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, req *carorderV1.CancelOrderRequest) (*carorderV1.CancelOrderReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CancelOrder(ctx, operator, int(req.OrderId), req.Reason)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CancelOrder error: %w", err)
	}
	return &carorderV1.CancelOrderReply{}, nil
}

func (s *OrderService) StartOrder(ctx context.Context, req *carorderV1.StartOrderRequest) (*carorderV1.StartOrderReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.StartOrder(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "StartOrder error: %w", err)
	}

	return &carorderV1.StartOrderReply{}, nil
}

func (s *OrderService) FinishOrder(ctx context.Context, req *carorderV1.FinishOrderRequest) (*carorderV1.FinishOrderReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.FinishOrder(ctx, operator, int(req.OrderId), req.Remark)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "FinishOrder error: %w", err)
	}
	return &carorderV1.FinishOrderReply{}, nil
}

func (s *OrderService) CommentOrder(ctx context.Context, req *carorderV1.CommentOrderRequest) (*carorderV1.CommentOrderReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")

	} else if operator.Role != zzzV1.Operator_ROLE_USER {
		return nil, s.toSvcErrf(ctx, "not user role")
	}

	err := s.biz.CommentOrder(ctx, operator, int(req.OrderId), int(req.Score), req.Content)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CommentOrder error: %w", err)
	}
	return &carorderV1.CommentOrderReply{}, nil
}

func (s *OrderService) CheckOrderTimeoutAbort(ctx context.Context, req *carorderV1.CheckOrderTimeoutAbortRequest) (*carorderV1.CheckOrderTimeoutAbortReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CheckOrderTimeoutAbort(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CheckOrderTimeoutAbort error: %w", err)
	}
	return &carorderV1.CheckOrderTimeoutAbortReply{}, nil
}

func (s *OrderService) CheckOrderExpiredClose(ctx context.Context, req *carorderV1.CheckOrderExpiredCloseRequest) (*carorderV1.CheckOrderExpiredCloseReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CheckOrderExpiredClose(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CheckOrderExpiredClose error: %w", err)
	}
	return &carorderV1.CheckOrderExpiredCloseReply{}, nil
}

func (s *OrderService) CheckOrderTimeoutCancel(ctx context.Context, req *carorderV1.CheckOrderTimeoutCancelRequest) (*carorderV1.CheckOrderTimeoutCancelReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CheckOrderTimeoutCancel(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CheckOrderTimeoutCancel error: %w", err)
	}
	return &carorderV1.CheckOrderTimeoutCancelReply{}, nil
}

func (s *OrderService) PrepayOrder(ctx context.Context, req *carorderV1.PrepayOrderRequest) (*carorderV1.PrepayOrderReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	payParam, err := s.biz.PrepayOrder(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "PrepayOrder error: %w", err)
	}
	return &carorderV1.PrepayOrderReply{
		PayParam: payParam,
	}, nil
}

func (s *OrderService) CancelPayment(ctx context.Context, req *carorderV1.CancelPaymentRequest) (*carorderV1.CancelPaymentReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CancelPayment(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CancelPayment error: %w", err)
	}
	return &carorderV1.CancelPaymentReply{}, nil
}

func (s *OrderService) LaunchOrderRefund(ctx context.Context, req *carorderV1.LaunchOrderRefundRequest) (*carorderV1.LaunchOrderRefundReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.LaunchOrderRefund(ctx, operator, int(req.OrderId), int(req.RefundAmount), req.RefundReason, nil)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "LaunchOrderRefund error: %w", err)
	}
	return &carorderV1.LaunchOrderRefundReply{}, nil
}

func (s *OrderService) ExecuteOrderRefund(ctx context.Context, req *carorderV1.ExecuteOrderRefundRequest) (*carorderV1.ExecuteOrderRefundReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.ExecuteOrderRefund(ctx, operator, int(req.RefundId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "ExecuteOrderRefund error: %w", err)
	}
	return &carorderV1.ExecuteOrderRefundReply{}, nil
}

func (s *OrderService) GetOrderRefunds(ctx context.Context, req *carorderV1.GetOrderRefundsRequest) (*carorderV1.GetOrderRefundsReply, error) {
	refunds, err := s.biz.GetOrderRefunds(ctx, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "GetOrderRefunds error: %w", err)
	}

	var list []*carorderV1.OrderRefund
	for _, refund := range refunds {
		var finishTime *timestamppb.Timestamp
		if refund.FinishTime != nil {
			finishTime = timestamppb.New(*refund.FinishTime)
		}
		list = append(list, &carorderV1.OrderRefund{
			Id:           int32(refund.ID),
			Type:         int32(refund.Type),
			InitiatorId:  int32(refund.InitiatorID),
			ScenicAreaId: int32(refund.ScenicAreaID),
			OrderId:      int32(refund.OrderID),
			OrderNo:      refund.OrderNo,
			RefundNo:     refund.RefundNo,
			WxRefundId:   refund.WxRefundID,
			RefundAmount: int32(refund.RefundAmount),
			State:        int32(refund.State),
			Remark:       refund.Remark,
			Errmsg:       refund.Errmsg,
			FinishTime:   finishTime,
			CreateTime:   timestamppb.New(refund.CreateTime),
			UpdateTime:   timestamppb.New(refund.UpdateTime),
		})
	}

	return &carorderV1.GetOrderRefundsReply{
		Refunds: list,
	}, nil
}

func (s *OrderService) GetOrderBilling(ctx context.Context, req *carorderV1.GetOrderBillingRequest) (*carorderV1.OrderBilling, error) {
	bill, err := s.biz.GetOrderBilling(ctx, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "GetOrderBilling error: %w", err)
	}
	return bill, nil
}

func (s *OrderService) ExecuteOrderSharing(ctx context.Context, req *carorderV1.ExecuteOrderSharingRequest) (*carorderV1.ExecuteOrderSharingReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.ExecuteOrderSharing(ctx, operator, int(req.SharingId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "ExecuteOrderSharing error: %w", err)
	}
	return &carorderV1.ExecuteOrderSharingReply{}, nil
}

func (s *OrderService) CheckOrderSharingResult(ctx context.Context, req *carorderV1.CheckOrderSharingResultRequest) (*carorderV1.CheckOrderSharingResultReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CheckOrderSharingResult(ctx, operator, int(req.SharingId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CheckOrderSharingResult error: %w", err)
	}
	return &carorderV1.CheckOrderSharingResultReply{}, nil
}

func (s *OrderService) EmitSOSEvent(ctx context.Context, req *carorderV1.EmitSOSEventRequest) (*carorderV1.EmitSOSEventReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.EmitSOSEvent(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "EmitSOSEvent error: %w", err)
	}
	return &carorderV1.EmitSOSEventReply{}, nil
}

func (s *OrderService) CancelSOSEvent(ctx context.Context, req *carorderV1.CancelSOSEventRequest) (*carorderV1.CancelSOSEventReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CancelSOSEvent(ctx, operator, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CancelSOSEvent error: %w", err)
	}
	return &carorderV1.CancelSOSEventReply{}, nil
}

func (s *OrderService) toPbOrder(ctx context.Context, order *ent.Order) (*carorderV1.Order, error) {

	refundState := 0
	useTimeSecond := order.UseTimeSecond
	useMileageMeter := order.UseMileageMeter
	orderAmount := order.OrderAmount
	refundAmount := order.RefundedAmount

	if order.OrderState == fieldstate.OrderState_PendingRefund ||
		order.OrderState == fieldstate.OrderState_Completed ||
		order.OrderState == fieldstate.OrderState_Cancelled {

		orderRefund, err := s.biz.GetOrderRefundByOrderID(ctx, order.ID)
		if err != nil {
			if !ent.IsNotFound(err) {
				return nil, fmt.Errorf("biz.GetOrderRefundByOrderID error: %w", err)
			}
			// no refund
		} else {
			refundState = orderRefund.State
			// refundAmount = orderRefund.RefundAmount
		}
	} else {
		// 进行中
		billing, err := s.biz.GetOrderBillingByOrderID(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("obiz.GetOrderBillingByOrderID error: %w", err)
		}

		orderBilling, err := s.biz.CalcOrderAmount(billing)
		if err != nil {
			return nil, fmt.Errorf("biz.CalcOrderAmount erorr: %w", err)
		}

		useTimeSecond = orderBilling.TimeSecond
		useMileageMeter = orderBilling.MileageMeter
		orderAmount = orderBilling.OrderAmount
	}

	var (
		depositTime *timestamppb.Timestamp
		finishTime  *timestamppb.Timestamp
	)

	if !order.DepositTime.IsZero() {
		depositTime = timestamppb.New(order.DepositTime)
	}
	if !order.FinishTime.IsZero() {
		finishTime = timestamppb.New(order.FinishTime)
	}

	pbOrder := &carorderV1.Order{
		Id:              int32(order.ID),
		Type:            int32(order.Type),
		Period:          int32(order.Period),
		OrderNo:         order.OrderNo,
		WxTxId:          order.WxTxID,
		ScenicAreaId:    int32(order.ScenicAreaID),
		MchId:           order.MchID,
		ScenicAreaName:  order.ScenicAreaName,
		UserId:          int32(order.UserID),
		OpenId:          order.OpenID,
		Nickname:        order.Nickname,
		Phone:           order.Phone,
		CarId:           int32(order.CarID),
		DeviceId:        order.DeviceID,
		CarName:         order.CarName,
		CarLicensePlate: order.CarLicensePlate,
		ModelId:         int32(order.ModelID),
		ModelName:       order.ModelName,
		CouponId:        int32(order.CouponID),
		CouponName:      order.CouponName,
		UseMileageMeter: int32(useMileageMeter),
		UseTimeSecond:   int32(useTimeSecond),
		DepositAmount:   int32(order.DepositAmount),
		OriginalAmount:  int32(order.OriginalAmount),
		OrderAmount:     int32(orderAmount),
		RefundedAmount:  int32(refundAmount),
		CouponAmount:    int32(order.CouponAmount),
		OrderState:      int32(order.OrderState),
		DepositState:    int32(order.DepositState),
		EmergencyState:  int32(order.EmergencyState),
		IsTestOrder:     order.IsTestOrder,
		IsCancel:        order.IsCancel,
		IsProfitSharing: order.IsProfitSharing,
		Remark:          order.Remark,
		UserScore:       int32(order.UserScore),
		UserComment:     order.UserComment,
		DepositTime:     depositTime,
		FinishTime:      finishTime,
		CreateTime:      timestamppb.New(order.CreateTime),
		UpdateTime:      timestamppb.New(order.UpdateTime),
		RefundState:     int32(refundState),
	}
	return pbOrder, nil
}

func (s *OrderService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *OrderService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
