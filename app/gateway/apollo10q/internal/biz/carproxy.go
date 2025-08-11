package biz

import (
	"context"
	"errors"
	"fmt"
	repo "grmicro/app/gateway/apollo10q/internal/repo"
	"time"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

type CarProxyBiz struct {
	repo repo.IParkdataRepo
	log  *log.Helper
}
type LogMetric struct {
	Lon             float64
	Lat             float64
	Speed           float64
	Power           float64
	SupportType     int64
	DrivingState    fieldstate.DrivingState
	DrivingStateStr string
}

func NewCarProxyBiz(repo repo.IParkdataRepo, logger log.Logger) *CarProxyBiz {
	return &CarProxyBiz{repo: repo, log: log.NewHelper(logger)}
}

func (b *CarProxyBiz) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return b.repo.GetCarByDeviceID(ctx, deviceId)
}

func (b *CarProxyBiz) AddCarOperationLog(ctx context.Context, operationLog *ent.CarsOperateLog) (*ent.CarsOperateLog, error) {
	return b.repo.AddCarOperationLog(ctx, operationLog)
}

// GetCarData 获取车辆数据
func (b *CarProxyBiz) GetCarData(ctx context.Context, deviceID string, key string) ([]byte, error) {
	return b.repo.GetCarData(ctx, deviceID, key)
}

func (b *CarProxyBiz) GetLogMetric(ctx context.Context, deviceID string) (*LogMetric, error) {

	logMetric := &LogMetric{}

	carDatas, err := b.getCarDatas(ctx, deviceID,
		zzzv1.CollectDataName_Metric_GpsData.String(),
		zzzv1.CollectDataName_Metric_ChassisData.String(),
		zzzv1.CollectDataName_Metric_BatData.String(),
		zzzv1.CollectDataName_Event_VehicleState.String(),
		zzzv1.CollectDataName_Event_AlarmSupport.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("b.getCarDatas error: %w", err)
	}

	for _, val := range carDatas {
		switch fcdata := val.Data.(type) {
		case *zzzv1.CollectData_GpsData:
			if fcdata.GpsData != nil {
				logMetric.Lon = fcdata.GpsData.Longitude
				logMetric.Lat = fcdata.GpsData.Latitude
			}
		case *zzzv1.CollectData_ChassisData:
			if fcdata.ChassisData != nil {
				logMetric.Speed = fcdata.ChassisData.SpeedMps
			}
		case *zzzv1.CollectData_BatData:
			if fcdata.BatData != nil {
				logMetric.Power = fcdata.BatData.Soc
			}
		case *zzzv1.CollectData_VehicleState:
			if fcdata.VehicleState != nil {
				logMetric.DrivingState = fieldstate.DrivingState(fcdata.VehicleState.VehicleState)
				switch logMetric.DrivingState {
				case fieldstate.DrivingState_Bootup:
					logMetric.DrivingStateStr = "启动"
				case fieldstate.DrivingState_Operation_Lock:
					logMetric.DrivingStateStr = "运营锁车"
				case fieldstate.DrivingState_Operation_Manual:
					logMetric.DrivingStateStr = "运营手动"
				case fieldstate.DrivingState_Operation_Auto:
					logMetric.DrivingStateStr = "运营自动"
				case fieldstate.DrivingState_Operation_Fault:
					logMetric.DrivingStateStr = "运营故障"
				case fieldstate.DrivingState_Maintain_Lock:
					logMetric.DrivingStateStr = "维护锁车"
				case fieldstate.DrivingState_Maintain_Manual:
					logMetric.DrivingStateStr = "维护手动"
				case fieldstate.DrivingState_Maintain_Auto:
					logMetric.DrivingStateStr = "维护自动"
				case fieldstate.DrivingState_Maintain_Remote:
					logMetric.DrivingStateStr = "维护远程"
				case fieldstate.DrivingState_Maintain_Fault:
					logMetric.DrivingStateStr = "维护故障"
				default:
					logMetric.DrivingStateStr = "未知"
				}
			}

		case *zzzv1.CollectData_AlarmSupport:
			if fcdata.AlarmSupport != nil {
				logMetric.SupportType = fcdata.AlarmSupport.SupportType
			}
		}
	}

	return logMetric, nil
}

// isCarOnline 车辆是否在线（有效连接）
func (s *CarProxyBiz) IsCarOnline(ctx context.Context, deviceID string) (bool, error) {
	aliveTime, err := s.repo.GetCarAliveTime(ctx, deviceID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, fmt.Errorf("repo.GetCarAliveTime error: %w", err)
	}

	return time.Since(aliveTime) < 2*time.Second, nil
}

func (biz *CarProxyBiz) IsCarConnect(ctx context.Context, deviceID string) (bool, error) {
	isConn, err := biz.repo.CheckCarConnect(ctx, deviceID)
	if err != nil {
		return false, fmt.Errorf("repo.CheckCarConnect error: %w", err)

	} else if !isConn {
		return false, nil
	}

	aliveTime, err := biz.repo.GetCarAliveTime(ctx, deviceID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, fmt.Errorf("repo.GetCarAliveTime error: %w", err)
	}

	return time.Since(aliveTime) < 60*time.Second, nil
}

func (biz *CarProxyBiz) getMeasure(ctx context.Context, deviceId string, measureName string) (*zzzv1.CollectData, error) {
	bs, err := biz.repo.GetCarData(ctx, deviceId, measureName)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errc.NewError(errc.CodeCarMeasureNotFound, fmt.Sprintf("car %s measure not found", measureName))
		}
		return nil, fmt.Errorf("biz.GetCarData error: %w", err)
	}
	var fcdata zzzv1.CollectData
	err = util.PrototextUnmarshal(bs, &fcdata)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
	}

	return &fcdata, nil
}

func (biz *CarProxyBiz) getCarDatas(ctx context.Context, deviceID string, keys ...string) (map[string]*zzzv1.CollectData, error) {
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
