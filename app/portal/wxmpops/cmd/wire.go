//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"grmicro/app/portal/wxmpops/internal/biz"
	"grmicro/app/portal/wxmpops/internal/repo"
	"grmicro/app/portal/wxmpops/internal/server"
	"grmicro/app/portal/wxmpops/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	confV1 "grmicro/pkg/pb/config/v1"
)

// wireApp init kratos application.
func wireApp(*confV1.Server, *confV1.Infra, *confV1.App, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, service.ProviderSet, biz.ProviderSet, repo.ProviderSet, newApp))
}
