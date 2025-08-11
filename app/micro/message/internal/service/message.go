package service

import (
	"context"
	"fmt"

	"grmicro/app/micro/message/internal/biz"

	"grmicro/pkg/libs/errc"

	"github.com/go-kratos/kratos/v2/log"

	configV1 "grmicro/pkg/pb/config/v1"

	msgV1 "grmicro/pkg/pb/micro/message/v1"
)

type MessageService struct {
	msgV1.UnimplementedMessageServer

	app *configV1.App
	biz *biz.Message
	log *log.Helper
}

func NewMessageService(app *configV1.App, biz *biz.Message, logger log.Logger) *MessageService {
	return &MessageService{
		app: app,
		biz: biz,
		log: log.NewHelper(logger),
	}
}

func (s *MessageService) AppPush(ctx context.Context, req *msgV1.AppPushRequest) (*msgV1.AppPushReply, error) {
	userAlias := s.app.Env + "_" + req.User
	err := s.biz.AppPush(ctx, userAlias, req.Title, req.Content)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.AppPush error: %w", err)
	}

	return &msgV1.AppPushReply{}, nil
}

func (s *MessageService) toSvcErrf(ctx context.Context, format string, a ...any) error {
	return s.toSvcErr(ctx, fmt.Errorf(format, a...))
}

func (s *MessageService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToGrpcServiceError(err)
}
