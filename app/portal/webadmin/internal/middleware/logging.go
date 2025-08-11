package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"grmicro/app/portal/webadmin/internal/service"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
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

func AdminLogging(svc *service.AdminService) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			startTime := time.Now()
			eventID := startTime.UnixMilli()

			if tr, ok := transport.FromServerContext(ctx); ok {
				ip := tr.RequestHeader().Get("X-Real-IP")
				token := tr.RequestHeader().Get("Token")
				method := tr.RequestHeader().Get("Request-Method")
				operation := tr.Operation()

				userID := 0
				user, _ := svc.ValidateToken(ctx, false)
				if user != nil {
					userID = user.ID
				}

				action := strings.TrimPrefix(operation, "/admin.v1.Admin/")

				var content string
				if rr, ok := req.(proto.Message); ok {
					bs, err := protojson.Marshal(rr)
					if err != nil {
						return nil, err
					}

					var amap map[string]any
					if err = json.Unmarshal(bs, &amap); err != nil {
						return nil, fmt.Errorf("json.Unmarshal error:%w", err)
					}

					dataMasking(amap, _swmap_)

					bs1, err := json.Marshal(amap)
					if err != nil {
						return nil, fmt.Errorf("json.Marshal error: %w", err)
					}

					content = string(bs1)
					if len(content) > 250 {
						content = content[:250]
					}
				}

				if method != http.MethodGet {
					defer func() {
						go svc.RecordSystemLog(user, ip, action, content, err, startTime)
					}()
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
