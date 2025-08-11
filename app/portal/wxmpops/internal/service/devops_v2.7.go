package service

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"

	"grmicro/pkg/data/database/fieldstate"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	devopsV1 "grmicro/pkg/pb/portal/wxmpops/v1"
)

// DispatchSchedulability 检查调度可行性
func (s *DevopsService) DispatchSchedulability(ctx context.Context, req *devopsV1.DispatchSchedulabilityRequest) (*devopsV1.DispatchSchedulabilityReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
	}

	scheMode := cardispatchV1.ScheMode_ScheMode_OpsDeploymentVehicles
	if req.IsAttractCustomers {
		scheMode = cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers
	}

	reply2, err := s.grpcc.CarDispatchGrpc().CheckCarSchedulability(ctx, &cardispatchV1.CheckCarSchedulabilityRequest{
		CarId:    int32(car.ID),
		ScheMode: scheMode,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarSchedulability error: %w", err))
	}
	if reply2.Data == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarSchedulability data empty"))
	}

	ability := reply2.Data

	return &devopsV1.DispatchSchedulabilityReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.DispatchSchedulabilityReply_Data{
			Enable:         ability.Enable,
			CarOnline:      ability.CarOnline,
			CarEstopOk:     ability.CarEstopOk,
			CarState:       ability.CarState,
			CarPower:       ability.CarPower,
			CarCoord:       ability.CarCoord,
			CarAutoSupport: ability.CarAutoSupport,
			CarInRoad:      ability.CarInRoad,
		},
	}, nil
}

// DispatchPlanningPath 规划路径
func (s *DevopsService) DispatchPlanningPath(ctx context.Context, req *devopsV1.DispatchPlanningPathRequest) (*devopsV1.DispatchPlanningPathReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
	}

	reply2, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("cbiz.CarLonLat error: %w", err)
	}
	carCoord := reply2.Coord

	reply3, err := s.grpcc.CarDispatchGrpc().CheckCarReachability(ctx, &cardispatchV1.CheckCarReachabilityRequest{
		CarId: int32(car.ID),
		EndPoint: &cardispatchV1.EndPoint{
			Id:  req.EndPoint.Id,
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
		IsAroundObstacles: req.IsAroundObstacles,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarReachability error: %w", err))
	}

	var routes []*devopsV1.DispatchPlanningPathReply_Path
	for _, path := range reply3.Data.GetPath() {
		segs := []*devopsV1.RoutingPath_Segement{}
		for _, seg := range path.GetSegement() {
			points := []*devopsV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &devopsV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &devopsV1.RoutingPath_Segement{
				Point: points,
			})
		}

		i := 0
		minIndex := 0
		minDistance := float64(0)
		for _, segment := range segs {
			for _, point := range segment.GetPoint() {
				distance := lonlat.GpsDistance(carCoord.LatWgs84, carCoord.LonWgs84, point.WgsLat, point.WgsLon)
				if distance < minDistance || minDistance == 0 {
					minDistance = distance
					minIndex = i
				}
				i++
			}
		}

		i = 0
		remainingMileage := float64(0)
		lastPoint := &cardispatchV1.PointWgs84{}
		for _, segment := range segs {
			for _, point := range segment.GetPoint() {
				if i > minIndex {
					remainingMileage = lonlat.GpsDistance(point.WgsLat, point.WgsLon, lastPoint.Lat, lastPoint.Lon)

				} else if i == minIndex {
					lastPoint.Lat = point.WgsLat
					lastPoint.Lon = point.WgsLon
				}
				i++
			}
		}

		routes = append(routes, &devopsV1.DispatchPlanningPathReply_Path{
			Route:            &devopsV1.RoutingPath{Segement: segs},
			EstimatedSecond:  float32(remainingMileage) / 2,
			EstimatedMileage: float32(remainingMileage),
		})
	}

	return &devopsV1.DispatchPlanningPathReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    routes,
	}, nil
}

// StartDispatch 开始调度任务
func (s *DevopsService) StartDispatch(ctx context.Context, req *devopsV1.StartDispatchRequest) (*devopsV1.StartDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Idle {
		if car.UseOrderID > 0 {
			return nil, s.toSvcErr(ctx, fmt.Errorf("car is in order"))

		} else if car.DispatchTaskID > 0 {
			return nil, s.toSvcErr(ctx, fmt.Errorf("car is dispatching"))

		} else {
			return nil, s.toSvcErr(ctx, fmt.Errorf("car is not idle"))
		}
	}

	scheMode := cardispatchV1.ScheMode_ScheMode_OpsDeploymentVehicles
	if req.IsAttractCustomers {
		scheMode = cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	scheTask, err := s.grpcc.CarDispatchGrpc().StartScheTask(ctxg, &cardispatchV1.StartScheTaskRequest{
		CarId: int32(car.ID),
		EndPoint: &cardispatchV1.EndPoint{
			Id:  req.EndPoint.Id,
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
		PathIndex: req.PathIndex,
		ScheMode:  scheMode,
		ScheArgs: &cardispatchV1.ScheArgs{
			LoadLimit: cardispatchV1.ScheArgs_LoadLimit_None,
			AroundObstacles: util.IfThen(req.IsAroundObstacles,
				cardispatchV1.ScheArgs_AroundObstacles_Yes,
				cardispatchV1.ScheArgs_AroundObstacles_No,
			),
			EndLockState: cardispatchV1.ScheArgs_EndLockState_OperationLock,
		},
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.StartScheTask error: %w", err))
	}

	segs := []*devopsV1.RoutingPath_Segement{}
	for _, seg := range scheTask.GetPath().GetSegement() {
		points := []*devopsV1.RoutingPath_Segement_Point{}
		for _, point := range seg.GetPoint() {
			coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
			points = append(points, &devopsV1.RoutingPath_Segement_Point{
				WgsLon: coord.WgsLon,
				WgsLat: coord.WgsLat,
				GcjLon: coord.GcjLon,
				GcjLat: coord.GcjLat,
				BdLon:  coord.BdLon,
				BdLat:  coord.BdLat,
			})
		}
		segs = append(segs, &devopsV1.RoutingPath_Segement{
			Point: points,
		})
	}

	return &devopsV1.StartDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.DispatchTask{
			CarId: scheTask.CarId,
			EndPoint: &devopsV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:         scheTask.State,
			AbnormalState: scheTask.AbnormalState,
			Path: &devopsV1.RoutingPath{
				Segement: segs,
			},
			Remark: scheTask.Remark,
		},
	}, nil
}

// GetCarDispatch 车辆当前调度
func (s *DevopsService) GetCarDispatch(ctx context.Context, req *devopsV1.GetCarDispatchRequest) (*devopsV1.GetCarDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	scheTask, err := s.grpcc.CarDispatchGrpc().GetLastScheTask(ctx, &cardispatchV1.GetLastScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetLastScheTask error: %w", err))

	} else if scheTask == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("reply data is empty"))
	}

	var (
		carSpeed         float32
		remainingMileage float64
		remainingSecond  float64
		segs             []*devopsV1.RoutingPath_Segement
	)
	if !util.InSlice(scheTask.State, []int32{int32(fieldstate.ScheTaskState_Finished), int32(fieldstate.ScheTaskState_Canceled),
		int32(fieldstate.ScheTaskState_Stopped)}) {

		reply, err := s.grpcc.CarMeasureGrpc().CarSpeed(ctx, &carmeasureV1.Device{DeviceId: car.DeviceID})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarSpeed error: %w", err))
		}

		carSpeed = util.IfThen(reply.Speed > 0.0001, reply.Speed, float32(0))

		reply2, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarLonLat error: %w", err))
		}
		carCoord := reply2.Coord

		for _, seg := range scheTask.GetPath().GetSegement() {
			points := []*devopsV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &devopsV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &devopsV1.RoutingPath_Segement{
				Point: points,
			})
		}

		remainingMileage = s.remainingMileage(carCoord, scheTask.GetPath().GetSegement())
		remainingSecond = remainingMileage / 2

	} else {
		for _, seg := range scheTask.GetPath().GetSegement() {
			points := []*devopsV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &devopsV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &devopsV1.RoutingPath_Segement{
				Point: points,
			})
		}
	}

	var isAttractCustomers bool
	if scheTask.ScheMode == cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers {
		isAttractCustomers = true
	}

	var isAroundObstacles bool
	if scheTask.ScheArgs.AroundObstacles == cardispatchV1.ScheArgs_AroundObstacles_Yes {
		isAroundObstacles = true
	}

	return &devopsV1.GetCarDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.DispatchTask{
			Id:    uint32(scheTask.Id),
			CarId: scheTask.CarId,
			EndPoint: &devopsV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:         scheTask.State,
			AbnormalState: scheTask.AbnormalState,
			Path: &devopsV1.RoutingPath{
				Segement: segs,
			},
			Remark:             scheTask.Remark,
			ScenicAreaId:       int32(car.ScenicAreaID),
			IsAttractCustomers: isAttractCustomers,
			IsAroundObstacles:  isAroundObstacles,
			CurrentSpeed:       carSpeed,
			RemainingMileage:   float32(remainingMileage),
			RemainingSecond:    float32(remainingSecond),
		},
	}, nil
}

// GetDispatchInfo 调度任务详情
func (s *DevopsService) GetDispatchInfo(ctx context.Context, req *devopsV1.GetDispatchInfoRequest) (*devopsV1.GetDispatchInfoReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
	}

	scheTask, err := s.grpcc.CarDispatchGrpc().GetScheTask(ctx, &cardispatchV1.GetScheTaskRequest{
		CarId:      int32(car.ID),
		ScheTaskId: int32(req.DispatchId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.GetScheTask error: %w", err))

	} else if scheTask == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("reply data is empty"))
	}

	var (
		carSpeed         float32
		remainingMileage float64
		remainingSecond  float64
		segs             []*devopsV1.RoutingPath_Segement
	)
	if !util.InSlice(scheTask.State, []int32{int32(fieldstate.ScheTaskState_Finished), int32(fieldstate.ScheTaskState_Canceled),
		int32(fieldstate.ScheTaskState_Stopped)}) {

		reply, err := s.grpcc.CarMeasureGrpc().CarSpeed(ctx, &carmeasureV1.Device{DeviceId: car.DeviceID})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarSpeed error: %w", err))
		}

		carSpeed = util.IfThen(reply.Speed > 0.0001, reply.Speed, float32(0))

		reply2, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarLonLat error: %w", err))
		}
		carCoord := reply2.Coord

		for _, seg := range scheTask.GetPath().GetSegement() {
			points := []*devopsV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &devopsV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &devopsV1.RoutingPath_Segement{
				Point: points,
			})
		}

		remainingMileage = s.remainingMileage(carCoord, scheTask.GetPath().GetSegement())
		remainingSecond = remainingMileage / 2

	} else {
		for _, seg := range scheTask.GetPath().GetSegement() {
			points := []*devopsV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &devopsV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &devopsV1.RoutingPath_Segement{
				Point: points,
			})
		}
	}

	var isAttractCustomers bool
	if scheTask.ScheMode == cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers {
		isAttractCustomers = true
	}

	var isAroundObstacles bool
	if scheTask.ScheArgs.AroundObstacles == cardispatchV1.ScheArgs_AroundObstacles_Yes {
		isAroundObstacles = true
	}

	return &devopsV1.GetDispatchInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.DispatchTask{
			Id:    uint32(scheTask.Id),
			CarId: scheTask.CarId,
			EndPoint: &devopsV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:         scheTask.State,
			AbnormalState: scheTask.AbnormalState,
			Path: &devopsV1.RoutingPath{
				Segement: segs,
			},
			Remark:             scheTask.Remark,
			ScenicAreaId:       int32(car.ScenicAreaID),
			IsAttractCustomers: isAttractCustomers,
			IsAroundObstacles:  isAroundObstacles,
			CurrentSpeed:       carSpeed,
			RemainingMileage:   float32(remainingMileage),
			RemainingSecond:    float32(remainingSecond),
		},
	}, nil
}

// PauseDispatch 暂停调度任务
func (s *DevopsService) PauseDispatch(ctx context.Context, req *devopsV1.PauseDispatchRequest) (*devopsV1.PauseDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().PauseScheTask(ctxg, &cardispatchV1.PauseScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.PauseScheTask error: %w", err))
	}

	return &devopsV1.PauseDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// RestartDispatch 重启调度任务
func (s *DevopsService) RestartDispatch(ctx context.Context, req *devopsV1.RestartDispatchRequest) (*devopsV1.RestartDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().RestartScheTask(ctxg, &cardispatchV1.RestartScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.RestartScheTask error: %w", err))
	}

	return &devopsV1.RestartDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CancelDispatch 取消调度任务
func (s *DevopsService) CancelDispatch(ctx context.Context, req *devopsV1.CancelDispatchRequest) (*devopsV1.CancelDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().CancelScheTask(ctxg, &cardispatchV1.CancelScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.CancelScheTask error: %w", err))
	}

	return &devopsV1.CancelDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CloseDispatch 关闭调度任务
func (s *DevopsService) CloseDispatch(ctx context.Context, req *devopsV1.CloseDispatchRequest) (*devopsV1.CloseDispatchReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return &devopsV1.CloseDispatchReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
		}, nil
	}

	scheTask, err := s.grpcc.CarDispatchGrpc().GetScheTask(ctx, &cardispatchV1.GetScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.GetScheTask error: %w", err))

	} else if !util.InSlice(fieldstate.ScheTaskState(scheTask.State), []fieldstate.ScheTaskState{
		fieldstate.ScheTaskState_Finished, fieldstate.ScheTaskState_Canceled, fieldstate.ScheTaskState_Stopped}) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatch task is in progress"))
	}

	return &devopsV1.CloseDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *DevopsService) GetDispatchEvents(ctx context.Context, req *devopsV1.GetDispatchEventsRequest) (*devopsV1.GetDispatchEventsReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	if !util.InSlice(int(req.ScenicAreaId), user.ScenicAreaIds) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no permission for scenic area %d", req.ScenicAreaId))
	}

	var carId int
	if req.DeviceId != "" {
		car, err := s.biz.GetCarByDeviceID(ctx, user.ScenicAreaIds, req.DeviceId)
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
		}
		carId = car.ID
	}

	reply, err := s.grpcc.CarDispatchGrpc().GetScheTaskEvents(ctx, &cardispatchV1.GetScheTaskEventsRequest{
		ScenicAreaId: req.ScenicAreaId,
		CarId:        int32(carId),
		ScheTaskId:   int32(req.DispatchId),
		LastEventId:  req.LastEventId,
		PageSize:     int32(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.RestartScheTask error: %w", err))
	}

	fsCli, err := s.grpcc.FileStorageClient(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpcc.FileStorageClient error: %w", err))
	}

	var list []*devopsV1.DispatchEvent

	scenicAreaMap := make(map[int32]string)
	carMap := make(map[int32]string)
	for _, event := range reply.Events {
		if _, exists := scenicAreaMap[event.ScenicAreaId]; !exists {
			if event.ScenicAreaId == 0 {
				scenicAreaMap[event.ScenicAreaId] = "未知"
			}
			scenicArea, err := s.biz.GetScenicArea(ctx, int(event.ScenicAreaId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaByID error: %w", err))
			}
			scenicAreaMap[event.ScenicAreaId] = scenicArea.Name
		}
		if _, exists := carMap[event.CarId]; !exists {
			if event.CarId == 0 {
				carMap[event.CarId] = "未知"
			}
			car, err := s.biz.GetCar(ctx, []int{int(event.ScenicAreaId)}, int(event.CarId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
			}
			carMap[event.CarId] = car.CarName
		}

		var images []*devopsV1.File
		if len(event.ImageIds) == 0 {
			reply2, err := fsCli.GetFiles(ctx, &filestorageV1.GetFilesRequest{FileIds: event.ImageIds})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("fsCli.GetFiles error: %w", err))
			}
			for _, file := range reply2.Files {
				images = append(images, &devopsV1.File{
					Id:  file.Id,
					Url: file.Url,
				})
			}
		}
		var coord *zzzV1.CoordPoint
		if event.LonWgs84 > 0 && event.LatWgs84 > 0 {
			fullLonlant := lonlat.WGS84ToFull(event.LonWgs84, event.LatWgs84)
			coord = &zzzV1.CoordPoint{
				LonWgs84: fullLonlant.WgsLon,
				LatWgs84: fullLonlant.WgsLat,
				LonGcj02: fullLonlant.GcjLon,
				LatGcj02: fullLonlant.GcjLat,
				LonBd:    fullLonlant.BdLon,
				LatBd:    fullLonlant.BdLat,
			}
		}

		list = append(list, &devopsV1.DispatchEvent{
			Id:             uint32(event.Id),
			DispatchId:     uint32(event.ScheTaskId),
			ScenicAreaId:   event.ScenicAreaId,
			ScenicAreaName: scenicAreaMap[event.ScenicAreaId],
			CarId:          uint32(event.CarId),
			CarName:        carMap[event.CarId],
			State:          event.ScheState,
			AbnormalState:  event.ScheAbnormalState,
			Images:         images,
			Coord:          coord,
			Remark:         event.Remark,
			CreateTime:     util.FormatTime(util.ToTime(event.CreateTime), 0),
		})
	}

	return &devopsV1.GetDispatchEventsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *DevopsService) remainingMileage(coord *zzzV1.Coord, segements []*cardispatchV1.MapPath_Segement) float64 {
	if coord == nil || len(segements) == 0 {
		return 0
	}

	coord2 := lonlat.Coord{
		Lon: coord.LonWgs84,
		Lat: coord.LatWgs84,
	}

	route := lonlat.Route{}
	for _, seg := range segements {
		var seg2 lonlat.Segment
		for _, point := range seg.GetPoint() {
			seg2.Points = append(seg2.Points, &lonlat.Coord{
				Lon: point.Lon,
				Lat: point.Lat,
			})
		}
		route.Segments = append(route.Segments, &seg2)
	}

	return lonlat.CalculateRemainingDistance(&coord2, &route)
}
