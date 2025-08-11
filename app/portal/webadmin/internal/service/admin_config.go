package service

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/biz"
	"math"
	"strings"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	confV1 "grmicro/pkg/pb/micro/carconfig/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"
)

var fileConfigCategories = []*v1.GetFileConfigCategoriesReply_Category{
	{Id: 1, Name: "Guardian参数配置", SavePath: "modules/guardian/conf/normal_guardian.conf", FileSuffix: []string{".conf"}},
	{Id: 2, Name: "Lidar的ROI范围配置", SavePath: "modules/drivers/lidar/livox_mid360/conf/front_edge/livox_conf.pb.txt", FileSuffix: []string{".txt"}},
	{Id: 3, Name: "Lidar的IP及外参配置", SavePath: "modules/drivers/lidar/livox_mid360/conf/front_edge/MID360_config.json", FileSuffix: []string{".json"}},
	{Id: 4, Name: "雷达到前视相机的配置", SavePath: "modules/drivers/lidar/livox_mid360/params/front_edge/livox_to_front_pinhole_extrinsics.yaml", FileSuffix: []string{".yaml"}},
}

var serviceConfigCategories = []*v1.GetServiceConfigCategoriesReply_Category{
	{Id: 1, Name: "景区基础配置"},
	{Id: 2, Name: "POI配置"},
	{Id: 3, Name: "HDMap配置"},
	{Id: 4, Name: "CarUI配置"},
}

func (s *AdminService) GetFileConfigCategories(ctx context.Context, req *v1.GetFileConfigCategoriesRequest) (*v1.GetFileConfigCategoriesReply, error) {
	return &v1.GetFileConfigCategoriesReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    fileConfigCategories,
	}, nil
}

func (s *AdminService) GetServiceConfigCategories(ctx context.Context, req *v1.GetServiceConfigCategoriesRequest) (*v1.GetServiceConfigCategoriesReply, error) {
	return &v1.GetServiceConfigCategoriesReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    serviceConfigCategories,
	}, nil
}

func (s *AdminService) GetCarVersions(ctx context.Context, req *v1.GetCarVersionsRequest) (*v1.GetCarVersionsReply, error) {
	versions, err := s.biz.GetCarVersions(ctx, int(req.ScenicAreaId), int(req.ModelId), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarVersions error: %w", err))
	}
	return &v1.GetCarVersionsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    versions,
	}, nil
}

func (s *AdminService) AddFileConfig(ctx context.Context, req *v1.AddFileConfigRequest) (*v1.AddFileConfigReply, error) {
	if int(req.CategoryId) <= 0 || int(req.CategoryId) > len(fileConfigCategories) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param category_id error"))
	}

	if req.File == nil || req.File.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param file error"))
	}

	file, err := s.GetFile(ctx, req.File.Id)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
	}

	category := fileConfigCategories[req.CategoryId-1]
	if !util.InSlice(file.FileSuffix, category.FileSuffix) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("config file format error, support: %v", category.FileSuffix))
	}

	config, err := s.grpcc.CarConfigGrpc().CreateBaseConfig(ctx, &confV1.CreateBaseConfigRequest{
		ScenicAreaId:  req.ScenicAreaId,
		ModelId:       req.ModelId,
		CarId:         req.CarId,
		CarVersion:    req.CarVersion,
		Name:          category.Name,
		SavePath:      category.SavePath,
		ContentFileId: file.Id,
		Remark:        req.Remark,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreateBaseConfig error: %w", err))
	}

	var (
		scenicAreaName string
		modelName      string
		carName        string
	)
	if config.ScenicAreaId > 0 {
		scenicArea, err := s.biz.GetScenicArea(ctx, int(config.ScenicAreaId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
		}
		scenicAreaName = scenicArea.Name
	}
	if config.ModelId > 0 {
		model, err := s.biz.GetModel(ctx, int(config.ModelId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
		}
		modelName = model.ModelName
	}
	if config.CarId > 0 {
		car, err := s.biz.GetCar(ctx, int(config.CarId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
		}
		carName = car.CarName
	}

	return &v1.AddFileConfigReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.CarConfig{
			Id:             config.Id,
			Name:           config.Name,
			Remark:         config.Remark,
			Version:        config.Version,
			ScenicAreaId:   config.ScenicAreaId,
			ScenicAreaName: scenicAreaName,
			ModelId:        config.ModelId,
			ModelName:      modelName,
			CarId:          config.CarId,
			CarName:        carName,
			CarVersion:     config.CarVersion,
			SavePath:       config.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(config.CreateTime), 0),
		},
	}, nil
}

func (s *AdminService) AddServerConfig(ctx context.Context, req *v1.AddServerConfigRequest) (*v1.AddServerConfigReply, error) {

	if int(req.Type) <= 0 || int(req.Type) > len(serviceConfigCategories) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param type error"))
	}

	category := serviceConfigCategories[req.Type-1]

	configCli, err := s.grpcc.CarConfigClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.CarConfigClient error: %w", err)
	}

	var cconf *v1.CarConfig
	switch category.Id {
	case 1: // 1-景区基础配置
		conf, err := configCli.CreateScenicAreaConfig(ctx, &confV1.CreateScenicAreaConfigRequest{
			Name:         "景区基础配置",
			Remark:       req.Remark,
			ScenicAreaId: req.ScenicAreaId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreateScenicAreaConfig error: %w", err))
		}

		cconf = &v1.CarConfig{
			Id:             conf.Id,
			Name:           conf.Name,
			Remark:         conf.Remark,
			Version:        conf.Version,
			ScenicAreaId:   conf.ScenicAreaId,
			ScenicAreaName: "",
			ModelId:        conf.ModelId,
			ModelName:      "",
			CarId:          conf.CarId,
			CarName:        "",
			CarVersion:     conf.CarVersion,
			SavePath:       conf.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(conf.CreateTime), 0),
		}

	case 2: // 2-POI配置
		conf, err := configCli.CreatePoiConfig(ctx, &confV1.CreatePoiConfigRequest{
			Name:         "POI配置",
			Remark:       req.Remark,
			ScenicAreaId: req.ScenicAreaId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreatePoiConfig error: %w", err))
		}

		cconf = &v1.CarConfig{
			Id:             conf.Id,
			Name:           conf.Name,
			Remark:         conf.Remark,
			Version:        conf.Version,
			ScenicAreaId:   conf.ScenicAreaId,
			ScenicAreaName: "",
			ModelId:        conf.ModelId,
			ModelName:      "",
			CarId:          conf.CarId,
			CarName:        "",
			CarVersion:     conf.CarVersion,
			SavePath:       conf.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(conf.CreateTime), 0),
		}

	case 3: // 3-HDMap配置
		conf, err := configCli.CreateHdMapConfig(ctx, &confV1.CreateHdMapConfigRequest{
			Name:         "高精地图配置",
			Remark:       req.Remark,
			ScenicAreaId: req.ScenicAreaId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreatePoiConfig error: %w", err))
		}

		cconf = &v1.CarConfig{
			Id:             conf.Id,
			Name:           conf.Name,
			Remark:         conf.Remark,
			Version:        conf.Version,
			ScenicAreaId:   conf.ScenicAreaId,
			ScenicAreaName: "",
			ModelId:        conf.ModelId,
			ModelName:      "",
			CarId:          conf.CarId,
			CarName:        "",
			CarVersion:     conf.CarVersion,
			SavePath:       conf.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(conf.CreateTime), 0),
		}

	case 4: // 4-CarUI配置
		conf, err := configCli.CreateCarUiConfig(ctx, &confV1.CreateCarUiConfigRequest{
			Name:         "CarUI配置",
			Remark:       req.Remark,
			ScenicAreaId: req.ScenicAreaId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreatePoiConfig error: %w", err))
		}

		cconf = &v1.CarConfig{
			Id:             conf.Id,
			Name:           conf.Name,
			Remark:         conf.Remark,
			Version:        conf.Version,
			ScenicAreaId:   conf.ScenicAreaId,
			ScenicAreaName: "",
			ModelId:        conf.ModelId,
			ModelName:      "",
			CarId:          conf.CarId,
			CarName:        "",
			CarVersion:     conf.CarVersion,
			SavePath:       conf.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(conf.CreateTime), 0),
		}
	default:
		return nil, s.toSvcErr(ctx, fmt.Errorf("unknow category_id"))
	}

	if cconf.ScenicAreaId > 0 {
		scenicarea, err := s.biz.GetScenicArea(ctx, int(cconf.ScenicAreaId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
		}
		cconf.ScenicAreaName = scenicarea.Name
	}

	if cconf.ModelId > 0 {
		model, err := s.biz.GetModel(ctx, int(cconf.ModelId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetModel error: %w", err))
		}
		cconf.ModelName = model.ModelName
	}

	return &v1.AddServerConfigReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    cconf,
	}, nil
}

func (s *AdminService) GetConfigList(ctx context.Context, req *v1.GetConfigListRequest) (*v1.GetConfigListReply, error) {

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	limit := req.PageSize

	reply, err := s.grpcc.CarConfigGrpc().GetCarConfigList(ctx, &confV1.GetCarConfigListRequest{
		Name:         req.Name,
		ScenicAreaId: req.ScenicAreaId,
		ModelId:      req.ModelId,
		CarId:        req.CarId,
		CarVersion:   req.CarVersion,
		Offset:       offset,
		Limit:        limit,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetCarConfigList error: %w", err))
	}

	total := reply.TotalCount
	configList := make([]*v1.CarConfig, 0, len(reply.Data))
	for _, conf := range reply.Data {
		var scenicAreaName string
		if conf.ScenicAreaId > 0 {
			scenicArea, err := s.biz.GetScenicArea(ctx, int(conf.ScenicAreaId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
			}
			scenicAreaName = scenicArea.Name
		}
		var modelName string
		if conf.ModelId > 0 {
			model, err := s.biz.GetModel(ctx, int(conf.ModelId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetModel error: %w", err))
			}
			modelName = model.ModelName
		}

		configList = append(configList, &v1.CarConfig{
			Id:             conf.Id,
			Name:           conf.Name,
			Remark:         conf.Remark,
			Version:        conf.Version,
			ScenicAreaId:   conf.ScenicAreaId,
			ScenicAreaName: scenicAreaName,
			ModelId:        conf.ModelId,
			ModelName:      modelName,
			CarVersion:     conf.CarVersion,
			SavePath:       conf.SavePath,
			CreateTime:     util.FormatTime(util.ToTime(conf.CreateTime), 0),
		})
	}

	return &v1.GetConfigListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       configList,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) DeleteConfig(ctx context.Context, req *v1.DeleteConfigRequest) (*v1.DeleteConfigReply, error) {
	_, err := s.grpcc.CarConfigGrpc().DeleteCarConfig(ctx, &confV1.DeleteCarConfigRequest{
		ConfigId: req.Id,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.DeleteConfig error: %w", err))
	}
	return &v1.DeleteConfigReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) SendConfigToCar(ctx context.Context, req *v1.SendConfigToCarRequest) (*v1.SendConfigToCarReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getAdminScenicAreaIDs error: %w", err))
	} else if len(scenicAreaIDs) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("admin scenic area is emtpy"))
	}

	carIDs, err := s.biz.GetScenicAreaModelCarIDs(ctx, scenicAreaIDs, int(req.ModelId), util.IntSlice(req.CarIds))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaModelCarIDs error: %w", err))
	}

	if len(carIDs) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no cars to send"))
	}

	reply, err := s.grpcc.CarConfigGrpc().SendConfigToCar(ctx, &confV1.SendConfigToCarRequest{
		ConfigId: req.ConfigId,
		CarIds:   util.IntTSlice[int32](carIDs),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.SendConfigToCar error: %w", err))
	}

	// result := make(map[int32]*v1.SendConfigToCarReply_Result)
	// for k, v := range reply.Data {
	// 	result[k] = &v1.SendConfigToCarReply_Result{
	// 		DownloadId: v.DownloadId,
	// 		Errmsg:     v.Errmsg,
	// 	}
	// }

	var fails []string
	for carId, result := range reply.Data {
		if result.DownloadId == 0 {
			car, err := s.biz.GetCar(ctx, int(carId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
			}

			fails = append(fails, fmt.Sprintf("%s %s", car.CarName, result.Errmsg))
		}
	}

	if len(fails) > 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("send failed: %s", strings.Join(fails, ", ")))
	}

	return &v1.SendConfigToCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		// Data:    result,
	}, nil
}

func (s *AdminService) AddConfigPack(ctx context.Context, req *v1.AddConfigPackRequest) (*v1.AddConfigPackReply, error) {
	configPack, err := s.grpcc.CarConfigGrpc().CreateCarConfigPack(ctx, &confV1.CreateCarConfigPackRequest{
		ScenicAreaId: req.ScenicAreaId,
		ModelId:      req.ModelId,
		CarId:        req.CarId,
		CarVersion:   req.CarVersion,
		Name:         req.Name,
		Remark:       req.Remark,
		ConfigIds:    req.ConfigIds,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CreateConfigPack error: %w", err))
	}

	var scenicAreaName string
	if configPack.ScenicAreaId > 0 {
		scenicArea, err := s.biz.GetScenicArea(ctx, int(configPack.ScenicAreaId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
		}
		scenicAreaName = scenicArea.Name
	}

	var modelName string
	if configPack.ModelId > 0 {
		model, err := s.biz.GetModel(ctx, int(configPack.ModelId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetModel error: %w", err))
		}
		modelName = model.ModelName
	}

	return &v1.AddConfigPackReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.CarConfigPack{
			Id:             configPack.Id,
			Name:           configPack.Name,
			Remark:         configPack.Remark,
			Version:        configPack.Version,
			ScenicAreaId:   configPack.ScenicAreaId,
			ScenicAreaName: scenicAreaName,
			ModelId:        configPack.ModelId,
			ModelName:      modelName,
			CarVersion:     configPack.CarVersion,
			ConfigIds:      configPack.ConfigIds,
			CreateTime:     util.FormatTime(util.ToTime(configPack.CreateTime), 0),
		},
	}, nil
}

func (s *AdminService) GetConfigPackList(ctx context.Context, req *v1.GetConfigPackListRequest) (*v1.GetConfigPackListReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	limit := req.PageSize

	reply, err := s.grpcc.CarConfigGrpc().GetCarConfigPackList(ctx, &confV1.GetCarConfigPackListRequest{
		Name:         req.Name,
		ScenicAreaId: req.ScenicAreaId,
		ModelId:      req.ModelId,
		CarVersion:   req.CarVersion,
		Offset:       offset,
		Limit:        limit,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetCarConfigPackList error: %w", err))
	}

	total := reply.TotalCount
	configPackList := make([]*v1.CarConfigPack, 0, len(reply.Data))
	for _, pack := range reply.Data {
		var scenicAreaName string
		if pack.ScenicAreaId > 0 {
			scenicArea, err := s.biz.GetScenicArea(ctx, int(pack.ScenicAreaId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicArea error: %w", err))
			}
			scenicAreaName = scenicArea.Name
		}
		var modelName string
		if pack.ModelId > 0 {
			model, err := s.biz.GetModel(ctx, int(pack.ModelId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetModel error: %w", err))
			}
			modelName = model.ModelName
		}

		configPackList = append(configPackList, &v1.CarConfigPack{
			Id:             pack.Id,
			Name:           pack.Name,
			Remark:         pack.Remark,
			Version:        pack.Version,
			ScenicAreaId:   pack.ScenicAreaId,
			ScenicAreaName: scenicAreaName,
			ModelId:        pack.ModelId,
			ModelName:      modelName,
			CarId:          pack.CarId,
			CarVersion:     pack.CarVersion,
			ConfigIds:      pack.ConfigIds,
			CreateTime:     util.FormatTime(util.ToTime(pack.CreateTime), 0),
		})
	}

	return &v1.GetConfigPackListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       configPackList,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) DeleteConfigPack(ctx context.Context, req *v1.DeleteConfigPackRequest) (*v1.DeleteConfigPackReply, error) {
	_, err := s.grpcc.CarConfigGrpc().DeleteCarConfigPack(ctx, &confV1.DeleteCarConfigPackRequest{
		ConfigPackId: int32(req.Id),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.DeleteCarConfigPack error: %w", err))
	}

	return &v1.DeleteConfigPackReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) SendConfigPackToCar(ctx context.Context, req *v1.SendConfigPackToCarRequest) (*v1.SendConfigPackToCarReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getAdminScenicAreaIDs error: %w", err))
	} else if len(scenicAreaIDs) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("admin scenic area is empty"))
	}

	carIDs, err := s.biz.GetScenicAreaModelCarIDs(ctx, scenicAreaIDs, int(req.ModelId), util.IntSlice(req.CarIds))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaModelCarIDs error: %w", err))
	}

	if len(carIDs) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no cars to send"))
	}

	reply, err := s.grpcc.CarConfigGrpc().SendConfigPackToCar(ctx, &confV1.SendConfigPackToCarRequest{
		ConfigPackId: req.ConfigPackId,
		CarIds:       util.IntTSlice[int32](carIDs),
		Remark:       "",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.SendConfigPackToCar error: %w", err))
	}

	var fails []string
	for carId, result := range reply.Data {
		if result.DownloadId == 0 {
			car, err := s.biz.GetCar(ctx, int(carId))
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
			}

			fails = append(fails, fmt.Sprintf("%s %s", car.CarName, result.Errmsg))
		}
	}

	if len(fails) > 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("send failed: %s", strings.Join(fails, ", ")))
	}

	return &v1.SendConfigPackToCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}
