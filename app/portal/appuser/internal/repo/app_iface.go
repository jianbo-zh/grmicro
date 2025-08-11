package repo

import (
	"context"

	"grmicro/pkg/data/database/ent"
)

type IAppRepo interface {
	Tx(ctx context.Context) (IAppRepo, error)
	Rollback() error
	Commit() error

	GetLatestVersion(ctx context.Context, req *GetLatestVersionReq) (*ent.AppVersion, error)
}

type GetLatestVersionReq struct {
	Platform string
	AppName  string
	States   []int
}
