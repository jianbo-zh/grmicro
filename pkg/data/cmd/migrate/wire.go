//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/google/wire"

	"grmicro/pkg/data/migrate"

	"github.com/go-kratos/kratos/v2/log"

	confV1 "grmicro/pkg/pb/config/v1"
)

// wireApp init kratos application.
func wireApp(*confV1.Infra, log.Logger) (*migrate.MigrateServer, func(), error) {
	panic(wire.Build(migrate.ProviderSet))
}
