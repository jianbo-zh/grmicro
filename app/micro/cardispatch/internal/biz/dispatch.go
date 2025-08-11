package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"grmicro/app/micro/cardispatch/internal/repo"
	"sync"
	"time"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	"github.com/go-kratos/kratos/v2/log"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carauthV1 "grmicro/pkg/pb/micro/carauth/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/keymutex"
	"grmicro/pkg/libs/util/lonlat"
)

var (
	StalledTimeout = 1 * time.Minute
	StoppedTimeout = 10 * time.Minute
)

type Dispatchbiz struct {
	repo repo.DispatchRepo
	log  *log.Helper

	checker *ScheChecker
	routing *RoutingPlanning

	done chan bool

	scheTasks sync.Map // carID => ScheTask

	grpcc    grpcc.IClient
	msgproxy *MsgProxy

	kmutex *keymutex.KeyMutex
}

func NewDispatchbiz(grpcc grpcc.IClient, msgproxy *MsgProxy, repo repo.DispatchRepo, logger log.Logger) *Dispatchbiz {

	biz := &Dispatchbiz{
		repo: repo,
		log:  log.NewHelper(logger),

		checker:  NewScheChecker(grpcc, repo),
		routing:  NewRoutingPlanning(grpcc),
		msgproxy: msgproxy,

		done:      make(chan bool),
		scheTasks: sync.Map{},
		grpcc:     grpcc,
		kmutex:    keymutex.NewKeyMutex(),
	}

	go biz.loopCheckScheTasks()

	return biz
}

func (b *Dispatchbiz) loopCheckScheTasks() {
	ctx := context.Background()
	b.init(ctx)

	for {
		select {
		case <-b.done:
			b.log.Warnf("checkScheTasks done")
			return

		default:
			b.scheTasks.Range(func(key, value any) bool {
				scheTask, ok := value.(*ScheTask)
				if !ok {
					b.log.Errorf("value assert failed")
					return false
				}

				b.log.Infof("checkScheTask: %d, %s\n", key.(int), scheTask.DeviceID)

				if err := b.checkScheTask(ctx, scheTask.CarID); err != nil {
					b.log.Errorf("checkScheTask error: %v", err)
				}
				return true
			})
		}

		time.Sleep(time.Second)
	}
}

func (b *Dispatchbiz) init(ctx context.Context) error {
	scheTasks, err := b.repo.GetDoingScheTasks(ctx)
	if err != nil {
		return fmt.Errorf("repo.GetDoingScheTasks error: %w", err)
	}

	for _, scheTask := range scheTasks {
		b.scheTasks.Store(scheTask.CarID, &ScheTask{
			ScenicAreaID:     scheTask.ScenicAreaID,
			CarID:            scheTask.CarID,
			DeviceID:         scheTask.DeviceID,
			TaskID:           scheTask.ID,
			StalledTime:      time.Now(),
			ScheMode:         fieldtype.ScheMode(scheTask.ScheMode),
			ScheTaskState:    fieldstate.ScheTaskState(scheTask.State),
			ScheArgs:         &scheTask.ScheArgs,
			AbnormalSubState: AbnormalSubState_None,
			Destination: &types.Coord{
				Id:  scheTask.DestID,
				Lon: scheTask.DestLon,
				Lat: scheTask.DestLat,
			},
			RoutingIndex: 0,
			Operator: &zzzV1.Operator{
				Origin:   zzzV1.Operator_Origin(scheTask.UserOrigin),
				Role:     zzzV1.Operator_Role(scheTask.UserType),
				UserId:   int32(scheTask.UserID),
				ClientIp: "",
			},
		})
	}

	return nil
}

// CheckSchedulability 检查车辆可调度性
func (b *Dispatchbiz) CheckSchedulability(ctx context.Context, req *CheckSchedulability) (*Schedulability, error) {
	car, err := b.repo.GetCar(ctx, req.CarID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}

	schedulability, err := b.checker.CheckCarSchedulability(ctx, car.DeviceID, req.ScheMode)
	if err != nil {
		return nil, fmt.Errorf("checker.CheckCarSchedulability error: %w", err)
	}

	return schedulability, nil
}

// CheckReachability 检查POI可达性
func (b *Dispatchbiz) CheckReachability(ctx context.Context, req *CheckReachability) ([]types.RoutingPath, error) {
	car, err := b.repo.GetCar(ctx, req.CarID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}
	reply, err := b.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.CarLonLat error: %w", err)
	}
	coord := reply.Coord
	reply2, err := b.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.CarHeading error: %w", err)
	}
	heading := reply2.Heading

	rpath, err := b.routing.PlanRoutingPath(ctx,
		car,
		&lonlat.Coord{Lon: coord.LonWgs84, Lat: coord.LatWgs84},
		req.Dest,
		float64(heading),
		req.IsAroundObstacles,
	)
	if err != nil {
		return nil, fmt.Errorf("routing.PlanRoutingPath error: %w", err)
	}

	var upath []types.RoutingPath
	for _, path := range rpath.RoutingPath.Path {
		var segs []types.Segement
		for _, seg := range path.Segement {
			var points []types.Coord
			for _, point := range seg.Point {
				points = append(points, types.Coord{Lat: *point.Lat, Lon: *point.Lon})
			}
			segs = append(segs, types.Segement{Points: points})
		}
		upath = append(upath, types.RoutingPath{Segements: segs})
	}

	return upath, nil
}

// GetScheTask 获取车辆当前调度任务
func (b *Dispatchbiz) GetScheTask(ctx context.Context, carId int, taskId int) (*ent.ScheTask, error) {
	scheTask, err := b.repo.GetScheTask(ctx, carId, taskId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScheTask error: %w", err)
	}

	return scheTask, nil
}

// GetLastScheTask 获取车辆当前调度任务
func (b *Dispatchbiz) GetLastScheTask(ctx context.Context, carID int) (*ent.ScheTask, error) {
	scheTask, err := b.repo.GetLastScheTask(ctx, carID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetLastScheTask error: %w", err)
	}

	return scheTask, nil
}

// GetScheTaskEvents 获取车辆调度任务事件列表
func (b *Dispatchbiz) GetScheTaskEvents(ctx context.Context, req *repo.GetScheTaskEvents) ([]*ent.ScheTaskEvent, error) {
	return b.repo.GetScheTaskEvents(ctx, req)
}

func (b *Dispatchbiz) actionSet(scheMode fieldtype.ScheMode) (carauthV1.ActionSet, error) {
	switch scheMode {
	case fieldtype.ScheMode_UserFreeScheduling:
		return carauthV1.ActionSet_USER_DISPATCH, nil

	case fieldtype.ScheMode_OpsDeploymentVehicles:
		return carauthV1.ActionSet_OPS_DISPATCH_DEPLOYMENT_VEHICLES, nil

	case fieldtype.ScheMode_OpsAttractionCustomers:
		return carauthV1.ActionSet_OPS_DISPATCH_ATTRACTION_CUSTOMERS, nil

	default:
		return carauthV1.ActionSet_UNKNOWN, errc.NewError(errc.CodeParamErr, "invalid sche mode")
	}
}

// StartScheTask 开启调度任务
func (b *Dispatchbiz) StartScheTask(ctx context.Context, req *StartScheTaskRequest) (*ent.ScheTask, error) {
	b.kmutex.Lock(req.CarID)
	defer b.kmutex.Unlock(req.CarID)

	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, errc.ErrNoOperator
	}

	car, err := b.repo.GetCar(ctx, req.CarID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}

	ctxg := b.operatorContext(ctx, operator)
	actionSet, err := b.actionSet(req.ScheMode)
	if err != nil {
		return nil, fmt.Errorf("b.actionSet error: %w", err)
	}
	prnCallbackParam, _ := json.Marshal(&ReleaseNotifyParam{CarId: req.CarID})
	_, err = b.grpcc.CarAuthGrpc().ApplyUseRights(ctxg, &carauthV1.ApplyUseRightsRequest{
		ActionSet:        actionSet,
		PrnCallback:      carauthV1.PRNCallback_DISPATCH,
		PrnCallbackParam: prnCallbackParam,
		DeviceId:         car.DeviceID,
		Dryrun:           false,
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.ApplyUseRights error: %w", err)
	}

	defer func() {
		if err != nil {
			// 创建调度任务失败，主动释放使用权
			if _, err2 := b.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
				ActionSet: actionSet,
				DeviceId:  car.DeviceID,
			}); err2 != nil {
				b.log.Errorf("ReleaseUseRights error: %v", err2)
			}
		}
	}()

	task, err := b.startScheTask(ctx, &ScheTaskRequest{
		Operator:     operator,
		Car:          car,
		Dest:         req.Dest,
		RoutingIndex: req.RoutingIndex,
		ScheMode:     req.ScheMode,
		ScheArgs:     req.ScheArgs,
	})
	if err != nil {
		return nil, fmt.Errorf("startScheTask error: %w", err)
	}

	return task, nil
}

// PauseScheTask 暂停调度任务
func (b *Dispatchbiz) PauseScheTask(ctx context.Context, carID int) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	scheTask, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	return b.pauseScheTask(ctx, scheTask)
}

// PauseScheTaskTemp 临时暂停调度任务
func (b *Dispatchbiz) PauseScheTaskTemp(ctx context.Context, carID int, duration time.Duration) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	scheTask, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	return b.pauseScheTaskTemp(ctx, scheTask, time.Now().Add(duration))
}

// RestartScheTask 重启调度任务
func (b *Dispatchbiz) RestartScheTask(ctx context.Context, carID int) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	scheTask, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	if scheTask.ScheTaskState != fieldstate.ScheTaskState_Paused {
		return fmt.Errorf("current state is not paused")
	}

	return b.restartScheTask(ctx, scheTask)
}

// FinishScheTask 完成调度任务
func (b *Dispatchbiz) FinishScheTask(ctx context.Context, carID int) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	scheTask, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	return b.finishScheTask(ctx, scheTask)
}

// ReleaseUseRightsNotify 被动释放车辆使用权通知
func (b *Dispatchbiz) ReleaseUseRightsNotify(ctx context.Context, param []byte, reason string) error {
	var notifyParam ReleaseNotifyParam
	if err := json.Unmarshal(param, &notifyParam); err != nil {
		return fmt.Errorf("json.Unmarshal error: %w", err)
	}
	b.kmutex.Lock(notifyParam.CarId)
	defer b.kmutex.Unlock(notifyParam.CarId)

	scheTask, err := b.getTask(notifyParam.CarId)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	return b.cancelScheTask(ctx, scheTask, "取消调度: "+reason, false)
}

// CancelScheTask 取消调度任务
func (b *Dispatchbiz) CancelScheTask(ctx context.Context, carID int) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	scheTask, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	return b.cancelScheTask(ctx, scheTask, "取消调度", true)
}

// checkScheTask 维持调度任务
func (b *Dispatchbiz) checkScheTask(ctx context.Context, carID int) error {
	b.kmutex.Lock(carID)
	defer b.kmutex.Unlock(carID)

	task, err := b.getTask(carID)
	if err != nil {
		return fmt.Errorf("getTask error: %w", err)
	}

	// 已暂停的调度
	if task.ScheTaskState == fieldstate.ScheTaskState_Paused {
		if !task.RestartScheTime.IsZero() && time.Now().After(task.RestartScheTime) {
			return b.restartScheTask(ctx, task)
		}
		return nil
	}

	// 停滞超时停止调度
	if !task.StalledTime.IsZero() && time.Since(task.StalledTime) > StoppedTimeout {
		if err := b.stopScheTask(ctx, task); err != nil {
			return fmt.Errorf("stopScheTask error: %w", err)
		}
		return nil
	}

	// 处理初始化任务
	if task.ScheTaskState == fieldstate.ScheTaskState_Init {
		if err := b.startScheTask2(ctx, task); err != nil {
			return fmt.Errorf("startScheTask2 error: %w", err)
		}
		return nil
	}

	// 检查异常状态
	carStatus, err := b.checker.CheckScheTask(ctx, task)
	if err != nil {
		return fmt.Errorf("checker.CheckScheTask error: %w", err)
	}

	if !carStatus.CarOnline || !carStatus.CarInRoad || !carStatus.CarEstopOk || !carStatus.CarLoadLimit || !carStatus.CarDispatchState {
		if !carStatus.CarOnline {
			// 离线
			if err := b.scheTaskOfflineAbnormal(ctx, task); err != nil {
				return fmt.Errorf("scheTaskOfflineAbnormal error: %w", err)
			}

		} else {
			// 其他异常，锁车
			if !(database.IsDrivingStateLock(int(carStatus.DrivingState)) || database.IsDrivingStateFault(int(carStatus.DrivingState))) {
				if err = b.sendStopDispatch(ctx, task); err != nil {
					return fmt.Errorf("sendStopDispatch error: %w", err)
				}
			}

			if !carStatus.CarEstopOk {
				if err := b.scheTaskEstopAbnormal(ctx, task); err != nil {
					return fmt.Errorf("scheTaskEstopAbnormal error: %w", err)
				}

			} else if !carStatus.CarInRoad {
				if err := b.scheTaskOutsideAbnormal(ctx, task); err != nil {
					return fmt.Errorf("scheTaskOutsideAbnormal error: %w", err)
				}

			} else if !carStatus.CarLoadLimit {
				if err := b.scheTaskCarloadAbnormal(ctx, task); err != nil {
					return fmt.Errorf("scheTaskCarloadAbnormal error: %w", err)
				}

			} else if !carStatus.CarDispatchState {
				if err := b.scheTaskDrivingStateAbnormal(ctx, task, carStatus.DrivingState); err != nil {
					return fmt.Errorf("scheTaskDrivingStateAbnormal error: %w", err)
				}
			}
		}
		return nil
	}

	// 检查调度是否停滞
	if !task.StalledTime.IsZero() && time.Since(task.StalledTime) > StalledTimeout {
		if err := b.scheTaskStalled(ctx, task); err != nil {
			return fmt.Errorf("scheTaskStalled error: %w", err)
		}
	}

	// 处理正常状态
	switch carStatus.DrivingState {
	case DispatchStateAuto(task.ScheMode):
		if carStatus.CarMoving {
			// 更新调度进行中
			if err := b.scheTaskRunning(ctx, task); err != nil {
				return fmt.Errorf("scheTaskRunning error: %w", err)
			}
		}
	case DispatchStateLock(task.ScheMode):
		// 重启调度任务
		if err := b.restartScheTask(ctx, task); err != nil {
			return fmt.Errorf("restartScheTask error: %w", err)
		}
	default:
		// nothing
		// 不会出现，出现了则应该是上面异常没判定到
	}

	return nil
}

// startScheTask 创建调度任务
func (b *Dispatchbiz) startScheTask(ctx context.Context, req *ScheTaskRequest) (*ent.ScheTask, error) {
	schedulability, err := b.checker.CheckCarSchedulability(ctx, req.Car.DeviceID, req.ScheMode)
	if err != nil {
		return nil, fmt.Errorf("checker.CheckCarSchedulability error: %w", err)
	}
	if !schedulability.Enable {
		if !schedulability.CarOnline {
			return nil, errc.ErrCarOffline

		} else if !schedulability.CarState {
			return nil, errc.ErrCarUnlocked

		} else if !schedulability.CarEstopOk {
			return nil, errc.ErrCarEstopped

		} else if !schedulability.CarPower {
			return nil, errc.ErrCarLowPower

		} else if !schedulability.CarCoord {
			return nil, errc.ErrCarCoordUnknown

		} else if !schedulability.CarAutoSupport {
			return nil, errc.ErrCarNotSupportAuto

		} else if !schedulability.CarInRoad {
			return nil, errc.ErrCarNotInRoad

		} else {
			return nil, fmt.Errorf("不支持调度：%s", schedulability.Message)
		}
	}

	reply, err := b.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: req.Car.DeviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.CarLonLat error: %w", err)

	} else if reply == nil || reply.Coord == nil {
		return nil, errc.ErrCarCoordUnknown
	}

	scheTask, err := b.repo.AddScheTask(ctx, &ent.ScheTask{
		UserOrigin:      int(req.Operator.Origin),
		UserType:        int(req.Operator.Role),
		UserID:          int(req.Operator.UserId),
		ScenicAreaID:    req.Car.ScenicAreaID,
		CarID:           req.Car.ID,
		DeviceID:        req.Car.DeviceID,
		StartLon:        reply.Coord.LonWgs84,
		StartLat:        reply.Coord.LatWgs84,
		DestID:          req.Dest.Id,
		DestLon:         req.Dest.Lon,
		DestLat:         req.Dest.Lat,
		State:           int(fieldstate.ScheTaskState_Init),
		AbnormalState:   int(fieldstate.ScheTaskAbnormalState_None),
		RestartScheTime: time.Time{},
		ScheMode:        int(req.ScheMode),
		ScheArgs: types.ScheArgs{
			LoadLimit:       req.ScheArgs.LoadLimit,
			AroundObstacles: req.ScheArgs.AroundObstacles,
			EndLockState:    req.ScheArgs.EndLockState,
		},
		Remark:      "",
		RoutingPath: types.RoutingPath{},
	})
	if err != nil {
		return nil, fmt.Errorf("repoTx.AddScheTask error: %w", err)
	}

	b.scheTasks.Store(scheTask.CarID, &ScheTask{
		Operator:         req.Operator,
		ScenicAreaID:     scheTask.ScenicAreaID,
		CarID:            scheTask.CarID,
		DeviceID:         scheTask.DeviceID,
		TaskID:           scheTask.ID,
		StalledTime:      time.Now(),
		ScheMode:         req.ScheMode,
		ScheArgs:         req.ScheArgs,
		ScheTaskState:    fieldstate.ScheTaskState(scheTask.State),
		AbnormalSubState: AbnormalSubState_None,
		Destination:      req.Dest,
		RoutingIndex:     req.RoutingIndex,
		RestartScheTime:  scheTask.RestartScheTime,
	})

	return scheTask, nil
}

// startScheTask2 真正下发调度
func (b *Dispatchbiz) startScheTask2(ctx context.Context, scheTask *ScheTask) error {
	scheduablity, err := b.checker.CheckCarSchedulability2(ctx, scheTask.DeviceID, scheTask.ScheMode, scheTask.ScheArgs)
	if err != nil {
		return fmt.Errorf("checker.CheckCarSchedulability2 error: %w", err)
	}
	if !scheduablity.Enable {
		return fmt.Errorf("不支持调度：%s", scheduablity.Message)
	}

	routingIndex := scheTask.RoutingIndex

	car, err := b.repo.GetCar(ctx, scheTask.CarID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	rpath, err := b.routing.GetRoutingPathCache(ctx, scheTask.DeviceID)
	if err != nil {
		if !errors.Is(err, errc.ErrNotFound) {
			return fmt.Errorf("routing.GetRoutingPath error: %w", err)
		}

		reply1, err := b.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("carproxy.CarLonLat error: %w", err)
		}
		coord := reply1.Coord

		reply2, err := b.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("carproxy.CarHeading error: %w", err)
		}
		heading := reply2.Heading

		rpath, err = b.routing.PlanRoutingPath(ctx, car,
			&lonlat.Coord{Lon: coord.LonWgs84, Lat: coord.LatWgs84},
			&lonlat.Coord{Lon: scheTask.Destination.Lon, Lat: scheTask.Destination.Lat},
			float64(heading),
			scheTask.ScheArgs.AroundObstacles == fieldtype.ScheArgsAroundObstacles_Yes,
		)
		if err != nil {
			return fmt.Errorf("routing.PlanRoutingPath error: %w", err)
		}
		routingIndex = 0
	}

	if routingIndex < 0 || routingIndex >= len(rpath.RoutingPath.HdmapPaths) {
		return fmt.Errorf("unavailable routing index")
	}

	// 下发开始锁车请求
	err = b.sendBeforeDispatchLockCar(ctx, scheTask)
	if err != nil {
		return fmt.Errorf("sendBeforeDispatchLockCar error: %w", err)
	}

	// 下发开始调度请求
	err = b.sendStartDispatch(ctx, rpath, &ScheTaskRequest{
		Operator:     scheTask.Operator,
		Car:          car,
		Dest:         scheTask.Destination,
		RoutingIndex: routingIndex,
		ScheMode:     scheTask.ScheMode,
		ScheArgs:     scheTask.ScheArgs,
	})
	if err != nil {
		return fmt.Errorf("sendStartDispatch error: %w", err)
	}

	var upath []types.RoutingPath
	for _, path := range rpath.RoutingPath.Path {
		var segs []types.Segement
		for _, seg := range path.Segement {
			var points []types.Coord
			for _, point := range seg.Point {
				points = append(points, types.Coord{Lat: *point.Lat, Lon: *point.Lon})
			}
			segs = append(segs, types.Segement{Points: points})
		}
		upath = append(upath, types.RoutingPath{Segements: segs})
	}

	task, err := b.repo.UpdateScheTaskStart(ctx, scheTask.TaskID, fieldstate.ScheTaskState_Running, fieldstate.ScheTaskAbnormalState_None, upath[routingIndex])
	if err != nil {
		return fmt.Errorf("repo.UpdateScheTaskStart error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

// restartScheTask 调度任务恢复运行
func (b *Dispatchbiz) restartScheTask(ctx context.Context, scheTask *ScheTask) error {
	schedulability, err := b.checker.CheckCarSchedulability2(ctx, scheTask.DeviceID, scheTask.ScheMode, scheTask.ScheArgs)
	if err != nil {
		return fmt.Errorf("checker.CheckCarSchedulability2 error: %w", err)
	}
	if !schedulability.Enable {
		return fmt.Errorf("不支持调度：%s", schedulability.Message)
	}

	if err = b.sendRestartDispatch(ctx, scheTask); err != nil {
		return fmt.Errorf("sendRestartDispatch error: %w", err)
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Running, fieldstate.ScheTaskAbnormalState_None, "重启调度")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.RestartScheTime = time.Time{} // 清除重启时间
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)
	return nil
}

// pauseScheTask 暂停调度任务
func (b *Dispatchbiz) pauseScheTask(ctx context.Context, scheTask *ScheTask) error {

	if err := b.sendStopDispatch(ctx, scheTask); err != nil {
		return fmt.Errorf("sendStopDispatch error: %w", err)
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Paused, fieldstate.ScheTaskAbnormalState_None, "暂停调度")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	scheTask.StalledTime = time.Time{}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)
	return nil
}

// pauseScheTaskTemp 暂时暂停调度任务
func (b *Dispatchbiz) pauseScheTaskTemp(ctx context.Context, scheTask *ScheTask, restartScheTime time.Time) error {
	if err := b.sendStopDispatch(ctx, scheTask); err != nil {
		return fmt.Errorf("sendStopDispatch error: %w", err)
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Paused, fieldstate.ScheTaskAbnormalState_None, "临停调度")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	scheTask.StalledTime = time.Time{}
	scheTask.RestartScheTime = restartScheTime
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)
	return nil
}

// cancelScheTask 取消调度任务
func (b *Dispatchbiz) cancelScheTask(ctx context.Context, scheTask *ScheTask, remark string, releaseUseRights bool) error {
	// 下发停止调度请求
	if err := b.sendAfterDispatchLockCar(ctx, scheTask); err != nil {
		return fmt.Errorf("sendAfterDispatchLockCar error: %w", err)
	}

	// 更新调度任务状态
	_, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Canceled, fieldstate.ScheTaskAbnormalState_None, remark)
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	b.scheTasks.Delete(scheTask.CarID)

	// 更新车辆调度状态
	_, err = b.repo.UpdateCarDispatchEnd(ctx, scheTask.CarID, fieldstate.CarUseState_Idle)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarDispatchEnd error: %w", err)
	}

	if releaseUseRights {
		// 释放车辆使用权
		ctxg := b.operatorContext(ctx, scheTask.Operator)
		actionSet, err := b.actionSet(scheTask.ScheMode)
		if err != nil {
			return fmt.Errorf("b.actionSet error: %w", err)
		}
		_, err = b.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
			ActionSet: actionSet,
			DeviceId:  scheTask.DeviceID,
		})
		if err != nil {
			return fmt.Errorf("carproxy.ReleaseUseRights error: %w", err)
		}
	}

	return nil
}

// stopScheTask 终止调度任务
func (b *Dispatchbiz) stopScheTask(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Stopped {
		return nil
	}

	if err := b.sendStopDispatch(ctx, scheTask); err != nil {
		return fmt.Errorf("sendStopDispatch error: %w", err)
	}

	_, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Stopped, fieldstate.ScheTaskAbnormalState_None, "调度已停止，停滞10分钟")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	b.scheTasks.Delete(scheTask.CarID)

	// 更新车辆调度状态
	_, err = b.repo.UpdateCarDispatchEnd(ctx, scheTask.CarID, fieldstate.CarUseState_Idle)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarDispatchEnd error: %w", err)
	}

	// 释放车辆使用权
	ctxg := b.operatorContext(ctx, scheTask.Operator)
	actionSet, err := b.actionSet(scheTask.ScheMode)
	if err != nil {
		return fmt.Errorf("b.actionSet error: %w", err)
	}
	b.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
		ActionSet: actionSet,
		DeviceId:  scheTask.DeviceID,
	})
	return nil
}

// finishScheTask 完成调度任务
func (b *Dispatchbiz) finishScheTask(ctx context.Context, scheTask *ScheTask) error {

	if err := b.sendStopDispatch(ctx, scheTask); err != nil {
		return fmt.Errorf("sendStopDispatch error: %w", err)
	}

	if err := b.sendAfterDispatchLockCar(ctx, scheTask); err != nil {
		return fmt.Errorf("sendAfterDispatchLockCar error: %w", err)
	}

	_, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Finished, fieldstate.ScheTaskAbnormalState_None, "调度已完成")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	b.scheTasks.Delete(scheTask.CarID)

	// 更新车辆调度状态
	_, err = b.repo.UpdateCarDispatchEnd(ctx, scheTask.CarID, fieldstate.CarUseState_Idle)
	if err != nil {
		return fmt.Errorf("repo.UpdateCarDispatchEnd error: %w", err)
	}

	// 释放车辆使用权
	ctxg := b.operatorContext(ctx, scheTask.Operator)
	actionSet, err := b.actionSet(scheTask.ScheMode)
	if err != nil {
		return fmt.Errorf("b.actionSet error: %w", err)
	}
	b.grpcc.CarAuthGrpc().ReleaseUseRights(ctxg, &carauthV1.ReleaseUseRightsRequest{
		ActionSet: actionSet,
		DeviceId:  scheTask.DeviceID,
	})
	return nil
}

// scheTaskRunning 调度任务进行中
func (b *Dispatchbiz) scheTaskRunning(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Running {
		return nil
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Running, fieldstate.ScheTaskAbnormalState_None, "调度进行中")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	scheTask.StalledTime = time.Time{}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)
	return nil
}

// scheTaskStalled 判定调度任务为停滞不前
func (b *Dispatchbiz) scheTaskStalled(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Stalled {
		return nil
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Stalled, fieldstate.ScheTaskAbnormalState_None, "调度停滞，1分钟未动")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	b.scheTasks.Store(scheTask.CarID, scheTask)
	return nil
}

// scheTaskAbnormal 判定调度任务为异常状态
func (b *Dispatchbiz) scheTaskOfflineAbnormal(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Abnormal && scheTask.AbnormalSubState == AbnormalSubState_Offline {
		return nil
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Abnormal, fieldstate.ScheTaskAbnormalState_Offline, "调度异常，车辆离线")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	scheTask.AbnormalSubState = AbnormalSubState_Offline
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

// scheTaskEstopAbnormal 车辆紧急制动异常
func (b *Dispatchbiz) scheTaskEstopAbnormal(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Abnormal && scheTask.AbnormalSubState == AbnormalSubState_Estop {
		return nil
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Abnormal, fieldstate.ScheTaskAbnormalState_Estop, "调度异常，车辆紧急制动")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	scheTask.AbnormalSubState = AbnormalSubState_Estop
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

// scheTaskOutsideAbnormal 车辆道路外异常
func (b *Dispatchbiz) scheTaskOutsideAbnormal(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Abnormal && scheTask.AbnormalSubState == AbnormalSubState_Outside {
		return nil
	}

	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Abnormal, fieldstate.ScheTaskAbnormalState_Outside, "调度异常，在道路外")
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	scheTask.AbnormalSubState = AbnormalSubState_Outside
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

// scheTaskCarloadAbnormal 车辆有负载异常
func (b *Dispatchbiz) scheTaskCarloadAbnormal(ctx context.Context, scheTask *ScheTask) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Abnormal && scheTask.AbnormalSubState == AbnormalSubState_Carload {
		return nil
	}

	var remark string
	switch scheTask.ScheArgs.LoadLimit {
	case fieldtype.ScheArgsLoadLimit_NoLoad:
		remark = "调度异常，车上有人或物"
	case fieldtype.ScheArgsLoadLimit_MustLoad:
		remark = "调度异常，车辆空载"
	default:
		remark = "调度异常，车载限制条件不满足"
	}
	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Abnormal, fieldstate.ScheTaskAbnormalState_HadLoad, remark)
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	scheTask.AbnormalSubState = AbnormalSubState_Carload
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

// scheTaskDrivingStateAbnormal 判定调度任务为异常状态
func (b *Dispatchbiz) scheTaskDrivingStateAbnormal(ctx context.Context, scheTask *ScheTask, drivingState fieldstate.DrivingState) error {
	if scheTask.ScheTaskState == fieldstate.ScheTaskState_Abnormal && scheTask.AbnormalSubState == AbnormalSubState_DrivingState {
		return nil
	}

	remark := "调度异常，状态异常 " + drivingState.String()
	task, err := b.updateScheTaskState(ctx, scheTask, fieldstate.ScheTaskState_Abnormal, fieldstate.ScheTaskAbnormalState_DrivingState, remark)
	if err != nil {
		return fmt.Errorf("updateScheTaskState error: %w", err)
	}

	if scheTask.StalledTime.IsZero() {
		scheTask.StalledTime = time.Now()
	}
	scheTask.ScheTaskState = fieldstate.ScheTaskState(task.State)
	scheTask.AbnormalSubState = AbnormalSubState_DrivingState
	b.scheTasks.Store(scheTask.CarID, scheTask)

	return nil
}

func (b *Dispatchbiz) updateScheTaskState(ctx context.Context, scheTask *ScheTask, scheState fieldstate.ScheTaskState, scheAbnormalState fieldstate.ScheTaskAbnormalState, remark string) (*ent.ScheTask, error) {

	coord := &lonlat.Coord{}
	reply, err := b.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{DeviceId: scheTask.DeviceID})
	if err != nil {
		b.log.Errorf("carproxy.CarLonLat error: %s", err.Error())

	} else if reply.Coord != nil {
		coord = &lonlat.Coord{Lon: reply.Coord.LonWgs84, Lat: reply.Coord.LatWgs84}
	}

	task, err := b.repo.UpdateScheTaskState(ctx, scheTask.TaskID, scheState, scheAbnormalState, remark, coord)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateScheTaskState error: %w", err)
	}

	switch scheState {
	case fieldstate.ScheTaskState_Stalled:
		go func() {
			err := b.msgproxy.AppPushDispatchStalled(context.Background(),
				fieldtype.UserType(scheTask.Operator.Role), int(scheTask.Operator.UserId), scheTask.CarID)
			if err != nil {
				b.log.Errorf("msgproxy.AppPushDispatchStalled error: %s", err.Error())
			}
		}()
	case fieldstate.ScheTaskState_Finished:
		go func() {
			err := b.msgproxy.AppPushDispatchFinish(context.Background(), fieldtype.UserType(scheTask.Operator.Role), int(scheTask.Operator.UserId), scheTask.CarID)
			if err != nil {
				b.log.Errorf("msgproxy.AppPushDispatchFinish error: %s", err.Error())
			}
		}()
	case fieldstate.ScheTaskState_Stopped:
		go func() {
			err := b.msgproxy.AppPushDispatchStopped(context.Background(), fieldtype.UserType(scheTask.Operator.Role), int(scheTask.Operator.UserId), scheTask.CarID)
			if err != nil {
				b.log.Errorf("msgproxy.AppPushDispatchStopped error: %s", err.Error())
			}
		}()
	case fieldstate.ScheTaskState_Abnormal:
		go func() {
			err := b.msgproxy.AppPushDispatchAbnormal(context.Background(), fieldtype.UserType(scheTask.Operator.Role), int(scheTask.Operator.UserId), scheTask.CarID, scheAbnormalState)
			if err != nil {
				b.log.Errorf("msgproxy.AppPushDispatchAbnormal error: %s", err.Error())
			}
		}()
	default:
		// nothing
	}

	return task, nil
}

// sendLockCar 发送锁车请求
func (b *Dispatchbiz) sendBeforeDispatchLockCar(ctx context.Context, scheTask *ScheTask) error {
	ctxg := b.operatorContext(ctx, scheTask.Operator)
	_, err := b.grpcc.CarControlGrpc().DispatchLockCar(ctxg, &zzzV1.DispatchLockCarRequest{
		DeviceId: scheTask.DeviceID,
		Data: &zzzV1.DispatchLockCarRequest_Data{
			IsMaintain: IsMaintainScheTask(scheTask.ScheMode),
		},
	})
	if err != nil {
		return fmt.Errorf("carproxy.CarStartDispatch error: %w", err)
	}

	return nil
}

// sendAfterDispatchLockCar 发送完成锁车请求
func (b *Dispatchbiz) sendAfterDispatchLockCar(ctx context.Context, scheTask *ScheTask) error {
	ctxg := b.operatorContext(ctx, scheTask.Operator)
	if fieldstate.ScheTaskLockState(scheTask.ScheArgs.EndLockState) == fieldstate.ScheTaskLockState_OperationLock {
		// 运维调度：最终态是运营锁车
		_, err := b.grpcc.CarControlGrpc().DispatchLockCar(ctxg, &zzzV1.DispatchLockCarRequest{
			DeviceId: scheTask.DeviceID,
			Data: &zzzV1.DispatchLockCarRequest_Data{
				IsMaintain: false,
			},
		})
		if err != nil {
			return fmt.Errorf("carproxy.DispatchLockCar error: %w", err)
		}

	} else if fieldstate.ScheTaskLockState(scheTask.ScheArgs.EndLockState) == fieldstate.ScheTaskLockState_MaintainLock {
		// 运营调度：最终态是运维锁车
		_, err := b.grpcc.CarControlGrpc().DispatchLockCar(ctxg, &zzzV1.DispatchLockCarRequest{
			DeviceId: scheTask.DeviceID,
			Data: &zzzV1.DispatchLockCarRequest_Data{
				IsMaintain: true,
			},
		})
		if err != nil {
			return fmt.Errorf("carproxy.DispatchLockCar error: %w", err)
		}
	}
	return nil
}

// sendStartDispatch 发送开始调度
func (b *Dispatchbiz) sendStartDispatch(ctx context.Context, rpath *RoutingPath, req *ScheTaskRequest) error {
	ctxg := b.operatorContext(ctx, req.Operator)
	_, err := b.grpcc.CarControlGrpc().DispatchStart(ctxg, &zzzV1.DispatchStartRequest{
		DeviceId: req.Car.DeviceID,
		Data: &zzzV1.DispatchStartRequest_Data{
			HdmapPath:         rpath.RoutingPath.HdmapPaths[req.RoutingIndex],
			IsAroundObstacles: req.ScheArgs.AroundObstacles == fieldtype.ScheArgsAroundObstacles_Yes,
		},
	})
	if err != nil {
		return fmt.Errorf("carproxy.CarStartDispatch error: %w", err)
	}

	return nil
}

// sendRestartDispatch 发送重启调度
func (b *Dispatchbiz) sendRestartDispatch(ctx context.Context, scheTask *ScheTask) error {
	ctxg := b.operatorContext(ctx, scheTask.Operator)
	_, err := b.grpcc.CarControlGrpc().DispatchRestart(ctxg, &zzzV1.DispatchRestartRequest{
		DeviceId: scheTask.DeviceID,
		Data: &zzzV1.DispatchRestartRequest_Data{
			IsAroundObstacles: scheTask.ScheArgs.AroundObstacles == fieldtype.ScheArgsAroundObstacles_Yes,
		},
	})
	if err != nil {
		return fmt.Errorf("carproxy.CarRestartDispatch error: %w", err)
	}

	return nil
}

// sendStopDispatch 发送停止调度
func (b *Dispatchbiz) sendStopDispatch(ctx context.Context, scheTask *ScheTask) error {
	reply, err := b.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
		DeviceId: scheTask.DeviceID,
	})
	if err != nil {
		return fmt.Errorf("grpc.CommonCheckOnline error: %w", err)
	}

	if reply.IsOnline {
		ctxg := b.operatorContext(ctx, scheTask.Operator)
		_, err = b.grpcc.CarControlGrpc().DispatchLockCar(ctxg, &zzzV1.DispatchLockCarRequest{
			DeviceId: scheTask.DeviceID,
			Data: &zzzV1.DispatchLockCarRequest_Data{
				IsMaintain: IsMaintainScheTask(scheTask.ScheMode),
			},
		})
		if err != nil {
			return fmt.Errorf("carproxy.CarStopDispatch error: %w", err)
		}
	}

	return nil
}

func (b *Dispatchbiz) getTask(carID int) (*ScheTask, error) {
	result, ok := b.scheTasks.Load(carID)
	if !ok {
		return nil, errc.ErrNotFound
	}
	scheTask, ok := result.(*ScheTask)
	if !ok {
		return nil, errc.NewError(errc.CodeTypeAssertFailed, "type assert failed: *ScheTask")
	}

	return scheTask, nil
}

func (b *Dispatchbiz) operatorContext(ctx context.Context, operator *zzzV1.Operator) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_DISPATCH_SYSTEM,
		Role:     operator.Role,
		UserId:   operator.UserId,
		ClientIp: "",
	})
}
