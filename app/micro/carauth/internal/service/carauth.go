package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"grmicro/app/micro/carauth/internal/biz"

	"github.com/go-kratos/kratos/v2/log"

	errc "grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/keymutex"
	"grmicro/pkg/libs/util"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carauthV1 "grmicro/pkg/pb/micro/carauth/v1"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"
)

// SeizeSets 定义哪些操作集可以抢占哪些操作集
var SeizeSets = map[carauthV1.ActionSet][]carauthV1.ActionSet{
	carauthV1.ActionSet_OPS_DISPATCH_ATTRACTION_CUSTOMERS: {
		carauthV1.ActionSet_USER_RENTAL,
	},
}

// InheritSets 定义哪些操作集可以继承哪些操作集
var InheritSets = map[carauthV1.ActionSet][]carauthV1.ActionSet{
	carauthV1.ActionSet_USER_RENTAL: {
		carauthV1.ActionSet_USER_DISPATCH,
	},
}

type CarAuthService struct {
	carauthV1.UnimplementedCarAuthServer

	carAuth *biz.CarAuthBiz
	log     *log.Helper

	// curMutex 车辆使用权操作的互斥锁
	curMutex *keymutex.KeyMutex

	grpcc grpcc.IClient
}

func NewCarAuthService(grpcc grpcc.IClient, carAuth *biz.CarAuthBiz, logger log.Logger) *CarAuthService {
	carAuthSvc := &CarAuthService{
		carAuth:  carAuth,
		log:      log.NewHelper(logger),
		curMutex: keymutex.NewKeyMutex(),
		grpcc:    grpcc,
	}

	return carAuthSvc
}

// ApplyUseRights 申请车辆使用权
func (s *CarAuthService) ApplyUseRights(ctx context.Context, req *carauthV1.ApplyUseRightsRequest) (*carauthV1.UseRights, error) {
	deviceId := req.DeviceId

	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, errc.ErrNoOperator
	}

	s.curMutex.Lock(deviceId)
	defer s.curMutex.Unlock(deviceId)

	urs, err := s.getCarUseRights(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("s.getCarUseRights error: %w", err)
	}

	var currUseRights *carauthV1.UseRights

	if len(urs) > 0 {
		useRights := urs[len(urs)-1]
		if useRights.User.Role == operator.Role && useRights.User.UserId == operator.UserId {
			// 是否已经申请过
			if useRights.ActionSet == req.ActionSet &&
				useRights.PrnCallback == req.PrnCallback &&
				bytes.Equal(useRights.PrnCallbackParam, req.PrnCallbackParam) {
				currUseRights = useRights
			}

			inheritSets, exists := InheritSets[useRights.ActionSet]
			if exists {
				for _, inheritSet := range inheritSets {
					if inheritSet == req.ActionSet {
						currUseRights = &carauthV1.UseRights{
							User:             operator,
							ActionSet:        req.ActionSet,
							PrnCallback:      req.PrnCallback,
							PrnCallbackParam: req.PrnCallbackParam,
						}
						if !req.Dryrun {
							err = s.setCarUseRights(ctx, deviceId, append(urs, currUseRights))
							if err != nil {
								return nil, fmt.Errorf("s.setCarUseRights error: %w", err)
							}
						}
					}
				}
			}

		} else {
			seizeSets, exists := SeizeSets[useRights.ActionSet]
			if exists {
				for _, seizeSet := range seizeSets {
					if seizeSet == req.ActionSet {
						// 如果是可抢占的操作集，则替换当前使用权
						currUseRights = &carauthV1.UseRights{
							User:             operator,
							ActionSet:        req.ActionSet,
							PrnCallback:      req.PrnCallback,
							PrnCallbackParam: req.PrnCallbackParam,
						}

						if !req.Dryrun {
							// 可被抢占则，通知被抢占者
							for i := len(urs) - 1; i >= 0; i-- {
								useRights := urs[i]
								err = s.passiveReleaseNotify(ctx, useRights.PrnCallback, useRights.PrnCallbackParam, req.ActionSet.String())
								if err != nil {
									s.log.Errorf("passiveReleaseNotify error: %v", err)
								}
							}
							err = s.setCarUseRights(ctx, deviceId, []*carauthV1.UseRights{currUseRights})
							if err != nil {
								return nil, fmt.Errorf("s.setCarUseRights error: %w", err)
							}
						}
					}
				}
			}
		}

	} else {
		currUseRights = &carauthV1.UseRights{
			User:             operator,
			ActionSet:        req.ActionSet,
			PrnCallback:      req.PrnCallback,
			PrnCallbackParam: req.PrnCallbackParam,
		}
		err = s.setCarUseRights(ctx, deviceId, []*carauthV1.UseRights{currUseRights})
		if err != nil {
			return nil, fmt.Errorf("s.setCarUseRights error: %w", err)
		}
	}

	if currUseRights == nil {
		return nil, errc.NewError(errc.CodeCarUseRightsApplyFailed, "未获得车辆使用权")
	}

	return currUseRights, nil
}

// ReleaseUseRights 释放车辆使用权
func (s *CarAuthService) ReleaseUseRights(ctx context.Context, req *carauthV1.ReleaseUseRightsRequest) (*carauthV1.UseRights, error) {
	deviceId := req.DeviceId

	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return nil, errc.ErrNoOperator
	}

	s.curMutex.Lock(req.DeviceId)
	defer s.curMutex.Unlock(req.DeviceId)

	urs, err := s.getCarUseRights(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("s.getCarUseRights error: %w", err)
	}
	if len(urs) == 0 {
		return nil, errc.NewError(errc.CodeCarUseRightsReleaseFailed, "没有车辆使用权")

	} else {
		// 检查最后一个使用权是否匹配
		useRights := urs[len(urs)-1]
		if useRights.User.Role != operator.Role || useRights.User.UserId != operator.UserId || useRights.ActionSet != req.ActionSet {
			return nil, errc.NewError(errc.CodeCarUseRightsReleaseFailed, "车辆使用权不匹配")
		}

		err = s.setCarUseRights(ctx, deviceId, urs[:len(urs)-1])
		if err != nil {
			return nil, fmt.Errorf("s.setCarUseRights error: %w", err)
		}
	}

	return &carauthV1.UseRights{}, nil
}

// CheckAuth 检查是否有操作权限
func (s *CarAuthService) CheckAuth(ctx context.Context, req *carauthV1.CheckAuthRequest) (*carauthV1.CheckAuthReply, error) {
	// return &carauthV1.CheckAuthReply{
	// 	IsPermission: true,
	// }, nil

	useRightsChain, err := s.getCarUseRights(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getCarUseRights error: %w", err)
	}

	// 默认没有权限
	isPermission := false

	switch req.User.Role {
	case zzzV1.Operator_ROLE_USER:
		switch req.Action {
		case
			zzzV1.Action_ACTION_USER_SOS_LOCK_CAR,
			zzzV1.Action_ACTION_USER_LOCK_CAR,
			zzzV1.Action_ACTION_USER_UNLOCK_CAR,
			zzzV1.Action_ACTION_USER_RETURN_CAR,
			zzzV1.Action_ACTION_USER_AUTO_DRIVING,
			zzzV1.Action_ACTION_USER_MANUAL_DRIVING:

			if len(useRightsChain) > 0 {
				useRights := useRightsChain[len(useRightsChain)-1]
				if useRights.User.Role == req.User.Role && useRights.User.UserId == req.User.UserId {
					isPermission = true
				}
			}
		}

	case zzzV1.Operator_ROLE_DEVOPS:
		// switch req.Action {
		// case zzzV1.Action_ACTION_DEVOPS_ENTER_MAINTAIN_MODE,
		// 	zzzV1.Action_ACTION_DEVOPS_EXIT_MAINTAIN_MODE,
		// 	zzzV1.Action_ACTION_DEVOPS_UNLOCK_CAR,
		// 	zzzV1.Action_ACTION_DEVOPS_LOCK_CAR,
		// 	zzzV1.Action_ACTION_DEVOPS_RETURN_CAR,
		// 	zzzV1.Action_ACTION_DEVOPS_AUTO_DRIVING,
		// 	zzzV1.Action_ACTION_DEVOPS_MANUAL_DRIVING,
		// 	zzzV1.Action_ACTION_DEVOPS_START_CAMERA_STREAM,
		// 	zzzV1.Action_ACTION_DEVOPS_STOP_CAMERA_STREAM:

		// 	car, err := s.carAuth.GetCarByDeviceID(ctx, req.DeviceId)
		// 	if err != nil {
		// 		return nil, s.toSvcErrf(ctx, "biz.GetCarByDeviceID error: %w", err)
		// 	}

		// 	devops, err := s.carAuth.GetDevops(ctx, int(req.User.UserId))
		// 	if err != nil {
		// 		return nil, s.toSvcErrf(ctx, "biz.GetDevops error: %w", err)
		// 	}

		// 	if util.InSlice(car.ScenicAreaID, devops.ScenicAreaIds) {
		// 		isPermission = true
		// 	}
		// }
		car, err := s.carAuth.GetCarByDeviceID(ctx, req.DeviceId)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetCarByDeviceID error: %w", err)
		}

		devops, err := s.carAuth.GetDevops(ctx, int(req.User.UserId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetDevops error: %w", err)
		}

		if util.InSlice(car.ScenicAreaID, devops.ScenicAreaIds) {
			isPermission = true
		}
	case zzzV1.Operator_ROLE_ADMIN:
		// switch req.Action {
		// case zzzV1.Action_ACTION_ADMIN_UPDATE_MAP_VERSION,
		// 	zzzV1.Action_ACTION_ADMIN_UPDATE_STATIC_CONFIGS,
		// 	zzzV1.Action_ACTION_ADMIN_RETURN_CAR,
		// 	zzzV1.Action_ACTION_ADMIN_QUERY_LOG_BAG_FILES,
		// 	zzzV1.Action_ACTION_ADMIN_PACK_UPLOAD_FILES,
		// 	zzzV1.Action_ACTION_ADMIN_REMOTE_OPERATION_LOGIN,
		// 	zzzV1.Action_ACTION_ADMIN_REMOTE_OPERATION_LOGOUT,
		// 	zzzV1.Action_ACTION_ADMIN_DEPLOY_OTA_VERSION,
		// 	zzzV1.Action_ACTION_ADMIN_UPDATE_FLIGHT_ROUTES:

		// 	car, err := s.carAuth.GetCarByDeviceID(ctx, req.DeviceId)
		// 	if err != nil {
		// 		return nil, s.toSvcErrf(ctx, "biz.GetCarByDeviceID error: %w", err)
		// 	}

		// 	admin, err := s.carAuth.GetAdmin(ctx, int(req.User.UserId))
		// 	if err != nil {
		// 		return nil, s.toSvcErrf(ctx, "biz.GetAdmin error: %w", err)
		// 	}
		// 	if admin.IsSuper || admin.ScenicAreaID == nil ||
		// 		(admin.ScenicAreaID != nil && *admin.ScenicAreaID == car.ScenicAreaID) {
		// 		isPermission = true
		// 	}
		// }

		car, err := s.carAuth.GetCarByDeviceID(ctx, req.DeviceId)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetCarByDeviceID error: %w", err)
		}

		admin, err := s.carAuth.GetAdmin(ctx, int(req.User.UserId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetAdmin error: %w", err)
		}
		if admin.IsSuper || admin.ScenicAreaID == nil ||
			(admin.ScenicAreaID != nil && *admin.ScenicAreaID == car.ScenicAreaID) {
			isPermission = true
		}

	case zzzV1.Operator_ROLE_TASK_SYSTEM:
		// // 任务系统操作
		// switch req.Action {
		// case zzzV1.Action_ACTION_TASK_SYSTEM_RETURN_CAR,
		// 	zzzV1.Action_ACTION_TASK_SYSTEM_UPDATE_FLIGHT_SEAT:

		// 	// todo:
		// 	isPermission = true
		// }
		isPermission = true

	case zzzV1.Operator_ROLE_DISPATCH_SYSTEM:
		// 调度系统操作
		switch req.Action {
		case zzzV1.Action_ACTION_DISPATCH_PLAN_PATH:
			isPermission = true

		// case zzzV1.Action_ACTION_DISPATCH_START,
		// 	zzzV1.Action_ACTION_DISPATCH_RESTART,
		// 	zzzV1.Action_ACTION_DISPATCH_LOCK_CAR:

		// 	if len(useRightsChain) > 0 {
		// 		useRights := useRightsChain[len(useRightsChain)-1]
		// 		if useRights.User.Role == req.User.Role && useRights.User.UserId == req.User.UserId {
		// 			isPermission = true
		// 		}
		// 	}

		default:
			if len(useRightsChain) > 0 {
				useRights := useRightsChain[len(useRightsChain)-1]
				if useRights.User.Role == req.User.Role && useRights.User.UserId == req.User.UserId {
					isPermission = true
				}
			}
		}

	default:
		fmt.Println("unknown operator: ", req.User.Origin.String(), req.User.Role.String(), req.User.UserId, req.User.ClientIp)
		return nil, s.toSvcErrf(ctx, "unknown user role")
	}

	return &carauthV1.CheckAuthReply{
		IsPermission: isPermission,
	}, nil
}

// getCarUseRights 获取车辆使用权者
func (s *CarAuthService) getCarUseRights(ctx context.Context, deviceID string) ([]*carauthV1.UseRights, error) {
	bs, err := s.carAuth.GetCarUseRights(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("cache.GetCarUseRights error: %w", err)
	}
	if bs == nil {
		return nil, nil
	}
	var useRights []*carauthV1.UseRights
	err = json.Unmarshal(bs, &useRights)
	if err != nil {
		return nil, fmt.Errorf("json.Unmarshal error: %w", err)
	}
	return useRights, nil
}

// setCarUseRights 设置车辆使用权者
func (s *CarAuthService) setCarUseRights(ctx context.Context, deviceID string, useRights []*carauthV1.UseRights) error {
	bs, err := json.Marshal(useRights)
	if err != nil {
		return fmt.Errorf("json.Marshal error: %w", err)
	}
	err = s.carAuth.SetCarUseRights(ctx, deviceID, bs)
	if err != nil {
		return fmt.Errorf("cache.SetCarUseRights error: %w", err)
	}
	return nil
}

// passiveReleaseNotify 被动释放通知
func (s *CarAuthService) passiveReleaseNotify(ctx context.Context, callback carauthV1.PRNCallback, param []byte, reason string) error {
	switch callback {
	case carauthV1.PRNCallback_DISPATCH:
		_, err := s.grpcc.CarDispatchGrpc().ReleaseUseRightsNotify(ctx, &cardispatchV1.ReleaseUseRightsNotifyRequest{
			Param:  param,
			Reason: reason,
		})
		if err != nil {
			return fmt.Errorf("carproxy.ReleaseUseRightsNotify error: %w", err)
		}
	default:
		// nothing to do
	}
	return nil
}

func (s *CarAuthService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *CarAuthService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
