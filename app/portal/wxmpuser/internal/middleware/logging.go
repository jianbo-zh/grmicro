package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"grmicro/app/portal/wxmpuser/internal/service"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

var (
	sensitiveWords = []string{"password", "token"}
	_swmap_        = make(map[string]string)
)

func init() {
	for _, v := range sensitiveWords {
		_swmap_[v] = "****"
	}
}

func AppletLogging(svc *service.AppletService) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			startTime := time.Now()
			eventID := startTime.UnixMilli()

			if tr, ok := transport.FromServerContext(ctx); ok {
				method := tr.RequestHeader().Get("Request-Method")
				ip := tr.RequestHeader().Get("X-Real-IP")
				token := tr.RequestHeader().Get("Token")
				action := strings.TrimPrefix(tr.Operation(), "/applet.v1.Applet/")

				userID := 0
				if user, _ := svc.ValidateToken(ctx); user != nil {
					userID = user.ID
				}

				content := fmt.Sprintf("%v", req)
				if len(content) > 250 {
					content = content[0:250]
				}

				reqBs, _ := json.Marshal(map[string]any{
					"event_id": eventID,
					"method":   method,
					"action":   action,
					"ip":       ip,
					"token":    token,
					"user_id":  userID,
					"time":     startTime,
					"data":     content,
				})

				svc.AccessLog("request", string(reqBs))
			}

			reply, err = handler(ctx, req)

			respBs, _ := json.Marshal(map[string]any{
				"event_id":   eventID,
				"spend_time": time.Since(startTime).Milliseconds(),
				"data":       reply,
				"error":      err,
			})
			svc.AccessLog("response", string(respBs))
			return
		}
	}
}

func dataMasking(m map[string]any, r map[string]string) {
	for k, v := range m {
		switch rv := v.(type) {
		case string:
			if _, e := r[k]; e {
				m[k] = r[k]
			}
		case map[string]string:
			for k2 := range rv {
				if _, e := r[k2]; e {
					rv[k2] = r[k2]
				}
			}
			m[k] = rv
		case map[string]any:
			dataMasking(rv, r)
			m[k] = rv
		}
	}
}
