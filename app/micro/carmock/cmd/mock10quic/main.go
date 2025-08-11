package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"time"

	"grmicro/pkg/libs/bootstrap"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/filterc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/helpc"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/patrickmn/go-cache"
	"github.com/quic-go/quic-go"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	pdV3 "grmicro/pkg/pb/parkdata/v3"

	ggrpc "google.golang.org/grpc"
)

var (
	Env      = "dev"
	DeviceID = "mockcar10quic"
)

func dialQUIC(tlsConf *tls.Config) func(context.Context, string) (net.Conn, error) {
	return func(ctx context.Context, addr string) (net.Conn, error) {
		sess, err := quic.DialAddr(ctx, addr, tlsConf, &quic.Config{})
		if err != nil {
			return nil, err
		}

		stream, err := sess.OpenStreamSync(ctx)
		if err != nil {
			return nil, err
		}
		return &typec.QuicStreamConn{Session: sess, Stream: stream}, nil
	}
}

// 添加一个新的数据结构来表示要发送的数据模块
type DataModule struct {
	ModuleName string
	Name       string
	Data       map[string]*pdV3.CollectData_MeasureValue
}

// 声明全局缓存变量
var globalCache *cache.Cache
var client pdV3.ParkDataClient

// var SPEED_MPS float64 = 0.222
var SPEED_MPS float64 = 0

var VehicleState = int64(5)

var MeasureStream pdV3.ParkData_ReportMeasuresClient
var CmdStream pdV3.ParkData_SendCmdStreamClient

func main() {
	config := bootstrap.LoadConfig()
	if config == nil || config.Infra == nil || config.Infra.Etcd == nil ||
		config.Server == nil || config.Server.GrpcTls == nil ||
		config.App == nil || config.App.Env == "" {
		log.Fatal("Failed to load config")
	}

	Env = config.App.Env
	DeviceID = config.App.Mockcar10QuicDeviceId
	etcdConf := config.Infra.Etcd
	grpcTls := config.Server.GrpcTls

	etcdCli, err := clientv3.New(clientv3.Config{
		Endpoints:   etcdConf.Endpoints,
		Username:    etcdConf.Username,
		Password:    etcdConf.Password,
		TLS:         bootstrap.NewServerTlsConfig(etcdConf.Tls.SvrKey, etcdConf.Tls.SvrCrt, etcdConf.Tls.CaCrt),
		DialTimeout: etcdConf.DialTimeout.AsDuration(),
	})
	if err != nil {
		panic(err)
	}

	discovery := etcd.New(etcdCli)
	globalCache = cache.New(0, 0)

	// 创建一个可以取消的根上下文
	rootCtx, cancelRootCtx := context.WithCancel(context.Background())
	defer cancelRootCtx()

	var conn *ggrpc.ClientConn
	for {
		// 尝试连接到gRPC服务器
		conn, err = grpc.Dial(
			context.Background(),
			grpc.WithEndpoint(helpc.ServerEndpoint(Env, typec.Service_GwCarProxy)),
			grpc.WithDiscovery(discovery),
			grpc.WithTLSConfig(bootstrap.NewClientTlsConfig("", "", grpcTls.CaCrt)),
			// grpc.WithContextDialer(dialQUIC(tlsConf)),
			grpc.WithOptions(ggrpc.WithContextDialer(dialQUIC(bootstrap.NewClientTlsConfig("", "", grpcTls.CaCrt)))),
			grpc.WithNodeFilter(filterc.WithMetadata0(map[string]string{
				metadatac.Key_ApolloVersion:         "10",
				metadatac.Key_CommunicationProtocol: "quic",
			})),
		)
		if err != nil {
			log.Printf("Failed to connect: %v. Retrying...", err)
			time.Sleep(5 * time.Second) // 等待一段时间后重试
			continue
		}

		// 创建gRPC客户端和元数据等
		client = pdV3.NewParkDataClient(conn)
		md := metadata.Pairs("device_id", DeviceID)

		ctx := metadata.NewOutgoingContext(rootCtx, md)

		MeasureStream, err = client.ReportMeasures(ctx)
		if err != nil {
			log.Printf("Failed to open stream: %v. Reconnecting...", err)
			conn.Close()
			continue
		}

		CmdStream, err = client.SendCmdStream(ctx)
		if err != nil {
			log.Printf("Failed to open stream: %v. Reconnecting...", err)
			conn.Close()
			continue
		}

		sendCtx, cancel := context.WithCancel(rootCtx)

		go handleMeasureData(sendCtx, MeasureStream, cancel) // 上报指标
		receiveCmdData(sendCtx, CmdStream, cancel)           // 接收命令

		cancel()                    // 停止发送数据的协程
		conn.Close()                // 关闭连接以便重连
		time.Sleep(3 * time.Second) // 等待后再次尝试连接
	}
}

func dataModules() []DataModule {
	return []DataModule{
		{
			ModuleName: "StateMachine",
			Name:       "Event_VehicleState",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"vehicle_state": {MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: VehicleState}},
			},
		},
		{ // 南山汽车公园
			ModuleName: "Gps",
			Name:       "Metric_GpsData",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"altitude":  {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: 0}},
				"latitude":  {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: 30.548476308333953}},
				"longitude": {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: 104.23657195310707}},
			},
		},
		{
			ModuleName: "Localization",
			Name:       "Metric_LocalizationData",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"heading": {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: 1.5707963267948966}},
			},
		},
		{
			ModuleName: "Canbus",
			Name:       "Metric_BatData",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"soc": {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: 80}},
			},
		},
		{
			ModuleName: "Planning",
			Name:       "Event_LocatedType",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"locatedtype": {MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 1}},
			},
		},
		{
			ModuleName: "Perception",
			Name:       "Event_PInCarDetect",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"carin_res": {MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 0}},
			},
		},
		{
			ModuleName: "Canbus",
			Name:       "Metric_ChassisData",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"speed_mps": {MeasureType: &pdV3.CollectData_MeasureValue_DoubleValue{DoubleValue: SPEED_MPS}},
			},
		},
		{
			ModuleName: "Alarm",
			Name:       "Event_AlarmSupport",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"support_type": {MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 7}},
			},
		},
		{
			ModuleName: "Communication",
			Name:       "Event_CurrentVersion",
			Data: map[string]*pdV3.CollectData_MeasureValue{
				"gr_auto":     {MeasureType: &pdV3.CollectData_MeasureValue_StringValue{StringValue: "v2.0.beta1"}},
				"gr_ui":       {MeasureType: &pdV3.CollectData_MeasureValue_StringValue{StringValue: "v1.0.0"}},
				"gr_resource": {MeasureType: &pdV3.CollectData_MeasureValue_StringValue{StringValue: "20250106144901.268896"}},
				"gr_dl_model": {MeasureType: &pdV3.CollectData_MeasureValue_StringValue{StringValue: "v1.0.0"}},
			},
		},
	}
}

func handleMeasureData(ctx context.Context, stream pdV3.ParkData_ReportMeasuresClient, cancel context.CancelFunc) {

	go func() {
		for {
			select {
			case <-ctx.Done():
				return

			default:
				msg, err := stream.Recv()
				if err != nil {
					fmt.Println("stream.Recv error: ", err.Error())
					cancel()

				} else {
					fmt.Println("stream.Recv uuid", *msg.Uuid)
				}

			}
		}
	}()

	isFirst := true
	for {
		select {
		case <-ctx.Done():
			return

		default:
			for _, module := range dataModules() {
				if module.Name == "Event_VehicleState" {
					if !isFirst {
						continue
					}
					isFirst = false
				}

				collectData := &pdV3.CollectData{
					ModuleName: &module.ModuleName,
					Name:       &module.Name,
					Uuid:       util.ToPtr(genUuid()),
					Data:       module.Data,
				}

				if err := stream.Send(collectData); err != nil {
					fmt.Println("stream.Send error: ", err.Error())
					cancel()
				}

				time.Sleep(1 * time.Second) // 模拟数据发送间隔
			}
		}
	}
}

func receiveCmdData(ctx context.Context, stream pdV3.ParkData_SendCmdStreamClient, cancel context.CancelFunc) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		default:
			eventMsg, err := stream.Recv()
			if err != nil {
				cancel()
				return err
			}

			if eventMsg.Cmd.String() == "EVENT_UPDATE_UOC_DATA" {
				continue
			}

			switch eventMsg.Cmd.Enum().Number() {

			case pdV3.CmdType_CMD_VEHICLE_CHANGE_STATE.Number():
				VehicleChangeState(ctx, eventMsg)

			case pdV3.CmdType_CMD_RETURN_CAR_CHECK.Number():
				ReturnCarCheck(ctx, eventMsg)

			case pdV3.CmdType_CMD_ROUTING_REQ.Number():
				SetEndPoint(ctx, eventMsg, stream)

			case pdV3.CmdType_CMD_UPDATE_MAP_VERSION.Number():
				updateMapVersion(ctx, eventMsg, stream)

			case pdV3.CmdType_CMD_UPDATE_STATIC_CONFIG.Number():
				handleStaticConfig(ctx, eventMsg)

			case pdV3.CmdType_CMD_QUERY_LOG_BAG_FILES.Number():
				handleQueryLogBagFiles(ctx, eventMsg)

			case pdV3.CmdType_CMD_PACK_UPLOAD_FILES.Number():
				handlePackUploadFiles(ctx, eventMsg)

			default:
				fmt.Printf("Received unknown command: %s\n", eventMsg.Cmd.String())
			}
		}
	}
}

// 切换驾驶状态
func VehicleChangeState(ctx context.Context, eventMsg *pdV3.EventMsg) {
	cmd := eventMsg.Cmd.Enum()

	//判断参数driving_state
	drivingStateValue := eventMsg.Args["DrivingState"]
	if drivingStateValue == nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param DrivingState is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}
	drivingState := drivingStateValue.GetInt64Value()

	var okDes string
	switch drivingState {
	case 0:
		okDes = "BOOTUP SUCCESS"
	case 5:
		okDes = "OPERATION LOCK SUCCESS"
	case 9:
		okDes = "OPERATION MANUAL SUCCESS"
	case 17:
		okDes = "OPERATION AUTO SUCCESS"
	case 65:
		okDes = "OPERATION FAULT"
	case 6:
		okDes = "MAINTAIN LOCK SUCCESS"
	case 10:
		okDes = "MAINTAIN MANUAL SUCCESS"
	case 18:
		okDes = "MAINTAIN AUTO SUCCESS"
	case 34:
		okDes = "MAINTAIN REMOTE SUCCESS"
	case 66:
		okDes = "MAINTAIN FAULT"
	default:
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("unknow driving state %d", drivingState)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
	}

	// 更新状态
	VehicleState = drivingState
	fmt.Println(okDes)

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
	})

	// 上报状态
	if err := updateVehicleState(); err != nil {
		fmt.Println("updateVehicleState error", err)
	}
}

// 处理静态配置
func handleStaticConfig(ctx context.Context, eventMsg *pdV3.EventMsg) {

	cmd := eventMsg.Cmd.Enum()
	argsConfig := eventMsg.Args["StaticConfig"]
	if argsConfig == nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param StaticConfig is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	var sconf pdV3.StaticConfig
	err := proto.Unmarshal(argsConfig.GetBytesValue(), &sconf)
	if err != nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("util.PrototextUnmarshal error: %w", err)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args:   map[string]*pdV3.EventMsg_MeasureValue{},
	})

	bs, err := util.PrototextMarshal(&sconf)
	if err != nil {
		fmt.Println("util.PrototextMarshal error: %w", err)
	}

	fmt.Println("static config: ", string(bs), len(sconf.Configs))

	go func(uuid int64) {
		for i := range 3 {
			data := &pdV3.CollectData{
				ModuleName: util.ToPtr("Communication"),
				Name:       util.ToPtr("Event_ResourceProgress"),
				Uuid:       util.ToPtr(genUuid()),
				Data:       map[string]*pdV3.CollectData_MeasureValue{},
			}
			/*
				// 进度类型
				enum ProgressType {
				  PROGRESS_START = 0;
				  PROGRESS_UPDATING = 1;
				  PROGRESS_FAILED = 2;
				  PROGRESS_SUCCESS = 3;
				  PROGRESS_SAME_VERSION = 4;
				}
			*/

			switch i {
			case 0: // start
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 0}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 0}}
			case 1: // updating
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 1}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 50}}
			case 2: // success
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 3}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 100}}
			}
			if err := MeasureStream.Send(data); err != nil {
				fmt.Println("measurestream send process error ", err.Error())
			}
		}
	}(int64(sconf.GetUuid()))
}

func handleQueryLogBagFiles(ctx context.Context, eventMsg *pdV3.EventMsg) {
	cmd := eventMsg.Cmd.Enum()
	argsConfig := eventMsg.Args["QueryLogBagFilesReq"]
	if argsConfig == nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param QueryLogBagFilesReq is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	var sconf pdV3.QueryLogBagFilesReq
	err := proto.Unmarshal(argsConfig.GetBytesValue(), &sconf)
	if err != nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("util.PrototextUnmarshal error: %w", err)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	bs0, err := util.PrototextMarshal(&sconf)
	if err != nil {
		fmt.Println("util.PrototextMarshal error: %w", err)
	}
	fmt.Println("query log bag files: ", string(bs0))

	bs, err := proto.Marshal(&pdV3.QueryLogBagFilesRes{
		ModuleFiles: []*pdV3.QueryLogBagFilesRes_ModuleFiles{
			{
				ModuleName: util.ToPtr("Communication"),
				Files: []*pdV3.QueryLogBagFilesRes_File{
					{
						FileName:      util.ToPtr("communication.bag"),
						FileSizeBytes: util.ToPtr(int64(12345678)),
						CreateTime: &pdV3.Timestamp{
							Seconds: util.ToPtr(time.Now().Unix()),
							Nanos:   util.ToPtr(int32(0)),
						},
					},
				},
			},
		},
	})
	if err != nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("proto.Marshal error: %w", err)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args: map[string]*pdV3.EventMsg_MeasureValue{
			"QueryLogBagFilesRes": {
				MeasureType: &pdV3.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})
}

func handlePackUploadFiles(ctx context.Context, eventMsg *pdV3.EventMsg) {
	cmd := eventMsg.Cmd.Enum()
	argsConfig := eventMsg.Args["UploadLogBagFilesReq"]
	if argsConfig == nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param UploadLogBagFilesReq is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	var sconf pdV3.UploadLogBagFilesReq
	err := proto.Unmarshal(argsConfig.GetBytesValue(), &sconf)
	if err != nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("proto.Unmarshal error: %w", err)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return

	} else if sconf.GetTaskId() == 0 {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param TaskId is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	bs0, err := util.PrototextMarshal(&sconf)
	if err != nil {
		fmt.Println("util.PrototextMarshal error: %w", err)
	}
	fmt.Println("upload log bag files: ", string(bs0))

	bs, err := proto.Marshal(&pdV3.UploadLogBagFilesRes{
		DlName: util.ToPtr("communication.bag.tgz"),
	})
	if err != nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("proto.Marshal error: %w", err)),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args: map[string]*pdV3.EventMsg_MeasureValue{
			"UploadLogBagFilesRes": {
				MeasureType: &pdV3.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	})

	go func(uuid int64) {
		for i := range 3 {
			data := &pdV3.CollectData{
				ModuleName: util.ToPtr("Communication"),
				Name:       util.ToPtr("Event_ResourceProgress"),
				Uuid:       util.ToPtr(genUuid()),
				Data:       map[string]*pdV3.CollectData_MeasureValue{},
			}
			/*
				// 进度类型
				enum ProgressType {
				  PROGRESS_START = 0;
				  PROGRESS_UPDATING = 1;
				  PROGRESS_FAILED = 2;
				  PROGRESS_SUCCESS = 3;
				  PROGRESS_SAME_VERSION = 4;
				}
			*/

			switch i {
			case 0: // start
				data.Data["kind"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: int64(pdV3.ProgressKind_PROGRESS_KIND_LOG)}}
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 0}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 0}}
			case 1: // updating
				data.Data["kind"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: int64(pdV3.ProgressKind_PROGRESS_KIND_LOG)}}
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 1}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 50}}
			case 2: // success
				data.Data["kind"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: int64(pdV3.ProgressKind_PROGRESS_KIND_LOG)}}
				data.Data["type"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 3}}
				data.Data["uuid"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: uuid}}
				data.Data["progress"] = &pdV3.CollectData_MeasureValue{MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: 100}}
			}
			if err := MeasureStream.Send(data); err != nil {
				fmt.Println("measurestream send process error ", err.Error())
			}
		}
	}(int64(sconf.GetTaskId()))
}

// 还车
func ReturnCarCheck(ctx context.Context, eventMsg *pdV3.EventMsg) {

	cmd := eventMsg.Cmd.Enum()

	//判断参数distance
	distanceValue := eventMsg.Args["Distance"]
	if distanceValue == nil {
		cmdReply(ctx, &pdV3.EventMsg{
			Cmd:    cmd,
			Header: replyHeader(eventMsg.Header, fmt.Errorf("param Distance is empty")),
			Args:   map[string]*pdV3.EventMsg_MeasureValue{},
		})
		return
	}

	// 更新状态
	VehicleState = int64(5)

	globalCache.Delete(DeviceID)

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args:   map[string]*pdV3.EventMsg_MeasureValue{},
	})

	// 上报状态
	if err := updateVehicleState(); err != nil {
		fmt.Println("updateVehicleState error", err)
	}
}

func updateMapVersion(ctx context.Context, eventMsg *pdV3.EventMsg, stream pdV3.ParkData_SendCmdStreamClient) {
	cmd := eventMsg.Cmd.Enum()
	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args:   map[string]*pdV3.EventMsg_MeasureValue{},
	})
}

func SetEndPoint(ctx context.Context, eventMsg *pdV3.EventMsg, stream pdV3.ParkData_SendCmdStreamClient) {
	cmd := eventMsg.Cmd.Enum()

	time.Sleep(500 * time.Millisecond)

	routingBs, _ := proto.Marshal(&pdV3.RoutingPath{
		Path: []*pdV3.RoutingPath_Path{
			{
				Segement: []*pdV3.RoutingPath_Path_Segement{
					{
						Point: []*pdV3.RoutingPath_Path_Segement_Point{
							{
								Lon: util.ToPtr(float64(104.23747632840706)),
								Lat: util.ToPtr(float64(30.549351999368874)),
							},
							{
								Lon: util.ToPtr(float64(104.23713200629615)),
								Lat: util.ToPtr(float64(30.54948615897376)),
							},
						},
					},
				},
			},
		},
	})

	cmdReply(ctx, &pdV3.EventMsg{
		Cmd:    cmd,
		Header: replyHeader(eventMsg.Header),
		Args: map[string]*pdV3.EventMsg_MeasureValue{
			"RoutingPathReply": {
				MeasureType: &pdV3.EventMsg_MeasureValue_BytesValue{BytesValue: routingBs},
			},
		},
	})
}

func updateVehicleState() error {
	if err := MeasureStream.Send(&pdV3.CollectData{
		ModuleName: util.ToPtr("StateMachine"),
		Name:       util.ToPtr("Event_VehicleState"),
		Uuid:       util.ToPtr(genUuid()),
		Data: map[string]*pdV3.CollectData_MeasureValue{
			"vehicle_state": {MeasureType: &pdV3.CollectData_MeasureValue_Int64Value{Int64Value: VehicleState}},
		},
	}); err != nil {
		fmt.Println("MeasureStream.Send error", err)
	}
	return nil
}

func replyHeader(header *pdV3.Header, errs ...error) *pdV3.Header {
	fromSystem := header.FromSystem[len(header.FromSystem)-1]

	replyHeader := pdV3.Header{
		TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
		FromSystem:   append(header.FromSystem, pdV3.Header_SERVER),
		ToSystem:     util.ToPtr(fromSystem),
		Uuid:         header.Uuid,
		Status:       &pdV3.StatusPb{},
	}

	if len(errs) == 0 {
		replyHeader.Status.ErrorCode = pdV3.ErrCode_OK.Enum()
		replyHeader.Status.Msg = util.ToPtr("ok")
		replyHeader.Status.Detail = util.ToPtr("")

	} else {
		err := errs[0]
		var pberr *errc.Error
		if errors.As(err, &pberr) {
			replyHeader.Status.ErrorCode = pdV3.ErrCode(pberr.Code().Number()).Enum()
			replyHeader.Status.Msg = util.ToPtr(pberr.Code().String())
			replyHeader.Status.Detail = util.ToPtr(pberr.Error())

		} else {
			replyHeader.Status.ErrorCode = pdV3.ErrCode_UNKNOWN_ERROR.Enum()
			replyHeader.Status.Msg = util.ToPtr("未知错误")
			replyHeader.Status.Detail = util.ToPtr(err.Error())
		}
	}

	return &replyHeader
}

func cmdReply(ctx context.Context, msg *pdV3.EventMsg) {
	if err := CmdStream.Send(msg); err != nil {
		fmt.Println("cmdStream.Send error: %w", err)
	}
}

func genUuid() uint64 {
	return uint64(time.Now().UnixNano())
}
