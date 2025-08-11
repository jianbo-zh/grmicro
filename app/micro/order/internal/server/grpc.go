package server

import (
	"grmicro/app/micro/order/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"
	configV1 "grmicro/pkg/pb/config/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *configV1.Server, svc *service.OrderService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}

	if err := varc.InitTracer(typec.Service_MsOrder, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsOrder); err != nil {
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

	if c.MsOrder == nil {
		panic("config infra.carorder not found")
	}

	if c.MsOrder.Network != "" {
		opts = append(opts, grpc.Network(c.MsOrder.Network))
	}
	if c.MsOrder.Addr != "" {
		opts = append(opts, grpc.Address(c.MsOrder.Addr))
	}
	if c.MsOrder.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsOrder.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	srv := grpc.NewServer(opts...)
	orderV1.RegisterCarOrderServer(srv, svc)
	return srv
}
