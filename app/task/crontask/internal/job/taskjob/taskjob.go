package taskjob

import (
	"context"
	"fmt"
	"grmicro/app/task/crontask/internal/biz"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type TaskJob struct {
	biz *biz.TaskBiz
	log *log.Helper

	done context.CancelFunc
}

func NewTaskJob(biz *biz.TaskBiz, logger log.Logger) *TaskJob {
	return &TaskJob{
		biz:  biz,
		log:  log.NewHelper(logger),
		done: nil,
	}
}

func (job *TaskJob) Start(ctx context.Context) {

	err := job.biz.InitTaskQueue(ctx)
	if err != nil {
		panic(fmt.Errorf("biz.InitTaskQueue error: %w", err))
	}

	var cctx context.Context
	cctx, job.done = context.WithCancel(ctx)

	defer func() {
		job.log.Warn("task job exit")
	}()

	for {
		select {
		case <-cctx.Done():
			return
		case <-time.After(1 * time.Second):
			taskIDs, err := job.biz.GetQueueTasks(cctx, time.Now().UnixMilli(), 1000)
			if err != nil {
				job.log.Errorf("biz.GetNextTaskIDs error: %v", err)
				continue
			}

			for _, taskID := range taskIDs {
				if err := job.biz.HandleTask(cctx, taskID); err != nil {
					job.log.Errorf("biz.HandleTask error: %v", err)
				}
			}
		}
	}
}

func (job *TaskJob) Stop(ctx context.Context) {
	job.done()
	fmt.Println("stop task job")
}
