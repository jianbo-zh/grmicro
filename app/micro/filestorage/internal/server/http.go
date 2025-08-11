package server

import (
	"grmicro/app/micro/filestorage/internal/middleware"
	"grmicro/app/micro/filestorage/internal/service"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHttpServer new an HTTP server.
func NewHttpServer(o *confV1.Infra, c *confV1.Server, svc *service.FileStorageService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_HapiUpload, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_HapiUpload); err != nil {
		panic(err)
	}
	var opts = []http.ServerOption{
		http.Filter(
			middleware.Filter(),
			middleware.FilterCors(),
		),
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			metrics.Server(
				metrics.WithSeconds(varc.MetricSeconds),
				metrics.WithRequests(varc.MetricRequests),
			),
		),
	}
	if c.HapiUpload == nil {
		panic("config server.hapi_upload not found")
	}

	if c.HapiUpload.Network != "" {
		opts = append(opts, http.Network(c.HapiUpload.Network))
	}
	if c.HapiUpload.Addr != "" {
		opts = append(opts, http.Address(c.HapiUpload.Addr))
	}
	if c.HapiUpload.Timeout != nil {
		opts = append(opts, http.Timeout(c.HapiUpload.Timeout.AsDuration()))
	}

	httpSvr := http.NewServer(opts...)
	filestorageV1.RegisterFileStorageHTTPServer(httpSvr, svc)

	svc.RegisterFileRoute(httpSvr)
	return httpSvr
}
