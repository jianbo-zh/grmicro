package server

import (
	"grmicro/app/portal/wxmpuser/internal/service"

	confV1 "grmicro/pkg/pb/config/v1"

	appletV1 "grmicro/pkg/pb/portal/wxmpuser/v1"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"

	"grmicro/app/portal/wxmpuser/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewAdminServer new an HTTP server.
func NewAppServer(o *confV1.Infra, c *confV1.Server, applet *service.AppletService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_WxmpUser, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_WxmpUser); err != nil {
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
			middleware.AppletLogging(applet),
			middleware.AuthApplet(applet, logger),
			validate.Validator(),
		),
	}

	if c.WxmpUser == nil {
		panic("config infra.otelcol not found")
	}

	if c.WxmpUser.Network != "" {
		opts = append(opts, http.Network(c.WxmpUser.Network))
	}
	if c.WxmpUser.Addr != "" {
		opts = append(opts, http.Address(c.WxmpUser.Addr))
	}
	if c.WxmpUser.Timeout != nil {
		opts = append(opts, http.Timeout(c.WxmpUser.Timeout.AsDuration()))
	}
	httpSvr := http.NewServer(opts...)

	httpSvr.Handle("/metrics", promhttp.Handler())

	appletV1.RegisterAppletHTTPServer(httpSvr, applet)

	return httpSvr
}
