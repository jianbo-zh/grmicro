package server

import (
	"grmicro/app/portal/webadmin/internal/service"

	confV1 "grmicro/pkg/pb/config/v1"

	adminV1 "grmicro/pkg/pb/portal/webadmin/v1"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"

	"grmicro/app/portal/webadmin/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type AdminServer struct {
	Svr *http.Server
}

// NewAdminServer new an HTTP server.
func NewAdminServer(o *confV1.Infra, c *confV1.Server, admin *service.AdminService, download *service.FileDownloadService, upload *service.FileUploadService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_WebAdmin, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_WebAdmin); err != nil {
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
			middleware.AdminLogging(admin),
			middleware.AuthAdmin(admin, logger),
			validate.Validator(),
		),
	}
	if c.WebAdmin == nil {
		panic("config infra.otelcol not found")
	}

	if c.WebAdmin.Network != "" {
		opts = append(opts, http.Network(c.WebAdmin.Network))
	}
	if c.WebAdmin.Addr != "" {
		opts = append(opts, http.Address(c.WebAdmin.Addr))
	}
	if c.WebAdmin.Timeout != nil {
		opts = append(opts, http.Timeout(c.WebAdmin.Timeout.AsDuration()))
	}

	httpSvr := http.NewServer(opts...)
	httpSvr.Handle("/metrics", promhttp.Handler())
	adminV1.RegisterAdminHTTPServer(httpSvr, admin)

	download.RegisterFileRoute(httpSvr)
	upload.RegisterFileRoute(httpSvr)

	return httpSvr
}
