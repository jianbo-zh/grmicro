package service

import (
	"context"
	"fmt"
	"time"

	"grmicro/app/micro/cardispatch/internal/biz"
	"grmicro/app/micro/cardispatch/internal/repo"

	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	confV1 "grmicro/pkg/pb/config/v1"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"
	dispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"
)

type DispatchService struct {
	dispatchV1.UnimplementedDispatchServer

	app *confV1.App
	biz *biz.Dispatchbiz

	log *log.Helper
}

func NewDispatchService(app *confV1.App, biz *biz.Dispatchbiz, logger log.Logger) *DispatchService {
	return &DispatchService{
		app: app,
		biz: biz,
		log: log.NewHelper(logger),
	}
}

func (s *DispatchService) CheckCarSchedulability(ctx context.Context, req *dispatchV1.CheckCarSchedulabilityRequest) (*dispatchV1.CheckCarSchedulabilityReply, error) {
	scheMode, err := s.fromScheMode(req.ScheMode)
	if err != nil {
		return nil, s.toSvcErrf("fromScheMode error: %w", err)
	}

	result, err := s.biz.CheckSchedulability(ctx, &biz.CheckSchedulability{
		CarID:    int(req.CarId),
		ScheMode: scheMode,
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.CheckSchedulability error: %w", err)
	}
	if !result.Enable {
		return nil, s.toSvcErrf("不支持调度：%s", result.Message)
	}

	return &dispatchV1.CheckCarSchedulabilityReply{
		Data: &dispatchV1.CheckCarSchedulabilityReply_Data{
			Enable:         result.Enable,
			CarOnline:      result.CarOnline,
			CarEstopOk:     result.CarEstopOk,
			CarState:       result.CarState,
			CarPower:       result.CarPower,
			CarCoord:       result.CarCoord,
			CarAutoSupport: result.CarAutoSupport,
			CarInRoad:      result.CarInRoad,
		},
	}, nil
}

func (s *DispatchService) CheckCarReachability(ctx context.Context, req *dispatchV1.CheckCarReachabilityRequest) (*dispatchV1.CheckCarReachabilityReply, error) {
	result, err := s.biz.CheckReachability(ctx, &biz.CheckReachability{
		CarID: int(req.CarId),
		Dest: &lonlat.Coord{
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
		IsAroundObstacles: req.IsAroundObstacles,
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.CheckReachability error: %w", err)
	}

	var paths []*dispatchV1.MapPath
	for _, path := range result {
		segs := []*dispatchV1.MapPath_Segement{}
		for _, seg := range path.Segements {
			points := []*dispatchV1.PointWgs84{}
			for _, point := range seg.Points {
				points = append(points, &dispatchV1.PointWgs84{
					Lon: point.Lon,
					Lat: point.Lat,
				})
			}
			segs = append(segs, &dispatchV1.MapPath_Segement{
				Point: points,
			})
		}
		paths = append(paths, &dispatchV1.MapPath{
			Segement: segs,
		})
	}

	return &dispatchV1.CheckCarReachabilityReply{
		Data: &dispatchV1.CheckCarReachabilityReply_Data{
			Path: paths,
		},
	}, nil
}

func (s *DispatchService) fromScheMode(scheMode cardispatchV1.ScheMode) (fieldtype.ScheMode, error) {
	switch scheMode {
	case cardispatchV1.ScheMode_ScheMode_UserFreeScheduling:
		return fieldtype.ScheMode_UserFreeScheduling, nil
	case cardispatchV1.ScheMode_ScheMode_OpsDeploymentVehicles:
		return fieldtype.ScheMode_OpsDeploymentVehicles, nil
	case cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers:
		return fieldtype.ScheMode_OpsAttractionCustomers, nil
	default:
		return 0, fmt.Errorf("不支持的调度模式: %s", scheMode)
	}
}

func (s *DispatchService) fromScheArgs(args *dispatchV1.ScheArgs) (*types.ScheArgs, error) {
	if args == nil {
		return nil, fmt.Errorf("调度参数不能为空")
	}

	scheArgs := &types.ScheArgs{}

	switch args.LoadLimit {
	case cardispatchV1.ScheArgs_LoadLimit_NoLoadDispatch:
		scheArgs.LoadLimit = fieldtype.ScheArgsLoadLimit_NoLoad
	case cardispatchV1.ScheArgs_LoadLimit_HaveLoadDispatch:
		scheArgs.LoadLimit = fieldtype.ScheArgsLoadLimit_MustLoad
	case cardispatchV1.ScheArgs_LoadLimit_None:
		scheArgs.LoadLimit = fieldtype.ScheArgsLoadLimit_None
	default:
		return nil, fmt.Errorf("不支持的调度参数: %s", args.LoadLimit)
	}

	switch args.AroundObstacles {
	case cardispatchV1.ScheArgs_AroundObstacles_No:
		scheArgs.AroundObstacles = fieldtype.ScheArgsAroundObstacles_No
	case cardispatchV1.ScheArgs_AroundObstacles_Yes:
		scheArgs.AroundObstacles = fieldtype.ScheArgsAroundObstacles_Yes
	default:
		return nil, fmt.Errorf("不支持的调度参数: %s", args.AroundObstacles)
	}

	switch args.EndLockState {
	case cardispatchV1.ScheArgs_EndLockState_OperationLock:
		scheArgs.EndLockState = fieldtype.ScheArgsEndLockState_OperationLock
	case cardispatchV1.ScheArgs_EndLockState_MaintainLock:
		scheArgs.EndLockState = fieldtype.ScheArgsEndLockState_MaintainLock
	default:
		return nil, fmt.Errorf("不支持的调度参数: %s", args.EndLockState)
	}

	return scheArgs, nil

}

func (s *DispatchService) StartScheTask(ctx context.Context, req *dispatchV1.StartScheTaskRequest) (*dispatchV1.ScheTask, error) {

	scheMode, err := s.fromScheMode(req.ScheMode)
	if err != nil {
		return nil, s.toSvcErrf("fromScheMode error: %w", err)
	}

	scheArgs, err := s.fromScheArgs(req.ScheArgs)
	if err != nil {
		return nil, s.toSvcErrf("fromScheArgs error: %w", err)
	}

	stask, err := s.biz.StartScheTask(ctx, &biz.StartScheTaskRequest{
		CarID: int(req.CarId),
		Dest: &types.Coord{
			Id:  int(req.EndPoint.Id),
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
		RoutingIndex: int(req.PathIndex),
		ScheMode:     scheMode,
		ScheArgs:     scheArgs,
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.StartScheTask error: %w", err)
	}

	segs := []*dispatchV1.MapPath_Segement{}
	for _, seg := range stask.RoutingPath.Segements {
		points := []*dispatchV1.PointWgs84{}
		for _, point := range seg.Points {
			points = append(points, &dispatchV1.PointWgs84{
				Lon: point.Lon,
				Lat: point.Lat,
			})
		}
		segs = append(segs, &dispatchV1.MapPath_Segement{
			Point: points,
		})
	}

	return &dispatchV1.ScheTask{
		Id:    int32(stask.ID),
		CarId: int32(stask.CarID),
		EndPoint: &dispatchV1.EndPoint{
			Id:  uint32(stask.DestID),
			Lon: stask.DestLon,
			Lat: stask.DestLat,
		},
		State:         int32(stask.State),
		AbnormalState: int32(stask.AbnormalState),
		Remark:        stask.Remark,
		Path:          &dispatchV1.MapPath{Segement: segs},
		StartTime:     timestamppb.New(stask.CreateTime),
	}, nil
}

func (s *DispatchService) PauseScheTask(ctx context.Context, req *dispatchV1.PauseScheTaskRequest) (*emptypb.Empty, error) {
	err := s.biz.PauseScheTask(context.WithoutCancel(ctx), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf("biz.PauseScheTask error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

func (s *DispatchService) PauseScheTaskTemp(ctx context.Context, req *dispatchV1.PauseScheTaskTempRequest) (*emptypb.Empty, error) {
	err := s.biz.PauseScheTaskTemp(context.WithoutCancel(ctx), int(req.CarId), time.Duration(req.PauseDuration))
	if err != nil {
		return nil, s.toSvcErrf("biz.PauseScheTaskTemp error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

func (s *DispatchService) RestartScheTask(ctx context.Context, req *dispatchV1.RestartScheTaskRequest) (*emptypb.Empty, error) {
	err := s.biz.RestartScheTask(context.WithoutCancel(ctx), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf("biz.RestartScheTask error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

func (s *DispatchService) GetScheTask(ctx context.Context, req *dispatchV1.GetScheTaskRequest) (*dispatchV1.ScheTask, error) {
	stask, err := s.biz.GetScheTask(ctx, int(req.CarId), int(req.ScheTaskId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetScheTask error: %w", err)
	}

	segs := []*dispatchV1.MapPath_Segement{}
	for _, seg := range stask.RoutingPath.Segements {
		points := []*dispatchV1.PointWgs84{}
		for _, point := range seg.Points {
			points = append(points, &dispatchV1.PointWgs84{
				Lon: point.Lon,
				Lat: point.Lat,
			})
		}
		segs = append(segs, &dispatchV1.MapPath_Segement{
			Point: points,
		})
	}
	path := &dispatchV1.MapPath{
		Segement: segs,
	}

	return &dispatchV1.ScheTask{
		CarId: int32(stask.CarID),
		EndPoint: &dispatchV1.EndPoint{
			Id:  uint32(stask.DestID),
			Lon: stask.DestLon,
			Lat: stask.DestLat,
		},
		State:         int32(stask.State),
		AbnormalState: int32(stask.AbnormalState),
		Remark:        stask.Remark,
		Path:          path,
		StartTime:     timestamppb.New(stask.CreateTime),
		Id:            int32(stask.ID),
		Name:          "",
		DeviceId:      stask.DeviceID,
		ScheMode:      dispatchV1.ScheMode(stask.ScheMode),
		ScheArgs: &dispatchV1.ScheArgs{
			LoadLimit:       dispatchV1.ScheArgs_LoadLimit(stask.ScheArgs.LoadLimit),
			AroundObstacles: dispatchV1.ScheArgs_AroundObstacles(stask.ScheArgs.AroundObstacles),
			EndLockState:    dispatchV1.ScheArgs_EndLockState(stask.ScheArgs.EndLockState),
		},
		EndTime: util.ToPbTimestamp0(stask.EndTime),
	}, nil
}

func (s *DispatchService) GetLastScheTask(ctx context.Context, req *dispatchV1.GetLastScheTaskRequest) (*dispatchV1.ScheTask, error) {
	stask, err := s.biz.GetLastScheTask(ctx, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf("biz.GetLastScheTask error: %w", err)
	}

	segs := []*dispatchV1.MapPath_Segement{}
	for _, seg := range stask.RoutingPath.Segements {
		points := []*dispatchV1.PointWgs84{}
		for _, point := range seg.Points {
			points = append(points, &dispatchV1.PointWgs84{
				Lon: point.Lon,
				Lat: point.Lat,
			})
		}
		segs = append(segs, &dispatchV1.MapPath_Segement{
			Point: points,
		})
	}
	path := &dispatchV1.MapPath{
		Segement: segs,
	}

	return &dispatchV1.ScheTask{
		CarId: int32(stask.CarID),
		EndPoint: &dispatchV1.EndPoint{
			Id:  uint32(stask.DestID),
			Lon: stask.DestLon,
			Lat: stask.DestLat,
		},
		State:         int32(stask.State),
		AbnormalState: int32(stask.AbnormalState),
		Remark:        stask.Remark,
		Path:          path,
		StartTime:     timestamppb.New(stask.CreateTime),
		Id:            int32(stask.ID),
		Name:          "",
		DeviceId:      stask.DeviceID,
		ScheMode:      dispatchV1.ScheMode(stask.ScheMode),
		ScheArgs: &dispatchV1.ScheArgs{
			LoadLimit:       dispatchV1.ScheArgs_LoadLimit(stask.ScheArgs.LoadLimit),
			AroundObstacles: dispatchV1.ScheArgs_AroundObstacles(stask.ScheArgs.AroundObstacles),
			EndLockState:    dispatchV1.ScheArgs_EndLockState(stask.ScheArgs.EndLockState),
		},
		EndTime: util.ToPbTimestamp0(stask.EndTime),
	}, nil
}

func (s *DispatchService) GetScheTaskEvents(ctx context.Context, req *dispatchV1.GetScheTaskEventsRequest) (*dispatchV1.GetScheTaskEventsReply, error) {
	limit := int(req.PageSize)
	if limit < 1 {
		limit = util.DefaultPageSize

	} else if limit > util.MaxPageSize {
		limit = util.MaxPageSize
	}

	events, err := s.biz.GetScheTaskEvents(ctx, &repo.GetScheTaskEvents{
		ScenicAreaId: int(req.ScenicAreaId),
		CarID:        int(req.CarId),
		ScheTaskID:   int(req.ScheTaskId),
		Limit:        limit,
		LastEventId:  int(req.LastEventId),
	})
	if err != nil {
		return nil, s.toSvcErrf("biz.StartScheTask error: %w", err)
	}

	var list []*dispatchV1.ScheEvent
	for _, event := range events {
		list = append(list, &dispatchV1.ScheEvent{
			Id:                int32(event.ID),
			ScheTaskId:        int32(event.ScheTaskID),
			ScenicAreaId:      int32(event.ScenicAreaID),
			CarId:             int32(event.CarID),
			ScheState:         int32(event.State),
			ScheAbnormalState: int32(event.AbnormalState),
			ImageIds:          util.IntTSlice[int32](event.ImageIds),
			LonWgs84:          event.LonWgs84,
			LatWgs84:          event.LatWgs84,
			Remark:            event.Remark,
			CreateTime:        timestamppb.New(event.CreateTime),
		})
	}

	return &dispatchV1.GetScheTaskEventsReply{
		Events: list,
	}, nil
}

func (s *DispatchService) CancelScheTask(ctx context.Context, req *dispatchV1.CancelScheTaskRequest) (*emptypb.Empty, error) {
	err := s.biz.CancelScheTask(context.WithoutCancel(ctx), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf("biz.CancelScheTask error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *DispatchService) FinishScheTask(ctx context.Context, req *dispatchV1.FinishScheTaskRequest) (*emptypb.Empty, error) {
	err := s.biz.FinishScheTask(context.WithoutCancel(ctx), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf("biz.FinishScheTask error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

func (s *DispatchService) ReleaseUseRightsNotify(ctx context.Context, req *dispatchV1.ReleaseUseRightsNotifyRequest) (*emptypb.Empty, error) {
	err := s.biz.ReleaseUseRightsNotify(ctx, req.Param, req.Reason)
	if err != nil {
		return nil, s.toSvcErrf("biz.ReleaseUseRightsNotify error: %w", err)
	}

	return &emptypb.Empty{}, nil
}

func (s *DispatchService) toSvcErrf(format string, a ...any) error {
	return s.toSvcErr(fmt.Errorf(format, a...))
}

func (s *DispatchService) toSvcErr(err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
