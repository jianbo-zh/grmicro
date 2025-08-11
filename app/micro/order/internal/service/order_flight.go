package service

import (
	"context"
	"fmt"
	"grmicro/app/micro/order/internal/biz"
	"grmicro/app/micro/order/internal/repo"

	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/util"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// EstimateFlightOrderAmount 预估班次订单金额
func (s *OrderService) EstimateFlightOrderAmount(ctx context.Context, req *carorderV1.EstimateFlightOrderAmountRequest) (*carorderV1.EstimateFlightOrderAmountReply, error) {
	stopsNum := req.EndStopIndex - req.StartStopIndex
	if stopsNum <= 0 {
		return nil, s.toSvcErrf(ctx, "start stop index must be less than end stop index")
	}
	orderAmount, err := s.biz.EstimateFlightOrderAmount(ctx, req.FlightId, req.EndStopIndex-req.StartStopIndex, req.TicketCount)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.EstimateFlightOrderAmount error: %w", err)
	}
	return &carorderV1.EstimateFlightOrderAmountReply{
		OrderAmount: int32(orderAmount),
	}, nil
}

// CancelFlightOrders 取消班次，取消未完成的订单
func (s *OrderService) CancelUnuseFlightOrders(ctx context.Context, req *carorderV1.CancelUnuseFlightOrdersRequest) (*emptypb.Empty, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CancelUnuseFlightOrders(ctx, operator, int(req.CarId), int(req.FlightId), util.IntSlice(req.StartStopIndex))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CancelUnuseFlightOrders error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// CancelFlightOrders 取消班次，取消未完成的订单
func (s *OrderService) CancelInuseFlightOrders(ctx context.Context, req *carorderV1.CancelInuseFlightOrdersRequest) (*emptypb.Empty, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.CancelInuseFlightOrders(ctx, operator, int(req.CarId), int(req.FlightId), util.IntSlice(req.EndStopIndex))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CancelFlightOrders error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// FinishFlightOrders 车辆到站，完成订单
func (s *OrderService) FinishInuseFlightOrders(ctx context.Context, req *carorderV1.FinishInuseFlightOrdersRequest) (*emptypb.Empty, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.FinishInuseFlightOrders(ctx, operator, int(req.CarId), int(req.FlightId), util.IntSlice(req.EndStopIndex))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FinishFlightOrders error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// [用户]获取用户优惠卷
func (s *OrderService) GetUserCoupons(ctx context.Context, req *carorderV1.GetUserCouponsRequest) (*carorderV1.GetUserCouponsReply, error) {
	coupons, err := s.biz.GetUserCoupons(ctx, int(req.UserId), int(req.ScenicAreaId), int(req.State))
	if err != nil {
		return nil, fmt.Errorf("biz.GetuserCoupons error: %w", err)
	}
	var list []*carorderV1.Coupon
	for _, coupon := range coupons {
		list = append(list, &carorderV1.Coupon{
			Id:             int32(coupon.ID),
			ScenicAreaId:   int32(util.FromPtr(coupon.ScenicAreaID)),
			Name:           coupon.Name,
			CouponNo:       coupon.CouponNo,
			UserId:         int32(coupon.UserID),
			LimitAmount:    int32(coupon.LimitAmount),
			CouponAmount:   int32(coupon.CouponAmount),
			State:          int32(coupon.State),
			ValidStartTime: timestamppb.New(coupon.ValidStartTime),
			ValidEndTime:   timestamppb.New(coupon.ValidEndTime),
			CreateTime:     timestamppb.New(coupon.CreateTime),
		})
	}
	return &carorderV1.GetUserCouponsReply{
		Coupons: list,
	}, nil
}

// [用户]发放用户优惠卷
func (s *OrderService) IssueUserCoupon(ctx context.Context, req *carorderV1.IssueUserCouponRequest) (*emptypb.Empty, error) {

	_, err := s.biz.CreateCoupon(ctx, &biz.CreateCoupon{
		ScenicAreaId:   int(req.ScenicAreaId),
		Name:           req.Name,
		UserId:         int(req.UserId),
		LimitAmount:    int(req.LimitAmount),
		CouponAmount:   int(req.CouponAmount),
		ValidStartTime: req.ValidStartTime.AsTime(),
		ValidEndTime:   req.ValidEndTime.AsTime(),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateCoupon error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

// 获取班次订单
func (s *OrderService) GetFlightOrder(ctx context.Context, req *carorderV1.GetFlightOrderRequest) (*carorderV1.FlightOrder, error) {

	flightOrder, err := s.biz.GetFlightOrder(ctx, int(req.OrderId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetFlightOrder error: %w", err)
	}

	o1, err := s.toPbOrder(ctx, flightOrder.Order)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.toPbOrder error: %w", err)
	}

	return &carorderV1.FlightOrder{
		Order:            o1,
		FlightId:         int32(flightOrder.OrderFlight.FlightID),
		FlightNo:         flightOrder.OrderFlight.FlightNo,
		FlightState:      flightOrder.Flight.State,
		FlightCurrStopId: flightOrder.Flight.CurrStopId,
		RouteId:          int32(flightOrder.OrderFlight.RouteID),
		RouteName:        flightOrder.OrderFlight.RouteName,
		StartStopId:      int32(flightOrder.OrderFlight.StartStopID),
		StartStopIndex:   int32(flightOrder.OrderFlight.StartStopIndex),
		EndStopId:        int32(flightOrder.OrderFlight.EndStopID),
		EndStopIndex:     int32(flightOrder.OrderFlight.EndStopIndex),
		TicketCount:      int32(flightOrder.OrderFlight.TicketCount),
	}, nil
}

// [用户]创建班次订单
func (s *OrderService) CreateFlightOrder(ctx context.Context, req *carorderV1.CreateFlightOrderRequest) (*carorderV1.FlightOrder, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	if req.StartStopIndex == req.EndStopIndex {
		return nil, s.toSvcErrf(ctx, "start or end stop can not equal")
	}

	flightOrder, err := s.biz.CreateFlightOrder(ctx, operator, &biz.CreateFlightOrderRequest{
		UserId:         req.UserId,
		FlightId:       req.FlightId,
		StartStopIndex: req.StartStopIndex,
		EndStopIndex:   req.EndStopIndex,
		TicketCount:    req.TicketCount,
		CouponNo:       req.CouponNo,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "CreateFlightOrder error: %w", err)
	}

	o1, err := s.toPbOrder(ctx, flightOrder.Order)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.toPbOrder error: %w", err)
	}

	return &carorderV1.FlightOrder{
		Order:            o1,
		FlightId:         int32(flightOrder.OrderFlight.FlightID),
		FlightNo:         flightOrder.OrderFlight.FlightNo,
		FlightState:      flightOrder.Flight.State,
		FlightCurrStopId: flightOrder.Flight.CurrStopId,
		RouteId:          int32(flightOrder.OrderFlight.RouteID),
		RouteName:        flightOrder.OrderFlight.RouteName,
		StartStopId:      int32(flightOrder.OrderFlight.StartStopID),
		EndStopId:        int32(flightOrder.OrderFlight.EndStopID),
		TicketCount:      int32(flightOrder.OrderFlight.TicketCount),
	}, nil
}

// [用户]获取班次订单列表
func (s *OrderService) GetFlightOrderList(ctx context.Context, req *carorderV1.GetFlightOrderListRequest) (*carorderV1.GetFlightOrderListReply, error) {

	pageNo, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))
	total, flightOrders, err := s.biz.GetFlightOrderList(ctx, &biz.GetFlightOrderList{
		UserId: int(req.UserId),
		State:  int(req.State),
		Offset: offset,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetFlightOrderList error: %w", err)
	}

	var list []*carorderV1.FlightOrder
	for _, fo := range flightOrders {
		o1, err := s.toPbOrder(ctx, fo.Order)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "s.toPbOrder error: %w", err)
		}

		list = append(list, &carorderV1.FlightOrder{
			Order:            o1,
			FlightId:         int32(fo.OrderFlight.FlightID),
			FlightNo:         fo.OrderFlight.FlightNo,
			FlightState:      fo.Flight.State,
			FlightCurrStopId: fo.Flight.CurrStopId,
			RouteId:          int32(fo.OrderFlight.RouteID),
			RouteName:        fo.OrderFlight.RouteName,
			StartStopId:      int32(fo.OrderFlight.StartStopID),
			EndStopId:        int32(fo.OrderFlight.EndStopID),
			StartStopIndex:   int32(fo.OrderFlight.StartStopIndex),
			EndStopIndex:     int32(fo.OrderFlight.EndStopIndex),
			TicketCount:      int32(fo.OrderFlight.TicketCount),
		})
	}

	return &carorderV1.GetFlightOrderListReply{
		Orders:     list,
		PageSize:   int32(pageSize),
		PageNo:     int32(pageNo),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

// [用户]获取订单申诉
func (s *OrderService) GetOrderAppeal(ctx context.Context, req *carorderV1.GetOrderAppealRequest) (*carorderV1.OrderAppeal, error) {
	orderAppeal, err := s.biz.GetOrderAppeal(ctx, int(req.AppealId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetOrderAppeal error: %w", err)
	}
	return &carorderV1.OrderAppeal{
		Id:             int32(orderAppeal.ID),
		ScenicAreaId:   int32(orderAppeal.ScenicAreaID),
		UserId:         int32(orderAppeal.UserID),
		OrderId:        int32(orderAppeal.OrderID),
		OrderNo:        orderAppeal.OrderNo,
		Type:           int32(orderAppeal.Type),
		EndStopId:      int32(orderAppeal.EndStopID),
		EndStopImageId: int32(orderAppeal.EndStopImageID),
		State:          int32(orderAppeal.State),
		RefundAmount:   int32(orderAppeal.RefundAmount),
		UserComment:    orderAppeal.UserComment,
		ReviewComment:  orderAppeal.ReviewComment,
		RefundTime:     util.ToPbTimestamp1(orderAppeal.RefundTime),
		ReviewTime:     util.ToPbTimestamp1(orderAppeal.ReviewTime),
		CreateTime:     util.ToPbTimestamp0(orderAppeal.CreateTime),
	}, nil
}

// [用户]创建订单申诉
func (s *OrderService) CreateOrderAppeal(ctx context.Context, req *carorderV1.CreateOrderAppealRequest) (*carorderV1.OrderAppeal, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	orderAppeal, err := s.biz.CreateOrderAppeal(ctx, operator, &biz.CreateOrderAppeal{
		UserId:         req.UserId,
		OrderId:        req.OrderId,
		AppealType:     req.AppealType,
		EndStopIndex:   req.EndStopIndex,
		EndStopImageId: req.EndStopImageId,
		Comment:        req.Comment,
	})
	if err != nil {
		return nil, fmt.Errorf("biz.CreateOrderAppeal error: %w", err)
	}
	return &carorderV1.OrderAppeal{
		Id:             int32(orderAppeal.ID),
		ScenicAreaId:   int32(orderAppeal.ScenicAreaID),
		UserId:         int32(orderAppeal.UserID),
		OrderId:        int32(orderAppeal.OrderID),
		OrderNo:        orderAppeal.OrderNo,
		Type:           int32(orderAppeal.Type),
		EndStopId:      int32(orderAppeal.EndStopID),
		EndStopIndex:   int32(orderAppeal.EndStopIndex),
		EndStopImageId: int32(orderAppeal.EndStopImageID),
		State:          int32(orderAppeal.State),
		RefundAmount:   int32(orderAppeal.RefundAmount),
		UserComment:    orderAppeal.UserComment,
		ReviewComment:  orderAppeal.ReviewComment,
		RefundTime:     util.ToPbTimestamp1(orderAppeal.RefundTime),
		ReviewTime:     util.ToPbTimestamp1(orderAppeal.ReviewTime),
		CreateTime:     util.ToPbTimestamp0(orderAppeal.CreateTime),
	}, nil
}

// [用户]取消订单申诉
func (s *OrderService) CancelOrderAppeal(ctx context.Context, req *carorderV1.CancelOrderAppealRequest) (*emptypb.Empty, error) {
	err := s.biz.CancelOrderAppeal(ctx, int(req.AppealId))
	if err != nil {
		return nil, fmt.Errorf("biz.CancelOrderAppeal error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// [用户]订单申诉列表
func (s *OrderService) GetOrderAppealList(ctx context.Context, req *carorderV1.GetOrderAppealListRequest) (*carorderV1.GetOrderAppealListReply, error) {
	pageNo, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))

	total, appeals, err := s.biz.GetOrderAppealList(ctx, &repo.GetOrderAppealList{
		UserId: req.UserId,
		State:  req.State,
		Offset: int32(offset),
		Limit:  int32(pageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetOrderAppealList error: %w", err)
	}

	var list []*carorderV1.OrderAppeal
	for _, appeal := range appeals {
		list = append(list, &carorderV1.OrderAppeal{
			Id:             int32(appeal.ID),
			ScenicAreaId:   int32(appeal.ScenicAreaID),
			UserId:         int32(appeal.UserID),
			OrderId:        int32(appeal.OrderID),
			OrderNo:        appeal.OrderNo,
			Type:           int32(appeal.Type),
			EndStopId:      int32(appeal.EndStopID),
			EndStopIndex:   int32(appeal.EndStopIndex),
			EndStopImageId: int32(appeal.EndStopImageID),
			State:          int32(appeal.State),
			RefundAmount:   int32(appeal.RefundAmount),
			UserComment:    appeal.UserComment,
			ReviewComment:  appeal.ReviewComment,
			RefundTime:     util.ToPbTimestamp1(appeal.RefundTime),
			ReviewTime:     util.ToPbTimestamp1(appeal.ReviewTime),
			CreateTime:     util.ToPbTimestamp0(appeal.CreateTime),
		})
	}

	return &carorderV1.GetOrderAppealListReply{
		Appeals:    list,
		PageSize:   int32(pageSize),
		PageNo:     int32(pageNo),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

// [管理员]审核订单申诉
func (s *OrderService) ReviewOrderAppeal(ctx context.Context, req *carorderV1.ReviewOrderAppealRequest) (*emptypb.Empty, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	err := s.biz.ReviewOrderAppeal(ctx, operator, int(req.AppealId), req.ReviewResult, req.ReviewRemark)
	if err != nil {
		return nil, fmt.Errorf("biz.ReviewOrderAppeal error: %w", err)
	}
	return &emptypb.Empty{}, nil
}
