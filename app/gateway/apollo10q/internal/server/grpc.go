package server

import (
	"grmicro/app/gateway/apollo10q/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util/endpoint"
	"grmicro/pkg/libs/util/host"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"

	"github.com/quic-go/quic-go"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	pdV3 "grmicro/pkg/pb/parkdata/v3"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, parkdataSvc *service.ParkDataService, logger log.Logger) *grpc.Server {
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
	if c.GwCarproxy10Quic == nil {
		panic("config server.gw_carproxy10quic not found")
	}

	if c.GwCarproxy10Quic.Network != "" {
		opts = append(opts, grpc.Network(c.GwCarproxy10Quic.Network))
	}
	if c.GwCarproxy10Quic.Addr != "" {
		opts = append(opts, grpc.Address(c.GwCarproxy10Quic.Addr))
	}
	if c.GwCarproxy10Quic.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.GwCarproxy10Quic.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}

	// 创建 QUIC 监听器
	tlsConf := bootstrap.NewServerTlsConfig(c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "")

	listener, err := quic.ListenAddr(c.GwCarproxy10Quic.Addr, tlsConf, &quic.Config{})
	if err != nil {
		log.Fatal(err)
	}
	netListener := &typec.QuicListener{Listener: *listener}
	opts = append(opts, grpc.Listener(netListener))

	realAddr, err := host.Extract(c.GwCarproxy10Quic.Addr, netListener)
	if err != nil {
		log.Fatal(err)
	}
	opts = append(opts, grpc.Endpoint(endpoint.NewEndpoint(endpoint.Scheme("grpc", c.GrpcTls.SvrKey != ""), realAddr)))

	svr := grpc.NewServer(opts...)
	pdV3.RegisterParkDataServer(svr, parkdataSvc)

	return svr
}
