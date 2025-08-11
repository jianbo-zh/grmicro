package server

import (
	"grmicro/app/micro/filestorage/internal/service"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/varc"

	confV1 "grmicro/pkg/pb/config/v1"

	fsV1 "grmicro/pkg/pb/micro/filestorage/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(o *confV1.Infra, c *confV1.Server, svc *service.FileStorageService, logger log.Logger) *grpc.Server {
	if o.Otelcol == nil {
		panic("config infra.otelcol not found")
	}
	if err := varc.InitTracer(typec.Service_MsFileStorage, o.Otelcol.Endpoint); err != nil {
		panic(err)
	}
	if err := varc.InitMeter(typec.Service_MsFileStorage); err != nil {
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
	if c.MsFilestorage == nil {
		panic("config server.ms_filestorage not found")
	}

	if c.MsFilestorage.Network != "" {
		opts = append(opts, grpc.Network(c.MsFilestorage.Network))
	}
	if c.MsFilestorage.Addr != "" {
		opts = append(opts, grpc.Address(c.MsFilestorage.Addr))
	}
	if c.MsFilestorage.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.MsFilestorage.Timeout.AsDuration()))
	}
	if c.GrpcTls.SvrKey != "" {
		opts = append(opts, grpc.TLSConfig(bootstrap.NewServerTlsConfig(
			c.GrpcTls.SvrKey, c.GrpcTls.SvrCrt, "",
		)))
	}
	srv := grpc.NewServer(opts...)
	fsV1.RegisterFileStorageServer(srv, svc)
	return srv
}
