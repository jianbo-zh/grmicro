package repo

import (
	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/influxdb"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewDevopsRepo, database.NewDatabase, cache.NewRedis, influxdb.NewInfluxDB)
