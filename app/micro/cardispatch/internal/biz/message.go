package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/cardispatch/internal/repo"

	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"

	confV1 "grmicro/pkg/pb/config/v1"

	msgV1 "grmicro/pkg/pb/micro/message/v1"

	"grmicro/pkg/libs/grpcc"
)

type MsgProxy struct {
	repo  repo.IMessageRepo
	grpcc grpcc.IClient
	log   *log.Helper
}

func NewMsgProxy(grpcc grpcc.IClient, app *confV1.App, svrConf *confV1.Server, repo repo.IMessageRepo, logger log.Logger) *MsgProxy {

	return &MsgProxy{
		repo:  repo,
		grpcc: grpcc,
		log:   log.NewHelper(logger),
	}
}

func (b *MsgProxy) AppPushDispatchStalled(ctx context.Context, userType fieldtype.UserType, userID int, carID int) error {
	user, err := b.repo.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("repo.GetUser error: %w", err)
	}
	car, err := b.repo.GetCar(ctx, carID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	title := "调度停滞"
	content := car.CarName + " 调度停滞"
	if user.Language == "kr" {
		// title += "kr"
		// content += "kr"
	}

	_, err = b.grpcc.MessageGrpc().AppPush(ctx, &msgV1.AppPushRequest{
		User:    fmt.Sprintf("%s_%d", userType.String(), user.ID),
		Title:   title,
		Content: content,
	})
	if err != nil {
		return fmt.Errorf("grpc.AppPush error: %w", errors.FromError(err))
	}

	return nil
}

func (b *MsgProxy) AppPushDispatchFinish(ctx context.Context, userType fieldtype.UserType, userID int, carID int) error {
	user, err := b.repo.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("repo.GetUser error: %w", err)
	}
	car, err := b.repo.GetCar(ctx, carID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	title := "调度完成"
	content := car.CarName + " 调度完成"
	if user.Language == "kr" {
		// title += "kr"
		// content += "kr"
	}

	_, err = b.grpcc.MessageGrpc().AppPush(ctx, &msgV1.AppPushRequest{
		User:    fmt.Sprintf("%s_%d", userType.String(), user.ID),
		Title:   title,
		Content: content,
	})
	if err != nil {
		return fmt.Errorf("grpc.AppPush error: %w", errors.FromError(err))
	}

	return nil
}

func (b *MsgProxy) AppPushDispatchStopped(ctx context.Context, userType fieldtype.UserType, userID int, carID int) error {
	user, err := b.repo.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("repo.GetUser error: %w", err)
	}
	car, err := b.repo.GetCar(ctx, carID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	title := "调度终止"
	content := car.CarName + " 调度终止"
	if user.Language == "kr" {
		// title += "kr"
		// content += "kr"
	}

	_, err = b.grpcc.MessageGrpc().AppPush(ctx, &msgV1.AppPushRequest{
		User:    fmt.Sprintf("%s_%d", userType.String(), user.ID),
		Title:   title,
		Content: content,
	})
	if err != nil {
		return fmt.Errorf("grpc.AppPush error: %w", errors.FromError(err))
	}

	return nil
}

func (b *MsgProxy) AppPushDispatchAbnormal(ctx context.Context, userType fieldtype.UserType, userID int, carID int, abnormalState fieldstate.ScheTaskAbnormalState) error {
	user, err := b.repo.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("repo.GetUser error: %w", err)
	}
	car, err := b.repo.GetCar(ctx, carID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	title := "调度异常"
	content := car.CarName + " 调度异常"
	if user.Language == "kr" {
		// title += "kr"
		// content += "kr"
	}

	_, err = b.grpcc.MessageGrpc().AppPush(ctx, &msgV1.AppPushRequest{
		User:    fmt.Sprintf("%s_%d", userType.String(), user.ID),
		Title:   title,
		Content: content,
	})
	if err != nil {
		return fmt.Errorf("grpc.AppPush error: %w", errors.FromError(err))
	}

	return nil
}
