package service

import (
	"grmicro/app/portal/webadmin/internal/biz"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"

	confV1 "grmicro/pkg/pb/config/v1"

	"context"
	"crypto/md5"
	"fmt"
	"grmicro/app/portal/webadmin/internal/repo"
	"math"
	"regexp"

	"grmicro/pkg/libs/grpcc"
	myjwt "grmicro/pkg/libs/jwt"
	"grmicro/pkg/libs/metadatac"
	"grmicro/pkg/libs/wxapp"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/im7mortal/UTM"
	"github.com/qichengzx/coordtransform"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	orderV1 "grmicro/pkg/pb/micro/carorder/v1"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"
	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"

	parkmapV1 "grmicro/pkg/pb/micro/parkmap/v1"

	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AdminService struct {
	appConf *confV1.App

	biz *biz.AdminBiz

	log *log.Helper

	grpcc grpcc.IClient
}

type AdminInfo struct {
	ID             int    `json:"i,omitempty"`
	Name           string `json:"n,omitempty"`
	Account        string `json:"a,omitempty"`
	ScenicAreaID   int    `json:"si,omitempty"`
	ScenicAreaName string `json:"sn,omitempty"` // 缓存账号所属景区，这样写日志时就不用每次查询
}

// 创建一个 NewAccountService 服务
func NewAdminService(app *confV1.App, svr *confV1.Server, grpcc grpcc.IClient, biz *biz.AdminBiz, logger log.Logger) *AdminService {

	admSvc := &AdminService{
		appConf: app,
		biz:     biz,
		grpcc:   grpcc,
		log:     log.NewHelper(logger),
	}

	go admSvc.initSystemAccess()

	return admSvc
}

func (s *AdminService) systemAccess() []*ent.Access {
	return []*ent.Access{
		{ID: 1, Pid: 0, Code: "Home", Name: "主页", URL: "", Sort: 0},

		{ID: 2, Pid: 1, Code: "Dashboard", Name: "仪表盘", URL: "", Sort: 0},
		{ID: 1001, Pid: 2, Code: "ScenicAreaDataOverview24", Name: "景区数据总览", URL: "", Sort: 0},
		{ID: 1002, Pid: 2, Code: "ScenicAreaDataStatistics24", Name: "景区数据统计", URL: "", Sort: 0},
		{ID: 1003, Pid: 2, Code: "ScenicAreaSalesTrends24", Name: "景区销售额趋势", URL: "", Sort: 0},
		{ID: 1004, Pid: 2, Code: "ScenicAreaSalesTops24", Name: "景区销售额排行", URL: "", Sort: 0},
		{ID: 1005, Pid: 2, Code: "ScenicAreaStatisticsList24", Name: "景区统计列表", URL: "", Sort: 0},
		{ID: 1006, Pid: 2, Code: "ScenicAreaAvgOrderAmount24", Name: "景区笔单价趋势", URL: "", Sort: 0},
		{ID: 1007, Pid: 2, Code: "ScenicAreaOrderFinishStatistics24", Name: "景区订单完成情况", URL: "", Sort: 0},
		{ID: 1008, Pid: 2, Code: "ScenicAreaDayOrderStatisticsList24", Name: "景区日订单列表", URL: "", Sort: 0},
		{ID: 1009, Pid: 2, Code: "ScenicAreaPeakOrderCountStatistics24", Name: "景区峰值订单数量", URL: "", Sort: 0},
		{ID: 1010, Pid: 2, Code: "ScenicAreaPeakOrderAmountStatistics24", Name: "景区峰值订单金额", URL: "", Sort: 0},
		{ID: 1011, Pid: 2, Code: "CarOrderAmountStatistics24", Name: "景区车辆订单金额", URL: "", Sort: 0},
		{ID: 1012, Pid: 2, Code: "CarSalesTops24", Name: "景区车辆销售额排行", URL: "", Sort: 0},
		{ID: 1013, Pid: 2, Code: "CarStatisticsList24", Name: "景区单车数据列表", URL: "", Sort: 0},
		{ID: 1014, Pid: 2, Code: "CarInfo24", Name: "车辆信息", URL: "", Sort: 0},
		{ID: 1015, Pid: 2, Code: "CarDataStatistics24", Name: "车辆数据统计", URL: "", Sort: 0},
		{ID: 1016, Pid: 2, Code: "CarSalesTrends24", Name: "车辆销售额趋势", URL: "", Sort: 0},
		{ID: 1017, Pid: 2, Code: "CarAvgOrderAmount24", Name: "车辆笔单价趋势", URL: "", Sort: 0},
		{ID: 1018, Pid: 2, Code: "CarOrderFinishStatistics24", Name: "车辆订单完成情况", URL: "", Sort: 0},
		{ID: 1019, Pid: 2, Code: "CarDayOrderStatisticsList24", Name: "车辆日订单列表", URL: "", Sort: 0},
		{ID: 1020, Pid: 2, Code: "CarOrderList24", Name: "车辆订单列表", URL: "", Sort: 0},
		{ID: 1021, Pid: 2, Code: "CarPeakOrderCountStatistics24", Name: "车辆峰值订单数量", URL: "", Sort: 0},
		{ID: 1022, Pid: 2, Code: "CarPeakOrderAmountStatistics24", Name: "车辆峰值订单金额", URL: "", Sort: 0},
		{ID: 1023, Pid: 2, Code: "CarAlarmList24", Name: "车辆告警列表", URL: "", Sort: 0},

		{ID: 10, Pid: 0, Code: "ScenicAreaMgr", Name: "景区管理", URL: "", Sort: 0},

		{ID: 20, Pid: 10, Code: "ListScenicArea", Name: "景区列表", URL: "", Sort: 0},
		{ID: 21, Pid: 20, Code: "CreateScenicArea", Name: "创建景区", URL: "", Sort: 0},
		{ID: 22, Pid: 20, Code: "UpdateScenicArea", Name: "更新景区", URL: "", Sort: 0},
		{ID: 23, Pid: 20, Code: "GetScenicArea", Name: "景区详情", URL: "", Sort: 0},
		{ID: 24, Pid: 20, Code: "DeleteScenicArea", Name: "删除景区", URL: "", Sort: 0},

		{ID: 30, Pid: 10, Code: "ListScenicAreaMap", Name: "景区地图", URL: "", Sort: 0},
		{ID: 31, Pid: 30, Code: "CreateScenicAreaMap", Name: "创建地图", URL: "", Sort: 0},
		{ID: 32, Pid: 30, Code: "UpdateScenicAreaMap", Name: "更新地图", URL: "", Sort: 0},
		{ID: 33, Pid: 30, Code: "DeleteScenicAreaMap", Name: "删除地图", URL: "", Sort: 0},

		{ID: 40, Pid: 10, Code: "ListPoi", Name: "POI列表", URL: "", Sort: 0},
		{ID: 41, Pid: 40, Code: "CreatePoi", Name: "创建POI", URL: "", Sort: 0},
		{ID: 42, Pid: 40, Code: "DeletePoi", Name: "删除POI", URL: "", Sort: 0},
		{ID: 43, Pid: 40, Code: "UpdatePoi", Name: "更新POI", URL: "", Sort: 0},

		{ID: 50, Pid: 10, Code: "ListUser", Name: "景区用户", URL: "", Sort: 0},

		{ID: 100, Pid: 0, Code: "CarMgr", Name: "车辆管理", URL: "", Sort: 0},

		{ID: 110, Pid: 100, Code: "ListCarsModels", Name: "车辆型号", URL: "", Sort: 0},
		{ID: 111, Pid: 110, Code: "CreateCarsModels", Name: "创建型号", URL: "", Sort: 0},
		{ID: 112, Pid: 110, Code: "UpdateCarsModels", Name: "更新型号", URL: "", Sort: 0},
		{ID: 113, Pid: 110, Code: "GetCarsModelsInfo", Name: "型号信息", URL: "", Sort: 0},
		{ID: 114, Pid: 110, Code: "DeleteCarsModels", Name: "删除型号", URL: "", Sort: 0},

		{ID: 120, Pid: 100, Code: "GetCarsModelsGroupsList", Name: "分组列表", URL: "", Sort: 0},
		{ID: 121, Pid: 120, Code: "CreateCarsModelsGroups", Name: "创建分组", URL: "", Sort: 0},
		{ID: 122, Pid: 120, Code: "UpdateCarsModelsGroups", Name: "更新分组", URL: "", Sort: 0},
		{ID: 123, Pid: 120, Code: "DeleteCarsModelsGroups", Name: "删除分组", URL: "", Sort: 0},
		{ID: 124, Pid: 120, Code: "GetCarsModelsGroupsInfo", Name: "获取分组", URL: "", Sort: 0},

		{ID: 130, Pid: 100, Code: "GetCarsModelsParamsList", Name: "参数列表", URL: "", Sort: 0},
		{ID: 131, Pid: 130, Code: "CreateCarsModelsParams", Name: "创建参数", URL: "", Sort: 0},
		{ID: 132, Pid: 130, Code: "UpdateCarsModelsParams", Name: "更新参数", URL: "", Sort: 0},
		{ID: 133, Pid: 130, Code: "GetCarsModelsParamsInfo", Name: "参数信息", URL: "", Sort: 0},
		{ID: 134, Pid: 130, Code: "DeleteCarsModelsParams", Name: "删除参数", URL: "", Sort: 0},

		{ID: 140, Pid: 100, Code: "ListCars", Name: "车辆列表", URL: "", Sort: 0},
		{ID: 141, Pid: 140, Code: "CreateCars", Name: "创建车辆", URL: "", Sort: 0},
		{ID: 142, Pid: 140, Code: "UpdateCars", Name: "更新车辆", URL: "", Sort: 0},
		{ID: 143, Pid: 140, Code: "GetCar", Name: "获取车辆", URL: "", Sort: 0},
		{ID: 144, Pid: 140, Code: "DeleteCars", Name: "删除车辆", URL: "", Sort: 0},
		{ID: 145, Pid: 140, Code: "ActivationCode", Name: "激活码", URL: "", Sort: 0},

		{ID: 150, Pid: 100, Code: "GetBillingStrategyList", Name: "计费策略列表", URL: "", Sort: 0},
		{ID: 151, Pid: 150, Code: "CreateBillingStrategy", Name: "创建计费策略", URL: "", Sort: 0},
		{ID: 152, Pid: 150, Code: "UpdateBillingStrategy", Name: "更新计费策略", URL: "", Sort: 0},
		{ID: 153, Pid: 150, Code: "DeleteBillingStrategy", Name: "删除计费策略", URL: "", Sort: 0},

		{ID: 160, Pid: 100, Code: "ListCarMonitor", Name: "车辆监控", URL: "", Sort: 0},
		{ID: 170, Pid: 100, Code: "ListCarOperateLog", Name: "车辆日志", URL: "", Sort: 0},

		{ID: 200, Pid: 0, Code: "FinanceMgr", Name: "财务管理", URL: "", Sort: 0},

		{ID: 210, Pid: 200, Code: "ListOrder", Name: "订单列表", URL: "", Sort: 0},
		{ID: 211, Pid: 210, Code: "CancelOrder", Name: "取消订单", URL: "", Sort: 0},
		{ID: 212, Pid: 210, Code: "CancelOrderEmergency", Name: "取消紧急呼救", URL: "", Sort: 0},
		{ID: 213, Pid: 210, Code: "FinishOrder", Name: "结束订单", URL: "", Sort: 0},

		{ID: 217, Pid: 200, Code: "GetOrderRefundList", Name: "订单退款列表", URL: "", Sort: 0},

		{ID: 220, Pid: 200, Code: "GetPayTxBillList", Name: "流水明细", URL: "", Sort: 0},

		{ID: 230, Pid: 200, Code: "GetProfitTxBillList", Name: "分润账单", URL: "", Sort: 0},

		{ID: 240, Pid: 200, Code: "GetProfitReceiverList", Name: "分润方管理", URL: "", Sort: 0},
		{ID: 241, Pid: 240, Code: "CreateProfitReceiver", Name: "创建分润方", URL: "", Sort: 0},
		{ID: 242, Pid: 240, Code: "UpdateProfitReceiver", Name: "更新分润方", URL: "", Sort: 0},
		{ID: 243, Pid: 240, Code: "DeleteProfitReceiver", Name: "删除分润方", URL: "", Sort: 0},

		{ID: 300, Pid: 0, Code: "AccountMgr", Name: "账号管理", URL: "", Sort: 0},

		{ID: 310, Pid: 300, Code: "ListAccount", Name: "账号列表", URL: "", Sort: 0},
		{ID: 311, Pid: 310, Code: "CreateAccount", Name: "创建账号", URL: "", Sort: 0},
		{ID: 312, Pid: 310, Code: "UpdateAccount", Name: "更新账号", URL: "", Sort: 0},
		{ID: 313, Pid: 310, Code: "GetAccount", Name: "获取账号", URL: "", Sort: 0},
		{ID: 314, Pid: 310, Code: "DeleteAccount", Name: "删除账号", URL: "", Sort: 0},
		{ID: 315, Pid: 310, Code: "UpdateAccountPassword", Name: "更新密码", URL: "", Sort: 0},

		{ID: 320, Pid: 300, Code: "ListRole", Name: "角色列表", URL: "", Sort: 0},
		{ID: 321, Pid: 320, Code: "CreateRole", Name: "创建角色", URL: "", Sort: 0},
		{ID: 322, Pid: 320, Code: "UpdateRole", Name: "更新角色", URL: "", Sort: 0},
		{ID: 323, Pid: 320, Code: "GetRole", Name: "获取角色", URL: "", Sort: 0},
		{ID: 324, Pid: 320, Code: "DeleteRole", Name: "删除角色", URL: "", Sort: 0},
		{ID: 325, Pid: 320, Code: "UpdateRoleAccess", Name: "更新角色权限", URL: "", Sort: 0},

		{ID: 340, Pid: 300, Code: "ListOperationUser", Name: "运维用户列表", URL: "", Sort: 0},
		{ID: 341, Pid: 340, Code: "CreateOperationUser", Name: "创建运维账号", URL: "", Sort: 0},
		{ID: 342, Pid: 340, Code: "UpdateOperationUser", Name: "更新运维账号", URL: "", Sort: 0},
		{ID: 343, Pid: 340, Code: "GetOperationUser", Name: "获取运维用户", URL: "", Sort: 0},
		{ID: 344, Pid: 340, Code: "DeleteOperationUser", Name: "删除运维账号", URL: "", Sort: 0},
		{ID: 345, Pid: 340, Code: "UpdateOperationUserPassword", Name: "更新运维用户密码", URL: "", Sort: 0},

		{ID: 350, Pid: 300, Code: "GetAppUserList", Name: "App用户管理", URL: "", Sort: 0},
		{ID: 351, Pid: 350, Code: "AddAppUser", Name: "新增App用户", URL: "", Sort: 0},
		{ID: 352, Pid: 350, Code: "UpdateAppUserPassword", Name: "更新App用户密码", URL: "", Sort: 0},

		{ID: 400, Pid: 0, Code: "SystemMgr", Name: "系统管理", URL: "", Sort: 0},

		{ID: 410, Pid: 400, Code: "ListMapVersions", Name: "地图版本列表", URL: "", Sort: 0},
		{ID: 411, Pid: 410, Code: "CreateMapVersion", Name: "创建地图版本", URL: "", Sort: 0},
		{ID: 412, Pid: 410, Code: "SendMapVersion", Name: "发送地图版本", URL: "", Sort: 0},

		{ID: 420, Pid: 400, Code: "ListFeedback", Name: "意见反馈列表", URL: "", Sort: 0},

		{ID: 430, Pid: 400, Code: "GetSystemConfigs", Name: "系统配置列表", URL: "", Sort: 0},
		{ID: 431, Pid: 430, Code: "UpdateSystemConfigs", Name: "更新系统配置", URL: "", Sort: 0},

		{ID: 440, Pid: 400, Code: "GetSystemLogs", Name: "系统日志列表", URL: "", Sort: 0},

		{ID: 450, Pid: 400, Code: "GetConfigList", Name: "配置列表", URL: "", Sort: 0},
		{ID: 451, Pid: 450, Code: "AddFileConfig", Name: "创建文件配置", URL: "", Sort: 0},
		{ID: 452, Pid: 450, Code: "AddServerConfig", Name: "创建服务配置", URL: "", Sort: 0},
		{ID: 453, Pid: 450, Code: "SendConfigToCar", Name: "下发配置至车辆", URL: "", Sort: 0},
		{ID: 454, Pid: 450, Code: "DeleteConfig", Name: "删除配置", URL: "", Sort: 0},

		{ID: 460, Pid: 400, Code: "GetConfigPackList", Name: "配置包列表", URL: "", Sort: 0},
		{ID: 461, Pid: 460, Code: "AddConfigPack", Name: "新增配置包", URL: "", Sort: 0},
		{ID: 462, Pid: 460, Code: "SendConfigPackToCar", Name: "下发配置包至车辆", URL: "", Sort: 0},
		{ID: 463, Pid: 460, Code: "DeleteConfigPack", Name: "删除配置包", URL: "", Sort: 0},

		{ID: 470, Pid: 400, Code: "GetAppVersionList", Name: "App版本列表", URL: "", Sort: 0},
		{ID: 471, Pid: 470, Code: "AddAppVersion", Name: "添加App版本", URL: "", Sort: 0},
		{ID: 472, Pid: 470, Code: "PublishAppVersion", Name: "正式发布App版本", URL: "", Sort: 0},
		{ID: 473, Pid: 470, Code: "TerminateAppVersion", Name: "终止发布App版本", URL: "", Sort: 0},
	}
}

func (s *AdminService) initSystemAccess() {

	accessList := s.systemAccess()

	err := s.biz.CreateSystemAccess(context.Background(), accessList)
	if err != nil {
		s.log.Errorf("biz.CreateSystemAccess error: %w", err)
	}
}

func formatTime(ts time.Time, typeValue int) string {
	if ts.IsZero() {
		return ""
	}
	switch typeValue {
	case 0:
		return ts.Format("2006/01/02 15:04:05")
	case 1:
		return ts.Format("2006/01/02")
	case 2:
		return ts.Format("15:04:05")
	default:
		return ""
	}
}

// generateToken 生成JWT token
func (s *AdminService) generateToken(admin AdminInfo) (string, error) {
	return myjwt.Encode[AdminInfo](admin, []byte(s.appConf.Auth.ServiceKey), time.Now().Add(7*24*time.Hour))
}

// ValidateToken 解析JWT token
func (s *AdminService) ValidateToken(ctx context.Context, checkAccount bool) (*AdminInfo, error) {
	tr, _ := transport.FromServerContext(ctx)

	token := tr.RequestHeader().Get("Token")
	if token == "" {
		return nil, errc.NewError(errc.CodeTokenMissing)
	}

	admin, err := myjwt.Decode[AdminInfo](token, []byte(s.appConf.Auth.ServiceKey))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errc.NewError(errc.CodeTokenExpired, "token is expired")
		}
		return nil, fmt.Errorf("jwt.Decode error: %w", err)
	}

	if checkAccount {
		account, err := s.biz.GetAccount(ctx, admin.ID)
		if err != nil {
			return nil, fmt.Errorf("biz.FindAccount error: %w", err)

		} else if account.TokenHash != fmt.Sprintf("%x", md5.Sum([]byte(token))) {
			return nil, errc.NewError(errc.CodeTokenExpired, "token no match")
		}
	}

	return &admin, nil
}

// Login 登录
func (s *AdminService) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginReply, error) {

	if req.Account == "" || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "account or password is empty"))
	}

	admin, err := s.biz.Login(ctx, req.Account, req.Password)
	if err != nil {
		if errors.Is(err, biz.ErrNotFound) {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeUserNotFound))

		} else if errors.Is(err, biz.ErrPasswdWrong) {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeUserPasswdErr))
		}
		return nil, s.toSvcErrf(ctx, "biz.Login error: %w", err)
	}

	roleName := ""
	accessCodes := []string{}
	if admin.RoleID > 0 {
		role, err := s.biz.FindRole(ctx, admin.RoleID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindRole error: %w", err)

		} else if role != nil {
			roleName = role.Name
			accesslist, err := s.biz.FindAccessListByIds(ctx, role.AccessIds)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.FindAccessListByIds error: %w", err)
			}

			for _, access := range accesslist {
				accessCodes = append(accessCodes, access.Code)
			}
		}
	}

	scenicAreaID := 0
	scenicAreaName := ""
	if admin.ScenicAreaID != nil {
		scenicArea, err := s.biz.GetScenicArea(ctx, *admin.ScenicAreaID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindScenicArea error: %w", err)
		}

		scenicAreaID = scenicArea.ID
		scenicAreaName = scenicArea.Name
	}

	token, err := s.generateToken(AdminInfo{
		ID:             admin.ID,
		Account:        admin.Account,
		ScenicAreaID:   scenicAreaID,
		ScenicAreaName: scenicAreaName,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "generateToken error: %w", err)
	}

	err = s.biz.UpdateAccountTokenHash(ctx, admin.ID, fmt.Sprintf("%x", md5.Sum([]byte(token))))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateAccountTokenHash error: %w", err)
	}

	reply := &v1.LoginReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.LoginReply_Data{
			Id:             int32(admin.ID),
			Name:           admin.Name,
			Account:        admin.Account,
			RoleId:         int32(admin.RoleID),
			RoleName:       roleName,
			ScenicAreaId:   int32(scenicAreaID),
			ScenicAreaName: scenicAreaName,
			Token:          token,
			IsSuper:        admin.IsSuper,
			AccessCodes:    accessCodes,
		},
	}

	return reply, nil
}

// Logout 退出登录
func (s *AdminService) Logout(ctx context.Context, empty *emptypb.Empty) (*v1.LogoutReply, error) {

	adm, err := s.ValidateToken(ctx, true)
	if err != nil {
		return &v1.LogoutReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
		}, nil
	}

	err = s.biz.UpdateAccountTokenHash(ctx, adm.ID, "")
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateAccountTokenHash error: %w", err)
	}

	return &v1.LogoutReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListAccount 账号列表
func (s *AdminService) ListAccount(ctx context.Context, req *v1.ListAccountRequest) (*v1.ListAccountReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	total, accounts, err := s.biz.FindAccountList(ctx, &repo.FindAccountList{
		Name:          req.Name,
		Account:       req.Account,
		ScenicAreaIDs: scenicAreaIDs,
		RoleID:        int(req.RoleId),
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindAccountList error: %w", err)
	}

	var list []*v1.Account
	for _, val := range accounts {
		list = append(list, &v1.Account{
			Id:             int32(val.ID),
			Name:           val.Name,
			Account:        val.Account,
			RoleId:         int32(val.RoleID),
			RoleName:       val.RoleName,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			IsSuper:        val.IsSuper,
			CreateTime:     formatTime(val.CreateTime, 0),
			UpdateTime:     formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.ListAccountReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetAccount 获取账号
func (s *AdminService) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.GetAccountReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	r, err := s.biz.FindAccount(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindAccount error: %w", err)
	}

	return &v1.GetAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Account{
			Id:             int32(r.ID),
			Name:           r.Name,
			Account:        r.Account,
			RoleId:         int32(r.RoleID),
			RoleName:       r.RoleName,
			ScenicAreaId:   int32(r.ScenicAreaID),
			ScenicAreaName: r.ScenicAreaName,
			IsSuper:        r.IsSuper,
			UpdateTime:     formatTime(r.UpdateTime, 0),
			CreateTime:     formatTime(r.CreateTime, 0),
		},
	}, nil
}

// CreateAccount 创建账号
func (s *AdminService) CreateAccount(ctx context.Context, req *v1.CreateAccountRequest) (*v1.CreateAccountReply, error) {

	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.Name == "" || req.Account == "" || req.RoleId == 0 || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param error"))
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	isSuper := false
	if req.IsSuper {
		if adm.ID != 1 {
			return nil, s.toSvcErrf(ctx, "can't create super admin")
		}
		scenicAreaID = 0
		isSuper = true

	} else if scenicAreaID <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param ScenicAreaId must gt 0"))
	}

	account, err := s.biz.CreateAccount(ctx, &repo.CreateAccount{
		Name:         req.Name,
		Account:      req.Account,
		Password:     req.Password,
		RoleID:       int(req.RoleId),
		ScenicAreaID: scenicAreaID,
		IsSuper:      isSuper,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateAccount error: %w", err)
	}

	return &v1.CreateAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Account{
			Id:             int32(account.ID),
			Name:           account.Name,
			Account:        account.Account,
			RoleId:         int32(account.RoleID),
			RoleName:       account.RoleName,
			ScenicAreaId:   int32(account.ScenicAreaID),
			ScenicAreaName: account.ScenicAreaName,
			IsSuper:        account.IsSuper,
			CreateTime:     formatTime(account.CreateTime, 0),
			UpdateTime:     formatTime(account.UpdateTime, 0),
		},
	}, nil
}

// UpdateAccount 更新账号
func (s *AdminService) UpdateAccount(ctx context.Context, req *v1.UpdateAccountRequest) (*v1.UpdateAccountReply, error) {
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	account, err := s.biz.GetAccount(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetAccount error: %w", err)
	}

	// 只有id=1的超级管理员可以修改超级管理员
	if account.IsSuper && adm.ID != 1 {
		return nil, s.toSvcErrf(ctx, "can't modify super admin")
	}

	// 只有id=1的超级管理员才可以设置超级管理员
	isSupper := req.IsSuper
	if isSupper && adm.ID != 1 {
		return nil, s.toSvcErrf(ctx, "can't set super admin")
	}

	_, err = s.biz.UpdateAccount(ctx, &repo.UpdateAccount{
		ID:           int(req.Id),
		Name:         req.Name,
		ScenicAreaID: scenicAreaID,
		RoleID:       int(req.RoleId),
		IsSuper:      isSupper,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateAccount error: %w", err)
	}

	return &v1.UpdateAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateAccountPassword 更新账号密码
func (s *AdminService) UpdateAccountPassword(ctx context.Context, req *v1.UpdateAccountPasswordRequest) (*v1.UpdateAccountPasswordReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	if req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "password is empty"))
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	account, err := s.biz.GetAccount(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetAccount error: %w", err)
	}

	// 只有id=1的超级管理员或自己才可以修改
	if account.IsSuper && !(adm.ID == 1 || adm.ID == account.ID) {
		return nil, s.toSvcErrf(ctx, "can't modify super admin")
	}

	_, err = s.biz.UpdateAccountPassword(ctx, &repo.UpdateAccountPassword{
		ScenicAreaIDs: scenicAreaIDs,
		ID:            int(req.Id),
		Password:      req.Password,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateAccount error: %w", err)
	}

	return &v1.UpdateAccountPasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteAccount 删除账号
func (s *AdminService) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*v1.DeleteAccountReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))

	} else if req.Id == int32(adm.ID) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "can't delete self"))

	} else if req.Id == 1 { // id=1 是系统超级管理员，不能删除
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "super admin can't be deleted"))
	}

	account, err := s.biz.GetAccount(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetAccount error: %w", err)
	}

	// 只有id=1的超级管理员可以修改超级管理员
	if account.IsSuper && adm.ID != 1 {
		return nil, s.toSvcErrf(ctx, "can't delete super admin")
	}

	_, err = s.biz.DelAccount(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DelAccount error: %w", err)
	}

	return &v1.DeleteAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// 获取登陆账户资料
func (s *AdminService) GetAdmin(ctx context.Context, empty *emptypb.Empty) (*v1.GetAccountReply, error) {

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	admin, err := s.biz.FindAccount(ctx, adm.ID, nil)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindAccount error: %w", err)

	} else if admin == nil {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeUserNotFound))
	}

	accessCodes := []string{}
	roleName := ""
	if admin.RoleID > 0 {
		role, err := s.biz.FindRole(ctx, admin.RoleID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindRole error: %w", err)

		} else if role != nil {
			roleName = role.Name
			accesslist, err := s.biz.FindAccessListByIds(ctx, role.AccessIds)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.FindAccessListByIds error: %w", err)
			}

			for _, access := range accesslist {
				accessCodes = append(accessCodes, access.Code)
			}
		}
	}

	scenicAreaName := ""
	if admin.ScenicAreaID > 0 {
		scenicArea, err := s.biz.GetScenicArea(ctx, admin.ScenicAreaID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindScenicArea error: %w", err)
		}

		scenicAreaName = scenicArea.Name
	}

	return &v1.GetAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Account{
			Id:             int32(admin.ID),
			Name:           admin.Name,
			Account:        admin.Account,
			RoleId:         int32(admin.RoleID),
			RoleName:       roleName,
			ScenicAreaId:   int32(admin.ScenicAreaID),
			ScenicAreaName: scenicAreaName,
			IsSuper:        admin.IsSuper,
			AccessCodes:    accessCodes,
			CreateTime:     formatTime(admin.CreateTime, 0),
			UpdateTime:     formatTime(admin.UpdateTime, 0),
		},
	}, nil
}

// UpdatePassword 修改账号密码
func (s *AdminService) UpdatePassword(ctx context.Context, req *v1.UpdatePasswordRequest) (*v1.UpdatePasswordReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	err := s.biz.UpdatePassword(ctx, &biz.UpdatePassword{
		ID:          adm.ID,
		PasswordOld: req.PasswordOld,
		PasswordNew: req.PasswordNew,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdatePassword error: %w", err)
	}

	return &v1.UpdatePasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// 角色/身份
func (s *AdminService) ListRole(ctx context.Context, req *v1.ListRoleRequest) (*v1.ListRoleReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	listBaseRequest := &repo.ListBaseRequest{
		SearchName: req.SearchName,
		Offset:     int(offset),
		Limit:      int(req.PageSize),
	}
	totalCount, reqData, err := s.biz.FindRoleListPage(ctx, listBaseRequest)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindRoleListPage error: %w", err)
	}

	if reqData == nil {
		return nil, nil
	}

	listReply := &v1.ListRoleReply{
		Data:       make([]*v1.Role, 0, len(reqData)),
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(totalCount) / float64(req.PageSize))),
		TotalCount: int32(totalCount),
	}

	for _, r := range reqData {

		accesses, err := s.biz.FindAccessListByIds(ctx, r.AccessIds)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindAccessListByIds error: %w", err)
		}

		var list []*v1.Access
		for _, access := range accesses {
			list = append(list, &v1.Access{
				Id:   int32(access.ID),
				Name: access.Name,
				Pid:  int32(access.Pid),
				Url:  access.URL,
			})
		}

		listReply.Data = append(listReply.Data, &v1.Role{
			Id:         int32(r.ID),
			Name:       r.Name,
			Accesses:   list,
			UpdateTime: formatTime(r.UpdateTime, 0),
			CreateTime: formatTime(r.CreateTime, 0),
		})
	}

	return listReply, nil
}

// GetRole 获取角色
func (s *AdminService) GetRole(ctx context.Context, req *v1.GetRoleRequest) (*v1.GetRoleReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	r, err := s.biz.FindRole(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindRole error: %w", err)
	}

	accesses, err := s.biz.FindAccessListByIds(ctx, r.AccessIds)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindAccessListByIds error: %w", err)
	}

	var list []*v1.Access
	for _, access := range accesses {
		list = append(list, &v1.Access{
			Id:   int32(access.ID),
			Name: access.Name,
			Pid:  int32(access.Pid),
			Url:  access.URL,
		})
	}

	return &v1.GetRoleReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Role{
			Id:         int32(r.ID),
			Name:       r.Name,
			Accesses:   list,
			UpdateTime: formatTime(r.UpdateTime, 0),
			CreateTime: formatTime(r.CreateTime, 0),
		},
	}, nil
}

// CreateRole 创建角色
func (s *AdminService) CreateRole(ctx context.Context, req *v1.CreateRoleRequest) (*v1.CreateRoleReply, error) {
	if req.Name == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}

	saveData := &ent.Role{
		Name: req.Name,
	}
	r, err := s.biz.CreateRole(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateRole error: %w", err)
	}

	return &v1.CreateRoleReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Role{
			Id:         int32(r.ID),
			Name:       r.Name,
			Accesses:   []*v1.Access{},
			UpdateTime: formatTime(r.UpdateTime, 0),
			CreateTime: formatTime(r.CreateTime, 0),
		},
	}, nil
}

// UpdateRole 更新角色
func (s *AdminService) UpdateRole(ctx context.Context, req *v1.UpdateRoleRequest) (*v1.UpdateRoleReply, error) {
	if req.Id <= 0 || req.Name == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}

	saveData := &ent.Role{
		ID: int(req.Id),
	}
	if req.Name != "" {
		saveData.Name = req.Name
	}

	_, err := s.biz.UpdateRole(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateRole error: %w", err)
	}

	return &v1.UpdateRoleReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteRole 删除角色
func (s *AdminService) DeleteRole(ctx context.Context, req *v1.DeleteRoleRequest) (*v1.DeleteRoleReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	_, err := s.biz.DelRole(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DelRole error: %w", err)
	}

	return &v1.DeleteRoleReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateRoleAccess 更新角色权限
func (s *AdminService) UpdateRoleAccess(ctx context.Context, req *v1.UpdateRoleAccessRequest) (*v1.UpdateRoleAccessReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	var accessIDs []int
	for _, accessID := range req.AccessIds {
		accessIDs = append(accessIDs, int(accessID))
	}

	_, err := s.biz.UpdateRoleToAccess(ctx, &repo.BackgroundRoleAccess{
		ID:        int(req.Id),
		AccessIDs: accessIDs,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateRoleToAccess error: %w", err)
	}

	return &v1.UpdateRoleAccessReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListAccess 权限列表
func (s *AdminService) SystemAccess(ctx context.Context, empty *emptypb.Empty) (*v1.SystemAccessReply, error) {
	auths1 := []*v1.SystemAccessReply_Auth{}
	for _, acc := range s.systemAccess() {
		if acc.Pid == 0 {
			auths1 = append(auths1, &v1.SystemAccessReply_Auth{
				Id:   int32(acc.ID),
				Name: acc.Name,
				Code: acc.Code,
				Url:  acc.URL,
				Subs: []*v1.SystemAccessReply_Auth{},
			})
		}
	}

	auths2Map := make(map[int]*v1.SystemAccessReply_Auth)

	for _, auth1 := range auths1 {
		for _, acc := range s.systemAccess() {
			// 320 排除角色管理
			if auth1.Id == int32(acc.Pid) && acc.ID != 320 {
				auth2 := &v1.SystemAccessReply_Auth{
					Id:   int32(acc.ID),
					Name: acc.Name,
					Code: acc.Code,
					Url:  acc.URL,
					Subs: []*v1.SystemAccessReply_Auth{},
				}

				auth1.Subs = append(auth1.Subs, auth2)
				auths2Map[acc.ID] = auth2
			}
		}
	}

	for _, acc := range s.systemAccess() {
		if auths2Map[acc.Pid] != nil {
			auths2Map[acc.Pid].Subs = append(auths2Map[acc.Pid].Subs, &v1.SystemAccessReply_Auth{
				Id:   int32(acc.ID),
				Name: acc.Name,
				Code: acc.Code,
				Url:  acc.URL,
			})
		}
	}

	return &v1.SystemAccessReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Auths:   auths1,
	}, nil
}

// 获取左侧菜单栏
func (s *AdminService) GetMenuList(ctx context.Context, empty *emptypb.Empty) (*v1.MenuListReply, error) {

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	admin, err := s.biz.FindAccount(ctx, adm.ID, nil)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindAccount error: %w", err)

	} else if admin == nil {
		return nil, s.toSvcErrf(ctx, "not found account error: %w", err)
	}

	accCodeMap := make(map[string]bool)
	if !admin.IsSuper {
		accCodes, err := s.biz.GetRoleAccess(ctx, admin.RoleID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetRoleAccess error: %w", err)
		}
		for _, accCode := range accCodes {
			accCodeMap[accCode] = true
		}
	}

	topmenus := []*v1.Main{}
	for _, acc := range s.systemAccess() {
		if acc.Pid == 0 && (admin.IsSuper || accCodeMap[acc.Code]) {
			topmenus = append(topmenus, &v1.Main{
				Id:   int32(acc.ID),
				Name: acc.Name,
				Code: acc.Code,
				Url:  acc.URL,
				Sub:  []*v1.Sub{},
			})
		}
	}

	for _, menu := range topmenus {
		for _, acc := range s.systemAccess() {
			if menu.Id == int32(acc.Pid) && (admin.IsSuper || accCodeMap[acc.Code]) {
				menu.Sub = append(menu.Sub, &v1.Sub{
					Id:   int32(acc.ID),
					Name: acc.Name,
					Code: acc.Code,
					Url:  acc.URL,
				})
			}
		}
	}

	return &v1.MenuListReply{
		List:    topmenus,
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListScenicArea 景区列表
func (s *AdminService) ListScenicArea(ctx context.Context, req *v1.ListScenicAreaRequest) (*v1.ListScenicAreaReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize
	total, scenicAreas, err := s.biz.FindScenicAreaList(ctx, &repo.FindScenicAreaList{
		ScenicAreaIDs: scenicAreaIDs,
		SearchName:    req.SearchName,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindScenicAreaList error: %w", err)
	}

	var list []*v1.ScenicArea
	for _, val := range scenicAreas {
		list = append(list, &v1.ScenicArea{
			Id:         int32(val.ID),
			Code:       val.Code,
			Name:       val.Name,
			Address:    val.Address,
			Manager:    val.Manager,
			Phone:      val.Phone,
			Longitude:  val.BdLon,
			Latitude:   val.BdLat,
			Status:     int32(val.Status),
			Timezone:   int32(val.Timezone),
			MchId:      val.MchID,
			MchName:    val.MchName,
			CreateTime: formatTime(val.CreateTime, 0),
			UpdateTime: formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.ListScenicAreaReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetScenicArea 景区详情
func (s *AdminService) GetScenicArea(ctx context.Context, req *v1.GetScenicAreaRequest) (*v1.GetScenicAreaReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}
	if len(scenicAreaIDs) > 0 && !util.InSlice(int(req.Id), scenicAreaIDs) {
		return nil, s.toSvcErrf(ctx, "no auth to get scenicarea")
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
	}

	return &v1.GetScenicAreaReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.ScenicArea{
			Id:         int32(scenicArea.ID),
			Code:       scenicArea.Code,
			Name:       scenicArea.Name,
			Address:    scenicArea.Address,
			Manager:    scenicArea.Manager,
			Phone:      scenicArea.Phone,
			Timezone:   int32(scenicArea.Timezone),
			Longitude:  scenicArea.BdLon,
			Latitude:   scenicArea.BdLat,
			Status:     int32(scenicArea.Status),
			MchId:      scenicArea.MchID,
			MchName:    scenicArea.MchName,
			UpdateTime: formatTime(scenicArea.UpdateTime, 0),
			CreateTime: formatTime(scenicArea.CreateTime, 0),
		},
	}, nil
}

// CreateScenicArea 创建景区
func (s *AdminService) CreateScenicArea(ctx context.Context, req *v1.CreateScenicAreaRequest) (*v1.CreateScenicAreaReply, error) {

	if req.Code == "" || req.Name == "" || req.Address == "" || req.Manager == "" || req.Phone == "" || req.Timezone <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}

	if req.IsYokee {
		if req.YokeeAppId == "" || req.YokeeAppKey == "" || req.YokeeOrgId <= 0 ||
			req.YokeeOrgName == "" || req.YokeeStationId <= 0 || req.YokeeStationName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "yokee param wrong"))
		}
	}

	bdLon, bdLat := req.Longitude, req.Latitude
	gcjLon, gcjLat := coordtransform.BD09toGCJ02(bdLon, bdLat)
	wgsLon, wgsLat := coordtransform.GCJ02toWGS84(gcjLon, gcjLat)

	scenicArea, err := s.biz.CreateScenicArea(ctx, &repo.CreateScenicArea{
		Code:     req.Code,
		Name:     req.Name,
		Address:  req.Address,
		Manager:  req.Manager,
		Phone:    req.Phone,
		Timezone: int(req.Timezone),
		MchId:    req.MchId,
		MchName:  req.MchName,
		WgsLon:   wgsLon,
		WgsLat:   wgsLat,
		GcjLon:   gcjLon,
		GcjLat:   gcjLat,
		BdLon:    bdLon,
		BdLat:    bdLat,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateScenicArea error: %w", err)
	}

	var extendYokee *ent.ScenicAreaExtendYokee
	if req.IsYokee {
		extendYokee, err = s.biz.CreateScenicAreaExtendYokee(ctx, &repo.CreateScenicAreaExtendYokee{
			ScenicAreaId:     scenicArea.ID,
			YokeeAppId:       req.YokeeAppId,
			YokeeAppKey:      req.YokeeAppKey,
			YokeeOrgId:       int(req.YokeeOrgId),
			YokeeOrgName:     req.YokeeOrgName,
			YokeeStationId:   int(req.YokeeStationId),
			YokeeStationName: req.YokeeStationName,
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.CreateScenicAreaExtendYokee error: %w", err)
		}

		scenicArea, err = s.biz.UpdateScenicAreaExtendYokeeId(ctx, scenicArea.ID, extendYokee.ID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.UpdateScenicAreaExtendYokeeId error: %w", err)
		}
	}

	// _, err = s.grpcc.CarConfigGrpc().CreateScenicAreaConfig(ctx, &carconfigV1.CreateScenicAreaConfigRequest{
	// 	Name:         "景区基础配置",
	// 	Remark:       "新建景区初始化基础配置",
	// 	ScenicAreaId: int32(scenicArea.ID),
	// })
	// if err != nil {
	// 	return nil, s.toSvcErrf(ctx, "confproxy.CreateScenicAreaConfig error: %w", err)
	// }

	result := &v1.ScenicArea{
		Id:         int32(scenicArea.ID),
		Code:       scenicArea.Code,
		Name:       scenicArea.Name,
		Address:    scenicArea.Address,
		Manager:    scenicArea.Manager,
		Phone:      scenicArea.Phone,
		Timezone:   int32(scenicArea.Timezone),
		MchId:      scenicArea.MchID,
		MchName:    scenicArea.MchName,
		Longitude:  scenicArea.BdLon,
		Latitude:   scenicArea.BdLat,
		Status:     int32(scenicArea.Status),
		IsYokee:    extendYokee != nil,
		CreateTime: formatTime(scenicArea.CreateTime, 0),
		UpdateTime: formatTime(scenicArea.UpdateTime, 0),
	}

	if extendYokee != nil {
		result.YokeeAppId = extendYokee.YokeeAppID
		result.YokeeAppKey = extendYokee.YokeeAppKey
		result.YokeeOrgId = int32(extendYokee.YokeeOrgID)
		result.YokeeOrgName = extendYokee.YokeeOrgName
		result.YokeeStationId = int32(extendYokee.YokeeStationID)
		result.YokeeStationName = extendYokee.YokeeStationName
	}

	return &v1.CreateScenicAreaReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info:    result,
	}, nil

}

// UpdateScenicArea 更新景区
func (s *AdminService) UpdateScenicArea(ctx context.Context, req *v1.UpdateScenicAreaRequest) (*v1.UpdateScenicAreaReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}
	if len(scenicAreaIDs) > 0 && !util.InSlice(int(req.Id), scenicAreaIDs) {
		return nil, s.toSvcErrf(ctx, "no auth to get scenicarea")
	}

	if req.Code == "" || req.Name == "" || req.Address == "" || req.Manager == "" || req.Phone == "" || req.Timezone <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
	}

	bdLon, bdLat := req.Longitude, req.Latitude
	gcjLon, gcjLat := coordtransform.BD09toGCJ02(bdLon, bdLat)
	wgsLon, wgsLat := coordtransform.GCJ02toWGS84(gcjLon, gcjLat)

	scenicArea, err = s.biz.UpdateScenicArea(ctx, &repo.UpdateScenicArea{
		ID:       int(req.Id),
		Code:     req.Code,
		Name:     req.Name,
		Address:  req.Address,
		Manager:  req.Manager,
		Phone:    req.Phone,
		Timezone: int(req.Timezone),
		MchId:    req.MchId,
		MchName:  req.MchName,
		WgsLon:   wgsLon,
		WgsLat:   wgsLat,
		GcjLon:   gcjLon,
		GcjLat:   gcjLat,
		BdLon:    bdLon,
		BdLat:    bdLat,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateScenicArea error: %w", err)
	}

	var extendYokee *ent.ScenicAreaExtendYokee
	if scenicArea.ExtendYokeeID != nil {
		if req.YokeeAppId != "" && req.YokeeAppKey != "" && req.YokeeOrgId > 0 &&
			req.YokeeOrgName != "" && req.YokeeStationId > 0 && req.YokeeStationName != "" {

			extendYokee, err = s.biz.UpdateScenicAreaExtendYokee(ctx, &repo.UpdateScenicAreaExtendYokee{
				ExtendYokeeID:    *scenicArea.ExtendYokeeID,
				YokeeAppId:       req.YokeeAppId,
				YokeeAppKey:      req.YokeeAppKey,
				YokeeOrgId:       int(req.YokeeOrgId),
				YokeeOrgName:     req.YokeeOrgName,
				YokeeStationId:   int(req.YokeeStationId),
				YokeeStationName: req.YokeeStationName,
			})
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.UpdateScenicAreaExtendYokee error: %w", err)
			}
		}

	}

	result := &v1.ScenicArea{
		Id:         int32(scenicArea.ID),
		Code:       scenicArea.Code,
		Name:       scenicArea.Name,
		Address:    scenicArea.Address,
		Manager:    scenicArea.Manager,
		Phone:      scenicArea.Phone,
		Timezone:   int32(scenicArea.Timezone),
		MchId:      scenicArea.MchID,
		MchName:    scenicArea.MchName,
		Longitude:  scenicArea.BdLon,
		Latitude:   scenicArea.BdLat,
		Status:     int32(scenicArea.Status),
		IsYokee:    extendYokee != nil,
		CreateTime: formatTime(scenicArea.CreateTime, 0),
		UpdateTime: formatTime(scenicArea.UpdateTime, 0),
	}

	if extendYokee != nil {
		result.YokeeAppId = extendYokee.YokeeAppID
		result.YokeeAppKey = extendYokee.YokeeAppKey
		result.YokeeOrgId = int32(extendYokee.YokeeOrgID)
		result.YokeeOrgName = extendYokee.YokeeOrgName
		result.YokeeStationId = int32(extendYokee.YokeeStationID)
		result.YokeeStationName = extendYokee.YokeeStationName
	}

	return &v1.UpdateScenicAreaReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info:    result,
	}, nil
}

// DeleteScenicArea 删除景区
func (s *AdminService) DeleteScenicArea(ctx context.Context, req *v1.DeleteScenicAreaRequest) (*v1.DeleteScenicAreaReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}
	if len(scenicAreaIDs) > 0 && !util.InSlice(int(req.Id), scenicAreaIDs) {
		return nil, s.toSvcErrf(ctx, "no auth to get scenicarea")
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
	}

	if scenicArea.ExtendYokeeID != nil {
		err = s.biz.DeleteScenicAreaExtendYokee(ctx, *scenicArea.ExtendYokeeID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.DelScenicArea error: %w", err)
		}
	}

	err = s.biz.DeleteScenicArea(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DelScenicArea error: %w", err)
	}

	return &v1.DeleteScenicAreaReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// 车辆型号列表
func (s *AdminService) ListCarsModels(ctx context.Context, req *v1.ListCarsModelsRequest) (*v1.ListCarsModelsReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	listBaseRequest := &repo.ListBaseRequest{
		Offset:     int(offset),
		Limit:      int(req.PageSize),
		SearchName: req.SearchName,
	}
	totalCount, reqData, err := s.biz.FindCarsModelsListPage(ctx, listBaseRequest)

	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModelsListPage error: %w", err)
	}

	if reqData == nil {
		return nil, nil
	}

	listReply := &v1.ListCarsModelsReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       make([]*v1.CarsModels, 0, len(reqData)),
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(totalCount) / float64(req.PageSize))),
		TotalCount: int32(totalCount),
	}

	for _, r := range reqData {
		carsModels := &v1.CarsModels{
			Id:          int32(r.ID),
			ModelName:   r.ModelName,
			ModelRemark: r.ModelRemark,
			VehicleDescFile: &v1.File{
				Id:  int32(r.VehicleDescFileId),
				Url: r.VehicleDescFileURL,
			},
			GroupCount: int32(r.GroupCount),
		}
		listReply.Data = append(listReply.Data, carsModels)
	}

	return listReply, nil
}

// 车辆型号详情
func (s *AdminService) GetCarsModelsInfo(ctx context.Context, req *v1.GetCarsModelsInfoRequest) (*v1.CarsModelsReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	reqData, err := s.biz.FindCarsModels(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModels error: %w", err)
	}

	reply := &v1.CarsModelsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	if reqData == nil {
		return reply, nil
	}

	info := &v1.CarsModels{
		Id:          int32(reqData.ID),
		ModelName:   reqData.ModelName,
		ModelRemark: reqData.ModelRemark,
		GroupCount:  int32(reqData.GroupCount),
	}

	if reqData.VehicleDescFileID > 0 {
		fileReply, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &filestorageV1.GetFileRequest{
			FileId: int32(reqData.VehicleDescFileID),
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "filestorage.GetFile error: %w", err)
		}
		info.VehicleDescFile = &v1.File{
			Id:  fileReply.Id,
			Url: fileReply.Url,
		}
	}

	reply.Info = info
	return reply, nil
}

func (s *AdminService) CreateCarsModels(ctx context.Context, req *v1.CreateCarsModelsRequest) (*v1.CarsModelsReply, error) {

	if req.ModelName == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "model name is empty"))
	}
	var fileId int
	var fileUrl string
	if req.VehicleDescFile != nil && req.VehicleDescFile.Id > 0 {
		reply, err := s.grpcc.FileStorageGrpc().GetFileData(ctx, &filestorageV1.GetFileDataRequest{
			FileId: req.VehicleDescFile.Id,
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "filestorage.GetFile error: %w", err)

		} else if reply == nil || reply.Data == nil {
			return nil, s.toSvcErrf(ctx, "filestorage.GetFile reply is nil")
		}

		var vehicleDesc zzzV1.VehicleDescription
		if err := util.PrototextUnmarshal(reply.Data, &vehicleDesc); err != nil {
			return nil, s.toSvcErrf(ctx, "util.PrototextUnmarshal error: %w", err)
		}

		fileId = int(req.VehicleDescFile.Id)
		fileUrl = req.VehicleDescFile.Url
	}
	reqSaveData, err := s.biz.CreateCarsModels(ctx, &ent.CarsModels{
		ModelName:         req.ModelName,
		ModelRemark:       req.ModelRemark,
		VehicleDescFileID: fileId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateCarsModels error: %w", err)
	}

	return &v1.CarsModelsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.CarsModels{
			Id:          int32(reqSaveData.ID),
			ModelName:   req.ModelName,
			ModelRemark: req.ModelRemark,
			VehicleDescFile: &v1.File{
				Id:  int32(fileId),
				Url: fileUrl,
			},
		},
	}, nil
}

func (s *AdminService) UpdateCarsModels(ctx context.Context, req *v1.UpdateCarsModelsRequest) (*v1.Reply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	if req.ModelName == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "model name is empty"))
	}
	var fileId int
	if req.VehicleDescFile != nil && req.VehicleDescFile.Id > 0 {
		reply, err := s.grpcc.FileStorageGrpc().GetFileData(ctx, &filestorageV1.GetFileDataRequest{
			FileId: req.VehicleDescFile.Id,
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "filestorage.GetFile error: %w", err)

		} else if reply == nil || reply.Data == nil {
			return nil, s.toSvcErrf(ctx, "filestorage.GetFile reply is nil")
		}

		var vehicleDesc zzzV1.VehicleDescription
		if err := util.PrototextUnmarshal(reply.Data, &vehicleDesc); err != nil {
			return nil, s.toSvcErrf(ctx, "util.PrototextUnmarshal error: %w", err)
		}

		fileId = int(req.VehicleDescFile.Id)
	}

	saveData := &ent.CarsModels{
		ID: int(req.Id),
	}

	if req.ModelName != "" {
		saveData.ModelName = req.ModelName
	}

	if req.ModelRemark != "" {
		saveData.ModelRemark = req.ModelRemark
	}

	if fileId > 0 {
		saveData.VehicleDescFileID = fileId
	}

	_, err := s.biz.UpdateCarsModels(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "error: %w", err)
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	return reply, nil

}
func (s *AdminService) DeleteCarsModels(ctx context.Context, req *v1.DeleteCarsModelsRequest) (*v1.Reply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	_, err := s.biz.DelCarsModels(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "error: %w", err)
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}
	return reply, nil
}

// 车辆型号分组
func (s *AdminService) GetCarsModelsGroupsList(ctx context.Context, req *v1.GetCarsModelsGroupsListRequest) (*v1.CarsModelsGroupsListReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	listBaseRequest := &repo.ListBaseRequest{
		ModelID:    int(req.ModelId),
		Offset:     int(offset),
		Limit:      int(req.PageSize),
		SearchName: req.SearchName,
	}
	totalCount, reqData, err := s.biz.FindCarsModelsGroupsListPage(ctx, listBaseRequest)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModelsGroupsListPage error: %w", err)
	}

	if reqData == nil {
		return nil, nil
	}

	listReply := &v1.CarsModelsGroupsListReply{
		Data:       make([]*v1.CarsModelsGroups, 0, len(reqData)),
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(totalCount) / float64(req.PageSize))),
		TotalCount: int32(totalCount),
	}

	for _, r := range reqData {
		carsModels := &v1.CarsModelsGroups{
			Id:          int32(r.ID),
			ModelId:     int32(r.ModelID),
			GroupName:   r.GroupName,
			GroupRemark: r.GroupRemark,
			Count:       int32(r.Count),
		}
		listReply.Data = append(listReply.Data, carsModels)
	}

	return listReply, nil
}

// 车辆型号详情
func (s *AdminService) GetCarsModelsGroupsInfo(ctx context.Context, req *v1.GetCarsModelsGroupsInfoRequest) (*v1.CarsModelsGroupsReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	reqData, err := s.biz.FindCarsModelsGroups(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModelsGroups error: %w", err)
	}

	reply := &v1.CarsModelsGroupsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	if reqData == nil {
		return reply, nil
	}

	info := &v1.CarsModelsGroups{
		Id:          int32(reqData.ID),
		GroupName:   reqData.GroupName,
		GroupRemark: reqData.GroupRemark,
		ModelId:     int32(reqData.ModelID),
	}

	reply.Info = info
	return reply, nil
}

func (s *AdminService) CreateCarsModelsGroups(ctx context.Context, req *v1.CreateCarsModelsGroupsRequest) (*v1.CarsModelsGroupsReply, error) {

	if req.GroupName == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}
	saveData := &ent.CarsModelsGroups{
		GroupName:   req.GroupName,
		GroupRemark: req.GroupRemark,
		ModelID:     int(req.ModelId),
	}
	reqSaveData, err := s.biz.CreateCarsModelsGroups(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateCarsModelsGroups error: %w", err)
	}
	info := &v1.CarsModelsGroups{
		Id:          int32(reqSaveData.ID),
		GroupName:   reqSaveData.GroupName,
		GroupRemark: reqSaveData.GroupRemark,
		ModelId:     int32(reqSaveData.ModelID),
	}
	scenicAreaReply := &v1.CarsModelsGroupsReply{
		Info:    info,
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	return scenicAreaReply, nil

}

func (s *AdminService) UpdateCarsModelsGroups(ctx context.Context, req *v1.UpdateCarsModelsGroupsRequest) (*v1.Reply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	if req.GroupName == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "group name is empty"))
	}

	saveData := &ent.CarsModelsGroups{
		ID:          int(req.Id),
		GroupName:   req.GroupName,
		GroupRemark: req.GroupRemark,
	}

	_, err := s.biz.UpdateCarsModelsGroups(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateCarsModelsGroups error: %w", err)
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	return reply, nil

}
func (s *AdminService) DeleteCarsModelsGroups(ctx context.Context, req *v1.DeleteCarsModelsGroupsRequest) (*v1.Reply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	_, err := s.biz.DelCarsModelsGroups(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DelCarsModelsGroups error: %w", err)
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}
	return reply, nil
}

// GetCarsModelsParamsList
func (s *AdminService) GetCarsModelsParamsList(ctx context.Context, req *v1.GetCarsModelsParamsListRequest) (*v1.GetCarsModelsParamsListReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, params, err := s.biz.FindCarsModelsParamsList(ctx, &repo.FindCarsModelsParamsList{
		GroupID:    int(req.GroupId),
		SearchName: req.SearchName,
		Offset:     int(offset),
		Limit:      int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModelsParams error: %w", err)
	}

	var list []*v1.CarsModelsParams
	for _, val := range params {

		list = append(list, &v1.CarsModelsParams{
			Id:          int32(val.ID),
			ModelId:     int32(val.ModelID),
			GroupId:     int32(val.GroupID),
			ParamRemark: val.ParamRemark,
			ParamName:   val.ParamName,
			ParamType:   val.ParamType.String(),
			ValueRange:  val.ValueRange,
			CreateTime:  formatTime(val.CreateTime, 0),
			UpdateTime:  formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetCarsModelsParamsListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetCarsModelsParamsInfo
func (s *AdminService) GetCarsModelsParamsInfo(ctx context.Context, req *v1.GetCarsModelsParamsInfoRequest) (*v1.GetCarsModelsParamsInfoReply, error) {
	param, err := s.biz.FindCarsModelsParams(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarsModelsParams error: %w", err)
	}

	return &v1.GetCarsModelsParamsInfoReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.CarsModelsParams{
			Id:          int32(param.ID),
			ModelId:     int32(param.ModelID),
			GroupId:     int32(param.GroupID),
			ParamRemark: param.ParamRemark,
			ParamName:   param.ParamName,
			ParamType:   param.ParamType.String(),
			ValueRange:  param.ValueRange,
			CreateTime:  formatTime(param.CreateTime, 0),
			UpdateTime:  formatTime(param.UpdateTime, 0),
		},
	}, nil
}

// CreateCarsModelsParams
func (s *AdminService) CreateCarsModelsParams(ctx context.Context, req *v1.CreateCarsModelsParamsRequest) (*v1.CreateCarsModelsParamsReply, error) {

	_, err := s.biz.CreateCarsModelsParams(ctx, &repo.CreateCarsModelsParams{
		GroupId:     req.GroupId,
		ParamRemark: req.ParamRemark,
		ParamName:   req.ParamName,
		ParamType:   req.ParamType,
		ValueRange:  req.ValueRange,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateCarsModelsParams error: %w", err)
	}

	return &v1.CreateCarsModelsParamsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateCarsModelsParams
func (s *AdminService) UpdateCarsModelsParams(ctx context.Context, req *v1.UpdateCarsModelsParamsRequest) (*v1.UpdateCarsModelsParamsReply, error) {
	_, err := s.biz.UpdateCarsModelsParams(ctx, &repo.UpdateCarsModelsParams{
		Id:          int(req.Id),
		ParamRemark: req.ParamRemark,
		ParamName:   req.ParamName,
		ParamType:   req.ParamType,
		ValueRange:  req.ValueRange,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateCarsModelsParams error: %w", err)
	}

	return &v1.UpdateCarsModelsParamsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteCarsModelsParams
func (s *AdminService) DeleteCarsModelsParams(ctx context.Context, req *v1.DeleteCarsModelsParamsRequest) (*v1.DeleteCarsModelsParamsReply, error) {
	err := s.biz.DeleteCarsModelsParams(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteCarsModelsParams error: %w", err)
	}

	return &v1.DeleteCarsModelsParamsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) ListCars(ctx context.Context, req *v1.ListCarsRequest) (*v1.ListCarsReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	carList := &repo.CarsListRequest{
		Offset:        int(offset),
		Limit:         int(req.PageSize),
		CarName:       req.CarName,
		DeviceID:      req.DeviceId,
		LicensePlate:  req.LicensePlate,
		ScenicAreaIDs: scenicAreaIDs,
		ModelID:       int(req.ModelId),
		Status:        int(req.Status),
		UseStatus:     int(req.UseStatus),
	}

	totalCount, reqData, err := s.biz.FindCarsListPage(ctx, carList)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "error: %w", err)
	}

	if reqData == nil {
		return nil, nil
	}

	listReply := &v1.ListCarsReply{
		Data:       make([]*v1.Cars, 0, len(reqData)),
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(totalCount) / float64(req.PageSize))),
		TotalCount: int32(totalCount),
	}

	for _, car := range reqData {
		backgroundScenicArea, err := car.Edges.BackgroundScenicAreaOrErr()
		var scenicAreaName string
		if err != nil {
			// 处理错误，可能是因为没有关联的背景景区
			fmt.Printf("Error getting background scenic area for car: %v\n", err)
			scenicAreaName = ""
		} else {
			scenicAreaName = backgroundScenicArea.Name
		}

		model, err := car.Edges.CarsModelsOrErr()
		var modelName string
		if err != nil {
			// 处理错误，可能是因为没有关联的背景景区
			fmt.Printf("Error getting background scenic area for car: %v\n", err)
			modelName = ""
		} else {
			modelName = model.ModelName
		}

		registerTime := ""
		if !car.RegisterTime.IsZero() {
			registerTime = formatTime(car.CreateTime, 0)
		}

		qrcodeUserUrl := wxapp.QrcodeUser(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": car.DeviceID})
		qrcodeAdminUrl := wxapp.QrcodeAdmin(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": car.DeviceID})

		d := &v1.Cars{
			Id:             int32(car.ID),
			DeviceId:       car.DeviceID,
			ActivateCode:   car.ActivateCode,
			CarName:        car.CarName,
			ScenicAreaId:   int32(car.ScenicAreaID),
			ScenicAreaName: scenicAreaName,
			ModelId:        int32(car.ModelID),
			ModelName:      modelName,
			Image:          "",
			PowerThreshold: int32(car.PowerThreshold),
			LicensePlate:   car.LicensePlate,
			Passengers:     int32(car.Passengers),
			ProduceTime:    formatTime(car.ProduceTime, 1),
			QrcodeUser:     qrcodeUserUrl,
			QrcodeAdmin:    qrcodeAdminUrl,
			State:          int32(car.State),
			UseState:       int32(car.UseState),
			RegisterTime:   registerTime,
			CreateTime:     formatTime(car.CreateTime, 0),
			UpdateTime:     formatTime(car.UpdateTime, 0),
		}
		if car.ExtendYokeeID != nil {
			carExtendYokee, err := s.biz.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetCarExtendYokee error: %w", err)
			}
			d.IsYokee = true
			d.YokeeVehicleId = int32(carExtendYokee.YokeeVehicleID)
			d.YokeeVehicleName = carExtendYokee.YokeeVehicleName
		}

		listReply.Data = append(listReply.Data, d)
	}

	return listReply, nil

}

func (s *AdminService) GetCar(ctx context.Context, req *v1.CarsRequest) (*v1.CarsReply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	car, err := s.biz.FindCars(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCars error: %w", err)

	} else if car == nil {
		return &v1.CarsReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
		}, nil
	}

	qrcodeUserUrl := wxapp.QrcodeUser(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": car.DeviceID})
	qrcodeAdminUrl := wxapp.QrcodeAdmin(s.appConf.ApiDomain, map[string]string{"carId": strconv.Itoa(car.ID), "carDid": car.DeviceID})

	d := &v1.Cars{
		Id:             int32(car.ID),
		DeviceId:       car.DeviceID,
		ActivateCode:   car.ActivateCode,
		CarName:        car.CarName,
		ScenicAreaId:   int32(car.ScenicAreaID),
		ScenicAreaName: "",
		ModelId:        int32(car.ModelID),
		ModelName:      "",
		PowerThreshold: int32(car.PowerThreshold),
		LicensePlate:   car.LicensePlate,
		Passengers:     int32(car.Passengers),
		ProduceTime:    car.ProduceTime.Format(time.DateTime),
		QrcodeUser:     qrcodeUserUrl,
		QrcodeAdmin:    qrcodeAdminUrl,
		State:          int32(car.State),
		UseState:       int32(car.UseState),
		RegisterTime:   formatTime(car.RegisterTime, 0),
		CreateTime:     formatTime(car.CreateTime, 0),
		UpdateTime:     formatTime(car.UpdateTime, 0),
	}

	if car.ExtendYokeeID != nil {
		carExtendYokee, err := s.biz.GetCarExtendYokee(ctx, *car.ExtendYokeeID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetCarExtendYokee error: %w", err)
		}
		d.IsYokee = true
		d.YokeeVehicleId = int32(carExtendYokee.YokeeVehicleID)
		d.YokeeVehicleName = carExtendYokee.YokeeVehicleName
	}

	return &v1.CarsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info:    d,
	}, nil
}
func (s *AdminService) CreateCars(ctx context.Context, req *v1.Cars) (*v1.CarsReply, error) {

	if req.CarName == "" || req.ScenicAreaId == 0 ||
		req.ModelId == 0 || req.ProduceTime == "" ||
		req.Passengers == 0 || req.LicensePlate == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}

	if req.IsYokee {
		if req.YokeeVehicleId <= 0 || req.YokeeVehicleName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "yokee param wrong"))
		}
	}

	var productTime time.Time
	if req.ProduceTime != "" {
		var err error
		productTime, err = time.Parse("2006/01/02", req.ProduceTime)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "time.Parse error: %w", err)
		}
	}

	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	saveData := &ent.Car{
		CarName:        req.CarName,
		ScenicAreaID:   scenicAreaID,
		Images:         nil,
		ModelID:        int(req.ModelId),
		PowerThreshold: int(req.PowerThreshold),
		Passengers:     int(req.Passengers),
		ProduceTime:    productTime,
		LicensePlate:   req.LicensePlate,
	}
	car, err := s.biz.CreateCars(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateCars error: %w", err)
	}

	if req.IsYokee {
		carExtendYokee, err := s.biz.CreateCarExtendYokee(ctx, &repo.CreateCarExtendYokee{
			CarId:            car.ID,
			YokeeVehicleId:   int(req.YokeeVehicleId),
			YokeeVehicleName: req.YokeeVehicleName,
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.CreateCarExtendYokee error: %w", err)
		}

		_, err = s.biz.UpdateCarExtendYokeeId(ctx, car.ID, carExtendYokee.ID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.UpdateCarExtendYokeeId error: %w", err)
		}
	}

	reply := &v1.CarsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.Cars{
			Id: int32(car.ID),
		},
	}

	return reply, nil
}

func (s *AdminService) UpdateCars(ctx context.Context, req *v1.Cars) (*v1.Reply, error) {
	if req.CarName == "" || req.ScenicAreaId == 0 || req.ModelId == 0 ||
		req.ProduceTime == "" || req.Passengers == 0 || req.LicensePlate == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param error"))
	}

	_, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	car, err := s.biz.GetCar(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetCar error: %w", err)
	}
	if car.ExtendYokeeID != nil {
		if req.YokeeVehicleId <= 0 || req.YokeeVehicleName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "yokee param wrong"))
		}
	}

	saveData := &ent.Car{
		ID: int(req.Id),
		// ScenicAreaID: scenicAreaID,
	}
	if req.CarName != "" {
		saveData.CarName = req.CarName
	}

	if req.ModelId > 0 {
		saveData.ModelID = int(req.ModelId)
	}
	if req.PowerThreshold > 0 {
		saveData.PowerThreshold = int(req.PowerThreshold)
	}
	if req.ProduceTime != "" {
		productTime, err := time.Parse("2006/01/02", req.ProduceTime)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "time.Parse error: %w", err)
		}
		saveData.ProduceTime = productTime
	}
	if req.Passengers > 0 {
		saveData.Passengers = int(req.Passengers)
	}
	if req.LicensePlate != "" {
		saveData.LicensePlate = req.LicensePlate
	}

	_, err = s.biz.UpdateCars(ctx, saveData)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateCars error: %w", err)
	}

	if car.ExtendYokeeID != nil {
		_, err = s.biz.UpdateCarExtendYokee(ctx, &repo.UpdateCarExtendYokee{
			ExtendYokeeId:    *car.ExtendYokeeID,
			YokeeVehicleId:   int(req.YokeeVehicleId),
			YokeeVehicleName: req.YokeeVehicleName,
		})
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.UpdateCarExtendYokee error: %w", err)
		}
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}

	return reply, nil
}

func (s *AdminService) DeleteCars(ctx context.Context, req *v1.CarsRequest) (*v1.Reply, error) {

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	car, err := s.biz.GetCar(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetCar error: %w", err)

	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, car.ScenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if !util.InSlice(car.ScenicAreaID, scenicAreaIDs) {
		return nil, s.toSvcErrf(ctx, "no auth")
	}

	if car.ExtendYokeeID != nil {
		err = s.biz.DelCarExtendYokee(ctx, *car.ExtendYokeeID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.DelCarExtendYokee error: %w", err)
		}
	}

	_, err = s.biz.DelCars(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DelCars error: %w", err)
	}

	reply := &v1.Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}
	return reply, nil
}

// ListOperationUser 运维管理员列表
func (s *AdminService) ListOperationUser(ctx context.Context, req *v1.ListOperationUserRequest) (*v1.ListOperationUserReply, error) {

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}
	total, users, err := s.biz.FindOperationUserList(ctx, &repo.FindOperationUserList{
		Username:      req.Username,
		Phone:         req.Phone,
		ScenicAreaIDs: scenicAreaIDs,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindOperationUserList error: %w", err)
	}

	var list []*v1.OperationUser
	scenicAreaMap := make(map[int]string)
	for _, user := range users {
		var sanames []string
		for _, scenicAreaId := range user.ScenicAreaIds {
			scenicAreaName, ok := scenicAreaMap[scenicAreaId]
			if !ok {
				scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaId)
				if err != nil {
					return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
				}
				scenicAreaMap[scenicAreaId] = scenicArea.Name
				scenicAreaName = scenicArea.Name
			}

			sanames = append(sanames, scenicAreaName)
		}

		list = append(list, &v1.OperationUser{
			Id:              int32(user.ID),
			Username:        user.Username,
			Phone:           user.Phone,
			Openid:          user.OpenID,
			Nickname:        user.Nickname,
			AvatarUrl:       user.AvatarURL,
			ScenicAreaIds:   util.IntTSlice[int32](user.ScenicAreaIds),
			ScenicAreaNames: sanames,
			CreateTime:      formatTime(user.CreateTime, 0),
			UpdateTime:      formatTime(user.UpdateTime, 0),
		})
	}

	return &v1.ListOperationUserReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetOperationUser 获取运维管理员
func (s *AdminService) GetOperationUser(ctx context.Context, req *v1.GetOperationUserRequest) (*v1.GetOperationUserReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	user, err := s.biz.FindOperationUser(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindOperationUser error: %w", err)
	}

	var sanames []string
	scenicAreaMap := make(map[int]string)
	for _, scenicAreaId := range user.ScenicAreaIds {
		scenicAreaName, ok := scenicAreaMap[scenicAreaId]
		if !ok {
			scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaId)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
			}
			scenicAreaMap[scenicAreaId] = scenicArea.Name
			scenicAreaName = scenicArea.Name
		}

		sanames = append(sanames, scenicAreaName)
	}

	return &v1.GetOperationUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.OperationUser{
			Id:              int32(user.ID),
			Username:        user.Username,
			Phone:           user.Phone,
			Openid:          user.OpenID,
			Nickname:        user.Nickname,
			AvatarUrl:       user.AvatarURL,
			ScenicAreaIds:   util.IntTSlice[int32](user.ScenicAreaIds),
			ScenicAreaNames: sanames,
			CreateTime:      formatTime(user.CreateTime, 0),
			UpdateTime:      formatTime(user.UpdateTime, 0),
		},
	}, nil
}

// CreateOperationUser 添加运维管理员
func (s *AdminService) CreateOperationUser(ctx context.Context, req *v1.CreateOperationUserRequest) (*v1.CreateOperationUserReply, error) {

	if (req.Name == "" && req.Username == "") || req.Phone == "" || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}
	username := req.Username
	if username == "" {
		username = req.Name
	}

	for _, scenicAreaId := range req.ScenicAreaIds {
		_, err := s.validateAdminScenicAreaID(ctx, int(scenicAreaId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
		}
	}

	user, err := s.biz.CreateOperationUser(ctx, &repo.CreateOperationUser{
		Username:      username,
		Phone:         req.Phone,
		Password:      req.Password,
		ScenicAreaIDs: util.IntSlice(req.ScenicAreaIds),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateOperationUser error: %w", err)
	}

	var sanames []string
	scenicAreaMap := make(map[int]string)
	for _, scenicAreaId := range user.ScenicAreaIds {
		scenicAreaName, ok := scenicAreaMap[scenicAreaId]
		if !ok {
			scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaId)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
			}
			scenicAreaMap[scenicAreaId] = scenicArea.Name
			scenicAreaName = scenicArea.Name
		}

		sanames = append(sanames, scenicAreaName)
	}

	return &v1.CreateOperationUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.OperationUser{
			Id:              int32(user.ID),
			Username:        user.Username,
			Phone:           user.Phone,
			Openid:          user.OpenID,
			Nickname:        "",
			AvatarUrl:       user.AvatarURL,
			ScenicAreaIds:   util.IntTSlice[int32](user.ScenicAreaIds),
			ScenicAreaNames: sanames,
			CreateTime:      formatTime(user.CreateTime, 0),
			UpdateTime:      formatTime(user.UpdateTime, 0),
		},
	}, nil
}

// UpdateOperationUser 更新运维管理员
func (s *AdminService) UpdateOperationUser(ctx context.Context, req *v1.UpdateOperationUserRequest) (*v1.UpdateOperationUserReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	if (req.Name == "" && req.Username == "") || req.Phone == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}
	username := req.Username
	if username == "" {
		username = req.Name
	}

	for _, scenicAreaId := range req.ScenicAreaIds {
		_, err := s.validateAdminScenicAreaID(ctx, int(scenicAreaId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
		}
	}

	user, err := s.biz.UpdateOperationUser(ctx, &repo.UpdateOperationUser{
		ID:            int(req.Id),
		Username:      username,
		Phone:         req.Phone,
		ScenicAreaIDs: util.IntSlice(req.ScenicAreaIds),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateOperationUser error: %w", err)
	}

	var sanames []string
	scenicAreaMap := make(map[int]string)
	for _, scenicAreaId := range user.ScenicAreaIds {
		scenicAreaName, ok := scenicAreaMap[scenicAreaId]
		if !ok {
			scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaId)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
			}
			scenicAreaMap[scenicAreaId] = scenicArea.Name
			scenicAreaName = scenicArea.Name
		}

		sanames = append(sanames, scenicAreaName)
	}

	return &v1.UpdateOperationUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Info: &v1.OperationUser{
			Id:              int32(user.ID),
			Username:        user.Username,
			Phone:           user.Phone,
			Openid:          user.OpenID,
			Nickname:        user.Nickname,
			AvatarUrl:       user.AvatarURL,
			ScenicAreaIds:   util.IntTSlice[int32](user.ScenicAreaIds),
			ScenicAreaNames: sanames,
			CreateTime:      formatTime(user.CreateTime, 0),
			UpdateTime:      formatTime(user.UpdateTime, 0),
		},
	}, nil
}

// UpdateOperationUserPassword 更新运维管理员
func (s *AdminService) UpdateOperationUserPassword(ctx context.Context, req *v1.UpdateOperationUserPasswordRequest) (*v1.UpdateOperationUserPasswordReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	if req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param wrong"))
	}
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}
	_, err = s.biz.UpdateOperationUserPassword(ctx, &repo.UpdateOperationUserPassword{ID: int(req.Id), Password: req.Password}, scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateOperationUserPassword error: %w", err)
	}

	return &v1.UpdateOperationUserPasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteOperationUser 删除运维管理员
func (s *AdminService) DeleteOperationUser(ctx context.Context, req *v1.DeleteOperationUserRequest) (*v1.DeleteOperationUserReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	err = s.biz.DeleteOperationUser(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteOperationUser error: %w", err)
	}

	return &v1.DeleteOperationUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetSystemLogs(ctx context.Context, req *v1.GetSystemLogsRequest) (*v1.GetSystemLogsReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, list, err := s.biz.FindSystemLogs(ctx, &repo.FindSystemLogsRequest{
		User:       req.User,
		ClientIP:   req.ClientIp,
		ScenicArea: req.ScenicArea,
		Remark:     req.Remark,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Action:     req.Action,
		Offset:     int(offset),
		Limit:      int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindSystemLogs error: %w", err)
	}

	var lists []*v1.SystemLog
	for _, val := range list {
		lists = append(lists, &v1.SystemLog{
			Id:         int32(val.ID),
			Timestamp:  int32(val.Timestamp),
			User:       val.User,
			ScenicArea: val.ScenicArea,
			ClientIp:   val.SourceIP,
			LoginType:  val.LoginType.String(),
			Content:    val.Content,
			Status:     val.Status.String(),
			Remark:     val.Remarks,
		})
	}

	return &v1.GetSystemLogsReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
		List:       lists,
	}, nil
}

func (s *AdminService) RecordSystemLog(admin *AdminInfo, clientIP string, action string, content string, err error, startTime time.Time) {

	var remark string
	if err != nil {
		remark = fmt.Sprintf("%v", err)
	}

	user := "unknown"
	scenicArea := "unknown"
	if admin != nil {
		user = admin.Account
		if admin.ScenicAreaName != "" {
			scenicArea = admin.ScenicAreaName
		}
	}

	_, err = s.biz.RecordSystemLog(context.Background(), &biz.SystemLog{
		Action:     action,
		User:       user,
		ScenicArea: scenicArea,
		ClientIP:   clientIP,
		LoginType:  "web",
		Content:    fmt.Sprintf("操作: [%s], 参数: {%v}", action, content),
		Status:     err == nil,
		Remarks:    remark,
		Timestamp:  int(startTime.Unix()),
	})

	if err != nil {
		fmt.Printf("uc.RecordSystemLog error: %v", err)
	}
}

// CheckAdminAccess 检查管理员权限
func (s *AdminService) AdminAccess(ctx context.Context, adminID int) (*AdminAccess, []string, error) {

	account, err := s.biz.FindAccount(ctx, adminID, nil)
	if err != nil {
		return nil, nil, s.toSvcErrf(ctx, "biz.FindAccount error: %w", err)

	} else if account == nil {
		return nil, nil, s.toSvcErr(ctx, errc.NewError(errc.CodeUserNotFound))
	}

	adminAccess := AdminAccess{
		ID:      account.ID,
		Name:    account.Name,
		IsSuper: account.IsSuper,
	}

	if account.ScenicAreaID > 0 {
		adminAccess.ScenicAreaIDs = []int{account.ScenicAreaID}
	}

	var accessCodes []string

	if !adminAccess.IsSuper && account.RoleID > 0 {
		accessCodes, err = s.biz.GetRoleAccess(ctx, account.RoleID)
		if err != nil {
			return nil, nil, s.toSvcErrf(ctx, "biz.GetRoleAccess error: %w", err)
		}
	}

	return &adminAccess, accessCodes, nil
}

func (s *AdminService) UploadFile(ctx context.Context, req *v1.UploadFileRequest) (*v1.UploadFileReply, error) {

	file, err := s.grpcc.FileStorageGrpc().SaveFile(ctx, &fileV1.SaveFileRequest{
		ScenicAreaId: req.ScenicAreaID,
		CreatorId:    0,
		Group:        "",
		FileType:     int32(req.FileType),
		FileCategory: int32(req.FileCategory),
		FileSuffix:   req.FileSuffix,
		MimeType:     req.MimeType,
		FileData:     req.FileData,
		StorageType:  int32(fieldtype.StorageType_Local),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.SaveFile error: %w", err)
	}

	return &v1.UploadFileReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		File: &v1.File{
			Id:  int32(file.Id),
			Url: file.DownloadUrl,
		},
	}, nil
}

// CreatePOI 创建POI
func (s *AdminService) CreatePoi(ctx context.Context, req *v1.CreatePoiRequest) (*v1.CreatePoiReply, error) {
	var (
		imageIDs []int
		audioID  int
		videoID  int
	)

	// adm, ok := FromAdminerContext(ctx)
	// if !ok {
	// 	return nil, s.toSvcErrf(ctx, "from adminer context error")
	// }

	if req.ScenicAreaID <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param ScenicAreaID must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.IsYokee {
		if req.YokeeStopId <= 0 || req.YokeeStopName == "" || req.YokeeStationId <= 0 || req.YokeeStationName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "yokee param wrong"))
		}
	}

	for _, image := range req.Images {
		imageIDs = append(imageIDs, int(image.Id))
	}

	if req.IntroAudio != nil && req.IntroAudio.Id > 0 {
		audioID = int(req.IntroAudio.Id)
	}
	if req.IntroVideo != nil && req.IntroVideo.Id > 0 {
		videoID = int(req.IntroVideo.Id)
	}

	var bdLon, bdLat, gcjLon, gcjLat, wgsLon, wgsLat float64
	if req.UtmX > 0 && req.UtmY > 0 {
		scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
		}

		wgsLat, wgsLon, err = UTM.ToLatLon(req.UtmX, req.UtmY, scenicArea.Timezone, "", true)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "UTM.ToLatLon error1: %w", err)
		}
		gcjLon, gcjLat = coordtransform.WGS84toGCJ02(wgsLon, wgsLat)
		bdLon, bdLat = coordtransform.GCJ02toBD09(gcjLon, gcjLat)

	} else if req.Longitude > 0 && req.Latitude > 0 {
		bdLon, bdLat = req.Longitude, req.Latitude
		gcjLon, gcjLat = coordtransform.BD09toGCJ02(bdLon, bdLat)
		wgsLon, wgsLat = coordtransform.GCJ02toWGS84(gcjLon, gcjLat)

	} else {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "utm-xy and gps-lonlat not be empty at same time"))
	}

	_, err = s.biz.CreatePOI(ctx, &ent.Poi{
		Name:            req.Name,
		ScenicAreaID:    scenicAreaID,
		Type:            int(req.Category.Number()),
		WgsLon:          wgsLon,
		WgsLat:          wgsLat,
		GcjLon:          gcjLon,
		GcjLat:          gcjLat,
		BdLon:           bdLon,
		BdLat:           bdLat,
		IntroText:       req.IntroText,
		ImageIds:        imageIDs,
		AudioID:         audioID,
		VideoID:         videoID,
		BroadcastRadius: int(req.BroadcastRadius),
		ParkingRadius:   int(req.BroadcastRadius),
		Level:           int(req.Level),
		StopHeading:     req.StopHeading,
	}, &biz.PoiExtendYokee{
		IsYokee:          req.IsYokee,
		YokeeStopId:      int(req.YokeeStopId),
		YokeeStopName:    req.YokeeStopName,
		YokeeStationID:   int(req.YokeeStationId),
		YokeeStationName: req.YokeeStationName,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreatePoi error: %w", err)
	}

	return &v1.CreatePoiReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdatePOI 更新POI
func (s *AdminService) UpdatePoi(ctx context.Context, req *v1.UpdatePoiRequest) (*v1.UpdatePoiReply, error) {
	var (
		imageIDs []int
		audioID  int
		videoID  int
	)

	if req.ScenicAreaID <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param ScenicAreaID must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.IsYokee {
		if req.YokeeStopId <= 0 || req.YokeeStopName == "" || req.YokeeStationId <= 0 || req.YokeeStationName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "yokee param wrong"))
		}
	}

	for _, image := range req.Images {
		imageIDs = append(imageIDs, int(image.Id))
	}
	if req.IntroAudio != nil && req.IntroAudio.Id > 0 {
		audioID = int(req.IntroAudio.Id)
	}
	if req.IntroVideo != nil && req.IntroVideo.Id > 0 {
		videoID = int(req.IntroVideo.Id)
	}

	var bdLon, bdLat, gcjLon, gcjLat, wgsLon, wgsLat float64
	if req.UtmX > 0 && req.UtmY > 0 {
		scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
		}

		wgsLat, wgsLon, err = UTM.ToLatLon(req.UtmX, req.UtmY, scenicArea.Timezone, "", true)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "UTM.ToLatLon error1: %w", err)
		}
		gcjLon, gcjLat = coordtransform.WGS84toGCJ02(wgsLon, wgsLat)
		bdLon, bdLat = coordtransform.GCJ02toBD09(gcjLon, gcjLat)

	} else if req.Longitude > 0 && req.Latitude > 0 {
		bdLon, bdLat = req.Longitude, req.Latitude
		gcjLon, gcjLat = coordtransform.BD09toGCJ02(bdLon, bdLat)
		wgsLon, wgsLat = coordtransform.GCJ02toWGS84(gcjLon, gcjLat)

	} else {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "utm-xy and gps-lonlat not be empty at same time"))
	}

	_, err = s.biz.UpdatePOI(ctx, &ent.Poi{
		ID:              int(req.Id),
		Name:            req.Name,
		ScenicAreaID:    scenicAreaID,
		Type:            int(req.Category),
		WgsLon:          wgsLon,
		WgsLat:          wgsLat,
		GcjLon:          gcjLon,
		GcjLat:          gcjLat,
		BdLon:           bdLon,
		BdLat:           bdLat,
		IntroText:       req.IntroText,
		ImageIds:        imageIDs,
		AudioID:         audioID,
		VideoID:         videoID,
		BroadcastRadius: int(req.BroadcastRadius),
		ParkingRadius:   int(req.BroadcastRadius),
		Level:           int(req.Level),
		StopHeading:     req.StopHeading,
	}, &biz.PoiExtendYokee{
		YokeeStopId:      int(req.YokeeStopId),
		YokeeStopName:    req.YokeeStopName,
		YokeeStationID:   int(req.YokeeStationId),
		YokeeStationName: req.YokeeStationName,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdatePOI error: %w", err)
	}

	return &v1.UpdatePoiReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, err
}

// DeletePOI 删除POI
func (s *AdminService) DeletePoi(ctx context.Context, req *v1.DeletePoiRequest) (*v1.DeletePoiReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	poi, err := s.biz.GetPoi(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetPoi error: %w", err)

	} else if !util.InSlice(poi.ScenicAreaID, scenicAreaIDs) {
		return nil, s.toSvcErrf(ctx, "无景区权限")
	}

	err = s.biz.DeletePOI(ctx, int(req.Id), adm.ID, adm.Name)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeletePOI error: %w", err)
	}

	return &v1.DeletePoiReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// GetPOIList Poi列表
func (s *AdminService) ListPoi(ctx context.Context, req *v1.ListPoiRequest) (*v1.ListPoiReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, pois, err := s.biz.FindPOIList(ctx, &repo.FindPOIList{
		Name:          req.Name,
		Type:          int(req.Category),
		ScenicAreaIDs: scenicAreaIDs,
		Longitude:     req.Longitude,
		Latitude:      req.Latitude,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindPOIList error: %w", err)
	}

	var poilist []*v1.POI

	if len(pois) > 0 {

		fileIDMap := make(map[int]struct{})
		scenicAreaIDMap := make(map[int]struct{})
		for _, poi := range pois {
			for _, imgID := range poi.ImageIds {
				if imgID > 0 {
					fileIDMap[imgID] = struct{}{}
				}
			}

			if poi.AudioID > 0 {
				fileIDMap[poi.AudioID] = struct{}{}
			}

			if poi.VideoID > 0 {
				fileIDMap[poi.VideoID] = struct{}{}
			}

			if poi.ScenicAreaID > 0 {
				scenicAreaIDMap[poi.ScenicAreaID] = struct{}{}
			}
		}

		filesMap := make(map[int]string)
		if len(fileIDMap) > 0 {
			fileIDs := make([]int32, 0, len(fileIDMap))
			for k := range fileIDMap {
				fileIDs = append(fileIDs, int32(k))
			}

			reply, err := s.grpcc.FileStorageGrpc().GetFiles(ctx, &fileV1.GetFilesRequest{
				FileIds: fileIDs,
			})
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.FindFileListByIDs error: %w", err)
			}
			for _, file := range reply.Files {
				filesMap[int(file.Id)] = file.DownloadUrl
			}
		}

		scenicAreasMap := make(map[int]*ent.ScenicArea)
		if len(scenicAreaIDMap) > 0 {
			scenicAreaIDs := make([]int, 0, len(scenicAreaIDMap))
			for k := range scenicAreaIDMap {
				scenicAreaIDs = append(scenicAreaIDs, k)
			}

			scenicAreas, err := s.biz.FindScenicAreaListByIDs(ctx, scenicAreaIDs)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.FindScenicAreaListByIDs error: %w", err)
			}

			for _, scenicArea := range scenicAreas {
				scenicAreasMap[scenicArea.ID] = scenicArea
			}
		}

		for _, poi := range pois {
			var images []*v1.File
			if len(poi.ImageIds) > 0 {
				for _, imgID := range poi.ImageIds {
					if _, exists := filesMap[imgID]; exists {
						images = append(images, &v1.File{
							Id:  int32(imgID),
							Url: filesMap[imgID],
						})
					}
				}
			}

			var audio *v1.File
			if poi.AudioID > 0 {
				if _, exists := filesMap[poi.AudioID]; exists {
					audio = &v1.File{
						Id:  int32(poi.AudioID),
						Url: filesMap[poi.AudioID],
					}
				}
			}

			var video *v1.File
			if poi.VideoID > 0 {
				if _, exists := filesMap[poi.VideoID]; exists {
					video = &v1.File{
						Id:  int32(poi.VideoID),
						Url: filesMap[poi.VideoID],
					}
				}
			}

			var scenicAreaName string
			var scenicAreaLon, scenicAreaLat float64 = 116.41548, 39.908404
			if sc, exists := scenicAreasMap[poi.ScenicAreaID]; exists {
				scenicAreaName = sc.Name
				if sc.BdLon > 0 {
					scenicAreaLon = sc.BdLon
					scenicAreaLat = sc.BdLat
				}
			}

			pbpoi := &v1.POI{
				Id:                  int32(poi.ID),
				Name:                poi.Name,
				Category:            v1.POI_Type(poi.Type),
				ScenicAreaID:        int32(poi.ScenicAreaID),
				ScenicAreaName:      scenicAreaName,
				Longitude:           poi.BdLon,
				Latitude:            poi.BdLat,
				IntroText:           poi.IntroText,
				Images:              images,
				IntroAudio:          audio,
				IntroVideo:          video,
				BroadcastRadius:     int32(poi.BroadcastRadius),
				ParkingRadius:       int32(poi.ParkingRadius),
				ScenicAreaLongitude: scenicAreaLon,
				ScenicAreaLatitude:  scenicAreaLat,
				Level:               int32(poi.Level),
			}

			if poi.ExtendYokeeID != nil {
				poiExtendYokee, err := s.biz.GetPoiExtendYokee(ctx, *poi.ExtendYokeeID)
				if err != nil {
					return nil, s.toSvcErrf(ctx, "biz.GetPoiExtendYokee error: %w", err)
				}
				pbpoi.IsYokee = true
				pbpoi.YokeeStopId = int32(poiExtendYokee.YokeeStopID)
				pbpoi.YokeeStopName = poiExtendYokee.YokeeStopName
			}
			poilist = append(poilist, pbpoi)
		}
	}

	return &v1.ListPoiReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       poilist,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// ListCarOperateLog 获取用户车辆操作日志
func (s *AdminService) ListCarOperateLog(ctx context.Context, req *v1.ListCarOperateLogRequest) (*v1.ListCarOperateLogReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, logs, err := s.biz.FindCarOperateLogList(ctx, &repo.FindCarOperateLogList{
		CarID:         req.CarId,
		ScenicAreaIDs: scenicAreaIDs,
		User:          req.User,
		Ip:            req.Ip,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Remark:        req.Remark,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarOperateLogList error: %w", err)
	}

	var list []*v1.CarOperateLog
	for _, log := range logs {
		list = append(list, &v1.CarOperateLog{
			Id:            int32(log.ID),
			ScenicAreaId:  int32(log.ScenicAreaID),
			Client:        log.Origin,
			User:          strconv.Itoa(log.OriginUID),
			Ip:            log.OriginIP,
			OperateAction: log.OperateAction,
			OperateResult: log.OperateResult,
			DeviceId:      log.DeviceID,
			CarId:         int32(log.CarID),
			CarLongitude:  log.CarLongitude,
			CarLatitude:   log.CarLatitude,
			CarMileage:    log.CarMileage,
			CarSpeed:      log.CarSpeed,
			CarPower:      log.CarPower,
			CarStatus:     log.CarStatus,
			CreateTime:    formatTime(log.CreateTime, 0),
		})
	}

	return &v1.ListCarOperateLogReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CreateProfitReceiver 添加分润方
func (s *AdminService) CreateProfitReceiver(ctx context.Context, req *v1.CreateProfitReceiverRequest) (*v1.CreateProfitReceiverReply, error) {

	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param ScenicAreaId must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.ReceiverType != 1 && req.ReceiverType != 2 {
		return nil, s.toSvcErrf(ctx, "param receiver type error")
	}

	_, err = s.biz.CreateProfitReceiver(ctx, &ent.ProfitReceiver{
		ScenicAreaID:    scenicAreaID,
		Phone:           req.Phone,
		ReceiverType:    int(req.ReceiverType),
		ReceiverAccount: req.ReceiverAccount,
		ReceiverName:    req.ReceiverName,
		SharingRatio:    float64(req.SharingRatio),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateProfitReceiver error: %w", err)
	}

	return &v1.CreateProfitReceiverReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateProfitReceiver 编辑分润方
func (s *AdminService) UpdateProfitReceiver(ctx context.Context, req *v1.UpdateProfitReceiverRequest) (*v1.UpdateProfitReceiverReply, error) {

	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param ScenicAreaId must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	_, err = s.biz.UpdateProfitReceiver(ctx, &ent.ProfitReceiver{
		ID:              int(req.Id),
		ScenicAreaID:    scenicAreaID,
		Phone:           req.Phone,
		ReceiverType:    int(req.ReceiverType),
		ReceiverAccount: req.ReceiverAccount,
		ReceiverName:    req.ReceiverName,
		SharingRatio:    float64(req.SharingRatio),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateProfitReceiver error: %w", err)
	}

	return &v1.UpdateProfitReceiverReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteProfitReceiver 删除分润方
func (s *AdminService) DeleteProfitReceiver(ctx context.Context, req *v1.DeleteProfitReceiverRequest) (*v1.DeleteProfitReceiverReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	err = s.biz.DeleteProfitReceiver(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteProfitReceiver error: %w", err)
	}

	return &v1.DeleteProfitReceiverReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// GetProfitReceiverList 获取分润方列表
func (s *AdminService) GetProfitReceiverList(ctx context.Context, req *v1.GetProfitReceiverListRequest) (*v1.GetProfitReceiverListReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, list, err := s.biz.FindProfitReceiverList(ctx, &repo.GetProfitReceiverList{
		ScenicAreaIDs: scenicAreaIDs,
		Name:          req.ReceiverName,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindProfitReceiverList error: %w", err)
	}

	scenicAreas := make(map[int]*ent.ScenicArea)

	var receivers []*v1.ProfitReceiver
	for _, val := range list {
		if _, ok := scenicAreas[val.ScenicAreaID]; !ok {
			scenicArea, err := s.biz.GetScenicArea(ctx, val.ScenicAreaID)
			if err != nil {
				return nil, fmt.Errorf("biz.GetScenicArea error: %w", err)
			}
			scenicAreas[val.ScenicAreaID] = scenicArea
		}

		receivers = append(receivers, &v1.ProfitReceiver{
			Id:              int32(val.ID),
			ScenicAreaId:    int32(val.ScenicAreaID),
			ScenicAreaName:  scenicAreas[val.ScenicAreaID].Name,
			ReceiverName:    val.ReceiverName,
			Phone:           val.Phone,
			ReceiverType:    int32(val.ReceiverType),
			ReceiverAccount: val.ReceiverAccount,
			SharingRatio:    float32(val.SharingRatio),
			CreateTime:      formatTime(val.CreateTime, 0),
			UpdateTime:      formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetProfitReceiverListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       receivers,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetProfitReceiverList 获取流水明细列表
func (s *AdminService) GetPayTxBillList(ctx context.Context, req *v1.GetPayTxBillListRequest) (*v1.GetPayTxBillListReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, list, err := s.biz.FindPayTxBillList(ctx, &repo.GetPayTxBillList{
		TxID:          req.TxId,
		OrderNo:       req.OrderNo,
		ScenicAreaIDs: scenicAreaIDs,
		AccountName:   req.AccountName,
		TxType:        int(req.TxType),
		// TxChannel:      int(req.TxChannel),
		StartTime: int(req.StartTime),
		EndTime:   int(req.EndTime),
		Offset:    int(offset),
		Limit:     int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindProfitReceiverList error: %w", err)
	}

	var logs []*v1.PayTxLog
	for _, val := range list {
		logs = append(logs, &v1.PayTxLog{
			TxId:           val.TxID,
			OrderNo:        val.OrderNo,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			TxType:         int32(val.TxType),
			TxAmount:       fmt.Sprintf("%2f", float32(val.TxAmount)/100),
			TxAccount:      val.TxAccount,
			TxChannel:      int32(val.TxChannel),
			Remark:         val.Remark,
			CreateTime:     formatTime(val.CreateTime, 0),
		})
	}

	return &v1.GetPayTxBillListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       logs,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// GetProfitTxBillList 获取分润账单列表
func (s *AdminService) GetProfitTxBillList(ctx context.Context, req *v1.GetProfitTxBillListRequest) (*v1.GetProfitTxBillListReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, list, err := s.biz.FindPayTxBillList(ctx, &repo.GetPayTxBillList{
		TxID:          req.TxId,
		OrderNo:       req.OrderNo,
		ScenicAreaIDs: scenicAreaIDs,
		AccountName:   req.AccountName,
		TxType:        int(req.TxType),
		TxChannel:     int(fieldtype.BillTxChannel_Sharing),
		StartTime:     int(req.StartTime),
		EndTime:       int(req.EndTime),
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindProfitReceiverList error: %w", err)
	}

	var logs []*v1.PayTxLog
	for _, val := range list {
		logs = append(logs, &v1.PayTxLog{
			TxId:           val.TxID,
			OrderNo:        val.OrderNo,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			TxType:         int32(val.TxType),
			TxAmount:       fmt.Sprintf("%2f", float32(val.TxAmount)/100),
			TxAccount:      val.TxAccount,
			TxChannel:      int32(val.TxChannel),
			Remark:         val.Remark,
			CreateTime:     formatTime(val.CreateTime, 0),
		})
	}

	return &v1.GetProfitTxBillListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       logs,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CreateBillingStrategy 创建车辆计费策略
func (s *AdminService) CreateBillingStrategy(ctx context.Context, req *v1.CreateBillingStrategyRequest) (*v1.CreateBillingStrategyReply, error) {

	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param scenicAreaId must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	_, err = s.biz.GetBillingStrategy(ctx, int(scenicAreaID), int(req.ModelId))
	if err != nil {
		if !ent.IsNotFound(err) {
			return nil, s.toSvcErrf(ctx, "biz.GetBillingStrategy error: %w", err)
		}

	} else {
		return nil, s.toSvcErrf(ctx, "scenic area model strategy already exists")
	}

	var mainMode fieldtype.BillingStrategyMode
	switch req.MainMode {
	case 1:
		mainMode = fieldtype.BillingStrategyMode_Time
	case 2:
		mainMode = fieldtype.BillingStrategyMode_Mileage
	case 3:
		mainMode = fieldtype.BillingStrategyMode_Stop
	default:
		mainMode = fieldtype.BillingStrategyMode_Time
	}

	strategy, err := s.biz.CreateBillingStrategy(ctx, &biz.CreateBillingStrategy{
		Name:               req.Name,
		ScenicAreaId:       scenicAreaID,
		ModelId:            int(req.ModelId),
		MainMode:           int(mainMode),
		StartTimePrice:     int(req.StartTimePrice * 100),
		StartTimeUnit:      int(req.StartTimeUnit * 60),
		NormalTimePrice:    int(req.NormalTimePrice * 100),
		NormalTimeUnit:     int(req.NormalTimeUnit * 60),
		StartMileagePrice:  int(req.StartMileagePrice * 100),
		StartMileageUnit:   int(req.StartMileageUnit),
		NormalMileagePrice: int(req.NormalMileagePrice * 100),
		NormalMileageUnit:  int(req.NormalMileageUnit),
		CappedAmount:       int(req.DepoitAmount * 100),
		DepositAmount:      int(req.DepoitAmount * 100),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateBillingStrategy error: %w", err)
	}

	return &v1.CreateBillingStrategyReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    int32(strategy.ID),
	}, nil
}

// UpdateBillingStrategy 更新车辆计费策略
func (s *AdminService) UpdateBillingStrategy(ctx context.Context, req *v1.UpdateBillingStrategyRequest) (*v1.UpdateBillingStrategyReply, error) {
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param scenicAreaId must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	var mainMode fieldtype.BillingStrategyMode
	switch req.MainMode {
	case 1:
		mainMode = fieldtype.BillingStrategyMode_Time
	case 2:
		mainMode = fieldtype.BillingStrategyMode_Mileage
	case 3:
		mainMode = fieldtype.BillingStrategyMode_Stop
	default:
		mainMode = fieldtype.BillingStrategyMode_Time
	}

	err = s.biz.UpdateBillingStrategy(ctx, &biz.UpdateBillingStrategy{
		ID:                 int(req.Id),
		Name:               req.Name,
		ScenicAreaId:       scenicAreaID,
		ModelId:            int(req.ModelId),
		MainMode:           int(mainMode),
		StartTimePrice:     int(req.StartTimePrice * 100),
		StartTimeUnit:      int(req.StartTimeUnit * 60),
		NormalTimePrice:    int(req.NormalTimePrice * 100),
		NormalTimeUnit:     int(req.NormalTimeUnit * 60),
		StartMileagePrice:  int(req.StartMileagePrice * 100),
		StartMileageUnit:   int(req.StartMileageUnit),
		NormalMileagePrice: int(req.NormalMileagePrice * 100),
		NormalMileageUnit:  int(req.NormalMileageUnit),
		CappedAmount:       int(req.DepoitAmount * 100),
		DepositAmount:      int(req.DepoitAmount * 100),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateBillingStrategy error: %w", err)
	}

	return &v1.UpdateBillingStrategyReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteBillingStrategy 删除车辆计费策略
func (s *AdminService) DeleteBillingStrategy(ctx context.Context, req *v1.DeleteBillingStrategyRequest) (*v1.DeleteBillingStrategyReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	err = s.biz.DeleteBillingStrategy(ctx, int(req.Id), scenicAreaIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteBillingStrategy")
	}

	return &v1.DeleteBillingStrategyReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// GetBillingStrategyList 获取车辆计费策略列表
func (s *AdminService) GetBillingStrategyList(ctx context.Context, req *v1.GetBillingStrategyListRequest) (*v1.GetBillingStrategyListReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, strategies, err := s.biz.GetBillingStrategyList(ctx, &repo.GetBillingStrategyList{
		Name:          req.Name,
		ScenicAreaIDs: scenicAreaIDs,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetBillingStrategyList error: %w", err)
	}

	var list []*v1.BillingStrategy
	for _, val := range strategies {

		list = append(list, &v1.BillingStrategy{
			Id:                 int32(val.ID),
			Name:               val.Name,
			ScenicAreaId:       int32(val.ScenicAreaId),
			ScenicAreaName:     val.ScenicAreaName,
			ModelId:            int32(val.ModelId),
			ModelName:          val.ModelName,
			MainMode:           int32(val.MainMode),
			StartTimePrice:     val.StartTimePrice / 100,
			StartTimeUnit:      int32(val.StartTimeUnit / 60),
			NormalTimePrice:    val.NormalTimePrice / 100,
			NormalTimeUnit:     int32(val.NormalTimeUnit / 60),
			StartMileagePrice:  val.StartMileagePrice / 100,
			StartMileageUnit:   int32(val.StartMileageUnit),
			NormalMileagePrice: val.NormalMileagePrice / 100,
			NormalMileageUnit:  int32(val.NormalMileageUnit),
			CappedDayPrice:     val.DepositAmount / 100,
			DepoitAmount:       val.DepositAmount / 100,
			CreateTime:         formatTime(val.CreateTime, 0),
			UpdateTime:         formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetBillingStrategyListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CreateScenicAreaMap 添加景区地图
func (s *AdminService) CreateScenicAreaMap(ctx context.Context, req *v1.CreateScenicAreaMapRequest) (*v1.CreateScenicAreaMapReply, error) {
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.Name == "" {
		return nil, s.toSvcErrf(ctx, "参数 name 缺失")
	}
	if req.BaseMap == nil || req.BaseMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 BaseMap 不能为空")
	}
	if req.RoutingMap == nil || req.RoutingMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 RoutingMap 不能为空")
	}
	if req.SimMap == nil || req.SimMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 SimMap 不能为空")
	}
	if req.FenceMap == nil || req.FenceMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 FenceMap 不能为空")
	}

	_, err = s.biz.CreateScenicAreaMap(ctx, repo.CreateScenicAreaMap{
		ScenicAreaID:     scenicAreaID,
		Name:             req.Name,
		BaseMapFileID:    int(req.BaseMap.Id),
		RoutingMapFileID: int(req.RoutingMap.Id),
		SimMapFileID:     int(req.SimMap.Id),
		FenceMapFileID:   int(req.FenceMap.Id),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateScenicAreaMap error: %w", err)
	}

	return &v1.CreateScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// UpdateScenicAreaMap 更新景区地图
func (s *AdminService) UpdateScenicAreaMap(ctx context.Context, req *v1.UpdateScenicAreaMapRequest) (*v1.UpdateScenicAreaMapReply, error) {

	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.Name == "" {
		return nil, s.toSvcErrf(ctx, "参数 name 缺失")
	}
	if req.BaseMap == nil || req.BaseMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 BaseMap 不能为空")
	}
	if req.RoutingMap == nil || req.RoutingMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 RoutingMap 不能为空")
	}
	if req.SimMap == nil || req.SimMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 SimMap 不能为空")
	}
	if req.FenceMap == nil || req.FenceMap.Id <= 0 {
		return nil, s.toSvcErrf(ctx, "参数 FenceMap 不能为空")
	}

	var necoord, swcoord string
	caruiMapId := int(0)
	if req.CaruiMap != nil {
		if req.CaruiMap.Id <= 0 {
			return nil, s.toSvcErrf(ctx, "参数 CaruiMap 不能为空")
		}
		caruiMapId = int(req.CaruiMap.Id)

		lonRegexp := regexp.MustCompile(`^[\-\+]?(0?\d{1,2}\.\d{1,15}|1[0-7]?\d{1}\.\d{1,15}|180\.0{1,15})$`)
		latRegexp := regexp.MustCompile(`^[\-\+]?([0-8]?\d{1}\.\d{1,15}|90\.0{1,15})$`)

		necoordArr := strings.Split(req.CaruiNeCoord, ",")
		if len(necoordArr) != 2 {
			return nil, s.toSvcErrf(ctx, "参数 CaruiNeCoord 错误")
		}
		if !lonRegexp.MatchString(strings.TrimSpace(necoordArr[0])) || !latRegexp.MatchString(strings.TrimSpace(necoordArr[1])) {
			return nil, s.toSvcErrf(ctx, "参数 CaruiNeCoord 错误1")
		}
		necoord = strings.TrimSpace(necoordArr[0]) + "," + strings.TrimSpace(necoordArr[1])

		swcoordArr := strings.Split(req.CaruiSwCoord, ",")
		if len(swcoordArr) != 2 {
			return nil, s.toSvcErrf(ctx, "参数 CaruiSwCoord 错误")
		}
		if !lonRegexp.MatchString(strings.TrimSpace(swcoordArr[0])) || !latRegexp.MatchString(strings.TrimSpace(swcoordArr[1])) {
			return nil, s.toSvcErrf(ctx, "参数 CaruiSwCoord 错误1")
		}
		swcoord = strings.TrimSpace(swcoordArr[0]) + "," + strings.TrimSpace(swcoordArr[1])
	}

	err = s.biz.UpdateScenicAreaMap(ctx, repo.UpdateScenicAreaMap{
		ScenicAreaID:     scenicAreaID,
		Name:             req.Name,
		BaseMapFileID:    int(req.BaseMap.Id),
		RoutingMapFileID: int(req.RoutingMap.Id),
		SimMapFileID:     int(req.SimMap.Id),
		FenceMapFileID:   int(req.FenceMap.Id),
		CaruiMapFileID:   caruiMapId,
		CaruiNeCoord:     necoord,
		CaruiSwCoord:     swcoord,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateScenicAreaMap error: %w", err)
	}

	return &v1.UpdateScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// DeleteScenicAreaMap 删除景区地图
func (s *AdminService) DeleteScenicAreaMap(ctx context.Context, req *v1.DeleteScenicAreaMapRequest) (*v1.DeleteScenicAreaMapReply, error) {
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	err = s.biz.DeleteScenicAreaMap(ctx, scenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateScenicAreaMap error: %w", err)
	}

	return &v1.DeleteScenicAreaMapReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListScenicAreaMap 获取景区地图列表
func (s *AdminService) ListScenicAreaMap(ctx context.Context, req *v1.ListScenicAreaMapRequest) (*v1.ListScenicAreaMapReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, maps, err := s.biz.ListScenicAreaMap(ctx, &repo.ListScenicAreaMap{
		Name:          req.Name,
		ScenicAreaIDs: scenicAreaIDs,
		StartTime:     int(req.StartTime),
		EntTime:       int(req.EndTime),
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.ListScenicAreaMap error: %w", err)
	}

	var list []*v1.ScenicAreaMap
	for _, val := range maps {
		list = append(list, &v1.ScenicAreaMap{
			Id:             int32(val.ID),
			Name:           val.Name,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			BaseMap: &v1.File{
				Id:  int32(val.BaseMapFileID),
				Url: val.BaseMapFileUrl,
			},
			RoutingMap: &v1.File{
				Id:  int32(val.RoutingMapFileID),
				Url: val.RoutingMapFileUrl,
			},
			SimMap: &v1.File{
				Id:  int32(val.SimMapFileID),
				Url: val.SimMapFileUrl,
			},
			FenceMap: &v1.File{
				Id:  int32(val.FenceMapFileID),
				Url: val.FenceMapFileUrl,
			},
			CaruiMap: &v1.File{
				Id:  int32(val.CaruiMapFileID),
				Url: val.CaruiMapFileUrl,
			},
			CaruiNeCoord: val.CaruiNeCoord,
			CaruiSwCoord: val.CaruiSwCoord,
			CreateTime:   formatTime(val.CreateTime, 0),
			UpdateTime:   formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.ListScenicAreaMapReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// ListUser 微信用户列表
func (s *AdminService) ListUser(ctx context.Context, req *v1.ListUserRequest) (*v1.ListUserReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, users, err := s.biz.GetUserList(ctx, &repo.GetUserList{
		ScenicAreaIDs: scenicAreaIDs,
		UserOrigin:    fieldtype.UserOrigin_WxApplet,
		Keywords:      req.Keywords,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.ListUser error: %w", err)
	}

	var list []*v1.WxUser
	for _, val := range users {
		list = append(list, &v1.WxUser{
			Id:             int32(val.ID),
			Openid:         val.OpenID,
			Nickname:       val.Nickname,
			AvatarUrl:      val.AvatarURL,
			Phone:          val.Phone,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			UserCls:        int32(val.UserCls),
			CreateTime:     formatTime(val.CreateTime, 0),
		})
	}

	return &v1.ListUserReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) AddAppUser(ctx context.Context, req *v1.AddAppUserRequest) (*v1.AddAppUserReply, error) {
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.Username == "" || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "username or password is empty"))
	}

	_, err = s.biz.CreateAppUser(ctx, scenicAreaID, req.Username, req.Password)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateAppUser error: %w", err)
	}

	return &v1.AddAppUserReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetAppUserList(ctx context.Context, req *v1.GetAppUserListRequest) (*v1.GetAppUserListReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, users, err := s.biz.GetUserList(ctx, &repo.GetUserList{
		ScenicAreaIDs: scenicAreaIDs,
		UserOrigin:    fieldtype.UserOrigin_App,
		Keywords:      req.Keywords,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.ListUser error: %w", err)
	}

	var list []*v1.AppUser
	for _, val := range users {
		list = append(list, &v1.AppUser{
			Id:             int32(val.ID),
			Username:       util.FromPtr(val.Username),
			Phone:          val.Phone,
			ScenicAreaId:   int32(val.ScenicAreaID),
			ScenicAreaName: val.ScenicAreaName,
			UserCls:        int32(val.UserCls),
			CreateTime:     formatTime(val.CreateTime, 0),
		})
	}

	return &v1.GetAppUserListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) UpdateAppUserPassword(ctx context.Context, req *v1.UpdateUserPasswordRequest) (*v1.UpdateUserPasswordReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, 0)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "adminScenicAreaIDs error: %w", err)
	}

	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id must > 0"))
	}
	if req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "password is empty"))
	}

	_, err = s.biz.UpdateAppUserPassword(ctx, &repo.UpdateAppUserPassword{
		ScenicAreaIDs: scenicAreaIDs,
		ID:            int(req.Id),
		Password:      req.Password,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateAppUserPassword error: %w", err)
	}

	return &v1.UpdateUserPasswordReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) ListOrder(ctx context.Context, req *v1.ListOrderRequest) (*v1.ListOrderReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	orderCli, err := s.grpcc.CarOrderClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.CarOrderClient error: %w", err)
	}

	var orderStates []int32
	if req.OrderState >= 0 {
		orderStates = append(orderStates, int32(req.OrderState))
	}
	var depositState int32
	if req.DepositState >= 0 {
		depositState = req.DepositState
	}

	reply, err := orderCli.GetOrderList(ctx, &orderV1.GetOrderListRequest{
		ScenicAreaIds: util.IntTSlice[int32](scenicAreaIDs),
		OrderNo:       req.OrderNo,
		UserId:        0,
		Nickname:      req.Nickname,
		Phone:         req.Phone,
		CarId:         0,
		DeviceId:      "",
		CarName:       "",
		OrderStates:   orderStates,
		DepositState:  depositState,
		PageNo:        int32(req.PageNo),
		PageSize:      int32(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.GetOrderList error: %w", err)
	}

	var list []*v1.Order
	for _, order := range reply.Orders {
		list = append(list, &v1.Order{
			Id:                int32(order.Id),
			OrderNo:           order.OrderNo,
			ScenicAreaId:      int32(order.ScenicAreaId),
			ScenicAreaName:    order.ScenicAreaName,
			UserId:            int32(order.UserId),
			Nickname:          order.Nickname,
			Phone:             order.Phone,
			CarId:             int32(order.CarId),
			CarName:           order.CarName,
			CarLicensePlate:   order.CarLicensePlate,
			CarPosition:       "",
			ModelId:           int32(order.ModelId),
			ModelName:         order.ModelName,
			OrderTimeSecond:   float32(order.UseTimeSecond),
			OrderMileageMeter: float32(order.UseMileageMeter),
			DepositAmount:     float32(order.DepositAmount) / 100,
			RefundAmount:      float32(order.RefundedAmount) / 100,
			OrderAmount:       float32(order.OrderAmount) / 100,
			DepositState:      int32(order.DepositState),
			RefundState:       int32(order.RefundState),
			OrderState:        int32(order.OrderState),
			EmergencyState:    int32(order.EmergencyState),
			Remark:            order.Remark,
			FinishTime:        util.FormatTime(util.ToTime(order.FinishTime), 0),
			CreateTime:        util.FormatTime(util.ToTime(order.CreateTime), 0),
			UpdateTime:        util.FormatTime(util.ToTime(order.UpdateTime), 0),
		})
	}

	return &v1.ListOrderReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(reply.TotalCount) / float64(req.PageSize))),
		TotalCount: int32(reply.TotalCount),
	}, nil
}

// FinishOrder 完成订单
func (s *AdminService) FinishOrder(ctx context.Context, req *v1.FinishOrderRequest) (*v1.FinishOrderReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOrderGrpc().FinishOrder(ctxg, &orderV1.FinishOrderRequest{
		OrderId: req.OrderId,
		Remark:  "管理员结束订单",
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.FinishOrder error: %w", err)
	}

	return &v1.FinishOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CancelOrder 取消订单
func (s *AdminService) CancelOrder(ctx context.Context, req *v1.CancelOrderRequest) (*v1.CancelOrderReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOrderGrpc().CancelOrder(ctxg, &orderV1.CancelOrderRequest{
		OrderId: req.OrderId,
		Reason:  "管理员取消订单",
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CancelOrder error: %w", err)
	}

	return &v1.CancelOrderReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// CancelOrderEmergency 取消订单紧急呼叫
func (s *AdminService) CancelOrderEmergency(ctx context.Context, req *v1.CancelOrderEmergencyRequest) (*v1.CancelOrderEmergencyReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	ctxg := s.operatorContext(ctx, adm.ID)
	_, err := s.grpcc.CarOrderGrpc().CancelSOSEvent(ctxg, &orderV1.CancelSOSEventRequest{
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.CancelSOSEvent error: %w", err)
	}

	return &v1.CancelOrderEmergencyReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// GetSystemConfigs 获取系统配置
func (s *AdminService) GetSystemConfigs(ctx context.Context, req *v1.GetSystemConfigsRequest) (*v1.GetSystemConfigsReply, error) {
	list, err := s.biz.FindSystemConfigs(ctx, &repo.FindSystemConfigs{
		GroupName: req.GroupName,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindSystemConfigs error: %w", err)
	}

	configs := make(map[string]string, 0)
	for _, val := range list {
		configs[val.Key] = val.Value
	}

	return &v1.GetSystemConfigsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Configs: configs,
	}, nil
}

// UpdateSystemConfigs 更新系统配置
func (s *AdminService) UpdateSystemConfigs(ctx context.Context, req *v1.UpdateSystemConfigsRequest) (*v1.UpdateSystemConfigsReply, error) {
	err := s.biz.UpdateSystemConfigs(ctx, &repo.UpdateSystemConfigs{
		GroupName: req.GroupName,
		Configs:   req.Configs,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateSystemConfigs error: %w", err)
	}

	return &v1.UpdateSystemConfigsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

// ListCarMonitor 车辆监控列表
func (s *AdminService) ListCarMonitor(ctx context.Context, req *v1.ListCarMonitorRequest) (*v1.ListCarMonitorReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, cars, err := s.biz.FindCarMonitorList(ctx, &repo.FindCarMonitorList{
		CarName:       req.CarName,
		DeviceId:      req.DeviceId,
		LicensePlate:  req.LicensePlate,
		ScenicAreaIDs: scenicAreaIDs,
		ModelId:       int(req.ModelId),
		State:         int(req.State),
		UseState:      int(req.UseState),
		DrivingState:  int(req.DrivingState),
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.FindCarMonitorList error: %w", err)
	}

	var list []*v1.Car
	for _, val := range cars {
		currTimeMintue := 0
		currMileageMeter := 0
		if val.TotalOrderCount > 0 {
			currTimeMintue = val.TotalOrderTime / 60 / val.TotalOrderCount
			currMileageMeter = val.TotalOrderMileage / val.TotalOrderCount
		}

		isOnline := -1
		if time.Since(val.AliveTime) < 2*time.Second {
			isOnline = 1
		}

		list = append(list, &v1.Car{
			Id:               int32(val.ID),
			CarName:          val.CarName,
			DeviceId:         val.DeviceID,
			ModelId:          int32(val.ModelID),
			ModelName:        val.ModelName,
			ScenicAreaId:     int32(val.ScenicAreaID),
			ScenicAreaName:   val.ScenicAreaName,
			LicensePlate:     val.LicensePlate,
			Passengers:       int32(val.Passengers),
			State:            int32(val.State),
			UseState:         int32(val.UseState),
			DrivingState:     int32(val.DrivingState),
			BindingOrderId:   int32(val.UseOrderID),
			CurrPosition:     "",
			CurrPositionDesc: "",
			CurrMileageMeter: int32(currMileageMeter),
			CurrTimeMintue:   int32(currTimeMintue),
			// todo: 数据有问题
			TotalMileageMeter: int32(val.TotalOrderMileage),
			TotalTimeMintue:   int32(val.TotalOrderTime / 60),
			PowerRemaining:    int32(val.PowerRemaining),
			ErrorCount:        int32(val.ErrorCount),
			ErrorMessage:      val.ErrorMessage,
			IsOnline:          int32(isOnline),
			UpdateTime:        formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.ListCarMonitorReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

// CreateMapSnapshot 创建地图快照
func (s *AdminService) CreateMapVersion(ctx context.Context, req *v1.CreateMapVersionRequest) (*v1.CreateMapVersionReply, error) {
	mapCli, err := s.grpcc.ParkMapClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.ParkMapClient error: %w", err)
	}
	_, err = mapCli.CreateMapVersion(ctx, &parkmapV1.CreateMapVersionRequest{
		ScenicAreaId: req.ScenicAreaId,
		Name:         req.Name,
		Remark:       req.Remark,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "mapCli.CreateMapVersion error: %w", err)
	}
	return &v1.CreateMapVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, err
}

// ListMapSnapshots 地图快照列表
func (s *AdminService) ListMapVersions(ctx context.Context, req *v1.ListMapVersionsRequest) (*v1.ListMapVersionsReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	mapCli, err := s.grpcc.ParkMapClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.ParkMapClient error: %w", err)
	}

	// scenicAreaIDs, req.Name, int(offset), int(req.PageSize)
	reply, err := mapCli.GetMapVersions(ctx, &parkmapV1.GetMapVersionsRequest{
		ScenicAreaIds: util.IntTSlice[int32](scenicAreaIDs),
		Name:          req.Name,
		Offset:        int32(offset),
		Limit:         int32(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetMapVersions error: %w", err)
	}

	var list []*v1.MapVersion
	for _, val := range reply.MapVersions {
		scenicArea, err := s.biz.GetScenicArea(ctx, int(val.ScenicAreaId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
		}

		list = append(list, &v1.MapVersion{
			Id:             int32(val.Id),
			Version:        val.Version,
			Name:           val.Name,
			Remark:         val.Remark,
			ScenicAreaId:   int32(scenicArea.ID),
			ScenicAreaName: scenicArea.Name,
			CreateTime:     util.FormatTime(util.ToTime(val.CreateTime), 0),
			UpdateTime:     util.FormatTime(util.ToTime(val.UpdateTime), 0),
		})
	}

	return &v1.ListMapVersionsReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(reply.TotalCount) / float64(req.PageSize))),
		TotalCount: int32(reply.TotalCount),
	}, nil
}

// SendMapVersion 发送版本信息
func (s *AdminService) SendMapVersion(ctx context.Context, req *v1.SendMapVersionRequest) (*v1.SendMapVersionReply, error) {

	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param scenicAreaId must > 0"))
	}

	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	mapCli, err := s.grpcc.ParkMapClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.ParkMapClient error: %w", err)
	}

	_, err = mapCli.GetVersionMap(ctx, &parkmapV1.GetVersionMapRequest{
		ScenicAreaId: int32(scenicAreaID),
		Version:      req.Version,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "mbiz.GetMapVersion error: %w", err)
	}

	carIDs := util.IntSlice(req.CarId)
	if req.ModelId > 0 {
		cids, err := s.biz.GetScenicAreaCarIDs(ctx, scenicAreaID, int(req.ModelId))
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetScenicAreaCarIDs error: %w", err)
		}

		carIDs = append(carIDs, cids...)
	}

	if len(carIDs) == 0 {
		return nil, s.toSvcErrf(ctx, "no car send map version")
	}

	cars, err := s.biz.FindCarsListByIds(ctx, carIDs, scenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.SendMapVersion error: %w", err)
	}

	if len(cars) == 0 {
		return nil, s.toSvcErrf(ctx, "没有找到车辆")
	}

	mapManifest, err := mapCli.GetVersionMap(ctx, &parkmapV1.GetVersionMapRequest{
		ScenicAreaId: int32(scenicAreaID),
		Version:      req.Version,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "mbiz.GetVersionMap error: %w", err)
	}

	mapManifestBs, err := proto.Marshal(mapManifest.MapManifest)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "proto.Marshal error: %w", err)
	}

	carctlCli, err := s.grpcc.CarControlClient(ctx)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "svccli.CarControlClient error: %w", err)
	}
	ctxg := s.operatorContext(ctx, adm.ID)

	var failCars []string
	for _, car := range cars {
		err = s.biz.UpdateCarNextMapVersion(ctx, car.ID, req.Version)
		if err != nil {
			s.log.Errorf("UpdateCarNextMapVersion error: %s", err.Error())
			failCars = append(failCars, car.CarName)

		} else {
			_, err = carctlCli.AdminUpdateMapVersion(ctxg, &zzzV1.AdminUpdateMapVersionRequest{
				DeviceId: car.DeviceID,
				Data: &zzzV1.AdminUpdateMapVersionRequest_Data{
					MapManifest: mapManifestBs,
				},
			})
			if err != nil {
				s.log.Errorf("AdminUpdateMapVersion error: %s", err.Error())
				failCars = append(failCars, car.CarName)
			}
		}
	}

	if len(failCars) > 0 {
		return nil, s.toSvcErrf(ctx, "有%d辆车(%s)发送失败", len(failCars), strings.Join(failCars, ","))
	}

	return &v1.SendMapVersionReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) ListFeedback(ctx context.Context, req *v1.ListFeedbackRequest) (*v1.ListFeedbackReply, error) {
	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	var startTime, endTime time.Time
	if req.StartTime > 0 {
		startTime = time.Unix(req.StartTime, 0)
	}
	if req.EndTime > 0 {
		endTime = time.Unix(req.EndTime, 0)
	}

	total, feedbacks, err := s.biz.GetFeedbackList(ctx, &biz.GetFeedbackList{
		Nickname:      req.Nickname,
		ScenicAreaIDs: scenicAreaIDs,
		StartTime:     startTime,
		EntTime:       endTime,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetFeedbackList error: %w", err)
	}

	var list []*v1.Feedback
	for _, feedback := range feedbacks {
		list = append(list, &v1.Feedback{
			Id:             int32(feedback.ID),
			Nickname:       feedback.Nickname,
			Phone:          feedback.Phone,
			ScenicAreaId:   int32(feedback.ScenicAreaID),
			ScenicAreaName: feedback.ScenicAreaName,
			Content:        feedback.Content,
			CreateTime:     feedback.CreateTime.Format(time.DateTime),
		})
	}

	return &v1.ListFeedbackReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) ScenicAreaCarsModels(ctx context.Context, req *v1.ScenicAreaCarsModelsRequest) (*v1.ScenicAreaCarsModelsReply, error) {

	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param scenicAreaId must > 0"))
	}

	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	modelIDs, err := s.biz.GetScenicAreaCarModelIDs(ctx, scenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "get scenicarea car model ids error: %w", err)
	}

	if len(modelIDs) == 0 {
		return &v1.ScenicAreaCarsModelsReply{
			Code:    SuccessCode,
			Message: SuccessOperate,
			Data:    []*v1.CarsModels{},
		}, nil
	}

	models, err := s.biz.FindCarsModelsListByIds(ctx, modelIDs)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "find car models error: %w", err)
	}

	var list []*v1.CarsModels
	for _, model := range models {
		list = append(list, &v1.CarsModels{
			Id:          int32(model.ID),
			ModelName:   model.ModelName,
			ModelRemark: model.ModelRemark,
		})
	}

	return &v1.ScenicAreaCarsModelsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

func (s *AdminService) validateAdminScenicAreaID(ctx context.Context, scenicAreaID int) (int, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return 0, fmt.Errorf("from adminer context error")
	}
	if scenicAreaID < 0 {
		return 0, fmt.Errorf("参数 scenicAreaId 不能小于0")

	} else if len(adm.ScenicAreaIDs) == 0 || adm.IsSuper {
		return scenicAreaID, nil

	} else if !util.InSlice(scenicAreaID, adm.ScenicAreaIDs) {
		return 0, fmt.Errorf("无景区权限")
	}

	return scenicAreaID, nil
}

func (s *AdminService) getAdminScenicAreaIDs(ctx context.Context, scenicAreaID int) ([]int, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, fmt.Errorf("from adminer context error")
	}

	if scenicAreaID < 0 {
		return nil, fmt.Errorf("参数 scenicAreaId 不能小于0")

	} else if scenicAreaID > 0 {
		if adm.IsSuper || len(adm.ScenicAreaIDs) == 0 || util.InSlice(scenicAreaID, adm.ScenicAreaIDs) {
			return []int{scenicAreaID}, nil
		}
		return nil, fmt.Errorf("无景区权限")
	}

	if len(adm.ScenicAreaIDs) == 0 || adm.IsSuper {
		return nil, nil
	}

	return adm.ScenicAreaIDs, nil
}

func (s *AdminService) GetFile(ctx context.Context, fileId int32) (*fileV1.File, error) {

	file, err := s.grpcc.FileStorageGrpc().GetFile(ctx, &fileV1.GetFileRequest{
		FileId: fileId,
	})
	if err != nil {
		return nil, fmt.Errorf("fileCli.GetFile error: %w", err)
	}

	return file, nil
}

func (s *AdminService) AccessLog(key string, alog string) {
	s.log.Infow(key, alog)
}

func (s *AdminService) operatorContext(ctx context.Context, userId int) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_ADMIN,
		Role:     zzzV1.Operator_ROLE_ADMIN,
		UserId:   int32(userId),
		ClientIp: util.IgnoreError(util.ClientIP(ctx)),
	})
}

func (s *AdminService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *AdminService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToHttpServiceError(err)
}
