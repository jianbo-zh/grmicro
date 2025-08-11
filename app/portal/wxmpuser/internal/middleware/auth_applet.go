package middleware

import (
	"context"
	"strings"

	"grmicro/pkg/libs/errc"

	"github.com/go-kratos/kratos/v2/log"

	"grmicro/app/portal/wxmpuser/internal/service"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

var AppletWhiteList = []string{
	"Login",
	"WxNotify",
	"GetScenicAreas",
	"GetCars",
	"GetScenicAreaMap",
	"GetOperationPhones",
}

func InAppletWhiteList(module string) bool {
	for _, val := range AppletWhiteList {
		if module == val {
			return true
		}
	}
	return false
}

// 自定义中间件
func AuthApplet(svc *service.AppletService, logger log.Logger) middleware.Middleware {

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {

			ts, _ := transport.FromServerContext(ctx)
			rpcName := ts.Operation()
			service := extractServiceName(rpcName)

			switch service {
			case "applet.v1.Applet":
				module := strings.TrimPrefix(rpcName, "/applet.v1.Applet/")

				// 白名单检查
				if !InAppletWhiteList(module) {

					// 验证token信息
					_, err := svc.ValidateToken(ctx)
					if err != nil {
						return nil, errc.ToHttpServiceError(err)
					}
				}
			default:
				// fmt.Printf("Unknown service: %s\n", service)
				// 处理未知服务的逻辑
			}

			// fmt.Println("ts", ts.Operation())

			// // 在请求处理之前执行一些操作
			// fmt.Println("Before handling request")

			// 调用下一个中间件或最终的处理程序
			resp, err := handler(ctx, req)

			// // 在请求处理之后执行一些操作
			// fmt.Println("After handling request")

			// fmt.Println("resp: ", resp)
			// fmt.Println("resp error: ", err)

			return resp, err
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
