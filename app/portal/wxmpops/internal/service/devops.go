package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"grmicro/app/portal/wxmpops/internal/biz"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	devopsV1 "grmicro/pkg/pb/portal/wxmpops/v1"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	confV1 "grmicro/pkg/pb/config/v1"

	"grmicro/app/portal/wxmpops/internal/repo"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/jwt"
	"grmicro/pkg/libs/metadatac"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"
	"grmicro/pkg/libs/util/setime"
	"grmicro/pkg/libs/wxutil"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	fsV1 "grmicro/pkg/pb/micro/filestorage/v1"

	mapV1 "grmicro/pkg/pb/micro/parkmap/v1"
)

type DevopsUser struct {
	ID     int    `json:"i,omitempty"`
	OpenID string `json:"o,omitempty"`
}

type DevopsService struct {
	devopsV1.UnimplementedDevopsServer
	infraConf *confV1.Infra
	appConf   *confV1.App

	biz *biz.Devopsbiz

	log   *log.Helper
	grpcc grpcc.IClient
}

func NewDevopsService(infraConf *confV1.Infra, appConf *confV1.App, biz *biz.Devopsbiz, grpcc grpcc.IClient, logger log.Logger) *DevopsService {
	return &DevopsService{
		infraConf: infraConf,
		appConf:   appConf,
		biz:       biz,
		grpcc:     grpcc,
		log:       log.NewHelper(logger),
	}
}

func (s *DevopsService) Login(ctx context.Context, req *devopsV1.LoginRequest) (*devopsV1.LoginReply, error) {
	if req.Wxcode == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "wxcode empty"))
	}

	devopsConf := s.appConf.OpsWxmp
	if devopsConf == nil {
		return nil, fmt.Errorf("config app.devops_wxmp not found")
	}

	openid, err := wxutil.GetOpenId(ctx, devopsConf.AppId, devopsConf.AppSecret, req.Wxcode)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getWxOpenID error: %w", err))
	}

	user, err := s.biz.GetDevopsUserByOpenID(ctx, openid)
	if err != nil {
		if ent.IsNotFound(err) {
			return &devopsV1.LoginReply{
				Code:    SuccessCode,
				Message: SuccessOperate,
				Data:    nil,
			}, nil
		}
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUserByOpenID error: %w", err))
	}

	token, err := s.generateToken(DevopsUser{
		ID:     user.ID,
		OpenID: user.OpenID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("generateToken error: %w", err))
	}

	scenicAreaId := 0
	if len(user.ScenicAreaIds) > 0 {
		scenicAreaId = user.ScenicAreaIds[0]
	}

	return &devopsV1.LoginReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.User{
			Id:            int32(user.ID),
			Username:      user.Username,
			Nickname:      user.Nickname,
			AvatarUrl:     user.AvatarURL,
			Phone:         user.Phone,
			Token:         token,
			ScenicAreaId:  int32(scenicAreaId),
			ScenicAreaIds: util.IntTSlice[int32](user.ScenicAreaIds),
		},
	}, nil
}

// BindAccount 绑定账号
func (s *DevopsService) BindAccount(ctx context.Context, req *devopsV1.BindAccountRequest) (*devopsV1.BindAccountReply, error) {
	if req.Wxcode == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "wxcode empty"))
	}

	devopsConf := s.appConf.OpsWxmp
	if devopsConf == nil {
		return nil, fmt.Errorf("config app.devops_wxmp not found")
	}

	openid, err := wxutil.GetOpenId(ctx, devopsConf.AppId, devopsConf.AppSecret, req.Wxcode)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getWxOpenID error: %w", err))
	}

	user, err := s.biz.BindAccount(ctx, req.Phone, req.Password, openid)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.BindAccount error: %w", err))
	}

	token, err := s.generateToken(DevopsUser{
		ID:     user.ID,
		OpenID: user.OpenID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("generateToken error: %w", err))
	}
	scenicAreaId := 0
	if len(user.ScenicAreaIds) > 0 {
		scenicAreaId = user.ScenicAreaIds[0]
	}

	return &devopsV1.BindAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.User{
			Id:            int32(user.ID),
			Username:      user.Username,
			Nickname:      user.Nickname,
			AvatarUrl:     user.AvatarURL,
			Phone:         user.Phone,
			Token:         token,
			ScenicAreaId:  int32(scenicAreaId),
			ScenicAreaIds: util.IntTSlice[int32](user.ScenicAreaIds),
		},
	}, nil
}

// UnbindAccount 解绑账号
func (s *DevopsService) UnbindAccount(ctx context.Context, req *devopsV1.UnbindAccountRequest) (*devopsV1.UnbindAccountReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	err = s.biz.UnbindAccount(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UnbindAccount error: %w", err))
	}

	return &devopsV1.UnbindAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateAvatar 更新头像
func (s *DevopsService) UpdateAvatar(ctx context.Context, req *devopsV1.UpdateAvatarRequest) (*devopsV1.UpdateAvatarReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}
	userId := userClaim.ID

	// 处理上传的图片数据
	imageBytes := req.GetImage()
	if len(imageBytes) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("image is empty"))
	}

	ctxg := s.operatorContext(ctx, userId)
	avatar, err := s.grpcc.FileStorageGrpc().SaveFile(ctxg, &fsV1.SaveFileRequest{
		ScenicAreaId: 0,
		CreatorId:    int32(userId),
		Group:        "headimg",
		FileType:     int32(fieldtype.FileType_Image),
		FileCategory: int32(fieldtype.FileCategory_Avatar),
		FileSuffix:   ".jpg",
		MimeType:     "image/jpg",
		FileData:     imageBytes,
		StorageType:  int32(fieldtype.StorageType_Local),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.SaveFile error: %w", err))
	}

	_, err = s.biz.UpdateDevopsUser(ctx, &repo.UpdateDevopsUser{
		ID:        userId,
		AvatarURL: avatar.FilePath,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdateDevopsUser error: %w", err))
	}

	return &devopsV1.UpdateAvatarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    avatar.DownloadUrl,
	}, nil
}

// UpdateAccount 更新账号
func (s *DevopsService) UpdateAccount(ctx context.Context, req *devopsV1.UpdateAccountRequest) (*devopsV1.UpdateAccountReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	_, err = s.biz.UpdateDevopsUser(ctx, &repo.UpdateDevopsUser{
		ID:       userClaim.ID,
		Username: req.Username,
		Phone:    req.Phone,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdateDevopsUser error: %w", err))
	}

	return &devopsV1.UpdateAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdatePassword 更新密码
func (s *DevopsService) UpdatePassword(ctx context.Context, req *devopsV1.UpdatePasswordRequest) (*devopsV1.UpdatePasswordReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	_, err = s.biz.UpdatePassword(ctx, userClaim.ID, req.OldPassword, req.NewPassword)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdatePassword error: %w", err))
	}

	return &devopsV1.UpdatePasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *DevopsService) GetScenicAreas(ctx context.Context, empty *emptypb.Empty) (*devopsV1.GetScenicAreasReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	scenicAreas, err := s.biz.GetScenicAreas(ctx, user.ScenicAreaIds)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreas error: %w", err))
	}

	var list []*devopsV1.ScenicArea
	for _, area := range scenicAreas {
		list = append(list, &devopsV1.ScenicArea{
			Id:      int32(area.ID),
			Name:    area.Name,
			Code:    area.Code,
			Address: area.Address,
			WgsLon:  area.WgsLon,
			WgsLat:  area.WgsLat,
			GcjLon:  area.GcjLon,
			GcjLat:  area.GcjLat,
			BdLon:   area.BdLon,
			BdLat:   area.BdLat,
		})
	}

	return &devopsV1.GetScenicAreasReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// GetCars 车辆列表
func (s *DevopsService) GetCars(ctx context.Context, req *devopsV1.GetCarsRequest) (*devopsV1.GetCarsReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	scenicAreaId := int(req.ScenicAreaId)
	if req.ScenicAreaId <= 0 {
		if len(user.ScenicAreaIds) == 0 {
			return nil, s.toSvcErr(ctx, fmt.Errorf("scenicAreaId is empty"))
		}
		scenicAreaId = user.ScenicAreaIds[0]

	} else if !util.InSlice(scenicAreaId, user.ScenicAreaIds) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no permission"))
	}

	cars, err := s.biz.GetScenicAreaCars(ctx, scenicAreaId, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCars error: %w", err))
	}

	stime, etime := setime.GetSETimeCurrentDay()
	ccount, fcount, err := s.biz.GetCarOrderCount(ctx, scenicAreaId, stime, etime)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarOrderCount error: %w", err))
	}

	var list []*devopsV1.Cars
	for _, car := range cars {
		list = append(list, &devopsV1.Cars{
			Id:                    int32(car.ID),
			Name:                  car.CarName,
			LicensePlate:          car.LicensePlate,
			DeviceId:              car.DeviceID,
			UseState:              int32(car.UseState),
			DrivingState:          int32(car.DrivingState),
			MixedState:            s.carMixedState(car),
			RemainingBattery:      int32(car.PowerRemaining),
			DailyOrderCount:       int32(ccount[car.ID]),
			DailyFinishOrderCount: int32(fcount[car.ID]),
			TotalOrderCount:       int32(car.TotalOrderCount),
		})
	}

	return &devopsV1.GetCarsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// GetCarsOnMap 车辆列表-地图模式
func (s *DevopsService) GetCarsOnMap(ctx context.Context, req *devopsV1.GetCarsOnMapRequest) (*devopsV1.GetCarsOnMapReply, error) {

	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	scenicAreaId := int(req.ScenicAreaId)
	if req.ScenicAreaId <= 0 {
		if len(user.ScenicAreaIds) == 0 {
			return nil, s.toSvcErr(ctx, fmt.Errorf("scenicAreaId is empty"))
		}
		scenicAreaId = user.ScenicAreaIds[0]

	} else if !util.InSlice(scenicAreaId, user.ScenicAreaIds) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no permission"))
	}

	cars, err := s.biz.GetScenicAreaCars(ctx, scenicAreaId, "")
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCars error: %w", err))
	}

	stime, etime := setime.GetSETimeCurrentDay()
	ccount, fcount, err := s.biz.GetCarOrderCount(ctx, scenicAreaId, stime, etime)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarOrderCount error: %w", err))
	}

	var list []*devopsV1.CarsOnMap
	for _, car := range cars {
		var fullLonLat lonlat.FullLonLat
		reply, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CarLonLat error: %w", err))

		} else if reply.Coord != nil {
			fullLonLat = lonlat.WGS84ToFull(reply.Coord.LonWgs84, reply.Coord.LatWgs84)
		}

		reply2, err := s.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CarHeading error: %w", err))
		}
		carHeading := reply2.Heading

		list = append(list, &devopsV1.CarsOnMap{
			Id:                    int32(car.ID),
			Name:                  car.CarName,
			LicensePlate:          car.LicensePlate,
			DeviceId:              car.DeviceID,
			UseState:              int32(car.UseState),
			DrivingState:          int32(car.DrivingState),
			MixedState:            s.carMixedState(car),
			RemainingBattery:      int32(car.PowerRemaining),
			DailyOrderCount:       int32(ccount[car.ID]),
			DailyFinishOrderCount: int32(fcount[car.ID]),
			TotalOrderCount:       int32(car.TotalOrderCount),
			WgsLon:                fullLonLat.WgsLon,
			WgsLat:                fullLonLat.WgsLat,
			GcjLon:                fullLonLat.GcjLon,
			GcjLat:                fullLonLat.GcjLat,
			BdLon:                 fullLonLat.BdLon,
			BdLat:                 fullLonLat.BdLat,
			CarHeading:            float64(carHeading),
		})
	}

	return &devopsV1.GetCarsOnMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// GetCar 车辆详情
func (s *DevopsService) GetCar(ctx context.Context, req *devopsV1.GetCarRequest) (*devopsV1.GetCarReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.Id))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	pbCar := &devopsV1.Car{
		Id:               int32(car.ID),
		Name:             car.CarName,
		DeviceId:         car.DeviceID,
		DrivingState:     int32(car.DrivingState),
		RemainingBattery: int32(car.PowerRemaining),
		MixedState:       s.carMixedState(car),
		OrderId:          int32(car.UseOrderID),
	}

	reply, err := s.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CommonCheckOnline error: %w", err))
	}

	if reply.IsOnline {
		var fullLonLat lonlat.FullLonLat
		reply2, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarLonLat error: %w", err))
		} else if reply2.Coord != nil {
			fullLonLat = lonlat.WGS84ToFull(reply2.Coord.LonWgs84, reply2.Coord.LatWgs84)
		}

		pbCar.WgsLon = fullLonLat.WgsLon
		pbCar.WgsLat = fullLonLat.WgsLat
		pbCar.GcjLon = fullLonLat.GcjLon
		pbCar.GcjLat = fullLonLat.GcjLat
		pbCar.BdLon = fullLonLat.BdLon
		pbCar.BdLat = fullLonLat.BdLat

		reply3, err := s.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if !errors.Is(err, errc.ErrCarMeasureNotFound) {
				return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarHeading error: %w", err))
			}
			pbCar.CarHeading = 0
		}
		pbCar.CarHeading = float64(reply3.Heading)

		reply4, err := s.grpcc.CarMeasureGrpc().CarSpeed(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarHeading error: %w", err))
		}
		pbCar.CarSpeed = float64(reply4.Speed)
	}

	if car.UseOrderID > 0 {
		order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
			OrderId: int32(car.UseOrderID),
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetOrder error: %w", err))
		}

		pbCar.UserPhone = order.Phone
		pbCar.EmergencyState = int32(order.EmergencyState)
	}

	return &devopsV1.GetCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    pbCar,
	}, nil
}

// GetOrder 订单详情
func (s *DevopsService) GetOrder(ctx context.Context, req *devopsV1.GetOrderRequest) (*devopsV1.GetOrderReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	var pbOrder *devopsV1.Order
	if car.UseOrderID > 0 {
		order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
			OrderId: int32(car.UseOrderID),
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
		}

		pbOrder = &devopsV1.Order{
			Id:                int32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			OrderAmount:       float32(order.OrderAmount) / 100,
			DepositAmount:     float32(order.DepositAmount) / 100,
			RefundAmount:      float32(order.RefundedAmount) / 100,
			OrderState:        int32(order.OrderState),
			DepositState:      int32(order.DepositState),
			RefundState:       int32(order.RefundState),
			EmergencyState:    int32(order.EmergencyState),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
			UserPhone:         order.Phone,
			CarName:           order.CarName,
			CarId:             int32(order.CarId),
		}
	}

	return &devopsV1.GetOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    pbOrder,
	}, nil
}

// GetCarMetric 获取车辆指标
func (s *DevopsService) GetCarMetric(ctx context.Context, req *devopsV1.GetCarMetricRequest) (*devopsV1.GetCarMetricReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	groupMetric, err := s.biz.GetModelMetric(ctx, car.ModelID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetModelMetric error: %w", err))
	}

	var groups []*devopsV1.GetCarMetricReply_Data_Group
	for _, group := range groupMetric {
		var metrics []*devopsV1.GetCarMetricReply_Data_Group_Metric

		reply, err := s.grpcc.CarMeasureGrpc().CarMeasure(ctx, &carmeasureV1.CarMeasureRequest{
			DeviceId: car.DeviceID,
			Key:      group.Name,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarMeasure error: %w", err))
		}
		carMeasure := reply.Measure

		for _, param := range group.Params {
			var value string
			val, ok := carMeasure[param.ParamName]
			if ok {
				value = fmt.Sprintf("%v", val)
			}
			metrics = append(metrics, &devopsV1.GetCarMetricReply_Data_Group_Metric{
				Key:   param.ParamRemark,
				Value: value,
			})
		}

		groups = append(groups, &devopsV1.GetCarMetricReply_Data_Group{
			Name:    group.Remark,
			Metrics: metrics,
		})
	}

	return &devopsV1.GetCarMetricReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.GetCarMetricReply_Data{
			Groups: groups,
		},
	}, nil
}

// EnterMaintain 进入维护模式
func (s *DevopsService) EnterMaintain(ctx context.Context, req *devopsV1.EnterMaintainRequest) (*devopsV1.EnterMaintainReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsEnterMaintainMode(ctxg, &zzzV1.DevopsEnterMaintainModeRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.EnterMaintainMode error: %w", err))
	}

	return &devopsV1.EnterMaintainReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ExitMaintain 退出维护模式
func (s *DevopsService) ExitMaintain(ctx context.Context, req *devopsV1.ExitMaintainRequest) (*devopsV1.ExitMaintainReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsExitMaintainMode(ctxg, &zzzV1.DevopsExitMaintainModeRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.ExitMaintainMode error: %w", err))
	}

	return &devopsV1.ExitMaintainReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// MaintainLock 维护锁车
func (s *DevopsService) MaintainLock(ctx context.Context, req *devopsV1.MaintainLockRequest) (*devopsV1.MaintainLockReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsLockCar(ctxg, &zzzV1.DevopsLockCarRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.DevopsLockCar error: %w", err))
	}

	return &devopsV1.MaintainLockReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// MaintainUnlock 维护解锁
func (s *DevopsService) MaintainUnlock(ctx context.Context, req *devopsV1.MaintainUnlockRequest) (*devopsV1.MaintainUnlockReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsUnlockCar(ctxg, &zzzV1.DevopsUnlockCarRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.DevopsUnlockCar error: %w", err))
	}

	return &devopsV1.MaintainUnlockReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// SetEndPoint 设置目的地
func (s *DevopsService) AdminSetEndPoint(ctx context.Context, req *devopsV1.SetEndPointRequest) (*devopsV1.SetEndPointReply, error) {
	return nil, fmt.Errorf("unsupport set end point in applet")
}

// MaintainAuto 运维自动
func (s *DevopsService) MaintainAuto(ctx context.Context, req *devopsV1.MaintainAutoRequest) (*devopsV1.MaintainAutoReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsAutoDriving(ctxg, &zzzV1.DevopsAutoDrivingRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.DevopsAutoDriving error: %w", err))
	}

	return &devopsV1.MaintainAutoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// MaintainManual 运维手动
func (s *DevopsService) MaintainManual(ctx context.Context, req *devopsV1.MaintainManualRequest) (*devopsV1.MaintainManualReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCat error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().DevopsManualDriving(ctxg, &zzzV1.DevopsManualDrivingRequest{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.DevopsManualDriving error: %w", err))
	}

	return &devopsV1.MaintainManualReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// GetOrderList 订单列表
func (s *DevopsService) GetOrderList(ctx context.Context, req *devopsV1.GetOrderListRequest) (*devopsV1.GetOrderListReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	var states []int
	switch req.State {
	case 1: // 进行中
		states = append(states, fieldstate.OrderState_PendingUseCar, fieldstate.OrderState_UsingCar)
	case 2: // 退费中
		states = append(states, fieldstate.OrderState_PendingRefund)
	case 3: // 已完成
		states = append(states, fieldstate.OrderState_Completed)
	case 4: // 已取消
		states = append(states, fieldstate.OrderState_Cancelled)
	}

	reply, err := s.grpcc.CarOrderGrpc().GetOrderList(ctx, &orderV1.GetOrderListRequest{
		ScenicAreaIds: util.IntTSlice[int32](user.ScenicAreaIds),
		OrderNo:       req.OrderNo,
		CarId:         req.CarId,
		OrderStates:   util.IntTSlice[int32](states),
		PageNo:        req.Page,
		PageSize:      10,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetOrderList error: %w", err))
	}

	var list []*devopsV1.Order
	for _, order := range reply.Orders {

		list = append(list, &devopsV1.Order{
			Id:                order.Id,
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			OrderAmount:       float32(order.OrderAmount) / 100,
			DepositAmount:     float32(order.DepositAmount) / 100,
			RefundAmount:      float32(order.RefundedAmount) / 100,
			OrderState:        int32(order.OrderState),
			DepositState:      int32(order.DepositState),
			RefundState:       int32(order.RefundState),
			EmergencyState:    int32(order.EmergencyState),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
			UserPhone:         order.Phone,
			CarName:           order.CarName,
			CarId:             int32(order.CarId),
		})
	}

	return &devopsV1.GetOrderListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   reply.PageSize,
		PageNo:     reply.PageNo,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

// EndOrder 结束订单
func (s *DevopsService) EndOrder(ctx context.Context, req *devopsV1.EndOrderRequest) (*devopsV1.EndOrderReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	order, err := s.biz.GetOrder(ctx, user.ScenicAreaIds, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	if _, err = s.grpcc.CarOrderGrpc().FinishOrder(ctxg, &orderV1.FinishOrderRequest{
		OrderId: int32(order.ID),
		Remark:  "运维结束订单",
	}); err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.EndOrder error: %w", err))
	}

	return &devopsV1.EndOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CancelOrder 取消订单
func (s *DevopsService) CancelOrder(ctx context.Context, req *devopsV1.CancelOrderRequest) (*devopsV1.CancelOrderReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	order, err := s.biz.GetOrder(ctx, user.ScenicAreaIds, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	if _, err = s.grpcc.CarOrderGrpc().CancelOrder(ctxg, &orderV1.CancelOrderRequest{
		OrderId: int32(order.ID),
		Reason:  "运维取消订单",
	}); err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.ForceCancelOrder error: %w", err))
	}

	return &devopsV1.CancelOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CancelOrder 取消订单
func (s *DevopsService) CancelEmergencyCall(ctx context.Context, req *devopsV1.CancelEmergencyCallRequest) (*devopsV1.CancelEmergencyCallReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	order, err := s.biz.GetOrder(ctx, user.ScenicAreaIds, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	if _, err = s.grpcc.CarOrderGrpc().CancelSOSEvent(ctxg, &orderV1.CancelSOSEventRequest{
		OrderId: int32(order.ID),
	}); err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.CancelEmergencyCall error: %w", err))
	}

	return &devopsV1.CancelEmergencyCallReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListMapVersions 地图列表
func (s *DevopsService) ListMapVersions(ctx context.Context, req *devopsV1.ListMapVersionsRequest) (*devopsV1.ListMapVersionsReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}
	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	var mapVersion *devopsV1.MapVersion
	if car.MapVersion != "" {
		version, err := s.grpcc.ParkMapGrpc().GetMapVersion(ctx, &mapV1.GetMapVersionRequest{
			ScenicAreaId: int32(car.ScenicAreaID),
			Version:      car.MapVersion,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("mbiz.GetMapVersion error: %w", err))
		}
		mapVersion = &devopsV1.MapVersion{
			Id:         int32(version.Id),
			Version:    version.Version,
			Name:       version.Name,
			Remark:     version.Remark,
			CreateTime: util.FormatTime(util.ToTime(version.CreateTime), 0),
		}
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 100
	}

	offset := (req.PageNo - 1) * req.PageSize

	reply, err := s.grpcc.ParkMapGrpc().GetMapVersions(ctx, &mapV1.GetMapVersionsRequest{
		ScenicAreaIds: util.IntTSlice[int32](user.ScenicAreaIds),
		Name:          "",
		Offset:        int32(offset),
		Limit:         int32(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetMapVersions error: %w", err))
	}

	total := reply.TotalCount

	var list []*devopsV1.MapVersion
	for _, version := range reply.MapVersions {
		list = append(list, &devopsV1.MapVersion{
			Id:         int32(version.Id),
			Version:    version.Version,
			Name:       version.Name,
			Remark:     version.Remark,
			CreateTime: util.FormatTime(util.ToTime(version.CreateTime), 0),
		})
	}

	return &devopsV1.ListMapVersionsReply{
		Code:           SuccessCode,
		Message:        SuccessOperate,
		CurrentVersion: mapVersion,
		List:           list,
		PageSize:       req.PageSize,
		PageNo:         req.PageNo,
		TotalPage:      int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount:     int32(total),
	}, nil
}

// SendMapVersion 发送版本到车辆
func (s *DevopsService) SendMapVersion(ctx context.Context, req *devopsV1.SendMapVersionRequest) (*devopsV1.SendMapVersionReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}
	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	car, err := s.biz.GetCar(ctx, user.ScenicAreaIds, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	_, err = s.grpcc.ParkMapGrpc().GetVersionMap(ctx, &mapV1.GetVersionMapRequest{
		ScenicAreaId: int32(car.ScenicAreaID),
		Version:      req.Version,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("mbiz.GetMapVersion error: %w", err))
	}

	mapManifest, err := s.grpcc.ParkMapGrpc().GetVersionMap(ctx, &mapV1.GetVersionMapRequest{
		ScenicAreaId: int32(car.ScenicAreaID),
		Version:      req.Version,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("mbiz.GetVersionMap error: %w", err))
	}

	mapManifestBs, err := proto.Marshal(mapManifest)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("proto.Marshal error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarControlGrpc().AdminUpdateMapVersion(ctxg, &zzzV1.AdminUpdateMapVersionRequest{
		DeviceId: car.DeviceID,
		Data: &zzzV1.AdminUpdateMapVersionRequest_Data{
			MapManifest: mapManifestBs,
		},
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.AdminUpdateMapVersion error: %w", err))
	}

	return &devopsV1.SendMapVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *DevopsService) GetScenicAreaMap(ctx context.Context, req *devopsV1.GetScenicAreaMapRequest) (*devopsV1.GetScenicAreaMapReply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}
	scenicAreaId := int(req.ScenicAreaId)
	if req.ScenicAreaId <= 0 {
		if len(user.ScenicAreaIds) == 0 {
			return nil, s.toSvcErr(ctx, fmt.Errorf("scenicAreaId is empty"))
		}
		scenicAreaId = user.ScenicAreaIds[0]

	} else if !util.InSlice(scenicAreaId, user.ScenicAreaIds) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("no permission"))
	}

	scenicAreaMap, err := s.grpcc.ParkMapGrpc().GetVersionMap(ctx, &mapV1.GetVersionMapRequest{
		ScenicAreaId: int32(scenicAreaId),
		Version:      "",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaMap error: %w", err))

	} else if scenicAreaMap.MapManifest == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("not found map manifest"))
	}

	parkMap := scenicAreaMap.MapManifest.ParkMap

	var pois []*devopsV1.ParkMap_POI
	for _, poi := range parkMap.Pois {
		var images []*devopsV1.ParkMap_File
		for _, image := range poi.ImageFiles {
			images = append(images, &devopsV1.ParkMap_File{
				FileName:    *image.FileName,
				DownloadUrl: *image.DownloadUrl,
			})
		}

		var audioFile *devopsV1.ParkMap_File
		if poi.AudioFile != nil {
			audioFile = &devopsV1.ParkMap_File{
				FileName:    *poi.AudioFile.FileName,
				DownloadUrl: *poi.AudioFile.DownloadUrl,
			}
		}

		var videoFile *devopsV1.ParkMap_File
		if poi.VedioFile != nil {
			videoFile = &devopsV1.ParkMap_File{
				FileName:    *poi.VedioFile.FileName,
				DownloadUrl: *poi.VedioFile.DownloadUrl,
			}
		}

		pois = append(pois, &devopsV1.ParkMap_POI{
			Id:                *poi.Id,
			Name:              *poi.Name,
			Type:              devopsV1.ParkMap_POI_Type(*poi.Type),
			WgsLon:            *poi.WgsLon,
			WgsLat:            *poi.WgsLat,
			GcjLon:            *poi.GcjLon,
			GcjLat:            *poi.GcjLat,
			BdLon:             *poi.BdLon,
			BdLat:             *poi.BdLat,
			IntroText:         *poi.IntroText,
			ImageFiles:        images,
			AudioFile:         audioFile,
			VedioFile:         videoFile,
			AudioRadius:       *poi.AudioRadius,
			ParkingAreaRadius: *poi.ParkingAreaRadius,
		})
	}

	return &devopsV1.GetScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.ParkMap{
			Version:      *parkMap.Version,
			ScenicAreaId: *parkMap.ScenicAreaId,
			Pois:         pois,
		},
	}, nil
}

func (s *DevopsService) InitRefund25(ctx context.Context, req *devopsV1.InitRefund25Request) (*devopsV1.InitRefund25Reply, error) {
	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	if req.OrderId <= 0 && req.RefundAmount <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "order_id or refund_amount param error")
	}

	refundAmount := int32(req.RefundAmount * 100)
	if refundAmount <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "refund_amount param error"))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetOrder error: %w", err))
	}

	if !util.InSlice(int(order.ScenicAreaId), user.ScenicAreaIds) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeUserNoAuth))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().LaunchOrderRefund(ctxg, &orderV1.LaunchOrderRefundRequest{
		OrderId:      order.Id,
		RefundAmount: refundAmount,
		RefundReason: req.Remark,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.LaunchOrderRefund error: %w", err))
	}

	return &devopsV1.InitRefund25Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *DevopsService) GetRefundList25(ctx context.Context, req *devopsV1.GetRefundList25Request) (*devopsV1.GetRefundList25Reply, error) {
	if req.OrderId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "order_id param error")
	}

	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	_, err = s.biz.GetOrder(ctx, user.ScenicAreaIds, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	reply, err := s.grpcc.CarOrderGrpc().GetOrderRefunds(ctx, &orderV1.GetOrderRefundsRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, fmt.Errorf("obiz.GetRefundList error: %w", err)
	}

	var list []*devopsV1.OrderRefund
	for _, val := range reply.Refunds {
		list = append(list, &devopsV1.OrderRefund{
			Type:         int32(val.Type),
			OrderId:      int32(val.OrderId),
			RefundNo:     val.RefundNo,
			WxRefundId:   val.WxRefundId,
			RefundAmount: float32(val.RefundAmount) / 100,
			State:        int32(val.State),
			Remark:       val.Remark,
			CreateTime:   util.FormatTime(util.ToTime(val.CreateTime), 0),
			FinishTime:   util.FormatTime(util.ToTime(val.FinishTime), 0),
		})
	}

	return &devopsV1.GetRefundList25Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *DevopsService) ValidRefundAmount25(ctx context.Context, req *devopsV1.ValidRefundAmount25Request) (*devopsV1.ValidRefundAmount25Reply, error) {
	if req.OrderId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "order_id param error")
	}

	userClaim, err := s.ValidateToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validate token error: %w", err))
	}

	user, err := s.biz.GetDevopsUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetDevopsUser error: %w", err))
	}

	order, err := s.biz.GetOrder(ctx, user.ScenicAreaIds, int(req.OrderId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	// validRefundAmount := int(0)
	// stime, etime := setime.GetSETimeCurrentDay()
	// if stime.Before(order.CreateTime) && etime.After(order.CreateTime) {
	// 	validRefundAmount = order.DepositAmount - order.RefundedAmount
	// }
	validRefundAmount := order.DepositAmount - order.RefundedAmount

	return &devopsV1.ValidRefundAmount25Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &devopsV1.ValidRefundAmount25Reply_Data{
			ValidRefundAmount: float32(validRefundAmount) / 100,
		},
	}, nil
}

func (s *DevopsService) GetOrderDetail25(ctx context.Context, req *devopsV1.GetOrderDetail25Request) (*devopsV1.GetOrderDetail25Reply, error) {
	var pbOrder *devopsV1.Order
	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
	}

	pbOrder = &devopsV1.Order{
		Id:                int32(order.Id),
		OrderNo:           order.OrderNo,
		DeviceId:          order.DeviceId,
		OrderTimeSecond:   float32(order.UseTimeSecond),
		OrderMileageMeter: float32(order.UseMileageMeter),
		OrderAmount:       float32(order.OrderAmount) / 100,
		DepositAmount:     float32(order.DepositAmount) / 100,
		RefundAmount:      float32(order.RefundedAmount) / 100,
		OrderState:        int32(order.OrderState),
		DepositState:      int32(order.DepositState),
		RefundState:       int32(order.RefundState),
		EmergencyState:    int32(order.EmergencyState),
		CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		UserPhone:         order.Phone,
		CarName:           order.CarName,
		CarId:             int32(order.CarId),
	}

	return &devopsV1.GetOrderDetail25Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    pbOrder,
	}, nil
}

// generateToken 生成JWT token
func (s *DevopsService) generateToken(user DevopsUser) (string, error) {
	return jwt.Encode[DevopsUser](user, []byte(s.appConf.Auth.ServiceKey), time.Now().Add(7*24*time.Hour))
}

// ValidateToken 解析JWT token
func (s *DevopsService) ValidateToken(ctx context.Context) (*DevopsUser, error) {
	tr, _ := transport.FromServerContext(ctx)

	token := tr.RequestHeader().Get("Token")
	if token == "" {
		return nil, errc.NewError(errc.CodeTokenMissing)
	}

	user, err := jwt.Decode[DevopsUser](token, []byte(s.appConf.Auth.ServiceKey))
	if err != nil {
		return nil, fmt.Errorf("jwt.Decode error: %w", err)
	}

	return &user, nil
}

func (s *DevopsService) carMixedState(car *ent.Car) devopsV1.Car_MixedState {

	state := devopsV1.Car_Unknown
	if time.Since(car.AliveTime) > 2*time.Second {
		state = devopsV1.Car_Offline

	} else if database.IsDrivingStateMaintain(car.DrivingState) { // 运维优先级高
		switch car.DrivingState {
		case int(fieldstate.DrivingState_Maintain_Lock):
			state = devopsV1.Car_MaintainLock
		case int(fieldstate.DrivingState_Maintain_Manual):
			state = devopsV1.Car_MaintainManual
		case int(fieldstate.DrivingState_Maintain_Auto):
			state = devopsV1.Car_MaintainAuto
		case int(fieldstate.DrivingState_Maintain_Remote):
			state = devopsV1.Car_MaintainRemote
		case int(fieldstate.DrivingState_Maintain_Fault):
			state = devopsV1.Car_Fault
		}
	} else if car.EmergencyState == fieldstate.EmergencyState_Yes {
		state = devopsV1.Car_Emergency

	} else if database.IsDrivingStateOperation(car.DrivingState) {
		switch car.DrivingState {
		case int(fieldstate.DrivingState_Operation_Auto):
			state = devopsV1.Car_OperationAuto
		case int(fieldstate.DrivingState_Operation_Manual):
			state = devopsV1.Car_OperationManual
		case int(fieldstate.DrivingState_Operation_Lock):
			if car.UseState == fieldstate.CarUseState_Idle {
				state = devopsV1.Car_Idle
			} else {
				state = devopsV1.Car_OperationLock
			}
		case int(fieldstate.DrivingState_Operation_Fault):
			state = devopsV1.Car_Fault
		}
	}

	return state
}

func (s *DevopsService) AccessLog(key string, alog string) {
	s.log.Infow(key, alog)
}

func (s *DevopsService) operatorContext(ctx context.Context, userId int) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_DEVOPS_APPLET,
		Role:     zzzV1.Operator_ROLE_DEVOPS,
		UserId:   int32(userId),
		ClientIp: util.IgnoreError(util.ClientIP(ctx)),
	})
}

func (s *DevopsService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToHttpServiceError(err)
}
