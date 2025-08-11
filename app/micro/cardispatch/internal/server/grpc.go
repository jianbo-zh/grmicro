package server

import (
	"grmicro/app/micro/cardispatch/internal/service"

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

	dispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"
)

func NewGRPCServer(o *confV1.Infra, c *confV1.Server, dispatch *service.DispatchService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsCarDispatch, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsCarDispatch); err != nil {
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
	if c.MsCarDispatch == nil {
		panic("config server.dispatch not found")
	}

	if c.MsCarDispatch.Network != "" {
		opts = append(opts, grpc.Network(c.MsCarDispatch.Network))
	}
	if c.MsCarDispatch.Addr != "" {
		opts = append(opts, grpc.Address(c.MsCarDispatch.Addr))
	}
	if c.MsCarDispatch.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsCarDispatch.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	svr := grpc.NewServer(opts...)
	dispatchV1.RegisterDispatchServer(svr, dispatch)
	return svr
}
