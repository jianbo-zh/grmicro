package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	pd "grmicro/pkg/pb/parkdata/v3"

	parkdatarepo "grmicro/app/gateway/apollo10q/internal/repo"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	"github.com/go-redis/redis/v8"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	authV1 "grmicro/pkg/pb/micro/carauth/v1"

	confV1 "grmicro/pkg/pb/micro/carconfig/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	parkmapV1 "grmicro/pkg/pb/micro/parkmap/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/metadatac"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"

	"google.golang.org/protobuf/proto"
)

var (
	ErrNotFound = errors.New("not found")

	ErrCarIsActivated = errors.New("car is activated")
)

// ParkDataBiz is a Carinfo usecase.
type ParkDataBiz struct {
	appConf *configV1.App

	grpcc grpcc.IClient

	repo parkdatarepo.IParkdataRepo

	log *log.Helper
}

// NewParkDataBiz new a Carinfo usecase.
func NewParkDataBiz(appConf *configV1.App, grpcc grpcc.IClient, repo parkdatarepo.IParkdataRepo, logger log.Logger) *ParkDataBiz {

	biz := &ParkDataBiz{
		appConf: appConf,
		repo:    repo,
		log:     log.NewHelper(logger),
		grpcc:   grpcc,
	}

	if err := biz.init(context.Background()); err != nil {
		panic(fmt.Errorf("parkdataBiz init error: %w", err))
	}

	return biz
}

func (biz *ParkDataBiz) init(ctx context.Context) error {
	// 清除所有车辆链接状态
	if err := biz.repo.ClearCarConnect(ctx); err != nil {
		return fmt.Errorf("repo.ClearCarConnect error: %w", err)
	}
	return nil
}

// OnMeasureConn 处理车辆连接事件
func (biz *ParkDataBiz) OnMeasureConn(ctx context.Context, deviceID string) error {
	// 清除历史指标
	if err := biz.repo.ClearCarDatas(ctx, deviceID); err != nil {
		return fmt.Errorf("repo.ClearCarDatas error: %w", err)
	}

	return nil
}

// OnMeasureDisconn 处理车辆失去连接事件
func (biz *ParkDataBiz) OnMeasureDisconn(ctx context.Context, deviceID string) error {
	// nothing
	return nil
}

// OnCmdConn 处理车辆连接事件
func (biz *ParkDataBiz) OnCmdConn(ctx context.Context, deviceID string) error {
	// 设置车辆在线
	if err := biz.repo.SetCarConnected(ctx, deviceID); err != nil {
		return fmt.Errorf("repo.SetCarConnected error: %w", err)
	}

	return nil
}

// OnCmdDisconn 处理车辆失去连接事件
func (biz *ParkDataBiz) OnCmdDisconn(ctx context.Context, deviceID string) error {
	// 设置车辆离线
	if err := biz.repo.SetCarDisconnected(ctx, deviceID); err != nil {
		return fmt.Errorf("repo.SetCarDisconnected error: %w", err)
	}

	return biz.handleEventCarDisconn(ctx, deviceID)
}

// UpdateCarMapVersion 更新车辆地图版本
func (biz *ParkDataBiz) UpdateCarMapVersion(ctx context.Context, deviceID string, version string) error {
	_, err := biz.repo.UpdateCarMapVersion(ctx, deviceID, version)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarVersion error: %w", err)
	}
	return nil
}

// UpdateCarMapVersion 更新车辆地图版本
func (biz *ParkDataBiz) UpdateCarMapVersionProcess(ctx context.Context, deviceID string, state string, process int, isFinish bool) error {
	_, err := biz.repo.UpdateCarMapVersionProcess(ctx, deviceID, state, process, isFinish)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarMapVersionProcess error: %w", err)
	}
	return nil
}

// UpdateCarMapVersion 更新车辆配置版本
func (biz *ParkDataBiz) UpdateCarConfigProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) error {
	_, err := biz.repo.UpdateCarConfigProcess(ctx, deviceID, uuid, state, process)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarConfigProcess error: %w", err)
	}

	if state == "PROGRESS_SUCCESS" && process == 100 {
		// 进度100%
		download, err := biz.repo.GetCarConfigDownload(ctx, deviceID, uuid)
		if err != nil {
			return fmt.Errorf("repo.GetCarConfigDownload error: %w", err)
		}
		configs, err := biz.repo.GetCarConfigs(ctx, download.ConfigIds)
		if err != nil {
			return fmt.Errorf("repo.GetCarConfigs error: %w", err)
		}
		confCli, err := biz.grpcc.CarConfigClient(ctx)
		if err != nil {
			return fmt.Errorf("biz.GetConfigClient error: %w", err)
		}
		for _, config := range configs {
			_, err = confCli.UpdateConfigStatus(ctx, &confV1.UpdateConfigStatusRequest{
				DeviceId:   deviceID,
				ConfigPath: config.SavePath,
				Version:    config.Version,
				Remark:     config.Remark,
			})
			if err != nil {
				return fmt.Errorf("repo.UpdateCarConfigStatus error: %w", err)
			}
		}
	}
	return nil
}

// UpdateCarData 处理车辆数据
func (biz *ParkDataBiz) UpdateCarData(ctx context.Context, scenicAreaID int, deviceID string, collectData *pd.CollectData) error {

	var (
		err   error
		oldBs []byte
	)

	fdata, err := biz.formatCollectData(collectData)
	if err != nil {
		return fmt.Errorf("biz.formatCollectData error: %w", err)
	}

	// 除 Event_AlarmReport、Event_NearbyPOI 外都保存时序数据库
	if !util.InSlice(fdata.Name, []string{"Event_AlarmReport", "Event_NearbyPOI"}) {
		// todo: collectData 目前保存的原始数据，是否这样？
		_, err = biz.AddMeasureData(ctx, scenicAreaID, deviceID, fdata.GetName(), collectData)
		if err != nil {
			return fmt.Errorf("biz.AddMeasureData %s error: %w", fdata.GetName(), err)
		}

		// 序列化proto数据并缓存起
		bs, err := util.PrototextMarshal(fdata)
		if err != nil {
			return fmt.Errorf("util.PrototextMarshal error: %w", err)
		}

		oldBs, err = biz.repo.GetSetCarData(ctx, deviceID, fdata.GetName(), bs)
		if err != nil {
			return fmt.Errorf("repo.GetSetCarData error: %w", err)
		}
	}

	switch fcdata := fdata.Data.(type) {
	// case "Metric_BatData":
	case *zzzv1.CollectData_BatData:
		batData := fcdata.BatData
		err := biz.handleMetricBatData(ctx, deviceID, batData.GetSoc(), batData.GetVoltage(), batData.GetCurrent(), batData.GetTemp())
		if err != nil {
			return fmt.Errorf("biz.handleMetricBatData error: %w", err)
		}

	// case "Event_NearbyPOI":
	case *zzzv1.CollectData_NearbyPoi:
		nearbyData := fcdata.NearbyPoi
		if nearbyData.PoiInfo != nil {
			var poiids pd.POIReportIds
			err = proto.Unmarshal(nearbyData.PoiInfo, &poiids)
			if err != nil {
				return fmt.Errorf("proto.Unmarshal error: %w", err)
			}

			var pois []cache.PoiDis
			for _, poi := range poiids.Pois {
				pois = append(pois, cache.PoiDis{
					ID:  int(poi.GetId()),
					Dis: float32(poi.GetDis()),
				})
			}
			if len(pois) > 0 {
				if err := biz.handleEventNearbyPOI(ctx, deviceID, pois); err != nil {
					return fmt.Errorf("biz.handleEventNearbyPOI error: %w", err)
				}
			}
		}

	// case "Event_VehicleState":
	case *zzzv1.CollectData_VehicleState:
		vehicleStateData := fcdata.VehicleState
		if err := biz.handleEventVehicleState(ctx, deviceID, int(vehicleStateData.VehicleState)); err != nil {
			return fmt.Errorf("biz.handleEventVehicleState error: %w", err)
		}

	// case "Metric_GpsData":
	case *zzzv1.CollectData_GpsData:
		if len(oldBs) > 0 {
			var ofData zzzv1.CollectData
			err = util.PrototextUnmarshal(oldBs, &ofData)
			if err != nil {
				return fmt.Errorf("proto.Unmarshal error: %w", err)
			}

			oldGpsData := ofData.GetGpsData()
			newGpsData := fcdata.GpsData

			err := biz.handleMetricGpsData(
				ctx,
				deviceID,
				&GpsLoc{WgsLon: oldGpsData.GetLongitude(), WgsLat: oldGpsData.GetLatitude()},
				&GpsLoc{WgsLon: newGpsData.GetLongitude(), WgsLat: newGpsData.GetLatitude()},
			)
			if err != nil {
				return fmt.Errorf("biz.handleMetricGpsData error: %w", err)
			}
		}

	// case "Event_AlarmReport":
	case *zzzv1.CollectData_AlarmReport:
		// 保持告警数据
		data, err := biz.AddAlarmInfo(ctx, scenicAreaID, deviceID, fdata.GetUuid(), fcdata)
		if err != nil {
			return fmt.Errorf("biz.AddAlarmInfo error: %w", err)
		}

		alarmType, _ := data["type"].(string)
		if alarmType == "ALARM_OCCUR" {
			if err = biz.handleAlarmOccur(ctx, deviceID); err != nil {
				return fmt.Errorf("biz.handleAlarmOccur error: %w", err)
			}
		}

	// case "Event_AutoPhase":
	case *zzzv1.CollectData_AutoPhase:
		autoPhaseData := fcdata.AutoPhase
		err = biz.handleEventAutoPhase(ctx, deviceID, autoPhaseData.Phase)
		if err != nil {
			return fmt.Errorf("biz.handleEventAutoPhase error: %w", err)
		}

	// case "Event_CurrentVersion":
	case *zzzv1.CollectData_CurrentVersion:
		cvdata := fcdata.CurrentVersion
		// grui, _ := fdata["gr_ui"].(string)
		// grauto, _ := fdata["gr_auto"].(string)
		// grmanifest, _ := fdata["gr_resource"].(string)

		err = biz.handleCurrentVersion(ctx, deviceID, cvdata.GrAuto, cvdata.GrUi, cvdata.GrResource)
		if err != nil {
			return fmt.Errorf("biz.handleCurrentVersion error: %w", err)
		}

	// case "Event_ResourceProgress":
	case *zzzv1.CollectData_ResourceProgress:
		rpdata := fcdata.ResourceProgress

		state := pd.ProgressType(rpdata.Type)
		progress := rpdata.Progress
		kind := rpdata.Kind
		uuid := rpdata.Uuid

		if kind == nil || *kind == int64(pd.ProgressKind_PROGRESS_KIND_DEFAULT) {
			if uuid == nil {
				// 历史遗留版本
				err = biz.UpdateCarMapVersionProcess(ctx, deviceID, state.String(), int(progress), state == pd.ProgressType_PROGRESS_SUCCESS)
				if err != nil {
					return fmt.Errorf("biz.UpdateCarMapVersionProcess error: %w", err)
				}

			} else {
				err = biz.UpdateCarConfigProcess(ctx, deviceID, *uuid, state.String(), int(progress))
				if err != nil {
					return fmt.Errorf("biz.UpdateCarConfigProcess error: %w", err)
				}
			}

		} else if *kind == int64(pd.ProgressKind_PROGRESS_KIND_LOG) {
			if uuid == nil {
				return fmt.Errorf("Event_ResourceProgress uuid not found")
			}

			err = biz.UpdateCarLogUploadProcess(ctx, deviceID, *uuid, state.String(), int(progress))
			if err != nil {
				return fmt.Errorf("biz.UpdateCarLogUploadProcess error: %w", err)
			}
		}

	case *zzzv1.CollectData_OtaProgress:
		err = biz.handleOtaProgress(ctx, deviceID, fcdata.OtaProgress)
		if err != nil {
			return fmt.Errorf("biz.handleOtaProgress error: %w", err)
		}

		// case "Metric_ChassisData":
		// speedmps := data["speed_mps"].(float64)
		// nothing to do
	}

	return nil
}

func (biz *ParkDataBiz) UpdateCarLogUploadProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) error {
	_, err := biz.repo.UpdateCarLogUploadProcess(ctx, deviceID, uuid, state, process)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarLogUploadProcess error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) AddMeasureData(ctx context.Context, scenicAreaID int, deviceID string, name string, collectData *pd.CollectData) (map[string]any, error) {
	ts := time.Now()
	if collectData.GetUuid() > 0 {
		ts = time.UnixMicro(int64(collectData.GetUuid() / 1000))
	}

	data := map[string]any{
		"uuid0": collectData.GetUuid(),
	}

	for key, val := range collectData.GetData() {
		switch val.MeasureType.(type) {
		case *pd.CollectData_MeasureValue_DoubleValue:
			data[key] = val.GetDoubleValue()
		case *pd.CollectData_MeasureValue_Int64Value:
			data[key] = val.GetInt64Value()
		case *pd.CollectData_MeasureValue_StringValue:
			data[key] = val.GetStringValue()
		case *pd.CollectData_MeasureValue_BytesValue:
			// 忽略bytes数据
		}
	}

	bs0, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("json.Marshal error: %w", err)
	}

	biz.log.Debugf("recv measure: %s %s %s", deviceID, name, string(bs0))

	// 记录时序数据
	tags := map[string]string{"device_id": deviceID, "scenic_area_id": strconv.Itoa(scenicAreaID)}
	err = biz.repo.WriteTimeSeriesData(ctx, name, ts, tags, data)
	if err != nil {
		return nil, fmt.Errorf("repo.WriteTimeSeriesData error: %w", err)
	}

	return data, nil
}

func (biz *ParkDataBiz) AddAlarmInfo(ctx context.Context, scenicAreaID int, deviceID string, uuid uint64, alarmData *zzzv1.CollectData_AlarmReport) (map[string]any, error) {

	var alarmInfo pd.AlarmInfo

	if infoBs := alarmData.AlarmReport.GetAlarmInfo(); len(infoBs) == 0 {
		return nil, fmt.Errorf("collectData alarm_info is empty")

	} else if err := proto.Unmarshal(infoBs, &alarmInfo); err != nil {
		return nil, fmt.Errorf("proto.Unmarshal error: %w", err)
	}

	ts := time.Now()
	if uuid > 0 {
		ts = time.UnixMicro(int64(uuid / 1000))
	}

	data := map[string]any{
		"uuid0":          uuid,
		"id":             alarmInfo.GetId(),
		"associated_ids": alarmInfo.GetAssociatedIds(),
	}

	if alarmInfo.Detail != nil {
		data["module_name"] = alarmInfo.Detail.GetModuleName()
		data["uuid"] = alarmInfo.Detail.GetUuid()
		data["des"] = alarmInfo.Detail.GetDes()

		if alarmInfo.Detail.Type != nil {
			data["type"] = alarmInfo.Detail.Type.String()
		}
		if alarmInfo.Detail.DurationMs != nil {
			data["duration_ms"] = alarmInfo.Detail.GetDurationMs()
		}
		if alarmInfo.Detail.DurationMs != nil {
			data["interval_ms"] = alarmInfo.Detail.GetIntervalMs()
		}
		if alarmInfo.Detail.Level != nil {
			data["level"] = alarmInfo.Detail.Level.String()
		}
		if alarmInfo.Detail.CanIgnore != nil {
			data["can_ignore"] = alarmInfo.Detail.CanIgnore.String()
		}
		if alarmInfo.Detail.EffectState != nil {
			data["effect_state"] = alarmInfo.Detail.EffectState.String()
		}

		if alarmInfo.Detail.GetUuid() > 0 {
			ts = time.UnixMicro(int64(alarmInfo.Detail.GetUuid() / 1000))
		}
	}

	// 记录时序数据
	tags := map[string]string{"device_id": deviceID, "scenic_area_id": strconv.Itoa(scenicAreaID)}
	err := biz.repo.WriteTimeSeriesData(ctx, "car_alarm", ts, tags, data)
	if err != nil {
		return nil, fmt.Errorf("repo.WriteTimeSeriesData error: %w", err)
	}

	if alarmInfo.Detail != nil {
		var aids []int
		for _, id := range alarmInfo.GetAssociatedIds() {
			aids = append(aids, int(id))
		}
		_, err = biz.repo.AddAlarmInfo(ctx, &ent.CarAlarm{
			DeviceID:      deviceID,
			AlarmID:       uint32(alarmInfo.GetId()),
			ModuleName:    alarmInfo.Detail.GetModuleName(),
			Type:          uint32(alarmInfo.Detail.GetType()),
			DurationMs:    uint32(alarmInfo.Detail.GetDurationMs()),
			IntervalMs:    uint32(alarmInfo.Detail.GetIntervalMs()),
			Level:         uint32(alarmInfo.Detail.GetLevel()),
			CanIgnore:     uint32(alarmInfo.Detail.GetCanIgnore()),
			EffectState:   uint32(alarmInfo.Detail.GetEffectState()),
			Desc:          alarmInfo.Detail.GetDes(),
			UUID:          alarmInfo.Detail.GetUuid(),
			AssociatedIds: aids,
		})
		if err != nil {
			return nil, fmt.Errorf("repo.AddAlarmInfo error: %w", err)
		}
	}

	return data, nil
}

// 更新车辆在线
func (biz *ParkDataBiz) UpdateAliveTime(ctx context.Context, deviceID string, aliveTime time.Time) error {
	err := biz.repo.SetCarAliveTime(ctx, deviceID, aliveTime)
	if err != nil {
		return fmt.Errorf("repo.SetCarAliveTime error: %w", err)
	}
	return err
}

func (biz *ParkDataBiz) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	return biz.repo.GetCarByDeviceID(ctx, deviceID)
}

// GetCarMeasureData 获取车辆指标数据
func (biz *ParkDataBiz) GetCarData(ctx context.Context, deviceID string, key string) (*zzzv1.CollectData, error) {
	bs, err := biz.repo.GetCarData(ctx, deviceID, key)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarData error: %w", err)
	}

	var val zzzv1.CollectData
	err = util.PrototextUnmarshal(bs, &val)
	if err != nil {
		return nil, fmt.Errorf("proto.Unmarshal error: %w", err)
	}

	return &val, nil
}

// GetCarMeasureDatas 获取车辆指标数据（多个）
func (biz *ParkDataBiz) GetCarDatas(ctx context.Context, deviceID string, keys ...string) (map[string]*zzzv1.CollectData, error) {
	result, err := biz.repo.GetCarDatas(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarDatas error: %w", err)
	}

	keysMap := make(map[string]struct{})
	for _, key := range keys {
		keysMap[key] = struct{}{}
	}

	datas := make(map[string]*zzzv1.CollectData)
	for key, bs := range result {
		if len(keysMap) > 0 {
			if _, exists := keysMap[key]; !exists {
				continue
			}
		}

		var val zzzv1.CollectData
		if err = util.PrototextUnmarshal(bs, &val); err != nil {
			return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
		}
		datas[key] = &val
	}

	return datas, nil
}

// GetCarMeasureData 获取车辆指标数据
func (biz *ParkDataBiz) GetParkMap(ctx context.Context, deviceID string, version string) (*pd.MapManifest, error) {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}

	gmv, err := biz.grpcc.ParkMapGrpc().GetVersionMap(ctx, &parkmapV1.GetVersionMapRequest{
		ScenicAreaId: int32(car.ScenicAreaID),
		Version:      version,
	})
	if err != nil {
		return nil, err
	}

	return biz.toPdMapManifest(gmv.MapManifest)
}

func (biz *ParkDataBiz) toPdMapManifest(pb *zzzv1.MapManifest) (*pd.MapManifest, error) {
	bs, err := util.PrototextMarshal(pb)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextMarshal error: %w", err)
	}

	var val pd.MapManifest
	err = util.PrototextUnmarshal(bs, &val)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
	}

	return &val, nil
}

// ActivateCar 激活车辆
func (biz *ParkDataBiz) ActivateCar(ctx context.Context, activateCode string) (*ent.Car, error) {
	car, err := biz.repo.GetCarByActivateCode(ctx, activateCode)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if car.State != fieldstate.CarState_Inactivated {
		// 已经激活过了，则只更新时间
		car, err = biz.repo.UpdateCarActivateTime(ctx, car.ID)
		if err != nil {
			return nil, fmt.Errorf("repo.UpdateCarActivateTime error: %w", err)
		}

		return car, nil
	}

	car, err = biz.repo.UpdateCarActivated(ctx, car.ID)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateCarActivated error: %w", err)
	}

	return car, err
}

// GetUser 获取用户信息
func (biz *ParkDataBiz) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return biz.repo.GetUser(ctx, id)
}

// GetScenicArea 获取景区
func (biz *ParkDataBiz) GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error) {
	return biz.repo.GetScenicArea(ctx, scenicAreaID)
}

// GetUser 获取用户信息
func (biz *ParkDataBiz) GetFile(ctx context.Context, id int) (*ent.File, error) {
	return biz.repo.GetFile(ctx, id)
}

// formatCollectData 统一collectdata
func (biz *ParkDataBiz) formatCollectData(cdata *pd.CollectData) (*zzzv1.CollectData, error) {
	data := cdata.GetData()
	if data == nil {
		return nil, fmt.Errorf("collectData.Data is nil")
	}

	switch cdata.GetName() {
	case "Event_AlarmReport":
		alarmInfo, err := biz.getMeasureValueBytes(data, "alarm_info")
		if err != nil {
			return nil, fmt.Errorf("biz.getMeasureValueBytes error: %w", err)
		}

		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_AlarmReport.String(),
			Data: &zzzv1.CollectData_AlarmReport{
				AlarmReport: &zzzv1.CollectData_Event_AlarmReport{
					AlarmInfo: alarmInfo,
				},
			},
		}, nil

	case "Event_AlarmSupport":
		supportType, err := biz.getMeasureValueInt64(data, "support_type")
		if err != nil {
			return nil, fmt.Errorf("biz.getMeasureValueInt64 error: %w", err)
		}
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_AlarmSupport.String(),
			Data: &zzzv1.CollectData_AlarmSupport{
				AlarmSupport: &zzzv1.CollectData_Event_AlarmSupport{
					SupportType: supportType,
				},
			},
		}, nil

	case "Metric_ModuleStatus":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_ModuleStatus.String(),
			Data: &zzzv1.CollectData_ModuleStatus{
				ModuleStatus: &zzzv1.CollectData_Metric_ModuleStatus{
					Camera:        util.IgnoreError(biz.getMeasureValueInt64(data, "Camera")),
					Canbus:        util.IgnoreError(biz.getMeasureValueInt64(data, "Canbus")),
					Communication: util.IgnoreError(biz.getMeasureValueInt64(data, "Communication")),
					Control:       util.IgnoreError(biz.getMeasureValueInt64(data, "Control")),
					Fence:         util.IgnoreError(biz.getMeasureValueInt64(data, "Fence")),
					Gps:           util.IgnoreError(biz.getMeasureValueInt64(data, "Gps")),
					Guardian:      util.IgnoreError(biz.getMeasureValueInt64(data, "Guardian")),
					Lidar:         util.IgnoreError(biz.getMeasureValueInt64(data, "Lidar")),
					Localization:  util.IgnoreError(biz.getMeasureValueInt64(data, "Localization")),
					Perception:    util.IgnoreError(biz.getMeasureValueInt64(data, "Perception")),
					Planning:      util.IgnoreError(biz.getMeasureValueInt64(data, "Planning")),
					Prediction:    util.IgnoreError(biz.getMeasureValueInt64(data, "Prediction")),
					Radar:         util.IgnoreError(biz.getMeasureValueInt64(data, "Radar")),
					Routing:       util.IgnoreError(biz.getMeasureValueInt64(data, "Routing")),
					StateMachine:  util.IgnoreError(biz.getMeasureValueInt64(data, "StateMachine")),
					StaticTf:      util.IgnoreError(biz.getMeasureValueInt64(data, "StaticTf")),
					Worker:        util.IgnoreError(biz.getMeasureValueInt64(data, "Worker")),
				},
			},
		}, nil

	case "Metric_BatData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_BatData.String(),
			Data: &zzzv1.CollectData_BatData{
				BatData: &zzzv1.CollectData_Metric_BatData{
					Soc:     util.IgnoreError(biz.getMeasureValueFloat64(data, "soc")),
					Voltage: util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "voltage")),
					Current: util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "current")),
					Temp:    util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "temp")),
				},
			},
		}, nil

	case "Event_ChassisState":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_ChassisState.String(),
			Data: &zzzv1.CollectData_ChassisState{
				ChassisState: &zzzv1.CollectData_Event_ChassisState{
					Mode: util.IgnoreError(biz.getMeasureValueInt64(data, "mode")),
					Gear: util.IgnoreError(biz.getMeasureValueInt64(data, "gear")),
				},
			},
		}, nil

	case "Event_ChassisError":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_ChassisError.String(),
			Data: &zzzv1.CollectData_ChassisError{
				ChassisError: &zzzv1.CollectData_Event_ChassisError{
					Level:   util.IgnoreError(biz.getMeasureValueInt64(data, "level")),
					ErrCode: util.IgnoreError(biz.getMeasureValueInt64Optional(data, "err_code")),
				},
			},
		}, nil

	case "Event_EmergencyBrake":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_EmergencyBrake.String(),
			Data: &zzzv1.CollectData_EmergencyBrake{
				EmergencyBrake: &zzzv1.CollectData_Event_EmergencyBrake{
					Flag: util.IgnoreError(biz.getMeasureValueInt64(data, "flag")),
				},
			},
		}, nil

	case "Metric_ChassisData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_ChassisData.String(),
			Data: &zzzv1.CollectData_ChassisData{
				ChassisData: &zzzv1.CollectData_Metric_ChassisData{
					SpeedMps:    util.IgnoreError(biz.getMeasureValueFloat64(data, "speed_mps")),
					BrakePct:    util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "brake_pct")),
					SteeringPct: util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "steering_pct")),
					ThrottlePct: util.IgnoreError(biz.getMeasureValueFloat64Optional(data, "throttle_pct")),
				},
			},
		}, nil

	case "Event_CurrentVersion":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_CurrentVersion.String(),
			Data: &zzzv1.CollectData_CurrentVersion{
				CurrentVersion: &zzzv1.CollectData_Event_CurrentVersion{
					GrAuto:     util.IgnoreError(biz.getMeasureValueString(data, "gr_auto")),
					GrUi:       util.IgnoreError(biz.getMeasureValueString(data, "gr_ui")),
					GrResource: util.IgnoreError(biz.getMeasureValueString(data, "gr_resource")),
					GrDlModel:  util.IgnoreError(biz.getMeasureValueStringOptional(data, "gr_dl_model")),
				},
			},
		}, nil

	case "Event_ResourceProgress":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_ResourceProgress.String(),
			Data: &zzzv1.CollectData_ResourceProgress{
				ResourceProgress: &zzzv1.CollectData_Event_ResourceProgress{
					Type:     util.IgnoreError(biz.getMeasureValueInt64(data, "type")),
					Progress: util.IgnoreError(biz.getMeasureValueInt64(data, "progress")),
					Uuid:     util.IgnoreError(biz.getMeasureValueInt64Optional(data, "uuid")),
					Kind:     util.IgnoreError(biz.getMeasureValueInt64Optional(data, "kind")),
				},
			},
		}, nil

	case "Metric_GpsData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_GpsData.String(),
			Data: &zzzv1.CollectData_GpsData{
				GpsData: &zzzv1.CollectData_Metric_GpsData{
					Latitude:  util.IgnoreError(biz.getMeasureValueFloat64(data, "latitude")),
					Longitude: util.IgnoreError(biz.getMeasureValueFloat64(data, "longitude")),
					Altitude:  util.IgnoreError(biz.getMeasureValueFloat64(data, "altitude")),
				},
			},
		}, nil

	case "Metric_GpsStatus":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_GpsStatus.String(),
			Data: &zzzv1.CollectData_GpsStatus{
				GpsStatus: &zzzv1.CollectData_Metric_GpsStatus{
					SatsUseNum: util.IgnoreError(biz.getMeasureValueInt64(data, "sats_use_num")),
					DiffAge:    util.IgnoreError(biz.getMeasureValueInt64(data, "diff_age")),
				},
			},
		}, nil

	case "Event_SolType":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_SolType.String(),
			Data: &zzzv1.CollectData_SolType{
				SolType: &zzzv1.CollectData_Event_SolType{
					SolState: util.IgnoreError(biz.getMeasureValueInt64(data, "sol_state")),
					SolType:  util.IgnoreError(biz.getMeasureValueInt64(data, "sol_type")),
				},
			},
		}, nil

	case "Metric_GuardianData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_GuardianData.String(),
			Data: &zzzv1.CollectData_GuardianData{
				GuardianData: &zzzv1.CollectData_Metric_GuardianData{
					LimitSpeedForward: util.IgnoreError(biz.getMeasureValueFloat64(data, "limit_speed_forward")),
					LimitSpeedReverse: util.IgnoreError(biz.getMeasureValueFloat64(data, "limit_speed_reverse")),
				},
			},
		}, nil

	case "Event_GuardianStatus":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_GuardianStatus.String(),
			Data: &zzzv1.CollectData_GuardianStatus{
				GuardianStatus: &zzzv1.CollectData_Event_GuardianStatus{
					EnableFence:    util.IgnoreError(biz.getMeasureValueInt64(data, "enable_fence")),
					EnableGuardian: util.IgnoreError(biz.getMeasureValueInt64(data, "enable_guardian")),
				},
			},
		}, nil

	case "Metric_FenceData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_FenceData.String(),
			Data: &zzzv1.CollectData_FenceData{
				FenceData: &zzzv1.CollectData_Metric_FenceData{
					FenceLimitSpeedForward: util.IgnoreError(biz.getMeasureValueFloat64(data, "fence_limit_speed_forward")),
					FenceLimitSpeedReverse: util.IgnoreError(biz.getMeasureValueFloat64(data, "fence_limit_speed_reverse")),
					InterveneDistance:      util.IgnoreError(biz.getMeasureValueFloat64(data, "intervene_distance")),
				},
			},
		}, nil

	case "Event_Voice_Announcements":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_VoiceAnnouncements.String(),
			Data: &zzzv1.CollectData_VoiceAnnouncements{
				VoiceAnnouncements: &zzzv1.CollectData_Event_VoiceAnnouncements{
					VoiceBroadcastType: util.IgnoreError(biz.getMeasureValueInt64(data, "Voice_Broadcast_Type")),
				},
			},
		}, nil

	case "Metric_FenceId":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_FenceId.String(),
			Data: &zzzv1.CollectData_FenceId{
				FenceId: &zzzv1.CollectData_Metric_FenceId{
					StartFenceId: util.IgnoreError(biz.getMeasureValueString(data, "start_fence_id")),
					EndFenceId:   util.IgnoreError(biz.getMeasureValueString(data, "end_fence_id")),
				},
			},
		}, nil

	case "Metric_UltrasonicData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_UltrasonicData.String(),
			Data: &zzzv1.CollectData_UltrasonicData{
				UltrasonicData: &zzzv1.CollectData_Metric_UltrasonicData{
					FrontRightDistance:   util.IgnoreError(biz.getMeasureValueFloat64(data, "front_right_distance")),
					FrontLeftDistance:    util.IgnoreError(biz.getMeasureValueFloat64(data, "front_left_distance")),
					FrontCentralDistance: util.IgnoreError(biz.getMeasureValueFloat64(data, "front_central_distance")),
					BackRightDistance:    util.IgnoreError(biz.getMeasureValueFloat64(data, "back_right_distance")),
					BackLeftDistance:     util.IgnoreError(biz.getMeasureValueFloat64(data, "back_left_distance")),
					BackCentralDistance:  util.IgnoreError(biz.getMeasureValueFloat64(data, "back_central_distance")),
				},
			},
		}, nil

	case "Metric_LocalizationData":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_LocalizationData.String(),
			Data: &zzzv1.CollectData_LocalizationData{
				LocalizationData: &zzzv1.CollectData_Metric_LocalizationData{
					Heading: util.IgnoreError(biz.getMeasureValueFloat64(data, "heading")),
					PosX:    util.IgnoreError(biz.getMeasureValueFloat64(data, "pos_x")),
					PosY:    util.IgnoreError(biz.getMeasureValueFloat64(data, "pos_y")),
					PosZ:    util.IgnoreError(biz.getMeasureValueFloat64(data, "pos_z")),
				},
			},
		}, nil

	case "Event_PInCarDetect":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_PInCarDetect.String(),
			Data: &zzzv1.CollectData_PinCarDetect{
				PinCarDetect: &zzzv1.CollectData_Event_PInCarDetect{
					CarinRes: util.IgnoreError(biz.getMeasureValueInt64(data, "carin_res")),
				},
			},
		}, nil

	case "Metric_PerceptionObstacles":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Metric_PerceptionObstacles.String(),
			Data: &zzzv1.CollectData_PerceptionObstacles{
				PerceptionObstacles: &zzzv1.CollectData_Metric_PerceptionObstacles{
					Type: util.IgnoreError(biz.getMeasureValueInt64(data, "type")),
					SpdX: util.IgnoreError(biz.getMeasureValueFloat64(data, "spd_x")),
					SpdY: util.IgnoreError(biz.getMeasureValueFloat64(data, "spd_y")),
					SpdZ: util.IgnoreError(biz.getMeasureValueFloat64(data, "spd_z")),
					Px:   util.IgnoreError(biz.getMeasureValueFloat64(data, "p_x")),
					Py:   util.IgnoreError(biz.getMeasureValueFloat64(data, "p_y")),
					Pz:   util.IgnoreError(biz.getMeasureValueFloat64(data, "p_z")),
					DirX: util.IgnoreError(biz.getMeasureValueFloat64(data, "dir_x")),
					DirY: util.IgnoreError(biz.getMeasureValueFloat64(data, "dir_y")),
					DirZ: util.IgnoreError(biz.getMeasureValueFloat64(data, "dir_z")),
				},
			},
		}, nil

	case "Event_LocatedType":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_LocatedType.String(),
			Data: &zzzv1.CollectData_LocatedType{
				LocatedType: &zzzv1.CollectData_Event_LocatedType{
					LocatedType: util.IgnoreError(biz.getMeasureValueInt64(data, "locatedtype")),
				},
			},
		}, nil

	case "Event_AutoPhase":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_AutoPhase.String(),
			Data: &zzzv1.CollectData_AutoPhase{
				AutoPhase: &zzzv1.CollectData_Event_AutoPhase{
					Phase: util.IgnoreError(biz.getMeasureValueInt64(data, "phase")),
				},
			},
		}, nil

	case "Event_VehicleState":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_VehicleState.String(),
			Data: &zzzv1.CollectData_VehicleState{
				VehicleState: &zzzv1.CollectData_Event_VehicleState{
					VehicleState: util.IgnoreError(biz.getMeasureValueInt64(data, "vehicle_state")),
				},
			},
		}, nil

	case "Event_PowerOn":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_PowerOn.String(),
			Data: &zzzv1.CollectData_PowerOn{
				PowerOn: &zzzv1.CollectData_Event_PowerOn{
					NowOntime:  util.IgnoreError(biz.getMeasureValueInt64(data, "now_ontime")),
					LastUptime: util.IgnoreError(biz.getMeasureValueInt64(data, "last_uptime")),
					LastOntime: util.IgnoreError(biz.getMeasureValueInt64Optional(data, "last_ontime")),
				},
			},
		}, nil

	case "Metric_SysInfo":
		// modulename 区分哪个设备
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       fmt.Sprintf("%s_%s", zzzv1.CollectDataName_Metric_SysInfo.String(), cdata.GetModuleName()),
			Data: &zzzv1.CollectData_SysInfo{
				SysInfo: &zzzv1.CollectData_Metric_SysInfo{
					CpuLoad:      util.IgnoreError(biz.getMeasureValueFloat64(data, "cpu_load")),
					CpuTemp:      util.IgnoreError(biz.getMeasureValueFloat64(data, "cpu_temp")),
					CpuUsage:     util.IgnoreError(biz.getMeasureValueFloat64(data, "cpu_usage")),
					DataBoxTotal: util.IgnoreError(biz.getMeasureValueFloat64(data, "data_box_total")),
					DataBoxUsage: util.IgnoreError(biz.getMeasureValueFloat64(data, "data_box_usage")),
					DiskLoad:     util.IgnoreError(biz.getMeasureValueFloat64(data, "disk_load")),
					GpuTemp:      util.IgnoreError(biz.getMeasureValueFloat64(data, "gpu_temp")),
					GpuUsage:     util.IgnoreError(biz.getMeasureValueFloat64(data, "gpu_usage")),
					MemTotal:     util.IgnoreError(biz.getMeasureValueFloat64(data, "mem_total")),
					MemUsage:     util.IgnoreError(biz.getMeasureValueFloat64(data, "mem_usage")),
				},
			},
		}, nil

	case "Event_NearbyPOI":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_NearbyPOI.String(),
			Data: &zzzv1.CollectData_NearbyPoi{
				NearbyPoi: &zzzv1.CollectData_Event_NearbyPOI{
					PoiInfo: util.IgnoreError(biz.getMeasureValueBytes(data, "poi_info")),
				},
			},
		}, nil

	case "Event_UOCState":
		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_UOCState.String(),
			Data: &zzzv1.CollectData_UocState{
				UocState: &zzzv1.CollectData_Event_UOCState{},
			},
		}, nil

	case "Event_OTAProgress":
		progressBs, err := biz.getMeasureValueBytes(data, "ota_progress")
		if err != nil {
			return nil, fmt.Errorf("biz.getMeasureValueBytes error: %w", err)
		}

		var pdOP pd.OTAProgress
		err = proto.Unmarshal(progressBs, &pdOP)
		if err != nil {
			return nil, fmt.Errorf("proto.Unmarshal error: %w", err)
		}

		var pkgProgress []*zzzv1.OTAProgress_PkgProgress
		for _, pkg := range pdOP.GetProgress() {
			var pkgOtaStage zzzv1.OTAProgress_PkgProgress_OTAStage
			switch pkg.GetOtaStage() {
			case pd.PkgProgress_UPGRADING:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_UPGRADING
			case pd.PkgProgress_UPGRADE_SUCCESS:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_UPGRADE_SUCCESS
			case pd.PkgProgress_ROLLBACK_SUCCESS:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_ROLLBACK_SUCCESS
			case pd.PkgProgress_ROLLBACK_FAILED:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_ROLLBACK_FAILED
			case pd.PkgProgress_DOWNLOAD_FAILED:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_DOWNLOAD_FAILED
			case pd.PkgProgress_ROLLING_BACK:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_ROLLING_BACK
			case pd.PkgProgress_DOWNLOADING:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_DOWNLOADING
			case pd.PkgProgress_UPGRADE_FAILED:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_UPGRADE_FAILED
			case pd.PkgProgress_RESTART_CHECKING:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_RESTART_CHECKING
			case pd.PkgProgress_CHECK_SUCCESS:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_CHECK_SUCCESS
			default:
				pkgOtaStage = zzzv1.OTAProgress_PkgProgress_UNKNOWN
			}
			pkgProgress = append(pkgProgress, &zzzv1.OTAProgress_PkgProgress{
				PkgName:  pkg.GetPkgName(),
				Stage:    pkgOtaStage.String(),
				Progress: pkg.GetProgress(),
				OtaStage: pkgOtaStage,
			})
		}

		otaProgress := &zzzv1.OTAProgress{
			Uuid:      pdOP.GetUuid(),
			Progress:  pkgProgress,
			Completed: pdOP.GetCompleted(),
		}

		return &zzzv1.CollectData{
			ModuleName: cdata.GetModuleName(),
			Uuid:       cdata.GetUuid(),
			Name:       zzzv1.CollectDataName_Event_OTAProgress.String(),
			Data: &zzzv1.CollectData_OtaProgress{
				OtaProgress: otaProgress,
			},
		}, nil

	default:
		return nil, fmt.Errorf("unknow collect data name %s", cdata.GetName())
	}
}

func (biz *ParkDataBiz) getMeasureValueInt64(data map[string]*pd.CollectData_MeasureValue, key string) (int64, error) {
	val, exists := data[key]
	if !exists {
		return 0, fmt.Errorf("collect data key %s not found", key)
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_Int64Value:
		return val.GetInt64Value(), nil
	default:
		return 0, fmt.Errorf("collect data key %s val not int64 type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueInt64Optional(data map[string]*pd.CollectData_MeasureValue, key string) (*int64, error) {
	val, exists := data[key]
	if !exists {
		return nil, nil
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_Int64Value:
		iv := val.GetInt64Value()
		return &iv, nil
	default:
		return nil, fmt.Errorf("collect data key %s val not int64 type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueFloat64(data map[string]*pd.CollectData_MeasureValue, key string) (float64, error) {
	val, exists := data[key]
	if !exists {
		return 0, fmt.Errorf("collect data key %s not found", key)
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_DoubleValue:
		return val.GetDoubleValue(), nil
	default:
		return 0, fmt.Errorf("collect data key %s val not double type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueFloat64Optional(data map[string]*pd.CollectData_MeasureValue, key string) (*float64, error) {
	val, exists := data[key]
	if !exists {
		return nil, nil
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_DoubleValue:
		fv := val.GetDoubleValue()
		return &fv, nil
	default:
		return nil, fmt.Errorf("collect data key %s val not double type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueString(data map[string]*pd.CollectData_MeasureValue, key string) (string, error) {
	val, exists := data[key]
	if !exists {
		return "", fmt.Errorf("collect data key %s not found", key)
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_StringValue:
		return val.GetStringValue(), nil
	default:
		return "", fmt.Errorf("collect data key %s val not string type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueStringOptional(data map[string]*pd.CollectData_MeasureValue, key string) (*string, error) {
	val, exists := data[key]
	if !exists {
		return nil, nil
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_StringValue:
		sv := val.GetStringValue()
		return &sv, nil
	default:
		return nil, fmt.Errorf("collect data key %s val not string type", key)
	}
}

func (biz *ParkDataBiz) getMeasureValueBytes(data map[string]*pd.CollectData_MeasureValue, key string) ([]byte, error) {
	val, exists := data[key]
	if !exists {
		return nil, fmt.Errorf("collect data key %s not found", key)
	}

	switch val.MeasureType.(type) {
	case *pd.CollectData_MeasureValue_BytesValue:
		return val.GetBytesValue(), nil
	default:
		return nil, fmt.Errorf("collect data key %s val not bytes type", key)
	}
}

func (s *ParkDataBiz) CheckAuth(ctx context.Context, operator *zzzv1.Operator, deviceId string, action zzzv1.Action) error {
	reply, err := s.grpcc.CarAuthGrpc().CheckAuth(ctx, &authV1.CheckAuthRequest{
		User:     operator,
		DeviceId: deviceId,
		Action:   action,
	})
	if err != nil {
		return fmt.Errorf("carAuthClient.CheckAuth error: %w", errc.FromGrpcServiceError(err))
	}

	if !reply.IsPermission {
		return errc.NewError(errc.CodeUserNoAuth, "no permission")
	}

	return nil
}

func (biz *ParkDataBiz) HandleCmdReturnCar(ctx context.Context, orderNo string) error {

	order, err := biz.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderNo: orderNo,
	})
	if err != nil {
		return fmt.Errorf("grpc.GetOrder error: %w", err)
	}

	ctxg := metadatac.WithOperator(ctx, &zzzv1.Operator{
		Origin: zzzv1.Operator_ORIGIN_CARUI,
		Role:   zzzv1.Operator_ROLE_USER,
		UserId: order.UserId,
	})
	_, err = biz.grpcc.CarOrderGrpc().FinishOrder(ctxg, &orderV1.FinishOrderRequest{
		OrderId: order.Id,
		Remark:  "用户还车，结束订单（车端）",
	})
	if err != nil {
		return fmt.Errorf("grpc.FinishOrder error: %w", err)
	}

	return nil
}

func (biz *ParkDataBiz) HandleCmdSendSos(ctx context.Context, orderId int, isEmitSOS bool) error {

	order, err := biz.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(orderId),
	})
	if err != nil {
		return fmt.Errorf("grpc.GetOrder error: %w", err)
	}

	ctxg := metadatac.WithOperator(ctx, &zzzv1.Operator{
		Origin: zzzv1.Operator_ORIGIN_CARUI,
		Role:   zzzv1.Operator_ROLE_USER,
		UserId: order.UserId,
	})

	if isEmitSOS {
		if _, err := biz.grpcc.CarOrderGrpc().EmitSOSEvent(ctxg, &orderV1.EmitSOSEventRequest{
			OrderId: int32(orderId),
		}); err != nil {
			return fmt.Errorf("grpc.EmitSOSEvent error: %w", err)
		}
	} else {
		if _, err := biz.grpcc.CarOrderGrpc().CancelSOSEvent(ctxg, &orderV1.CancelSOSEventRequest{
			OrderId: int32(orderId),
		}); err != nil {
			return fmt.Errorf("grpc.CancelSOSEvent error: %w", err)
		}
	}

	return nil
}

func (biz *ParkDataBiz) GetOrder(ctx context.Context, orderId int) (*orderV1.Order, error) {
	order, err := biz.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(orderId),
	})
	if err != nil {
		return nil, fmt.Errorf("orderCli.GetOrder error: %w", err)
	}

	return order, nil
}

func (biz *ParkDataBiz) UpdateCarProxyId(ctx context.Context, deviceId string, carproxyId string) (int, error) {
	return biz.repo.UpdateCarProxyId(ctx, deviceId, carproxyId)
}

func (biz *ParkDataBiz) GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error) {
	routes, err := biz.repo.GetScenicAreaRoutes(ctx, scenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreaRoutes error: %w", err)
	}
	return routes, nil
}

func (biz *ParkDataBiz) GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error) {
	pois, err := biz.repo.GetPoisByIds(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPoisByIds error: %w", err)
	}
	return pois, nil
}

func (biz *ParkDataBiz) HandleCmdAddFlightTask(ctx context.Context, deviceId string, routeId int) (int, error) {
	flight, err := biz.grpcc.CarFlightGrpc().CreateFlight(ctx, &carflightV1.CreateFlightRequest{
		DeviceId: deviceId,
		RouteId:  int32(routeId),
	})
	if err != nil {
		return 0, fmt.Errorf("grpc.CreateFlight error: %w", err)
	}

	return int(flight.Id), nil
}

func (biz *ParkDataBiz) HandleCmdStartFlightTask(ctx context.Context, deviceId string, flightId int) error {
	_, err := biz.grpcc.CarFlightGrpc().StartFlight(ctx, &carflightV1.StartFlightRequest{
		DeviceId: deviceId,
		FlightId: int32(flightId),
	})
	if err != nil {
		return fmt.Errorf("grpc.StartFlight error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) HandleCmdEndFlightTask(ctx context.Context, deviceId string, flightId int) error {
	_, err := biz.grpcc.CarFlightGrpc().EndFlight(ctx, &carflightV1.EndFlightRequest{
		DeviceId: deviceId,
		FlightId: int32(flightId),
	})
	if err != nil {
		return fmt.Errorf("grpc.EndFlight error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) HandleCmdContinueFlightTask(ctx context.Context, deviceId string, flightId int) error {
	_, err := biz.grpcc.CarFlightGrpc().KeepDriving(ctx, &carflightV1.KeepDrivingRequest{
		DeviceId: deviceId,
		FlightId: int32(flightId),
	})
	if err != nil {
		return fmt.Errorf("grpc.KeepDriving error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) HandleCmdTempParking(ctx context.Context, deviceId string) error {
	_, err := biz.grpcc.CarFlightGrpc().TempParking(ctx, &carflightV1.TempParkingRequest{
		DeviceId: deviceId,
	})
	if err != nil {
		return fmt.Errorf("grpc.TempParking error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) HandleUpdateFlightSeatTable(ctx context.Context, deviceId string, flightId int, seatTable []bool) error {
	_, err := biz.grpcc.CarFlightGrpc().UpdateFlightSeatTable(ctx, &carflightV1.UpdateFlightSeatTableRequest{
		FlightId:  int32(flightId),
		DeviceId:  deviceId,
		SeatTable: seatTable,
	})
	if err != nil {
		return fmt.Errorf("grpc.UpdateFlightSeatTable error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) HandleEventArrivalStop(ctx context.Context, deviceId string, flightId int, stopId int) error {
	_, err := biz.grpcc.CarFlightGrpc().ArrivalStop(ctx, &carflightV1.ArrivalStopRequest{
		DeviceId: deviceId,
		FlightId: int32(flightId),
		StopId:   int32(stopId),
	})
	if err != nil {
		return fmt.Errorf("grpc.ArrivalStop error: %w", err)
	}
	return nil
}

func (biz *ParkDataBiz) GetYokeeCarDetail(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error) {
	detail, err := biz.repo.GetYokeeCarDetail(ctx, deviceId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("repo.GetYokeeCarDetail error: %w", err)
	}
	return detail, nil
}

func (biz *ParkDataBiz) GetCarExtendYokee(ctx context.Context, extendYokeeId int) (*ent.CarExtendYokee, error) {
	return biz.repo.GetCarExtendYokee(ctx, extendYokeeId)
}

func (biz *ParkDataBiz) GetCarFlight(ctx context.Context, flightId int) (*carflightV1.Flight, error) {
	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: int32(flightId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
	}
	return flight, nil
}
