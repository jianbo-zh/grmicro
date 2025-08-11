package biz

import (
	"context"
	"errors"
	"fmt"
	"grmicro/app/portal/wxmpops/internal/repo"
	"time"

	"grmicro/pkg/data/database/ent"

	conf "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrNotFound = errors.New("not found")
)

type Devopsbiz struct {
	app  *conf.App
	repo repo.DevopsRepo
	log  *log.Helper
}

func NewDevopsbiz(app *conf.App, repo repo.DevopsRepo, logger log.Logger) *Devopsbiz {

	return &Devopsbiz{
		app:  app,
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

func (biz *Devopsbiz) GetDevopsUser(ctx context.Context, id int) (*ent.OperationUser, error) {
	return biz.repo.GetDevopsUser(ctx, id)
}

// GetDevopsUserByOpenID 通过openid获取账号
func (biz *Devopsbiz) GetDevopsUserByOpenID(ctx context.Context, openID string) (*ent.OperationUser, error) {
	return biz.repo.GetDevopsUserByOpenID(ctx, openID)
}

// BindAccount 绑定账号
func (biz *Devopsbiz) BindAccount(ctx context.Context, phone string, password string, openID string) (*ent.OperationUser, error) {
	user, err := biz.repo.GetDevopsUserByPhone(ctx, phone)
	if err != nil {
		return nil, fmt.Errorf("repo.GetDevopsUser error: %w", err)
	}

	if len(user.OpenID) > 0 {
		return nil, fmt.Errorf("already bound, cannot be bound again")

	} else if user.Password != util.PasswordHashOps(password) {
		return nil, fmt.Errorf("incorrect password")
	}

	user, err = biz.repo.UpdateDevopsUserOpenID(ctx, user.ID, openID)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateDevopsUserOpenID error: %w", err)
	}

	return user, nil
}

// UnbindAccount 解绑账号
func (biz *Devopsbiz) UnbindAccount(ctx context.Context, userID int) error {
	_, err := biz.repo.UpdateDevopsUserOpenID(ctx, userID, "")
	if err != nil {
		return fmt.Errorf("repo.UpdateDevopsUserOpenID error: %w", err)
	}
	return nil
}

// UpdateDevopsUser 更新用户信息
func (biz *Devopsbiz) UpdateDevopsUser(ctx context.Context, req *repo.UpdateDevopsUser) (*ent.OperationUser, error) {
	if req.Username == "" && req.AvatarURL == "" && req.Phone == "" {
		return nil, fmt.Errorf("update param empty")
	}

	return biz.repo.UpdateDevopsUser(ctx, req)
}

// UpdatePassword 更新密码
func (biz *Devopsbiz) UpdatePassword(ctx context.Context, userID int, oldpw string, newpw string) (*ent.OperationUser, error) {
	user, err := biz.repo.GetDevopsUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetDevopsUser error: %w", err)
	}

	if user.Password != util.PasswordHashOps(oldpw) {
		return nil, fmt.Errorf("incorrect password")
	}

	user, err = biz.repo.UpdateDevopsUserPassword(ctx, user.ID, util.PasswordHashOps(newpw))
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateDevopsUserPassword error: %w", err)
	}

	return user, nil
}

func (biz *Devopsbiz) GetScenicAreas(ctx context.Context, scenicAreaIDs []int) ([]*ent.ScenicArea, error) {
	if len(scenicAreaIDs) == 0 {
		return nil, fmt.Errorf("scenicAreaIDs is empty")
	}

	scenicAreas, err := biz.repo.GetScenicAreas(ctx, scenicAreaIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreas error: %w", err)
	}

	return scenicAreas, nil
}

// GetCars 获取车辆列表
func (biz *Devopsbiz) GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error) {
	return biz.repo.GetScenicArea(ctx, scenicAreaID)
}

// GetCars 获取车辆列表
func (biz *Devopsbiz) GetScenicAreaCars(ctx context.Context, scenicAreaID int, deviceID string) ([]*ent.Car, error) {
	return biz.repo.GetScenicAreaCars(ctx, scenicAreaID, deviceID)
}

// GetCar 获取车辆信息
func (biz *Devopsbiz) GetCar(ctx context.Context, scenicAreaIds []int, id int) (*ent.Car, error) {
	car, err := biz.repo.GetCar(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)

	} else if !util.InSlice(car.ScenicAreaID, scenicAreaIds) {
		return nil, fmt.Errorf("no permission")
	}

	return car, nil
}

// GetCarModel 获取车辆型号信息
func (biz *Devopsbiz) GetCarModel(ctx context.Context, modelId int) (*ent.CarsModels, error) {
	return biz.repo.GetCarModel(ctx, modelId)
}

// GetCar 获取车辆信息
func (biz *Devopsbiz) GetCarByDeviceID(ctx context.Context, scenicAreaIds []int, deviceId string) (*ent.Car, error) {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)

	} else if !util.InSlice(car.ScenicAreaID, scenicAreaIds) {
		return nil, fmt.Errorf("no permission")
	}

	return car, nil
}

// GetScenicAreaOrders 获取车辆订单数量
func (biz *Devopsbiz) GetCarOrderCount(ctx context.Context, scenicAreaID int, startTime time.Time, endTime time.Time) (map[int]int, map[int]int, error) {
	cmaps := make(map[int]int)
	createOrders, err := biz.repo.GetScenicAreaOrders(ctx, scenicAreaID, startTime, endTime)
	if err != nil {
		return nil, nil, fmt.Errorf("repo.GetScenicAreaOrders error: %w", err)
	}
	for _, order := range createOrders {
		if _, exists := cmaps[order.CarID]; !exists {
			cmaps[order.CarID] = 0
		}
		cmaps[order.CarID] += 1
	}

	fmaps := make(map[int]int)
	finishOrders, err := biz.repo.GetScenicAreaFinishOrders(ctx, scenicAreaID, startTime, endTime)
	if err != nil {
		return nil, nil, fmt.Errorf("repo.GetScenicAreaFinishOrders error: %w", err)
	}
	for _, order := range finishOrders {
		if _, exists := fmaps[order.CarID]; !exists {
			fmaps[order.CarID] = 0
		}
		fmaps[order.CarID] += 1
	}

	return cmaps, fmaps, nil
}

// GetOrder 获取订单信息
func (biz *Devopsbiz) GetOrder(ctx context.Context, scenicAreaIds []int, id int) (*ent.Order, error) {
	order, err := biz.repo.GetOrder(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)

	} else if !util.InSlice(order.ScenicAreaID, scenicAreaIds) {
		return nil, fmt.Errorf("no permission")
	}

	return order, nil
}

type GroupMetric struct {
	Remark string
	Name   string
	Params []*ent.CarsModelsGroupsParams
}

// GetModelMetric 型号参数指标
func (biz *Devopsbiz) GetModelMetric(ctx context.Context, modelID int) (map[int]*GroupMetric, error) {
	groups, err := biz.repo.GetModelGroups(ctx, modelID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetModelGroups error: %w", err)

	} else if len(groups) == 0 {
		return nil, nil
	}

	var groupIDs []int
	groupMetrics := make(map[int]*GroupMetric)
	for _, group := range groups {
		groupIDs = append(groupIDs, group.ID)
		groupMetrics[group.ID] = &GroupMetric{
			Remark: group.GroupRemark,
			Name:   group.GroupName,
			Params: nil,
		}
	}

	params, err := biz.repo.GetModelGroupParamsByGroupIDs(ctx, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetModelGroupParamsByGroupIDs error: %w", err)

	} else if len(params) == 0 {
		return nil, nil
	}

	for _, param := range params {
		group := groupMetrics[param.GroupID]
		group.Params = append(group.Params, param)
	}

	return groupMetrics, nil
}

type GetOrderList struct {
	ScenicAreaID int
	State        int
	OrderNo      string
	Offset       int
	Limit        int
}

// GetOrderList 订单列表
func (biz *Devopsbiz) GetOrderList(ctx context.Context, req *repo.GetOrderList) (int, []*ent.Order, error) {
	return biz.repo.GetOrderList(ctx, req)
}
