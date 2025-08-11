//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"grmicro/app/portal/webadmin/internal/biz"
	"grmicro/app/portal/webadmin/internal/repo"
	"grmicro/app/portal/webadmin/internal/server"
	"grmicro/app/portal/webadmin/internal/service"

	confV1 "grmicro/pkg/pb/config/v1"

	GRos "github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// initApp init GRos application.
func wireApp(*confV1.Server, *confV1.Infra, *confV1.App, log.Logger) (*GRos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, service.ProviderSet, biz.ProviderSet, repo.ProviderSet, newApp))
}
