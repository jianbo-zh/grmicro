package grpcc

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/filterc"

	authV1 "grmicro/pkg/pb/micro/carauth/v1"
)

type ICarAuth interface {
	CheckAuth(context.Context, *authV1.CheckAuthRequest, ...filterc.Filter) (*authV1.CheckAuthReply, error)
	ApplyUseRights(context.Context, *authV1.ApplyUseRightsRequest, ...filterc.Filter) (*authV1.UseRights, error)
	ReleaseUseRights(context.Context, *authV1.ReleaseUseRightsRequest, ...filterc.Filter) (*authV1.UseRights, error)
}

type CarAuthGrpc struct {
	client IClient
}

func NewCarAuthGrpc(cli IClient) ICarAuth {
	return &CarAuthGrpc{
		client: cli,
	}
}

func (c *CarAuthGrpc) CheckAuth(ctx context.Context, req *authV1.CheckAuthRequest, filters ...filterc.Filter) (*authV1.CheckAuthReply, error) {
	cli, err := c.client.CarAuthClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarAuthClient error: %w", err)
	}
	reply, err := cli.CheckAuth(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.CheckAuth error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarAuthGrpc) ApplyUseRights(ctx context.Context, req *authV1.ApplyUseRightsRequest, filters ...filterc.Filter) (*authV1.UseRights, error) {
	cli, err := c.client.CarAuthClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarAuthClient error: %w", err)
	}
	reply, err := cli.ApplyUseRights(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ApplyUseRights error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarAuthGrpc) ReleaseUseRights(ctx context.Context, req *authV1.ReleaseUseRightsRequest, filters ...filterc.Filter) (*authV1.UseRights, error) {
	cli, err := c.client.CarAuthClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarAuthClient error: %w", err)
	}
	reply, err := cli.ReleaseUseRights(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ReleaseUseRights error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}
