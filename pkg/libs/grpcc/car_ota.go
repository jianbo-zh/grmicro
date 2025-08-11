package grpcc

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/filterc"

	carotaV1 "grmicro/pkg/pb/micro/carota/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

type ICarOTA interface {
	AddOtaBtree(context.Context, *carotaV1.AddOtaBtreeRequest, ...filterc.Filter) (*carotaV1.OtaBtree, error)
	DeleteOtaBtree(context.Context, *carotaV1.DeleteOtaBtreeRequest, ...filterc.Filter) (*emptypb.Empty, error)
	ListOtaBtree(context.Context, *carotaV1.ListOtaBtreeRequest, ...filterc.Filter) (*carotaV1.ListOtaBtreeReply, error)
	AddOtaVersion(context.Context, *carotaV1.AddOtaVersionRequest, ...filterc.Filter) (*carotaV1.OtaVersion, error)
	ListOtaVersion(context.Context, *carotaV1.ListOtaVersionRequest, ...filterc.Filter) (*carotaV1.ListOtaVersionReply, error)
	DeleteOtaVersion(context.Context, *carotaV1.DeleteOtaVersionRequest, ...filterc.Filter) (*emptypb.Empty, error)
	ListOtaDeploy(context.Context, *carotaV1.ListOtaDeployRequest, ...filterc.Filter) (*carotaV1.ListOtaDeployReply, error)
	GetCarOtaDeploy(context.Context, *carotaV1.GetCarOtaDeployRequest, ...filterc.Filter) (*carotaV1.OtaDeploy, error)
	DeployOtaVersion(context.Context, *carotaV1.DeployOtaVersionRequest, ...filterc.Filter) (*emptypb.Empty, error)
	UpdateOtaDeployProgress(context.Context, *carotaV1.UpdateOtaDeployProgressRequest, ...filterc.Filter) (*emptypb.Empty, error)
}

type CarOTAGrpc struct {
	client IClient
}

func NewCarOTAGrpc(cli IClient) ICarOTA {
	return &CarOTAGrpc{
		client: cli,
	}
}

func (c *CarOTAGrpc) AddOtaBtree(ctx context.Context, req *carotaV1.AddOtaBtreeRequest, filters ...filterc.Filter) (*carotaV1.OtaBtree, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.AddOtaBtree(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.AddOtaBtree error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) DeleteOtaBtree(ctx context.Context, req *carotaV1.DeleteOtaBtreeRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.DeleteOtaBtree(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.DeleteOtaBtree error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) ListOtaBtree(ctx context.Context, req *carotaV1.ListOtaBtreeRequest, filters ...filterc.Filter) (*carotaV1.ListOtaBtreeReply, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.ListOtaBtree(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ListOtaBtree error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) AddOtaVersion(ctx context.Context, req *carotaV1.AddOtaVersionRequest, filters ...filterc.Filter) (*carotaV1.OtaVersion, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.AddOtaVersion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.AddOtaVersion error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) ListOtaVersion(ctx context.Context, req *carotaV1.ListOtaVersionRequest, filters ...filterc.Filter) (*carotaV1.ListOtaVersionReply, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.ListOtaVersion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ListOtaVersion error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) DeleteOtaVersion(ctx context.Context, req *carotaV1.DeleteOtaVersionRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.DeleteOtaVersion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.DeleteOtaVersion error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) ListOtaDeploy(ctx context.Context, req *carotaV1.ListOtaDeployRequest, filters ...filterc.Filter) (*carotaV1.ListOtaDeployReply, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.ListOtaDeploy(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ListOtaDeploy error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) GetCarOtaDeploy(ctx context.Context, req *carotaV1.GetCarOtaDeployRequest, filters ...filterc.Filter) (*carotaV1.OtaDeploy, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.GetCarOtaDeploy(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.GetCarOtaDeploy error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) DeployOtaVersion(ctx context.Context, req *carotaV1.DeployOtaVersionRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.DeployOtaVersion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.DeployOtaVersion error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarOTAGrpc) UpdateOtaDeployProgress(ctx context.Context, req *carotaV1.UpdateOtaDeployProgressRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarOTAClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarOTAClient error: %w", err)
	}
	reply, err := cli.UpdateOtaDeployProgress(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.UpdateOtaDeployProgress error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}
