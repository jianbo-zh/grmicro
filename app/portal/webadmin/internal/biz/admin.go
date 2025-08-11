package biz

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/repo"
	"math/rand"
	"path/filepath"
	"strings"
	"time"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/systemlog"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
	"grmicro/pkg/data/database/schema/types"

	conf "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/keymutex"
	"grmicro/pkg/libs/pwdhashing"
	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/wxutil"
	"grmicro/pkg/libs/zelos"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hashicorp/go-version"
	"github.com/wechatpay-apiv3/wechatpay-go/services/profitsharing"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

var PAGE_SIZE = int32(20)
var PAGE_SIZE_MAX = int32(100)

// deviceIDSeed 设备ID生成种子
var deviceIDSeed = "123456789abcdefghijkmnopqrstuvwxyz123456789ABCDEFGHJKLMNPQRSTUVWXYZ123456789"

// AppletUsecase is a Applet usecase.
type AdminBiz struct {
	grpcc grpcc.IClient

	appConf *conf.App
	payConf *wxutil.PayConf

	repo repo.IAdminRepo
	log  *log.Helper

	zelos zelos.IZelos

	saKeyMutex *keymutex.KeyMutex
}

// NewAppletUsecase new a Applet usecase.
func NewAdminBiz(appConf *conf.App, svr *conf.Server, grpcc grpcc.IClient, repo repo.IAdminRepo, zelos zelos.IZelos, logger log.Logger) *AdminBiz {
	if appConf.Wxpay == nil {
		panic("config app.wxpay not found")
	}
	if appConf.Yokee == nil {
		panic("config app.yokee not found")
	}

	payConf := &wxutil.PayConf{
		MchId:                      appConf.Wxpay.MchId,
		MchCertificateSerialNumber: appConf.Wxpay.MchCertificateSerialNumber,
		MchApiv3Key:                appConf.Wxpay.MchApiv3Key,
		MchPrivateKeyPath:          appConf.Wxpay.MchPrivateKeyPath,
		MchPublicKeyId:             appConf.Wxpay.MchPublicKeyId,
		MchPublicKeyPath:           appConf.Wxpay.MchPublicKeyPath,
		AppId:                      appConf.Wxpay.AppId,
		AppSecret:                  appConf.Wxpay.AppSecret,
		NotifyUrl:                  appConf.Wxpay.NotifyUrl,
	}

	return &AdminBiz{
		appConf:    appConf,
		payConf:    payConf,
		grpcc:      grpcc,
		repo:       repo,
		log:        log.NewHelper(logger),
		zelos:      zelos,
		saKeyMutex: keymutex.NewKeyMutex(),
	}
}

// 获取角色的权限列表
func (uc *AdminBiz) GetRoleAccess(ctx context.Context, roleId int) ([]string, error) {
	//判断redis里面有没有该角色权限
	combined := fmt.Sprintf("%s_%d", "ROLE", roleId)

	var accessCodes []string

	val, err := uc.repo.GetRedis(ctx, combined)
	if err != nil {
		role, err := uc.repo.GetRoleInfoByID(ctx, roleId)
		if err != nil {
			return nil, err

		} else if role == nil {
			return nil, nil

		} else if len(role.AccessIds) == 0 {
			return nil, nil
		}

		var accessCodeStr string
		accessList, err := uc.repo.FindAccessListByIds(ctx, role.AccessIds)
		if err != nil {
			return nil, err
		}

		if len(accessList) > 0 {
			accessCodes = make([]string, 0, len(accessList))
			accessCodeMap := make(map[string]struct{})
			for _, item := range accessList {
				if _, exists := accessCodeMap[item.Code]; !exists {
					accessCodeMap[item.Code] = struct{}{}
					accessCodes = append(accessCodes, item.Code)
				}
			}

			accessCodeStr = strings.Join(accessCodes, ",")
		}

		// 使用strings.Join将切片转换为逗号分隔的字符串
		err = uc.repo.SetRedis(ctx, combined, accessCodeStr, 0*time.Second)
		if err != nil {
			return nil, err
		}

	} else {
		accessCodes = strings.Split(val, ",")
	}

	return accessCodes, nil
}

func (uc *AdminBiz) GetScenicArea(ctx context.Context, g int) (*ent.ScenicArea, error) {
	return uc.repo.GetScenicArea(ctx, g)
}

func (uc *AdminBiz) GetScenicAreaBusCars(ctx context.Context, scenicAreaId int) ([]*ent.Car, error) {
	cars, err := uc.repo.GetScenicAreaBusCars(ctx, scenicAreaId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreaBusCars error: %w", err)
	}
	return cars, nil
}

func (uc *AdminBiz) GetScenicAreaExtendYokee(ctx context.Context, extendYokeeId int) (*ent.ScenicAreaExtendYokee, error) {
	return uc.repo.GetScenicAreaExtendYokee(ctx, extendYokeeId)
}

func (uc *AdminBiz) GetScenicAreaList(ctx context.Context, ids []int) ([]*ent.ScenicArea, error) {
	return uc.repo.GetScenicAreaList(ctx, ids)
}

func (uc *AdminBiz) CreateScenicArea(ctx context.Context, g *repo.CreateScenicArea) (*ent.ScenicArea, error) {
	return uc.repo.CreateScenicArea(ctx, g)
}

func (uc *AdminBiz) CreateScenicAreaExtendYokee(ctx context.Context, g *repo.CreateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error) {
	return uc.repo.CreateScenicAreaExtendYokee(ctx, g)
}

func (uc *AdminBiz) UpdateScenicArea(ctx context.Context, g *repo.UpdateScenicArea) (*ent.ScenicArea, error) {
	return uc.repo.UpdateScenicArea(ctx, g)
}

func (uc *AdminBiz) UpdateScenicAreaExtendYokeeId(ctx context.Context, scenicAreaId int, extendYokeeId int) (*ent.ScenicArea, error) {
	return uc.repo.UpdateScenicAreaExtendYokeeId(ctx, scenicAreaId, extendYokeeId)
}

func (uc *AdminBiz) UpdateScenicAreaExtendYokee(ctx context.Context, g *repo.UpdateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error) {
	return uc.repo.UpdateScenicAreaExtendYokee(ctx, g)
}

func (uc *AdminBiz) FindScenicAreaList(ctx context.Context, req *repo.FindScenicAreaList) (int, []*ent.ScenicArea, error) {
	return uc.repo.FindScenicAreaList(ctx, req)
}

func (uc *AdminBiz) FindScenicAreaListByIDs(ctx context.Context, ids []int) ([]*ent.ScenicArea, error) {
	return uc.repo.FindScenicAreaListByIDs(ctx, ids)
}

func (uc *AdminBiz) DeleteScenicArea(ctx context.Context, g int) error {
	return uc.repo.DeleteScenicArea(ctx, g)
}

func (uc *AdminBiz) DeleteScenicAreaExtendYokee(ctx context.Context, extendYokeeId int) error {
	return uc.repo.DeleteScenicAreaExtendYokee(ctx, extendYokeeId)
}

type UpdatePassword struct {
	ID          int
	PasswordOld string
	PasswordNew string
}

func (uc *AdminBiz) UpdatePassword(ctx context.Context, req *UpdatePassword) error {
	account, err := uc.repo.FindAccount(ctx, req.ID, nil)
	if err != nil {
		return fmt.Errorf("repo.FindAccount error: %w", err)

	} else if account == nil {
		return fmt.Errorf("not found account")
	}

	oldPassword := util.PasswordHash(req.PasswordOld, account.Account)
	if account.Password != oldPassword {
		return fmt.Errorf("password error")
	}

	_, err = uc.repo.UpdateAccountPassword(ctx, &repo.UpdateAccountPassword{
		ID:       req.ID,
		Password: util.PasswordHash(req.PasswordNew, account.Account),
	})
	return err
}

func (uc *AdminBiz) GetAccount(ctx context.Context, id int) (*ent.Account, error) {
	return uc.repo.GetAccount(ctx, id)
}

func (uc *AdminBiz) FindAccount(ctx context.Context, g int, scenicAreaIDs []int) (*Account, error) {
	account, err := uc.repo.FindAccount(ctx, g, scenicAreaIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.FindAccount error: %w", err)

	} else if account == nil {
		return nil, nil
	}

	scenicAreaID := 0
	scenicAreaName := ""
	if account.ScenicAreaID != nil {
		scenicAreaID = *account.ScenicAreaID
		scenicArea, err := uc.repo.GetScenicArea(ctx, scenicAreaID)
		if err != nil {
			return nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
		}
		scenicAreaName = scenicArea.Name
	}

	roleName := ""
	if account.RoleID > 0 {
		role, err := uc.repo.FindRole(ctx, account.RoleID)
		if err != nil {
			return nil, fmt.Errorf("repo.FindRole error: %w", err)
		} else if role == nil {
			return nil, fmt.Errorf("not found role")
		}
		roleName = role.Name
	}

	return &Account{
		ID:             account.ID,
		ScenicAreaID:   scenicAreaID,
		ScenicAreaName: scenicAreaName,
		Name:           account.Name,
		Account:        account.Account,
		RoleID:         account.RoleID,
		RoleName:       roleName,
		Status:         account.Status,
		IsSuper:        account.IsSuper,
		CreateTime:     account.CreateTime,
		UpdateTime:     account.UpdateTime,
	}, nil
}

func (uc *AdminBiz) FindAccountByAccount(ctx context.Context, g string) (*ent.Account, error) {
	return uc.repo.FindAccountByAccount(ctx, g)
}

func (uc *AdminBiz) CreateAccount(ctx context.Context, g *repo.CreateAccount) (*Account, error) {

	g.Password = util.PasswordHash(g.Password, g.Account)

	scenicAreaID := 0
	scenicAreaName := ""
	if g.ScenicAreaID > 0 {
		scenicArea, err := uc.repo.GetScenicArea(ctx, g.ScenicAreaID)
		if err != nil {
			return nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
		}
		scenicAreaID = scenicArea.ID
		scenicAreaName = scenicArea.Name
	}

	roleName := ""
	if g.RoleID > 0 {
		role, err := uc.repo.FindRole(ctx, g.RoleID)
		if err != nil {
			return nil, fmt.Errorf("repo.FindRole error: %w", err)
		} else if role == nil {
			return nil, fmt.Errorf("not found role")
		}
		roleName = role.Name
	}

	account, err := uc.repo.CreateAccount(ctx, g)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateAccount error: %w", err)
	}

	return &Account{
		ID:             account.ID,
		ScenicAreaID:   scenicAreaID,
		ScenicAreaName: scenicAreaName,
		Name:           account.Name,
		Account:        account.Account,
		RoleID:         account.RoleID,
		RoleName:       roleName,
		Status:         account.Status,
		IsSuper:        account.IsSuper,
		CreateTime:     account.CreateTime,
		UpdateTime:     account.UpdateTime,
	}, nil
}

// UpdateAccount 更新账号
func (uc *AdminBiz) UpdateAccount(ctx context.Context, g *repo.UpdateAccount) (int, error) {
	return uc.repo.UpdateAccount(ctx, g)
}

// UpdateAccountPassword 更新账号密码
func (uc *AdminBiz) UpdateAccountPassword(ctx context.Context, g *repo.UpdateAccountPassword) (int, error) {
	user, err := uc.repo.FindAccount(ctx, g.ID, g.ScenicAreaIDs)
	if err != nil {
		return 0, fmt.Errorf("repo.FindAccount error: %w", err)
	}
	g.Password = util.PasswordHash(g.Password, user.Account)
	return uc.repo.UpdateAccountPassword(ctx, g)
}

// UpdateAccountPassword 更新账号密码
func (uc *AdminBiz) UpdateAccountTokenHash(ctx context.Context, id int, tokenHash string) error {
	_, err := uc.repo.UpdateAccountTokenHash(ctx, &repo.UpdateAccountTokenHash{
		ID:        id,
		TokenHash: tokenHash,
	})
	if err != nil {
		return fmt.Errorf("repo.UpdateAccountTokenHash error: %w", err)
	}

	return nil
}

type Account struct {
	ID             int
	ScenicAreaID   int
	ScenicAreaName string
	Name           string
	Account        string
	RoleID         int
	RoleName       string
	Status         int
	IsSuper        bool
	CreateTime     time.Time
	UpdateTime     time.Time
}

func (uc *AdminBiz) FindAccountList(ctx context.Context, req *repo.FindAccountList) (int, []*Account, error) {

	total, accounts, err := uc.repo.FindAccountList(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("uc.FindAccountList error: %w", err)
	}

	var list []*Account
	for _, val := range accounts {
		scenicAreaID := 0
		scenicAreaName := ""
		if val.ScenicAreaID != nil {
			scenicArea, err := uc.repo.GetScenicArea(ctx, *val.ScenicAreaID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
			}
			scenicAreaName = scenicArea.Name
		}

		roleName := ""
		if val.RoleID > 0 {
			role, err := uc.repo.FindRole(ctx, val.RoleID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.FindRole error: %w", err)
			} else if role == nil {
				return 0, nil, fmt.Errorf("not found role")
			}
			roleName = role.Name
		}

		list = append(list, &Account{
			ID:             val.ID,
			ScenicAreaID:   scenicAreaID,
			ScenicAreaName: scenicAreaName,
			Name:           val.Name,
			Account:        val.Account,
			RoleID:         val.RoleID,
			RoleName:       roleName,
			Status:         val.Status,
			IsSuper:        val.IsSuper,
			CreateTime:     val.CreateTime,
			UpdateTime:     val.UpdateTime,
		})
	}

	return total, list, nil
}

func (uc *AdminBiz) DelAccount(ctx context.Context, g int, scenicAreaIDs []int) (int, error) {
	return uc.repo.DelAccount(ctx, g, scenicAreaIDs)
}

func (uc *AdminBiz) FindRole(ctx context.Context, g int) (*ent.Role, error) {
	return uc.repo.FindRole(ctx, g)
}

func (uc *AdminBiz) CreateRole(ctx context.Context, g *ent.Role) (*ent.Role, error) {
	return uc.repo.CreateRole(ctx, g)
}

func (uc *AdminBiz) UpdateRole(ctx context.Context, g *ent.Role) (int, error) {
	err := uc.repo.DelRedis(ctx, fmt.Sprintf("%s_%d", "ROLE", g.ID))
	if err != nil {
		return 0, fmt.Errorf("repo.DelRedis error: %w", err)
	}
	return uc.repo.UpdateRole(ctx, g)
}

func (uc *AdminBiz) UpdateRoleToAccess(ctx context.Context, g *repo.BackgroundRoleAccess) (int, error) {
	err := uc.repo.DelRedis(ctx, fmt.Sprintf("%s_%d", "ROLE", g.ID))
	if err != nil {
		return 0, fmt.Errorf("repo.DelRedis error: %w", err)
	}
	return uc.repo.UpdateRoleToAccess(ctx, g)
}

func (uc *AdminBiz) FindRoleListPage(ctx context.Context, req *repo.ListBaseRequest) (int, []*ent.Role, error) {
	totalCount, err := uc.repo.FindRoleCount(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	list, err := uc.repo.FindRoleListPage(ctx, req)
	if err != nil {
		return 0, nil, err
	}
	return totalCount, list, nil
}

func (uc *AdminBiz) DelRole(ctx context.Context, g int) (int, error) {
	err := uc.repo.DelRedis(ctx, fmt.Sprintf("%s_%d", "ROLE", g))
	if err != nil {
		return 0, fmt.Errorf("repo.DelRedis error: %w", err)
	}

	return uc.repo.DelRole(ctx, g)
}

func (uc *AdminBiz) FindAccess(ctx context.Context, g int) (*ent.Access, error) {
	return uc.repo.FindAccess(ctx, g)
}

func (uc *AdminBiz) CreateSystemAccess(ctx context.Context, sal []*ent.Access) error {
	err := uc.repo.CreateSystemAccessSentinel(ctx, 10000)
	if err != nil {
		return fmt.Errorf("repo.CreateSystemAccessSentinel error: %w", err)
	}

	return uc.repo.CreateSystemAccess(ctx, sal)
}

func (uc *AdminBiz) CreateAccess(ctx context.Context, g *ent.Access) (*ent.Access, error) {
	return uc.repo.CreateAccess(ctx, g)
}

func (uc *AdminBiz) UpdateAccess(ctx context.Context, g *ent.Access) (int, error) {
	return uc.repo.UpdateAccess(ctx, g)
}

func (uc *AdminBiz) FindAccessList(ctx context.Context) ([]*ent.Access, error) {
	return uc.repo.FindAccessList(ctx)
}

func (uc *AdminBiz) DelAccess(ctx context.Context, g int) (int, error) {
	return uc.repo.DelAccess(ctx, g)
}

func (uc *AdminBiz) FindAccessListByIds(ctx context.Context, g []int) ([]*ent.Access, error) {
	return uc.repo.FindAccessListByIds(ctx, g)
}

func (uc *AdminBiz) FindCarsModels(ctx context.Context, g int) (*ent.CarsModels, error) {
	return uc.repo.FindCarsModels(ctx, g)
}

func (uc *AdminBiz) CreateCarsModels(ctx context.Context, g *ent.CarsModels) (*ent.CarsModels, error) {
	return uc.repo.CreateCarsModels(ctx, g)
}

func (uc *AdminBiz) UpdateCarsModels(ctx context.Context, g *ent.CarsModels) (int, error) {
	return uc.repo.UpdateCarsModels(ctx, g)
}

type CarsModels struct {
	ID                 int
	ModelName          string
	ModelRemark        string
	VehicleDescFileId  int
	VehicleDescFileURL string
	GroupCount         int
	CreateTime         time.Time
	UpdateTime         time.Time
}

func (uc *AdminBiz) FindCarsModelsListPage(ctx context.Context, req *repo.ListBaseRequest) (int, []*CarsModels, error) {

	totalCount, err := uc.repo.FindCarsModelsCount(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	list, err := uc.repo.FindCarsModelsListPage(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	fileCli, err := uc.grpcc.FileStorageClient(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("grpcc.FileStorageClient error: %w", err)
	}

	var result []*CarsModels
	for _, val := range list {
		count, err := val.QueryGroups().Count(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("query groups count error: %w", err)
		}

		fileId := 0
		fileurl := ""
		if val.VehicleDescFileID > 0 {
			file, err := fileCli.GetFile(ctx, &fileV1.GetFileRequest{
				FileId: int32(val.VehicleDescFileID),
			})
			if err != nil {
				return 0, nil, fmt.Errorf("fileCli.GetFile error: %w", err)
			}
			fileId = int(file.Id)
			fileurl = file.DownloadUrl
		}

		result = append(result, &CarsModels{
			ID:                 val.ID,
			ModelName:          val.ModelName,
			ModelRemark:        val.ModelRemark,
			GroupCount:         count,
			CreateTime:         val.CreateTime,
			UpdateTime:         val.UpdateTime,
			VehicleDescFileId:  fileId,
			VehicleDescFileURL: fileurl,
		})
	}

	return totalCount, result, nil
}

func (uc *AdminBiz) DelCarsModels(ctx context.Context, g int) (int, error) {
	return uc.repo.DelCarsModels(ctx, g)
}

func (uc *AdminBiz) FindCarsModelsListByIds(ctx context.Context, g []int) ([]*ent.CarsModels, error) {
	return uc.repo.FindCarsModelsListByIds(ctx, g)
}

func (uc *AdminBiz) CreateCarsModelsGroups(ctx context.Context, g *ent.CarsModelsGroups) (*ent.CarsModelsGroups, error) {
	return uc.repo.CreateCarsModelsGroups(ctx, g)
}

func (uc *AdminBiz) UpdateCarsModelsGroups(ctx context.Context, g *ent.CarsModelsGroups) (int, error) {
	return uc.repo.UpdateCarsModelsGroups(ctx, g)
}

func (uc *AdminBiz) FindCarsModelsGroups(ctx context.Context, g int) (*ent.CarsModelsGroups, error) {
	return uc.repo.FindCarsModelsGroups(ctx, g)
}

type CarsModelsGroups struct {
	ID          int
	ModelID     int
	GroupName   string
	GroupRemark string
	Count       int
	CreateTime  time.Time
	UpdateTime  time.Time
}

func (uc *AdminBiz) FindCarsModelsGroupsListPage(ctx context.Context, req *repo.ListBaseRequest) (int, []*CarsModelsGroups, error) {

	totalCount, err := uc.repo.FindCarsModelsGroupsCount(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	list, err := uc.repo.FindCarsModelsGroupsListPage(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	var result []*CarsModelsGroups
	for _, val := range list {
		count, err := val.QueryParams().Count(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("query params count error: %w", err)
		}
		result = append(result, &CarsModelsGroups{
			ID:          val.ID,
			ModelID:     val.ModelID,
			GroupName:   val.GroupName,
			GroupRemark: val.GroupRemark,
			Count:       count,
			CreateTime:  val.CreateTime,
			UpdateTime:  val.UpdateTime,
		})
	}

	return totalCount, result, nil
}

func (uc *AdminBiz) DelCarsModelsGroups(ctx context.Context, g int) (int, error) {
	return uc.repo.DelCarsModelsGroups(ctx, g)
}

func (uc *AdminBiz) FindCarsModelsGroupsListByIds(ctx context.Context, g []int) ([]*ent.CarsModelsGroups, error) {
	return uc.repo.FindCarsModelsGroupsListByIds(ctx, g)
}

// FindCarsModelsParamsList 型号参数列表
func (uc *AdminBiz) FindCarsModelsParamsList(ctx context.Context, param *repo.FindCarsModelsParamsList) (int, []*ent.CarsModelsGroupsParams, error) {
	return uc.repo.FindCarsModelsParamsList(ctx, param)
}

// FindCarsModelsParams 查找型号参数
func (uc *AdminBiz) FindCarsModelsParams(ctx context.Context, id int) (*ent.CarsModelsGroupsParams, error) {
	return uc.repo.FindCarsModelsParams(ctx, id)
}

// CreateCarsModelsParams 创建型号参数
func (uc *AdminBiz) CreateCarsModelsParams(ctx context.Context, param *repo.CreateCarsModelsParams) (*ent.CarsModelsGroupsParams, error) {

	group, err := uc.repo.FindCarsModelsGroups(ctx, int(param.GroupId))
	if err != nil {
		return nil, fmt.Errorf("repo.FindCarsModelsGroups error: %w", err)
	} else if group == nil {
		return nil, fmt.Errorf("not found model group")
	}

	param.ModelId = int32(group.ModelID)

	return uc.repo.CreateCarsModelsParams(ctx, param)
}

// UpdateCarsModelsParams 更新型号参数
func (uc *AdminBiz) UpdateCarsModelsParams(ctx context.Context, param *repo.UpdateCarsModelsParams) (*ent.CarsModelsGroupsParams, error) {
	return uc.repo.UpdateCarsModelsParams(ctx, param)
}

// DeleteCarsModelsParams 删除型号参数
func (uc *AdminBiz) DeleteCarsModelsParams(ctx context.Context, id int) error {
	return uc.repo.DeleteCarsModelsParams(ctx, id)
}

func (uc *AdminBiz) FindCars(ctx context.Context, g int, scenicAreaIDs []int) (*ent.Car, error) {
	return uc.repo.FindCars(ctx, g, scenicAreaIDs)
}

func (uc *AdminBiz) GetCarExtendYokee(ctx context.Context, extendYokeeId int) (*ent.CarExtendYokee, error) {
	return uc.repo.GetCarExtendYokee(ctx, extendYokeeId)
}

func (uc *AdminBiz) CreateCars(ctx context.Context, g *ent.Car) (*ent.Car, error) {

	deviceID, err := uc.deviceID(ctx, g.ModelID, g.ProduceTime.Year())
	if err != nil {
		return nil, fmt.Errorf("generate device id error: %w", err)
	}

	activateCode, err := uc.activateCode(ctx)
	if err != nil {
		return nil, fmt.Errorf("generate activate code error: %w", err)
	}

	g.DeviceID = deviceID
	g.ActivateCode = activateCode

	car, err := uc.repo.CreateCars(ctx, g)
	if err != nil {
		return nil, fmt.Errorf("repo.CreateCars error: %w", err)
	}
	return car, nil
}

func (uc *AdminBiz) CreateCarExtendYokee(ctx context.Context, req *repo.CreateCarExtendYokee) (*ent.CarExtendYokee, error) {
	return uc.repo.CreateCarExtendYokee(ctx, req)
}

func (uc *AdminBiz) UpdateCarExtendYokeeId(ctx context.Context, carId int, extendYokeeId int) (*ent.Car, error) {
	return uc.repo.UpdateCarExtendYokeeId(ctx, carId, extendYokeeId)
}

func (uc *AdminBiz) deviceID(ctx context.Context, modelID int, productYear int) (string, error) {
	model, err := uc.repo.FindCarsModels(ctx, modelID)
	if err != nil {
		return "", fmt.Errorf("repo.FindCarsModels error: %w", err)
	}

	model, err = uc.repo.UpdateModelCarIncr(ctx, model.ID)
	if err != nil {
		return "", fmt.Errorf("repo.IncrModelCarIncr error: %w", err)
	}

	return fmt.Sprintf("%s%d%05d", model.ModelName, productYear, model.CarIncr), nil
}

// genDeviceID 随机生成设备ID，最多尝试3次
func (uc *AdminBiz) activateCode(ctx context.Context) (string, error) {

	seedBs := []byte(deviceIDSeed)
	rand.Shuffle(len(seedBs), func(i, j int) { seedBs[i], seedBs[j] = seedBs[j], seedBs[i] })
	deviceIDSeed = string(seedBs)

	code := make([]byte, 12)
	for i := 0; i < 3; i++ {
		for i := 0; i < 12; i++ {
			code[i] = seedBs[rand.Intn(76)]
		}

		activateCode := fmt.Sprintf("%s-%s-%s", code[0:4], code[4:8], code[8:12])
		car, err := uc.repo.FindCarByActivateCode(ctx, activateCode)
		if err != nil {
			return "", fmt.Errorf("repo.FindCarByActivateCode error: %w", err)

		} else if car == nil {
			return activateCode, nil
		}
	}
	return "", fmt.Errorf("failed to retry 3 times")
}

func (uc *AdminBiz) UpdateCars(ctx context.Context, g *ent.Car) (int, error) {
	return uc.repo.UpdateCars(ctx, g)
}

func (uc *AdminBiz) UpdateCarExtendYokee(ctx context.Context, req *repo.UpdateCarExtendYokee) (*ent.CarExtendYokee, error) {
	return uc.repo.UpdateCarExtendYokee(ctx, req)
}

func (uc *AdminBiz) UnbindCars(ctx context.Context, id int) error {
	affectedRows, err := uc.repo.UnbindCars(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.UnbindCars error: %w", err)

	} else if affectedRows == 0 {
		return fmt.Errorf("car not exists")
	}

	return nil
}

func (uc *AdminBiz) FindCarsListPage(ctx context.Context, req *repo.CarsListRequest) (int, []*ent.Car, error) {
	totalCount, err := uc.repo.FindCarsCount(ctx, req)
	if err != nil {
		return 0, nil, err
	}

	list, err := uc.repo.FindCarsListPage(ctx, req)
	if err != nil {
		return 0, nil, err
	}
	return totalCount, list, nil
}

func (uc *AdminBiz) DelCars(ctx context.Context, g int, scenicAreaIDs []int) (int, error) {
	return uc.repo.DelCars(ctx, g, scenicAreaIDs)
}

func (uc *AdminBiz) DelCarExtendYokee(ctx context.Context, extendYokeeId int) error {
	return uc.repo.DelCarExtendYokee(ctx, extendYokeeId)
}

func (uc *AdminBiz) FindCarsListByIds(ctx context.Context, g []int, scenicAreaID int) ([]*ent.Car, error) {
	return uc.repo.FindCarsListByIds(ctx, g, scenicAreaID)
}

func (uc *AdminBiz) FindOperationUserList(ctx context.Context, req *repo.FindOperationUserList) (int, []*ent.OperationUser, error) {
	return uc.repo.FindOperationUserList(ctx, req)

}
func (uc *AdminBiz) FindOperationUser(ctx context.Context, g int, scenicAreaIDs []int) (*ent.OperationUser, error) {
	return uc.repo.FindOperationUser(ctx, g, scenicAreaIDs)
}

func (uc *AdminBiz) CreateOperationUser(ctx context.Context, g *repo.CreateOperationUser) (*ent.OperationUser, error) {
	g.Password = util.PasswordHashOps(g.Password)
	return uc.repo.CreateOperationUser(ctx, g)
}

func (uc *AdminBiz) UpdateOperationUser(ctx context.Context, g *repo.UpdateOperationUser) (*ent.OperationUser, error) {
	return uc.repo.UpdateOperationUser(ctx, g)
}

func (uc *AdminBiz) UpdateOperationUserPassword(ctx context.Context, g *repo.UpdateOperationUserPassword, scenicAreaIDs []int) (int, error) {
	user, err := uc.FindOperationUser(ctx, g.ID, scenicAreaIDs)
	if err != nil {
		return 0, fmt.Errorf("uc.FindOperationUser error: %w", err)

	} else if user == nil {
		return 0, nil
	}
	g.Password = util.PasswordHashOps(g.Password)

	return uc.repo.UpdateOperationUserPassword(ctx, g)
}

func (uc *AdminBiz) DeleteOperationUser(ctx context.Context, g int, scenicAreaIDs []int) error {
	return uc.repo.DelOperationUser(ctx, g, scenicAreaIDs)
}

type SystemLog struct {
	Action     string
	User       string
	ScenicArea string
	ClientIP   string
	LoginType  string
	Content    string
	Status     bool
	Remarks    string
	Timestamp  int
}

func (uc *AdminBiz) RecordSystemLog(ctx context.Context, l *SystemLog) (int, error) {

	var status systemlog.Status
	if l.Status {
		status = systemlog.StatusSuccess
	} else {
		status = systemlog.StatusFailure
	}

	slog, err := uc.repo.CreateSystemLog(ctx, &ent.SystemLog{
		Timestamp:  l.Timestamp,
		Action:     l.Action,
		User:       l.User,
		ScenicArea: l.ScenicArea,
		SourceIP:   l.ClientIP,
		LoginType:  systemlog.LoginTypeWeb, // 默认web
		Content:    l.Content,
		Status:     status,
		Remarks:    l.Remarks,
	})
	if err != nil {
		return 0, fmt.Errorf("repo.SaveSystemLog error: %w", err)
	}
	return int(slog.ID), nil
}

func (uc *AdminBiz) FindSystemLogs(ctx context.Context, req *repo.FindSystemLogsRequest) (int, []*ent.SystemLog, error) {
	total, list, err := uc.repo.FindSystemLogs(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.FindSystemLogs error: %w", err)
	}

	return total, list, nil

}

func (uc *AdminBiz) FindSystemLogsByIDs(ctx context.Context, ids []uint64) ([]*ent.SystemLog, error) {
	list, err := uc.repo.FindSystemLogsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("repo.FindSystemLogs error: %w", err)
	}

	return list, nil
}

func (uc *AdminBiz) Login(ctx context.Context, account string, password string) (*ent.Account, error) {
	admin, err := uc.repo.FindAccountByAccount(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("repo.FindAccountByAccount error: %w", err)

	} else if admin == nil {
		return nil, ErrNotFound
	}

	passwordHash := util.PasswordHash(password, account)
	if admin.Password != passwordHash {
		return nil, ErrPasswdWrong
	}

	return admin, nil
}

// CreateFile 添加文件
func (uc *AdminBiz) CreateFile(ctx context.Context, file *ent.File) (*ent.File, error) {
	return uc.repo.CreateFile(ctx, file)
}

// FindFileListByIDs 文件列表（ByIDs）
func (uc *AdminBiz) FindFileListByIDs(ctx context.Context, ids []int) ([]*ent.File, error) {
	return uc.repo.FindFileListByIDs(ctx, ids)
}

func (uc *AdminBiz) GetPoi(ctx context.Context, id int) (*ent.Poi, error) {
	return uc.repo.GetPoi(ctx, id)
}

func (uc *AdminBiz) GetPoiExtendYokee(ctx context.Context, extendYokeeId int) (*ent.PoiExtendYokee, error) {
	return uc.repo.GetPoiExtendYokee(ctx, extendYokeeId)
}

type PoiExtendYokee struct {
	IsYokee          bool
	YokeeStopId      int
	YokeeStopName    string
	YokeeStationID   int
	YokeeStationName string
}

// CreatePOI 添加POI点
func (uc *AdminBiz) CreatePOI(ctx context.Context, poi *ent.Poi, yokee *PoiExtendYokee) (*ent.Poi, error) {

	poi, err := uc.repo.CreatePOI(ctx, poi)
	if err != nil {
		return nil, fmt.Errorf("repo.CreatePoi error: %w", err)
	}

	if yokee.IsYokee {
		extend, err := uc.repo.CreatePoiExtendYokee(ctx, &repo.CreatePoiExtendYokee{
			PoiId:            poi.ID,
			YokeeStationId:   yokee.YokeeStationID,
			YokeeStationName: yokee.YokeeStationName,
			YokeeStopId:      yokee.YokeeStopId,
			YokeeStopName:    yokee.YokeeStopName,
		})
		if err != nil {
			return nil, fmt.Errorf("repo.CreatePoiExtendYokee error: %w", err)
		}

		poi, err = uc.repo.BindPoiExtendYokeeId(ctx, poi.ID, extend.ID)
		if err != nil {
			return nil, fmt.Errorf("repo.BindPoiExtendYokeeId error: %w", err)
		}
	}

	return poi, nil
}

// UpdatePOI 更新poi点
func (uc *AdminBiz) UpdatePOI(ctx context.Context, poi *ent.Poi, yokee *PoiExtendYokee) (int, error) {
	oldPoi, err := uc.GetPoi(ctx, int(poi.ID))
	if err != nil {
		return 0, fmt.Errorf("uc.GetPoi error: %w", err)
	}

	if oldPoi.ExtendYokeeID != nil {
		_, err := uc.repo.UpdatePoiExtendYokee(ctx, &repo.UpdatePoiExtendYokee{
			ExtendYokeeID:    *oldPoi.ExtendYokeeID,
			YokeeStopId:      yokee.YokeeStopId,
			YokeeStopName:    yokee.YokeeStopName,
			YokeeStationId:   yokee.YokeeStationID,
			YokeeStationName: yokee.YokeeStationName,
		})
		if err != nil {
			return 0, fmt.Errorf("repo.UpdatePoiExtendYokee error: %w", err)
		}
	}
	return uc.repo.UpdatePOI(ctx, poi)
}

// DeletePOI 删除poi点
func (uc *AdminBiz) DeletePOI(ctx context.Context, poiId int, adminId int, adminName string) error {
	oldPoi, err := uc.repo.GetPoi(ctx, poiId)
	if err != nil {
		return fmt.Errorf("biz.GetPoi error: %w", err)
	}

	if oldPoi.ExtendYokeeID != nil {
		err = uc.repo.DeletePoiExtendYokee(ctx, *oldPoi.ExtendYokeeID)
		if err != nil {
			return fmt.Errorf("repo.DeletePoiExtendYokee error: %w", err)
		}
	}

	err = uc.repo.DeletePOI(ctx, poiId)
	if err != nil {
		return fmt.Errorf("repo.DeletePOI error: %w", err)
	}

	return nil
}

// FindPOIList poi点列表
func (uc *AdminBiz) FindPOIList(ctx context.Context, param *repo.FindPOIList) (int, []*ent.Poi, error) {
	return uc.repo.FindPOIList(ctx, param)
}

func (uc *AdminBiz) FindCarOperateLogList(ctx context.Context, param *repo.FindCarOperateLogList) (int, []*ent.CarsOperateLog, error) {
	return uc.repo.FindCarOperateLogList(ctx, param)
}

func (uc *AdminBiz) FindCarOperateLogsByIDs(ctx context.Context, ids []int32) ([]*ent.CarsOperateLog, error) {
	idArr := make([]int, 0, len(ids))
	for _, id := range ids {
		idArr = append(idArr, int(id))
	}
	return uc.repo.FindCarOperateLogsByIDs(ctx, idArr)
}

func (uc *AdminBiz) FindCarOperateLogs(ctx context.Context, param *repo.FindCarOperateLogs) ([]*ent.CarsOperateLog, error) {
	if param.CarID > 0 {
		car, err := uc.repo.GetCar(ctx, int(param.CarID))
		if err != nil {
			return nil, fmt.Errorf("repo.GetCar error: %w", err)
		}
		param.DeviceID = car.DeviceID
	}

	return uc.repo.FindCarOperateLogs(ctx, param)
}

func (uc *AdminBiz) CreateProfitReceiver(ctx context.Context, param *ent.ProfitReceiver) (*ent.ProfitReceiver, error) {
	rt := profitsharing.RECEIVERTYPE_MERCHANT_ID
	if param.ReceiverType == 2 {
		rt = profitsharing.RECEIVERTYPE_PERSONAL_OPENID
	}

	scenicArea, err := uc.repo.GetScenicArea(ctx, param.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
	}
	if scenicArea.MchID == "" {
		return nil, fmt.Errorf("scenicArea.MchID is empty")
	}
	param.MchID = scenicArea.MchID

	receivers, err := uc.repo.GetEnableProfitReceivers(ctx, param.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetEnableProfitReceivers error: %w", err)
	}

	sharingRatio := param.SharingRatio
	for _, recv := range receivers {
		sharingRatio += recv.SharingRatio
	}

	// 微信后端设置的最大分账比例为：30%
	if sharingRatio > 30 {
		return nil, ErrProfitRatioOverflow
	}

	_, err = wxutil.AddReceiver(ctx, uc.payConf, &wxutil.AddReceiverRequest{
		Type:         rt,
		Account:      param.ReceiverAccount,
		Name:         param.ReceiverName,
		RelationType: profitsharing.RECEIVERRELATIONTYPE_PARTNER,
		SubMchId:     scenicArea.MchID,
	})
	if err != nil {
		return nil, fmt.Errorf("wxPay.AddReceiver error: %w", err)
	}

	return uc.repo.CreateProfitReceiver(ctx, param)
}

func (uc *AdminBiz) UpdateProfitReceiver(ctx context.Context, param *ent.ProfitReceiver) (int, error) {
	receivers, err := uc.repo.GetEnableProfitReceivers(ctx, param.ScenicAreaID)
	if err != nil {
		return 0, fmt.Errorf("repo.GetEnableProfitReceivers error: %w", err)
	}

	sharingRatio := float64(0)
	for _, recv := range receivers {
		if recv.ID == param.ID {
			sharingRatio += param.SharingRatio
		} else {
			sharingRatio += recv.SharingRatio
		}
	}

	// 微信后端设置的最大分账比例为：30%
	if sharingRatio > 30 {
		return 0, ErrProfitRatioOverflow
	}

	return uc.repo.UpdateProfitReceiver(ctx, param)
}

func (uc *AdminBiz) DeleteProfitReceiver(ctx context.Context, id int, scenicAreaIDs []int) error {
	_, err := uc.repo.GetProfitReceiver(ctx, id, scenicAreaIDs)
	if err != nil {
		return fmt.Errorf("repo.GetProfitReceiver error: %w", err)
	}

	// rt := profitsharing.RECEIVERTYPE_MERCHANT_ID
	// if pr.ReceiverType == 2 {
	// 	rt = profitsharing.RECEIVERTYPE_PERSONAL_OPENID
	// }
	// fmt.Println("delete: ", pr.ReceiverAccount)

	// _, err = uc.pbiz.DeleteReceiver(ctx, &wxpaybiz.DeleteReceiverRequest{
	// 	Type:     rt,
	// 	Account:  pr.ReceiverAccount,
	// 	SubMchId: pr.MchID,
	// })
	// if err != nil {
	// 	return fmt.Errorf("wxPay.DeleteReceiver error: %w", err)
	// }

	err = uc.repo.DeleteProfitReceiver(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.DeleteProfitReceiver error: %w", err)
	}

	return nil
}

func (uc *AdminBiz) FindProfitReceiverList(ctx context.Context, param *repo.GetProfitReceiverList) (int, []*ent.ProfitReceiver, error) {
	return uc.repo.GetProfitReceiverList(ctx, param)
}

func (uc *AdminBiz) FindPayTxBillList(ctx context.Context, param *repo.GetPayTxBillList) (int, []*ent.PayTxBill, error) {
	return uc.repo.GetPayTxBillList(ctx, param)
}

type CreateBillingStrategy struct {
	Name               string
	ScenicAreaId       int
	ModelId            int
	MainMode           int
	StartTimePrice     int
	StartTimeUnit      int
	NormalTimePrice    int
	NormalTimeUnit     int
	StartMileagePrice  int
	StartMileageUnit   int
	NormalMileagePrice int
	NormalMileageUnit  int
	CappedAmount       int
	DepositAmount      int
}

func (uc *AdminBiz) CreateBillingStrategy(ctx context.Context, req *CreateBillingStrategy) (*ent.BillingStrategy, error) {
	return uc.repo.CreateBillingStrategy(ctx, &ent.BillingStrategy{
		Name:               req.Name,
		ScenicAreaID:       req.ScenicAreaId,
		ModelID:            req.ModelId,
		MainMode:           req.MainMode,
		StartTimePrice:     req.StartTimePrice,
		StartTimeUnit:      req.StartTimeUnit,
		NormalTimePrice:    req.NormalTimePrice,
		NormalTimeUnit:     req.NormalTimeUnit,
		StartMileagePrice:  req.StartMileagePrice,
		StartMileageUnit:   req.StartMileageUnit,
		NormalMileagePrice: req.NormalMileagePrice,
		NormalMileageUnit:  req.NormalMileageUnit,
		CappedAmount:       req.CappedAmount,
		DepositAmount:      req.DepositAmount,
	})
}

type UpdateBillingStrategy struct {
	ID                 int
	Name               string
	ScenicAreaId       int
	ModelId            int
	MainMode           int
	StartTimePrice     int
	StartTimeUnit      int
	NormalTimePrice    int
	NormalTimeUnit     int
	StartMileagePrice  int
	StartMileageUnit   int
	NormalMileagePrice int
	NormalMileageUnit  int
	CappedAmount       int
	DepositAmount      int
}

func (uc *AdminBiz) UpdateBillingStrategy(ctx context.Context, req *UpdateBillingStrategy) error {
	return uc.repo.UpdateBillingStrategy(ctx, &ent.BillingStrategy{
		ID:                 req.ID,
		Name:               req.Name,
		ScenicAreaID:       req.ScenicAreaId,
		ModelID:            req.ModelId,
		MainMode:           req.MainMode,
		StartTimePrice:     req.StartTimePrice,
		StartTimeUnit:      req.StartTimeUnit,
		NormalTimePrice:    req.NormalTimePrice,
		NormalTimeUnit:     req.NormalTimeUnit,
		StartMileagePrice:  req.StartMileagePrice,
		StartMileageUnit:   req.StartMileageUnit,
		NormalMileagePrice: req.NormalMileagePrice,
		NormalMileageUnit:  req.NormalMileageUnit,
		CappedAmount:       req.CappedAmount,
		DepositAmount:      req.DepositAmount,
	})
}

func (uc *AdminBiz) DeleteBillingStrategy(ctx context.Context, id int, scenicAreaIDs []int) error {
	return uc.repo.DeleteBillingStrategy(ctx, id, scenicAreaIDs)
}

type BillingStrategy struct {
	ID                 int
	Name               string
	ScenicAreaId       int
	ScenicAreaName     string
	ModelId            int
	ModelName          string
	MainMode           int
	StartTimePrice     float32
	StartTimeUnit      int
	NormalTimePrice    float32
	NormalTimeUnit     int
	StartMileagePrice  float32
	StartMileageUnit   int
	NormalMileagePrice float32
	NormalMileageUnit  int
	CappedAmount       float32
	DepositAmount      float32
	CreateTime         time.Time
	UpdateTime         time.Time
}

func (uc *AdminBiz) GetBillingStrategy(ctx context.Context, scenicAreaID int, modelID int) (*ent.BillingStrategy, error) {
	return uc.repo.GetBillingStrategy(ctx, scenicAreaID, modelID)
}

func (uc *AdminBiz) GetBillingStrategyList(ctx context.Context, req *repo.GetBillingStrategyList) (int, []*BillingStrategy, error) {
	total, result, err := uc.repo.GetBillingStrategyList(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetBillingStrategyList error: %w", err)
	}

	var list []*BillingStrategy
	for _, val := range result {
		scenicAreaName := ""
		if val.ScenicAreaID > 0 {
			scenicArea, err := uc.repo.GetScenicArea(ctx, val.ScenicAreaID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
			}
			scenicAreaName = scenicArea.Name
		}
		modelName := ""
		if val.ModelID > 0 {
			model, err := uc.repo.FindCarsModels(ctx, val.ModelID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
			}
			modelName = model.ModelName
		}

		list = append(list, &BillingStrategy{
			ID:                 val.ID,
			Name:               val.Name,
			ScenicAreaId:       val.ScenicAreaID,
			ScenicAreaName:     scenicAreaName,
			ModelId:            val.ModelID,
			ModelName:          modelName,
			MainMode:           val.MainMode,
			StartTimePrice:     float32(val.StartTimePrice),
			StartTimeUnit:      val.StartTimeUnit,
			NormalTimePrice:    float32(val.NormalTimePrice),
			NormalTimeUnit:     val.NormalTimeUnit,
			StartMileagePrice:  float32(val.StartMileagePrice),
			StartMileageUnit:   val.StartMileageUnit,
			NormalMileagePrice: float32(val.NormalMileagePrice),
			NormalMileageUnit:  val.NormalMileageUnit,
			CappedAmount:       float32(val.CappedAmount),
			DepositAmount:      float32(val.DepositAmount),
			CreateTime:         val.CreateTime,
			UpdateTime:         val.UpdateTime,
		})
	}

	return total, list, nil
}

func (uc *AdminBiz) CreateScenicAreaMap(ctx context.Context, param repo.CreateScenicAreaMap) (*ent.ScenicAreaMap, error) {
	exists, err := uc.repo.ExistScenicAreaMap(ctx, param.ScenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.ExistScenicAreaMap error: %w", err)

	} else if exists {
		return nil, fmt.Errorf("scenic area map is exists")
	}
	return uc.repo.CreateScenicAreaMap(ctx, param)
}

func (uc *AdminBiz) UpdateScenicAreaMap(ctx context.Context, param repo.UpdateScenicAreaMap) error {
	exists, err := uc.repo.ExistScenicAreaMap(ctx, param.ScenicAreaID)
	if err != nil {
		return fmt.Errorf("repo.ExistScenicAreaMap error: %w", err)

	} else if !exists {
		return fmt.Errorf("scenic area map is not exists")
	}
	return uc.repo.UpdateScenicAreaMap(ctx, param)
}

func (uc *AdminBiz) DeleteScenicAreaMap(ctx context.Context, scenicAreaID int) error {
	return uc.repo.DeleteScenicAreaMap(ctx, scenicAreaID)
}

type ScenicAreaMap struct {
	ID             int
	Name           string
	ScenicAreaID   int
	ScenicAreaName string
	BaseMapFileID  int
	BaseMapFileUrl string

	RoutingMapFileID  int
	RoutingMapFileUrl string

	SimMapFileID  int
	SimMapFileUrl string

	FenceMapFileID  int
	FenceMapFileUrl string

	CaruiMapFileID  int
	CaruiMapFileUrl string

	CaruiNeCoord string
	CaruiSwCoord string

	CreateTime time.Time
	UpdateTime time.Time
}

func (uc *AdminBiz) ListScenicAreaMap(ctx context.Context, param *repo.ListScenicAreaMap) (int, []*ScenicAreaMap, error) {
	total, maps, err := uc.repo.ListScenicAreaMap(ctx, param)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.ListScenicAreaMap error: %w", err)
	}

	var list []*ScenicAreaMap
	if len(maps) > 0 {
		fileCli, err := uc.grpcc.FileStorageClient(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("grpcc.FileStorageClient error: %w", err)
		}
		for _, val := range maps {
			scenicAreaMap := ScenicAreaMap{
				ID:               val.ID,
				Name:             val.Name,
				ScenicAreaID:     val.ScenicAreaID,
				BaseMapFileID:    val.BaseMapFileID,
				RoutingMapFileID: val.RoutingMapFileID,
				SimMapFileID:     val.SimMapFileID,
				FenceMapFileID:   val.FenceMapFileID,
				CaruiMapFileID:   val.CaruiMapFileID,
				CaruiNeCoord:     val.CaruiNeCoord,
				CaruiSwCoord:     val.CaruiSwCoord,
				CreateTime:       val.CreateTime,
				UpdateTime:       val.UpdateTime,
			}

			var fileIDs []int
			fileIDs = append(fileIDs, val.BaseMapFileID, val.RoutingMapFileID, val.SimMapFileID, val.FenceMapFileID, val.CaruiMapFileID)

			if len(fileIDs) > 0 {
				reply, err := fileCli.GetFiles(ctx, &fileV1.GetFilesRequest{
					FileIds: util.IntTSlice[int32](fileIDs),
				})
				if err != nil {
					return 0, nil, fmt.Errorf("repo.FindFileListByIDs error: %w", err)
				}

				for _, file := range reply.Files {
					switch int(file.Id) {
					case val.BaseMapFileID:
						scenicAreaMap.BaseMapFileUrl = file.DownloadUrl
					case val.RoutingMapFileID:
						scenicAreaMap.RoutingMapFileUrl = file.DownloadUrl
					case val.SimMapFileID:
						scenicAreaMap.SimMapFileUrl = file.DownloadUrl
					case val.FenceMapFileID:
						scenicAreaMap.FenceMapFileUrl = file.DownloadUrl
					case val.CaruiMapFileID:
						scenicAreaMap.CaruiMapFileUrl = file.DownloadUrl
					}
				}
			}

			if val.ScenicAreaID > 0 {
				scenicArea, err := uc.repo.GetScenicArea(ctx, val.ScenicAreaID)
				if err != nil {
					return 0, nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
				}
				scenicAreaMap.ScenicAreaName = scenicArea.Name
			}

			list = append(list, &scenicAreaMap)
		}

	}

	return total, list, nil
}

func (uc *AdminBiz) GetScenicAreaMapBaseMapFilePath(ctx context.Context, scenicAreaID int) (string, error) {
	scenicAreamap, err := uc.repo.GetScenicAreaMap(ctx, scenicAreaID)
	if err != nil {
		return "", fmt.Errorf("repo.GetScenicAreaMap error: %w", err)
	}

	if scenicAreamap.BaseMapFileID <= 0 {
		return "", fmt.Errorf("base map not found")
	}

	file, err := uc.repo.GetFile(ctx, scenicAreamap.BaseMapFileID)
	if err != nil {
		return "", fmt.Errorf("repo.FindFileListByIDs error: %w", err)
	}

	return filepath.Join(uc.appConf.FileStorage.PubLfs.StoragePath, file.FilePath), nil
}

// GetUserList 获取用户列表
func (uc *AdminBiz) GetUserList(ctx context.Context, param *repo.GetUserList) (int, []*ent.User, error) {
	return uc.repo.GetUserList(ctx, param)
}

// SetUserCls 设置用户分类
func (uc *AdminBiz) SetUserCls(ctx context.Context, scenicAreaId int, userId int, userType fieldtype.UserCls) error {
	return uc.repo.SetUserCls(ctx, scenicAreaId, userId, userType)
}

// FindOrderList 获取订单列表
func (s *AdminBiz) FindOrderList(ctx context.Context, req *repo.FindOrderList) (int, []*ent.Order, error) {
	return s.repo.FindOrderList(ctx, req)
}

func (s *AdminBiz) FindSystemConfigs(ctx context.Context, req *repo.FindSystemConfigs) ([]*ent.SystemConfig, error) {
	return s.repo.FindSystemConfigs(ctx, req)
}

func (s *AdminBiz) UpdateSystemConfigs(ctx context.Context, req *repo.UpdateSystemConfigs) error {
	return s.repo.UpdateSystemConfigs(ctx, req)
}

func (s *AdminBiz) UpdateCarNextMapVersion(ctx context.Context, carID int, mapvervsion string) error {
	return s.repo.UpdateCarNextMapVersion(ctx, carID, mapvervsion)
}

type CarMonitor struct {
	ent.Car
	ModelName      string
	ScenicAreaName string
}

func (s *AdminBiz) FindCarMonitorList(ctx context.Context, req *repo.FindCarMonitorList) (int, []*CarMonitor, error) {
	total, cars, err := s.repo.FindCarMonitorList(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.FindCarMonitorList error: %w", err)
	}

	var list []*CarMonitor
	for _, val := range cars {
		modelName := ""
		model, err := val.QueryCarsModels().Only(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("querycarmodel error: %w", err)
		} else if model != nil {
			modelName = model.ModelName
		}

		scenicAreaName := ""
		scenicArea, err := val.QueryBackgroundScenicArea().Only(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("query scenic area error: %w", err)
		} else if model != nil {
			scenicAreaName = scenicArea.Name
		}

		list = append(list, &CarMonitor{
			Car:            *val,
			ModelName:      modelName,
			ScenicAreaName: scenicAreaName,
		})
	}

	return total, list, nil
}

type Feedback struct {
	ID             int
	Nickname       string
	Phone          string
	ScenicAreaID   int
	ScenicAreaName string
	Content        string
	CreateTime     time.Time
}

type GetFeedbackList struct {
	Nickname      string
	ScenicAreaIDs []int
	StartTime     time.Time
	EntTime       time.Time
	Offset        int
	Limit         int
}

func (s *AdminBiz) GetFeedbackList(ctx context.Context, req *GetFeedbackList) (int, []*Feedback, error) {
	var userIDs []int
	if req.Nickname != "" {
		var err error
		userIDs, err = s.repo.GetUserIDs(ctx, req.Nickname)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetUserIDs error: %w", err)
		}
		if len(userIDs) == 0 {
			return 0, nil, nil
		}
	}
	total, feedbacks, err := s.repo.GetFeedbackList(ctx, &repo.GetFeedbackList{
		UserIDs:       userIDs,
		ScenicAreaIDs: req.ScenicAreaIDs,
		StartTime:     req.StartTime,
		EntTime:       req.EntTime,
		Offset:        req.Offset,
		Limit:         req.Limit,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetFeedbackList error: %w", err)
	}

	scenicAreas := make(map[int]*ent.ScenicArea)

	var list []*Feedback
	for _, val := range feedbacks {
		user, err := s.repo.GetUser(ctx, val.UserID)
		if err != nil {
			return 0, nil, fmt.Errorf("repo.GetUser error: %w", err)
		}
		if _, ok := scenicAreas[val.ScenicAreaID]; !ok {
			scenicArea, err := s.repo.GetScenicArea(ctx, val.ScenicAreaID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
			}
			scenicAreas[scenicArea.ID] = scenicArea
		}

		list = append(list, &Feedback{
			ID:             val.ID,
			Nickname:       user.Nickname,
			Phone:          user.Phone,
			ScenicAreaID:   scenicAreas[val.ScenicAreaID].ID,
			ScenicAreaName: scenicAreas[val.ScenicAreaID].Name,
			Content:        val.Content,
			CreateTime:     val.CreateTime,
		})
	}

	return total, list, nil
}

func (uc *AdminBiz) GetScenicAreaCarModelIDs(ctx context.Context, scenicAreaID int) ([]int, error) {
	return uc.repo.GetScenicAreaCarModelIDs(ctx, scenicAreaID)
}

func (uc *AdminBiz) GetScenicAreaCarIDs(ctx context.Context, scenicAreaID int, modelID int) ([]int, error) {
	return uc.repo.GetScenicAreaCarIDs(ctx, scenicAreaID, modelID)
}

func (s *AdminBiz) GetDailyStats(ctx context.Context, scenicAreaID int) ([]*ent.StatsDailyScenicArea, error) {
	return s.repo.GetScenicAreaDailyStats1(ctx, scenicAreaID)
}
func (s *AdminBiz) GetAllScenicAreaIDs(ctx context.Context) ([]int, error) {
	return s.repo.GetAllScenicAreaIDs(ctx)
}

func (s *AdminBiz) GetFirstOrder(ctx context.Context) (*ent.Order, error) {
	return s.repo.GetFirstOrder(ctx)
}

func (s *AdminBiz) GetFinishOrderStats(ctx context.Context, stime, etime time.Time) ([]*repo.OrderStats, error) {
	return s.repo.GetFinishOrderStats(ctx, stime, etime)
}

func (s *AdminBiz) GetCreateOrderCount(ctx context.Context, stime, etime time.Time) ([]*repo.OrderCount, error) {
	return s.repo.GetCreateOrderCount(ctx, stime, etime)
}

func (s *AdminBiz) GetAllCars(ctx context.Context) ([]*ent.Car, error) {
	return s.repo.GetAllCars(ctx)
}

func (s *AdminBiz) GetModel(ctx context.Context, modelID int) (*ent.CarsModels, error) {
	return s.repo.GetModelByID(ctx, modelID)
}

func (b *AdminBiz) CreateAppUser(ctx context.Context, scenicAreaID int, username string, password string) (*ent.User, error) {
	passwd, err := pwdhashing.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password error: %w", err)
	}

	user, err := b.repo.CreateAppUser(ctx, &ent.User{
		ScenicAreaID: scenicAreaID,
		Username:     &username,
		Password:     passwd,
		Origin:       int(fieldtype.UserOrigin_App),
		OpenID:       username,
		Nickname:     fmt.Sprintf("用户%s", time.Now().Format("20060102150405")),
		AvatarURL:    strings.TrimSuffix(b.appConf.FileStorage.PubLfs.StaticResourceUrl, "/") + "headimg/default_avatar.png",
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateAppUser error: %w", err)
	}
	return user, nil
}

// UpdateAppUserPassword 更新账号密码
func (uc *AdminBiz) UpdateAppUserPassword(ctx context.Context, g *repo.UpdateAppUserPassword) (int, error) {
	passwd, err := pwdhashing.HashPassword(g.Password)
	if err != nil {
		return 0, fmt.Errorf("hash password error: %w", err)
	}
	g.Password = passwd

	return uc.repo.UpdateAppUserPassword(ctx, g)
}

func (uc *AdminBiz) GetAppVersionList(ctx context.Context, req *repo.GetAppVersionListReq) (int, []*ent.AppVersion, error) {
	return uc.repo.GetAppVersionList(ctx, req)
}

type AddAppVersionReq struct {
	Platform       fieldtype.Platform
	AppName        fieldtype.AppName
	Version        string
	Content        string
	IsForceUpgrade bool
	FileId         int
}

func (uc *AdminBiz) AddAppVersion(ctx context.Context, req *AddAppVersionReq) (*ent.AppVersion, error) {

	lastVersion, err := uc.repo.LastestAppVersion(ctx, &repo.LastestAppVersionReq{
		Platform: string(req.Platform),
		AppName:  string(req.AppName),
	})
	if err != nil {
		if !ent.IsNotFound(err) {
			return nil, fmt.Errorf("repo.LastestAppVersion error: %w", err)
		}
	}

	if lastVersion != nil {
		lv, err := version.NewVersion(lastVersion.Version)
		if err != nil {
			return nil, fmt.Errorf("version.NewVersion error: %w", err)
		}

		cv, err := version.NewVersion(req.Version)
		if err != nil {
			return nil, fmt.Errorf("version.NewVersion error: %w", err)
		}

		if cv.LessThanOrEqual(lv) {
			return nil, fmt.Errorf("version must greater than %s", lastVersion.Version)
		}
	}

	return uc.repo.AddAppVersion(ctx, &ent.AppVersion{
		Platform:       string(req.Platform),
		AppName:        string(req.AppName),
		Version:        req.Version,
		Content:        req.Content,
		IsForceUpgrade: req.IsForceUpgrade,
		FileID:         req.FileId,
	})
}

func (uc *AdminBiz) PublishAppVersion(ctx context.Context, id int, publishTime time.Time) (*ent.AppVersion, error) {
	return uc.repo.PublishAppVersion(ctx, id, publishTime)
}

func (uc *AdminBiz) TerminateAppVersion(ctx context.Context, id int) (*ent.AppVersion, error) {
	return uc.repo.TerminateAppVersion(ctx, id)
}

func (uc *AdminBiz) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return uc.repo.GetCar(ctx, id)
}

func (uc *AdminBiz) GetStatsDaily(ctx context.Context, scenicAreaId int) ([]*ent.StatsDaily, error) {
	return uc.repo.GetStatsDaily(ctx, scenicAreaId)
}

func (uc *AdminBiz) GetScenicAreaDailyStats2(ctx context.Context, scenicAreaId int, year int, month int, day int) (*ent.StatsDailyScenicArea, error) {
	return uc.repo.GetScenicAreaStatsDaily(ctx, scenicAreaId, year, month, day)
}

func (biz *AdminBiz) GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return biz.repo.GetScenicAreaCreatedOrders(ctx, scenicAreaID, startTime, endTime)
}

func (biz *AdminBiz) GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return biz.repo.GetScenicAreaClosedOrders(ctx, scenicAreaID, startTime, endTime)
}

func (biz *AdminBiz) AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error) {
	return biz.repo.AddScenicAreaDailyStats(ctx, dailyStats)
}

func (biz *AdminBiz) AddCarLogUploadQueue(ctx context.Context, carId int, deviceId string, uuid int64, downloadUrl string) (*ent.CarLogUpload, error) {
	return biz.repo.AddCarLogUploadQueue(ctx, carId, deviceId, uuid, downloadUrl)
}

func (s *AdminBiz) GetOrderRefundList(ctx context.Context, req *repo.GetOrderRefundListReq) (int, []*ent.OrderRefund, error) {
	return s.repo.GetOrderRefundList(ctx, req)
}

func (uc *AdminBiz) GetOperationUser(ctx context.Context, id int) (*ent.OperationUser, error) {
	return uc.repo.GetOperationUser(ctx, id)
}

func (uc *AdminBiz) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return uc.repo.GetCarByDeviceID(ctx, deviceId)
}

func (uc *AdminBiz) Test(ctx context.Context) error {
	refunds, err := uc.repo.GetOrderRefunds(ctx)
	if err != nil {
		return fmt.Errorf("repo.GetOrderRefunds error: %w", err)
	}

	for _, refund := range refunds {
		order, err := uc.repo.GetOrder(ctx, refund.OrderID)
		if err != nil {
			return fmt.Errorf("repo.GetOrder error: %w", err)
		}

		var ftime time.Time
		if refund.FinishTime == nil {
			ftime = refund.UpdateTime
		}

		err = uc.repo.UpdateOrderRefunds(ctx, refund.ID, order.ScenicAreaID, order.OrderNo, ftime)
		if err != nil {
			return fmt.Errorf("repo.UpdateOrderRefunds error: %w", err)
		}
	}
	return nil
}

func (uc *AdminBiz) GetPoiExtendYokees(ctx context.Context, extendYokeeIds []int) ([]*ent.PoiExtendYokee, error) {
	return uc.repo.GetPoiExtendYokees(ctx, extendYokeeIds)
}

func (uc *AdminBiz) GetPoisByIds(ctx context.Context, poiIds []int) ([]*ent.Poi, error) {
	return uc.repo.GetPoisByIds(ctx, poiIds)
}

func (uc *AdminBiz) GetRouteList(ctx context.Context, req *repo.GetRouteList) (int, []*ent.Route, error) {
	return uc.repo.GetRouteList(ctx, req)
}

func (uc *AdminBiz) CreateRoute(ctx context.Context, req *repo.CreateRoute) (*ent.Route, error) {
	if len(req.PoiIds) == 0 {
		return nil, fmt.Errorf("poi ids cannot be empty")
	}
	routingPath, err := uc.getRoutePath(ctx, req.ScenicAreaId, req.PoiIds)
	if err != nil {
		return nil, fmt.Errorf("getRoutePath error: %w", err)
	}

	return uc.repo.CreateRoute(ctx, &ent.Route{
		ScenicAreaID: req.ScenicAreaId,
		Type:         req.Type,
		Name:         req.Name,
		PoiIds:       req.PoiIds,
		RoutingPath:  routingPath,
		Remark:       req.Remark,
	})
}

func (uc *AdminBiz) GetRoute(ctx context.Context, id int) (*ent.Route, error) {
	return uc.repo.GetRoute(ctx, id)
}

func (uc *AdminBiz) UpdateRoute(ctx context.Context, req *repo.UpdateRoute) (*ent.Route, error) {
	return uc.repo.UpdateRoute(ctx, req)
}

func (uc *AdminBiz) DeleteRoute(ctx context.Context, id int) error {
	return uc.repo.DeleteRoute(ctx, id)
}

func (uc *AdminBiz) GetCouponList(ctx context.Context, req *repo.GetCouponList) (int, []*ent.Coupon, error) {
	return uc.repo.GetCouponList(ctx, req)
}

func (uc *AdminBiz) CreateCoupon(ctx context.Context, req *repo.CreateCoupon) (*ent.Coupon, error) {
	coupon := &ent.Coupon{
		Name:           req.Name,
		CouponNo:       util.GenIdNo(typec.IDNo_Coupon),
		UserID:         req.UserId,
		LimitAmount:    req.LimitAmount,
		CouponAmount:   req.CouponAmount,
		State:          fieldstate.CouponState_Pending,
		ValidStartTime: req.ValidStartTime,
		ValidEndTime:   req.ValidEndTime,
	}
	if req.ScenicAreaId > 0 {
		coupon.ScenicAreaID = &req.ScenicAreaId
	}
	return uc.repo.CreateCoupon(ctx, coupon)
}

func (uc *AdminBiz) ReviewOrderAppeal(ctx context.Context, req *repo.ReviewOrderAppeal) error {
	_, err := uc.grpcc.CarOrderGrpc().ReviewOrderAppeal(ctx, &carorderV1.ReviewOrderAppealRequest{
		AppealId:     int32(req.AppealId),
		ReviewResult: req.ReviewResult,
		ReviewRemark: req.ReviewComment,
	})
	if err != nil {
		return fmt.Errorf("grpc.ReviewOrderAppeal error: %w", err)
	}
	return nil
}

func (uc *AdminBiz) GetOrderAppealList(ctx context.Context, req *repo.GetOrderAppealList) (int, []*ent.OrderAppeal, error) {
	return uc.repo.GetOrderAppealList(ctx, req)
}

func (uc *AdminBiz) GetCarFlightList(ctx context.Context, req *repo.GetCarFlightList) (int, []*ent.CarsFlight, error) {
	return uc.repo.GetCarFlightList(ctx, req)
}

func (b *AdminBiz) getRoutePath(ctx context.Context, scenicAreaId int, poiIds []int) (*types.RoutingPath, error) {

	cars, err := b.repo.GetScenicAreaBusCars(ctx, scenicAreaId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreaBusCars error: %w", err)
	}
	if len(cars) == 0 {
		return nil, fmt.Errorf("no bus cars found for scenic area %d", scenicAreaId)
	}

	carExtendYokee, err := b.repo.GetCarExtendYokee(ctx, *cars[0].ExtendYokeeID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
	}

	poiExtendYokees, err := b.repo.GetPoiExtendYokees(ctx, poiIds)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPoiExtendYokees error: %w", err)
	}

	if len(poiExtendYokees) == 0 {
		return nil, fmt.Errorf("not found poi extend yokees")
	}

	stopToStopMaps := make(map[int]int)
	for _, pey := range poiExtendYokees {
		stopToStopMaps[pey.PoiID] = pey.YokeeStopID
	}

	var yokeeStopIds []int
	for _, poi := range poiIds {
		yokeeStopId, exists := stopToStopMaps[poi]
		if !exists {
			return nil, fmt.Errorf("not found stop yokee stop id")
		}
		yokeeStopIds = append(yokeeStopIds, yokeeStopId)
	}

	pn, err := b.zelos.PreviewNavigation(ctx, &zelos.PreviewNavigationRequest{
		VehicleName: carExtendYokee.YokeeVehicleName,
		FromStopId:  yokeeStopIds[0],
		ToStopIds:   yokeeStopIds,
	})
	if err != nil {
		return nil, fmt.Errorf("zelos.PreviewNavigation error: %v", err.Error())
	}

	rp := &types.RoutingPath{
		Length: float64(pn.TotalLength),
	}
	for _, path := range pn.Paths {
		var points []types.Coord
		for _, point := range path.Points {
			points = append(points, types.Coord{
				Lat: point.Lat,
				Lon: point.Lon,
			})
		}
		rp.Segements = append(rp.Segements, types.Segement{
			Points: points,
			Length: path.Length,
		})
	}

	return rp, nil
}
