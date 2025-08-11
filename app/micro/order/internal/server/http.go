package server

import (
	"grmicro/app/micro/order/internal/service"

	"grmicro/pkg/libs/typec"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"grmicro/pkg/libs/varc"

	wxnotifyV1 "grmicro/pkg/pb/portal/wxnotify/v1"

	confV1 "grmicro/pkg/pb/config/v1"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(o *confV1.Infra, c *confV1.Server, svc *service.WxNotifyService, logger log.Logger) *http.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_HapiWxNotify, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_HapiWxNotify); err != nil {
		panic(err)
	}
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			metrics.Server(
				metrics.WithSeconds(varc.MetricSeconds),
				metrics.WithRequests(varc.MetricRequests),
			),
			logging.Server(logger),
			validate.Validator(),
		),
	}

	if c.HapiWxnotify == nil {
		panic("config infra.otelcol not found")
	}

	if c.HapiWxnotify.Network != "" {
		opts = append(opts, http.Network(c.HapiWxnotify.Network))
	}
	if c.HapiWxnotify.Addr != "" {
		opts = append(opts, http.Address(c.HapiWxnotify.Addr))
	}
	if c.HapiWxnotify.Timeout != nil {
		opts = append(opts, http.Timeout(c.HapiWxnotify.Timeout.AsDuration()))
	}
	httpSvr := http.NewServer(opts...)
	httpSvr.Handle("/metrics", promhttp.Handler())
	wxnotifyV1.RegisterNotifyHTTPServer(httpSvr, svc)

	return httpSvr
}
