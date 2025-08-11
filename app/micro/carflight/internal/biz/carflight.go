package biz

import (
	"context"
	"errors"
	"fmt"
	repo "grmicro/app/micro/carflight/internal/repo"
	"slices"
	"sync"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"
	"grmicro/pkg/libs/zelos"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/schema/types"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"github.com/go-redis/redis/v8"

	"github.com/go-kratos/kratos/v2/log"
)

const (
	FlightStopDurationSec int = 60 // 班次站点停留时长: 2分钟
)

type CarFlightBiz struct {
	repo  repo.ICarFlightRepo
	grpcc grpcc.IClient
	zelos zelos.IZelos
	log   *log.Helper

	lastCoord sync.Map
}

func NewCarFlightBiz(repo repo.ICarFlightRepo, grpcc grpcc.IClient, zelos zelos.IZelos, logger log.Logger) *CarFlightBiz {
	return &CarFlightBiz{
		repo:      repo,
		grpcc:     grpcc,
		zelos:     zelos,
		log:       log.NewHelper(logger),
		lastCoord: sync.Map{},
	}
}

func (b *CarFlightBiz) updateRoutePath(car *ent.Car, route *ent.Route) {
	ctx := context.Background()
	b.log.Infof("---- updateRoutePath start %d ----", route.ID)

	if car.ExtendYokeeID == nil || len(route.PoiIds) == 0 {
		b.log.Errorf("extend yokee id is nil or route poiids empty")
		return
	}

	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		b.log.Errorf("repo.GetCarExtendYokee error: %w", err)
		return
	}

	poiExtendYokees, err := b.repo.GetPoiExtendYokees(ctx, route.PoiIds)
	if err != nil {
		b.log.Errorf("repo.GetPoiExtendYokees error: %w", err)
		return
	}

	if len(poiExtendYokees) == 0 {
		b.log.Errorf("not found poi extend yokees")
		return
	}

	stopToStopMaps := make(map[int]int)
	for _, pey := range poiExtendYokees {
		stopToStopMaps[pey.PoiID] = pey.YokeeStopID
	}

	var yokeeStopIds []int
	for _, poi := range route.PoiIds {
		yokeeStopId, exists := stopToStopMaps[poi]
		if !exists {
			b.log.Errorf("not found stop yokee stop id")
			return
		}
		yokeeStopIds = append(yokeeStopIds, yokeeStopId)
	}

	pn, err := b.zelos.PreviewNavigation(ctx, &zelos.PreviewNavigationRequest{
		VehicleName: carExtendYokee.YokeeVehicleName,
		FromStopId:  yokeeStopIds[0],
		ToStopIds:   yokeeStopIds,
	})
	if err != nil {
		b.log.Errorf("zelos.PreviewNavigation error: %v", err.Error())
		return
	}

	rp := &types.RoutingPath{
		Length: float64(pn.TotalLength),
	}
	for _, path := range pn.Paths {
		var points []types.Coord
		for _, point := range path.Points {
			points = append(points, types.Coord{
				Lat: point.Lat,
				Lon: point.Lon,
			})
		}
		rp.Segements = append(rp.Segements, types.Segement{
			Points: points,
			Length: path.Length,
		})
	}

	_, err = b.repo.UpdateRoutePath(ctx, route.ID, rp)
	if err != nil {
		b.log.Errorf("repo.UpdateRoutePath error: %w", err)
	}

	b.log.Infof("---- updateRoutePath end %d ----", route.ID)
}

func (b *CarFlightBiz) UpdateFlightCoord(ctx context.Context, flightId int, coord *zzzV1.Coord) error {
	if coord == nil || coord.LonWgs84 == 0 || coord.LatWgs84 == 0 {
		return nil
	}
	data, loaded := b.lastCoord.LoadOrStore(flightId, coord)
	if !loaded {
		if err := b.repo.CreateFlightTrace(ctx, flightId, coord); err != nil {
			return fmt.Errorf("repo.CreateFlightTrace error: %w", err)
		}
	} else {
		lastCoord := data.(*zzzV1.Coord)
		if lonlat.GpsDistance(coord.LatWgs84, coord.LonWgs84, lastCoord.LatWgs84, lastCoord.LonWgs84) > 0.2 {
			b.lastCoord.Store(flightId, coord)
			if err := b.repo.AppendFlightTrace(ctx, flightId, coord); err != nil {
				return fmt.Errorf("repo.AppendFlightTrace error: %w", err)
			}
		}
	}
	return nil
}

func (b *CarFlightBiz) UpdateFlightSeatTable(ctx context.Context, flightId int, deviceId string, changeSeatNum int, seatTable []bool) ([]bool, error) {
	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFlight error: %w", err)

	} else if flight.DeviceID != deviceId {
		return nil, fmt.Errorf("flight device id mismatch: %s != %s", flight.DeviceID, deviceId)
	}

	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}

	stables := make([]bool, car.Passengers)
	if changeSeatNum != 0 {
		seatTableCached, err := b.repo.GetCarSeatTable(ctx, deviceId)
		if err != nil {
			return nil, fmt.Errorf("repo.GetCarSeatTable error: %w", err)
		}

		for i, seat := range seatTableCached {
			if seat {
				stables[i] = seat
			}
		}

		if changeSeatNum > 0 {
			num := changeSeatNum
			for i, seat := range stables {
				if num <= 0 {
					break
				}
				if !seat {
					stables[i] = true
					num--
				}
			}

		} else if changeSeatNum < 0 {
			num := -changeSeatNum
			for i, seat := range stables {
				if num <= 0 {
					break
				}
				if seat {
					stables[i] = false
					num--
				}
			}
		}

	} else {
		for i, seat := range seatTable {
			if seat {
				stables[i] = seat
			}
		}
	}

	if err := b.repo.UpdateCarSeatTable(ctx, deviceId, stables); err != nil {
		return nil, fmt.Errorf("repo.UpdateCarSeatTable error: %w", err)
	}

	return stables, nil
}

// CreateFlight 创建班次
func (b *CarFlightBiz) CreateFlight(ctx context.Context, deviceId string, routeId int) (*ent.CarsFlight, error) {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return nil, fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	} else if car.State != fieldstate.CarState_OnOperating {
		return nil, errc.NewError(errc.CodeCarNotInOperation, "car not operation")

	} else if car.UseState != fieldstate.CarUseState_Idle {
		return nil, errc.NewError(errc.CodeUnknowErr, "Vehicle use state is not idle")

	} else if car.UseOrderID != 0 {
		return nil, errc.NewError(errc.CodeUnknowErr, "Vehicle has been rented")

	} else if car.DispatchTaskID != 0 {
		return nil, errc.NewError(errc.CodeUnknowErr, "Vehicle dispatching")

	} else if car.UseFlightID != 0 {
		return nil, errc.NewError(errc.CodeUnknowErr, "Vehicle had flight task")
	}

	route, err := b.repo.GetRoute(ctx, routeId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetRoute error: %w", err)
	}

	if route.RoutingPath == nil && car.ExtendYokeeID != nil {
		// 更新路线路有
		go b.updateRoutePath(car, route)
	}

	seatsNum := car.Passengers - car.ReservedSeats

	var stocks []types.StopStock
	for _, poiId := range route.PoiIds {
		stocks = append(stocks, types.StopStock{StopId: poiId})
	}

	flight, err := b.repo.CreateFlight(ctx, &ent.CarsFlight{
		ScenicAreaID:  car.ScenicAreaID,
		FlightNo:      util.GenIdNo(typec.IDNo_Flight),
		CarID:         car.ID,
		CarName:       car.CarName,
		DeviceID:      car.DeviceID,
		RouteID:       routeId,
		RouteName:     route.Name,
		SeatsNum:      util.IfThen(seatsNum > 0, seatsNum, 0),
		State:         int(fieldstate.CarFlightState_Pending),
		StopIds:       route.PoiIds,
		PassIds:       []int{},
		StopStock:     stocks,
		MaxSpeedLimit: car.MaxSpeedLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateFlight error: %w", err)
	}

	_, err = b.repo.UpdateCarFlightBooking(ctx, car.ID, flight.ID)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateCarFlightBooking error: %w", err)
	}

	seatTable := make([]bool, car.Passengers)
	err = b.repo.UpdateCarSeatTable(ctx, car.DeviceID, seatTable)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateCarSeatTable error: %w", err)
	}

	return flight, nil
}

// StartFlight 开始班次
func (b *CarFlightBiz) StartFlight(ctx context.Context, deviceId string, flightId int) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}

	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return fmt.Errorf("repo.GetFlight error: %w", err)
	}
	if flight.State != int(fieldstate.CarFlightState_Pending) {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle flight state error")
	}

	var poiIds []int
	for _, stopId := range flight.StopIds {
		poiIds = append(poiIds, stopId)
	}
	poiExtendYokees, err := b.repo.GetPoiExtendYokees(ctx, poiIds)
	if err != nil {
		return fmt.Errorf("repo.GetPoiExtendYokees error: %w", err)
	}
	poiExtendYokeeMap := make(map[int]*ent.PoiExtendYokee)
	for _, val := range poiExtendYokees {
		poiExtendYokeeMap[val.PoiID] = val
	}

	var toYokeeStopIds []int
	for _, stopId := range flight.StopIds {
		if pey, exists := poiExtendYokeeMap[stopId]; exists {
			toYokeeStopIds = append(toYokeeStopIds, pey.YokeeStopID)
		}
	}

	dispatch, err := b.zelos.AddDispatch(ctx, &zelos.AddDispatchRequest{
		VehicleName: carExtendYokee.YokeeVehicleName,
		ToStopIds:   toYokeeStopIds,
		SpeedLimit:  flight.MaxSpeedLimit,
	})
	if err != nil {
		return fmt.Errorf("zelos.AddDispatch error: %w", err)
	}

	flightExtendYokee, err := b.repo.CreateFlightExtendYokee(ctx, &ent.CarsFlightExtendYokee{
		FlightID:        flight.ID,
		YokeeDispatchID: dispatch.DispatchId,
	})
	if err != nil {
		return fmt.Errorf("repo.CreateFlightExtendYokee error: %w", err)
	}

	_, err = b.repo.UpdateFlightDeparture(ctx, flight.ID, flightExtendYokee.ID)
	if err != nil {
		return fmt.Errorf("repo.UpdateFlightExtendYokeeId error: %w", err)
	}

	_, err = b.repo.UpdateCarFlightDispatching(ctx, flight.CarID, flight.ID)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarFlightDispatching error: %w", err)
	}

	return nil
}

// FinishFlight 结束班次（中途结束）
func (b *CarFlightBiz) EndFlight(ctx context.Context, deviceId string, flightId int) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}

	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}

	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return fmt.Errorf("repo.GetFlight error: %w", err)
	}

	if flight.State == int(fieldstate.CarFlightState_Finish) || flight.State == int(fieldstate.CarFlightState_Cancel) {
		return nil
	}

	// 如果发车了，则需要先取消调度任务
	err = b.zelos.CancelDispatch(ctx, carExtendYokee.YokeeVehicleName)
	if err != nil {
		return fmt.Errorf("zelos.CancelDispatch error: %w", err)
	}

	var unpassStopIndex []int32
	currStopIndex := len(flight.PassIds) - 1
	for i := range flight.StopIds {
		if i > currStopIndex {
			unpassStopIndex = append(unpassStopIndex, int32(i))
		}
	}

	cancelStopIndex := slices.Clone(unpassStopIndex)
	if len(flight.PassIds) > 0 {
		cancelStopIndex = append(cancelStopIndex, int32(len(flight.PassIds)-1))
	}

	// 取消未上车的订单
	if len(cancelStopIndex) > 0 {
		_, err = b.grpcc.CarOrderGrpc().CancelUnuseFlightOrders(ctx, &carorderV1.CancelUnuseFlightOrdersRequest{
			CarId:          int32(car.ID),
			FlightId:       int32(flight.ID),
			StartStopIndex: cancelStopIndex,
		})
		if err != nil {
			return fmt.Errorf("grpc.CancelUnuseFlightOrders error: %w", err)
		}
	}

	// 取消未完成的订单
	if len(unpassStopIndex) > 0 {
		_, err = b.grpcc.CarOrderGrpc().CancelInuseFlightOrders(ctx, &carorderV1.CancelInuseFlightOrdersRequest{
			CarId:        int32(car.ID),
			FlightId:     int32(flight.ID),
			EndStopIndex: unpassStopIndex,
		})
		if err != nil {
			return fmt.Errorf("grpc.CancelInuseFlightOrders error: %w", err)
		}
	}

	// UpdateFlightCancel 更新班次取消
	_, err = b.repo.UpdateFlightCancel(ctx, flightId)
	if err != nil {
		return fmt.Errorf("repo.UpdateFlightCancel error: %w", err)
	}

	// 更新车辆为空闲状态
	if _, err = b.repo.UpdateCarFlightIdle(ctx, flight.CarID, flight.ID); err != nil {
		return fmt.Errorf("repo.UpdateCarFlightIdle error: %w", err)
	}

	return nil
}

// ContinueFlight 车辆出发，去往任务的下一个停靠点
func (b *CarFlightBiz) ContinueFlight(ctx context.Context, deviceId string, flightId int) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}

	// 继续班次任务
	err = b.zelos.GoDispatch(ctx, carExtendYokee.YokeeVehicleName)
	if err != nil {
		return fmt.Errorf("zelos.GoDispatch error: %w", err)
	}
	return nil
}

// TempParking 临时刹车
func (b *CarFlightBiz) TempParking(ctx context.Context, deviceId string) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}
	// 临时锁车
	err = b.zelos.CommonCmd(ctx, &zelos.CommonCmdRequest{
		VehicleName: carExtendYokee.YokeeVehicleName,
		CommandType: zelos.CommandType_EMERGENCY_STOP,
		UserId:      fmt.Sprintf("%d", car.ID),
		UserName:    "车辆安全员",
	})
	if err != nil {
		return fmt.Errorf("zelos.CommonCmd error: %w", err)
	}
	return nil
}

// AutoDriving 恢复自动驾驶
func (b *CarFlightBiz) AutoDriving(ctx context.Context, deviceId string) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
	if err != nil {
		return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}
	// 临时锁车
	err = b.zelos.CommonCmd(ctx, &zelos.CommonCmdRequest{
		VehicleName: carExtendYokee.YokeeVehicleName,
		CommandType: zelos.CommandType_RECOVERY,
		UserId:      fmt.Sprintf("%d", car.ID),
		UserName:    "车辆安全员",
	})
	if err != nil {
		return fmt.Errorf("zelos.CommonCmd error: %w", err)
	}
	return nil
}

// ArrivalStop 到达停车点
func (b *CarFlightBiz) ArrivalStop(ctx context.Context, deviceId string, flightId int, stopId int, stopIndex int) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return fmt.Errorf("repo.GetFlight error: %w", err)

	} else if !slices.Contains(flight.StopIds, stopId) {
		return errc.NewError(errc.CodeUnknowErr, "stop not found")
	}

	lastStopIndex := util.IfThen(stopIndex > 0, stopIndex-1, -1)
	isTerminal := util.IfThen(stopIndex == len(flight.StopIds)-1, true, false)

	if isTerminal {
		b.log.Infof("is Terminal!")
		// 终点停靠点
		_, err = b.repo.UpdateFlightFinish(ctx, flight.ID, stopId, stopIndex)
		if err != nil {
			return fmt.Errorf("repo.UpdateFlightFinish error: %w", err)
		}

		// 更新车辆为空闲状态
		if _, err = b.repo.UpdateCarFlightIdle(ctx, flight.CarID, flight.ID); err != nil {
			return fmt.Errorf("repo.UpdateCarFlightIdle error: %w", err)
		}

	} else {
		// 中间停靠点
		_, err = b.repo.UpdateFlightAtstop(ctx, flight.ID, stopId, stopIndex)
		if err != nil {
			return fmt.Errorf("repo.UpdateFlightAtstop error: %w", err)
		}
	}

	if lastStopIndex >= 0 {
		// 取消未上车的订单
		_, err = b.grpcc.CarOrderGrpc().CancelUnuseFlightOrders(ctx, &carorderV1.CancelUnuseFlightOrdersRequest{
			CarId:          int32(car.ID),
			FlightId:       int32(flight.ID),
			StartStopIndex: []int32{int32(lastStopIndex)},
		})
		if err != nil {
			return fmt.Errorf("grpc.CancelUnuseFlightOrders error: %w", err)
		}
	}

	// 结束到站订单
	_, err = b.grpcc.CarOrderGrpc().FinishInuseFlightOrders(ctx, &carorderV1.FinishInuseFlightOrdersRequest{
		CarId:        int32(car.ID),
		FlightId:     int32(flight.ID),
		EndStopIndex: []int32{int32(stopIndex)},
	})
	if err != nil {
		return fmt.Errorf("grpc.FinishInuseFlightOrders error: %w", err)
	}

	return nil
}

// GotoNextStop 前往下一个停靠点
func (b *CarFlightBiz) GotoNextStop(ctx context.Context, deviceId string, flightId int, stopId int, stopIndex int) error {
	car, err := b.repo.GetCarByDeviceID(ctx, deviceId)

	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}
	if car.UseFlightID == 0 {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle have not flight task")
	}
	if car.ExtendYokeeID == nil {
		return errc.NewError(errc.CodeUnknowErr, "Vehicle extend yokee id is nil")
	}
	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return fmt.Errorf("repo.GetFlight error: %w", err)

	} else if !slices.Contains(flight.StopIds, stopId) {
		return errc.NewError(errc.CodeUnknowErr, "stop not found")
	}

	_, err = b.repo.UpdateFlightGoway(ctx, flight.ID, stopIndex)
	if err != nil {
		return fmt.Errorf("repo.UpdateFlightAtstop error: %w", err)
	}

	return nil
}

type FlightPath struct {
	FlightId      int
	RouteId       int
	CurrStopId    int
	CurrStopIndex int
	Stops         []*zzzV1.Poi0
	Paths         []*zzzV1.CoordPath
}

func (b *CarFlightBiz) GetFlightPath(ctx context.Context, flightId int) (*FlightPath, error) {
	flight, err := b.repo.GetFlight(ctx, flightId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetRoute error: %w", err)
	}

	var passIds []int
	for _, stopId := range flight.PassIds {
		passIds = append(passIds, stopId)
	}

	pois, err := b.repo.GetPois(ctx, passIds)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPois error: %w", err)
	}
	poiMap := make(map[int]*ent.Poi)
	for _, poi := range pois {
		poiMap[poi.ID] = poi
	}

	var stops []*zzzV1.Poi0
	for _, stopId := range passIds {
		stop, exists := poiMap[stopId]
		if !exists {
			return nil, fmt.Errorf("stop %d not found", stopId)
		}
		stops = append(stops, &zzzV1.Poi0{
			Id:   int32(stop.ID),
			Name: stop.Name,
			Coord: &zzzV1.CoordPoint{
				LonWgs84: stop.WgsLon,
				LatWgs84: stop.WgsLat,
				LonGcj02: stop.GcjLon,
				LatGcj02: stop.GcjLat,
				LonBd:    stop.BdLon,
				LatBd:    stop.BdLat,
			},
		})
	}

	traces, err := b.repo.GetFlightTraces(ctx, flightId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFlightTraces error: %w", err)
	}

	var coords []*zzzV1.CoordPoint
	for _, coord := range traces {
		fc := lonlat.WGS84ToFull(coord.LonWgs84, coord.LatWgs84)
		coords = append(coords, &zzzV1.CoordPoint{
			LonWgs84: fc.WgsLon,
			LatWgs84: fc.WgsLat,
			LonGcj02: fc.GcjLon,
			LatGcj02: fc.GcjLat,
			LonBd:    fc.BdLon,
			LatBd:    fc.BdLat,
		})
	}

	var paths []*zzzV1.CoordPath
	if len(coords) > 0 {
		paths = append(paths, &zzzV1.CoordPath{
			Segments: []*zzzV1.CoordSegment{{Points: coords}},
		})
	}

	var currStopId int
	if flight.CurrStopIndex >= 0 && flight.CurrStopIndex < len(flight.StopIds) {
		currStopId = flight.StopIds[flight.CurrStopIndex]
	}

	return &FlightPath{
		FlightId:      flight.ID,
		RouteId:       flight.RouteID,
		CurrStopId:    currStopId,
		CurrStopIndex: flight.CurrStopIndex,
		Stops:         stops,
		Paths:         paths,
	}, nil
}

type RoutePath struct {
	RouteId int
	Stops   []*zzzV1.Poi0
	Paths   []*zzzV1.CoordPath
}

func (b *CarFlightBiz) GetRoutePath(ctx context.Context, routeId int) (*RoutePath, error) {
	route, err := b.repo.GetRoute(ctx, routeId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetRoute error: %w", err)
	}

	var stopIds []int
	for _, stopId := range route.PoiIds {
		stopIds = append(stopIds, stopId)
	}

	pois, err := b.repo.GetPois(ctx, stopIds)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPois error: %w", err)
	}
	poiMap := make(map[int]*ent.Poi)
	for _, poi := range pois {
		poiMap[poi.ID] = poi
	}

	var stops []*zzzV1.Poi0
	for _, stopId := range stopIds {
		stop, exists := poiMap[stopId]
		if !exists {
			return nil, fmt.Errorf("stop %d not found", stopId)
		}
		stops = append(stops, &zzzV1.Poi0{
			Id:   int32(stop.ID),
			Name: stop.Name,
			Coord: &zzzV1.CoordPoint{
				LonWgs84: stop.WgsLon,
				LatWgs84: stop.WgsLat,
				LonGcj02: stop.GcjLon,
				LatGcj02: stop.GcjLat,
				LonBd:    stop.BdLon,
				LatBd:    stop.BdLat,
			},
		})
	}

	var paths []*zzzV1.CoordPath
	if route.RoutingPath != nil {
		path := &zzzV1.CoordPath{
			Length: route.RoutingPath.Length,
		}

		for _, segement := range route.RoutingPath.Segements {
			var points []*zzzV1.CoordPoint
			for _, point := range segement.Points {
				flonlat := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &zzzV1.CoordPoint{
					LonWgs84: flonlat.WgsLon,
					LatWgs84: flonlat.WgsLat,
					LonGcj02: flonlat.GcjLon,
					LatGcj02: flonlat.GcjLat,
					LonBd:    flonlat.BdLon,
					LatBd:    flonlat.BdLat,
				})
			}
			path.Segments = append(path.Segments, &zzzV1.CoordSegment{
				Points: points,
				Length: segement.Length,
			})
		}
		paths = append(paths, path)
	}

	return &RoutePath{
		RouteId: route.ID,
		Stops:   stops,
		Paths:   paths,
	}, nil
}

func (b *CarFlightBiz) GetFlight(ctx context.Context, flightId int) (*ent.CarsFlight, error) {
	return b.repo.GetFlight(ctx, flightId)
}

func (b *CarFlightBiz) GetRoute(ctx context.Context, routeId int) (*ent.Route, error) {
	return b.repo.GetRoute(ctx, routeId)
}

func (b *CarFlightBiz) GetScenicAreaFlights(ctx context.Context, scenicAreaId int, states []int) ([]*ent.CarsFlight, error) {
	return b.repo.GetScenicAreaFlights(ctx, scenicAreaId, states)
}

func (b *CarFlightBiz) GetScenicAreaRoutes(ctx context.Context, scenicAreaId int, types []int) ([]*ent.Route, error) {
	return b.repo.GetScenicAreaRoutes(ctx, scenicAreaId, types)
}

func (b *CarFlightBiz) GetRoutesFlights(ctx context.Context, routeIds []int, states []int) ([]*ent.CarsFlight, error) {
	return b.repo.GetRoutesFlights(ctx, routeIds, states)
}

type ArrivalEstimate struct {
	RemainingDuration float64 // 秒
	RemainingMileage  float64 // 米
	RemainingStops    int
}

func (b *CarFlightBiz) GetFlightArrivalEstimate(ctx context.Context, route *ent.Route, flight *ent.CarsFlight, arrivalStopIndex int) (*ArrivalEstimate, error) {
	currIndex := flight.CurrStopIndex
	if currIndex < 0 {
		return nil, fmt.Errorf("curr stop id not in route")
	}

	arrvIndex := arrivalStopIndex
	if arrvIndex < 0 {
		return nil, fmt.Errorf("arrival stop id not in route")
	}

	if route.RoutingPath == nil {
		return nil, fmt.Errorf("route routing path is nil")
	}

	// 剩余站点数
	ae := &ArrivalEstimate{}
	if currIndex > arrvIndex {
		return ae, nil

	} else if currIndex == arrvIndex {
		if flight.State == int(fieldstate.CarFlightState_Atstop) {
			return ae, nil
		} else {
			ae.RemainingStops = 1
		}
	} else {
		if flight.State == int(fieldstate.CarFlightState_Atstop) {
			ae.RemainingStops = arrvIndex - currIndex
		} else {
			ae.RemainingStops = arrvIndex - currIndex + 1
		}
	}

	// 剩余里程
	yokeeCarDetail, err := b.repo.GetYokeeCarDetail(ctx, flight.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetYokeeCarDetail error: %w", err)
	}

	// 车辆速度默认 2m/s
	speedLimit := float64(flight.MaxSpeedLimit)
	if flight.ExtendYokeeID != nil {
		flightExtendYokee, err := b.repo.GetFlightExtendYokee(ctx, *flight.ExtendYokeeID)
		if err != nil {
			return nil, fmt.Errorf("repo.GetFlightExtendYokee error: %w", err)
		}
		if flightExtendYokee.YokeeDispatchID != int(yokeeCarDetail.DispatchId) {
			return ae, nil
		}
	}

	totalDis := float64(0)
	if flight.State != int(fieldstate.CarFlightState_Atstop) {
		if len(route.RoutingPath.Segements) > currIndex {
			segement := route.RoutingPath.Segements[currIndex]
			for _, point := range segement.Points {
				dis := lonlat.GpsDistance(yokeeCarDetail.LatWgs84, yokeeCarDetail.LonWgs84, point.Lat, point.Lon)
				if totalDis == 0 || dis <= totalDis {
					totalDis = dis
				} else {
					totalDis += dis
				}
			}
		}
	}

	for i := currIndex + 1; i <= arrvIndex; i++ {
		segement := route.RoutingPath.Segements[i]
		lastCoord := lonlat.Coord{}
		for j, point := range segement.Points {
			if j == 0 {
				lastCoord.Lon = point.Lon
				lastCoord.Lat = point.Lat
				continue
			}
			totalDis += lonlat.GpsDistance(lastCoord.Lat, lastCoord.Lon, point.Lat, point.Lon)
			lastCoord.Lat, lastCoord.Lon = point.Lat, point.Lon
		}
	}

	ae.RemainingMileage = totalDis

	if ae.RemainingStops > 0 && ae.RemainingMileage > 0 {
		ae.RemainingDuration = float64((ae.RemainingStops-1)*FlightStopDurationSec) + ae.RemainingMileage/speedLimit
	}

	return ae, nil
}

type UpdateFlightBookingRequest struct {
	FlightId          int
	StartStopIndex    int
	EndStopIndex      int
	ChangeTicketCount int
}

func (b *CarFlightBiz) UpdateFlightBooking(ctx context.Context, req *UpdateFlightBookingRequest) (*ent.CarsFlight, error) {
	flight, err := b.repo.GetFlight(ctx, req.FlightId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFlight error: %w", err)
	}

	if util.InSlice(flight.State, []int{int(fieldstate.CarFlightState_Finish), int(fieldstate.CarFlightState_Cancel)}) {
		return nil, nil
	}

	// 0-未匹配 1-匹配开始 2-匹配成功
	var flag int
	for i, stopStock := range flight.StopStock {
		if i == req.StartStopIndex {
			flag = 1
			flight.StopStock[i].Ups += req.ChangeTicketCount

		} else if flag == 1 && i == req.EndStopIndex {
			flag = 2
			flight.StopStock[i].Downs += req.ChangeTicketCount
			break
		}

		if flag == 1 {
			if flight.SeatsNum-stopStock.Sales-req.ChangeTicketCount >= 0 {
				flight.StopStock[i].Sales += req.ChangeTicketCount
			} else {
				break
			}
		}
	}

	if flag != 2 {
		return nil, fmt.Errorf("flight booking failed")
	}

	return b.repo.UpdateFlightStock(ctx, flight.ID, flight.StopStock)
}

func (b *CarFlightBiz) GetCarSeatTableOccupiedSeats(ctx context.Context, deviceId string) (int, error) {
	seatTable, err := b.repo.GetCarSeatTable(ctx, deviceId)
	if err != nil {
		return 0, fmt.Errorf("repo.GetCarSeatTable error: %w", err)
	}

	var seats int
	for _, seat := range seatTable {
		if seat {
			seats++
		}
	}

	return seats, nil
}

func (b *CarFlightBiz) GetYokeeCarDetail(ctx context.Context, vehicleName string) (*carflightV1.GetYokeeCarDetailReply, error) {
	detail, err := b.zelos.VehicleDetail(ctx, vehicleName)
	if err != nil {
		return nil, fmt.Errorf("zelos.VehicleDetail error: %w", err)
	}

	var stops []*carflightV1.Stop
	for _, stop := range detail.Stops {
		stops = append(stops, &carflightV1.Stop{
			Id:       int32(stop.Id),
			Name:     stop.Name,
			LonWgs84: stop.LonWgs84,
			LatWgs84: stop.LatWgs84,
			LonGcj02: stop.LonGcj02,
			LatGcj02: stop.LatGcj02,
		})
	}

	var goals []*carflightV1.Goal
	for _, goal := range detail.Goals {
		goals = append(goals, &carflightV1.Goal{
			StopId:    int32(goal.StopId),
			StopName:  goal.StopName,
			GoalIndex: int32(goal.GoalIndex),
		})
	}

	return &carflightV1.GetYokeeCarDetailReply{
		Id:                 int32(detail.Id),
		Name:               detail.Name,
		Number:             detail.Number,
		Vin:                detail.Vin,
		StationId:          int32(detail.StationId),
		StationName:        detail.StationName,
		BusinessStatus:     detail.BusinessStatus,
		BusinessStatusName: detail.BusinessStatusName,
		Model:              detail.Model,
		BoxVolume:          detail.BoxVolume,
		BoxSize:            detail.BoxSize,
		Weight:             detail.Weight,
		VehicleSize:        detail.VehicleSize,
		NoLoadEndurance:    detail.NoLoadEndurance,
		FullLoadEndurance:  detail.FullLoadEndurance,
		MaxSpeed:           detail.MaxSpeed,
		Stops:              stops,
		LonWgs84:           detail.LonWgs84,
		LatWgs84:           detail.LatWgs84,
		LonGcj02:           detail.LonGcj02,
		LatGcj02:           detail.LatGcj02,
		Online:             detail.Online,
		BatteryCharging:    detail.BatteryCharging,
		BatteryPower:       detail.BatteryPower,
		DispatchId:         detail.DispatchId,
		CurrentGoalIndex:   int32(detail.CurrentGoalIndex),
		Goals:              goals,
	}, nil
}

func (biz *CarFlightBiz) GetYokeeCarDetailCache(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error) {
	detail, err := biz.repo.GetYokeeCarDetail(ctx, deviceId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("repo.GetYokeeCarDetail error: %w", err)
	}
	return detail, nil
}
