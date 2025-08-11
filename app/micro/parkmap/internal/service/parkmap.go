package service

import (
	"context"
	"grmicro/app/micro/parkmap/internal/biz"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	parkmapV1 "grmicro/pkg/pb/micro/parkmap/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/go-kratos/kratos/v2/log"

	configV1 "grmicro/pkg/pb/config/v1"
)

type ParkMapService struct {
	parkmapV1.UnimplementedParkMapServer

	app *configV1.App
	biz *biz.ParkMap
	log *log.Helper
}

func NewParkMapService(app *configV1.App, biz *biz.ParkMap, logger log.Logger) *ParkMapService {
	return &ParkMapService{
		app: app,
		biz: biz,
		log: log.NewHelper(logger),
	}
}

func (s *ParkMapService) CreateMapVersion(ctx context.Context, req *parkmapV1.CreateMapVersionRequest) (*parkmapV1.MapVersion, error) {
	version, err := s.biz.CreateMapVersion(ctx, int(req.ScenicAreaId), req.Name, req.Remark)
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &parkmapV1.MapVersion{
		Id:           int32(version.ID),
		ScenicAreaId: int32(version.ScenicAreaID),
		FileId:       int32(version.FileID),
		FilePath:     version.FilePath,
		Version:      version.Version,
		Name:         version.Name,
		Remark:       version.Remark,
		CreateTime:   timestamppb.New(version.CreateTime),
		UpdateTime:   timestamppb.New(version.UpdateTime),
	}, nil
}

func (s *ParkMapService) GetMapVersions(ctx context.Context, req *parkmapV1.GetMapVersionsRequest) (*parkmapV1.GetMapVersionsReply, error) {
	total, versions, err := s.biz.GetMapVersions(ctx, util.IntSlice(req.ScenicAreaIds), req.Name, int(req.Offset), int(req.Limit))
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	var list []*parkmapV1.MapVersion
	for _, version := range versions {
		list = append(list, &parkmapV1.MapVersion{
			Id:           int32(version.ID),
			ScenicAreaId: int32(version.ScenicAreaID),
			FileId:       int32(version.FileID),
			FilePath:     version.FilePath,
			Version:      version.Version,
			Name:         version.Name,
			Remark:       version.Remark,
			CreateTime:   timestamppb.New(version.CreateTime),
			UpdateTime:   timestamppb.New(version.UpdateTime),
		})
	}

	return &parkmapV1.GetMapVersionsReply{
		MapVersions: list,
		TotalCount:  int32(total),
	}, nil
}

func (s *ParkMapService) GetMapVersion(ctx context.Context, req *parkmapV1.GetMapVersionRequest) (*parkmapV1.MapVersion, error) {
	version, err := s.biz.GetMapVersion(ctx, int(req.ScenicAreaId), req.Version)
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &parkmapV1.MapVersion{
		Id:           int32(version.ID),
		ScenicAreaId: int32(version.ScenicAreaID),
		FileId:       int32(version.FileID),
		FilePath:     version.FilePath,
		Version:      version.Version,
		Name:         version.Name,
		Remark:       version.Remark,
		CreateTime:   timestamppb.New(version.CreateTime),
		UpdateTime:   timestamppb.New(version.UpdateTime),
	}, nil
}

func (s *ParkMapService) GetVersionMap(ctx context.Context, req *parkmapV1.GetVersionMapRequest) (*parkmapV1.GetVersionMapReply, error) {
	manifest, err := s.biz.GetVersionMap(ctx, int(req.ScenicAreaId), req.Version)
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &parkmapV1.GetVersionMapReply{
		MapManifest: manifest,
	}, nil
}

func (s *ParkMapService) GetVersionPois(ctx context.Context, req *parkmapV1.GetVersionPoisRequest) (*parkmapV1.GetVersionPoisReply, error) {
	pois, err := s.biz.GetVersionPois(ctx, int(req.ScenicAreaId), util.IntSlice(req.Types), util.IntSlice(req.Levels), req.Version)
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &parkmapV1.GetVersionPoisReply{
		Pois: pois,
	}, nil
}
