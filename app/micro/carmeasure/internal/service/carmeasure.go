package service

import (
	"context"
	"fmt"
	"grmicro/app/micro/carmeasure/internal/biz"
	"time"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/durationpb"
)

type CarMeasureService struct {
	carmeasureV1.UnimplementedCarMeasureServer

	log *log.Helper

	biz *biz.CarMeasureBiz
}

func NewCarMeasureService(biz *biz.CarMeasureBiz, logger log.Logger) *CarMeasureService {
	return &CarMeasureService{
		biz: biz,

		log: log.NewHelper(logger),
	}
}

// CarSpeed
func (s *CarMeasureService) CarSpeed(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarSpeedReply, error) {
	common, data, err := s.metricChassisData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.MetricChassisData error: %w", err)
	}

	return &carmeasureV1.CarSpeedReply{
		Uuid:  common.Uuid,
		Speed: float32(data.SpeedMps),
	}, nil
}

// CarLonLat
func (s *CarMeasureService) CarLonLat(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarLonLatReply, error) {
	common, data, err := s.metricGpsData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.MetricGpsData error: %w", err)
	}

	return &carmeasureV1.CarLonLatReply{
		Uuid: common.GetUuid(),
		Coord: &zzzV1.Coord{
			LonWgs84: data.Longitude,
			LatWgs84: data.Latitude,
		},
	}, nil
}

// CarHeading
func (s *CarMeasureService) CarHeading(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarHeadingReply, error) {
	common, data, err := s.metricLocalizationData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.MetricLocalizationData error: %w", err)
	}

	return &carmeasureV1.CarHeadingReply{
		Uuid:    common.GetUuid(),
		Heading: float32(data.Heading),
	}, nil
}

// CarSupportType
func (s *CarMeasureService) CarSupportType(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarSupportTypeReply, error) {
	common, data, err := s.eventAlarmSupport(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventAlarmSupport error: %w", err)
	}

	return &carmeasureV1.CarSupportTypeReply{
		Uuid:        common.GetUuid(),
		SupportType: int32(data.SupportType),
	}, nil
}

// CarDrivingState
func (s *CarMeasureService) CarDrivingState(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarDrivingStateReply, error) {
	common, data, err := s.eventVehicleState(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventVehicleState error: %w", err)
	}

	return &carmeasureV1.CarDrivingStateReply{
		Uuid:         common.GetUuid(),
		VehicleState: int32(data.VehicleState),
	}, nil
}

// CarRemainingPower
func (s *CarMeasureService) CarRemainingPower(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarRemainingPowerReply, error) {
	common, data, err := s.metricBatData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.MetricBatData error: %w", err)
	}

	return &carmeasureV1.CarRemainingPowerReply{
		Uuid: common.GetUuid(),
		Soc:  float32(data.Soc),
	}, nil
}

// CarInRoad
func (s *CarMeasureService) CarInRoad(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarInRoadReply, error) {
	common, data, err := s.eventLocatedType(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventLocatedType error: %w", err)
	}

	return &carmeasureV1.CarInRoadReply{
		Uuid:   common.GetUuid(),
		InRoad: data.LocatedType == 1, // locatedtype:lane、parking、unkonwn
	}, nil
}

// CarLoad
func (s *CarMeasureService) CarLoad(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarLoadReply, error) {
	common, data, err := s.eventPInCarDetect(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventPInCarDetect error: %w", err)
	}

	return &carmeasureV1.CarLoadReply{
		Uuid:    common.GetUuid(),
		CarLoad: int32(data.CarinRes),
	}, nil
}

// CarEstop
func (s *CarMeasureService) CarEstop(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarEstopReply, error) {
	common, data, err := s.eventEmergencyBrake(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventEmergencyBrake error: %w", err)
	}

	return &carmeasureV1.CarEstopReply{
		Uuid:    common.GetUuid(),
		IsEstop: data.Flag == 1,
	}, nil
}

// CarSupportAuto
func (s *CarMeasureService) CarSupportAuto(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarSupportAutoReply, error) {
	common, data, err := s.eventAlarmSupport(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.EventAlarmSupport error: %w", err)
	}

	supports := data.SupportType

	return &carmeasureV1.CarSupportAutoReply{
		Uuid:      common.GetUuid(),
		IsSupport: util.InSlice(int(supports), []int{2, 3, 6, 7}),
	}, nil
}

// CarMeasure
func (s *CarMeasureService) CarMeasure(ctx context.Context, req *carmeasureV1.CarMeasureRequest) (*carmeasureV1.CarMeasureReply, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, req.Key)
	if err != nil {
		return nil, s.toSvcErrf("biz.GetMeasure error: %w", err)
	}

	measure, err := s.measureValue(cdata)
	if err != nil {
		return nil, s.toSvcErrf("s.measureValue error: %w", err)
	}

	return &carmeasureV1.CarMeasureReply{
		Measure: measure,
	}, nil
}

// CarMeasures
func (s *CarMeasureService) CarMeasures(ctx context.Context, req *carmeasureV1.CarMeasuresRequest) (*carmeasureV1.CarMeasuresReply, error) {
	cdatas, err := s.biz.GetMeasures(ctx, req.DeviceId, req.Keys...)
	if err != nil {
		return nil, s.toSvcErrf("biz.GetMeasures error: %w", err)
	}

	mesasures := make(map[string]*carmeasureV1.CarMeasuresReply_Measure)
	for key, cdata := range cdatas {
		measure, err := s.measureValue(cdata)
		if err != nil {
			return nil, s.toSvcErrf("s.measureValue error: %w", err)
		}
		mesasures[key] = &carmeasureV1.CarMeasuresReply_Measure{
			Measure: measure,
		}
	}

	return &carmeasureV1.CarMeasuresReply{
		Measures: mesasures,
	}, nil
}

func (s *CarMeasureService) measureValue(cdata *zzzV1.CollectData) (map[string]*zzzV1.Value, error) {
	measureData := map[string]*zzzV1.Value{
		"_module_name": &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: cdata.ModuleName}},
		"_uuid":        &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: int64(cdata.Uuid)}},
	}

	switch fcdata := cdata.Data.(type) {
	case *zzzV1.CollectData_ModuleStatus:
		measureData["camera"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Camera}}
		measureData["canbus"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Canbus}}
		measureData["communication"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Communication}}
		measureData["control"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Control}}
		measureData["fence"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Fence}}
		measureData["gps"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Gps}}
		measureData["guardian"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Guardian}}
		measureData["lidar"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Lidar}}
		measureData["localization"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Localization}}
		measureData["perception"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Perception}}
		measureData["planning"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Planning}}
		measureData["prediction"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Prediction}}
		measureData["radar"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Radar}}
		measureData["routing"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Routing}}
		measureData["state_machine"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.StateMachine}}
		measureData["static_tf"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.StaticTf}}
		measureData["worker"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ModuleStatus.Worker}}
	case *zzzV1.CollectData_BatData:
		measureData["soc"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.BatData.Soc}}
		if fcdata.BatData.Current != nil {
			measureData["current"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.BatData.Current}}
		}
		if fcdata.BatData.Voltage != nil {
			measureData["voltage"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.BatData.Voltage}}
		}
		if fcdata.BatData.Temp != nil {
			measureData["temp"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.BatData.Temp}}
		}

	case *zzzV1.CollectData_ChassisData:
		measureData["speed_mps"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.ChassisData.SpeedMps}}
		if fcdata.ChassisData.BrakePct != nil {
			measureData["brake_pct"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.ChassisData.BrakePct}}
		}
		if fcdata.ChassisData.SteeringPct != nil {
			measureData["steering_pct"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.ChassisData.SteeringPct}}
		}
		if fcdata.ChassisData.ThrottlePct != nil {
			measureData["throttle_pct"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.ChassisData.ThrottlePct}}
		}

	case *zzzV1.CollectData_GpsData:
		measureData["latitude"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.GpsData.Latitude}}
		measureData["longitude"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.GpsData.Longitude}}
		measureData["altitude"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.GpsData.Altitude}}

	case *zzzV1.CollectData_GpsStatus:
		measureData["sats_use_num"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.GpsStatus.SatsUseNum}}
		measureData["diff_age"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.GpsStatus.DiffAge}}

	case *zzzV1.CollectData_GuardianData:
		measureData["limit_speed_forward"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.GuardianData.LimitSpeedForward}}
		measureData["limit_speed_reverse"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.GuardianData.LimitSpeedReverse}}

	case *zzzV1.CollectData_FenceData:
		measureData["fence_limit_speed_forward"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.FenceData.FenceLimitSpeedForward}}
		measureData["fence_limit_speed_reverse"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.FenceData.FenceLimitSpeedReverse}}
		measureData["intervene_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.FenceData.InterveneDistance}}

	case *zzzV1.CollectData_FenceId:
		measureData["start_fence_id"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: fcdata.FenceId.StartFenceId}}
		measureData["end_fence_id"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: fcdata.FenceId.EndFenceId}}

	case *zzzV1.CollectData_UltrasonicData:
		measureData["front_right_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.FrontRightDistance}}
		measureData["front_left_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.FrontLeftDistance}}
		measureData["front_central_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.FrontCentralDistance}}
		measureData["back_right_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.BackRightDistance}}
		measureData["back_left_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.BackLeftDistance}}
		measureData["back_central_distance"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.UltrasonicData.BackCentralDistance}}

	case *zzzV1.CollectData_LocalizationData:
		measureData["heading"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.LocalizationData.Heading}}
		measureData["pos_x"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.LocalizationData.PosX}}
		measureData["pos_y"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.LocalizationData.PosY}}
		measureData["pos_z"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.LocalizationData.PosZ}}

	case *zzzV1.CollectData_PerceptionObstacles:
		measureData["type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.PerceptionObstacles.Type}}
		measureData["spd_x"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.SpdX}}
		measureData["spd_y"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.SpdY}}
		measureData["spd_z"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.SpdZ}}
		measureData["px"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.Px}}
		measureData["py"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.Py}}
		measureData["pz"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.Pz}}
		measureData["dir_x"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.DirX}}
		measureData["dir_y"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.DirY}}
		measureData["dir_z"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.PerceptionObstacles.DirZ}}

	case *zzzV1.CollectData_SysInfo:
		measureData["cpu_load"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.CpuLoad}}
		measureData["cpu_temp"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.CpuTemp}}
		measureData["cpu_usage"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.CpuUsage}}
		measureData["data_box_total"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.DataBoxTotal}}
		measureData["data_box_usage"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.DataBoxUsage}}
		measureData["disk_load"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.DiskLoad}}
		measureData["gpu_temp"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.GpuTemp}}
		measureData["gpu_usage"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.GpuUsage}}
		measureData["mem_total"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.MemTotal}}
		measureData["mem_usage"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: fcdata.SysInfo.MemUsage}}

		if fcdata.SysInfo.GpuHz != nil {
			measureData["gpu_hz"] = &zzzV1.Value{Kind: &zzzV1.Value_NumberValue{NumberValue: *fcdata.SysInfo.GpuHz}}
		}

	case *zzzV1.CollectData_AlarmSupport:
		measureData["support_type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.AlarmSupport.SupportType}}

	case *zzzV1.CollectData_ChassisState:
		measureData["mode"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ChassisState.Mode}}
		measureData["gear"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ChassisState.Gear}}

	case *zzzV1.CollectData_ChassisError:
		measureData["level"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ChassisError.Level}}
		if fcdata.ChassisError.ErrCode != nil {
			measureData["err_code"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: *fcdata.ChassisError.ErrCode}}
		}

	case *zzzV1.CollectData_EmergencyBrake:
		measureData["flag"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.EmergencyBrake.Flag}}

	case *zzzV1.CollectData_CurrentVersion:
		measureData["gr_auto"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: fcdata.CurrentVersion.GrAuto}}
		measureData["gr_ui"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: fcdata.CurrentVersion.GrUi}}
		measureData["gr_resource"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: fcdata.CurrentVersion.GrResource}}
		if fcdata.CurrentVersion.GrDlModel != nil {
			measureData["gr_dl_model"] = &zzzV1.Value{Kind: &zzzV1.Value_StringValue{StringValue: *fcdata.CurrentVersion.GrDlModel}}
		}

	case *zzzV1.CollectData_ResourceProgress:
		measureData["type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ResourceProgress.Type}}
		measureData["progress"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.ResourceProgress.Progress}}
		if fcdata.ResourceProgress.Uuid != nil {
			measureData["uuid"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: *fcdata.ResourceProgress.Uuid}}
		}
		if fcdata.ResourceProgress.Kind != nil {
			measureData["kind"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: *fcdata.ResourceProgress.Kind}}
		}

	case *zzzV1.CollectData_SolType:
		measureData["sol_state"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.SolType.SolState}}
		measureData["sol_type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.SolType.SolType}}

	case *zzzV1.CollectData_GuardianStatus:
		measureData["enable_fence"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.GuardianStatus.EnableFence}}
		measureData["enable_guardian"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.GuardianStatus.EnableGuardian}}

	case *zzzV1.CollectData_VoiceAnnouncements:
		measureData["voice_broadcast_type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.VoiceAnnouncements.VoiceBroadcastType}}

	case *zzzV1.CollectData_PinCarDetect:
		measureData["carin_res"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.PinCarDetect.CarinRes}}

	case *zzzV1.CollectData_LocatedType:
		measureData["located_type"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.LocatedType.LocatedType}}

	case *zzzV1.CollectData_AutoPhase:
		measureData["phase"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.AutoPhase.Phase}}

	case *zzzV1.CollectData_VehicleState:
		measureData["vehicle_state"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.VehicleState.VehicleState}}

	case *zzzV1.CollectData_PowerOn:
		measureData["now_ontime"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.PowerOn.NowOntime}}
		measureData["last_uptime"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: fcdata.PowerOn.LastUptime}}
		if fcdata.PowerOn.LastOntime != nil {
			measureData["last_ontime"] = &zzzV1.Value{Kind: &zzzV1.Value_IntValue{IntValue: *fcdata.PowerOn.LastOntime}}
		}

	// case *zzzV1.CollectData_AlarmReport:
	// case *zzzV1.CollectData_NearbyPoi:
	// case *zzzV1.CollectData_UocState:
	default:
		return nil, fmt.Errorf("unsupport mearsure %s", cdata.Name)
	}

	return measureData, nil
}

// CarPowerEstimate
func (s *CarMeasureService) CarPowerEstimate(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.CarPowerEstimateReply, error) {
	_, data, err := s.metricBatData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.MetricBatData error: %w", err)
	}

	return &carmeasureV1.CarPowerEstimateReply{
		RemainingPower:            float32(data.Soc),
		OnePercentDuration:        durationpb.New(10 * time.Minute),
		OnePercentParkingDuration: durationpb.New(30*time.Minute + 34*time.Second),
		OnePercentMovingDuration:  durationpb.New(6*time.Minute + 47*time.Second),
		OnePercentMovingMileage:   1000,
		RemainingDuration:         durationpb.New(time.Duration(data.Soc) * 10 * time.Minute),
		RemainingMileage:          float32(data.Soc * 1000),
	}, nil
}

// MetricModuleStatus
func (s *CarMeasureService) MetricModuleStatus(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricModuleStatusReply, error) {
	common, data, err := s.metricModuleStatus(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricModuleStatus error: %w", err)
	}

	return &carmeasureV1.MetricModuleStatusReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricModuleStatus(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_ModuleStatus, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_ModuleStatus.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_ModuleStatus)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_PowerOn type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.ModuleStatus, nil
}

// MetricBatData
func (s *CarMeasureService) MetricBatData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricBatDataReply, error) {
	common, data, err := s.metricBatData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricBatData error: %w", err)
	}

	return &carmeasureV1.MetricBatDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricBatData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_BatData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_BatData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_BatData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_PowerOn type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.BatData, nil
}

// MetricChassisData
func (s *CarMeasureService) MetricChassisData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricChassisDataReply, error) {
	common, data, err := s.metricChassisData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricChassisData error: %w", err)
	}

	return &carmeasureV1.MetricChassisDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricChassisData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_ChassisData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_ChassisData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_ChassisData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_ChassisData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.ChassisData, nil
}

// MetricGpsData
func (s *CarMeasureService) MetricGpsData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricGpsDataReply, error) {
	common, data, err := s.metricGpsData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricGpsData error: %w", err)
	}

	return &carmeasureV1.MetricGpsDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricGpsData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_GpsData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_GpsData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_GpsData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_GpsData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.GpsData, nil
}

// MetricGpsStatus
func (s *CarMeasureService) MetricGpsStatus(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricGpsStatusReply, error) {
	common, data, err := s.metricGpsStatus(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricGpsStatus error: %w", err)
	}

	return &carmeasureV1.MetricGpsStatusReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricGpsStatus(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_GpsStatus, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_GpsStatus.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_GpsStatus)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_GpsStatus type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.GpsStatus, nil
}

// MetricGuardianData
func (s *CarMeasureService) MetricGuardianData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricGuardianDataReply, error) {
	common, data, err := s.metricGuardianData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricGuardianData error: %w", err)
	}

	return &carmeasureV1.MetricGuardianDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricGuardianData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_GuardianData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_GuardianData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_GuardianData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_GuardianData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.GuardianData, nil
}

// MetricFenceData
func (s *CarMeasureService) MetricFenceData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricFenceDataReply, error) {
	common, data, err := s.metricFenceData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricFenceData error: %w", err)
	}

	return &carmeasureV1.MetricFenceDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricFenceData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_FenceData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_FenceData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_FenceData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_FenceData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.FenceData, nil
}

// MetricFenceId
func (s *CarMeasureService) MetricFenceId(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricFenceIdReply, error) {
	common, data, err := s.metricFenceId(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricFenceId error: %w", err)
	}

	return &carmeasureV1.MetricFenceIdReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricFenceId(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_FenceId, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_FenceId.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_FenceId)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_FenceId type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.FenceId, nil
}

// MetricUltrasonicData
func (s *CarMeasureService) MetricUltrasonicData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricUltrasonicDataReply, error) {
	common, data, err := s.metricUltrasonicData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricUltrasonicData error: %w", err)
	}

	return &carmeasureV1.MetricUltrasonicDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricUltrasonicData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_UltrasonicData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_UltrasonicData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_UltrasonicData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_UltrasonicData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.UltrasonicData, nil
}

// MetricLocalizationData
func (s *CarMeasureService) MetricLocalizationData(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricLocalizationDataReply, error) {
	common, data, err := s.metricLocalizationData(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricLocalizationData error: %w", err)
	}

	return &carmeasureV1.MetricLocalizationDataReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricLocalizationData(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_LocalizationData, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_LocalizationData.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_LocalizationData)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_LocalizationData type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.LocalizationData, nil
}

// MetricPerceptionObstacles
func (s *CarMeasureService) MetricPerceptionObstacles(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricPerceptionObstaclesReply, error) {
	common, data, err := s.metricPerceptionObstacles(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricPerceptionObstacles error: %w", err)
	}

	return &carmeasureV1.MetricPerceptionObstaclesReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricPerceptionObstacles(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_PerceptionObstacles, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_PerceptionObstacles.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_PerceptionObstacles)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_PerceptionObstacles type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.PerceptionObstacles, nil
}

// MetricSysInfo
func (s *CarMeasureService) MetricSysInfo(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.MetricSysInfoReply, error) {
	common, data, err := s.metricSysInfo(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.metricSysInfo error: %w", err)
	}

	return &carmeasureV1.MetricSysInfoReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) metricSysInfo(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Metric_SysInfo, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Metric_SysInfo.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_SysInfo)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_SysInfo type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.SysInfo, nil
}

// EventAlarmReport
func (s *CarMeasureService) EventAlarmReport(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventAlarmReportReply, error) {
	common, data, err := s.eventAlarmReport(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventAlarmReport error: %w", err)
	}

	return &carmeasureV1.EventAlarmReportReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventAlarmReport(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_AlarmReport, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_AlarmReport.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_AlarmReport)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_AlarmReport type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.AlarmReport, nil
}

// EventAlarmSupport
func (s *CarMeasureService) EventAlarmSupport(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventAlarmSupportReply, error) {
	common, data, err := s.eventAlarmSupport(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventAlarmSupport error: %w", err)
	}

	return &carmeasureV1.EventAlarmSupportReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventAlarmSupport(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_AlarmSupport, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_AlarmSupport.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_AlarmSupport)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_AlarmSupport type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.AlarmSupport, nil
}

// EventChassisState
func (s *CarMeasureService) EventChassisState(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventChassisStateReply, error) {
	common, data, err := s.eventChassisState(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventChassisState error: %w", err)
	}

	return &carmeasureV1.EventChassisStateReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventChassisState(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_ChassisState, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_ChassisState.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_ChassisState)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_ChassisState type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.ChassisState, nil
}

// EventChassisError
func (s *CarMeasureService) EventChassisError(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventChassisErrorReply, error) {
	common, data, err := s.eventChassisError(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventChassisError error: %w", err)
	}

	return &carmeasureV1.EventChassisErrorReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventChassisError(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_ChassisError, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_ChassisError.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_ChassisError)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_ChassisError type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.ChassisError, nil
}

// EventEmergencyBrake
func (s *CarMeasureService) EventEmergencyBrake(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventEmergencyBrakeReply, error) {
	common, data, err := s.eventEmergencyBrake(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventEmergencyBrake error: %w", err)
	}

	return &carmeasureV1.EventEmergencyBrakeReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventEmergencyBrake(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_EmergencyBrake, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_EmergencyBrake.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_EmergencyBrake)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_EmergencyBrake type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.EmergencyBrake, nil
}

// EventCurrentVersion
func (s *CarMeasureService) EventCurrentVersion(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventCurrentVersionReply, error) {
	common, data, err := s.eventCurrentVersion(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventCurrentVersion error: %w", err)
	}

	return &carmeasureV1.EventCurrentVersionReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventCurrentVersion(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_CurrentVersion, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_CurrentVersion.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_CurrentVersion)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_CurrentVersion type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.CurrentVersion, nil
}

// EventResourceProgress
func (s *CarMeasureService) EventResourceProgress(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventResourceProgressReply, error) {
	common, data, err := s.eventResourceProgress(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventResourceProgress error: %w", err)
	}

	return &carmeasureV1.EventResourceProgressReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventResourceProgress(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_ResourceProgress, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_ResourceProgress.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_ResourceProgress)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_ResourceProgress type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.ResourceProgress, nil
}

// EventSolType
func (s *CarMeasureService) EventSolType(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventSolTypeReply, error) {
	common, data, err := s.eventSolType(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventSolType error: %w", err)
	}

	return &carmeasureV1.EventSolTypeReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventSolType(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_SolType, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_SolType.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_SolType)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_SolType type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.SolType, nil
}

// EventGuardianStatus
func (s *CarMeasureService) EventGuardianStatus(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventGuardianStatusReply, error) {
	common, data, err := s.eventGuardianStatus(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventGuardianStatus error: %w", err)
	}

	return &carmeasureV1.EventGuardianStatusReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventGuardianStatus(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_GuardianStatus, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_GuardianStatus.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_GuardianStatus)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_GuardianStatus type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.GuardianStatus, nil
}

// EventVoiceAnnouncements
func (s *CarMeasureService) EventVoiceAnnouncements(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventVoiceAnnouncementsReply, error) {
	common, data, err := s.eventVoiceAnnouncements(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventVoiceAnnouncements error: %w", err)
	}

	return &carmeasureV1.EventVoiceAnnouncementsReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventVoiceAnnouncements(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_VoiceAnnouncements, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_VoiceAnnouncements.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_VoiceAnnouncements)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_VoiceAnnouncements type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.VoiceAnnouncements, nil
}

// EventPInCarDetect
func (s *CarMeasureService) EventPInCarDetect(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventPInCarDetectReply, error) {
	common, data, err := s.eventPInCarDetect(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventPInCarDetect error: %w", err)
	}

	return &carmeasureV1.EventPInCarDetectReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventPInCarDetect(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_PInCarDetect, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_PInCarDetect.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_PinCarDetect)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_PinCarDetect type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.PinCarDetect, nil
}

// EventLocatedType
func (s *CarMeasureService) EventLocatedType(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventLocatedTypeReply, error) {
	common, data, err := s.eventLocatedType(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventLocatedType error: %w", err)
	}

	return &carmeasureV1.EventLocatedTypeReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventLocatedType(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_LocatedType, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_LocatedType.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_LocatedType)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_LocatedType type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.LocatedType, nil
}

// EventAutoPhase
func (s *CarMeasureService) EventAutoPhase(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventAutoPhaseReply, error) {
	common, data, err := s.eventAutoPhase(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventAutoPhase error: %w", err)
	}

	return &carmeasureV1.EventAutoPhaseReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventAutoPhase(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_AutoPhase, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_AutoPhase.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_AutoPhase)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_AutoPhase type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.AutoPhase, nil
}

// EventVehicleState
func (s *CarMeasureService) EventVehicleState(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventVehicleStateReply, error) {
	common, data, err := s.eventVehicleState(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventVehicleState error: %w", err)
	}

	return &carmeasureV1.EventVehicleStateReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventVehicleState(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_VehicleState, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_VehicleState.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_VehicleState)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_VehicleState type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.VehicleState, nil
}

// EventPowerOn
func (s *CarMeasureService) EventPowerOn(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventPowerOnReply, error) {
	common, data, err := s.eventPowerOn(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventPowerOn error: %w", err)
	}

	return &carmeasureV1.EventPowerOnReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventPowerOn(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_PowerOn, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_PowerOn.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_PowerOn)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_PowerOn type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.PowerOn, nil
}

// EventNearbyPOI
func (s *CarMeasureService) EventNearbyPOI(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventNearbyPOIReply, error) {
	common, data, err := s.eventNearbyPOI(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventUOCState error: %w", err)
	}

	return &carmeasureV1.EventNearbyPOIReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventNearbyPOI(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_NearbyPOI, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_NearbyPOI.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_NearbyPoi)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_NearbyPoi type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.NearbyPoi, nil
}

// EventUOCState
func (s *CarMeasureService) EventUOCState(ctx context.Context, req *carmeasureV1.Device) (*carmeasureV1.EventUOCStateReply, error) {
	common, data, err := s.eventUOCState(ctx, req)
	if err != nil {
		return nil, s.toSvcErrf("s.eventUOCState error: %w", err)
	}

	return &carmeasureV1.EventUOCStateReply{
		Common: common,
		Data:   data,
	}, nil
}

func (s *CarMeasureService) eventUOCState(ctx context.Context, req *carmeasureV1.Device) (*zzzV1.CollectData_Common, *zzzV1.CollectData_Event_UOCState, error) {
	cdata, err := s.biz.GetMeasure(ctx, req.DeviceId, zzzV1.CollectDataName_Event_UOCState.String())
	if err != nil {
		return nil, nil, fmt.Errorf("biz.GetMeasure error: %w", err)
	}
	data, ok := cdata.Data.(*zzzV1.CollectData_UocState)
	if !ok {
		return nil, nil, fmt.Errorf("CollectData_UOCState type assert error")
	}

	return &zzzV1.CollectData_Common{
		Name:       cdata.Name,
		ModuleName: cdata.ModuleName,
		Uuid:       cdata.Uuid,
	}, data.UocState, nil
}

func (s *CarMeasureService) toSvcErrf(format string, a ...any) error {
	return s.toSvcErr(fmt.Errorf(format, a...))
}

func (s *CarMeasureService) toSvcErr(err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
