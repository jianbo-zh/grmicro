package server

import (
	"context"
	"grmicro/app/task/crontask/internal/job/cronjob"
	"grmicro/app/task/crontask/internal/job/taskjob"

	"github.com/go-kratos/kratos/v2/log"
)

type CronTaskServer struct {
	job  *taskjob.TaskJob
	cron *cronjob.CronJob
}

func NewTaskServer(job *taskjob.TaskJob, cron *cronjob.CronJob, logger log.Logger) *CronTaskServer {
	return &CronTaskServer{
		job:  job,
		cron: cron,
	}
}

func (c *CronTaskServer) Start(ctx context.Context) error {
	go c.job.Start(ctx)
	go c.cron.Start(ctx)
	return nil
}

func (c *CronTaskServer) Stop(ctx context.Context) error {
	c.job.Stop(ctx)
	c.cron.Stop(ctx)
	return nil
}
