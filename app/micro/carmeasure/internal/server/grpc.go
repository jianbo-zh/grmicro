package server

import (
	"grmicro/app/micro/carmeasure/internal/service"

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

	confV1 "grmicro/pkg/pb/config/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, svc *service.CarMeasureService, logger log.Logger) *grpc.Server {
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
	if c.MsCarMeasure == nil {
		panic("config server.ms_carmeasure not found")
	}

	if c.MsCarMeasure.Network != "" {
		opts = append(opts, grpc.Network(c.MsCarMeasure.Network))
	}
	if c.MsCarMeasure.Addr != "" {
		opts = append(opts, grpc.Address(c.MsCarMeasure.Addr))
	}
	if c.MsCarMeasure.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsCarMeasure.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	srv := grpc.NewServer(opts...)
	carmeasureV1.RegisterCarMeasureServer(srv, svc)
	return srv
}
