package server

import (
	"grmicro/app/portal/wxmpops/internal/service"

	conf "grmicro/pkg/pb/config/v1"

	devopsV1 "grmicro/pkg/pb/portal/wxmpops/v1"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"

	"grmicro/app/portal/wxmpops/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewAdminServer new an HTTP server.
func NewAppServer(o *conf.Infra, c *conf.Server, devops *service.DevopsService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_WxmpOps, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_WxmpOps); err != nil {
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
			middleware.DevopsLogging(devops),
			middleware.AuthDevops(devops, logger),
			validate.Validator(),
		),
	}

	if c.WxmpOps == nil {
		panic("config infra.otelcol not found")
	}

	if c.WxmpOps.Network != "" {
		opts = append(opts, http.Network(c.WxmpOps.Network))
	}
	if c.WxmpOps.Addr != "" {
		opts = append(opts, http.Address(c.WxmpOps.Addr))
	}
	if c.WxmpOps.Timeout != nil {
		opts = append(opts, http.Timeout(c.WxmpOps.Timeout.AsDuration()))
	}
	httpSvr := http.NewServer(opts...)

	httpSvr.Handle("/metrics", promhttp.Handler())

	devopsV1.RegisterDevopsHTTPServer(httpSvr, devops)

	return httpSvr
}
