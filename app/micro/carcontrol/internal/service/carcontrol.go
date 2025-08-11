package service

import (
	"context"
	"errors"
	"fmt"
	"grmicro/app/micro/carcontrol/internal/biz"
	"math"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carauthV1 "grmicro/pkg/pb/micro/carauth/v1"

	carcontrolV1 "grmicro/pkg/pb/micro/carcontrol/v1"

	"grmicro/pkg/libs/grpcc"

	errc "grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/filterc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
)

type CarControlService struct {
	carcontrolV1.UnimplementedCarControlServer

	grpcc grpcc.IClient
	log   *log.Helper
	biz   *biz.CarProxyBiz
}

func NewCarControlService(grpcc grpcc.IClient, biz *biz.CarProxyBiz, logger log.Logger) *CarControlService {
	return &CarControlService{
		grpcc: grpcc,
		biz:   biz,
		log:   log.NewHelper(logger),
	}
}

func (s *CarControlService) UserSOSLockCar(ctx context.Context, req *zzzV1.UserSOSLockCarRequest) (*zzzV1.UserSOSLockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "SOS锁车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_SOS_LOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().UserSOSLockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserSOSLockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) UserLockCar(ctx context.Context, req *zzzV1.UserLockCarRequest) (*zzzV1.UserLockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "临时锁车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_LOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 检查车辆是否停稳
	if math.Abs(metric.Speed) > 1e-10 {
		return nil, errc.ErrCarNotStopped
	}

	reply, err := s.grpcc.CarProxyGrpc().UserLockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserLockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) UserUnlockCar(ctx context.Context, req *zzzV1.UserUnlockCarRequest) (*zzzV1.UserUnlockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "解锁用车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail

		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail

		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_UNLOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Operation_Manual, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to operation manual")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().UserUnlockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserUnlockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) UserReturnCar(ctx context.Context, req *zzzV1.UserReturnCarRequest) (*zzzV1.UserReturnCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "用户还车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_RETURN_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 车辆是否运营状态
	if !database.IsDrivingStateOperation(int(metric.DrivingState)) {
		return nil, errc.ErrCarNotInOperation
	}

	reply, err := s.grpcc.CarProxyGrpc().UserReturnCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserReturnCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) UserAutoDriving(ctx context.Context, req *zzzV1.UserAutoDrivingRequest) (*zzzV1.UserAutoDrivingReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "切换自动")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_AUTO_DRIVING)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Operation_Auto, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to operation auto")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().UserAutoDriving(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserAutoDriving error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) UserManualDriving(ctx context.Context, req *zzzV1.UserManualDrivingRequest) (*zzzV1.UserManualDrivingReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "切换手动")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_USER_MANUAL_DRIVING)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Operation_Manual, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to operation manual")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().UserManualDriving(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.UserManualDriving error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsEnterMaintainMode(ctx context.Context, req *zzzV1.DevopsEnterMaintainModeRequest) (*zzzV1.DevopsEnterMaintainModeReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "进入运维模式")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_ENTER_MAINTAIN_MODE)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 下发车端指令
	if !database.IsDrivingStateOperation(int(metric.DrivingState)) {
		return nil, errc.ErrCarNotInOperation
	}

	if math.Abs(metric.Speed) > 1e-10 {
		return nil, errc.ErrCarNotStopped
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsEnterMaintainMode(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsEnterMaintainMode error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsExitMaintainMode(ctx context.Context, req *zzzV1.DevopsExitMaintainModeRequest) (*zzzV1.DevopsExitMaintainModeReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "退出运维模式")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_EXIT_MAINTAIN_MODE)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 下发车端指令
	if !database.IsDrivingStateMaintain(int(metric.DrivingState)) {
		return nil, errc.ErrCarNotInMaintenance
	}

	if math.Abs(metric.Speed) > 1e-10 {
		return nil, errc.ErrCarNotStopped
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsExitMaintainMode(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsExitMaintainMode error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsUnlockCar(ctx context.Context, req *zzzV1.DevopsUnlockCarRequest) (*zzzV1.DevopsUnlockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "解锁用车(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_UNLOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Maintain_Manual, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to maintain manual")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsUnlockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsUnlockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsLockCar(ctx context.Context, req *zzzV1.DevopsLockCarRequest) (*zzzV1.DevopsLockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "临时锁车(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_LOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Maintain_Lock, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to maintain lock")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsLockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsLockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsReturnCar(ctx context.Context, req *zzzV1.DevopsReturnCarRequest) (*zzzV1.DevopsReturnCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "运维还车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_RETURN_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 检查车辆是否停稳
	if math.Abs(metric.Speed) > 1e-10 {
		return nil, errc.ErrCarNotStopped
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsReturnCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsReturnCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsAutoDriving(ctx context.Context, req *zzzV1.DevopsAutoDrivingRequest) (*zzzV1.DevopsAutoDrivingReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "自动驾驶(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_AUTO_DRIVING)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if !util.InSlice(metric.DrivingState, []fieldstate.DrivingState{
		fieldstate.DrivingState_Maintain_Manual,
		fieldstate.DrivingState_Maintain_Remote,
	}) {

		return nil, s.toSvcErrf(ctx, "not support switch auto driving")
	}
	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Maintain_Auto, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to maintain auto")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsAutoDriving(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsAutoDriving error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsManualDriving(ctx context.Context, req *zzzV1.DevopsManualDrivingRequest) (*zzzV1.DevopsManualDrivingReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "手动驾驶(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_MANUAL_DRIVING)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	if !util.InSlice(metric.DrivingState, []fieldstate.DrivingState{
		fieldstate.DrivingState_Maintain_Lock,
		fieldstate.DrivingState_Maintain_Auto,
		fieldstate.DrivingState_Maintain_Remote,
	}) {

		return nil, s.toSvcErrf(ctx, "not support switch manual driving")
	}
	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, fieldstate.DrivingState_Maintain_Manual, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			return nil, s.toSvcErrf(ctx, "unsupport switch to maintain manual")
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsManualDriving(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsManualDriving error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsStartCameraStream(ctx context.Context, req *zzzV1.DevopsStartCameraStreamRequest) (*zzzV1.DevopsStartCameraStreamReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "开启摄像头流(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_START_CAMERA_STREAM)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsStartCameraStream(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsStartCameraStream error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DevopsStopCameraStream(ctx context.Context, req *zzzV1.DevopsStopCameraStreamRequest) (*zzzV1.DevopsStopCameraStreamReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "停止摄像头流(运维)")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DEVOPS_STOP_CAMERA_STREAM)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	reply, err := s.grpcc.CarProxyGrpc().DevopsStopCameraStream(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DevopsStopCameraStream error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) AdminReturnCar(ctx context.Context, req *zzzV1.AdminReturnCarRequest) (*zzzV1.AdminReturnCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "后台还车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_RETURN_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	// 检查车辆是否停稳
	if math.Abs(metric.Speed) > 1e-10 {
		return nil, errc.ErrCarNotStopped
	}

	reply, err := s.grpcc.CarProxyGrpc().AdminReturnCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminReturnCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) AdminUpdateMapVersion(ctx context.Context, req *zzzV1.AdminUpdateMapVersionRequest) (*zzzV1.AdminUpdateMapVersionReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "更新地图版本")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_UPDATE_MAP_VERSION)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminUpdateMapVersion(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminUpdateMapVersion error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) AdminUpdateStaticConfigs(ctx context.Context, req *zzzV1.AdminUpdateStaticConfigsRequest) (*zzzV1.AdminUpdateStaticConfigsReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "更新静态配置")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_UPDATE_STATIC_CONFIGS)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminUpdateStaticConfigs(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminUpdateStaticConfigs error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) AdminQueryLogBagFiles(ctx context.Context, req *zzzV1.AdminQueryLogBagFilesRequest) (*zzzV1.AdminQueryLogBagFilesReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "查询车辆日志")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_QUERY_LOG_BAG_FILES)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminQueryLogBagFiles(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminQueryLogBagFiles error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) AdminPackUploadFiles(ctx context.Context, req *zzzV1.AdminUploadLogBagFilesRequest) (*zzzV1.AdminUploadLogBagFilesReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "上传车辆日志")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_PACK_UPLOAD_FILES)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminPackUploadFiles(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminPackUploadFiles error: %w", err)
	}

	return reply, nil
}

// 管理后台远程登录
func (s *CarControlService) AdminRemoteOperationLogin(ctx context.Context, req *zzzV1.AdminRemoteOperationLoginRequest) (*zzzV1.AdminRemoteOperationLoginReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "管理员远程登录")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_REMOTE_OPERATION_LOGIN)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminRemoteOperationLogin(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminRemoteOperationLogin error: %w", err)
	}

	return reply, nil
}

// 管理后台远程退出
func (s *CarControlService) AdminRemoteOperationLogout(ctx context.Context, req *zzzV1.AdminRemoteOperationLogoutRequest) (*zzzV1.AdminRemoteOperationLogoutReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "管理员远程退出")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_REMOTE_OPERATION_LOGOUT)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminRemoteOperationLogout(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminRemoteOperationLogout error: %w", err)
	}

	return reply, nil
}

// 管理后台部署OTA版本
func (s *CarControlService) AdminDeployOtaVersion(ctx context.Context, req *zzzV1.AdminDeployOtaVersionRequest) (*zzzV1.AdminDeployOtaVersionReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "管理员部署OTA版本")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_DEPLOY_OTA_VERSION)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminDeployOtaVersion(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminDeployOtaVersion error: %w", err)
	}

	return reply, nil
}

// 管理后台部署OTA版本
func (s *CarControlService) AdminUpdateFlightRoutes(ctx context.Context, req *zzzV1.AdminUpdateFlightRoutesRequest) (*zzzV1.AdminUpdateFlightRoutesReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "管理员更新班次路线")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_ADMIN_UPDATE_FLIGHT_ROUTES)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().AdminUpdateFlightRoutes(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.AdminUpdateFlightRoutes error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) TaskSystemReturnCar(ctx context.Context, req *zzzV1.TaskSystemReturnCarRequest) (*zzzV1.TaskSystemReturnCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "系统还车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_TASK_SYSTEM_RETURN_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().TaskSystemReturnCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.TaskSystemReturnCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) TaskSystemUpdateFlightSeat(ctx context.Context, req *zzzV1.TaskSystemUpdateFlightSeatRequest) (*zzzV1.TaskSystemUpdateFlightSeatReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "更新车辆座位信息")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("biz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_TASK_SYSTEM_UPDATE_FLIGHT_SEAT)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().TaskSystemUpdateFlightSeat(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.TaskSystemUpdateFlightSeat error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DispatchPlanPath(ctx context.Context, req *zzzV1.DispatchPlanPathRequest) (*zzzV1.DispatchPlanPathReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "调度路径规划")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DISPATCH_PLAN_PATH)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().DispatchPlanPath(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DispatchPlanPath error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DispatchStart(ctx context.Context, req *zzzV1.DispatchStartRequest) (*zzzV1.DispatchStartReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "开始调度")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DISPATCH_START)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().DispatchStart(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DispatchStart error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DispatchRestart(ctx context.Context, req *zzzV1.DispatchRestartRequest) (*zzzV1.DispatchRestartReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "重启调度")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DISPATCH_RESTART)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	reply, err := s.grpcc.CarProxyGrpc().DispatchRestart(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DispatchRestart error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) DispatchLockCar(ctx context.Context, req *zzzV1.DispatchLockCarRequest) (*zzzV1.DispatchLockCarReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	// 生成日志
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, s.toSvcErrf(ctx, "metadatac.ExtractOperator error: %w", err)
	}
	operateLog, err := s.genCarOperationLog(ctx, operator, req.DeviceId, "调度锁车")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "genCarOperationLog error: %w", err)
	}

	// 记录日志
	defer func() {
		if abc := recover(); abc != nil {
			err = fmt.Errorf("panic: %v", abc)
			operateLog.OperateResult = fmt.Sprintf("panic: %v", abc)
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else if err != nil {
			operateLog.OperateResult = err.Error()
			operateLog.OperateState = fieldstate.CarOperateState_Fail
		} else {
			operateLog.OperateResult = "成功"
			operateLog.OperateState = fieldstate.CarOperateState_Succ
		}

		if _, err := s.biz.AddCarOperationLog(ctx, operateLog); err != nil {
			s.log.Errorf("carCtlBiz.AddCarOperationLog error: %v", err)
		}
	}()

	// 检查操作权限
	err = s.checkAuth(ctx, operator, req.DeviceId, zzzV1.Action_ACTION_DISPATCH_LOCK_CAR)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "checkAuth error: %w", err)
	}

	// 查询车辆指标
	metric, err := s.biz.GetLogMetric(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.getLogMetric error: %w", err)
	}

	operateLog.CarLongitude = util.ToPtr(metric.Lon)
	operateLog.CarLatitude = util.ToPtr(metric.Lat)
	operateLog.CarSpeed = util.ToPtr(metric.Speed)
	operateLog.CarPower = util.ToPtr(metric.Power)
	operateLog.CarStatus = util.ToPtr(metric.DrivingStateStr)

	toDrivingState := fieldstate.DrivingState_Operation_Lock
	if req.Data.IsMaintain {
		toDrivingState = fieldstate.DrivingState_Maintain_Lock
	}

	if metric.SupportType > 0 {
		isSupport, err := s.ifSupportType(metric.DrivingState, toDrivingState, metric.SupportType)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "ifSupportType error: %w", err)

		} else if !isSupport {
			if req.Data.IsMaintain {
				return nil, s.toSvcErrf(ctx, "unsupport switch to maintain lock")

			} else {
				return nil, s.toSvcErrf(ctx, "unsupport switch to operation lock")
			}
		}
	}

	reply, err := s.grpcc.CarProxyGrpc().DispatchLockCar(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proxy.DispatchLockCar error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) CommonCheckOnline(ctx context.Context, req *zzzV1.CommonCheckOnlineRequest) (*zzzV1.CommonCheckOnlineReply, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "carCtlBiz.GetCarByDeviceID error: %w", err)
	}

	reply, err := s.grpcc.CarProxyGrpc().CommonCheckOnline(ctx, req, filterc.WithMetadata(map[string]string{
		metadatac.Key_InstanceId: car.CarproxyID,
	}))
	if err != nil {
		if errors.Is(err, errc.ErrNoAvailableNode) {
			return &zzzV1.CommonCheckOnlineReply{
				IsOnline: false,
			}, nil
		}
		return nil, s.toSvcErrf(ctx, "rpc.CommonCheckOnline error: %w", err)
	}

	return reply, nil
}

func (s *CarControlService) checkAuth(ctx context.Context, operator *zzzV1.Operator, deviceId string, action zzzV1.Action) error {
	reply, err := s.grpcc.CarAuthGrpc().CheckAuth(ctx, &carauthV1.CheckAuthRequest{
		User:     operator,
		DeviceId: deviceId,
		Action:   action,
	})
	if err != nil {
		return fmt.Errorf("grpc.CheckAuth error: %w", errc.FromGrpcServiceError(err))
	}

	if !reply.IsPermission {
		return errc.NewError(errc.CodeUserNoAuth, "no permission")
	}

	return nil
}

func (s *CarControlService) genCarOperationLog(ctx context.Context, operator *zzzV1.Operator, deviceId string, action string) (*ent.CarsOperateLog, error) {
	car, err := s.biz.GetCarByDeviceID(ctx, deviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "b.GetCarByDeviceID error: %w", err)
	}

	return &ent.CarsOperateLog{
		ScenicAreaID:  car.ScenicAreaID,
		Origin:        operator.Origin.String(),
		OriginIP:      operator.ClientIp,
		OriginUID:     int(operator.UserId),
		CarID:         car.ID,
		DeviceID:      car.DeviceID,
		OperateAction: action,
	}, nil
}

// ifSupportType 是否支持切换状态
/*
  CAN_NOT = 0;                  // 都不支持
  CAN_MANUAL = 1;               // 手动
  CAN_AUTO = 2;                 // 自动
  CAN_REMOTE = 4;               // 远程
  CAN_MANUAL_AUTO = 3;          // 手动，自动
  CAN_MANUAL_REMOTE = 5;        // 手动，远程
  CAN_AUTO_REMOTE = 6;          // 自动，远程
  CAN_MANUAL_AUTO_REMOTE = 7;   // 手动，自动，远程
*/
func (s *CarControlService) ifSupportType(drivingState fieldstate.DrivingState, toDrivingState fieldstate.DrivingState, supports int64) (bool, error) {
	switch toDrivingState {
	case fieldstate.DrivingState_Operation_Lock:
		// 切换运营锁车
		return true, nil
	case fieldstate.DrivingState_Maintain_Lock:
		// 切换运维锁车
		return true, nil
	case fieldstate.DrivingState_Operation_Manual:
		// 切换运营手动
		if database.IsDrivingStateOperation(int(drivingState)) && (supports == 1 || supports == 3 || supports == 5 || supports == 7) {
			return true, nil
		}
	case fieldstate.DrivingState_Maintain_Manual:
		// 切换运维手动
		if database.IsDrivingStateMaintain(int(drivingState)) && (supports == 1 || supports == 3 || supports == 5 || supports == 7) {
			return true, nil
		}
	case fieldstate.DrivingState_Operation_Auto:
		// 切换运营自动
		if database.IsDrivingStateOperation(int(drivingState)) && (supports == 2 || supports == 3 || supports == 6 || supports == 7) {
			return true, nil
		}
	case fieldstate.DrivingState_Maintain_Auto:
		// 切换运维自动
		if database.IsDrivingStateMaintain(int(drivingState)) && (supports == 2 || supports == 3 || supports == 6 || supports == 7) {
			return true, nil
		}
	case fieldstate.DrivingState_Maintain_Remote:
		// 切换运维远程
		if database.IsDrivingStateMaintain(int(drivingState)) && (supports == 4 || supports == 5 || supports == 6 || supports == 7) {
			return true, nil
		}
	default:
		return false, fmt.Errorf("unsupport type %d", toDrivingState)
	}

	return false, nil
}

func (s *CarControlService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *CarControlService) toSvcErr(ctx context.Context, err error) error {
	return errc.ToGrpcServiceError(err)
}
