package server

import (
	"grmicro/app/portal/appuser/internal/service"

	appV1 "grmicro/pkg/pb/portal/appuser/v1"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"

	"grmicro/app/portal/appuser/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	confV1 "grmicro/pkg/pb/config/v1"
)

// NewAdminServer new an HTTP server.
func NewAppServer(o *confV1.Infra, c *confV1.Server, app *service.AppService, carTest *service.CarTestService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_AppUser, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_AppUser); err != nil {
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
			middleware.AppLogging(app),
			middleware.AuthApp(app, logger),
			validate.Validator(),
		),
	}

	if c.AppUser == nil {
		panic("config server.app_user not found")
	}

	if c.AppUser.Network != "" {
		opts = append(opts, http.Network(c.AppUser.Network))
	}
	if c.AppUser.Addr != "" {
		opts = append(opts, http.Address(c.AppUser.Addr))
	}
	if c.AppUser.Timeout != nil {
		opts = append(opts, http.Timeout(c.AppUser.Timeout.AsDuration()))
	}
	httpSvr := http.NewServer(opts...)

	httpSvr.Handle("/metrics", promhttp.Handler())

	appV1.RegisterAppHTTPServer(httpSvr, app)

	carTest.RegisterFileRoute(httpSvr)

	return httpSvr
}
