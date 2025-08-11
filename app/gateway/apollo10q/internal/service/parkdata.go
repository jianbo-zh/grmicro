package service

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"grmicro/app/gateway/apollo10q/internal/biz"
	pd "grmicro/pkg/pb/parkdata/v3"
	"strconv"
	"strings"
	"sync"
	"time"

	configV1 "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/bootstrap"

	errc "grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/snow"
	"grmicro/pkg/libs/wxapp"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	util "github.com/jianbo-zh/go-utils"
)

const (
	DEVICE_ID = "device_id"
)

var (
	ErrCode_OK        = pd.ErrCode_OK.Enum()
	ErrCode_OK_Msg    = util.ToPtr("ok")
	ErrCode_OK_Detail = util.ToPtr("")
)

type CmdRequest struct {
	UUID     int64
	DeviceID string
	EventMsg *pd.EventMsg
}

type CmdResult struct {
	Reply *pd.EventMsg
	Error error
}

type DataStream struct {
	cancel context.CancelFunc
	stream pd.ParkData_ReportMeasuresServer
}

type CmdStream struct {
	cancel context.CancelFunc
	stream pd.ParkData_SendCmdStreamServer
}

type ParkDataService struct {
	pd.UnimplementedParkDataServer

	biz *biz.ParkDataBiz

	log *log.Helper

	dataStreamMap sync.Map // deviceID -> stream
	cmdStreamMap  sync.Map // deviceID -> stream
	replyMap      sync.Map // UUID -> chan *CmdResult

	doneCh chan struct{}
	cmdCh  chan *CmdRequest

	appConf *configV1.App

	dsaMutux    sync.Mutex
	deviceSAMap map[string]int
}

func NewParkDataService(appConf *configV1.App, biz *biz.ParkDataBiz, logger log.Logger) *ParkDataService {
	svc := &ParkDataService{
		appConf:     appConf,
		biz:         biz,
		log:         log.NewHelper(logger),
		doneCh:      make(chan struct{}),
		cmdCh:       make(chan *CmdRequest, 100),
		deviceSAMap: make(map[string]int, 100),
	}

	for i := 1; i <= 3; i++ {
		go svc.watchCmdRequest(i)
	}

	go svc.loopSendCarUOC()

	return svc
}

// watchCmdRequest 统一处理发送指令
func (s *ParkDataService) watchCmdRequest(worker int) {
	defer func() {
		fmt.Printf("cmd request worker[%d] exit", worker)
	}()

	for {
		select {
		case <-s.doneCh:
			s.log.Infof("handle cmd request loop done")
			return

		case req := <-s.cmdCh:
			s.doCmdRequest(req)
		}
	}
}

// loopSendCarUOC 定时发送UOC数据(用户/订单/车辆信息)
func (s *ParkDataService) loopSendCarUOC() {
	defer func() {
		fmt.Printf("loopSendUOCData worker exit")
	}()

	ctx := context.Background()
	for {
		s.cmdStreamMap.Range(func(key, value any) bool {
			select {
			case <-s.doneCh:
				return false

			default:
				deviceID, ok := key.(string)
				if !ok {
					s.log.Errorf("streamsMap key assert failed")
					break
				}

				err := s.sendCarUOC(ctx, deviceID)
				if err != nil {
					s.log.Errorf("sendCarUOC error: %v", err)
				}
			}

			return true
		})

		select {
		case <-s.doneCh:
			s.log.Infof("handle send uoc data loop done")
			return

		default:
			time.Sleep(1 * time.Second)
		}
	}
}

// handleCmdRequest 执行请求命令
func (s *ParkDataService) doCmdRequest(req *CmdRequest) {
	value, ok := s.cmdStreamMap.Load(req.DeviceID)
	if !ok {
		s.replyCmdRequest(req.UUID, &CmdResult{
			Error: fmt.Errorf("stream is not exists"),
		})
		return
	}

	cmdStream, ok := value.(*CmdStream)
	if !ok {
		s.replyCmdRequest(req.UUID, &CmdResult{
			Error: fmt.Errorf("stream assert failed"),
		})
		return
	}

	if err := cmdStream.stream.Send(req.EventMsg); err != nil {
		s.replyCmdRequest(req.UUID, &CmdResult{
			Error: fmt.Errorf("stream.Send error: %v", err),
		})
		return
	}

	s.logSendCmd(req.DeviceID, req.EventMsg)
}

// replyCmdRequest 回复请求命令
func (s *ParkDataService) replyCmdRequest(uuid int64, reply *CmdResult) {
	if uuid == 0 {
		return
	}

	value, ok := s.replyMap.Load(uuid)
	if !ok {
		return
	}

	replyCh, ok := value.(chan *CmdResult)
	if !ok {
		s.log.Errorf("value assert failed")
		return
	}

	replyCh <- reply
}

// IsOnline 设备是否在线
func (s *ParkDataService) IsOnline(deviceID string) bool {
	if _, ok := s.cmdStreamMap.Load(deviceID); ok {
		return true
	}
	return false
}

// ReportMeasures 上报指标数据
func (s *ParkDataService) ReportMeasures(conn pd.ParkData_ReportMeasuresServer) error {
	ctx, cancel := context.WithCancel(conn.Context())

	scenicAreaID, deviceID, err := s.onMeasureConn(ctx, cancel, conn)
	if err != nil {
		return s.errorf("s.onMeasureConn error: %w", err)
	}
	s.log.Infof("[%s] ReportMeasures connect", deviceID)

	defer func() {
		if err := s.onMeasureDisconn(deviceID); err != nil {
			s.log.Errorf("[%s] ReportMeasures disconnect error: %v", deviceID, err)
		} else {
			s.log.Errorf("[%s] ReportMeasures disconnect", deviceID)
		}
	}()

	aliveTime := time.Time{}

	for {
		select {
		case <-ctx.Done():
			s.log.Errorf("[%s] measure stream context done", deviceID)
			return nil

		default:
			data, err := conn.Recv()
			if err != nil {
				return s.errorf("[%s] measure stream recv error: %w", deviceID, err)
			}

			// Event_ 开头的指标需要回执
			if strings.HasPrefix(data.GetName(), "Event_") && data.Uuid != nil {
				err = conn.Send(&pd.CollectDataReply{Uuid: data.Uuid})
				if err != nil {
					s.log.Errorf("[%s] measure stream conn.Send error: %v", deviceID, err)
				}
			}

			if err = s.biz.UpdateCarData(ctx, scenicAreaID, deviceID, data); err != nil {
				s.log.Errorf("[%s] biz.UpdateCarData error: %v", deviceID, err)
			}

			// 更新心跳
			if time.Since(aliveTime) >= time.Second {
				aliveTime = time.Now()
				go s.biz.UpdateAliveTime(ctx, deviceID, aliveTime)
			}
		}
	}
}

// SendCmdStream 上报/下发命令或事件
func (s *ParkDataService) SendCmdStream(conn pd.ParkData_SendCmdStreamServer) error {
	ctx, cancel := context.WithCancel(conn.Context())

	_, deviceID, err := s.onCmdConn(ctx, cancel, conn)
	if err != nil {
		return s.errorf("s.onCmdConn error: %w", err)
	}
	s.log.Infof("[%s] SendCmdStream connect", deviceID)

	defer func() {
		if err := s.onCmdDisconn(deviceID); err != nil {
			s.log.Errorf("[%s] SendCmdStream disconnect error: %v", deviceID, err)
		} else {
			s.log.Errorf("[%s] SendCmdStream disconnect", deviceID)
		}
	}()

	// 初始化连接
	go func() {
		if err := s.initCmdConn(ctx, deviceID); err != nil {
			s.log.Errorf("[%s] initCmdConn error: %v", deviceID, err)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			s.log.Errorf("[%s] cmd stream context done", deviceID)
			return nil

		default:
			data, err := conn.Recv()
			if err != nil {
				return s.errorf("[%s] cmd stream recv error: %w", deviceID, err)
			}

			if data == nil {
				s.log.Errorf("[%s] conn.Recv EventMsg is nil")
				continue
			}

			go s.handleSendCmdStream(ctx, conn, data)
		}
	}
}

func (s *ParkDataService) SendCmd(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	if req == nil {
		return nil, fmt.Errorf("SendCmd req is nil")
	}

	result, err := s.handleSendCmd(ctx, req)
	if err != nil {
		return &pd.EventMsg{
			Cmd:    req.Cmd,
			Header: s.replyHeader(req.Header, err),
			Args:   map[string]*pd.EventMsg_MeasureValue{},
		}, nil
	}

	if result == nil {
		result = &pd.EventMsg{
			Cmd:    req.Cmd,
			Header: s.replyHeader(req.Header),
			Args:   map[string]*pd.EventMsg_MeasureValue{},
		}
	}

	result.Header = s.returnHeader(result.Header, req.Header)
	return result, nil
}

func (s *ParkDataService) handleSendCmdStream(ctx context.Context, conn pd.ParkData_SendCmdStreamServer, msg *pd.EventMsg) {
	s.log.Infof("handleSendCmdStream: %v", msg)

	// 1. 处理回复
	if msg.Header != nil && msg.Header.Status != nil {
		if msg.Header.Uuid != nil {
			s.handleCmdReply(msg)
		}
		return
	}

	if msg.Cmd == nil {
		s.log.Errorf("EventMsg param cmd is nil")
		return
	}

	// 2. 处理请求
	// 2.1 Event类请求
	if strings.HasPrefix(msg.Cmd.String(), "EVENT_") || msg.Header == nil {
		if err := s.handleEventRequest(ctx, msg); err != nil {
			s.log.Errorf("handleEventRequest error: %w", err)
		}
		return
	}

	// 2.2 Cmd类请求
	result, err := s.handleCmdRequest(ctx, msg)
	if err != nil {
		if err = conn.Send(&pd.EventMsg{
			Cmd:    msg.Cmd,
			Header: s.replyHeader(msg.Header, err),
			Args:   map[string]*pd.EventMsg_MeasureValue{},
		}); err != nil {
			s.log.Errorf("conn.Send error: %w", err)
		}
		return
	}

	result.Header = s.returnHeader(result.Header, msg.Header)
	if err = conn.Send(result); err != nil {
		s.log.Errorf("conn.Send result error: %w", err)
	}
}

func (s *ParkDataService) handleSendCmd(ctx context.Context, msg *pd.EventMsg) (*pd.EventMsg, error) {
	s.log.Infof("handleSendCmd: %v", msg)

	if msg.Cmd == nil {
		return nil, fmt.Errorf("EventMsg param cmd is nil")
	}

	if strings.HasPrefix(msg.Cmd.String(), "EVENT_") || msg.Header == nil {
		return nil, s.handleEventRequest(ctx, msg)
	}

	replymsg, err := s.handleCmdRequest(ctx, msg)

	s.log.Infof("handleCmdRequest %v - %v", replymsg, err)

	return replymsg, err
}

func (s *ParkDataService) handleCmdReply(msg *pd.EventMsg) {
	s.replyCmdRequest(int64(*msg.Header.Uuid), &CmdResult{Reply: msg})
}

func (s *ParkDataService) handleEventRequest(ctx context.Context, req *pd.EventMsg) error {
	switch req.Cmd.Number() {
	case pd.CmdType_EVENT_ARRIVAL_STOP.Number(): // 车辆到达停车点
		return s.handleEventArrivalStop(ctx, req)
	// 转发事件
	case pd.CmdType_EVENT_RESEND_MEASURES.Number(), // 通知上报车辆指标
		pd.CmdType_EVENT_UPDATE_UOC_DATA.Number(): // 下发车辆UOC数据
		return s.forwardEventToCar(ctx, req)

	// 不处理事件
	case pd.CmdType_EVENT_RESTART.Number(), // 车辆模块重启
		pd.CmdType_EVENT_IGNORE_ALARM.Number(): // 车端忽略告警
		return s.noopEventRequest(ctx, req)

	default:
		return fmt.Errorf("unknown cmdtype %s", req.Cmd.String())
	}
}

func (s *ParkDataService) handleCmdRequest(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	switch req.Cmd.Number() {

	// 车端请求
	case pd.CmdType_CMD_ACTIVATE_CAR.Number(): // 车辆激活请求
		return s.handleCmdActivateCar(ctx, req)
	case pd.CmdType_CMD_GET_MAP_VERSION.Number(): // 获取地图版本
		return s.handleCmdGetMapVersion(ctx, req)
	case pd.CmdType_CMD_ADD_FLIGHT_TASK.Number(): // 创建班次任务
		return s.handleCmdAddFlightTask(ctx, req)
	case pd.CmdType_CMD_START_FLIGHT_TASK.Number(): // 开始班次任务
		return s.handleCmdStartFlightTask(ctx, req)
	case pd.CmdType_CMD_END_FLIGHT_TASK.Number(): // 结束班次任务
		return s.handleCmdEndFlightTask(ctx, req)
	case pd.CmdType_CMD_CONTINUE_FLIGHT_TASK.Number(): // 继续班次任务
		return s.handleCmdContinueFlightTask(ctx, req)
	case pd.CmdType_CMD_TEMP_PARKING.Number(): // 临时停车
		return s.handleCmdTempParking(ctx, req)
	case pd.CmdType_CMD_UPDATE_FLIGHT_SEAT_TABLE.Number(): // 更新座位占用信息
		return s.handleCmdUpdateFlightSeatTable(ctx, req)

	// CarUI请求
	case pd.CmdType_CMD_RETURN_CAR.Number(): // CarUI 还车
		return s.handleCmdReturnCar(ctx, req)
	case pd.CmdType_CMD_SEND_SOS.Number(): // CarUI SOS
		return s.handleCmdSendSos(ctx, req)
	case pd.CmdType_CMD_GET_FLIGHT_ROUTES.Number(): // 获取航班路线
		return s.handleCmdGetFlightRoutes(ctx, req)
	case pd.CmdType_CMD_GET_FLIGHT_TRACE.Number(): // 更新航班轨迹
		return s.handleCmdGetFlightTrace(ctx, req)

	// 转发命令
	case pd.CmdType_CMD_VEHICLE_CHANGE_STATE.Number(), // 切换车辆状态
		pd.CmdType_CMD_ROUTING_REQ.Number(),             // 设置目的地
		pd.CmdType_CMD_UPDATE_MAP_VERSION.Number(),      // 更新地图版本
		pd.CmdType_CMD_UPDATE_CAR_CONFIG.Number(),       // 更新车辆配置
		pd.CmdType_CMD_RETURN_CAR_CHECK.Number(),        // 车辆还车检测
		pd.CmdType_CMD_CAR_DISPATCH.Number(),            // 车辆调度
		pd.CmdType_CMD_UPDATE_STATIC_CONFIG.Number(),    // 车辆调度
		pd.CmdType_CMD_QUERY_LOG_BAG_FILES.Number(),     // 车辆日志列表
		pd.CmdType_CMD_REMOTE_OPERATION_LOGIN.Number(),  // 远程车端登录
		pd.CmdType_CMD_REMOTE_OPERATION_LOGOUT.Number(), // 远程车端退出
		pd.CmdType_CMD_PACK_UPLOAD_FILES.Number(),       // 上传日志文件
		pd.CmdType_CMD_UPDATE_FLIGHT_ROUTES.Number(),    // 更新航班路线
		pd.CmdType_CMD_UPDATE_FLIGHT_SEAT.Number(),      // 更新航班座位
		pd.CmdType_CMD_OTA.Number(),                     // 车辆OTA升级
		pd.CmdType_CMD_CAMERA_CONTROL_REQUEST.Number():  // 车辆摄像头控制
		return s.forwardCmdToCar(ctx, req)

	// 不处理命令
	case pd.CmdType_CMD_FUNCTION_SWITCH.Number(), // 车辆功能开关
		pd.CmdType_CMD_SELF_CHECKING.Number(),       // 车辆自检
		pd.CmdType_CMD_ROUTING_PATH_CHOOSE.Number(): // 车辆路径选择
		return s.noopCmdRequest(ctx, req)

	default:
		return nil, fmt.Errorf("unknown cmdtype %s", req.Cmd.String())
	}
}

func (s *ParkDataService) forwardHeader(header *pd.Header, toSystem pd.Header_SysName, uuid uint64) *pd.Header {
	return &pd.Header{
		TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
		FromSystem:   append(header.FromSystem, pd.Header_SERVER),
		ToSystem:     toSystem.Enum(),
		TraceId:      header.TraceId,
		Uuid:         util.ToPtr(uuid),
	}
}

func (s *ParkDataService) replyHeader(header *pd.Header, errs ...error) *pd.Header {
	fromSystem := header.FromSystem[len(header.FromSystem)-1]

	replyHeader := pd.Header{
		TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
		FromSystem:   append(header.FromSystem, pd.Header_SERVER),
		ToSystem:     util.ToPtr(fromSystem),
		TraceId:      header.TraceId,
		Uuid:         header.Uuid,
		Status:       &pd.StatusPb{},
	}

	if len(errs) == 0 {
		replyHeader.Status.ErrorCode = ErrCode_OK
		replyHeader.Status.Msg = ErrCode_OK_Msg
		replyHeader.Status.Detail = ErrCode_OK_Detail

	} else {
		err := errs[0]
		var errc *errc.Error
		if errors.As(err, &errc) {
			replyHeader.Status.ErrorCode = pd.ErrCode(errc.Code().Number()).Enum()
			replyHeader.Status.Msg = util.ToPtr(errc.Error())
			replyHeader.Status.Detail = util.ToPtr(err.Error())

		} else {
			replyHeader.Status.ErrorCode = pd.ErrCode_UNKNOWN_ERROR.Enum()
			replyHeader.Status.Msg = util.ToPtr("UNKNOWN_ERROR")
			replyHeader.Status.Detail = util.ToPtr(err.Error())
		}
	}

	return &replyHeader
}

func (s *ParkDataService) returnHeader(headerResp *pd.Header, headerReq *pd.Header) *pd.Header {
	fromSystem := headerReq.FromSystem[len(headerReq.FromSystem)-1]

	return &pd.Header{
		TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
		FromSystem:   append(headerResp.FromSystem, pd.Header_SERVER),
		ToSystem:     util.ToPtr(fromSystem),
		TraceId:      headerReq.TraceId,
		Uuid:         headerReq.Uuid,
		Status:       headerResp.Status,
	}
}

func (s *ParkDataService) handleCmdActivateCar(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	measureValue := req.Args["ActivateCode"]
	if measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param ActivateCode missing")
	}

	activateCode := measureValue.GetStringValue()
	if activateCode == "" {
		return nil, errc.NewError(errc.CodeParamErr, "param ActivateCode is empty")
	}

	car, err := s.biz.ActivateCar(ctx, activateCode)
	if err != nil {
		if errors.Is(err, biz.ErrNotFound) {
			return nil, errc.NewError(errc.CodeCarActivateCodeWrong, "ActivateCode is wrong")

		} else if errors.Is(err, biz.ErrCarIsActivated) {
			return nil, errc.NewError(errc.CodeCarActivateCodeUsed, "ActivateCode is used")
		}
		return nil, fmt.Errorf("biz.ActivateCar error: %w", err)
	}

	replyBs, err := proto.Marshal(&pd.ActivateCar{
		DeviceId:    util.ToPtr(car.DeviceID),
		Name:        util.ToPtr(car.CarName),
		Module:      util.ToPtr("all"),
		ExpiredTime: util.ToPtr(uint32(0)),
		PubKey:      util.ToPtr(""),
	})
	if err != nil {
		return nil, errc.NewError(errc.CodeUnknowErr, "proto.marshal error")
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"ActivateCarReply": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: replyBs,
				},
			},
		},
	}, nil
}

func (s *ParkDataService) handleCmdReturnCar(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {

	_, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}
	measureValue := req.Args["OrderId"]
	if measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param OrderId missing")
	}
	orderNo := measureValue.GetStringValue()
	if orderNo == "" {
		return nil, errc.NewError(errc.CodeParamErr, "param OrderId is empty")
	}
	err = s.biz.HandleCmdReturnCar(ctx, orderNo)
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdReturnCar error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

func (s *ParkDataService) handleCmdGetMapVersion(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}
	measureValue := req.Args["Version"]
	if measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param Version missing")
	}
	version := measureValue.GetStringValue()

	parkMap, err := s.biz.GetParkMap(ctx, deviceID, version)
	if err != nil {
		return nil, fmt.Errorf("biz.GetParkMap error: %w", err)
	}

	err = s.biz.UpdateCarMapVersion(ctx, deviceID, *parkMap.ParkMap.Version)
	if err != nil {
		return nil, fmt.Errorf("biz.UpdateCarMapVersion error: %w", err)
	}

	replyBs, err := proto.Marshal(parkMap)
	if err != nil {
		return nil, err
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"MapManifestReply": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: replyBs,
				},
			},
		},
	}, nil
}

func (s *ParkDataService) handleCmdSendSos(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var isEmitSOS bool

	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarByDeviceID error: %w", err)

	} else if car.UseOrderID == 0 {
		return nil, fmt.Errorf("car bind order not found")
	}

	if measureValue := req.Args["Type"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param Type missing")

	} else {
		isEmitSOS = measureValue.GetInt64Value() == 1
	}

	err = s.biz.HandleCmdSendSos(ctx, car.UseOrderID, isEmitSOS)
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdSendSos error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

func (s *ParkDataService) handleCmdGetFlightRoutes(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarByDeviceID error: %w", err)
	}

	routes, err := s.biz.GetScenicAreaRoutes(ctx, car.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicAreaRoutes error: %w", err)

	} else if len(routes) == 0 {
		return &pd.EventMsg{
			Cmd:    req.Cmd,
			Header: s.replyHeader(req.Header),
			Args: map[string]*pd.EventMsg_MeasureValue{
				"UpdateFlightRoutes": {
					MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
						BytesValue: []byte{},
					},
				},
			},
		}, nil
	}

	poiIdsMaps := make(map[int32]struct{})
	for _, route := range routes {
		for _, poiId := range route.PoiIds {
			poiIdsMaps[int32(poiId)] = struct{}{}
		}
	}

	var poiIds []int
	for poiId := range poiIdsMaps {
		poiIds = append(poiIds, int(poiId))
	}
	pois, err := s.biz.GetPoisByIds(ctx, poiIds)
	if err != nil {
		return nil, fmt.Errorf("biz.GetPoisByIds error: %w", err)
	}

	poiMap := make(map[int32]*ent.Poi)
	for _, poi := range pois {
		poiMap[int32(poi.ID)] = poi
	}

	routesPb := &pd.UpdateFlightRoutes{
		Routes: []*pd.Route{},
	}
	for _, route := range routes {
		stops := make([]*pd.Stop, 0, len(route.PoiIds))
		for _, poiId := range route.PoiIds {
			if poi, ok := poiMap[int32(poiId)]; ok {
				stops = append(stops, &pd.Stop{
					Id:       util.ToPtr(int32(poi.ID)),
					Name:     util.ToPtr(poi.Name),
					LatWgs84: util.ToPtr(poi.WgsLat),
					LonWgs84: util.ToPtr(poi.WgsLon),
				})
			}
		}
		var segements []*pd.Path_Segement
		for _, seg := range route.RoutingPath.Segements {
			var points []*pd.Path_Segement_Point
			for _, segPoint := range seg.Points {
				points = append(points, &pd.Path_Segement_Point{
					Lon: &segPoint.Lon,
					Lat: &segPoint.Lat,
				})
			}
			segements = append(segements, &pd.Path_Segement{
				Point: points,
			})
		}

		var paths []*pd.Path
		paths = append(paths, &pd.Path{
			Segement: segements,
		})
		routesPb.Routes = append(routesPb.Routes, &pd.Route{
			Id:    util.ToPtr(int32(route.ID)),
			Name:  util.ToPtr(route.Name),
			Stops: stops,
			Paths: paths,
		})
	}

	routesBs, err := proto.Marshal(routesPb)
	if err != nil {
		return nil, fmt.Errorf("proto.Marshal car config error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"UpdateFlightRoutes": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: routesBs,
				},
			},
		},
	}, nil
}

func (s *ParkDataService) handleCmdGetFlightTrace(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	measureValue := req.Args["FlightId"]
	if measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param FlightId missing")
	}
	// flightId := measureValue.GetInt64Value()

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"UpdateFlightTrace": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: []byte{},
				},
			},
		},
	}, nil
}

// handleCmdAddFlightTask 处理创建班次任务
func (s *ParkDataService) handleCmdAddFlightTask(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var routeId int64
	if measureValue := req.Args["RouteId"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param RouteId missing")

	} else {
		routeId = measureValue.GetInt64Value()
	}

	flightId, err := s.biz.HandleCmdAddFlightTask(ctx, deviceID, int(routeId))
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdAddFlightTask error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args: map[string]*pd.EventMsg_MeasureValue{
			"FlightId": {
				MeasureType: &pd.EventMsg_MeasureValue_Int64Value{
					Int64Value: int64(flightId),
				},
			},
		},
	}, nil
}

// handleCmdStartFlightTask 处理开始班次任务
func (s *ParkDataService) handleCmdStartFlightTask(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var flightId int64
	if measureValue := req.Args["FlightId"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param FlightId missing")

	} else {
		flightId = measureValue.GetInt64Value()
	}

	err = s.biz.HandleCmdStartFlightTask(ctx, deviceID, int(flightId))
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdStartFlightTask error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

// handleCmdEndFlightTask 处理结束班次任务
func (s *ParkDataService) handleCmdEndFlightTask(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var flightId int64
	if measureValue := req.Args["FlightId"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param FlightId missing")

	} else {
		flightId = measureValue.GetInt64Value()
	}

	err = s.biz.HandleCmdEndFlightTask(ctx, deviceID, int(flightId))
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdEndFlightTask error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

// handleCmdContinueFlightTask 处理继续班次任务
func (s *ParkDataService) handleCmdContinueFlightTask(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var flightId int64
	if measureValue := req.Args["FlightId"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param FlightId missing")

	} else {
		flightId = measureValue.GetInt64Value()
	}

	err = s.biz.HandleCmdContinueFlightTask(ctx, deviceID, int(flightId))
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdContinueFlightTask error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

// handleCmdTempParking	处理临时停车
func (s *ParkDataService) handleCmdTempParking(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	err = s.biz.HandleCmdTempParking(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("biz.HandleCmdTempParking error: %w", err)
	}

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

func (s *ParkDataService) handleCmdUpdateFlightSeatTable(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}

	var seatTableReq pd.UpdateFlightSeatTableReq
	if measureValue := req.Args["UpdateFlightSeatTableReq"]; measureValue == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param UpdateFlightSeatTableReq missing")

	} else if err := proto.Unmarshal(measureValue.GetBytesValue(), &seatTableReq); err != nil {
		return nil, fmt.Errorf("proto.Unmarshal UpdateFlightSeatTableReq error: %w", err)

	} else if seatTableReq.FlightId == nil {
		return nil, errc.NewError(errc.CodeParamErr, "param UpdateFlightSeatTableReq.FlightId missing")
	}

	go func() {
		err = s.biz.HandleUpdateFlightSeatTable(ctx, deviceID, int(seatTableReq.GetFlightId()), seatTableReq.SeatTable)
		if err != nil {
			s.log.Errorf("HandleUpdateFlightSeatTable error: %v", err)
		}
	}()

	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

// handleEventArrivalStop 处理车辆到达停车点事件
func (s *ParkDataService) handleEventArrivalStop(ctx context.Context, req *pd.EventMsg) error {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return fmt.Errorf("getDeviceID error: %w", err)
	}

	var flightId int64
	if measureValue := req.Args["FlightId"]; measureValue == nil {
		return errc.NewError(errc.CodeParamErr, "param FlightId missing")
	} else {
		flightId = measureValue.GetInt64Value()
	}

	var stopId int64
	if measureValue := req.Args["StopId"]; measureValue == nil {
		return errc.NewError(errc.CodeParamErr, "param StopId missing")
	} else {
		stopId = measureValue.GetInt64Value()
	}

	err = s.biz.HandleEventArrivalStop(ctx, deviceID, int(flightId), int(stopId))
	if err != nil {
		return fmt.Errorf("biz.HandleEventArrivalStop error: %w", err)
	}

	return nil
}

func (s *ParkDataService) noopCmdRequest(_ context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	return &pd.EventMsg{
		Cmd:    req.Cmd,
		Header: s.replyHeader(req.Header),
		Args:   map[string]*pd.EventMsg_MeasureValue{},
	}, nil
}

func (s *ParkDataService) noopEventRequest(_ context.Context, _ *pd.EventMsg) error {
	return nil
}

func (s *ParkDataService) forwardCmdToCar(ctx context.Context, req *pd.EventMsg) (*pd.EventMsg, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDeviceID error: %w", err)
	}
	return s.sendCmdToCar(ctx, deviceID, req, true)
}

func (s *ParkDataService) forwardEventToCar(ctx context.Context, req *pd.EventMsg) error {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return fmt.Errorf("getDeviceID error: %w", err)
	}
	_, err = s.sendCmdToCar(ctx, deviceID, req, false)
	return err
}

func (s *ParkDataService) initCmdConn(ctx context.Context, deviceID string) error {

	// 1. 上报所有指标
	if err := s.sendCarMeasure(ctx, deviceID); err != nil {
		return fmt.Errorf("sendCarMeasure error: %w", err)
	}

	// 2. 更新车辆配置
	if err := s.sendCarConfig(ctx, deviceID); err != nil {
		return fmt.Errorf("sendCarConfig error: %w", err)
	}

	// 3. 下发运营路线
	if err := s.SendFlightRoutes(ctx, deviceID); err != nil {
		return fmt.Errorf("SendFlightRoutes error: %w", err)
	}

	return nil
}

func (s *ParkDataService) onMeasureConn(ctx context.Context, cancel context.CancelFunc, stream pd.ParkData_ReportMeasuresServer) (int, string, error) {
	deviceID, err := s.getDeviceID(ctx)
	if err != nil {
		return 0, "", fmt.Errorf("getDeviceID error: %w", err)
	}

	scenicAreaID, err := s.getScenicAreaID(ctx, deviceID)
	if err != nil {
		return 0, "", fmt.Errorf("s.getScenicAreaID error: %w", err)
	}

	if value, exists := s.dataStreamMap.Load(deviceID); exists {
		oldStream, ok := value.(*DataStream)
		if !ok {
			return 0, "", fmt.Errorf("dataStream type assert failed")
		}
		oldStream.cancel()
		return 0, "", fmt.Errorf("wait old stream exit, retry later")
	}
	s.dataStreamMap.Store(deviceID, &DataStream{cancel: cancel, stream: stream})

	if err := s.biz.OnMeasureConn(ctx, deviceID); err != nil {
		return 0, "", fmt.Errorf("biz.OnMeasureConn error: %v", err)
	}

	return scenicAreaID, deviceID, nil
}

func (s *ParkDataService) onMeasureDisconn(deviceID string) error {
	s.dataStreamMap.Delete(deviceID)
	return nil
}

func (s *ParkDataService) getDeviceID(ctx context.Context) (string, error) {
	mdata, ok := metadata.FromIncomingContext(ctx)
	if !ok || mdata[DEVICE_ID] == nil {
		return "", errc.NewError(errc.CodeMetadataErr, fmt.Sprintf("metadata %s missing", DEVICE_ID))
	}
	return mdata[DEVICE_ID][0], nil
}

func (s *ParkDataService) onCmdConn(ctx context.Context, cancel context.CancelFunc, stream pd.ParkData_SendCmdStreamServer) (int, string, error) {
	deviceID, err := s.getDeviceID(stream.Context())
	if err != nil {
		return 0, "", fmt.Errorf("getDeviceID error: %w", err)
	}
	scenicAreaID, err := s.getScenicAreaID(stream.Context(), deviceID)
	if err != nil {
		return 0, "", fmt.Errorf("s.getScenicAreaID error: %w", err)
	}

	if value, exists := s.cmdStreamMap.Load(deviceID); exists {
		oldStream, ok := value.(*CmdStream)
		if !ok {
			return 0, "", fmt.Errorf("cmdStream type assert failed")
		}
		oldStream.cancel()
		return 0, "", fmt.Errorf("wait old stream exit, retry later")
	}
	s.cmdStreamMap.Store(deviceID, &CmdStream{cancel: cancel, stream: stream})

	_, err = s.biz.UpdateCarProxyId(ctx, deviceID, bootstrap.Service.Id)
	if err != nil {
		return 0, "", fmt.Errorf("biz.UpdateCarProxyId error: %w", err)
	}

	if err = s.biz.OnCmdConn(ctx, deviceID); err != nil {
		return 0, "", fmt.Errorf("biz.OnCmdConn error: %w", err)
	}

	return scenicAreaID, deviceID, nil
}

func (s *ParkDataService) onCmdDisconn(deviceID string) error {
	s.cmdStreamMap.Delete(deviceID)

	if err := s.biz.OnCmdDisconn(context.Background(), deviceID); err != nil {
		return fmt.Errorf("biz.OnMeasureDisconn error: %v", err)
	}
	return nil
}

func (s *ParkDataService) sendCmdToCar(ctx context.Context, deviceID string, msg *pd.EventMsg, isReply bool) (*pd.EventMsg, error) {
	if _, ok := s.cmdStreamMap.Load(deviceID); !ok {
		return nil, fmt.Errorf("car is offline")
	}

	uuid := snow.SnowId()
	msg.Header = s.forwardHeader(msg.Header, pd.Header_VEHICLE, uint64(uuid))

	if !isReply {
		s.cmdCh <- &CmdRequest{
			DeviceID: deviceID,
			EventMsg: msg,
		}
		return nil, nil
	}

	// 需要确定结果，创建接收通道
	replyChan := make(chan *CmdResult)
	s.replyMap.Store(uuid, replyChan)
	defer func() {
		s.replyMap.Delete(uuid)
	}()

	s.cmdCh <- &CmdRequest{
		UUID:     uuid,
		DeviceID: deviceID,
		EventMsg: msg,
	}

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("context done")

	case <-time.After(15 * time.Second):
		return nil, fmt.Errorf("time out")

	case reply := <-replyChan:
		if reply.Error != nil {
			return reply.Reply, fmt.Errorf("error: %w", reply.Error)
		}

		return reply.Reply, nil
	}
}

func (s *ParkDataService) sendCarMeasure(ctx context.Context, deviceID string) error {

	bs, err := proto.Marshal(&pd.ResendMeasures{
		Ok:       util.ToPtr(true),
		From:     pd.SendTo_IOT.Enum(),
		Measures: []string{"all"},
	})
	if err != nil {
		return fmt.Errorf("proto.Marshal error: %w", err)
	}

	msg := &pd.EventMsg{
		Cmd: pd.CmdType_EVENT_RESEND_MEASURES.Enum(),
		Header: &pd.Header{
			TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
			FromSystem:   []pd.Header_SysName{pd.Header_SERVER},
			ToSystem:     pd.Header_VEHICLE.Enum(),
			TraceId:      util.ToPtr(s.genTraceID(deviceID)),
			Uuid:         util.ToPtr(uint64(snow.SnowId())),
		},
		Args: map[string]*pd.EventMsg_MeasureValue{
			"ResendMeasures": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: bs,
				},
			},
		},
	}

	if _, err := s.sendCmdToCar(ctx, deviceID, msg, false); err != nil {
		return fmt.Errorf("sendCmdToCar report measures error: %w", err)
	}

	return nil
}

func (s *ParkDataService) sendCarConfig(ctx context.Context, deviceID string) error {

	var err error
	var qrcodeUser string
	if qrcodeUser, err = s.getCarUserQrcode(deviceID); err != nil {
		return fmt.Errorf("get user qrcode error: %w", err)
	}

	var qrcodeAdmin string
	if qrcodeAdmin, err = s.getCarAdminQrcode(deviceID); err != nil {
		return fmt.Errorf("get admin qrcode error: %w", err)
	}

	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("biz.GetCarByDeviceID error: %w", err)
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, car.ScenicAreaID)
	if err != nil {
		return fmt.Errorf("biz.GetScenicArea error: %w", err)
	}

	var admins []*pd.CarConfig_Admin
	admins = append(admins, &pd.CarConfig_Admin{
		Id:       util.ToPtr(uint32(scenicArea.ID)),
		Nickname: util.ToPtr(scenicArea.Manager),
		Phone:    util.ToPtr(scenicArea.Phone),
	})

	configBs, err := proto.Marshal(&pd.CarConfig{
		QrcodeUser:  util.ToPtr(qrcodeUser),
		QrcodeAdmin: util.ToPtr(qrcodeAdmin),
		Admins:      admins,
	})
	if err != nil {
		return fmt.Errorf("proto.Marshal car config error: %w", err)
	}

	msg := &pd.EventMsg{
		Cmd: pd.CmdType_CMD_UPDATE_CAR_CONFIG.Enum(),
		Header: &pd.Header{
			TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
			FromSystem:   []pd.Header_SysName{pd.Header_SERVER},
			ToSystem:     pd.Header_VEHICLE.Enum(),
			TraceId:      util.ToPtr(s.genTraceID(deviceID)),
			Uuid:         util.ToPtr(uint64(snow.SnowId())),
		},
		Args: map[string]*pd.EventMsg_MeasureValue{
			"CarConfig": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: configBs,
				},
			},
		},
	}

	if _, err := s.sendCmdToCar(ctx, deviceID, msg, false); err != nil {
		return fmt.Errorf("sendCmdToCar CarConfig error: %w", err)
	}

	return nil
}

func (s *ParkDataService) SendFlightRoutes(ctx context.Context, deviceID string) error {
	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("biz.GetCar error: %w", err)

	} else if car.OperationMode != int(fieldtype.CarOperationModel_PublicBus) {
		return nil
	}

	routes, err := s.biz.GetScenicAreaRoutes(ctx, car.ScenicAreaID)
	if err != nil {
		return fmt.Errorf("biz.GetScenicAreaRoutes error: %w", err)

	} else if len(routes) == 0 {
		msg := &pd.EventMsg{
			Cmd: pd.CmdType_CMD_UPDATE_FLIGHT_ROUTES.Enum(),
			Header: &pd.Header{
				TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
				FromSystem:   []pd.Header_SysName{pd.Header_SERVER},
				ToSystem:     pd.Header_CARUI.Enum(),
				TraceId:      util.ToPtr(s.genTraceID(deviceID)),
				Uuid:         util.ToPtr(uint64(snow.SnowId())),
			},
			Args: map[string]*pd.EventMsg_MeasureValue{
				"UpdateFlightRoutes": {
					MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
						BytesValue: []byte{},
					},
				},
			},
		}

		if _, err := s.sendCmdToCar(ctx, deviceID, msg, false); err != nil {
			return fmt.Errorf("sendCmdToCar FlightRoutes error: %w", err)
		}
		return nil
	}

	poiIdsMaps := make(map[int32]struct{})
	for _, route := range routes {
		for _, poiId := range route.PoiIds {
			poiIdsMaps[int32(poiId)] = struct{}{}
		}
	}

	var poiIds []int
	for poiId := range poiIdsMaps {
		poiIds = append(poiIds, int(poiId))
	}
	pois, err := s.biz.GetPoisByIds(ctx, poiIds)
	if err != nil {
		return fmt.Errorf("biz.GetPoisByIds error: %w", err)
	}

	poiMap := make(map[int32]*ent.Poi)
	for _, poi := range pois {
		poiMap[int32(poi.ID)] = poi
	}

	routesPb := &pd.UpdateFlightRoutes{
		Routes: []*pd.Route{},
	}
	for _, route := range routes {
		stops := make([]*pd.Stop, 0, len(route.PoiIds))
		for _, poiId := range route.PoiIds {
			if poi, ok := poiMap[int32(poiId)]; ok {
				stops = append(stops, &pd.Stop{
					Id:       util.ToPtr(int32(poi.ID)),
					Name:     util.ToPtr(poi.Name),
					LatWgs84: util.ToPtr(poi.WgsLat),
					LonWgs84: util.ToPtr(poi.WgsLon),
				})
			}
		}

		var segements []*pd.Path_Segement
		if route.RoutingPath != nil {
			for _, seg := range route.RoutingPath.Segements {
				var points []*pd.Path_Segement_Point
				for _, segPoint := range seg.Points {
					points = append(points, &pd.Path_Segement_Point{
						Lon: &segPoint.Lon,
						Lat: &segPoint.Lat,
					})
				}
				segements = append(segements, &pd.Path_Segement{
					Point: points,
				})
			}
		}

		var paths []*pd.Path
		paths = append(paths, &pd.Path{
			Segement: segements,
		})

		routesPb.Routes = append(routesPb.Routes, &pd.Route{
			Id:    util.ToPtr(int32(route.ID)),
			Name:  util.ToPtr(route.Name),
			Stops: stops,
			Paths: paths,
		})
	}

	routesBs, err := proto.Marshal(routesPb)
	if err != nil {
		return fmt.Errorf("proto.Marshal car config error: %w", err)
	}

	msg := &pd.EventMsg{
		Cmd: pd.CmdType_CMD_UPDATE_FLIGHT_ROUTES.Enum(),
		Header: &pd.Header{
			TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
			FromSystem:   []pd.Header_SysName{pd.Header_SERVER},
			ToSystem:     pd.Header_CARUI.Enum(),
			TraceId:      util.ToPtr(s.genTraceID(deviceID)),
			Uuid:         util.ToPtr(uint64(snow.SnowId())),
		},
		Args: map[string]*pd.EventMsg_MeasureValue{
			"UpdateFlightRoutes": {
				MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
					BytesValue: routesBs,
				},
			},
		},
	}

	if _, err := s.sendCmdToCar(ctx, deviceID, msg, false); err != nil {
		return fmt.Errorf("sendCmdToCar FlightRoutes error: %w", err)
	}

	return nil
}

// sendCarUOC 执行请求命令
func (s *ParkDataService) sendCarUOC(ctx context.Context, deviceID string) error {

	uocData := make(map[string]*pd.EventMsg_MeasureValue)

	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("biz.GetCar error: %w", err)
	}

	var (
		carState    *pd.UOCData_Car_State
		carUseState *pd.UOCData_Car_OperationState
	)

	switch car.State {
	case fieldstate.CarState_Inactivated:
		carState = pd.UOCData_Car_UNREGISTERED.Enum()
	case fieldstate.CarState_OnOperating:
		carState = pd.UOCData_Car_IN_OPERATION.Enum()
	default:
		return fmt.Errorf("unsupport car state %d", car.State)
	}

	switch car.UseState {
	case fieldstate.CarUseState_Idle:
		carUseState = pd.UOCData_Car_IDLE.Enum()
	case fieldstate.CarUseState_Booking:
		carUseState = pd.UOCData_Car_PENDING_USE.Enum()
	case fieldstate.CarUseState_Using:
		carUseState = pd.UOCData_Car_USING_CAR.Enum()
	case fieldstate.CarUseState_Dispatching:
		carUseState = pd.UOCData_Car_DISPATCHING.Enum()
	default:
		return fmt.Errorf("unsupport car use state %d", car.UseState)
	}

	var (
		batteryRemainingSeconds  float64
		batteryRemainingMileages float64
	)
	if car.PowerRemaining > 10 {
		batteryRemainingSeconds = float64(car.PowerRemaining-10) * 275         // 假设每1%电量跑275秒
		batteryRemainingMileages = float64(car.PowerRemaining-10) * 786 / 1000 // 假设每1%电量跑786米(单位km)
	}

	carInfo := &pd.UOCData_Car{
		Id:                       util.ToPtr(int32(car.ID)),
		Name:                     util.ToPtr(car.CarName),
		DeviceId:                 util.ToPtr(car.DeviceID),
		State:                    carState,
		UseState:                 carUseState,
		ActivateTime:             util.ToPtr(car.RegisterTime.Unix()),
		IsOnline:                 util.ToPtr(true),
		SeatNum:                  util.ToPtr(int32(car.Passengers)),
		DispatchMode:             util.ToPtr(int32(car.DispatchScheMode)),
		BatteryRemainingSeconds:  util.ToPtr(batteryRemainingSeconds),
		BatteryRemainingMileages: util.ToPtr(batteryRemainingMileages),
	}
	if car.ExtendYokeeID != nil {
		carDetail, err := s.biz.GetYokeeCarDetail(ctx, car.DeviceID)
		if err != nil {
			return fmt.Errorf("biz.GetYokeeCarDetail error: %w", err)
		}

		if carDetail != nil && time.Since(carDetail.UpdateTime) <= 10*time.Second {
			mper := carDetail.FullLoadEndurance / 100
			// carDetail.MaxSpeed
			sper := carDetail.FullLoadEndurance * 1000 / 100 / 2

			carInfo.IsOnline = util.ToPtr(true)
			carInfo.LonWgs84 = util.ToPtr(carDetail.LonWgs84)
			carInfo.LatWgs84 = util.ToPtr(carDetail.LatWgs84)
			carInfo.BatteryRemainingSeconds = util.ToPtr(carDetail.BatteryPower * sper)
			carInfo.BatteryRemainingMileages = util.ToPtr(carDetail.BatteryPower * mper)

		} else {
			carInfo.IsOnline = util.ToPtr(false)
			carInfo.LonWgs84 = util.ToPtr(float64(0))
			carInfo.LatWgs84 = util.ToPtr(float64(0))
			carInfo.BatteryRemainingSeconds = util.ToPtr(float64(0))
			carInfo.BatteryRemainingMileages = util.ToPtr(float64(0))
		}
	}

	uoc := &pd.UOCData{
		CarInfo: carInfo,
	}

	if car.UseOrderID > 0 {
		// 绑定有订单
		order, err := s.biz.GetOrder(ctx, car.UseOrderID)
		if err != nil {
			return fmt.Errorf("biz.GetOrder error: %w", err)
		}

		user, err := s.biz.GetUser(ctx, int(order.UserId))
		if err != nil {
			return fmt.Errorf("biz.GetUser error: %w", err)
		}

		uoc.UserInfo = &pd.UOCData_User{
			UserId:     util.ToPtr(user.OpenID),
			Username:   util.ToPtr(user.OpenID),
			UserAvatar: util.ToPtr(user.AvatarURL),
		}

		var (
			orderState     *pd.UOCData_Order_OrderState
			emergencyState *pd.UOCData_Order_EmergencyState
		)

		switch order.OrderState {
		case fieldstate.OrderState_PendingDeposit:
			orderState = pd.UOCData_Order_PENDING_DEPOSIT.Enum()
		case fieldstate.OrderState_PendingUseCar:
			orderState = pd.UOCData_Order_PENDING_USE_CAR.Enum()
		case fieldstate.OrderState_UsingCar:
			orderState = pd.UOCData_Order_USING_CAR.Enum()
		case fieldstate.OrderState_PendingPayment:
			orderState = pd.UOCData_Order_PENDING_PAYMENT.Enum()
		case fieldstate.OrderState_PendingRefund:
			orderState = pd.UOCData_Order_PENDING_REFUND.Enum()
		case fieldstate.OrderState_Completed:
			orderState = pd.UOCData_Order_COMPLETED.Enum()
		case fieldstate.OrderState_Cancelled:
			orderState = pd.UOCData_Order_CANCELED.Enum()
		default:
			return fmt.Errorf("unsupport order state %d", order.OrderState)
		}

		switch order.EmergencyState {
		case fieldstate.EmergencyState_No:
			emergencyState = pd.UOCData_Order_NO_SOS.Enum()
		case fieldstate.EmergencyState_Yes:
			emergencyState = pd.UOCData_Order_HAD_SOS.Enum()
		case fieldstate.EmergencyState_Cancel:
			emergencyState = pd.UOCData_Order_SOS_CANCELED.Enum()
		default:
			return fmt.Errorf("unsupport order state %d", order.OrderState)
		}

		uoc.OrderInfo = &pd.UOCData_Order{
			OrderId:           util.ToPtr(order.OrderNo),
			OrderState:        orderState,
			EmergencyState:    emergencyState,
			OrderTimeSecond:   util.ToPtr(float64(order.UseTimeSecond)),
			OrderMileageMeter: util.ToPtr(float64(order.UseMileageMeter)),
			OrderAmount:       util.ToPtr(float64(order.OrderAmount) / 100),
			CreateTime:        util.ToPtr(order.CreateTime.Seconds),
		}
	}

	if car.UseFlightID > 0 {
		flight, err := s.biz.GetCarFlight(ctx, car.UseFlightID)
		if err != nil {
			return fmt.Errorf("biz.GetCarFlight error: %w", err)
		}
		uoc.FlightInfo = &pd.UOCData_Flight{
			Id:            util.ToPtr(flight.Id),
			RouteId:       util.ToPtr(flight.RouteId),
			State:         util.ToPtr(pd.UOCData_Flight_State(flight.State)),
			CurrStopId:    util.ToPtr(flight.CurrStopId),
			CurrStopIndex: util.ToPtr(flight.CurrStopIndex),
		}
	}

	uocBs, err := proto.Marshal(uoc)
	if err != nil {
		return fmt.Errorf("proto.Marshal order error: %w", err)
	}

	uocData["UOCData"] = &pd.EventMsg_MeasureValue{
		MeasureType: &pd.EventMsg_MeasureValue_BytesValue{
			BytesValue: uocBs,
		},
	}

	msg := &pd.EventMsg{
		Cmd: pd.CmdType_EVENT_UPDATE_UOC_DATA.Enum(),
		Header: &pd.Header{
			TimestampSec: util.ToPtr(float64(time.Now().UnixMilli()) / float64(1000)),
			FromSystem:   []pd.Header_SysName{pd.Header_SERVER},
			ToSystem:     pd.Header_VEHICLE.Enum(),
			TraceId:      util.ToPtr(s.genTraceID(deviceID)),
			Uuid:         util.ToPtr(uint64(snow.SnowId())),
		},
		Args: uocData,
	}

	if _, err := s.sendCmdToCar(ctx, deviceID, msg, false); err != nil {
		return fmt.Errorf("sendCmdToCar CarUOC error: %w", err)
	}

	return nil
}

func (s *ParkDataService) getCarUserQrcode(deviceID string) (string, error) {
	car, err := s.biz.GetCarByDeviceID(context.Background(), deviceID)
	if err != nil {
		return "", fmt.Errorf("biz.GetCarByDeviceID error: %w", err)
	}

	return wxapp.QrcodeUser(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": deviceID}), nil
}

func (s *ParkDataService) getCarAdminQrcode(deviceID string) (string, error) {
	car, err := s.biz.GetCarByDeviceID(context.Background(), deviceID)
	if err != nil {
		return "", fmt.Errorf("biz.GetCarByDeviceID error: %w", err)
	}

	return wxapp.QrcodeAdmin(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": deviceID}), nil
}

func (s *ParkDataService) getScenicAreaID(ctx context.Context, deviceID string) (int, error) {
	s.dsaMutux.Lock()
	defer s.dsaMutux.Unlock()

	if scenicAreaID, exists := s.deviceSAMap[deviceID]; exists {
		return scenicAreaID, nil
	}

	car, err := s.biz.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return 0, fmt.Errorf("biz.GetCarByDeviceID %s error: %w", deviceID, err)
	}

	s.deviceSAMap[deviceID] = car.ScenicAreaID

	return s.deviceSAMap[deviceID], nil
}

func (s *ParkDataService) genTraceID(deviceID string) string {
	return fmt.Sprintf("%x", sha1.Sum([]byte("parkdata"+deviceID+time.Now().String())))
}

func (s *ParkDataService) errorf(format string, a ...any) error {
	err := fmt.Errorf(format, a...)
	s.log.Error(err)
	return err
}

func (s *ParkDataService) logSendCmd(deviceID string, emsg *pd.EventMsg) {
	data := make(map[string]any)
	for name, val := range emsg.Args {
		switch val.MeasureType.(type) {
		case *pd.EventMsg_MeasureValue_DoubleValue:
			data[name] = val.GetDoubleValue()
		case *pd.EventMsg_MeasureValue_Int64Value:
			data[name] = val.GetInt64Value()
		case *pd.EventMsg_MeasureValue_StringValue:
			data[name] = val.GetStringValue()
		case *pd.EventMsg_MeasureValue_BytesValue:
			data[name] = val.GetBytesValue()
		}
	}

	bs0, err := json.Marshal(data)
	if err != nil {
		s.log.Errorf("json.Marshal data error2: %v", err)
		return
	}

	s.log.Debugf("send msg: %s %s header: %v data: %s", deviceID, emsg.Cmd.String(), emsg.Header, string(bs0))
}
