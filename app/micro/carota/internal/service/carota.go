package service

import (
	"context"
	"fmt"

	biz "grmicro/app/micro/carota/internal/biz"
	"grmicro/app/micro/carota/internal/repo"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carotaV1 "grmicro/pkg/pb/micro/carota/v1"
)

type OTAService struct {
	carotaV1.UnimplementedCarOTAServer

	app *configV1.App
	biz *biz.OTA

	log *log.Helper
}

func NewOTAService(app *configV1.App, biz *biz.OTA, logger log.Logger) *OTAService {
	return &OTAService{
		app: app,
		biz: biz,
		log: log.NewHelper(logger),
	}
}

// AddOtaBtree
func (s *OTAService) AddOtaBtree(ctx context.Context, req *carotaV1.AddOtaBtreeRequest) (*carotaV1.OtaBtree, error) {
	otaBtree, err := s.biz.AddOtaBtree(ctx, int(req.FileId), req.Name, req.Remark)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.AddOtaBtree error: %w", err)
	}
	return &carotaV1.OtaBtree{
		Id:         int32(otaBtree.ID),
		FileId:     int32(otaBtree.FileID),
		Name:       otaBtree.Name,
		Remark:     otaBtree.Remark,
		CreateTime: timestamppb.New(otaBtree.CreateTime),
		UpdateTime: timestamppb.New(otaBtree.UpdateTime),
	}, nil
}

// DeleteOtaBtree
func (s *OTAService) DeleteOtaBtree(ctx context.Context, req *carotaV1.DeleteOtaBtreeRequest) (*emptypb.Empty, error) {
	err := s.biz.DeleteOtaBtree(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteOtaBtree error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

// ListOtaBtree
func (s *OTAService) ListOtaBtree(ctx context.Context, req *carotaV1.ListOtaBtreeRequest) (*carotaV1.ListOtaBtreeReply, error) {
	pageNo, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))
	total, otaBtrees, err := s.biz.GetOtaBtreeList(ctx, &repo.GetOtaBtreeList{
		Name:   req.Name,
		Offset: offset,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOtaBtreeList error: %w", err)
	}

	var list []*carotaV1.OtaBtree
	for _, btree := range otaBtrees {
		list = append(list, &carotaV1.OtaBtree{
			Id:         int32(btree.ID),
			FileId:     int32(btree.FileID),
			Name:       btree.Name,
			Remark:     btree.Remark,
			CreateTime: timestamppb.New(btree.CreateTime),
			UpdateTime: timestamppb.New(btree.UpdateTime),
		})
	}

	return &carotaV1.ListOtaBtreeReply{
		Btrees:     list,
		PageNo:     int32(pageNo),
		PageSize:   int32(pageSize),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

// AddOtaVersion
func (s *OTAService) AddOtaVersion(ctx context.Context, req *carotaV1.AddOtaVersionRequest) (*carotaV1.OtaVersion, error) {
	otaVersion, err := s.biz.AddOtaVersion(ctx, &biz.AddOtaVersion{
		Name:            req.Name,
		Version:         req.Version,
		OtaBtreeId:      req.OtaBtreeId,
		ScenicAreaId:    req.ScenicAreaId,
		CarModelId:      req.CarModelId,
		ParkManifest:    req.ParkManifest,
		OtaSourceFileId: req.OtaSourceFileId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.AddOtaVersion error: %w", err)
	}

	var (
		scenicAreaId *int32
		carModelId   *int32
	)
	if otaVersion.ScenicAreaID != nil {
		scenicAreaId = util.ToPtr(int32(*otaVersion.ScenicAreaID))
	}
	if otaVersion.ModelID != nil {
		carModelId = util.ToPtr(int32(*otaVersion.ModelID))
	}

	return &carotaV1.OtaVersion{
		Id:           int32(otaVersion.ID),
		Name:         otaVersion.Name,
		Version:      otaVersion.Version,
		ScenicAreaId: scenicAreaId,
		CarModelId:   carModelId,
		OtaContent: &zzzV1.OtaContent{
			ReqSource:           zzzV1.OtaContent_RequestSource(otaVersion.Content.ReqSource),
			BtContent:           otaVersion.Content.BtContent,
			BtContentSignature:  otaVersion.Content.BtContentSignature,
			OtaContent:          otaVersion.Content.OtaContent,
			OtaContentSignature: otaVersion.Content.OtaContentSignature,
		},
		State:      int32(otaVersion.State),
		CreateTime: timestamppb.New(otaVersion.CreateTime),
		UpdateTime: timestamppb.New(otaVersion.UpdateTime),
	}, nil
}

// ListOtaVersion
func (s *OTAService) ListOtaVersion(ctx context.Context, req *carotaV1.ListOtaVersionRequest) (*carotaV1.ListOtaVersionReply, error) {
	pageNo, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))
	total, otaVersions, err := s.biz.GetOtaVersionList(ctx, &repo.GetOtaVersionList{
		ScenicAreaId: int(req.ScenicAreaId),
		ModelId:      int(req.ModelId),
		Name:         req.Name,
		Version:      req.Version,
		Offset:       offset,
		Limit:        pageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOtaVersionList error: %w", err)
	}

	var list []*carotaV1.OtaVersion
	for _, version := range otaVersions {
		var (
			scenicAreaId *int32
			carModelId   *int32
		)
		if version.ScenicAreaID != nil {
			scenicAreaId = util.ToPtr(int32(*version.ScenicAreaID))
		}
		if version.ModelID != nil {
			carModelId = util.ToPtr(int32(*version.ModelID))
		}
		list = append(list, &carotaV1.OtaVersion{
			Id:           int32(version.ID),
			Name:         version.Name,
			Version:      version.Version,
			ScenicAreaId: scenicAreaId,
			CarModelId:   carModelId,
			OtaContent:   &zzzV1.OtaContent{},
			State:        int32(version.State),
			CreateTime:   timestamppb.New(version.CreateTime),
			UpdateTime:   timestamppb.New(version.UpdateTime),
		})
	}

	return &carotaV1.ListOtaVersionReply{
		Data:       list,
		PageNo:     int32(pageNo),
		PageSize:   int32(pageSize),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

func (s *OTAService) DeleteOtaVersion(ctx context.Context, req *carotaV1.DeleteOtaVersionRequest) (*emptypb.Empty, error) {
	err := s.biz.DeleteOtaVersion(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteOtaVersion error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *OTAService) ListOtaDeploy(ctx context.Context, req *carotaV1.ListOtaDeployRequest) (*carotaV1.ListOtaDeployReply, error) {
	pageNo, pageSize, offset := util.PageOffset(int(req.PageNo), int(req.PageSize))
	total, otaDeploys, err := s.biz.GetOtaDeployList(ctx, &repo.GetOtaDeployList{
		OtaVersionId: int(req.OtaVersionId),
		Offset:       offset,
		Limit:        pageSize,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOtaVersionList error: %w", err)
	}
	var list []*carotaV1.OtaDeploy
	for _, deploy := range otaDeploys {
		var process []*zzzV1.OTAProgress_PkgProgress
		for _, progress := range deploy.Progress.Progress {
			process = append(process, &zzzV1.OTAProgress_PkgProgress{
				PkgName:  progress.Name,
				Stage:    progress.Stage,
				Progress: progress.Progress,
				OtaStage: zzzV1.OTAProgress_PkgProgress_OTAStage(progress.Result),
			})
		}
		list = append(list, &carotaV1.OtaDeploy{
			Id:               int32(deploy.ID),
			Uuid:             int32(deploy.UUID),
			CarId:            int32(deploy.CarID),
			CarName:          deploy.CarName,
			DeviceId:         deploy.DeviceID,
			OtaVersionId:     int32(deploy.OtaVersionID),
			OtaVersionName:   deploy.OtaVersionName,
			OtaVersionNumber: deploy.OtaVersionNumber,
			State:            int32(deploy.State),
			Errmsg:           deploy.Errmsg,
			Progress: &zzzV1.OTAProgress{
				Progress:  process,
				Completed: deploy.Progress.Completed,
			},
			CreateTime: timestamppb.New(deploy.CreateTime),
			UpdateTime: timestamppb.New(deploy.UpdateTime),
		})
	}

	return &carotaV1.ListOtaDeployReply{
		Data:       list,
		PageNo:     int32(pageNo),
		PageSize:   int32(pageSize),
		TotalPage:  int32(util.PageCount(total, pageSize)),
		TotalCount: int32(total),
	}, nil
}

func (s *OTAService) GetCarOtaDeploy(ctx context.Context, req *carotaV1.GetCarOtaDeployRequest) (*carotaV1.OtaDeploy, error) {
	deploy, err := s.biz.GetCarOtaDeploy(ctx, int(req.CarId), int(req.OtaVersionId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetCarOtaDeploy error: %w", err)
	}

	progress := &zzzV1.OTAProgress{
		Uuid:      deploy.UUID,
		Completed: deploy.Progress.Completed,
	}

	for _, p := range deploy.Progress.Progress {
		progress.Progress = append(progress.Progress, &zzzV1.OTAProgress_PkgProgress{
			PkgName:  p.Name,
			Stage:    p.Stage,
			Progress: p.Progress,
			OtaStage: zzzV1.OTAProgress_PkgProgress_OTAStage(p.Result),
		})
	}
	return &carotaV1.OtaDeploy{
		Id:               int32(deploy.ID),
		Uuid:             int32(deploy.UUID),
		CarId:            int32(deploy.CarID),
		CarName:          deploy.CarName,
		DeviceId:         deploy.DeviceID,
		OtaVersionId:     int32(deploy.OtaVersionID),
		OtaVersionName:   deploy.OtaVersionName,
		OtaVersionNumber: deploy.OtaVersionNumber,
		State:            int32(deploy.State),
		Errmsg:           deploy.Errmsg,
		Progress:         progress,
		CreateTime:       timestamppb.New(deploy.CreateTime),
		UpdateTime:       timestamppb.New(deploy.UpdateTime),
	}, nil
}

func (s *OTAService) DeployOtaVersion(ctx context.Context, req *carotaV1.DeployOtaVersionRequest) (*emptypb.Empty, error) {
	err := s.biz.DeployOtaVersion(ctx, int(req.OtaVersionId), util.IntSlice(req.CarIds))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeployOtaVersion error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *OTAService) UpdateOtaDeployProgress(ctx context.Context, req *carotaV1.UpdateOtaDeployProgressRequest) (*emptypb.Empty, error) {
	err := s.biz.UpdateOtaDeployProgress(ctx, req.DeviceId, req.OtaProgress)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateOtaDeployProgress error: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *OTAService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *OTAService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
