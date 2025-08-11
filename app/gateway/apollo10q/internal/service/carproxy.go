package service

import (
	"context"
	"crypto/sha1"
	"fmt"
	"grmicro/app/gateway/apollo10q/internal/biz"
	"time"

	"grmicro/pkg/data/database/fieldstate"

	pd "grmicro/pkg/pb/parkdata/v3"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carproxyV1 "grmicro/pkg/pb/micro/carproxy/v1"

	errc "grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/snow"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

type CarProxyService struct {
	carproxyV1.UnimplementedCarProxyServer

	log *log.Helper

	pdSvc *ParkDataService
	biz   *biz.CarProxyBiz
}

func NewCarProxyService(biz *biz.CarProxyBiz, pdSvc *ParkDataService, logger log.Logger) *CarProxyService {
	return &CarProxyService{
		biz:   biz,
		pdSvc: pdSvc,
		log:   log.NewHelper(logger),
	}
}

func (s *CarProxyService) UserSOSLockCar(ctx context.Context, req *zzzV1.UserSOSLockCarRequest) (*zzzV1.UserSOSLockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Lock),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}

	return &zzzV1.UserSOSLockCarReply{}, nil
}

func (s *CarProxyService) UserLockCar(ctx context.Context, req *zzzV1.UserLockCarRequest) (*zzzV1.UserLockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Lock),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.UserLockCarReply{}, nil
}

func (s *CarProxyService) UserUnlockCar(ctx context.Context, req *zzzV1.UserUnlockCarRequest) (*zzzV1.UserUnlockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Manual),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.UserUnlockCarReply{}, nil
}

func (s *CarProxyService) UserReturnCar(ctx context.Context, req *zzzV1.UserReturnCarRequest) (*zzzV1.UserReturnCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_RETURN_CAR_CHECK.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"Distance": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: 10,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.UserReturnCarReply{}, nil
}

func (s *CarProxyService) UserAutoDriving(ctx context.Context, req *zzzV1.UserAutoDrivingRequest) (*zzzV1.UserAutoDrivingReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Auto),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.UserAutoDrivingReply{}, nil
}

func (s *CarProxyService) UserManualDriving(ctx context.Context, req *zzzV1.UserManualDrivingRequest) (*zzzV1.UserManualDrivingReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Manual),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.UserManualDrivingReply{}, nil
}

func (s *CarProxyService) DevopsEnterMaintainMode(ctx context.Context, req *zzzV1.DevopsEnterMaintainModeRequest) (*zzzV1.DevopsEnterMaintainModeReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Maintain_Lock),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsEnterMaintainModeReply{}, nil
}

func (s *CarProxyService) DevopsExitMaintainMode(ctx context.Context, req *zzzV1.DevopsExitMaintainModeRequest) (*zzzV1.DevopsExitMaintainModeReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Operation_Lock),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsExitMaintainModeReply{}, nil
}

func (s *CarProxyService) DevopsUnlockCar(ctx context.Context, req *zzzV1.DevopsUnlockCarRequest) (*zzzV1.DevopsUnlockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Maintain_Manual),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsUnlockCarReply{}, nil
}

func (s *CarProxyService) DevopsLockCar(ctx context.Context, req *zzzV1.DevopsLockCarRequest) (*zzzV1.DevopsLockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Maintain_Lock),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsLockCarReply{}, nil
}

func (s *CarProxyService) DevopsReturnCar(ctx context.Context, req *zzzV1.DevopsReturnCarRequest) (*zzzV1.DevopsReturnCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_RETURN_CAR_CHECK.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"Distance": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: 0,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsReturnCarReply{}, nil
}

func (s *CarProxyService) DevopsAutoDriving(ctx context.Context, req *zzzV1.DevopsAutoDrivingRequest) (*zzzV1.DevopsAutoDrivingReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Maintain_Auto),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsAutoDrivingReply{}, nil
}

func (s *CarProxyService) DevopsManualDriving(ctx context.Context, req *zzzV1.DevopsManualDrivingRequest) (*zzzV1.DevopsManualDrivingReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(fieldstate.DrivingState_Maintain_Manual),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsManualDrivingReply{}, nil
}

func (s *CarProxyService) DevopsStartCameraStream(ctx context.Context, req *zzzV1.DevopsStartCameraStreamRequest) (*zzzV1.DevopsStartCameraStreamReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	bs, err := proto.Marshal(&pd.CameraControlRequest{
		DeviceId:  &req.CameraId,
		Operation: pd.CameraControlOperation_OPERATION_START_STREAM.Enum(),
		Parameter: &pd.CameraControlRequest_StreamArg{
			StreamArg: &pd.PushStreamRequest{
				PushUrl:    &req.PushUrl,
				Codec:      (pd.VideoCodec)(req.Codec).Enum(),
				Resolution: (pd.Resolution)(req.Resolution).Enum(),
				Fps:        util.ToPtr(int32(req.Fps)),
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_CAMERA_CONTROL_REQUEST.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"CameraControlRequest": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsStartCameraStreamReply{}, nil
}

func (s *CarProxyService) DevopsStopCameraStream(ctx context.Context, req *zzzV1.DevopsStopCameraStreamRequest) (*zzzV1.DevopsStopCameraStreamReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	bs, err := proto.Marshal(&pd.CameraControlRequest{
		DeviceId:  &req.CameraId,
		Operation: pd.CameraControlOperation_OPERATION_STOP_STREAM.Enum(),
		Parameter: &pd.CameraControlRequest_StreamId{
			StreamId: req.CameraId,
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_CAMERA_CONTROL_REQUEST.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"CameraControlRequest": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DevopsStopCameraStreamReply{}, nil
}

func (s *CarProxyService) AdminReturnCar(ctx context.Context, req *zzzV1.AdminReturnCarRequest) (*zzzV1.AdminReturnCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_RETURN_CAR_CHECK.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"Distance": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: 0,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.AdminReturnCarReply{}, nil
}

func (s *CarProxyService) AdminUpdateMapVersion(ctx context.Context, req *zzzV1.AdminUpdateMapVersionRequest) (*zzzV1.AdminUpdateMapVersionReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	var parkmap zzzV1.MapManifest
	if err := proto.Unmarshal(req.Data.MapManifest, &parkmap); err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Unmarshal error: %w", err)
	}

	mapManifest, err := convert.ToMapManifest(&parkmap)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "convert.ToMapManifest error: %w", err)
	}
	bs, err := proto.Marshal(mapManifest)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_UPDATE_MAP_VERSION.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"MapManifest": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.AdminUpdateMapVersionReply{}, nil
}

func (s *CarProxyService) AdminUpdateStaticConfigs(ctx context.Context, req *zzzV1.AdminUpdateStaticConfigsRequest) (*zzzV1.AdminUpdateStaticConfigsReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_UPDATE_STATIC_CONFIG.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"StaticConfig": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: req.Data.ConfigBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.AdminUpdateStaticConfigsReply{}, nil
}

func (s *CarProxyService) AdminQueryLogBagFiles(ctx context.Context, req *zzzV1.AdminQueryLogBagFilesRequest) (*zzzV1.AdminQueryLogBagFilesReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	dataBs, err := proto.Marshal(convert.ToQueryLogBagFilesReq(req.Data))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	reply, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_QUERY_LOG_BAG_FILES.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"QueryLogBagFilesReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}

	res, exists := reply.Args["QueryLogBagFilesRes"]
	if !exists {
		return nil, s.toSvcErrf(ctx, "no QueryLogBagFilesRes in reply")
	}

	var resPb pd.QueryLogBagFilesRes
	err = proto.Unmarshal(res.GetBytesValue(), &resPb)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Unmarshal error: %w", err)
	}

	return &zzzV1.AdminQueryLogBagFilesReply{
		Data: convert.FromQueryLogBagFilesRes(&resPb),
	}, nil
}

func (s *CarProxyService) AdminPackUploadFiles(ctx context.Context, req *zzzV1.AdminUploadLogBagFilesRequest) (*zzzV1.AdminUploadLogBagFilesReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	dataBs, err := proto.Marshal(convert.ToUploadLogBagFilesReq(req.Data))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	reply, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_PACK_UPLOAD_FILES.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"UploadLogBagFilesReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}

	res, exists := reply.Args["UploadLogBagFilesRes"]
	if !exists {
		return nil, s.toSvcErrf(ctx, "no UploadLogBagFilesRes in reply")
	}

	var resPb pd.UploadLogBagFilesRes
	err = proto.Unmarshal(res.GetBytesValue(), &resPb)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Unmarshal error: %w", err)
	}

	return &zzzV1.AdminUploadLogBagFilesReply{
		Data: convert.FromUploadLogBagFilesRes(&resPb),
	}, nil
}

// 管理后台远程登录
func (s *CarProxyService) AdminRemoteOperationLogin(ctx context.Context, req *zzzV1.AdminRemoteOperationLoginRequest) (*zzzV1.AdminRemoteOperationLoginReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	dataBs, err := proto.Marshal(convert.ToRemoteOperationLoginReq(req.Data))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_REMOTE_OPERATION_LOGIN.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"RemoteOperationLoginReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.AdminRemoteOperationLoginReply{}, nil
}

// 管理后台远程退出
func (s *CarProxyService) AdminRemoteOperationLogout(ctx context.Context, req *zzzV1.AdminRemoteOperationLogoutRequest) (*zzzV1.AdminRemoteOperationLogoutReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	dataBs, err := proto.Marshal(convert.ToRemoteOperationLogoutReq(req.Data))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_REMOTE_OPERATION_LOGOUT.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"RemoteOperationLogoutReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.AdminRemoteOperationLogoutReply{}, nil
}

// 管理后台部署OTA版本
func (s *CarProxyService) AdminDeployOtaVersion(ctx context.Context, req *zzzV1.AdminDeployOtaVersionRequest) (*zzzV1.AdminDeployOtaVersionReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	otaReq, err := convert.ToOTARequest(req.Data)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "convert.ToOTARequest error: %w", err)
	}

	dataBs, err := proto.Marshal(otaReq)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	reply, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_OTA.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"OTARequest": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}

	rrreply, exists := reply.Args["OTAResponse"]
	if !exists {
		return nil, s.toSvcErrf(ctx, "args OTAResponse field missing")
	}

	var res pd.OTAResponse
	err = proto.Unmarshal(rrreply.GetBytesValue(), &res)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Unmarshal error: %w", err)
	}

	return &zzzV1.AdminDeployOtaVersionReply{
		OtaStatus: convert.FromOTAResponse(res.Status),
	}, nil
}

func (s *CarProxyService) AdminUpdateFlightRoutes(ctx context.Context, req *zzzV1.AdminUpdateFlightRoutesRequest) (*zzzV1.AdminUpdateFlightRoutesReply, error) {
	err := s.pdSvc.SendFlightRoutes(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "pdSvc.SendFlightRoutes error: %w", err)
	}

	return &zzzV1.AdminUpdateFlightRoutesReply{}, nil
}

func (s *CarProxyService) TaskSystemReturnCar(ctx context.Context, req *zzzV1.TaskSystemReturnCarRequest) (*zzzV1.TaskSystemReturnCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_RETURN_CAR_CHECK.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"Distance": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: 0,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.TaskSystemReturnCarReply{}, nil
}

func (s *CarProxyService) TaskSystemUpdateFlightSeat(ctx context.Context, req *zzzV1.TaskSystemUpdateFlightSeatRequest) (*zzzV1.TaskSystemUpdateFlightSeatReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	bs, err := proto.Marshal(&pd.UpdateFlightSeatReq{
		StopId:       util.ToPtr(req.StopId),
		SaledSeatNum: util.ToPtr(req.SaledSeatNum),
		GetOnNum:     util.ToPtr(req.GetOnNum),
		GetOffNum:    util.ToPtr(req.GetOffNum),
		SeatTable:    req.SeatTable,
		TotalSeatNum: util.ToPtr(req.TotalSeatNum),
		RowSeatNum:   util.ToPtr(req.RowSeatNum),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_UPDATE_FLIGHT_SEAT.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"UpdateFlightSeatReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.TaskSystemUpdateFlightSeatReply{}, nil
}

func (s *CarProxyService) DispatchPlanPath(ctx context.Context, req *zzzV1.DispatchPlanPathRequest) (*zzzV1.DispatchPlanPathReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	routingType := pd.RoutingReq_DISPATCH.Enum()
	if req.Data.IsAroundObstacles {
		routingType = pd.RoutingReq_PLANNING.Enum()
	}

	dataBs, err := proto.Marshal(&pd.RoutingReq{
		Type: routingType,
		StartPoint: &pd.RoutingReq_Point{
			Lon: util.ToPtr(req.Data.Start.LonWgs84),
			Lat: util.ToPtr(req.Data.Start.LatWgs84),
		},
		EndPoint: &pd.RoutingReq_Point{
			Lon: util.ToPtr(req.Data.End.LonWgs84),
			Lat: util.ToPtr(req.Data.End.LatWgs84),
		},
		DeviceId:   util.ToPtr(req.DeviceId),
		MapVersion: util.ToPtr(req.Data.MapVersion),
		Heading:    util.ToPtr(req.Data.Heading),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	reply, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_ROUTING_REQ.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"RoutingReq": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}

	rrreply, exists := reply.Args["RoutingPathReply"]
	if !exists {
		return nil, s.toSvcErrf(ctx, "args RoutingPathReply field missing")
	}

	var rpath pd.RoutingPath
	err = proto.Unmarshal(rrreply.GetBytesValue(), &rpath)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Unmarshal error: %w", err)
	}

	rp, err := convert.FromRoutingPath(&rpath)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "convert.FromRoutingPath error: %w", err)
	}

	return &zzzV1.DispatchPlanPathReply{
		RoutingPath: rp,
	}, nil
}

func (s *CarProxyService) DispatchStart(ctx context.Context, req *zzzV1.DispatchStartRequest) (*zzzV1.DispatchStartReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	// dispatch 默认不绕障
	vehicleAction := pd.RoutingReq_DISPATCH
	if req.Data.IsAroundObstacles {
		vehicleAction = pd.RoutingReq_PLANNING
	}

	hdmapPath, err := convert.ToHdmapPath(req.Data.HdmapPath)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "convert.ToHdmapPath error: %w", err)
	}
	dataBs, err := proto.Marshal(&pd.CarDispatch{
		Type:          pd.CarDispatch_START.Enum(),
		Path:          hdmapPath,
		VehicleAction: vehicleAction.Enum(),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_CAR_DISPATCH.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"CarDispatch": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DispatchStartReply{}, nil
}

func (s *CarProxyService) DispatchRestart(ctx context.Context, req *zzzV1.DispatchRestartRequest) (*zzzV1.DispatchRestartReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	// dispatch 默认不绕障
	vehicleAction := pd.RoutingReq_DISPATCH
	if req.Data.IsAroundObstacles {
		vehicleAction = pd.RoutingReq_PLANNING
	}

	// 下发车端指令
	dataBs, err := proto.Marshal(&pd.CarDispatch{
		Type:          pd.CarDispatch_RESTART.Enum(),
		VehicleAction: vehicleAction.Enum(),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	_, err = s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_CAR_DISPATCH.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"CarDispatch": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: dataBs,
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DispatchRestartReply{}, nil
}

func (s *CarProxyService) DispatchLockCar(ctx context.Context, req *zzzV1.DispatchLockCarRequest) (*zzzV1.DispatchLockCarReply, error) {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "not found operator")
	}

	toDrivingState := fieldstate.DrivingState_Operation_Lock
	if req.Data.IsMaintain {
		toDrivingState = fieldstate.DrivingState_Maintain_Lock
	}

	_, err := s.cmdSendToCar(ctx, req.DeviceId, &pd.EventMsg{
		Cmd:    pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Enum(),
		Header: s.fromHeader(operator.Origin, req.DeviceId),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"DrivingState": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(toDrivingState),
				},
			},
		},
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "s.cmdSendToCar error: %w", err)
	}
	return &zzzV1.DispatchLockCarReply{}, nil
}

func (s *CarProxyService) CommonCheckOnline(ctx context.Context, req *zzzV1.CommonCheckOnlineRequest) (*zzzV1.CommonCheckOnlineReply, error) {
	return &zzzV1.CommonCheckOnlineReply{
		IsOnline: s.pdSvc.IsOnline(req.DeviceId),
	}, nil
}

func (s *CarProxyService) cmdSendToCar(ctx context.Context, deviceID string, emsg *pd.EventMsg) (*pd.EventMsg, error) {
	isConn := s.pdSvc.IsOnline(deviceID)
	if !isConn {
		return nil, errc.ErrCarOffline
	}

	ctxmd := metadata.NewIncomingContext(ctx, metadata.Pairs("device_id", deviceID))
	reply, err := s.pdSvc.SendCmd(ctxmd, emsg)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CmdSendToCar error: %w", err)

	} else if reply.Header == nil || reply.Header.Status == nil {
		return nil, s.toSvcErrf(ctx, "reply header or status is nil")

	} else if reply.Header.Status.GetErrorCode() != pd.ErrCode_OK {
		status := reply.Header.Status
		var msg string
		if detail := status.GetDetail(); detail != "" {
			msg = fmt.Sprintf("%s %s", status.GetMsg(), status.GetDetail())
		} else {
			msg = status.GetMsg()
		}
		return nil, errc.NewError(errc.NewCode(int(*status.ErrorCode)), msg)
	}

	return reply, nil
}

func (s *CarProxyService) fromHeader(origin zzzV1.Operator_Origin, deviceID string) *pd.Header {
	var fromSystem pd.Header_SysName
	switch origin {
	// 任务系统
	case zzzV1.Operator_ORIGIN_TASK_SYSTEM:
		fromSystem = pd.Header_SERVER
	// 调度中心
	case zzzV1.Operator_ORIGIN_DISPATCH_SYSTEM:
		fromSystem = pd.Header_DISPATCH_CENTER
	// 管理后台
	case zzzV1.Operator_ORIGIN_ADMIN:
		fromSystem = pd.Header_ADMIN
	// 用户小程序
	case zzzV1.Operator_ORIGIN_USER_APPLET:
		fromSystem = pd.Header_USER
	// 用户APP
	case zzzV1.Operator_ORIGIN_USER_APP:
		fromSystem = pd.Header_USER_APP
	// 运维小程序
	case zzzV1.Operator_ORIGIN_DEVOPS_APPLET:
		fromSystem = pd.Header_DEVOPS
	// CarUI
	case zzzV1.Operator_ORIGIN_CARUI:
		fromSystem = pd.Header_CARUI
	// 车端
	case zzzV1.Operator_ORIGIN_VEHICLE:
		fromSystem = pd.Header_VEHICLE
	default:
		panic("unknown origin")
	}
	return &pd.Header{
		TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
		FromSystem:   []pd.Header_SysName{fromSystem},
		ToSystem:     pd.Header_SERVER.Enum(),
		TraceId:      util.ToPtr(fmt.Sprintf("%x", sha1.Sum([]byte(fromSystem.String()+deviceID+time.Now().String())))),
		Uuid:         util.ToPtr(uint64(snow.SnowId())),
	}
}

func (s *CarProxyService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return errc.ToGrpcServiceError(fmt.Errorf(format, a...))
}
