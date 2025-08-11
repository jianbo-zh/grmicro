package job

import (
	"grmicro/app/task/crontask/internal/job/cronjob"
	"grmicro/app/task/crontask/internal/job/taskjob"

	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	taskjob.NewTaskJob,
	cronjob.NewCronJob,
)
