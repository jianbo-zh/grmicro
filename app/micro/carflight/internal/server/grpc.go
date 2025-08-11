package server

import (
	"grmicro/app/micro/carflight/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	configV1 "grmicro/pkg/pb/config/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *configV1.Infra, c *configV1.Server, svc *service.CarFlightService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsCarFlight, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsCarFlight); err != nil {
		panic(err)
	}
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			metrics.Server(
				metrics.WithSeconds(varc.MetricSeconds),
				metrics.WithRequests(varc.MetricRequests),
			),
			logging.Server(logger),
			metadata.Server(),
		),
	}

	if c.MsCarFlight == nil {
		panic("config server.ms_carflight not found")
	}

	if c.MsCarFlight.Network != "" {
		opts = append(opts, grpc.Network(c.MsCarFlight.Network))
	}
	if c.MsCarFlight.Addr != "" {
		opts = append(opts, grpc.Address(c.MsCarFlight.Addr))
	}
	if c.MsCarFlight.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsCarFlight.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}

	srv := grpc.NewServer(opts...)
	carflightV1.RegisterCarFlightServer(srv, svc)
	return srv
}
