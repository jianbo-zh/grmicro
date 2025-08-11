package server

import (
	"grmicro/app/micro/parkmap/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	parkmapV1 "grmicro/pkg/pb/micro/parkmap/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	configV1 "grmicro/pkg/pb/config/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *configV1.Infra, c *configV1.Server, svc *service.ParkMapService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsCarMeasure, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsCarMeasure); err != nil {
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
	if c.MsParkmap == nil {
		panic("config server.carauth not found")
	}
	if c.MsParkmap.Network != "" {
		opts = append(opts, grpc.Network(c.MsParkmap.Network))
	}
	if c.MsParkmap.Addr != "" {
		opts = append(opts, grpc.Address(c.MsParkmap.Addr))
	}
	if c.MsParkmap.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsParkmap.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	srv := grpc.NewServer(opts...)
	parkmapV1.RegisterParkMapServer(srv, svc)
	return srv
}
