package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	biz "grmicro/app/portal/wxmpuser/internal/biz"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	pb "grmicro/pkg/pb/portal/wxmpuser/v1"

	appletrepo "grmicro/app/portal/wxmpuser/internal/repo"

	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	confV1 "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/jwt"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"
	"grmicro/pkg/libs/wxutil"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"

	mapV1 "grmicro/pkg/pb/micro/parkmap/v1"
)

type User struct {
	ID       int    `json:"i,omitempty"`
	OpenID   string `json:"o,omitempty"`
	Username string `json:"u,omitempty"`
}

type AppletService struct {
	pb.UnimplementedAppletServer
	appConf *confV1.App

	biz *biz.Userbiz

	log *log.Helper

	grpcc grpcc.IClient
}

func NewAppletService(appConf *confV1.App, biz *biz.Userbiz, grpcc grpcc.IClient, logger log.Logger) *AppletService {
	return &AppletService{
		appConf: appConf,
		biz:     biz,
		grpcc:   grpcc,
		log:     log.NewHelper(logger),
	}
}

// Login 登录接口
func (s *AppletService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginReply, error) {
	if req.WxCode == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "wxcode empty"))
	}

	userWxmp := s.appConf.UserWxmp
	if userWxmp == nil {
		return nil, fmt.Errorf("config app.user_wxmp not found")
	}

	openid, err := wxutil.GetOpenId(ctx, userWxmp.AppId, userWxmp.AppSecret, req.WxCode)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getWxOpenID error: %w", err))
	}

	// openid := "o43Gz6zMKhKbCxCkiTAVvo_KIOgc"

	user, err := s.biz.LoginWx(ctx, openid)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.Login error: %w", err))
	}

	token, err := s.generateToken(User{ID: user.ID, OpenID: user.OpenID})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("generate token error: %w", err))
	}

	return &pb.LoginReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.LoginReply_Data{
			Token: token,
			User: &pb.User{
				Nickname:  user.Nickname,
				AvatarUrl: user.AvatarURL,
				Phone:     user.Phone,
			},
		},
	}, nil
}

// ValidateToken 解析JWT token
func (s *AppletService) ValidateToken(ctx context.Context) (*User, error) {
	return s.fromToken(ctx)
}

func (s *AppletService) fromToken(ctx context.Context) (*User, error) {
	tr, _ := transport.FromServerContext(ctx)

	token := tr.RequestHeader().Get("Token")
	if token == "" {
		return nil, errc.NewError(errc.CodeTokenMissing)
	}

	user, err := jwt.Decode[User](token, []byte(s.appConf.Auth.ServiceKey))
	if err != nil {
		return nil, errc.WithError(err, errc.CodeTokenInvalid, "jwt.Decode error")
	}

	return &user, nil
}

// GetUser 获取用户信息
func (s *AppletService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	user, err := s.biz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	return &pb.GetUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.User{
			Nickname:  user.Nickname,
			AvatarUrl: user.AvatarURL,
			Phone:     user.Phone,
		},
	}, nil
}

// UpdateUser 更新用户
func (s *AppletService) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	_, err = s.biz.UpdateUser(ctx, &appletrepo.UpdateUser{
		ID:       userClaim.ID,
		Nickname: req.Nickname,
		Phone:    req.Phone,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdateUser error: %w", err))
	}

	return &pb.UpdateUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UploadAvatar 上传头像
func (s *AppletService) UploadAvatar(ctx context.Context, req *pb.UploadAvatarRequest) (*pb.UploadAvatarReply, error) {

	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}
	userId := userClaim.ID

	// 处理上传的图片数据
	imageBytes := req.GetImage()
	if len(imageBytes) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("image is empty"))
	}

	file, err := s.grpcc.FileStorageGrpc().SaveFile(ctx, &fileV1.SaveFileRequest{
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

	_, err = s.biz.UpdateUser(ctx, &appletrepo.UpdateUser{
		ID:        userId,
		AvatarURL: file.DownloadUrl,
	})
	if err != nil {
		return nil, err
	}

	return &pb.UploadAvatarReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		HeadimgUrl: file.DownloadUrl,
	}, nil
}

// GetScenicAreas 景区列表
func (s *AppletService) GetScenicAreas(ctx context.Context, req *pb.GetScenicAreasRequest) (*pb.GetScenicAreasReply, error) {
	scenicAreas, err := s.biz.GetScenicAreas(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.FindScenicAreas error: %w", err))
	}

	var list []*pb.ScenicArea
	for _, scenicArea := range scenicAreas {
		list = append(list, &pb.ScenicArea{
			Id:      int32(scenicArea.ID),
			Code:    scenicArea.Code,
			Name:    scenicArea.Name,
			Address: scenicArea.Address,
			WgsLon:  scenicArea.WgsLon,
			WgsLat:  scenicArea.WgsLat,
			GcjLon:  scenicArea.GcjLon,
			GcjLat:  scenicArea.GcjLat,
			BdLon:   scenicArea.BdLon,
			BdLat:   scenicArea.BdLat,
		})
	}
	if len(list) > 0 && req.GcjLon != 0 && req.GcjLat != 0 {
		sort.Slice(list, func(i, j int) bool {
			di := lonlat.GpsDistance(list[i].GcjLat, list[i].GcjLon, req.GcjLat, req.GcjLon)
			dj := lonlat.GpsDistance(list[j].GcjLat, list[j].GcjLon, req.GcjLat, req.GcjLon)
			return di < dj
		})
	}

	return &pb.GetScenicAreasReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// GetScenicAreaMap 景区地图
func (s *AppletService) GetScenicAreaMap(ctx context.Context, req *pb.GetScenicAreaMapRequest) (*pb.GetScenicAreaMapReply, error) {

	scenicAreaMap, err := s.grpcc.ParkMapGrpc().GetVersionMap(ctx, &mapV1.GetVersionMapRequest{
		ScenicAreaId: req.ScenicAreaId,
		Version:      "",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaMap error: %w", err))
	}

	parkMap := scenicAreaMap.MapManifest.ParkMap

	var pois []*pb.ParkMap_POI
	for _, poi := range parkMap.Pois {
		var images []*pb.ParkMap_File
		for _, image := range poi.ImageFiles {
			images = append(images, &pb.ParkMap_File{
				FileName:    *image.FileName,
				DownloadUrl: *image.DownloadUrl,
			})
		}

		var audioFile *pb.ParkMap_File
		if poi.AudioFile != nil {
			audioFile = &pb.ParkMap_File{
				FileName:    *poi.AudioFile.FileName,
				DownloadUrl: *poi.AudioFile.DownloadUrl,
			}
		}

		var videoFile *pb.ParkMap_File
		if poi.VedioFile != nil {
			videoFile = &pb.ParkMap_File{
				FileName:    *poi.VedioFile.FileName,
				DownloadUrl: *poi.VedioFile.DownloadUrl,
			}
		}

		pois = append(pois, &pb.ParkMap_POI{
			Id:                *poi.Id,
			Name:              *poi.Name,
			Type:              pb.ParkMap_POI_Type(*poi.Type),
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

	return &pb.GetScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.ParkMap{
			Version:      *parkMap.Version,
			ScenicAreaId: *parkMap.ScenicAreaId,
			Pois:         pois,
		},
	}, nil
}

// GetCars 获取车辆列表
func (s *AppletService) GetCars(ctx context.Context, req *pb.GetCarsRequest) (*pb.GetCarsReply, error) {
	cars, err := s.biz.GetAliveCars(ctx, int(req.ScenicAreaId), []int{fieldstate.CarUseState_Idle}, []int{int(fieldstate.DrivingState_Operation_Lock)})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCars error: %w", err))
	}

	var list []*pb.Car
	for _, car := range cars {
		reply, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarLonLat error: %w", err))
		}
		coord := reply.Coord

		fullLonLat := lonlat.WGS84ToFull(coord.LonWgs84, coord.LatWgs84)

		reply2, err := s.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarHeading error: %w", err))
		}
		carHeading := reply2.Heading

		list = append(list, &pb.Car{
			Id:         int32(car.ID),
			Name:       car.CarName,
			DeviceId:   car.DeviceID,
			UseState:   int32(car.UseState),
			WgsLon:     fullLonLat.WgsLon,
			WgsLat:     fullLonLat.WgsLat,
			GcjLon:     fullLonLat.GcjLon,
			GcjLat:     fullLonLat.GcjLat,
			BdLon:      fullLonLat.BdLon,
			BdLat:      fullLonLat.BdLat,
			CarHeading: float64(carHeading),
		})
	}

	return &pb.GetCarsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Cars:    list,
	}, nil
}

// GetCarChargeInfo 获取车辆收费信息
func (s *AppletService) GetCarChargeInfo(ctx context.Context, req *pb.GetCarChargeInfoRequest) (*pb.GetCarChargeInfoReply, error) {

	car, err := s.biz.GetCarChargeInfo(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarChargeInfo error: %w", err))
	}

	// 是否在线
	reply0, err := s.grpcc.CarControlGrpc().CommonCheckOnline(ctx, &zzzV1.CommonCheckOnlineRequest{
		DeviceId: car.DeviceId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CommonCheckOnline error: %w", err)
	}
	isOnline := reply0.IsOnline

	// 查看电量
	reply1, err := s.grpcc.CarMeasureGrpc().CarRemainingPower(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CarRemainingPower error: %w", err)
	}
	remainingPower := reply1.Soc

	// 是否可以被租用
	var canBeRented bool
	if isOnline && remainingPower >= float32(car.PowerThreshold) {
		switch car.UseState {
		case fieldstate.CarUseState_Idle:
			canBeRented = true

		case fieldstate.CarUseState_Dispatching:
			// 调度中状态，查询是否有调度任务
			reply2, err := s.grpcc.CarDispatchGrpc().GetLastScheTask(ctx, &cardispatchV1.GetLastScheTaskRequest{
				CarId: int32(car.Id),
			})
			if err != nil {
				return nil, s.toSvcErrf(ctx, "grpc.GetLastScheTask error: %w", err)
			}
			if reply2.ScheMode == cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers {
				canBeRented = true
			}
		}
	}

	return &pb.GetCarChargeInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.ChargeInfo{
			Id:              int32(car.Id),
			Name:            car.Name,
			Image:           car.Image,
			DeviceId:        car.DeviceId,
			UseState:        int32(car.UseState),
			RemainingPower:  int32(int64(remainingPower)),
			StartTimePrice:  car.StartTimePrice / 100,
			StartTimeUnit:   int32(car.StartTimeUnit / 60),
			NormalTimePrice: car.NormalTimePrice / 100,
			NormalTimeUnit:  int32(car.NormalTimeUnit / 60),
			DepositAmount:   car.DepositAmount / 100,
			CappedDayAmount: car.CappedDayAmount / 100,
			IsOnline:        isOnline,
			CanBeRented:     canBeRented,
		},
	}, nil
}

// GetCarControlInfo 获取车辆控制信息
func (s *AppletService) GetCarControlInfo(ctx context.Context, req *pb.GetCarControlInfoRequest) (*pb.GetCarControlInfoReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	controlInfo, err := s.getCarControlInfo(ctx, int(req.OrderId), userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("getCarControlInfo error: %w", err))
	}

	return &pb.GetCarControlInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    controlInfo,
	}, nil
}

// GetCarControlInfo 获取车辆控制信息
func (s *AppletService) getCarControlInfo(ctx context.Context, orderID int, userID int) (*pb.ControlInfo, error) {
	gctx := s.operatorContext(ctx, userID)
	order, err := s.grpcc.CarOrderGrpc().GetOrder(gctx, &orderV1.GetOrderRequest{
		OrderId: int32(orderID),
	})
	if err != nil {
		return nil, fmt.Errorf("obiz.GetOrder error: %w", err)

	} else if int(order.UserId) != userID {
		return nil, fmt.Errorf("user is not own order")
	}

	// // 验证当前订单是否可以操作车辆
	// if order.OrderState != fieldstate.OrderState_PendingUseCar && order.OrderState != fieldstate.OrderState_UsingCar {
	// 	return nil, nil
	// }

	car, err := s.biz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarControlInfo error: %w", err)
	}

	var (
		drivingState   int32 = -1
		remainingPower int32
		supportType    int32
	)

	// 查看电量
	reply, err := s.grpcc.CarMeasureGrpc().CarDrivingState(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		s.log.Errorf("cbiz.CarDrivingState error: %v", err)
	}
	drivingState = reply.VehicleState

	// 查看电量
	reply2, err := s.grpcc.CarMeasureGrpc().CarRemainingPower(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		s.log.Errorf("cbiz.CarRemainingPower error: %v", err)
	}
	remainingPower = int32(reply2.Soc)

	// 支持类型
	reply3, err := s.grpcc.CarMeasureGrpc().CarSupportType(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		s.log.Errorf("cbiz.CarSupportType error: %v", err)
	} else {
		supportType = reply3.SupportType
	}

	return &pb.ControlInfo{
		Id:                int32(car.ID),
		Name:              car.CarName,
		Image:             "",
		DeviceId:          car.DeviceID,
		UseState:          int32(car.UseState),
		DrivingState:      int32(drivingState),
		RemainingPower:    int32(int64(remainingPower)),
		OrderNo:           order.OrderNo,
		OrderTimeSecond:   order.UseTimeSecond,
		OrderMileageMeter: order.UseMileageMeter,
		OrderCostAmount:   float32(order.OrderAmount) / 100,
		SupportType:       int32(supportType),
		EmergencyState:    int32(order.EmergencyState),
		OrderState:        int32(order.OrderState),
	}, nil
}

// CreateOrder 创建订单
func (s *AppletService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().CreateOrder(gctx, &orderV1.CreateOrderRequest{
		UserId: int32(userClaim.ID),
		CarId:  req.CarId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.CreateOrder error: %w", err))
	}

	return &pb.CreateOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.Order{
			Id:                int32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			DepositAmount:     float32(order.DepositAmount) / 100,
			OrderAmount:       float32(order.OrderAmount) / 100,
			OrderState:        int32(order.OrderState),
			DepositState:      int32(order.DepositState),
			DepositTime:       util.FormatTime(util.ToTime(order.DepositTime), 0),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		},
	}, nil
}

// PayDeposit 支付押金
func (s *AppletService) PayDeposit(ctx context.Context, req *pb.PayDepositRequest) (*pb.PayDepositReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	reply, err := s.grpcc.CarOrderGrpc().PrepayOrder(gctx, &orderV1.PrepayOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.WxPrepayDeposit error: %w", err))
	}

	return &pb.PayDepositReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.PayParam{
			OrderId:    int32(reply.OrderId),
			OutTradeNo: reply.OrderNo,
			PrepayId:   reply.PayParam.PrepayId,
			Appid:      reply.PayParam.Appid,
			TimeStamp:  reply.PayParam.TimeStamp,
			NonceStr:   reply.PayParam.NonceStr,
			Package:    reply.PayParam.Package,
			SignType:   reply.PayParam.SignType,
			PaySign:    reply.PayParam.PaySign,
		},
	}, nil
}

// CancelPayDeposit 取消支付押金
func (s *AppletService) CancelPayDeposit(ctx context.Context, req *pb.CancelPayDepositRequest) (*pb.CancelPayDepositReply, error) {

	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CancelPayment(gctx, &orderV1.CancelPaymentRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.CancelPayDeposit error: %w", err))
	}

	return &pb.CancelPayDepositReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CheckPayDepositResult 检查支付结果
func (s *AppletService) CheckPayDepositResult(ctx context.Context, req *pb.CheckPayDepositResultRequest) (*pb.CheckPayDepositResultReply, error) {

	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().GetOrder(gctx, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrder error: %w", err))
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("is not order owner"))
	}

	return &pb.CheckPayDepositResultReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    order.DepositState == fieldstate.DepositState_Paid,
	}, nil
}

// CancelOrder 取消订单
func (s *AppletService) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderReply, error) {

	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CancelOrder(gctx, &orderV1.CancelOrderRequest{
		OrderId: req.OrderId,
		Reason:  "用户取消订单",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.CancelOrder error: %w", err))
	}

	return &pb.CancelOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// EndOrder 结束订单
func (s *AppletService) EndOrder(ctx context.Context, req *pb.EndOrderRequest) (*pb.EndOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	gctx := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().FinishOrder(gctx, &orderV1.FinishOrderRequest{
		OrderId: req.OrderId,
		Remark:  "用户结束订单（小程序）",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.EndOrder error: %w", err))
	}

	return &pb.EndOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// FlashingLight 闪灯寻车
func (s *AppletService) FlashingLight(ctx context.Context, req *pb.FlashingLightRequest) (*pb.FlashingLightReply, error) {
	return &pb.FlashingLightReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UnlockCar 车辆开锁
func (s *AppletService) UnlockCar(ctx context.Context, req *pb.UnlockCarRequest) (*pb.UnlockCarReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	if order.OrderState == fieldstate.OrderState_PendingUseCar {
		_, err = s.grpcc.CarOrderGrpc().StartOrder(ctxg, &orderV1.StartOrderRequest{
			OrderId: req.OrderId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.StartOrder error: %w", err))
		}

	} else if order.OrderState == fieldstate.OrderState_UsingCar {
		_, err = s.grpcc.CarControlGrpc().UserUnlockCar(ctxg, &zzzV1.UserUnlockCarRequest{
			DeviceId: order.DeviceId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.UserUnlockCar error: %w", err))
		}
	}

	return &pb.UnlockCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// LockCar 临时锁车
func (s *AppletService) LockCar(ctx context.Context, req *pb.LockCarRequest) (*pb.LockCarReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctxg, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if order.OrderState == fieldstate.OrderState_UsingCar {
		_, err = s.grpcc.CarControlGrpc().UserLockCar(ctxg, &zzzV1.UserLockCarRequest{
			DeviceId: order.DeviceId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UserLockCar error: %w", err))
		}
	} else {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow lock car"))
	}

	_, err = s.grpcc.CarControlGrpc().UserLockCar(ctxg, &zzzV1.UserLockCarRequest{
		DeviceId: order.DeviceId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.UserLockCar error: %w", err))
	}

	return &pb.LockCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// AutoDrivingMode 切换自动驾驶模式
func (s *AppletService) AutoDrivingMode(ctx context.Context, req *pb.AutoDrivingModeRequest) (*pb.AutoDrivingModeReply, error) {
	return nil, fmt.Errorf("unsupport switch auto driving mode in applet")
}

// ManualDrivingMode 手动驾驶模式
func (s *AppletService) ManualDrivingMode(ctx context.Context, req *pb.ManualDrivingModeRequest) (*pb.ManualDrivingModeReply, error) {
	return nil, fmt.Errorf("unsupport switch manual driving mode in applet")
}

// EmergencyCall 紧急呼救
func (s *AppletService) EmergencyCall(ctx context.Context, req *pb.EmergencyCallRequest) (*pb.EmergencyCallReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	if req.Type == pb.EmergencyCallRequest_Emit {
		_, err = s.grpcc.CarOrderGrpc().EmitSOSEvent(ctxg, &orderV1.EmitSOSEventRequest{
			OrderId: req.OrderId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.EmergencyCall error: %w", err))
		}
	} else {
		_, err = s.grpcc.CarOrderGrpc().CancelSOSEvent(ctxg, &orderV1.CancelSOSEventRequest{
			OrderId: req.OrderId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.CancelEmergencyCall error: %w", err))
		}
	}

	return &pb.EmergencyCallReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListOrders 订单列表
func (s *AppletService) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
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
		UserId:      int32(userClaim.ID),
		OrderStates: util.IntTSlice[int32](states),
		PageNo:      req.Page,
		PageSize:    req.PageSize,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetOrderList error: %w", err))
	}

	var list []*pb.Order
	for _, order := range reply.Orders {

		list = append(list, &pb.Order{
			Id:                int32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			DepositAmount:     float32(order.DepositAmount) / 100,
			OrderAmount:       float32(order.OrderAmount) / 100,
			RefundAmount:      float32(order.RefundedAmount) / 100,
			OrderState:        order.OrderState,
			DepositState:      order.DepositState,
			RefundState:       order.RefundState,
			EmergencyState:    order.EmergencyState,
			DepositTime:       util.FormatTime(util.ToTime(order.DepositTime), 0),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		})
	}

	return &pb.ListOrdersReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     reply.PageNo,
		PageSize:   reply.PageSize,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

// GetOrderStats 订单统计
func (s *AppletService) GetOrderStats(ctx context.Context, req *pb.GetOrderStatsRequest) (*pb.GetOrderStatsReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	stats, err := s.biz.GetOrderStats(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetOrderStats error: %w", err))
	}

	return &pb.GetOrderStatsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.GetOrderStatsReply_Data{
			DoingCount:     int32(stats.DoingCount),
			RefundingCount: int32(stats.RefundingCount),
			FinishCount:    int32(stats.FinishCount),
			CancelCount:    int32(stats.CancelCount),
		},
	}, nil
}

// SetEndPoint 设置目的地
func (s *AppletService) SetEndPoint(ctx context.Context, req *pb.SetEndPointRequest) (*pb.SetEndPointReply, error) {
	return nil, fmt.Errorf("unsupport set end point in applet")
}

// generateToken 生成JWT token
func (s *AppletService) generateToken(user User) (string, error) {
	return jwt.Encode[User](user, []byte(s.appConf.Auth.ServiceKey), time.Now().Add(7*24*time.Hour))
}

// PollingData 数据轮询接口
func (s *AppletService) PollingData(ctx context.Context, req *pb.PollingDataRequest) (*pb.PollingDataReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("scenicAreaId is emtpy"))
	}

	user, err := s.biz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("not found error"))

	} else if user.ScenicAreaID == 0 {
		// 更新景区
		_, err := s.biz.UpdateUserScenicArea(ctx, user.ID, int(req.ScenicAreaId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("user bind scenicarea error"))
		}
	}

	var pois []int32
	var cars []*pb.Car
	var controlInfo *pb.ControlInfo

	if req.OrderId > 0 {
		ids, err := s.biz.GetNearbyPOIs(ctx, userClaim.ID, int(req.OrderId))
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetNearbyPOIs error: %w", err))
		}
		for _, id := range ids {
			pois = append(pois, int32(id))
		}

		// 车辆控制信息
		controlInfo, err = s.getCarControlInfo(ctx, int(req.OrderId), userClaim.ID)
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("getCarControlInfo error: %w", err))

		} else if controlInfo != nil {
			reply1, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
				DeviceId: controlInfo.DeviceId,
			})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarLonLat error: %w", err))

			} else if reply1.Coord == nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("not found lonlat measure"))
			}
			fullLonLat := lonlat.WGS84ToFull(reply1.Coord.LonWgs84, reply1.Coord.LatWgs84)

			reply2, err := s.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
				DeviceId: controlInfo.DeviceId,
			})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarHeading error: %w", err))
			} else if reply2.Uuid == 0 {
				return nil, s.toSvcErr(ctx, fmt.Errorf("not found heading measure"))
			}
			carHeading := reply2.Heading

			cars = append(cars, &pb.Car{
				Id:         controlInfo.Id,
				Name:       controlInfo.Name,
				DeviceId:   controlInfo.DeviceId,
				UseState:   controlInfo.UseState,
				WgsLon:     fullLonLat.WgsLon,
				WgsLat:     fullLonLat.WgsLat,
				GcjLon:     fullLonLat.GcjLon,
				GcjLat:     fullLonLat.GcjLat,
				BdLon:      fullLonLat.BdLon,
				BdLat:      fullLonLat.BdLat,
				CarHeading: float64(carHeading),
			})
		}

	} else {
		list, err := s.biz.GetAliveCars(ctx, int(req.ScenicAreaId), []int{fieldstate.CarUseState_Idle}, []int{int(fieldstate.DrivingState_Operation_Lock)})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCars error: %w", err))
		}

		for _, car := range list {
			reply, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
				DeviceId: car.DeviceID,
			})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarLonLat error: %w", err))
			} else if reply.Uuid == 0 {
				continue
			}

			fullLonLat := lonlat.WGS84ToFull(reply.Coord.LonWgs84, reply.Coord.LatWgs84)

			reply2, err := s.grpcc.CarMeasureGrpc().CarHeading(ctx, &carmeasureV1.Device{
				DeviceId: car.DeviceID,
			})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarHeading error: %w", err))
			} else if reply2.Uuid == 0 {
				continue
			}
			carHeading := reply2.Heading

			cars = append(cars, &pb.Car{
				Id:         int32(car.ID),
				Name:       car.CarName,
				DeviceId:   car.DeviceID,
				UseState:   int32(car.UseState),
				WgsLon:     fullLonLat.WgsLon,
				WgsLat:     fullLonLat.WgsLat,
				GcjLon:     fullLonLat.GcjLon,
				GcjLat:     fullLonLat.GcjLat,
				BdLon:      fullLonLat.BdLon,
				BdLat:      fullLonLat.BdLat,
				CarHeading: float64(carHeading),
			})
		}
	}

	return &pb.PollingDataReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.PollingDataReply_Data{
			Cars:        cars,
			NearbyPois:  pois,
			ControlInfo: controlInfo,
		},
	}, nil
}

func (s *AppletService) AddFeedback(ctx context.Context, req *pb.AddFeedbackRequest) (*pb.AddFeedbackReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("scenicAreaId is emtpy"))
	}
	if len(req.Content) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("content is empty"))
	}

	err = s.biz.AddFeedback(ctx, userClaim.ID, int(req.ScenicAreaId), req.Content)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.AddFeedback error: %w", err))
	}

	return &pb.AddFeedbackReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctxg, &orderV1.GetOrderRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetOrder error: %w", err))

	} else if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("user is not own order"))
	}

	billing, err := s.grpcc.CarOrderGrpc().GetOrderBilling(ctxg, &orderV1.GetOrderBillingRequest{
		OrderId: order.Id,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetOrderBillingByOrderID error: %w", err))
	}

	return &pb.GetOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &pb.GetOrderReply_Data{
			Id:                int32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			OrderAmount:       float32(order.OrderAmount) / 100,
			DepositAmount:     float32(order.DepositAmount) / 100,
			RefundAmount:      float32(order.RefundedAmount) / 100,
			OrderState:        order.OrderState,
			DepositState:      order.DepositState,
			RefundState:       order.RefundState,
			EmergencyState:    order.EmergencyState,
			StartTimePrice:    float32(billing.StartTimePrice) / 100,
			StartTimeUnit:     int32(billing.StartTimeUnit) / 60,
			NormalTimePrice:   float32(billing.NormalTimePrice) / 100,
			NormalTimeUnit:    int32(billing.NormalTimeUnit) / 60,
			DepositTime:       util.FormatTime(util.ToTime(order.DepositTime), 0),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		},
	}, nil
}

func (s *AppletService) GetOperationPhones(ctx context.Context, req *pb.GetOperationPhonesRequest) (*pb.GetOperationPhonesReply, error) {
	if req.ScenicAreaId <= 0 {
		return nil, fmt.Errorf("scenic area id is empty")
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, fmt.Errorf("biz.GetScenicArea error: %w", err)
	}

	return &pb.GetOperationPhonesReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    []string{scenicArea.Phone},
	}, nil
}

func (s *AppletService) GetUserPhoneNumber(ctx context.Context, req *pb.GetUserPhoneNumberRequest) (*pb.GetUserPhoneNumberReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	user, err := s.biz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, fmt.Errorf("biz.GetUser error: %w", err)
	}

	if user.Phone != "" {
		return &pb.GetUserPhoneNumberReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
			Data:    user.Phone,
		}, nil
	}

	userWxmp := s.appConf.UserWxmp
	if userWxmp == nil {
		return nil, fmt.Errorf("config app.user_wxmp not found")
	}

	accessToken, err := wxutil.GetAccessToken(ctx, userWxmp.AppId, userWxmp.AppSecret)
	if err != nil {
		return nil, fmt.Errorf("wbiz.GetWxAccessToken error: %w", err)
	}

	phoneNumber, err := s.biz.GetWxPhoneNumber(ctx, req.Code, accessToken.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("biz.GetWxPhoneNumber error: %w", err)
	}

	return &pb.GetUserPhoneNumberReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    phoneNumber,
	}, nil
}

func (s *AppletService) AccessLog(key string, alog string) {
	s.log.Infow(key, alog)
}

// ReviewOrder 评价订单
func (s *AppletService) CommentOrder(ctx context.Context, req *pb.CommentOrderRequest) (*pb.CommentOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	if req.OrderId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `orderId` value error"))
	}

	if req.Score < 1 || req.Score > 5 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `score` value error"))
	}

	var comment string
	if len(req.Comment) > 250 {
		comment = req.Comment[:250]
	} else {
		comment = req.Comment
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().CommentOrder(ctxg, &orderV1.CommentOrderRequest{
		OrderId: req.OrderId,
		Score:   req.Score,
		Content: comment,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.ReviewOrder error: %w", err))
	}

	return &pb.CommentOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ScanQrcodeNotify 扫码通知
func (s *AppletService) ScanQrcodeNotify(ctx context.Context, req *pb.ScanQrcodeNotifyRequest) (*pb.ScanQrcodeNotifyReply, error) {

	car, err := s.biz.GetCar(ctx, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}
	if car.UseState == fieldstate.CarUseState_Dispatching {
		reply, err := s.grpcc.CarDispatchGrpc().GetLastScheTask(ctx, &cardispatchV1.GetLastScheTaskRequest{CarId: int32(car.ID)})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.GetScheTask error: %w", err))
		}
		if reply.ScheMode == cardispatchV1.ScheMode_ScheMode_OpsAttractionCustomers {
			_, err = s.grpcc.CarDispatchGrpc().PauseScheTaskTemp(ctx, &cardispatchV1.PauseScheTaskTempRequest{
				CarId:         int32(car.ID),
				PauseDuration: int64(time.Minute + time.Second*30),
			})
			if err != nil {
				return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.PauseScheTaskTemp error: %w", err))
			}
		}
	}

	return &pb.ScanQrcodeNotifyReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppletService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *AppletService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToHttpServiceError(err)
}

func (s *AppletService) operatorContext(ctx context.Context, userId int) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_USER_APPLET,
		Role:     zzzV1.Operator_ROLE_USER,
		UserId:   int32(userId),
		ClientIp: util.IgnoreError(util.ClientIP(ctx)),
	})
}
