package biz

import (
	"context"
	"errors"
	"fmt"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/fieldstate"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	dispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	carotaV1 "grmicro/pkg/pb/micro/carota/v1"

	"time"

	"grmicro/pkg/libs/util/lonlat"

	"github.com/go-redis/redis/v8"
)

type CarDrivingStateTime struct {
	DrivingState      int
	DrivingStateTime  time.Time
	DrivingStateValid bool
}

func (biz *ParkDataBiz) handleEventCarDisconn(ctx context.Context, deviceID string) error {
	// 处理订单相关
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}

	// 更新车辆状态时间为零值
	_, err = biz.repo.UpdateCarDrivingStateInvalid(ctx, car.ID)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarDrivingState error: %w", err)
	}

	// 车辆统计
	if err = biz.handleCarStateCumulative(ctx, car.ID, car.DeviceID, 0, time.Now()); err != nil {
		biz.log.Errorf("biz.handleCarStateCumulative error: %v", err)
	}

	// 订单处理
	if car.UseOrderID > 0 {
		order, err := biz.repo.GetOrder(ctx, car.UseOrderID)
		if err != nil {
			return fmt.Errorf("repo.GetOrder error: %w", err)

		} else if order.OrderState != fieldstate.OrderState_PendingUseCar && order.OrderState != fieldstate.OrderState_UsingCar {
			// 订单非进行中，则退出
			return nil
		}

		billing, err := biz.repo.GetOrderBillingByOrderID(ctx, car.UseOrderID)
		if err != nil {
			return fmt.Errorf("repo.GetOrderBilling error: %w", err)
		}

		if !billing.StartTime.IsZero() {
			// 暂停计费
			incrSec := time.Since(billing.StartTime).Seconds()
			_, err := biz.repo.UpdateOrderBillingStop(ctx, billing.ID, incrSec)
			if err != nil {
				return fmt.Errorf("repo.UpdateOrderBillingStop error: %w", err)
			}
		}
	}

	return nil
}

// handleVehicleStateEvent
func (biz *ParkDataBiz) handleEventVehicleState(ctx context.Context, deviceID string, drivingState int) error {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}

	_, err = biz.repo.UpdateCarDrivingState(ctx, car.ID, int(drivingState))
	if err != nil {
		return fmt.Errorf("repo.UpdateCarDrivingState error: %w", err)
	}

	// 更新车辆状态及车辆统计
	if err = biz.handleCarStateCumulative(ctx, car.ID, car.DeviceID, drivingState, time.Now()); err != nil {
		biz.log.Errorf("biz.handleCarStateCumulative error: %v", err)
	}

	// 处理订单相关
	if car.UseOrderID > 0 {
		order, err := biz.repo.GetOrder(ctx, car.UseOrderID)
		if err != nil {
			return fmt.Errorf("repo.GetOrder error: %w", err)

		} else if order.OrderState != fieldstate.OrderState_PendingUseCar && order.OrderState != fieldstate.OrderState_UsingCar {
			// 订单非进行中，则退出
			return nil
		}

		billing, err := biz.repo.GetOrderBillingByOrderID(ctx, car.UseOrderID)
		if err != nil {
			return fmt.Errorf("repo.GetOrderBilling error: %w", err)
		}

		if database.IsDrivingStateFault(drivingState) || database.IsDrivingStateMaintain(drivingState) {
			// 故障状态或运维模式，如果开始计费了则停止计费
			if !billing.StartTime.IsZero() {
				// 暂停计费
				incrSec := time.Since(billing.StartTime).Seconds()
				_, err := biz.repo.UpdateOrderBillingStop(ctx, billing.ID, incrSec)
				if err != nil {
					return fmt.Errorf("repo.UpdateOrderBillingStop error: %w", err)
				}
			}

		} else if database.IsDrivingStateOperation(drivingState) {
			// 正常运营状态，如果停止了计费，则重新开始计费
			if billing.StartTime.IsZero() {
				// 启动计费
				_, err := biz.repo.UpdateOrderBillingStart(ctx, billing.ID)
				if err != nil {
					return fmt.Errorf("repo.UpdateOrderBillingStart error: %w", err)
				}
			}

		}
	}

	return nil
}

// handleMetricBatData
func (biz *ParkDataBiz) handleMetricBatData(ctx context.Context, deviceID string, soc, voltage, current, temp float64) error {
	_, err := biz.repo.UpdateCarPowerRemaining(ctx, deviceID, int(soc))
	if err != nil {
		return fmt.Errorf("repo.UpdateCarPowerRemaining error: %w", err)
	}

	return nil
}

// handleEventNearbyPOI
func (biz *ParkDataBiz) handleEventNearbyPOI(ctx context.Context, deviceID string, pois []cache.PoiDis) error {
	err := biz.repo.AddNearbyPOI(ctx, deviceID, pois)
	if err != nil {
		return fmt.Errorf("repo.AddNearbyPOI error: %w", err)
	}
	return nil
}

// handleEventAutoPhase
func (biz *ParkDataBiz) handleEventAutoPhase(ctx context.Context, deviceID string, autoPhase int64) error {
	// start、driving、stop、arrived（1,2,3,4）
	switch autoPhase {
	case 4:
		go func() {
			err := biz.handleEventAutoPhaseFinish(ctx, deviceID)
			if err != nil {
				biz.log.Errorf("biz.handleEventAutoPhaseFinish error: %w", err)
			}
		}()
	}

	return nil
}

// handleEventAutoPhaseFinish
func (biz *ParkDataBiz) handleEventAutoPhaseFinish(ctx context.Context, deviceID string) error {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}
	if car.DispatchTaskID > 0 {
		_, err = biz.grpcc.CarDispatchGrpc().FinishScheTask(ctx, &dispatchV1.FinishScheTaskRequest{CarId: int32(car.ID)})
		if err != nil {
			return fmt.Errorf("grpc.FinishScheTask error: %w", err)
		}
	}
	return nil
}

// handleMetricGpsData
func (biz *ParkDataBiz) handleMetricGpsData(ctx context.Context, deviceID string, oldLoc *GpsLoc, newLoc *GpsLoc) error {
	if oldLoc == nil || newLoc == nil {
		return nil
	}

	distance := lonlat.GpsDistance(oldLoc.WgsLat, oldLoc.WgsLon, newLoc.WgsLat, newLoc.WgsLon)
	if distance <= 0 {
		return nil
	}

	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	} else if database.IsDrivingStateLock(car.DrivingState) ||
		database.IsDrivingStateFault(car.DrivingState) ||
		database.IsDrivingStateBootup(car.DrivingState) {
		// 锁车或故障，则不继续处理
		return nil
	}

	// 车辆里程统计
	if err = biz.handleCarStatsMileage(ctx, car.ID, car.DeviceID, car.DrivingState, distance); err != nil {
		biz.log.Errorf("biz.handleCarStatsMileage error: %v", err)
	}

	// 订单统计
	if car.UseOrderID <= 0 || !database.IsDrivingStateOperation(car.DrivingState) {
		// 非正常的运营态
		return nil
	}

	order, err := biz.repo.GetOrder(ctx, car.UseOrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.OrderState != fieldstate.OrderState_PendingUseCar && order.OrderState != fieldstate.OrderState_UsingCar {
		// 订单非进行中，则退出
		return nil
	}

	billing, err := biz.repo.GetOrderBillingByOrderID(ctx, car.UseOrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderBillingByOrderID error: %w", err)
	}

	if _, err = biz.repo.IncrOrderBillingMeter(ctx, billing.ID, distance); err != nil {
		return fmt.Errorf("repo.IncrOrderBillingMeter error: %w", err)
	}
	return nil
}

// handleAlertData 处理告警信息
func (biz *ParkDataBiz) handleAlarmOccur(ctx context.Context, deviceID string) error {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

	}

	return biz.repo.IncrCarCumulativeAlarm(ctx, car.ID, car.DeviceID, 1)
}

// handleCurrentVersion 处理当前版本信息
func (biz *ParkDataBiz) handleCurrentVersion(ctx context.Context, deviceID string, grauto string, grui string, grmanifest string) error {
	_, err := biz.repo.UpdateCarVersion(ctx, deviceID, grauto, grui, grmanifest)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarMapVersion error: %w", err)
	}
	return nil
}

// handleCarStateCumulative
func (biz *ParkDataBiz) handleCarStateCumulative(ctx context.Context, carID int, deviceID string, drivingState int, ctime time.Time) error {

	if drivingState > 0 {
		// 累积状态次数
		if err := biz.repo.IncrCarCumulativeTimes(ctx, carID, deviceID, fieldstate.DrivingState(drivingState), 1); err != nil {
			return fmt.Errorf("repo.IncrCarCumulativeTimes error: %w", err)
		}
	}

	// 累积状态时间
	oldCarState, err := biz.repo.GetCarState(ctx, deviceID)
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return fmt.Errorf("repo.GetCarState error: %w", err)
		}
	}

	newCarState := &cache.CarState{DrivingState: drivingState, DrivingStateTime: ctime}

	if drivingState > 0 {
		err = biz.repo.SetCarState(ctx, deviceID, newCarState)
		if err != nil {
			return fmt.Errorf("repo.SetCarState error: %w", err)
		}

	} else {
		err = biz.repo.DelCarState(ctx, deviceID)
		if err != nil {
			return fmt.Errorf("repo.DelCarState error: %w", err)
		}
	}

	if oldCarState == nil {
		return nil
	}

	err = biz.repo.IncrCarCumulativeTime(ctx, carID, deviceID, fieldstate.DrivingState(oldCarState.DrivingState),
		float32(newCarState.DrivingStateTime.Sub(oldCarState.DrivingStateTime).Seconds()))
	if err != nil {
		return fmt.Errorf("repo.IncrCarCumulativeTime error: %w", err)
	}

	return nil
}

// handleCarStatsMileage
func (biz *ParkDataBiz) handleCarStatsMileage(ctx context.Context, carID int, deviceID string, drivingState int, distance float64) error {

	if !(database.IsDrivingStateManual(drivingState) ||
		database.IsDrivingStateAuto(drivingState) ||
		database.IsDrivingStateRemote(drivingState)) {
		return nil
	}

	err := biz.repo.IncrCarCumulativeMileage(ctx, carID, deviceID, fieldstate.DrivingState(drivingState), float32(distance))
	if err != nil {
		return fmt.Errorf("repo.IncrCarCumulativeMileage error: %w", err)
	}

	return nil
}

// handleOtaProgress 处理OTA部署进度
func (biz *ParkDataBiz) handleOtaProgress(ctx context.Context, deviceId string, progress *zzzv1.OTAProgress) error {
	if progress == nil {
		return fmt.Errorf("OtaProgress is nil")
	}

	go func() {
		_, err := biz.grpcc.CarOTAGrpc().UpdateOtaDeployProgress(ctx, &carotaV1.UpdateOtaDeployProgressRequest{
			DeviceId:    deviceId,
			OtaProgress: progress,
		})
		if err != nil {
			biz.log.Errorf("grpc.UpdateOtaDeployProgress error: %w", err)
		}
	}()

	return nil
}
