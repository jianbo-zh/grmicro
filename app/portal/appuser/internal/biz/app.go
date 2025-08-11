package biz

import (
	"context"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	repo "grmicro/app/portal/appuser/internal/repo"

	"github.com/go-kratos/kratos/v2/log"

	confV1 "grmicro/pkg/pb/config/v1"
)

type AppBiz struct {
	appConf *confV1.App
	repo    repo.IAppRepo
	log     *log.Helper
}

func NewAppBiz(appConf *confV1.App, repo repo.IAppRepo, logger log.Logger) *AppBiz {

	return &AppBiz{
		appConf: appConf,
		repo:    repo,
		log:     log.NewHelper(logger),
	}
}

type GetLatestVersionReq struct {
	Platform string
	AppName  string
	IsTester bool
}

func (biz *AppBiz) GetLatestVersion(ctx context.Context, req *GetLatestVersionReq) (*ent.AppVersion, error) {
	states := []int{int(fieldstate.AppVersionState_Release)}
	if req.IsTester {
		states = append(states, int(fieldstate.AppVersionState_PreRelease))
	}

	return biz.repo.GetLatestVersion(ctx, &repo.GetLatestVersionReq{
		Platform: req.Platform,
		AppName:  req.AppName,
		States:   states,
	})
}
