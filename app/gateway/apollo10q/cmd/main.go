package main

import (
	"grmicro/app/gateway/apollo10q/internal/server"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/encoding/json"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	_ "go.uber.org/automaxprocs"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/helpc"
	"grmicro/pkg/libs/typec"

	confV1 "grmicro/pkg/pb/config/v1"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	Version = "1.0.0"
)

func init() {
	bootstrap.RegisterServiceInfo(
		typec.Service_GwCarProxy,
		Version,
		map[string]string{
			metadatac.Key_ApolloVersion:         "10",
			metadatac.Key_CommunicationProtocol: "quic",
		},
		"gateway10quic",
	)

	// UseEnumNumbers 枚举类型返回数字
	json.MarshalOptions.UseEnumNumbers = true
}

func newApp(app *confV1.App, infra *confV1.Infra, logger log.Logger, gs *grpc.Server, proxy *server.ProxyServer) *kratos.App {
	if infra.Etcd == nil {
		panic("config infra.etcd not found")
	}
	etcdConf := infra.Etcd

	client, err := clientv3.New(clientv3.Config{
		Endpoints:   infra.Etcd.Endpoints,
		Username:    etcdConf.Username,
		Password:    etcdConf.Password,
		TLS:         bootstrap.NewServerTlsConfig(etcdConf.Tls.SvrKey, etcdConf.Tls.SvrCrt, etcdConf.Tls.CaCrt),
		DialTimeout: etcdConf.DialTimeout.AsDuration(),
	})
	if err != nil {
		panic(err)
	}
	// new reg with etcd client
	reg := etcd.New(client)

	return kratos.New(
		kratos.ID(bootstrap.Service.Id),
		kratos.Name(helpc.ServerName(app.Env, bootstrap.Service.Name)),
		kratos.Version(bootstrap.Service.Version),
		kratos.Metadata(bootstrap.Service.Metadata),
		kratos.Logger(logger),
		kratos.Server(gs, proxy.Svr),
		kratos.Registrar(reg),
	)
}

func main() {
	config := bootstrap.LoadConfig()
	logger := bootstrap.NewLoggerProvider(bootstrap.Service, config.Log)

	app, cleanup, err := wireApp(config.Server, config.Infra, config.App, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
