package middleware

import (
	"net/http"
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
)

func Filter() khttp.FilterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 注入Header
			r.Header.Add("X-Real-IP", strings.Split(r.RemoteAddr, ":")[0])
			r.Header.Add("Request-Method", r.Method)
			next.ServeHTTP(w, r)
		})
	}
}

func FilterCors() khttp.FilterFunc {
	return handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}),
		handlers.AllowedHeaders([]string{
			"X-Requested-With",
			"Authorization",
			"Content-Type",
			"Content-Length",
			"Access-Control-Allow-Credentials",
			"User-Agent",
			"Token",
			"Access-Token",
			"Custom-Header",
			"Ngrok-Skip-Browser-Warning",
		}),
	)
}
