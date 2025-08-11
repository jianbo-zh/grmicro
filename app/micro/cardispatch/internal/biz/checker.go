package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/cardispatch/internal/repo"
	"math"
	"strings"
	"time"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/util"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"
)

const (
	DispatchLowerPower = 10 // 调度最低电量（10%）
)

type ScheChecker struct {
	repo  repo.DispatchRepo
	grpcc grpcc.IClient
}

func NewScheChecker(grpcc grpcc.IClient, repo repo.DispatchRepo) *ScheChecker {
	return &ScheChecker{
		repo:  repo,
		grpcc: grpcc,
	}
}

// CheckCarSchedulability 检查车辆调度能力
func (c *ScheChecker) CheckCarSchedulability(ctx context.Context, deviceId string, scheMode fieldtype.ScheMode) (*Schedulability, error) {

	carOnline, err := c.checkCarOnline(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarOnline error: %w", err)
	}
	if !carOnline {
		return &Schedulability{
			Enable:    false,
			CarOnline: false,
			Message:   "车辆离线",
		}, nil
	}

	var msgs []string
	carState, err := c.checkCarDrivingState(ctx, deviceId, scheMode)
	if err != nil {
		return nil, fmt.Errorf("checkCarDrivingState error: %w", err)
	} else if !carState {
		msgs = append(msgs, "状态不支持调度")
	}

	carEstopOk, err := c.checkCarEstopOk(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarEstop error: %w", err)
	} else if !carEstopOk {
		msgs = append(msgs, "车辆处于急停状态")
	}

	carPower, err := c.checkCarPower(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarPower error: %w", err)
	} else if !carPower {
		msgs = append(msgs, "电量不足")
	}

	carCoord, err := c.checkCarCoord(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarCoord error: %w", err)
	} else if !carCoord {
		msgs = append(msgs, "坐标未知")
	}

	supportAuto, err := c.checkCarAutoSupport(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarAutoSupport error: %w", err)
	} else if !supportAuto {
		msgs = append(msgs, "不支持切换自动")
	}

	carInRoad, err := c.checkCarInRoad(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarInRoad error: %w", err)
	} else if !carInRoad {
		msgs = append(msgs, "不在道路内")
	}

	return &Schedulability{
		Enable:         carOnline && carState && carEstopOk && carPower && supportAuto && carInRoad,
		CarOnline:      carOnline,
		CarEstopOk:     carEstopOk,
		CarState:       carState,
		CarPower:       carPower,
		CarCoord:       carCoord,
		CarAutoSupport: supportAuto,
		CarInRoad:      carInRoad,
		Message:        strings.Join(msgs, "；"),
	}, nil
}

// CheckCarSchedulability 检查车辆调度能力
func (c *ScheChecker) CheckCarSchedulability2(ctx context.Context, deviceId string, scheMode fieldtype.ScheMode,
	scheArgs *types.ScheArgs) (*Schedulability2, error) {

	carOnline, err := c.checkCarOnline(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarOnline error: %w", err)
	}
	if !carOnline {
		return &Schedulability2{Enable: false, Message: "车辆离线"}, nil
	}

	carState, err := c.checkCarDrivingState(ctx, deviceId, scheMode)
	if err != nil {
		return nil, fmt.Errorf("checkCarDrivingState error: %w", err)

	} else if !carState {
		return &Schedulability2{Enable: false, Message: "状态不支持调度"}, nil
	}

	carEstopOk, err := c.checkCarEstopOk(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarEstop error: %w", err)
	} else if !carEstopOk {
		return &Schedulability2{Enable: false, Message: "车辆处于急停状态"}, nil
	}

	carPower, err := c.checkCarPower(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarPower error: %w", err)

	} else if !carPower {
		return &Schedulability2{Enable: false, Message: "电量不足"}, nil
	}

	carCoord, err := c.checkCarCoord(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarCoord error: %w", err)

	} else if !carCoord {
		return &Schedulability2{Enable: false, Message: "坐标未知"}, nil
	}

	supportAuto, err := c.checkCarAutoSupport(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarAutoSupport error: %w", err)

	} else if !supportAuto {
		return &Schedulability2{Enable: false, Message: "不支持切换自动"}, nil
	}

	carInRoad, err := c.checkCarInRoad(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("checkCarInRoad error: %w", err)

	} else if !carInRoad {
		return &Schedulability2{Enable: false, Message: "不在道路内"}, nil
	}

	carLoadLimit, err := c.checkCarLoadLimit(ctx, deviceId, scheArgs.LoadLimit)
	if err != nil {
		return nil, fmt.Errorf("checkCarLoadLimit error: %w", err)

	} else if !carLoadLimit {
		return &Schedulability2{Enable: false, Message: "车辆负载限制不满足条件"}, nil
	}

	return &Schedulability2{
		Enable:  true,
		Message: "OK",
	}, nil
}

// CheckScheTask 检查调度状态
func (c *ScheChecker) CheckScheTask(ctx context.Context, task *ScheTask) (*SchedulingStatus, error) {
	carOnline, err := c.checkCarOnline(ctx, task.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("carproxy.CarOnline error: %w", err)

	} else if !carOnline {
		return &SchedulingStatus{CarOnline: false}, nil
	}

	carMoving, err := c.checkCarMoving(ctx, task.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("checkCarMoving error: %w", err)
	}
	reply, err := c.grpcc.CarMeasureGrpc().CarDrivingState(ctx, &carmeasureV1.Device{
		DeviceId: task.DeviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.CarDrivingState error: %w", err)
	}
	drivingState := fieldstate.DrivingState(reply.VehicleState)
	carEstopOk, err := c.checkCarEstopOk(ctx, task.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("checkCarEstopOk error: %w", err)
	}
	carInRoad, err := c.checkCarInRoad(ctx, task.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("checkCarInRoad error: %w", err)
	}
	carLoadLimit, err := c.checkCarLoadLimit(ctx, task.DeviceID, task.ScheArgs.LoadLimit)
	if err != nil {
		return nil, fmt.Errorf("checkCarLoadLimit error: %w", err)
	}

	carDispatchState := util.InSlice(drivingState, DispatchState(task.ScheMode))

	return &SchedulingStatus{
		CarOnline:        carOnline,
		CarInRoad:        carInRoad,
		CarLoadLimit:     carLoadLimit,
		CarDispatchState: carDispatchState,
		CarMoving:        carMoving,
		DrivingState:     drivingState,
		CarEstopOk:       carEstopOk,
	}, nil
}

func (c *ScheChecker) checkCarOnline(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("grpc.CommonCheckOnline error: %w", err)

	}
	return reply.IsOnline, nil
}

// checkCarDrivingState 车辆状态
func (c *ScheChecker) checkCarDrivingState(ctx context.Context, deviceId string, scheMode fieldtype.ScheMode) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarDrivingState(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarDrivingState error: %w", err)
	}

	drivingState := fieldstate.DrivingState(reply.VehicleState)
	return util.InSlice(drivingState, StartDrivingState(scheMode)), nil
}

// checkCarEstopOk 车辆急停
func (c *ScheChecker) checkCarEstopOk(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarEstop(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarEstop error: %w", err)
	}

	return !reply.IsEstop, nil
}

// checkCarPower 电量条件
func (c *ScheChecker) checkCarPower(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarRemainingPower(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarRemainingPower error: %w", err)
	}

	return reply.Soc > DispatchLowerPower, nil
}

// checkCarCoord 检查坐标
func (c *ScheChecker) checkCarCoord(ctx context.Context, deviceId string) (bool, error) {
	_, err := c.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarLonLat error: %w", err)
	}

	return true, nil
}

// checkCarAutoSupport 是否支持自动驾驶
func (c *ScheChecker) checkCarAutoSupport(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarSupportAuto(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarSupportAuto error: %w", err)
	}
	return reply.IsSupport, nil
}

// checkCarAutoState 当前是否自动驾驶
func (c *ScheChecker) checkCarAutoState(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarDrivingState(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarDrivingState error: %w", err)
	}
	return database.IsDrivingStateAuto(int(reply.VehicleState)), nil
}

// checkCarInRoad 是否在道路上
func (c *ScheChecker) checkCarInRoad(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarInRoad(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarInRoad error: %w", err)
	}
	return reply.InRoad, nil
}

// checkCarMoving 是否移动中
func (c *ScheChecker) checkCarMoving(ctx context.Context, deviceId string) (bool, error) {
	reply, err := c.grpcc.CarMeasureGrpc().CarSpeed(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarSpeed error: %w", err)
	}

	return math.Abs(float64(reply.Speed)) > 1e-10, nil
}

// checkCarLoadLimit 是否车辆满足负载限制
func (c *ScheChecker) checkCarLoadLimit(ctx context.Context, deviceId string, loadLimit fieldtype.ScheArgsLoadLimit) (bool, error) {
	if loadLimit == fieldtype.ScheArgsLoadLimit_None {
		return true, nil
	}

	reply, err := c.grpcc.CarMeasureGrpc().CarLoad(ctx, &carmeasureV1.Device{
		DeviceId: deviceId,
	})
	if err != nil {
		return false, fmt.Errorf("carproxy.CarLoad error: %w", err)
	}

	if time.Since(time.UnixMicro(int64(reply.Uuid/1000))) > 5*time.Second {
		return false, fmt.Errorf("car load measure expired")
	}

	switch loadLimit {
	case fieldtype.ScheArgsLoadLimit_NoLoad: // no load
		return reply.CarLoad == 0, nil
	case fieldtype.ScheArgsLoadLimit_MustLoad: // must load
		return reply.CarLoad == 1, nil
	default:
		return false, nil
	}
}
