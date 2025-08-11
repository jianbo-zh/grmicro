package middleware

import (
	"context"
	"slices"
	"strings"

	"grmicro/pkg/libs/errc"

	webadminV1 "grmicro/pkg/pb/portal/webadmin/v1"

	"github.com/go-kratos/kratos/v2/log"

	"grmicro/app/portal/webadmin/internal/service"

	"github.com/go-kratos/kratos/v2/errors"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// 不需要登录接口
var WhitelistOperations = []string{
	webadminV1.OperationAdminLogin,
	webadminV1.OperationAdminLogout,
}

// 只需要登录不用授权的接口
var CommonOperations = []string{
	webadminV1.OperationAdminGetAdmin,
	webadminV1.OperationAdminUpdatePassword,
	webadminV1.OperationAdminUploadFile,
	webadminV1.OperationAdminGetMenuList,
	webadminV1.OperationAdminSystemAccess,
	webadminV1.OperationAdminGetServiceConfigCategories,
	webadminV1.OperationAdminGetCarVersions,
	webadminV1.OperationAdminListScenicArea,
}

func IsWhitelistOperation(opr string) bool {
	return slices.Contains(WhitelistOperations, opr)
}

func IsCommonOperation(opr string) bool {
	return slices.Contains(CommonOperations, opr)
}

type Adminer struct {
	ID            int
	IsSuper       bool
	ScenicAreaIDs []int
}

func (a *Adminer) GetScenicAreaIDs() []int {
	if a.IsSuper {
		return nil
	}
	return a.ScenicAreaIDs
}

// 自定义中间件
func AuthAdmin(svc *service.AdminService, logger log.Logger) middleware.Middleware {

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {

			ts, _ := transport.FromServerContext(ctx)
			operation := ts.Operation()

			// 白名单检查
			if !IsWhitelistOperation(operation) {

				// 检查登录信息
				adm, err := svc.ValidateToken(ctx, true)
				if err != nil {
					return nil, errc.ToHttpServiceError(err)
				}

				// 获取账号信息
				adminAccess, accessCodes, err := svc.AdminAccess(ctx, adm.ID)
				if err != nil {
					return nil, errc.ToHttpServiceError(err)
				}

				// 检查授权信息（非超管和非公共Api）
				if !adminAccess.IsSuper && !IsCommonOperation(operation) {
					action := string(operation[strings.LastIndex(operation, "/")+1:])

					if !slices.Contains(accessCodes, action) {
						return nil, errors.New(403, "NO_AUTH", "无权限")
					}
				}

				ctx = service.NewAdminerContext(ctx, adminAccess)
			}

			return handler(ctx, req)
		}
	}
}

// extractServiceName 从完整的 RPC 方法名中提取服务名
func extractServiceName(operation string) string {
	// 去掉开头和结尾的斜杠
	operation = strings.Trim(operation, "/")
	// 分割方法名获取服务部分
	parts := strings.Split(operation, "/")
	if len(parts) < 2 {
		return "" // 不是一个有效的 RPC 方法名
	}
	// 返回服务名
	return parts[0]
}
