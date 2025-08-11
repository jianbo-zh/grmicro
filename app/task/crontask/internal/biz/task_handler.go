package biz

import (
	"context"
	"grmicro/app/task/crontask/internal/repo"
	"time"

	"grmicro/pkg/data/database/ent"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type TaskHandler struct {
	repo  repo.ITaskRepo
	log   *log.Helper
	grpcc grpcc.IClient
}

func NewTaskHandler(grpcc grpcc.IClient, repo repo.ITaskRepo, logger log.Logger) *TaskHandler {
	return &TaskHandler{
		repo:  repo,
		grpcc: grpcc,
		log:   log.NewHelper(logger),
	}
}

// handleOrderTimeoutAbortCheck 检查订单是否超时付押金
func (biz *TaskHandler) HandleOrderTimeoutAbortCheck(ctx context.Context, task *ent.Task) error {
	_, err := biz.grpcc.CarOrderGrpc().CheckOrderTimeoutAbort(
		biz.operatorContext(ctx),
		&carorderV1.CheckOrderTimeoutAbortRequest{
			OrderId: int32(task.RelID),
		})
	if err != nil {
		biz.updateTaskFailed(ctx, task, err.Error())

	} else {
		biz.updateTaskSuccess(ctx, task)
	}
	return nil
}

// handleOrderTimeoutCancelCheck 检查订单是否超时未使用
func (biz *TaskHandler) HandleOrderTimeoutCancelCheck(ctx context.Context, task *ent.Task) error {
	_, err := biz.grpcc.CarOrderGrpc().CheckOrderTimeoutCancel(
		biz.operatorContext(ctx),
		&carorderV1.CheckOrderTimeoutCancelRequest{
			OrderId: int32(task.RelID),
		})
	if err != nil {
		biz.updateTaskFailed(ctx, task, err.Error())
	} else {
		biz.updateTaskSuccess(ctx, task)
	}
	return nil
}

// HandleOrderExpiredCloseCheck 检查订单是否过期关闭
func (biz *TaskHandler) HandleOrderExpiredCloseCheck(ctx context.Context, task *ent.Task) error {
	_, err := biz.grpcc.CarOrderGrpc().CheckOrderExpiredClose(
		biz.operatorContext(ctx),
		&carorderV1.CheckOrderExpiredCloseRequest{
			OrderId: int32(task.RelID),
		})
	if err != nil {
		biz.updateTaskFailed(ctx, task, err.Error())
	} else {
		biz.updateTaskSuccess(ctx, task)
	}
	return nil
}

// HandleOrderRefund 处理订单退款
func (biz *TaskHandler) HandleOrderRefund(ctx context.Context, task *ent.Task) error {
	_, err := biz.grpcc.CarOrderGrpc().ExecuteOrderRefund(
		biz.operatorContext(ctx),
		&carorderV1.ExecuteOrderRefundRequest{
			RefundId: int32(task.RelID),
		})
	if err != nil {
		biz.updateTaskFailed(ctx, task, err.Error(), 100) // 重试次数设置为100次
	} else {
		biz.updateTaskSuccess(ctx, task)
	}
	return nil
}

// HandleOrderProfitSharingResult 查询订单分润结果
func (biz *TaskHandler) HandleOrderProfitSharingResult(ctx context.Context, task *ent.Task) error {
	_, err := biz.grpcc.CarOrderGrpc().CheckOrderSharingResult(biz.operatorContext(ctx),
		&carorderV1.CheckOrderSharingResultRequest{
			SharingId: int32(task.RelID),
		})
	if err != nil {
		biz.updateTaskFailed(ctx, task, err.Error())
	} else {
		biz.updateTaskSuccess(ctx, task)
	}
	return nil
}

func (biz *TaskHandler) updateTaskFailed(ctx context.Context, task *ent.Task, errmsg string, retryTimes ...int) {
	// 默认最大重试次数为3次
	maxTryTimes := 3
	if len(retryTimes) > 0 {
		maxTryTimes = retryTimes[0]
	}
	if task.TryTimes >= maxTryTimes {
		err := biz.repo.UpdateTaskFailed(ctx, &repo.UpdateTaskFailed{
			TaskID: task.ID,
			ErrMsg: errmsg,
		})
		if err != nil {
			biz.log.Errorf("repo.UpdateTaskFailed error: %v", err)
			return
		}

		err = biz.repo.DeleteQueueTask(ctx, task.ID)
		if err != nil {
			biz.log.Errorf("repo.DeleteQueueTask error: %w", err)
			return
		}
	} else {
		// 间隔时间表
		interval := []time.Duration{
			5 * time.Minute,
			5 * time.Minute,
			5 * time.Minute,
			1 * time.Hour,
			2 * time.Hour,
			4 * time.Hour,
			8 * time.Hour,
			9 * time.Hour,
			24 * time.Hour,
		}

		var nextTime time.Time

		if task.TryTimes < 0 {
			nextTime = time.Now().Add(interval[0])

		} else if task.TryTimes >= len(interval) {
			nextTime = time.Now().Add(interval[len(interval)-1])

		} else {
			nextTime = time.Now().Add(interval[task.TryTimes])
		}

		err := biz.repo.UpdateTaskRetry(ctx, &repo.UpdateTaskRetry{
			TaskID:   task.ID,
			ErrMsg:   errmsg,
			NextTime: nextTime,
		})
		if err != nil {
			biz.log.Errorf("repo.UpdateTaskRetry error: %v", err)
			return
		}

		// 延迟5分钟（单位：毫秒）
		err = biz.repo.DelayQueueTask(ctx, task.ID, nextTime)
		if err != nil {
			biz.log.Errorf("repo.DelayQueueTask error: %w", err)
			return
		}
	}
}

func (biz *TaskHandler) updateTaskSuccess(ctx context.Context, task *ent.Task) {
	err := biz.repo.UpdateTaskSuccess(ctx, task.ID)
	if err != nil {
		biz.log.Errorf("repo.UpdateTaskSuccess error: %w", err)
		return
	}

	err = biz.repo.DeleteQueueTask(ctx, task.ID)
	if err != nil {
		biz.log.Errorf("repo.DeleteQueueTask error: %w", err)
		return
	}
}

func (biz *TaskHandler) operatorContext(ctx context.Context) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_TASK_SYSTEM,
		Role:     zzzV1.Operator_ROLE_TASK_SYSTEM,
		UserId:   0,
		ClientIp: "",
	})
}
