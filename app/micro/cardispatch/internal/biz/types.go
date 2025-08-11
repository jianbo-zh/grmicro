package biz

import (
	"time"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	"grmicro/pkg/libs/util/lonlat"
)

type AbnormalSubState int

const (
	AbnormalSubState_None         AbnormalSubState = iota + 1 // 无异常
	AbnormalSubState_Offline                                  // 车辆离线
	AbnormalSubState_Outside                                  // 车辆在道路外
	AbnormalSubState_Carload                                  // 车辆上有人或物
	AbnormalSubState_DrivingState                             // 车辆状态
	AbnormalSubState_Estop                                    // 紧急制动异常
)

type StartScheTaskRequest struct {
	CarID        int
	Dest         *types.Coord
	RoutingIndex int
	ScheMode     fieldtype.ScheMode
	ScheArgs     *types.ScheArgs
}

type ScheTaskRequest struct {
	Operator     *zzzv1.Operator
	Car          *ent.Car
	Dest         *types.Coord
	RoutingIndex int
	ScheMode     fieldtype.ScheMode
	ScheArgs     *types.ScheArgs
}

type ScheTask struct {
	Operator         *zzzv1.Operator          // 操作用户
	ScenicAreaID     int                      // 景区ID
	CarID            int                      // 车辆ID
	DeviceID         string                   // 设备ID
	TaskID           int                      // 调度任务ID
	StalledTime      time.Time                // 停滞时间（更新的）
	ScheMode         fieldtype.ScheMode       // 调度模式
	ScheArgs         *types.ScheArgs          // 调度参数
	ScheTaskState    fieldstate.ScheTaskState // 调度状态（更新的）
	AbnormalSubState AbnormalSubState         // 异常状态（更新的）
	Destination      *types.Coord             // 目标位置
	RoutingIndex     int                      // 路线选择
	RestartScheTime  time.Time                // 自动重启时间（更新的）
}

type SchedulingStatus struct {
	CarOnline        bool
	CarInRoad        bool
	CarLoadLimit     bool
	CarDispatchState bool
	CarMoving        bool
	DrivingState     fieldstate.DrivingState
	CarEstopOk       bool
}

type Schedulability struct {
	Enable         bool
	CarOnline      bool
	CarEstopOk     bool
	CarState       bool
	CarPower       bool
	CarCoord       bool
	CarAutoSupport bool
	CarInRoad      bool
	Message        string
}

type Schedulability2 struct {
	Enable  bool
	Message string
}

type RoutingPath struct {
	DeviceID    string
	MapVersion  string
	Start       *lonlat.Coord
	Dest        *lonlat.Coord
	Heading     float64
	RoutingPath *zzzv1.RoutingPath
}

type CheckSchedulability struct {
	CarID    int
	ScheMode fieldtype.ScheMode
}

type CheckReachability struct {
	CarID             int
	Dest              *lonlat.Coord
	IsAroundObstacles bool
}

type ReleaseNotifyParam struct {
	CarId int `json:"car_id,omitempty"` // 车辆ID
}
