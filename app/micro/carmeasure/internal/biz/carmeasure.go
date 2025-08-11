package biz

import (
	"context"
	"errors"
	"fmt"
	"grmicro/app/micro/carmeasure/internal/repo"
	"time"

	"grmicro/pkg/data/database/fieldstate"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

type CarMeasureBiz struct {
	repo repo.ICarMeasureRepo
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

func NewCarMeasureBiz(repo repo.ICarMeasureRepo, logger log.Logger) *CarMeasureBiz {
	return &CarMeasureBiz{repo: repo, log: log.NewHelper(logger)}
}

// isCarIsCarOnlineOnline 车辆是否在线（有效连接）
func (s *CarMeasureBiz) IsCarOnline(ctx context.Context, deviceID string) (bool, error) {
	aliveTime, err := s.repo.GetCarAliveTime(ctx, deviceID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, fmt.Errorf("repo.GetCarAliveTime error: %w", err)
	}

	return time.Since(aliveTime) < 2*time.Second, nil
}

// IsCarConnect
func (biz *CarMeasureBiz) IsCarConnect(ctx context.Context, deviceID string) (bool, error) {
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

// GetMeasure
func (biz *CarMeasureBiz) GetMeasure(ctx context.Context, deviceId string, measureName string) (*zzzv1.CollectData, error) {
	bs, err := biz.repo.GetCarData(ctx, deviceId, measureName)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errc.NewError(errc.CodeCarMeasureNotFound, fmt.Sprintf("car %s measure not found", measureName))
		}
		return nil, fmt.Errorf("biz.GetCarData error: %w", err)
	}

	fmt.Println("GetMeasure bs:", string(bs))
	var fcdata zzzv1.CollectData
	err = util.PrototextUnmarshal(bs, &fcdata)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
	}

	return &fcdata, nil
}

// GetMeasures
func (biz *CarMeasureBiz) GetMeasures(ctx context.Context, deviceID string, keys ...string) (map[string]*zzzv1.CollectData, error) {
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
