package service

import (
	"context"
	"fmt"
	"grmicro/app/micro/carflight/internal/biz"
	"slices"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"

	errc "grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"
)

type CarFlightService struct {
	carflightV1.UnimplementedCarFlightServer

	biz *biz.CarFlightBiz
	log *log.Helper
}

func NewCarFlightService(carauth *biz.CarFlightBiz, logger log.Logger) *CarFlightService {
	return &CarFlightService{
		biz: carauth,
		log: log.NewHelper(logger),
	}
}

// CreateFlight
func (s *CarFlightService) CreateFlight(ctx context.Context, req *carflightV1.CreateFlightRequest) (*carflightV1.Flight, error) {
	flight, err := s.biz.CreateFlight(ctx, req.DeviceId, int(req.RouteId))
	if err != nil {
		return nil, s.toSvcErrf("biz.CreateFile error: %w", err)
	}

	return s.toPbFlight(flight), nil
}

// StartFlight
func (s *CarFlightService) StartFlight(ctx context.Context, req *carflightV1.StartFlightRequest) (*emptypb.Empty, error) {
	err := s.biz.StartFlight(ctx, req.DeviceId, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.StartFlight error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// EndFlight
func (s *CarFlightService) EndFlight(ctx context.Context, req *carflightV1.EndFlightRequest) (*emptypb.Empty, error) {
	err := s.biz.EndFlight(ctx, req.DeviceId, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.EndFlight error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// TempParking
func (s *CarFlightService) TempParking(ctx context.Context, req *carflightV1.TempParkingRequest) (*emptypb.Empty, error) {
	err := s.biz.TempParking(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf("biz.TempParking error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// KeepDriving
func (s *CarFlightService) KeepDriving(ctx context.Context, req *carflightV1.KeepDrivingRequest) (*emptypb.Empty, error) {
	err := s.biz.ContinueFlight(ctx, req.DeviceId, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.KeepDriving error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// ArrivalStop
func (s *CarFlightService) ArrivalStop(ctx context.Context, req *carflightV1.ArrivalStopRequest) (*emptypb.Empty, error) {
	err := s.biz.ArrivalStop(ctx, req.DeviceId, int(req.FlightId), int(req.StopId), int(req.StopIndex))
	if err != nil {
		return nil, s.toSvcErrf("biz.ArrivalStop error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// GotoNextStop
func (s *CarFlightService) GotoNextStop(ctx context.Context, req *carflightV1.GotoNextStopRequest) (*emptypb.Empty, error) {
	err := s.biz.GotoNextStop(ctx, req.DeviceId, int(req.FlightId), int(req.StopId), int(req.StopIndex))
	if err != nil {
		return nil, s.toSvcErrf("biz.GotoNextStop error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *CarFlightService) GetFlight(ctx context.Context, req *carflightV1.GetFlightRequest) (*carflightV1.Flight, error) {
	flight, err := s.biz.GetFlight(ctx, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetFlight error: %w", err)
	}

	return s.toPbFlight(flight), nil
}

func (s *CarFlightService) GetFlightEstimate(ctx context.Context, req *carflightV1.GetFlightEstimateRequest) (*carflightV1.FlightEstimate, error) {
	flight, err := s.biz.GetFlight(ctx, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetFlight error: %w", err)
	}

	route, err := s.biz.GetRoute(ctx, flight.RouteID)
	if err != nil {
		return nil, s.toSvcErrf("biz.GetRoute error: %w", err)
	}

	estimate, err := s.biz.GetFlightArrivalEstimate(ctx, route, flight, int(req.ArrivalStopIndex))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetFlightArrivalEstimate error: %w", err)
	}

	return &carflightV1.FlightEstimate{
		Flight:            s.toPbFlight(flight),
		RemainingDuration: int32(estimate.RemainingDuration),
		RemainingMileage:  float32(estimate.RemainingMileage),
		RemainingStops:    int32(estimate.RemainingStops),
	}, nil
}

func (s *CarFlightService) GetOptionalFlights(ctx context.Context, req *carflightV1.GetOptionalFlightsRequest) (*carflightV1.GetOptionalFlightsReply, error) {
	routes, err := s.biz.GetScenicAreaRoutes(ctx, int(req.ScenicAreaId), []int{int(fieldtype.RouteType_Flight)})
	if err != nil {
		return nil, s.toSvcErrf("biz.GetScenicAreaRoutes error: %w", err)
	}

	fmt.Println("routes", len(routes), "StartStopId:", req.StartStopId, "EndStopId:", req.EndStopId)

	var routeIds []int
	routeMap := make(map[int]*ent.Route)
	for _, route := range routes {
		isFound := false
		startIndex := slices.Index(route.PoiIds, int(req.StartStopId))
		fmt.Println("route.PoiIds", route.PoiIds, "StartStopId:", req.StartStopId, "EndStopId:", req.EndStopId, "startIndex:", startIndex)
		if startIndex >= 0 && startIndex+1 < len(route.PoiIds) {
			if slices.Index(route.PoiIds[startIndex+1:], int(req.EndStopId)) >= 0 {
				isFound = true
			}
		}
		if isFound {
			routeIds = append(routeIds, route.ID)
			routeMap[route.ID] = route
		}
	}
	fmt.Println("22222")
	if len(routeIds) == 0 {
		fmt.Println("3333")
		return &carflightV1.GetOptionalFlightsReply{}, nil
	}

	flights, err := s.biz.GetRoutesFlights(ctx, routeIds, []int{
		int(fieldstate.CarFlightState_Pending),
		int(fieldstate.CarFlightState_Routing),
		int(fieldstate.CarFlightState_Onway),
		int(fieldstate.CarFlightState_Atstop),
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.GetFlight error: %w", err)
	}

	fmt.Println("flights", len(flights), "StartStopId:", req.StartStopId, "EndStopId:", req.EndStopId)

	var list []*carflightV1.FlightEstimate
	for _, flight := range flights {
		if flight.CurrStopIndex < 0 || flight.CurrStopIndex >= len(flight.StopIds) {
			// currStopIndex is invalid, skip this flight
			fmt.Println("flight.CurrStopIndex is invalid, skip this flight", flight.ID, flight.CurrStopIndex)
			continue
		}

		index := slices.Index(flight.StopIds[flight.CurrStopIndex:], int(req.StartStopId))
		startIndex := flight.CurrStopIndex + index
		if startIndex < 0 || startIndex+1 >= len(flight.StopIds) {
			// not found or end stop is the last stop, skip this flight
			fmt.Println("not found start stop in the remaining stops", flight.ID, req.StartStopId, startIndex)
			continue
		}
		startStopId := flight.StopIds[startIndex]

		index2 := slices.Index(flight.StopIds[startIndex+1:], int(req.EndStopId))
		endIndex := startIndex + 1 + index2
		if endIndex < 0 {
			// not found end stop in the remaining stops
			fmt.Println("not found end stop in the remaining stops", flight.ID, req.EndStopId, startIndex)
			continue
		}
		endStopId := flight.StopIds[endIndex]

		occupiedSeats, err := s.biz.GetCarSeatTableOccupiedSeats(ctx, flight.DeviceID)
		if err != nil {
			return nil, s.toSvcErrf("biz.GetCarSeatTableOccupiedSeats error: %w", err)
		}

		estimate, err := s.biz.GetFlightArrivalEstimate(ctx, routeMap[flight.RouteID], flight, startIndex)
		if err != nil {
			return nil, s.toSvcErrf("biz.GetFlightArrivalEstimate error: %w", err)
		}
		list = append(list, &carflightV1.FlightEstimate{
			Flight:                 s.toPbFlight(flight),
			StartStopId:            int32(startStopId),
			StartStopIndex:         int32(startIndex),
			EndStopId:              int32(endStopId),
			EndStopIndex:           int32(endIndex),
			RemainingDuration:      int32(estimate.RemainingDuration),
			RemainingMileage:       float32(estimate.RemainingMileage),
			RemainingStops:         int32(estimate.RemainingStops),
			SeatTableOccupiedSeats: int32(occupiedSeats),
		})
	}

	return &carflightV1.GetOptionalFlightsReply{
		FlightEstimates: list,
	}, nil
}

func (s *CarFlightService) GetFlightPath(ctx context.Context, req *carflightV1.GetFlightPathRequest) (*carflightV1.GetFlightPathReply, error) {
	flight, err := s.biz.GetFlightPath(ctx, int(req.FlightId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetRoute error: %w", err)
	}

	return &carflightV1.GetFlightPathReply{
		Stops:      flight.Stops,
		Paths:      flight.Paths,
		FlightId:   int32(flight.FlightId),
		RouteId:    int32(flight.RouteId),
		CurrStopId: int32(flight.CurrStopId),
	}, nil
}

func (s *CarFlightService) GetRoutePath(ctx context.Context, req *carflightV1.GetRoutePathRequest) (*carflightV1.GetRoutePathReply, error) {
	route, err := s.biz.GetRoutePath(ctx, int(req.RouteId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetRoute error: %w", err)
	}

	return &carflightV1.GetRoutePathReply{
		RouteId: int32(route.RouteId),
		Stops:   route.Stops,
		Paths:   route.Paths,
	}, nil
}

func (s *CarFlightService) UpdateFlightBooking(ctx context.Context, req *carflightV1.UpdateFlightBookingRequest) (*emptypb.Empty, error) {
	_, err := s.biz.UpdateFlightBooking(ctx, &biz.UpdateFlightBookingRequest{
		FlightId:          int(req.FlightId),
		StartStopIndex:    int(req.StartStopIndex),
		EndStopIndex:      int(req.EndStopIndex),
		ChangeTicketCount: int(req.ChangeTicketCount),
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.UpdateFlightBooking error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *CarFlightService) UpdateFlightCoord(ctx context.Context, req *carflightV1.UpdateFlightCoordRequest) (*emptypb.Empty, error) {
	err := s.biz.UpdateFlightCoord(ctx, int(req.FlightId), req.Coord)
	if err != nil {
		return nil, s.toSvcErrf("biz.UpdateFlightCoord error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *CarFlightService) GetYokeeCarDetail(ctx context.Context, req *carflightV1.GetYokeeCarDetailRequest) (*carflightV1.GetYokeeCarDetailReply, error) {
	return s.biz.GetYokeeCarDetail(ctx, req.VehicleName)
}

func (s *CarFlightService) UpdateFlightSeatTable(ctx context.Context, req *carflightV1.UpdateFlightSeatTableRequest) (*carflightV1.UpdateFlightSeatTableReply, error) {
	// 生成操作日志
	seatTable, err := s.biz.UpdateFlightSeatTable(ctx, int(req.FlightId), req.DeviceId, int(req.ChangeSeatNum), req.SeatTable)
	if err != nil {
		return nil, s.toSvcErrf("biz.UpdateFlightSeatTable error: %w", err)
	}

	return &carflightV1.UpdateFlightSeatTableReply{
		SeatTable: seatTable,
	}, nil
}

func (s *CarFlightService) toPbFlight(flight *ent.CarsFlight) *carflightV1.Flight {
	var stocks []*carflightV1.FlightStock_StopStock
	for _, stock := range flight.StopStock {
		stocks = append(stocks, &carflightV1.FlightStock_StopStock{
			StopId: int32(stock.StopId),
			Sales:  int32(stock.Sales),
			Ups:    int32(stock.Ups),
			Downs:  int32(stock.Downs),
		})
	}

	var currStopId int32
	if flight.CurrStopIndex >= 0 && flight.CurrStopIndex < len(flight.StopIds) {
		currStopId = int32(flight.StopIds[flight.CurrStopIndex])
	}

	var carLon, carLat float64
	yokeeCarDetail, err := s.biz.GetYokeeCarDetailCache(context.Background(), flight.DeviceID)
	if err == nil && yokeeCarDetail != nil {
		carLon = yokeeCarDetail.LonWgs84
		carLat = yokeeCarDetail.LatWgs84
	}

	return &carflightV1.Flight{
		Id:            int32(flight.ID),
		FlightNo:      flight.FlightNo,
		CarId:         int32(flight.CarID),
		CarName:       flight.CarName,
		DeviceId:      flight.DeviceID,
		RouteId:       int32(flight.RouteID),
		RouteName:     flight.RouteName,
		SeatsNum:      int32(flight.SeatsNum),
		State:         int32(flight.State),
		CurrStopId:    currStopId,
		CurrStopIndex: int32(flight.CurrStopIndex),
		StopIds:       util.IntTSlice[int32](flight.StopIds),
		PassIds:       util.IntTSlice[int32](flight.PassIds),
		Remark:        flight.Remark,
		YokeeTaskId:   int32(util.FromPtr(flight.ExtendYokeeID)),
		Stock: &carflightV1.FlightStock{
			SalesSeats: int32(flight.SeatsNum),
			StopStocks: stocks,
		},
		CarCoord: &zzzV1.Coord{
			LonWgs84: carLon,
			LatWgs84: carLat,
		},
		CreateTime:    util.ToPbTimestamp0(flight.CreateTime),
		DepartureTime: util.ToPbTimestamp1(flight.DepartureTime),
		FinishTime:    util.ToPbTimestamp1(flight.FinishTime),
	}
}

func (s *CarFlightService) toSvcErrf(format string, a ...any) error {
	return s.toSvcErr(fmt.Errorf(format, a...))
}

func (s *CarFlightService) toSvcErr(err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
