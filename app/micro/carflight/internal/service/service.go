package service

import (
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/zelos"

	configV1 "grmicro/pkg/pb/config/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewCarFlightService, NewGrpcClient, NewZelosClient)

func NewGrpcClient(appConf *configV1.App, infraConf *configV1.Infra, svrConf *configV1.Server, logger log.Logger) grpcc.IClient {
	if infraConf.Etcd == nil {
		panic("config infra.etcd not found")
	}
	etcdConf := infraConf.Etcd

	return grpcc.NewClient(appConf.Env, svrConf.GrpcTls.CaCrt,
		&grpcc.EtcdConf{
			Username:  etcdConf.Username,
			Password:  etcdConf.Password,
			Endpoints: etcdConf.Endpoints,
			TlsConf: &grpcc.TlsConf{
				CaCrt:  etcdConf.Tls.CaCrt,
				SvrKey: etcdConf.Tls.SvrKey,
				SvrCrt: etcdConf.Tls.SvrCrt,
			},
			DialTimeout: etcdConf.DialTimeout,
		}, logger)
}

func NewZelosClient(appConf *configV1.App) zelos.IZelos {
	if appConf.Yokee == nil {
		panic("config app.yokee not found")
	}

	return zelos.NewZelos(appConf.Yokee.DomainUrl, appConf.Yokee.AppId, appConf.Yokee.AppKey)
}
