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

	repo "grmicro/app/portal/appuser/internal/repo"

	"time"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/pwdhashing"

	"github.com/go-kratos/kratos/v2/log"

	confV1 "grmicro/pkg/pb/config/v1"
)

type Userbiz struct {
	appConf *confV1.App
	repo    repo.IAppletRepo
	log     *log.Helper
}

func NewUserBiz(appConf *confV1.App, repo repo.IAppletRepo, logger log.Logger) *Userbiz {

	return &Userbiz{
		appConf: appConf,
		repo:    repo,
		log:     log.NewHelper(logger),
	}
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
			AvatarURL: strings.TrimSuffix(biz.appConf.FileStorage.PubLfs.StaticResourceUrl, "/") + "headimg/default_avatar.png",
		})
		if err != nil {
			return nil, fmt.Errorf("repo.CreateUser error: %w", err)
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
