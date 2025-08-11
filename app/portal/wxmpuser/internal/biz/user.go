package biz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"google.golang.org/protobuf/types/known/timestamppb"

	confV1 "grmicro/pkg/pb/config/v1"

	repo "grmicro/app/portal/wxmpuser/internal/repo"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	v1 "grmicro/pkg/pb/portal/wxmpuser/v1"

	"time"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/pwdhashing"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"

	"github.com/go-kratos/kratos/v2/log"
)

type Userbiz struct {
	appConf *confV1.App
	repo    repo.IAppletRepo
	log     *log.Helper
	grpcc   grpcc.IClient
}

func NewUserBiz(appConf *confV1.App, grpcc grpcc.IClient, repo repo.IAppletRepo, logger log.Logger) *Userbiz {

	return &Userbiz{
		appConf: appConf,
		repo:    repo,
		log:     log.NewHelper(logger),
		grpcc:   grpcc,
	}
}

func (biz *Userbiz) GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error) {
	pois, err := biz.repo.GetPoisByIds(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPOIs error: %w", err)
	}
	return pois, nil
}

func (biz *Userbiz) GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error) {
	routes, err := biz.repo.GetScenicAreaRoutes(ctx, scenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreaRoutes error: %w", err)
	}
	return routes, nil
}

func (biz *Userbiz) Login(ctx context.Context, username string, password string) (*ent.User, error) {
	user, err := biz.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errc.NewError(errc.CodeUserNotFound, "user not found")
		}
		return nil, fmt.Errorf("repo.GetUserByUsername error: %w", err)
	}

	if !pwdhashing.VerifyPassword(password, user.Password) {
		return nil, errc.NewError(errc.CodeUserPasswdErr, "user password is wrong")
	}

	err = biz.repo.UpdateUserLoginTime(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateUser error: %w", err)
	}

	return user, nil
}

func (biz *Userbiz) LoginWx(ctx context.Context, openID string) (*ent.User, error) {
	user, err := biz.repo.GetUserByOpenID(ctx, openID)
	if err != nil {
		if !ent.IsNotFound(err) {
			return nil, fmt.Errorf("repo.FindByOpenIDUser error: %w", err)
		}

		user, err = biz.repo.CreateUser(ctx, &repo.CreateUser{
			Origin:    fieldtype.UserOrigin_WxApplet,
			OpenID:    openID,
			Nickname:  fmt.Sprintf("用户%s", time.Now().Format("20060102150405")),
			AvatarURL: strings.TrimSuffix(biz.appConf.FileStorage.PubLfs.StaticResourceUrl, "/") + "/headimg/default_avatar.png",
		})
		if err != nil {
			return nil, fmt.Errorf("repo.CreateUser error: %w", err)
		}

		// 发放免费卷
		_, err = biz.grpcc.CarOrderGrpc().IssueUserCoupon(ctx, &carorderV1.IssueUserCouponRequest{
			ScenicAreaId:   0,
			Name:           "免乘卷",
			UserId:         int32(user.ID),
			LimitAmount:    0,
			CouponAmount:   200, // 2元
			ValidStartTime: timestamppb.New(time.Now()),
			ValidEndTime:   timestamppb.New(time.Now().Add(7 * 24 * time.Hour)),
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.IssueUserCoupon error: %w", err)
		}

		// 发放免费卷
		_, err = biz.grpcc.CarOrderGrpc().IssueUserCoupon(ctx, &carorderV1.IssueUserCouponRequest{
			ScenicAreaId:   0,
			Name:           "免乘卷",
			UserId:         int32(user.ID),
			LimitAmount:    0,
			CouponAmount:   200, // 2元
			ValidStartTime: timestamppb.New(time.Now()),
			ValidEndTime:   timestamppb.New(time.Now().Add(7 * 24 * time.Hour)),
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.IssueUserCoupon error: %w", err)
		}
	} else {
		err = biz.repo.UpdateUserLoginTime(ctx, user.ID)
		if err != nil {
			return nil, fmt.Errorf("repo.CreateUser error: %w", err)
		}
	}

	return user, nil
}

func (biz *Userbiz) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return biz.repo.GetUser(ctx, id)
}

func (biz *Userbiz) UpdateUser(ctx context.Context, req *repo.UpdateUser) (*ent.User, error) {
	return biz.repo.UpdateUser(ctx, req)
}

func (biz *Userbiz) UpdatePassword(ctx context.Context, userID int, oldpassword string, newpassword string) (*ent.User, error) {
	user, err := biz.repo.GetUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetUser error: %w", err)
	}

	if !pwdhashing.VerifyPassword(oldpassword, user.Password) {
		return nil, errc.NewError(errc.CodeUserPasswdErr, "old password is wrong")
	}

	passwdhash, err := pwdhashing.HashPassword(newpassword)
	if err != nil {
		return nil, fmt.Errorf("hash password error: %w", err)
	}

	return biz.repo.UpdatePassword(ctx, userID, passwdhash)
}

func (biz *Userbiz) UpdateUserScenicArea(ctx context.Context, id int, scenicAreaID int) (*ent.User, error) {
	return biz.repo.UpdateUserScenicArea(ctx, id, scenicAreaID)
}

func (biz *Userbiz) GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error) {
	return biz.repo.GetScenicArea(ctx, scenicAreaID)
}

func (biz *Userbiz) GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error) {
	return biz.repo.GetScenicAreas(ctx)
}

func (biz *Userbiz) GetAliveCars(ctx context.Context, scenicAreaID int, useStates []int, drivingStates []int) ([]*ent.Car, error) {
	// 运营中且空闲的车辆
	cars, err := biz.repo.GetAliveCars(ctx, &repo.GetCars{
		ScenicAreaID: scenicAreaID,
		State:        []int{fieldstate.CarState_OnOperating},
		UseState:     useStates,
		DrivingState: drivingStates,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.GetCars error: %w", err)
	}

	return cars, nil
}

func (biz *Userbiz) GetOperationCars(ctx context.Context, scenicAreaID int) ([]*ent.Car, error) {
	// 运营中且空闲的车辆
	cars, err := biz.repo.GetAliveCars(ctx, &repo.GetCars{
		ScenicAreaID: scenicAreaID,
		State:        []int{fieldstate.CarState_OnOperating},
		UseState:     []int{fieldstate.CarUseState_Idle},
		DrivingState: []int{int(fieldstate.DrivingState_Operation_Lock)},
	})
	if err != nil {
		return nil, fmt.Errorf("repo.GetCars error: %w", err)
	}

	return cars, nil
}

type ChargeInfo struct {
	Id              int
	Name            string
	Image           string
	DeviceId        string
	UseState        int
	StartTimePrice  float32
	StartTimeUnit   int
	NormalTimePrice float32
	NormalTimeUnit  int
	DepositAmount   float32
	CappedDayAmount float32
	PowerThreshold  int
}

func (biz *Userbiz) GetCarChargeInfo(ctx context.Context, carID int) (*ChargeInfo, error) {
	car, err := biz.repo.GetCar(ctx, carID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCar error: %w", err)
	}

	billingStrategy, err := biz.repo.GetChargeStrategy(ctx, &repo.GetChargeStrategy{
		ScenicAreaID: car.ScenicAreaID,
		ModelID:      car.ModelID,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.GetChargeStrategy error: %w", err)
	}

	// imageUrl := ""
	// if len(car.Images) > 0 {
	// 	file, err := biz.repo.GetFile(ctx, car.Images[0])
	// 	if err != nil {
	// 		return nil, fmt.Errorf("repo.GetFile error: %w", err)
	// 	}
	// 	imageUrl = file.FilePath
	// }

	return &ChargeInfo{
		Id:              car.ID,
		Name:            car.CarName,
		Image:           "",
		DeviceId:        car.DeviceID,
		UseState:        car.UseState,
		PowerThreshold:  car.PowerThreshold,
		StartTimePrice:  float32(billingStrategy.StartTimePrice),
		StartTimeUnit:   billingStrategy.StartTimeUnit,
		NormalTimePrice: float32(billingStrategy.NormalTimePrice),
		NormalTimeUnit:  billingStrategy.NormalTimeUnit,
		DepositAmount:   float32(billingStrategy.DepositAmount),
		CappedDayAmount: float32(billingStrategy.CappedAmount),
	}, nil
}

func (biz *Userbiz) GetCar(ctx context.Context, carID int) (*ent.Car, error) {
	return biz.repo.GetCar(ctx, carID)
}

func (biz *Userbiz) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errc.NewError(errc.CodeCarOffline, "car not found")
		}

		return nil, fmt.Errorf("repo.GetCarByDeviceID error: %w", err)
	}
	return car, nil
}

func (biz *Userbiz) FindOrderList(ctx context.Context, req *repo.FindOrderList) (int, []*ent.Order, error) {
	return biz.repo.FindOrderList(ctx, req)
}

func (biz *Userbiz) GetOrderStats(ctx context.Context, userID int) (*repo.OrderStats, error) {
	return biz.repo.GetOrderStats(ctx, userID)
}

func (biz *Userbiz) GetFiles(ctx context.Context, ids []int) ([]*ent.File, error) {
	return biz.repo.GetFiles(ctx, ids)
}

func (biz *Userbiz) GetNearbyPOIs(ctx context.Context, userID int, orderID int) ([]int, error) {
	order, err := biz.repo.GetOrder(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOrder error: %w", err)

	} else if order.UserID != userID {
		return nil, fmt.Errorf("user is not order owner")
	}

	result, err := biz.repo.GetNearbyPOIs(ctx, order.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetNearbyPOIs error: %w", err)
	}

	var pois []int
	for _, poi := range result {
		pois = append(pois, poi.ID)
	}

	return pois, nil
}

func (biz *Userbiz) AddFeedback(ctx context.Context, userID int, scenicAreaID int, content string) error {
	_, err := biz.repo.AddFeedback(ctx, userID, scenicAreaID, content)
	return err
}

type WxCode struct {
	Code string `json:"code"`
}

type WxWatermark struct {
	Timestamp int    `json:"timestamp,omitempty"`
	Appid     string `json:"appid,omitempty"`
}

type WxPhoneNumber struct {
	PhoneNumber     string      `json:"phoneNumber,omitempty"`
	PurePhoneNumber string      `json:"purePhoneNumber,omitempty"`
	CountryCode     string      `json:"countryCode,omitempty"`
	Watermark       WxWatermark `json:"watermark,omitempty"`
}
type WxPhoneNumberResp struct {
	Errcode   int           `json:"errcode,omitempty"`
	Errmsg    string        `json:"errmsg,omitempty"`
	PhoneInfo WxPhoneNumber `json:"phone_info,omitempty"`
}

func (biz *Userbiz) GetWxPhoneNumber(ctx context.Context, code string, accessToken string) (string, error) {

	u, _ := url.Parse("https://api.weixin.qq.com/wxa/business/getuserphonenumber")
	query := u.Query()
	query.Add("access_token", accessToken)
	u.RawQuery = query.Encode()

	req, err := json.Marshal(WxCode{Code: code})
	if err != nil {
		return "", fmt.Errorf("json.marshal error: %w", err)
	}

	resp, err := http.Post(u.String(), "application/json", bytes.NewReader(req))
	if err != nil {
		return "", fmt.Errorf("http.Get error: %w", err)
	}
	defer resp.Body.Close()

	bs, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("io.ReadAll error: %w", err)
	}

	var wxPN WxPhoneNumberResp
	if err := json.Unmarshal(bs, &wxPN); err != nil {
		return "", fmt.Errorf("json.Unmarshall error: %w", err)
	}

	if wxPN.Errcode != 0 {
		return "", fmt.Errorf("wx phone number resp error: %d %s", wxPN.Errcode, wxPN.Errmsg)
	}

	return wxPN.PhoneInfo.PhoneNumber, nil
}

type GetOptionalFlightsRequest struct {
	ScenicAreaId int32
	StartStopId  int32
	EndStopId    int32
	TicketCount  int32
}

func (biz *Userbiz) GetOptionalFlights(ctx context.Context, req *GetOptionalFlightsRequest) ([]*v1.GetOptionalFlightsReply_Data, error) {
	reply, err := biz.grpcc.CarFlightGrpc().GetOptionalFlights(ctx, &carflightV1.GetOptionalFlightsRequest{
		ScenicAreaId: req.ScenicAreaId,
		StartStopId:  req.StartStopId,
		EndStopId:    req.EndStopId,
		TicketCount:  req.TicketCount,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetOptionalFlights error: %w", err)
	}

	var list []*v1.GetOptionalFlightsReply_Data
	if len(reply.FlightEstimates) > 0 {
		routeMap := make(map[int]*v1.Route)
		for _, flightEstimate := range reply.FlightEstimates {
			flight := flightEstimate.Flight

			minSeatNum := flight.SeatsNum
			stopStocks := flight.Stock.StopStocks
			for i := flightEstimate.StartStopIndex; i < flightEstimate.EndStopIndex; i++ {
				remainingStop := flight.SeatsNum - stopStocks[i].Sales
				if remainingStop < minSeatNum {
					minSeatNum = remainingStop
				}
			}
			if req.TicketCount > minSeatNum {
				continue
			}

			if _, exists := routeMap[int(flight.RouteId)]; !exists {
				reply, err := biz.grpcc.CarFlightGrpc().GetRoutePath(ctx, &carflightV1.GetRoutePathRequest{
					RouteId: flight.RouteId,
				})
				if err != nil {
					return nil, fmt.Errorf("grpc.GetRoutePath error: %w", err)
				}
				routeMap[int(flight.RouteId)] = &v1.Route{
					Id:    flight.RouteId,
					Stops: reply.Stops,
				}
			}

			esReply, err := biz.grpcc.CarOrderGrpc().EstimateFlightOrderAmount(ctx, &carorderV1.EstimateFlightOrderAmountRequest{
				FlightId:       flight.Id,
				StartStopIndex: flightEstimate.StartStopIndex,
				EndStopIndex:   flightEstimate.EndStopIndex,
				TicketCount:    req.TicketCount,
			})
			if err != nil {
				return nil, fmt.Errorf("grpc.EstimateFlightOrderAmount error: %w", err)
			}

			list = append(list, &v1.GetOptionalFlightsReply_Data{
				Flight: &v1.Flight{
					Id:             flight.Id,
					FlightNo:       flight.FlightNo,
					CarId:          flight.CarId,
					CarName:        flight.CarName,
					DepartureTime:  util.FormatTime(util.ToTime(flight.DepartureTime), 0),
					OperationRoute: routeMap[int(flight.RouteId)],
				},
				StartStopIndex:         flightEstimate.StartStopIndex,
				EndStopIndex:           flightEstimate.EndStopIndex,
				RemainingDuration:      float32(flightEstimate.RemainingDuration) / 60,
				RemainingMileage:       float32(flightEstimate.RemainingMileage) / 1000,
				RemainingStops:         flightEstimate.RemainingStops,
				RemainingSeats:         minSeatNum,
				AvailableSeats:         flight.SeatsNum,
				TotalSeats:             flight.SeatsNum,
				OrderAmount:            float32(esReply.OrderAmount) / 100,
				SeatTableOccupiedSeats: uint32(flightEstimate.SeatTableOccupiedSeats),
			})
		}
	}

	return list, nil
}

type GetFlightInfoRequest struct {
	FlightId         int32
	ArrivalStopIndex int32
}

func (biz *Userbiz) GetFlightInfo(ctx context.Context, req *GetFlightInfoRequest) (*v1.GetFlightInfoReply_Data, error) {
	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: req.FlightId,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
	}
	estimate, err := biz.grpcc.CarFlightGrpc().GetFlightEstimate(ctx, &carflightV1.GetFlightEstimateRequest{
		FlightId:         flight.Id,
		ArrivalStopIndex: req.ArrivalStopIndex,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlightEstimate error: %w", err)
	}

	// 获取POI信息
	pois, err := biz.repo.GetPoisByIds(ctx, util.IntSlice(flight.StopIds))
	if err != nil {
		return nil, fmt.Errorf("repo.GetPoisByIds: %w", err)
	}

	poisMap := make(map[int]*ent.Poi)
	for _, poi := range pois {
		poisMap[poi.ID] = poi
	}

	var stops []*zzzV1.Poi0
	for _, stopId := range flight.StopIds {
		poi, exists := poisMap[int(stopId)]
		if !exists {
			return nil, fmt.Errorf("not found stop id %d poi", stopId)
		}
		stops = append(stops, &zzzV1.Poi0{
			Id:   stopId,
			Name: poi.Name,
			Coord: &zzzV1.CoordPoint{
				LonWgs84: poi.WgsLon,
				LatWgs84: poi.WgsLat,
				LonGcj02: poi.GcjLon,
				LatGcj02: poi.GcjLat,
				LonBd:    poi.BdLon,
				LatBd:    poi.BdLat,
			},
		})
	}

	var coord *zzzV1.CoordPoint
	if flight.CarCoord != nil {
		fullLonlat := lonlat.WGS84ToFull(flight.CarCoord.LonWgs84, flight.CarCoord.LatWgs84)
		coord = &zzzV1.CoordPoint{
			LonWgs84: fullLonlat.WgsLon,
			LatWgs84: fullLonlat.WgsLat,
			LonGcj02: fullLonlat.GcjLon,
			LatGcj02: fullLonlat.GcjLat,
			LonBd:    fullLonlat.BdLon,
			LatBd:    fullLonlat.BdLat,
		}
	}

	return &v1.GetFlightInfoReply_Data{
		Flight: &v1.Flight{
			Id:            flight.Id,
			FlightNo:      flight.FlightNo,
			CarId:         flight.CarId,
			CarName:       flight.CarName,
			CarCoord:      coord,
			State:         flight.State,
			CurrStopId:    flight.CurrStopId,
			CurrStopIndex: flight.CurrStopIndex,
			DepartureTime: util.FormatTime(util.ToTime(flight.DepartureTime), 0),
			OperationRoute: &v1.Route{
				Id:    flight.RouteId,
				Stops: stops,
			},
		},
		RemainingDuration: float32(estimate.RemainingDuration) / 60,
		RemainingMileage:  estimate.RemainingMileage / 1000,
		RemainingStops:    estimate.RemainingStops,
	}, nil
}

func (biz *Userbiz) GetFlightTrace(ctx context.Context, flightId int) (*v1.GetFlightTraceReply_Data, error) {
	flightPath, err := biz.grpcc.CarFlightGrpc().GetFlightPath(ctx, &carflightV1.GetFlightPathRequest{
		FlightId: int32(flightId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlightPath error : %w", err)
	}

	routePath, err := biz.grpcc.CarFlightGrpc().GetRoutePath(ctx, &carflightV1.GetRoutePathRequest{
		RouteId: flightPath.RouteId,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetRoutePath error: %w", err)
	}

	return &v1.GetFlightTraceReply_Data{
		Route: &v1.RoutePath{
			Stops: routePath.Stops,
			Paths: routePath.Paths,
		},
		Trace: &v1.RoutePath{
			Stops: flightPath.Stops,
			Paths: flightPath.Paths,
		},
	}, nil
}

func (biz *Userbiz) GetCoupons(ctx context.Context, userId int, scenicAreaId int32, state int32) ([]*v1.Coupon, error) {
	reply, err := biz.grpcc.CarOrderGrpc().GetUserCoupons(ctx, &carorderV1.GetUserCouponsRequest{
		UserId:       int32(userId),
		ScenicAreaId: scenicAreaId,
		State:        state,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetuserCoupons error: %w", err)
	}

	var list []*v1.Coupon
	for _, coupon := range reply.Coupons {
		list = append(list, &v1.Coupon{
			Id:             coupon.Id,
			Name:           coupon.Name,
			CouponNo:       coupon.CouponNo,
			ScenicAreaId:   coupon.ScenicAreaId,
			UserId:         coupon.UserId,
			LimitAmount:    float32(coupon.LimitAmount) / 100,
			CouponAmount:   float32(coupon.CouponAmount) / 100,
			Status:         coupon.State,
			AvailableTime:  util.FormatTime(util.ToTime(coupon.ValidStartTime), 0),
			ExpirationTime: util.FormatTime(util.ToTime(coupon.ValidEndTime), 0),
			CreateTime:     util.FormatTime(util.ToTime(coupon.CreateTime), 0),
		})
	}
	return list, nil
}

type CreateFlightOrderRequest struct {
	UserId         int32
	FlightId       int32
	StartStopIndex int32
	EndStopIndex   int32
	TicketCount    int32
	CouponNo       string
}

func (biz *Userbiz) CreateFlightOrder(ctx context.Context, req *CreateFlightOrderRequest) (*v1.FlightOrder, error) {
	reply, err := biz.grpcc.CarOrderGrpc().CreateFlightOrder(ctx, &carorderV1.CreateFlightOrderRequest{
		UserId:         req.UserId,
		FlightId:       req.FlightId,
		StartStopIndex: req.StartStopIndex,
		EndStopIndex:   req.EndStopIndex,
		TicketCount:    req.TicketCount,
		CouponNo:       req.CouponNo,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.CreateFlightOrder error: %w", err)
	}

	flightOrder, err := biz.FlightToFlight(ctx, reply)
	if err != nil {
		return nil, fmt.Errorf("biz.flightToFlight error: %w", err)
	}

	return flightOrder, nil
}

func (biz *Userbiz) PrepayFlightOrder(ctx context.Context, userId int, orderId int) (*v1.PayParam, error) {
	reply, err := biz.grpcc.CarOrderGrpc().PrepayOrder(ctx, &carorderV1.PrepayOrderRequest{
		OrderId: int32(orderId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.PrepayFlightOrder error: %w", err)

	} else if reply.PayParam == nil {
		return nil, fmt.Errorf("reply.payParam is nil")
	}
	payparam := reply.PayParam

	return &v1.PayParam{
		OrderId:    payparam.OrderId,
		OutTradeNo: payparam.OrderNo,
		PrepayId:   payparam.PrepayId,
		Appid:      payparam.Appid,
		TimeStamp:  payparam.TimeStamp,
		NonceStr:   payparam.NonceStr,
		Package:    payparam.Package,
		SignType:   payparam.SignType,
		PaySign:    payparam.PaySign,
	}, nil
}

type StartFlightOrderReply struct {
	Data       []*v1.FlightOrder
	PageSize   int32
	PageNo     int32
	TotalPage  int32
	TotalCount int32
}

func (biz *Userbiz) GetFlightOrderList(ctx context.Context, userId int, state int, pageNo int, pageSize int) (*StartFlightOrderReply, error) {
	reply, err := biz.grpcc.CarOrderGrpc().GetFlightOrderList(ctx, &carorderV1.GetFlightOrderListRequest{
		UserId:   int32(userId),
		State:    int32(state),
		PageNo:   int32(pageNo),
		PageSize: int32(pageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlightOrderList error: %w", err)
	}

	var list []*v1.FlightOrder
	for _, order := range reply.Orders {
		flightOrder, err := biz.FlightToFlight(ctx, order)
		if err != nil {
			return nil, fmt.Errorf("biz.flightToFlight error: %w", err)
		}
		list = append(list, flightOrder)
	}

	return &StartFlightOrderReply{
		Data:       list,
		PageSize:   reply.PageSize,
		PageNo:     reply.PageNo,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

func (biz *Userbiz) GetFlightOrder(ctx context.Context, userId int, orderId int) (*v1.FlightOrder, error) {
	reply, err := biz.grpcc.CarOrderGrpc().GetFlightOrder(ctx, &carorderV1.GetFlightOrderRequest{
		OrderId: int32(orderId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlightOrder error: %w", err)
	}

	flightOrder, err := biz.FlightToFlight(ctx, reply)
	if err != nil {
		return nil, fmt.Errorf("flightToFlight error: %w", err)
	}

	return flightOrder, nil
}

type Stops struct {
	Poi   *zzzV1.Poi0
	Index int32
}

func (biz *Userbiz) GetOrderStops(ctx context.Context, userId int, orderId int) ([]*Stops, error) {
	reply, err := biz.grpcc.CarOrderGrpc().GetFlightOrder(ctx, &carorderV1.GetFlightOrderRequest{
		OrderId: int32(orderId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlightOrder error: %w", err)
	}

	flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
		FlightId: reply.FlightId,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetFlight error: %w", err)
	}

	pois, err := biz.repo.GetPoisByIds(ctx, util.IntSlice(flight.StopIds))
	if err != nil {
		return nil, fmt.Errorf("repo.GetPoisByIds error: %w", err)
	}

	poisMap := make(map[int]*zzzV1.Poi0)
	for _, poi := range pois {
		poisMap[poi.ID] = &zzzV1.Poi0{
			Id:   int32(poi.ID),
			Name: poi.Name,
			Coord: &zzzV1.CoordPoint{
				LonWgs84: poi.WgsLon,
				LatWgs84: poi.WgsLat,
				LonGcj02: poi.GcjLon,
				LatGcj02: poi.GcjLat,
				LonBd:    poi.BdLon,
				LatBd:    poi.BdLat,
			},
		}
	}

	var stopsList []*Stops
	for i := reply.StartStopIndex; i <= reply.EndStopIndex; i++ {
		stopsList = append(stopsList, &Stops{
			Poi:   poisMap[int(flight.StopIds[i])],
			Index: int32(i),
		})
	}

	return stopsList, nil
}

type CreateOrderAppealRequest struct {
	UserId         int32
	OrderId        int32
	AppealType     int32
	EndStopIndex   *int32
	EndStopImageId *int32
	Comment        string
}

func (biz *Userbiz) CreateOrderAppeal(ctx context.Context, req *CreateOrderAppealRequest) (*v1.Appeal, error) {
	appeal, err := biz.grpcc.CarOrderGrpc().CreateOrderAppeal(ctx, &carorderV1.CreateOrderAppealRequest{
		UserId:         req.UserId,
		OrderId:        req.OrderId,
		AppealType:     req.AppealType,
		EndStopIndex:   req.EndStopIndex,
		EndStopImageId: req.EndStopImageId,
		Comment:        req.Comment,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.CreateOrderAppeal error: %w", err)
	}

	al, err := biz.appealToAppeal(ctx, appeal)
	if err != nil {
		return nil, fmt.Errorf("biz.appealToAppeal error: %w", err)
	}

	return al, nil
}

type GetOrderAppealListReply struct {
	Data       []*v1.Appeal
	PageSize   int32
	PageNo     int32
	TotalPage  int32
	TotalCount int32
}

func (biz *Userbiz) GetOrderAppealList(ctx context.Context, userId int, state int, pageNo int, pageSize int) (*GetOrderAppealListReply, error) {

	reply, err := biz.grpcc.CarOrderGrpc().GetOrderAppealList(ctx, &carorderV1.GetOrderAppealListRequest{
		UserId:   int32(userId),
		State:    int32(state),
		PageNo:   int32(pageNo),
		PageSize: int32(pageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetOrderAppealList error: %w", err)
	}

	var list []*v1.Appeal
	for _, appeal := range reply.Appeals {
		al, err := biz.appealToAppeal(ctx, appeal)
		if err != nil {
			return nil, fmt.Errorf("biz.appealToAppeal error: %w", err)
		}
		list = append(list, al)
	}

	return &GetOrderAppealListReply{
		Data:       list,
		PageSize:   reply.PageSize,
		PageNo:     reply.PageNo,
		TotalPage:  reply.TotalPage,
		TotalCount: reply.TotalCount,
	}, nil
}

func (biz *Userbiz) GetOrderAppeal(ctx context.Context, userId int, appealId int) (*v1.Appeal, error) {
	reply, err := biz.grpcc.CarOrderGrpc().GetOrderAppeal(ctx, &carorderV1.GetOrderAppealRequest{
		AppealId: int32(appealId),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetOrderAppeal error: %w", err)
	}

	appeal, err := biz.appealToAppeal(ctx, reply)
	if err != nil {
		return nil, fmt.Errorf("biz.appealToAppeal error: %w", err)
	}

	return appeal, nil
}

func (biz *Userbiz) FlightToFlight(ctx context.Context, flightOrder *carorderV1.FlightOrder) (*v1.FlightOrder, error) {
	route, err := biz.grpcc.CarFlightGrpc().GetRoutePath(ctx, &carflightV1.GetRoutePathRequest{
		RouteId: flightOrder.RouteId,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.GetRoutePath error: %w", err)
	}

	var (
		startStop *zzzV1.Poi0
		endStop   *zzzV1.Poi0
	)
	for i, stop := range route.Stops {
		if i == int(flightOrder.StartStopIndex) {
			startStop = stop
		}
		if i == int(flightOrder.EndStopIndex) {
			endStop = stop
		}
	}

	return &v1.FlightOrder{
		Id:        flightOrder.Order.Id,
		OrderNo:   flightOrder.Order.OrderNo,
		OrderType: flightOrder.Order.Type,
		Flight: &v1.Flight{
			Id:            flightOrder.FlightId,
			FlightNo:      flightOrder.FlightNo,
			CarId:         flightOrder.Order.CarId,
			CarName:       flightOrder.Order.CarName,
			State:         flightOrder.FlightState,
			CurrStopId:    flightOrder.FlightCurrStopId,
			DepartureTime: "",
			OperationRoute: &v1.Route{
				Id:    flightOrder.RouteId,
				Stops: route.Stops,
			},
		},
		StartStop:      startStop,
		EndStop:        endStop,
		StartStopIndex: flightOrder.StartStopIndex,
		EndStopIndex:   flightOrder.EndStopIndex,
		CarId:          flightOrder.Order.CarId,
		CarName:        flightOrder.Order.CarName,
		TicketCount:    uint32(flightOrder.TicketCount),
		DepositAmount:  float32(flightOrder.Order.DepositAmount) / 100,
		OriginalAmount: float32(flightOrder.Order.OriginalAmount) / 100,
		OrderAmount:    float32(flightOrder.Order.OrderAmount) / 100,
		CouponAmount:   float32(flightOrder.Order.CouponAmount) / 100,
		CouponId:       flightOrder.Order.CouponId,
		CouponName:     flightOrder.Order.CouponName,
		OrderState:     flightOrder.Order.OrderState,
		CancelReason:   "",
		Remark:         flightOrder.Order.Remark,
		DepositTime:    util.FormatTime(util.ToTime(flightOrder.Order.DepositTime), 0),
		CreateTime:     util.FormatTime(util.ToTime(flightOrder.Order.CreateTime), 0),
		FinishTime:     util.FormatTime(util.ToTime(flightOrder.Order.FinishTime), 0),
	}, nil
}

func (biz *Userbiz) appealToAppeal(ctx context.Context, appeal *carorderV1.OrderAppeal) (*v1.Appeal, error) {
	var (
		endStop      *zzzV1.Poi0
		endStopImage *v1.File
	)
	if appeal.EndStopId > 0 {
		stop, err := biz.repo.GetPoi(ctx, int(appeal.EndStopId))
		if err != nil {
			return nil, fmt.Errorf("repo.GetPoi error: %w", err)
		}
		endStop = &zzzV1.Poi0{
			Id:   int32(stop.ID),
			Name: stop.Name,
			Coord: &zzzV1.CoordPoint{
				LonWgs84: stop.WgsLon,
				LatWgs84: stop.WgsLat,
				LonGcj02: stop.GcjLon,
				LatGcj02: stop.GcjLat,
				LonBd:    stop.BdLon,
				LatBd:    stop.BdLat,
			},
		}
	}
	if appeal.EndStopImageId > 0 {
		file, err := biz.grpcc.FileStorageGrpc().GetFile(ctx, &filestorageV1.GetFileRequest{
			FileId: appeal.EndStopImageId,
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.GetFile error: %w", err)
		}
		endStopImage = &v1.File{
			Id:  file.Id,
			Url: file.DownloadUrl,
		}
	}

	return &v1.Appeal{
		Id:            appeal.Id,
		OrderId:       uint32(appeal.OrderId),
		OrderNo:       appeal.OrderNo,
		Type:          v1.AppealType(appeal.Type),
		EndStop:       endStop,
		EndStopIndex:  appeal.EndStopIndex,
		EndStopImage:  endStopImage,
		Comment:       appeal.UserComment,
		Status:        appeal.State,
		RefundAmount:  float32(appeal.RefundAmount) / 100,
		ReviewComment: appeal.ReviewComment,
		ReviewTime:    util.FormatTime(util.ToTime(appeal.ReviewTime), 0),
		CreateTime:    util.FormatTime(util.ToTime(appeal.CreateTime), 0),
	}, nil
}
