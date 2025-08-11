package service

// @Title        App版本管理
// @Description  主要实现App版本发布相关管理

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/biz"
	repo "grmicro/app/portal/webadmin/internal/repo"
	"math"
	"time"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/errc"

	"github.com/hashicorp/go-version"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

// GetAppVersionList 获取版本列表
func (s *AdminService) GetAppVersionList(ctx context.Context, req *v1.GetAppVersionListRequest) (*v1.GetAppVersionListReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	limit := req.PageSize

	total, list, err := s.biz.GetAppVersionList(ctx, &repo.GetAppVersionListReq{
		Platform: req.Platform,
		AppName:  req.AppName,
		Offset:   int(offset),
		Limit:    int(limit),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	fileCli, err := s.grpcc.FileStorageClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.FileStorageClient error: %w", err)
	}

	var versions []*v1.AppVersion
	for _, item := range list {
		file, err := fileCli.GetFile(ctx, &fileV1.GetFileRequest{
			FileId: int32(item.FileID),
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
		}

		versions = append(versions, &v1.AppVersion{
			Id:             int32(item.ID),
			Platform:       item.Platform,
			AppName:        item.AppName,
			Version:        item.Version,
			Content:        item.Content,
			IsForceUpgrade: item.IsForceUpgrade,
			DownloadUrl:    file.DownloadUrl,
			State:          v1.AppVersion_State(item.State),
			PublishTime:    formatTime(item.PublishTime, 0),
			CreateTime:     formatTime(item.CreateTime, 0),
		})
	}

	return &v1.GetAppVersionListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       versions,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) AddAppVersion(ctx context.Context, req *v1.AddAppVersionRequest) (*v1.AddAppVersionReply, error) {
	var platform fieldtype.Platform
	switch req.Platform {
	case string(fieldtype.Platform_Android):
		platform = fieldtype.Platform_Android
	case string(fieldtype.Platform_IOS):
		platform = fieldtype.Platform_IOS
	default:
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param platform error"))
	}

	var appName fieldtype.AppName
	switch req.AppName {
	case string(fieldtype.AppName_GolfApp):
		appName = fieldtype.AppName_GolfApp
	default:
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param app_name error"))
	}

	_, err := version.NewVersion(req.Version)
	if err != nil {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param version error"))
	}

	if req.File == nil {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param file is empty"))
	}

	file, err := s.GetFile(ctx, req.File.Id)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
	}

	appVersion, err := s.biz.AddAppVersion(ctx, &biz.AddAppVersionReq{
		Platform:       platform,
		AppName:        appName,
		Version:        req.Version,
		Content:        req.Content,
		IsForceUpgrade: req.IsForceUpgrade,
		FileId:         int(file.Id),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.AddAppVersion error: %w", err))
	}

	return &v1.AddAppVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.AppVersion{
			Id:             int32(appVersion.ID),
			Platform:       appVersion.Platform,
			AppName:        appVersion.AppName,
			Version:        appVersion.Version,
			Content:        appVersion.Content,
			IsForceUpgrade: appVersion.IsForceUpgrade,
			DownloadUrl:    file.DownloadUrl,
			State:          v1.AppVersion_State(appVersion.State),
			PublishTime:    formatTime(appVersion.PublishTime, 0),
			CreateTime:     formatTime(appVersion.CreateTime, 0),
		},
	}, nil
}

func (s *AdminService) PublishAppVersion(ctx context.Context, req *v1.PublishAppVersionRequest) (*v1.PublishAppVersionReply, error) {
	publishTime := time.Now()
	if req.PublishTime > 0 {
		publishTime = time.Unix(int64(req.PublishTime), 0)
	}

	appVersion, err := s.biz.PublishAppVersion(ctx, int(req.Id), publishTime)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.PublishAppVersion error: %w", err))
	}

	file, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &fileV1.GetFileRequest{
		FileId: int32(appVersion.FileID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
	}

	return &v1.PublishAppVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.AppVersion{
			Id:             int32(appVersion.ID),
			Platform:       appVersion.Platform,
			AppName:        appVersion.AppName,
			Version:        appVersion.Version,
			Content:        appVersion.Content,
			IsForceUpgrade: appVersion.IsForceUpgrade,
			DownloadUrl:    file.DownloadUrl,
			State:          v1.AppVersion_State(appVersion.State),
			PublishTime:    formatTime(appVersion.PublishTime, 0),
			CreateTime:     formatTime(appVersion.CreateTime, 0),
		},
	}, nil
}

func (s *AdminService) TerminateAppVersion(ctx context.Context, req *v1.TerminateAppVersionRequest) (*v1.TerminateAppVersionReply, error) {
	appVersion, err := s.biz.TerminateAppVersion(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.TerminateAppVersion error: %w", err))
	}

	file, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &fileV1.GetFileRequest{
		FileId: int32(appVersion.FileID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
	}

	return &v1.TerminateAppVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.AppVersion{
			Id:             int32(appVersion.ID),
			Platform:       appVersion.Platform,
			AppName:        appVersion.AppName,
			Version:        appVersion.Version,
			Content:        appVersion.Content,
			IsForceUpgrade: appVersion.IsForceUpgrade,
			DownloadUrl:    file.DownloadUrl,
			State:          v1.AppVersion_State(appVersion.State),
			PublishTime:    formatTime(appVersion.PublishTime, 0),
			CreateTime:     formatTime(appVersion.CreateTime, 0),
		},
	}, nil
}
