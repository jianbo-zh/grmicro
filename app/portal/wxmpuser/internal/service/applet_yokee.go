package service

import (
	"context"
	"fmt"

	"grmicro/app/portal/wxmpuser/internal/biz"

	"grmicro/pkg/libs/util"

	"grmicro/pkg/data/database/fieldtype"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	v1 "grmicro/pkg/pb/portal/wxmpuser/v1"
)

func (s *AppletService) GetOptionalStops(ctx context.Context, req *v1.GetOptionalStopsRequest) (*v1.GetOptionalStopsReply, error) {
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErrf(ctx, "invalid ScenicAreaId: %d", req.ScenicAreaId)

	} else if req.StartStopId > 0 && req.EndStopId > 0 {
		return nil, s.toSvcErrf(ctx, "startStopId and endStopId can't be greater than 0 at the same time")
	}

	// 获取景区所有线路
	routes, err := s.biz.GetScenicAreaRoutes(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetAllRoutes: %w", err)
	}
	var poiss [][]int
	for _, route := range routes {
		poiss = append(poiss, route.PoiIds)
	}

	poiIdsMap := make(map[int]struct{})
	if req.StartStopId <= 0 && req.EndStopId <= 0 {
		// 不指定起点和终点，返回所有POI
		for _, pois := range poiss {
			for _, poiId := range pois {
				poiIdsMap[poiId] = struct{}{}
			}
		}

	} else if req.StartStopId > 0 && req.EndStopId <= 0 {
		// 指定起点选终点
		for _, pois := range poiss {
			isSelected := false
			for _, poiId := range pois {
				if isSelected {
					poiIdsMap[poiId] = struct{}{}
					continue
				}
				if poiId == int(req.StartStopId) {
					isSelected = true
				}
			}
		}
	} else if req.StartStopId <= 0 && req.EndStopId > 0 {
		// 指定终点选起点
		for _, pois := range poiss {
			isSelected := false
			for i := len(pois) - 1; i >= 0; i-- {
				if isSelected {
					poiIdsMap[pois[i]] = struct{}{}
					continue
				}
				if pois[i] == int(req.EndStopId) {
					isSelected = true
				}
			}
		}
	}

	var stops []*zzzV1.Poi0
	if len(poiIdsMap) > 0 {
		var poiIds []int
		for poiId := range poiIdsMap {
			poiIds = append(poiIds, poiId)
		}
		// 获取POI信息
		pois, err := s.biz.GetPoisByIds(ctx, poiIds)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetPOIs: %w", err)
		}

		for _, poi := range pois {
			stops = append(stops, &zzzV1.Poi0{
				Id:   int32(poi.ID),
				Name: poi.Name,
				Coord: &zzzV1.CoordPoint{
					LonWgs84: poi.WgsLon,
					LatWgs84: poi.WgsLat,
					LonGcj02: poi.GcjLon,
					LatGcj02: poi.GcjLat,
					LonBd:    poi.BdLon,
					LatBd:    poi.BdLat,
				},
			})
		}
	}

	return &v1.GetOptionalStopsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    stops,
	}, nil
}

func (s *AppletService) GetOptionalFlights(ctx context.Context, req *v1.GetOptionalFlightsRequest) (*v1.GetOptionalFlightsReply, error) {

	data, err := s.biz.GetOptionalFlights(ctx, &biz.GetOptionalFlightsRequest{
		ScenicAreaId: req.ScenicAreaId,
		StartStopId:  req.StartStopId,
		EndStopId:    req.EndStopId,
		TicketCount:  int32(req.TicketCount),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOptionalFlights error: %w", err)
	}

	return &v1.GetOptionalFlightsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) GetFlightInfo(ctx context.Context, req *v1.GetFlightInfoRequest) (*v1.GetFlightInfoReply, error) {

	data, err := s.biz.GetFlightInfo(ctx, &biz.GetFlightInfoRequest{
		FlightId:         req.FlightId,
		ArrivalStopIndex: req.ArrivalStopIndex,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetFlightInfo error: %w", err)
	}

	return &v1.GetFlightInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) GetFlightTrace(ctx context.Context, req *v1.GetFlightTraceRequest) (*v1.GetFlightTraceReply, error) {
	data, err := s.biz.GetFlightTrace(ctx, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetFlightTrace error: %w", err)
	}

	return &v1.GetFlightTraceReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) GetCoupons(ctx context.Context, req *v1.GetCouponsRequest) (*v1.GetCouponsReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "fromToken error: %w", err)
	}

	data, err := s.biz.GetCoupons(ctx, userClaim.ID, req.ScenicAreaId, req.State)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetCoupons error: %w", err)
	}

	return &v1.GetCouponsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Coupons: data,
	}, nil
}

func (s *AppletService) CreateFlightOrder(ctx context.Context, req *v1.CreateFlightOrderRequest) (*v1.CreateFlightOrderReply, error) {
	if req.TicketCount <= 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("param ticketCount error"))
	}
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	data, err := s.biz.CreateFlightOrder(ctxg, &biz.CreateFlightOrderRequest{
		UserId:         int32(userClaim.ID),
		FlightId:       req.FlightId,
		StartStopIndex: req.StartStopIndex,
		EndStopIndex:   req.EndStopIndex,
		TicketCount:    int32(req.TicketCount),
		CouponNo:       req.CouponNo,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateFlightOrder error: %w", err)
	}

	return &v1.CreateFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) PrepayFlightOrder(ctx context.Context, req *v1.PrepayFlightOrderRequest) (*v1.PrepayFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	data, err := s.biz.PrepayFlightOrder(ctxg, userClaim.ID, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "PrepayFlightOrder error: %w", err)
	}

	return &v1.PrepayFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) CancelPrepayFlightOrder(ctx context.Context, req *v1.CancelPrepayFlightOrderRequest) (*v1.CancelPrepayFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CancelPayment(ctxg, &carorderV1.CancelPaymentRequest{OrderId: int32(req.OrderId)})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CancelPayment error: %w", err)
	}

	return &v1.CancelPrepayFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) CancelFlightOrder(ctx context.Context, req *v1.CancelFlightOrderRequest) (*v1.CancelFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CancelOrder(ctxg, &carorderV1.CancelOrderRequest{OrderId: int32(req.OrderId)})
	if err != nil {
		return nil, fmt.Errorf("grpc.CancelOrder error: %w", err)
	}

	return &v1.CancelFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) StartFlightOrder(ctx context.Context, req *v1.StartFlightOrderRequest) (*v1.StartFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().StartOrder(ctxg, &carorderV1.StartOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.StartOrder error: %w", err)
	}

	return &v1.StartFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) FinishFlightOrder(ctx context.Context, req *v1.FinishFlightOrderRequest) (*v1.FinishFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().FinishOrder(ctxg, &carorderV1.FinishOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.FinishOrder error: %w", err)
	}

	return &v1.FinishFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) GetFlightOrderList(ctx context.Context, req *v1.GetFlightOrderListRequest) (*v1.GetFlightOrderListReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	reply, err := s.biz.GetFlightOrderList(ctx, userClaim.ID, int(req.State), int(req.PageNo), int(req.PageSize))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetFlightOrderList error: %w", err)
	}

	return &v1.GetFlightOrderListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       reply.Data,
		PageSize:   reply.PageSize,
		PageNo:     reply.PageNo,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

func (s *AppletService) GetFlightOrder(ctx context.Context, req *v1.GetFlightOrderRequest) (*v1.GetFlightOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	data, err := s.biz.GetFlightOrder(ctx, userClaim.ID, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetFlightOrder error: %w", err)
	}

	return &v1.GetFlightOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}

func (s *AppletService) GetOrderStops(ctx context.Context, req *v1.GetOrderStopsRequest) (*v1.GetOrderStopsReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	stopsList, err := s.biz.GetOrderStops(ctx, userClaim.ID, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOrderStops error: %w", err)
	}

	var list []*v1.GetOrderStopsReply_Stops
	for _, stop := range stopsList {
		list = append(list, &v1.GetOrderStopsReply_Stops{
			Stop:      stop.Poi,
			StopIndex: stop.Index,
		})
	}

	return &v1.GetOrderStopsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *AppletService) LaunchOrderAppeal(ctx context.Context, req *v1.LaunchOrderAppealRequest) (*v1.LaunchOrderAppealReply, error) {
	if req.Type != v1.AppealType(fieldtype.OrderAppealType_OverPayment) && req.Type != v1.AppealType(fieldtype.OrderAppealType_Other) {
		return nil, s.toSvcErrf(ctx, "param type error")
	}

	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	appealReq := &biz.CreateOrderAppealRequest{
		UserId:     int32(userClaim.ID),
		OrderId:    int32(req.OrderId),
		AppealType: int32(req.Type),
		Comment:    req.Comment,
	}

	if appealReq.AppealType == int32(fieldtype.OrderAppealType_OverPayment) {
		appealReq.EndStopIndex = util.ToPtr(int32(req.EndStopIndex))
		if req.EndStopImage != nil {
			appealReq.EndStopImageId = util.ToPtr(req.EndStopImage.Id)
		}
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	appeal, err := s.biz.CreateOrderAppeal(ctxg, appealReq)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateOrderAppeal error: %w", err)
	}

	return &v1.LaunchOrderAppealReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    appeal,
	}, nil
}

func (s *AppletService) CancelOrderAppeal(ctx context.Context, req *v1.CancelOrderAppealRequest) (*v1.CancelOrderAppealReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CancelOrderAppeal(ctxg, &carorderV1.CancelOrderAppealRequest{
		AppealId: int32(req.AppealId),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CancelOrderAppeal error: %w", err)
	}
	return &v1.CancelOrderAppealReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) GetOrderAppealList(ctx context.Context, req *v1.GetOrderAppealListRequest) (*v1.GetOrderAppealListReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	reply, err := s.biz.GetOrderAppealList(ctx, userClaim.ID, int(req.Status), int(req.PageNo), int(req.PageSize))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOrderAppealList error: %w", err)
	}
	return &v1.GetOrderAppealListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       reply.Data,
		PageSize:   reply.PageSize,
		PageNo:     reply.PageNo,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

func (s *AppletService) GetOrderAppeal(ctx context.Context, req *v1.GetOrderAppealRequest) (*v1.GetOrderAppealReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	data, err := s.biz.GetOrderAppeal(ctx, userClaim.ID, int(req.AppealId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOrderAppeal error: %w", err)
	}
	return &v1.GetOrderAppealReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    data,
	}, nil
}
