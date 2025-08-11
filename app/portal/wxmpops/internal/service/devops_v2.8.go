package service

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/helpc"
	"grmicro/pkg/libs/util"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	devopsV1 "grmicro/pkg/pb/portal/wxmpops/v1"
)

func (s *DevopsService) GetCarCameras(ctx context.Context, req *devopsV1.GetCarCamerasRequest) (*devopsV1.GetCarCamerasReply, error) {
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
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	model, err := s.biz.GetCarModel(ctx, car.ModelID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarModel error: %w", err))
	}

	if model.VehicleDescFileID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("model vehicle desc not config"))
	}

	reply, err := s.grpcc.FileStorageGrpc().GetFileData(ctx, &filestorageV1.GetFileDataRequest{
		FileId: int32(model.VehicleDescFileID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("filestorage.GetFileData error: %w", err))
	}

	var vehicleDesc zzzV1.VehicleDescription
	if err = util.PrototextUnmarshal(reply.Data, &vehicleDesc); err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("util.PrototextUnmarshal vehicle desc error: %w", err))
	}

	var list []*devopsV1.GetCarCamerasReply_Camera
	if vehicleDesc.Platforms != nil {
		for _, camera := range vehicleDesc.Platforms.Cameras {
			list = append(list, &devopsV1.GetCarCamerasReply_Camera{
				Id:      int32(camera.GetId()),
				FrameId: camera.GetFrameId(),
				Name:    camera.GetName(),
			})
		}
	}

	return &devopsV1.GetCarCamerasReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *DevopsService) StartCameraStream(ctx context.Context, req *devopsV1.StartCameraStreamRequest) (*devopsV1.StartCameraStreamReply, error) {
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
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	if s.infraConf == nil || s.infraConf.StreamServer == nil || s.infraConf.StreamServer.Host == "" {
		return nil, s.toSvcErr(ctx, fmt.Errorf("stream server host config not found"))
	}

	pushStreamUrl := helpc.PushRtspStreamUrl(s.infraConf.StreamServer.Host, s.appConf.Env, car.DeviceID, int(req.CameraId))
	pullStreamUrl := helpc.PullHlsStreamUrl(s.infraConf.StreamServer.Host, s.appConf.Env, car.DeviceID, int(req.CameraId))

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsStartCameraStream(ctxg, &zzzV1.DevopsStartCameraStreamRequest{
		DeviceId:   car.DeviceID,
		CameraId:   uint32(req.CameraId),
		PushUrl:    pushStreamUrl,
		Codec:      zzzV1.VideoCodec_CODEC_H264,
		Resolution: zzzV1.Resolution_RES_480P,
		Fps:        10,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("CarControlGrpc.DevopsStartCameraStream error: %w", err))
	}

	return &devopsV1.StartCameraStreamReply{
		Code:      SuccessCode,
		Message:   SuccessOperate,
		StreamUrl: pullStreamUrl,
	}, nil
}

func (s *DevopsService) StopCameraStream(ctx context.Context, req *devopsV1.StopCameraStreamRequest) (*devopsV1.StopCameraStreamReply, error) {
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
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsStopCameraStream(ctxg, &zzzV1.DevopsStopCameraStreamRequest{
		DeviceId: car.DeviceID,
		CameraId: uint32(req.CameraId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("CarControlGrpc.DevopsStopCameraStream error: %w", err))
	}

	return &devopsV1.StopCameraStreamReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}
