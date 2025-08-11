package varc

// 这些变量会在构建时通过 -ldflags 进行注入
// 例如: -X grmicro/pkg/libs/varc.BuildEnv=prod
// 保持默认值便于本地未注入时识别
var (
	BuildEnv    = "dev"
	BuildCommit = ""
	BuildDate   = ""
	Version     = "dev"
)

// Info 返回简洁版本信息
func Info() string {
	return "version=" + Version + " env=" + BuildEnv + " commit=" + BuildCommit + " date=" + BuildDate
}
