package server

import (
	"grmicro/app/micro/carota/internal/service"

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

	carotaV1 "grmicro/pkg/pb/micro/carota/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, svc *service.OTAService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsCarOTA, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsCarOTA); err != nil {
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
	if c.MsCarOta == nil {
		panic("config server.ms_carconfig not found")
	}

	if c.MsCarOta.Network != "" {
		opts = append(opts, grpc.Network(c.MsCarOta.Network))
	}
	if c.MsCarOta.Addr != "" {
		opts = append(opts, grpc.Address(c.MsCarOta.Addr))
	}
	if c.MsCarOta.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsCarOta.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	srv := grpc.NewServer(opts...)
	carotaV1.RegisterCarOTAServer(srv, svc)
	return srv
}
