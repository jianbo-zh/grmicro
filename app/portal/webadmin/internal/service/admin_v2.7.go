package service

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/util"

	carotaV1 "grmicro/pkg/pb/micro/carota/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"
)

// AddOtaBtree
func (s *AdminService) AddOtaBtree(ctx context.Context, req *v1.AddOtaBtreeRequest) (*v1.AddOtaBtreeReply, error) {
	if req.Name == "" {
		return nil, s.toSvcErrf(ctx, "param name is empty")

	} else if req.File == nil || req.File.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "param file error")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOTAGrpc().AddOtaBtree(ctxg, &carotaV1.AddOtaBtreeRequest{
		Name:   req.Name,
		Remark: req.Remark,
		FileId: req.File.Id,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.AddOtaBtree error: %w", err)
	}

	return &v1.AddOtaBtreeReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteOtaBtree
func (s *AdminService) DeleteOtaBtree(ctx context.Context, req *v1.DeleteOtaBtreeRequest) (*v1.DeleteOtaBtreeReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "param id is error")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOTAGrpc().DeleteOtaBtree(ctxg, &carotaV1.DeleteOtaBtreeRequest{
		Id: req.Id,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.DeleteOtaBtree error: %w", err)
	}
	return &v1.DeleteOtaBtreeReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListOtaBtree
func (s *AdminService) ListOtaBtree(ctx context.Context, req *v1.ListOtaBtreeRequest) (*v1.ListOtaBtreeReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	reply, err := s.grpcc.CarOTAGrpc().ListOtaBtree(ctxg, &carotaV1.ListOtaBtreeRequest{
		Name:     req.Name,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.DeleteOtaBtree error: %w", err)
	}

	var list []*v1.OtaBtree
	for _, val := range reply.Btrees {
		file, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &filestorageV1.GetFileRequest{
			FileId: val.FileId,
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.GetFile error: %w", err)
		}
		list = append(list, &v1.OtaBtree{
			Id:         val.Id,
			Name:       val.Name,
			Remark:     val.Remark,
			File:       &v1.File{Id: file.Id, Url: file.Url},
			CreateTime: util.FormatTime(util.ToTime(val.CreateTime), 0),
			UpdateTime: util.FormatTime(util.ToTime(val.UpdateTime), 0),
		})
	}

	return &v1.ListOtaBtreeReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     reply.PageNo,
		PageSize:   reply.PageSize,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

// AddOtaSoftVersion
func (s *AdminService) AddOtaSoftVersion(ctx context.Context, req *v1.AddOtaSoftVersionRequest) (*v1.AddOtaSoftVersionReply, error) {
	if req.Name == "" {
		return nil, s.toSvcErrf(ctx, "param name is empty")
	}
	if req.Version == "" {
		return nil, s.toSvcErrf(ctx, "param version is empty")
	}
	if req.OtaBtreeId <= 0 {
		return nil, s.toSvcErrf(ctx, "param otaBtreeId is empty")
	}

	if req.OtaSourceFile == nil || req.OtaSourceFile.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "param OtaSourceFile is empty")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOTAGrpc().AddOtaVersion(ctxg, &carotaV1.AddOtaVersionRequest{
		Name:            req.Name,
		Version:         req.Version,
		OtaBtreeId:      req.OtaBtreeId,
		CarModelId:      req.CarModelId,
		OtaSourceFileId: req.OtaSourceFile.Id,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.AddOtaVersion error: %w", err)
	}

	return &v1.AddOtaSoftVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// AddOtaDataVersion
func (s *AdminService) AddOtaDataVersion(ctx context.Context, req *v1.AddOtaDataVersionRequest) (*v1.AddOtaDataVersionReply, error) {
	if req.Name == "" {
		return nil, s.toSvcErrf(ctx, "param name is empty")
	}
	if req.Version == "" {
		return nil, s.toSvcErrf(ctx, "param version is empty")
	}
	if req.OtaBtreeId <= 0 {
		return nil, s.toSvcErrf(ctx, "param otaBtreeId is empty")
	}
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErrf(ctx, "param scenicAreaId is empty")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	// 生成地图清单文件
	file, err := s.biz.GenerateMapManifest(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GenerateMapManifest error: %w", err)
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err = s.grpcc.CarOTAGrpc().AddOtaVersion(ctxg, &carotaV1.AddOtaVersionRequest{
		Name:         req.Name,
		Version:      req.Version,
		OtaBtreeId:   req.OtaBtreeId,
		ScenicAreaId: req.ScenicAreaId,
		ParkManifest: file.FilePath + "#" + file.FileSha1,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.AddOtaVersion error: %w", err)
	}

	return &v1.AddOtaDataVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListOtaVersion
func (s *AdminService) ListOtaVersion(ctx context.Context, req *v1.ListOtaVersionRequest) (*v1.ListOtaVersionReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	reply, err := s.grpcc.CarOTAGrpc().ListOtaVersion(ctxg, &carotaV1.ListOtaVersionRequest{
		ScenicAreaId: req.ScenicAreaId,
		ModelId:      req.ModelId,
		Name:         req.Name,
		Version:      req.Version,
		PageNo:       req.PageNo,
		PageSize:     req.PageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.ListOtaVersion error: %w", err)
	}

	scenicAreaNameMap := make(map[int]string)
	modelNameMap := make(map[int]string)

	var list []*v1.OtaVersion
	for _, val := range reply.Data {
		var scenicAreaId, carModelId int32
		var scenicAreaName, carModelName string
		if val.ScenicAreaId != nil {
			scenicAreaId = *val.ScenicAreaId
			if _, exists := scenicAreaNameMap[int(scenicAreaId)]; !exists {
				scenicArea, err := s.biz.GetScenicArea(ctx, int(scenicAreaId))
				if err != nil {
					return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
				}
				scenicAreaNameMap[int(scenicAreaId)] = scenicArea.Name
			}
			scenicAreaName = scenicAreaNameMap[int(scenicAreaId)]
		}

		if val.CarModelId != nil {
			carModelId = *val.CarModelId
			if _, exists := modelNameMap[int(carModelId)]; !exists {
				carModel, err := s.biz.GetModel(ctx, int(carModelId))
				if err != nil {
					return nil, s.toSvcErrf(ctx, "biz.GetCarModel error: %w", err)
				}
				modelNameMap[int(carModelId)] = carModel.ModelName
			}
			carModelName = modelNameMap[int(carModelId)]
		}

		list = append(list, &v1.OtaVersion{
			Id:             val.Id,
			Name:           val.Name,
			Version:        val.Version,
			ScenicAreaId:   scenicAreaId,
			ScenicAreaName: scenicAreaName,
			CarModelId:     carModelId,
			CarModelName:   carModelName,
			State:          val.State,
			CreateTime:     util.FormatTime(util.ToTime(val.CreateTime), 0),
			UpdateTime:     util.FormatTime(util.ToTime(val.UpdateTime), 0),
		})
	}

	return &v1.ListOtaVersionReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     reply.PageNo,
		PageSize:   reply.PageSize,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

// DeleteOtaVersion
func (s *AdminService) DeleteOtaVersion(ctx context.Context, req *v1.DeleteOtaVersionRequest) (*v1.DeleteOtaVersionReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "param id is error")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOTAGrpc().DeleteOtaVersion(ctxg, &carotaV1.DeleteOtaVersionRequest{
		Id: req.Id,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.DeleteOtaVersion error: %w", err)
	}

	return &v1.DeleteOtaVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListOtaDeploy
func (s *AdminService) ListOtaDeploy(ctx context.Context, req *v1.ListOtaDeployRequest) (*v1.ListOtaDeployReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	reply, err := s.grpcc.CarOTAGrpc().ListOtaDeploy(ctxg, &carotaV1.ListOtaDeployRequest{
		OtaVersionId: req.OtaVersionId,
		PageNo:       req.PageNo,
		PageSize:     req.PageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.ListOtaDeploy error: %w", err)
	}

	var list []*v1.OtaDeploy
	for _, val := range reply.Data {
		list = append(list, &v1.OtaDeploy{
			Id:               val.Id,
			Uuid:             val.Uuid,
			CarId:            val.CarId,
			CarName:          val.CarName,
			DeviceId:         val.DeviceId,
			OtaVersionId:     val.OtaVersionId,
			OtaVersionName:   val.OtaVersionName,
			OtaVersionNumber: val.OtaVersionNumber,
			State:            val.State,
			Errmsg:           val.Errmsg,
			Progress:         val.Progress, // 结构需适配
			CreateTime:       util.FormatTime(util.ToTime(val.CreateTime), 0),
			UpdateTime:       util.FormatTime(util.ToTime(val.UpdateTime), 0),
		})
	}

	return &v1.ListOtaDeployReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     reply.PageNo,
		PageSize:   reply.PageSize,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

// GetCarOtaDeploy
func (s *AdminService) GetCarOtaDeploy(ctx context.Context, req *v1.GetCarOtaDeployRequest) (*v1.GetCarOtaDeployReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	deploy, err := s.grpcc.CarOTAGrpc().GetCarOtaDeploy(ctxg, &carotaV1.GetCarOtaDeployRequest{
		CarId:        req.CarId,
		OtaVersionId: req.OtaVersionId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.GetCarOtaDeploy error: %w", err)
	}
	return &v1.GetCarOtaDeployReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.OtaDeploy{
			Id:               deploy.Id,
			Uuid:             deploy.Uuid,
			CarId:            deploy.CarId,
			CarName:          deploy.CarName,
			DeviceId:         deploy.DeviceId,
			OtaVersionId:     deploy.OtaVersionId,
			OtaVersionName:   deploy.OtaVersionName,
			OtaVersionNumber: deploy.OtaVersionNumber,
			State:            deploy.State,
			Errmsg:           deploy.Errmsg,
			Progress:         deploy.Progress,
			CreateTime:       util.FormatTime(util.ToTime(deploy.CreateTime), 0),
			UpdateTime:       util.FormatTime(util.ToTime(deploy.UpdateTime), 0),
		},
	}, nil
}

// DeployOtaVersion
func (s *AdminService) DeployOtaVersion(ctx context.Context, req *v1.DeployOtaVersionRequest) (*v1.DeployOtaVersionReply, error) {
	if req.OtaVersionId <= 0 {
		return nil, s.toSvcErrf(ctx, "param ota_version_id is error")
	}
	if len(req.CarIds) == 0 {
		return nil, s.toSvcErrf(ctx, "param car_ids is empty")
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOTAGrpc().DeployOtaVersion(ctxg, &carotaV1.DeployOtaVersionRequest{
		OtaVersionId: req.OtaVersionId,
		CarIds:       req.CarIds,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.DeployOtaVersion error: %w", err)
	}

	return &v1.DeployOtaVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}
