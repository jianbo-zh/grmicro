package server

import (
	"grmicro/app/micro/carcontrol/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	carctlV1 "grmicro/pkg/pb/micro/carcontrol/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, proxySvc *service.CarControlService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsCarControl, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsCarControl); err != nil {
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
	if c.MsCarControl == nil {
		panic("config server.car_control not found")
	}

	if c.MsCarControl.Network != "" {
		opts = append(opts, grpc.Network(c.MsCarControl.Network))
	}
	if c.MsCarControl.Addr != "" {
		opts = append(opts, grpc.Address(c.MsCarControl.Addr))
	}
	if c.MsCarControl.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsCarControl.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}

	svr := grpc.NewServer(opts...)
	carctlV1.RegisterCarControlServer(svr, proxySvc)

	return svr
}
