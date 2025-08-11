package server

import (
	"grmicro/app/gateway/apollo10/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	pdv2 "grmicro/pkg/pb/parkdata/v3"

	proxyV1 "grmicro/pkg/pb/micro/carproxy/v1"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, parkdataSvc *service.ParkDataService, proxySvc *service.CarProxyService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_GwCarProxy, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_GwCarProxy); err != nil {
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
			metadata.Server(),
		),
	}

	if c.GwCarproxy10 == nil {
		panic("config server.gw_proxy10 not found")
	}

	if c.GwCarproxy10.Network != "" {
		opts = append(opts, grpc.Network(c.GwCarproxy10.Network))
	}
	if c.GwCarproxy10.Addr != "" {
		opts = append(opts, grpc.Address(c.GwCarproxy10.Addr))
	}
	if c.GwCarproxy10.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.GwCarproxy10.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}

	svr := grpc.NewServer(opts...)
	pdv2.RegisterParkDataServer(svr, parkdataSvc)
	proxyV1.RegisterCarProxyServer(svr, proxySvc)

	return svr
}
