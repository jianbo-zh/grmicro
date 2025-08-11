package biz

import (
	"context"
	"fmt"

	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"grmicro/app/task/crontask/internal/repo"

	"github.com/go-kratos/kratos/v2/log"
)

type TaskBiz struct {
	handler *TaskHandler

	repo repo.ITaskRepo
	log  *log.Helper
}

func NewTaskBiz(handler *TaskHandler, repo repo.ITaskRepo, logger log.Logger) *TaskBiz {
	return &TaskBiz{
		handler: handler,
		repo:    repo,
		log:     log.NewHelper(logger),
	}
}

type GetPendingTaskIDs struct {
	Ts    int64
	Limit int
}

func (biz *TaskBiz) InitTaskQueue(ctx context.Context) error {
	tasks, err := biz.repo.GetPendingTasks(ctx)
	if err != nil {
		return fmt.Errorf("repo.GetPendingTasks error: %w", err)
	}

	for _, task := range tasks {
		err = biz.repo.AddQueueTask(ctx, task.ID, task.NextTime)
		if err != nil {
			return fmt.Errorf("repo.AddQueueTask error: %w", err)
		}
	}

	return nil
}

// GetNextTaskIDs 获取待执行的任务IDs
func (biz *TaskBiz) GetQueueTasks(ctx context.Context, ts int64, limit int64) ([]int, error) {
	return biz.repo.GetQueueTasks(ctx, ts, limit)
}

// GetTasksByIDs 获取任务集通过IDs
func (biz *TaskBiz) HandleTask(ctx context.Context, id int) error {
	task, err := biz.repo.GetTask(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.GetTask error: %w %d", err, id)
	}

	switch task.State {
	case fieldstate.TaskState_Pending, fieldstate.TaskState_Retry:
		// 待处理及重试的
		switch task.Type {
		case fieldtype.TaskType_OrderTimeoutAbortCheck:
			// 订单超时中止
			err = biz.handler.HandleOrderTimeoutAbortCheck(ctx, task)
			if err != nil {
				return fmt.Errorf("biz.HandleOrderTimeoutAbortCheck error: %w", err)
			}

		case fieldtype.TaskType_OrderExpiredCloseCheck:
			// 订单过期关闭
			err = biz.handler.HandleOrderExpiredCloseCheck(ctx, task)
			if err != nil {
				return fmt.Errorf("biz.HandleOrderExpiredCloseCheck error: %w", err)
			}

		case fieldtype.TaskType_OrderRefund:
			// 处理订单退款
			err = biz.handler.HandleOrderRefund(ctx, task)
			if err != nil {
				return fmt.Errorf("biz.HandleOrderRefund error: %w", err)
			}

		case fieldtype.TaskType_OrderProfitSharingResult:
			// 处理订单分润结果
			err = biz.handler.HandleOrderProfitSharingResult(ctx, task)
			if err != nil {
				return fmt.Errorf("biz.HandleOrderProfitSharingResult error: %w", err)
			}
		}

	default:
		// 无待处理任务，则删除任务队列
		biz.repo.DeleteQueueTask(ctx, task.ID)
	}

	return nil
}
