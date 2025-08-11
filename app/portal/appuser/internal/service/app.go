package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"grmicro/app/portal/appuser/internal/biz"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	appletrepo "grmicro/app/portal/appuser/internal/repo"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"

	appV1 "grmicro/pkg/pb/portal/appuser/v1"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	cardispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"
	dispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	carmeasureV1 "grmicro/pkg/pb/micro/carmeasure/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"

	mapV1 "grmicro/pkg/pb/micro/parkmap/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/jwt"
	"grmicro/pkg/libs/metadatac"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"

	conf "grmicro/pkg/pb/config/v1"
)

type AppService struct {
	appV1.UnimplementedAppServer
	appConf *conf.App

	abiz *biz.AppBiz
	ubiz *biz.Userbiz

	dispatchGrpc dispatchV1.DispatchClient

	grpcc grpcc.IClient

	log *log.Helper
}

type User struct {
	ID       int    `json:"i,omitempty"`
	OpenID   string `json:"o,omitempty"`
	Username string `json:"u,omitempty"`
}

func NewAppService(app *conf.App, svr *conf.Server, abiz *biz.AppBiz, ubiz *biz.Userbiz, grpcc grpcc.IClient, logger log.Logger) *AppService {

	return &AppService{
		appConf: app,
		abiz:    abiz,
		ubiz:    ubiz,
		grpcc:   grpcc,
		log:     log.NewHelper(logger),
	}
}

// ValidateToken 解析JWT token
func (s *AppService) ValidateToken(ctx context.Context) (*User, error) {
	return s.fromToken(ctx)
}

func (s *AppService) AccessLog(key string, alog string) {
	s.log.Infow(key, alog)
}

func (s *AppService) fromToken(ctx context.Context) (*User, error) {
	tr, _ := transport.FromServerContext(ctx)

	token := tr.RequestHeader().Get("Token")
	if token == "" {
		return nil, errc.NewError(errc.CodeTokenMissing, "token missing")
	}

	user, err := jwt.Decode[User](token, []byte(s.appConf.Auth.ServiceKey))
	if err != nil {
		return nil, errc.WithError(err, errc.CodeTokenInvalid, "jwt.Decode error")
	}

	return &user, nil
}

// generateToken 生成JWT token
func (s *AppService) generateToken(user User) (string, error) {
	return jwt.Encode[User](user, []byte(s.appConf.Auth.ServiceKey), time.Now().Add(7*24*time.Hour))
}

func (s *AppService) Login(ctx context.Context, req *appV1.LoginRequest) (*appV1.LoginReply, error) {
	user, err := s.ubiz.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	token, err := s.generateToken(User{ID: user.ID, OpenID: user.OpenID, Username: util.FromPtr(user.Username)})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("generate token error: %w", err))
	}

	return &appV1.LoginReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.LoginReply_Data{
			Token: token,
			User: &appV1.User{
				Id:        uint32(user.ID),
				Username:  util.FromPtr(user.Username),
				Nickname:  user.Nickname,
				AvatarUrl: user.AvatarURL,
				Phone:     user.Phone,
			},
		},
	}, nil
}

func (s *AppService) UserInfo(ctx context.Context, req *appV1.UserInfoRequest) (*appV1.UserInfoReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	user, err := s.ubiz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	return &appV1.UserInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.User{
			Id:        uint32(user.ID),
			Username:  util.FromPtr(user.Username),
			Nickname:  user.Nickname,
			AvatarUrl: user.AvatarURL,
			Phone:     user.Phone,
		},
	}, nil
}

func (s *AppService) getUserOngoingOrder(ctx context.Context, userId int) (*orderV1.Order, error) {
	reply, err := s.grpcc.CarOrderGrpc().GetGoingOrder(ctx, &orderV1.GetGoingOrderRequest{
		UserId: int32(userId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetUserOngoingOrder error: %w", err))
	}

	return reply.Order, nil
}

func (s *AppService) UserOrder(ctx context.Context, req *appV1.UserOrderRequest) (*appV1.UserOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	order, err := s.getUserOngoingOrder(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetUserOngoingOrder error: %w", err))

	} else if order == nil {
		// not found ongoing order
		return &appV1.UserOrderReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
			Data:    nil,
		}, nil
	}

	return &appV1.UserOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.Order{
			Id:                uint32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			OrderState:        int32(order.OrderState),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		},
	}, nil
}

func (s *AppService) UploadAvatar(ctx context.Context, req *appV1.UploadAvatarRequest) (*appV1.UploadAvatarReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	user, err := s.ubiz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	imageBytes := req.GetImage()
	if len(imageBytes) == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("image is empty"))
	}

	file, err := s.grpcc.FileStorageGrpc().SaveFile(ctx, &fileV1.SaveFileRequest{
		ScenicAreaId: int32(user.ScenicAreaID),
		CreatorId:    int32(user.ID),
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

	_, err = s.ubiz.UpdateUser(ctx, &appletrepo.UpdateUser{
		ID:        user.ID,
		AvatarURL: file.DownloadUrl,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	return &appV1.UploadAvatarReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		HeadimgUrl: file.DownloadUrl,
	}, nil
}

func (s *AppService) UpdateUser(ctx context.Context, req *appV1.UpdateUserRequest) (*appV1.UpdateUserReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	_, err = s.ubiz.UpdateUser(ctx, &appletrepo.UpdateUser{
		ID:       userClaim.ID,
		Nickname: req.Nickname,
		Phone:    req.Phone,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdateUser error: %w", err))
	}

	return &appV1.UpdateUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) UpdatePassword(ctx context.Context, req *appV1.UpdatePasswordRequest) (*appV1.UpdatePasswordReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	_, err = s.ubiz.UpdatePassword(ctx, userClaim.ID, req.OldPassword, req.Password)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UpdatePassword error: %w", err))
	}

	return &appV1.UpdatePasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) GetScenicAreaPois(ctx context.Context, req *appV1.GetScenicAreaPoisRequest) (*appV1.GetScenicAreaPoisReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}
	user, err := s.ubiz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	var types []int
	for _, typ := range req.GetType() {
		types = append(types, int(typ))
	}

	var levels []int
	for _, level := range req.GetLevel() {
		levels = append(levels, int(level))
	}

	reply, err := s.grpcc.ParkMapGrpc().GetVersionPois(ctx, &mapV1.GetVersionPoisRequest{
		ScenicAreaId: int32(user.ScenicAreaID),
		Version:      "",
		Types:        util.IntTSlice[int32](types),
		Levels:       util.IntTSlice[int32](levels),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaMap error: %w", err))
	}

	var list []*appV1.Poi
	for _, poi := range reply.Pois {
		var images []*appV1.File
		for _, img := range poi.ImageFiles {
			images = append(images, &appV1.File{
				FileName:    *img.FileName,
				DownloadUrl: *img.DownloadUrl,
			})
		}
		var audio *appV1.File
		if poi.AudioFile != nil {
			audio = &appV1.File{
				FileName:    *poi.AudioFile.FileName,
				DownloadUrl: *poi.AudioFile.DownloadUrl,
			}
		}

		var video *appV1.File
		if poi.VedioFile != nil {
			video = &appV1.File{
				FileName:    *poi.VedioFile.FileName,
				DownloadUrl: *poi.VedioFile.DownloadUrl,
			}
		}

		list = append(list, &appV1.Poi{
			Id:                *poi.Id,
			Name:              *poi.Name,
			Alias:             *poi.Alias,
			Type:              appV1.Poi_Type(*poi.Type),
			WgsLon:            *poi.WgsLon,
			WgsLat:            *poi.WgsLat,
			GcjLon:            *poi.GcjLon,
			GcjLat:            *poi.GcjLat,
			BdLon:             *poi.BdLon,
			BdLat:             *poi.BdLat,
			IntroText:         *poi.IntroText,
			ImageFiles:        images,
			AudioFile:         audio,
			VedioFile:         video,
			AudioRadius:       *poi.AudioRadius,
			ParkingAreaRadius: *poi.ParkingAreaRadius,
			Level:             *poi.Level,
		})
	}

	return &appV1.GetScenicAreaPoisReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *AppService) GetScenicAreaMap(ctx context.Context, req *appV1.GetScenicAreaMapRequest) (*appV1.GetScenicAreaMapReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}
	user, err := s.ubiz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	reply, err := s.grpcc.ParkMapGrpc().GetVersionMap(ctx, &mapV1.GetVersionMapRequest{
		ScenicAreaId: int32(user.ScenicAreaID),
		Version:      "",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetScenicAreaMap error: %w", err))
	}

	parkMap := reply.MapManifest.ParkMap

	var pois []*appV1.Poi
	for _, poi := range parkMap.Pois {
		var images []*appV1.File
		for _, image := range poi.ImageFiles {
			images = append(images, &appV1.File{
				FileName:    *image.FileName,
				DownloadUrl: *image.DownloadUrl,
			})
		}

		var audioFile *appV1.File
		if poi.AudioFile != nil {
			audioFile = &appV1.File{
				FileName:    *poi.AudioFile.FileName,
				DownloadUrl: *poi.AudioFile.DownloadUrl,
			}
		}

		var videoFile *appV1.File
		if poi.VedioFile != nil {
			videoFile = &appV1.File{
				FileName:    *poi.VedioFile.FileName,
				DownloadUrl: *poi.VedioFile.DownloadUrl,
			}
		}

		pois = append(pois, &appV1.Poi{
			Id:                *poi.Id,
			Name:              *poi.Name,
			Alias:             *poi.Alias,
			Type:              appV1.Poi_Type(*poi.Type),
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
			Level:             *poi.Level,
		})
	}

	return &appV1.GetScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.ParkMap{
			Version:      *parkMap.Version,
			ScenicAreaId: *parkMap.ScenicAreaId,
			Pois:         pois,
			Timezone:     *parkMap.Timezone,
			Map: &appV1.MapLayer{
				Southwest: &appV1.GpsLoc{
					WgsLon: *parkMap.Map.Southwest.WgsLon,
					WgsLat: *parkMap.Map.Southwest.WgsLat,
					GcjLon: *parkMap.Map.Southwest.GcjLon,
					GcjLat: *parkMap.Map.Southwest.GcjLat,
					BdLon:  *parkMap.Map.Southwest.BdLon,
					BdLat:  *parkMap.Map.Southwest.BdLat,
				},
				Northeast: &appV1.GpsLoc{
					WgsLon: *parkMap.Map.Northeast.WgsLon,
					WgsLat: *parkMap.Map.Northeast.WgsLat,
					GcjLon: *parkMap.Map.Northeast.GcjLon,
					GcjLat: *parkMap.Map.Northeast.GcjLat,
					BdLon:  *parkMap.Map.Northeast.BdLon,
					BdLat:  *parkMap.Map.Northeast.BdLat,
				},
				LayerFile: &appV1.File{
					FileName:    *parkMap.Map.LayerFile.FileName,
					DownloadUrl: *parkMap.Map.LayerFile.DownloadUrl,
				},
			},
		},
	}, nil
}

func (s *AppService) CreateOrder(ctx context.Context, req *appV1.CreateOrderRequest) (*appV1.CreateOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	reply, err := s.grpcc.CarOrderGrpc().GetGoingOrder(ctx, &orderV1.GetGoingOrderRequest{
		UserId: int32(userClaim.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.GetUserOngoingOrder error: %w", err))

	} else if reply.Order != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("there are orders in progress"))
	}

	car, err := s.ubiz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().CreateOrder(ctxg, &orderV1.CreateOrderRequest{
		UserId: int32(userClaim.ID),
		CarId:  int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.CreateOrder error: %w", err))
	}

	return &appV1.CreateOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.Order{
			Id:                uint32(order.Id),
			OrderNo:           order.OrderNo,
			DeviceId:          order.DeviceId,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			OrderState:        int32(order.OrderState),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
		},
	}, nil
}

func (s *AppService) EndOrder(ctx context.Context, req *appV1.EndOrderRequest) (*appV1.EndOrderReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarOrderGrpc().FinishOrder(ctxg, &orderV1.FinishOrderRequest{
		OrderId: int32(req.OrderId),
		Remark:  "用户结束订单（APP）",
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.EndOrder error: %w", err))
	}

	return &appV1.EndOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) GetCars(ctx context.Context, req *appV1.GetCarsRequest) (*appV1.GetCarsReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	user, err := s.ubiz.GetUser(ctx, userClaim.ID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
	}

	cars, err := s.ubiz.GetAliveCars(ctx, user.ScenicAreaID, nil, nil)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetAliveCars error: %w", err))
	}

	mearsureCli, err := s.grpcc.CarMeasureClient(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	var list []*appV1.Car
	for _, car := range cars {
		reply, err := mearsureCli.CarLonLat(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarLonLat error: %w", err))
		}
		loc := reply.Coord
		coord := lonlat.WGS84ToFull(loc.LonWgs84, loc.LatWgs84)

		reply2, err := mearsureCli.CarHeading(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarHeading error: %w", err))
		}
		heading := reply2.Heading

		reply3, err := mearsureCli.CarSpeed(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarSpeed error: %w", err))
		}
		carSpeed := reply3.Speed

		reply4, err := mearsureCli.CarRemainingPower(ctx, &carmeasureV1.Device{
			DeviceId: car.DeviceID,
		})
		if err != nil {
			if errors.Is(err, errc.ErrCarMeasureNotFound) {
				continue
			}
			return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarRemainingPower error: %w", err))
		}
		power := reply4.Soc

		list = append(list, &appV1.Car{
			Id:           uint32(car.ID),
			Name:         car.CarName,
			DeviceId:     car.DeviceID,
			State:        int32(car.State),
			UseState:     int32(car.UseState),
			DrivingState: int32(car.DrivingState),
			Coord: &appV1.Coord{
				WgsLon: coord.WgsLon,
				WgsLat: coord.WgsLat,
				GcjLon: coord.GcjLon,
				GcjLat: coord.GcjLat,
				BdLon:  coord.BdLon,
				BdLat:  coord.BdLat,
			},
			CarHeading:       float64(heading),
			CarSpeed:         float64(carSpeed),
			RemainingPower:   int32(power),
			RemainingSecond:  0, // todo:
			RemainingMileage: 0,
		})
	}

	return &appV1.GetCarsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Cars:    list,
	}, nil
}

func (s *AppService) GetCar(ctx context.Context, req *appV1.GetCarRequest) (*appV1.GetCarReply, error) {
	car, err := s.ubiz.GetCarByDeviceID(ctx, req.DeviceId)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarByDeviceID error: %w", err))
	}

	mearsureCli, err := s.grpcc.CarMeasureClient(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	reply, err := mearsureCli.CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarLonLat error: %w", err))
	}
	loc := reply.Coord
	coord := lonlat.WGS84ToFull(loc.LonWgs84, loc.LatWgs84)

	reply2, err := mearsureCli.CarHeading(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("cbiz.CarHeading error: %w", err))
	}
	carHeading := reply2.Heading

	reply3, err := mearsureCli.CarSpeed(ctx, &carmeasureV1.Device{
		DeviceId: car.DeviceID,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carProxy.CarSpeed error: %w", err))
	}
	carSpeed := reply3.Speed

	powerEstimate, err := s.carPowerEstimate(ctx, car.DeviceID)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carPowerEstimate error: %w", err))
	}

	var dispatchInfo *appV1.Car_Dispatch
	if car.UseState == fieldstate.CarUseState_Dispatching && car.DispatchTaskID > 0 {
		scheTask, err := s.dispatchGrpc.GetScheTask(ctx, &dispatchV1.GetScheTaskRequest{
			CarId: int32(car.ID),
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.GetScheTask error: %w", err))
		}

		i := 0
		minIndex := 0
		minDistance := float64(0)
		for _, segment := range scheTask.GetPath().GetSegement() {
			for _, point := range segment.GetPoint() {
				distance := lonlat.GpsDistance(coord.WgsLat, coord.WgsLon, point.Lat, point.Lon)
				if distance < minDistance || minDistance == 0 {
					minDistance = distance
					minIndex = i
				}
				i++
			}
		}

		i = 0
		remainingMileage := float64(0)
		lastPoint := &dispatchV1.PointWgs84{}
		for _, segment := range scheTask.GetPath().GetSegement() {
			for _, point := range segment.GetPoint() {
				if i > minIndex {
					remainingMileage = lonlat.GpsDistance(point.Lat, point.Lon, lastPoint.Lat, lastPoint.Lon)

				} else if i == minIndex {
					lastPoint.Lat = point.Lat
					lastPoint.Lon = point.Lon
				}
				i++
			}
		}

		dispatchInfo = &appV1.Car_Dispatch{
			Id: uint32(scheTask.Id),
			EndPoint: &appV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:            scheTask.State,
			AbnormalState:    scheTask.AbnormalState,
			RemainingSecond:  float32(remainingMileage) / 2,
			RemainingMileage: float32(remainingMileage),
		}
	}

	return &appV1.GetCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.Car{
			Id:           uint32(car.ID),
			Name:         car.CarName,
			DeviceId:     car.DeviceID,
			State:        int32(car.State),
			UseState:     int32(car.UseState),
			DrivingState: int32(car.DrivingState),
			Coord: &appV1.Coord{
				WgsLon: coord.WgsLon,
				WgsLat: coord.WgsLat,
				GcjLon: coord.GcjLon,
				GcjLat: coord.GcjLat,
				BdLon:  coord.BdLon,
				BdLat:  coord.BdLat,
			},
			CarHeading:       float64(carHeading),
			CarSpeed:         float64(carSpeed),
			RemainingPower:   int32(powerEstimate.RemainingPower),
			RemainingSecond:  float32(powerEstimate.RemainingSecond),
			RemainingMileage: float32(powerEstimate.RemainingMileage),
			DispatchInfo:     dispatchInfo,
		},
	}, nil
}

type PowerEstimate struct {
	RemainingPower   int
	RemainingSecond  float64
	RemainingMileage float64
}

func (s *AppService) carPowerEstimate(ctx context.Context, deviceID string) (*PowerEstimate, error) {
	estimate, err := s.grpcc.CarMeasureGrpc().CarPowerEstimate(ctx, &carmeasureV1.Device{
		DeviceId: deviceID,
	})
	if err != nil {
		return nil, fmt.Errorf("cbiz.CarPowerEstimate error: %w", err)
	}

	return &PowerEstimate{
		RemainingPower:   int(estimate.RemainingPower),
		RemainingSecond:  estimate.RemainingDuration.AsDuration().Seconds(),
		RemainingMileage: float64(estimate.RemainingMileage),
	}, nil
}

func (s *AppService) LockCar(ctx context.Context, req *appV1.LockCarRequest) (*appV1.LockCarReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))
	}

	if order.OrderState == fieldstate.OrderState_UsingCar {
		ctxg := s.operatorContext(ctx, userClaim.ID)
		_, err = s.grpcc.CarControlGrpc().UserLockCar(ctxg, &zzzV1.UserLockCarRequest{
			DeviceId: order.DeviceId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UserLockCar error: %w", err))
		}
	} else {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow lock car"))
	}

	return &appV1.LockCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) UnlockCar(ctx context.Context, req *appV1.UnlockCarRequest) (*appV1.UnlockCarReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))
	}

	switch order.OrderState {
	case fieldstate.OrderState_PendingUseCar:
		_, err = s.grpcc.CarOrderGrpc().StartOrder(ctxg, &orderV1.StartOrderRequest{
			OrderId: int32(req.OrderId),
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.StartOrder error: %w", err))
		}

	case fieldstate.OrderState_UsingCar:
		_, err = s.grpcc.CarControlGrpc().UserUnlockCar(ctxg, &zzzV1.UserUnlockCarRequest{
			DeviceId: order.DeviceId,
		})
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.UserUnlockCar error: %w", err))
		}
	}

	return &appV1.UnlockCarReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) DispatchSchedulability(ctx context.Context, req *appV1.DispatchSchedulabilityRequest) (*appV1.DispatchSchedulabilityReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	reply2, err := s.grpcc.CarDispatchGrpc().CheckCarSchedulability(ctx, &dispatchV1.CheckCarSchedulabilityRequest{
		CarId:    order.CarId,
		ScheMode: cardispatchV1.ScheMode_ScheMode_UserFreeScheduling,
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarSchedulability error: %w", err))
	}
	if reply2.Data == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarSchedulability data empty"))
	}

	ability := reply2.Data

	return &appV1.DispatchSchedulabilityReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.DispatchSchedulabilityReply_Data{
			Enable:         ability.Enable,
			CarOnline:      ability.CarOnline,
			CarEstopOk:     ability.CarEstopOk,
			CarState:       ability.CarState,
			CarPower:       ability.CarPower,
			CarCoord:       ability.CarCoord,
			CarAutoSupport: ability.CarAutoSupport,
			CarInRoad:      ability.CarInRoad,
		},
	}, nil
}

func (s *AppService) DispatchPlanningPath(ctx context.Context, req *appV1.DispatchPlanningPathRequest) (*appV1.DispatchPlanningPathReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	reply2, err := s.grpcc.CarMeasureGrpc().CarLonLat(ctx, &carmeasureV1.Device{
		DeviceId: order.DeviceId,
	})
	if err != nil {
		return nil, fmt.Errorf("cbiz.CarLonLat error: %w", err)
	}
	carCoord := reply2.Coord

	reply3, err := s.grpcc.CarDispatchGrpc().CheckCarReachability(ctx, &dispatchV1.CheckCarReachabilityRequest{
		CarId: order.CarId,
		EndPoint: &dispatchV1.EndPoint{
			Id:  req.EndPoint.Id,
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("grpc.CheckCarReachability error: %w", err))
	}

	var routes []*appV1.DispatchPlanningPathReply_Path
	for _, path := range reply3.Data.GetPath() {
		segs := []*appV1.RoutingPath_Segement{}
		for _, seg := range path.GetSegement() {
			points := []*appV1.RoutingPath_Segement_Point{}
			for _, point := range seg.GetPoint() {
				coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
				points = append(points, &appV1.RoutingPath_Segement_Point{
					WgsLon: coord.WgsLon,
					WgsLat: coord.WgsLat,
					GcjLon: coord.GcjLon,
					GcjLat: coord.GcjLat,
					BdLon:  coord.BdLon,
					BdLat:  coord.BdLat,
				})
			}
			segs = append(segs, &appV1.RoutingPath_Segement{
				Point: points,
			})
		}

		i := 0
		minIndex := 0
		minDistance := float64(0)
		for _, segment := range segs {
			for _, point := range segment.GetPoint() {
				distance := lonlat.GpsDistance(carCoord.LatWgs84, carCoord.LonWgs84, point.WgsLat, point.WgsLon)
				if distance < minDistance || minDistance == 0 {
					minDistance = distance
					minIndex = i
				}
				i++
			}
		}

		i = 0
		remainingMileage := float64(0)
		lastPoint := &dispatchV1.PointWgs84{}
		for _, segment := range segs {
			for _, point := range segment.GetPoint() {
				if i > minIndex {
					remainingMileage = lonlat.GpsDistance(point.WgsLat, point.WgsLon, lastPoint.Lat, lastPoint.Lon)

				} else if i == minIndex {
					lastPoint.Lat = point.WgsLat
					lastPoint.Lon = point.WgsLon
				}
				i++
			}
		}

		routes = append(routes, &appV1.DispatchPlanningPathReply_Path{
			Route:            &appV1.RoutingPath{Segement: segs},
			EstimatedSecond:  float32(remainingMileage) / 2,
			EstimatedMileage: float32(remainingMileage),
		})
	}

	return &appV1.DispatchPlanningPathReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    routes,
	}, nil
}

func (s *AppService) StartDispatch(ctx context.Context, req *appV1.StartDispatchRequest) (*appV1.StartDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState == fieldstate.CarUseState_Dispatching || car.DispatchTaskID > 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	scheTask, err := s.grpcc.CarDispatchGrpc().StartScheTask(ctxg, &dispatchV1.StartScheTaskRequest{
		CarId: int32(car.ID),
		EndPoint: &dispatchV1.EndPoint{
			Id:  req.EndPoint.Id,
			Lon: req.EndPoint.Lon,
			Lat: req.EndPoint.Lat,
		},
		PathIndex: req.PathIndex,
		ScheMode:  cardispatchV1.ScheMode_ScheMode_UserFreeScheduling,
		ScheArgs: &cardispatchV1.ScheArgs{
			LoadLimit:       cardispatchV1.ScheArgs_LoadLimit_None,
			AroundObstacles: cardispatchV1.ScheArgs_AroundObstacles_No,
			EndLockState:    cardispatchV1.ScheArgs_EndLockState_OperationLock,
		},
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.StartScheTask error: %w", err))
	}

	segs := []*appV1.RoutingPath_Segement{}
	for _, seg := range scheTask.GetPath().GetSegement() {
		points := []*appV1.RoutingPath_Segement_Point{}
		for _, point := range seg.GetPoint() {
			coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
			points = append(points, &appV1.RoutingPath_Segement_Point{
				WgsLon: coord.WgsLon,
				WgsLat: coord.WgsLat,
				GcjLon: coord.GcjLon,
				GcjLat: coord.GcjLat,
				BdLon:  coord.BdLon,
				BdLat:  coord.BdLat,
			})
		}
		segs = append(segs, &appV1.RoutingPath_Segement{
			Point: points,
		})
	}

	return &appV1.StartDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.DispatchTask{
			CarId: uint32(scheTask.CarId),
			EndPoint: &appV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:         scheTask.State,
			AbnormalState: scheTask.AbnormalState,
			Path: &appV1.RoutingPath{
				Segement: segs,
			},
			Remark: scheTask.Remark,
		},
	}, nil
}

func (s *AppService) PauseDispatch(ctx context.Context, req *appV1.PauseDispatchRequest) (*appV1.PauseDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().PauseScheTask(ctxg, &dispatchV1.PauseScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.PauseScheTask error: %w", err))
	}

	return &appV1.PauseDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) RestartDispatch(ctx context.Context, req *appV1.RestartDispatchRequest) (*appV1.RestartDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().RestartScheTask(ctxg, &dispatchV1.RestartScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.RestartScheTask error: %w", err))
	}

	return &appV1.RestartDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) CancelDispatch(ctx context.Context, req *appV1.CancelDispatchRequest) (*appV1.CancelDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	ctxg := s.operatorContext(ctx, userClaim.ID)
	_, err = s.grpcc.CarDispatchGrpc().CancelScheTask(ctxg, &dispatchV1.CancelScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.CancelScheTask error: %w", err))
	}

	return &appV1.CancelDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) GetDispatch(ctx context.Context, req *appV1.GetDispatchRequest) (*appV1.GetDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching || car.DispatchTaskID == 0 {
		return nil, s.toSvcErr(ctx, fmt.Errorf("car is not dispatching"))
	}

	scheTask, err := s.grpcc.CarDispatchGrpc().GetScheTask(ctx, &dispatchV1.GetScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.GetScheTask error: %w", err))

	} else if scheTask == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("reply data is empty"))
	}

	segs := []*appV1.RoutingPath_Segement{}
	for _, seg := range scheTask.GetPath().GetSegement() {
		points := []*appV1.RoutingPath_Segement_Point{}
		for _, point := range seg.GetPoint() {
			coord := lonlat.WGS84ToFull(point.Lon, point.Lat)
			points = append(points, &appV1.RoutingPath_Segement_Point{
				WgsLon: coord.WgsLon,
				WgsLat: coord.WgsLat,
				GcjLon: coord.GcjLon,
				GcjLat: coord.GcjLat,
				BdLon:  coord.BdLon,
				BdLat:  coord.BdLat,
			})
		}
		segs = append(segs, &appV1.RoutingPath_Segement{
			Point: points,
		})
	}

	return &appV1.GetDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.DispatchTask{
			Id:    uint32(scheTask.Id),
			CarId: uint32(scheTask.CarId),
			EndPoint: &appV1.PointWgs84{
				Id:  scheTask.EndPoint.Id,
				Lon: scheTask.EndPoint.Lon,
				Lat: scheTask.EndPoint.Lat,
			},
			State:         scheTask.State,
			AbnormalState: scheTask.AbnormalState,
			Path: &appV1.RoutingPath{
				Segement: segs,
			},
			Remark: scheTask.Remark,
		},
	}, nil
}

func (s *AppService) CloseDispatch(ctx context.Context, req *appV1.CloseDispatchRequest) (*appV1.CloseDispatchReply, error) {
	userClaim, err := s.fromToken(ctx)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fromToken error: %w", err))
	}

	order, err := s.grpcc.CarOrderGrpc().GetOrder(ctx, &orderV1.GetOrderRequest{
		OrderId: int32(req.OrderId),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, err)
	}

	if int(order.UserId) != userClaim.ID {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order does not match user"))

	} else if order.OrderState != fieldstate.OrderState_UsingCar {
		return nil, s.toSvcErr(ctx, fmt.Errorf("order status not allow operate car"))
	}

	car, err := s.ubiz.GetCar(ctx, int(order.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))

	} else if car.UseState != fieldstate.CarUseState_Dispatching && car.DispatchTaskID == 0 {
		return &appV1.CloseDispatchReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
		}, nil
	}

	scheTask, err := s.grpcc.CarDispatchGrpc().GetScheTask(ctx, &dispatchV1.GetScheTaskRequest{
		CarId: int32(car.ID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatchGrpc.GetScheTask error: %w", err))

	} else if !util.InSlice(fieldstate.ScheTaskState(scheTask.State), []fieldstate.ScheTaskState{
		fieldstate.ScheTaskState_Finished, fieldstate.ScheTaskState_Canceled, fieldstate.ScheTaskState_Stopped}) {
		return nil, s.toSvcErr(ctx, fmt.Errorf("dispatch task is in progress"))
	}

	return &appV1.CloseDispatchReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AppService) GetLatestVersion(ctx context.Context, req *appV1.GetLatestVersionRequest) (*appV1.GetLatestVersionReply, error) {
	isTester := false
	userClaim, _ := s.fromToken(ctx)
	if userClaim != nil {
		user, err := s.ubiz.GetUser(ctx, userClaim.ID)
		if err != nil {
			return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetUser error: %w", err))
		}
		isTester = user.IsTester
	}

	appVersion, err := s.abiz.GetLatestVersion(ctx, &biz.GetLatestVersionReq{
		Platform: req.Platform,
		AppName:  req.AppName,
		IsTester: isTester,
	})
	if err != nil {
		if ent.IsNotFound(err) {
			return &appV1.GetLatestVersionReply{
				Code:    SuccessCode,
				Message: SuccessOperate,
				Data:    nil,
			}, nil
		}
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetLatestVersion error: %w", err))
	}

	file, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &fileV1.GetFileRequest{
		FileId: int32(appVersion.FileID),
	})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("fbiz.GetFile error: %w", err))
	}

	return &appV1.GetLatestVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &appV1.GetLatestVersionReply_Data{
			Platform:       appVersion.Platform,
			AppName:        appVersion.AppName,
			Version:        appVersion.Version,
			Content:        appVersion.Content,
			IsForceUpgrade: appVersion.IsForceUpgrade,
			DownloadUrl:    file.DownloadUrl,
			PublishTime:    util.FormatTime(appVersion.PublishTime, 0),
		},
	}, nil
}

func (s *AppService) operatorContext(ctx context.Context, userId int) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_USER_APP,
		Role:     zzzV1.Operator_ROLE_USER,
		UserId:   int32(userId),
		ClientIp: util.IgnoreError(util.ClientIP(ctx)),
	})
}

func (s *AppService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToHttpServiceError(err)
}
