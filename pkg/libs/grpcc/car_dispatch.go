package grpcc

import (
	"context"
	"fmt"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc/filterc"

	dispatchV1 "grmicro/pkg/pb/micro/cardispatch/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

type ICarDispatch interface {
	CheckCarSchedulability(context.Context, *dispatchV1.CheckCarSchedulabilityRequest, ...filterc.Filter) (*dispatchV1.CheckCarSchedulabilityReply, error)
	CheckCarReachability(context.Context, *dispatchV1.CheckCarReachabilityRequest, ...filterc.Filter) (*dispatchV1.CheckCarReachabilityReply, error)
	StartScheTask(context.Context, *dispatchV1.StartScheTaskRequest, ...filterc.Filter) (*dispatchV1.ScheTask, error)
	PauseScheTask(context.Context, *dispatchV1.PauseScheTaskRequest, ...filterc.Filter) (*emptypb.Empty, error)
	PauseScheTaskTemp(context.Context, *dispatchV1.PauseScheTaskTempRequest, ...filterc.Filter) (*emptypb.Empty, error)
	RestartScheTask(context.Context, *dispatchV1.RestartScheTaskRequest, ...filterc.Filter) (*emptypb.Empty, error)
	GetScheTask(context.Context, *dispatchV1.GetScheTaskRequest, ...filterc.Filter) (*dispatchV1.ScheTask, error)
	GetLastScheTask(context.Context, *dispatchV1.GetLastScheTaskRequest, ...filterc.Filter) (*dispatchV1.ScheTask, error)
	GetScheTaskEvents(context.Context, *dispatchV1.GetScheTaskEventsRequest, ...filterc.Filter) (*dispatchV1.GetScheTaskEventsReply, error)
	CancelScheTask(context.Context, *dispatchV1.CancelScheTaskRequest, ...filterc.Filter) (*emptypb.Empty, error)
	FinishScheTask(context.Context, *dispatchV1.FinishScheTaskRequest, ...filterc.Filter) (*emptypb.Empty, error)
	ReleaseUseRightsNotify(context.Context, *dispatchV1.ReleaseUseRightsNotifyRequest, ...filterc.Filter) (*emptypb.Empty, error)
}

type CarDispatchGrpc struct {
	client IClient
}

func NewCarDispatchGrpc(cli IClient) ICarDispatch {
	return &CarDispatchGrpc{
		client: cli,
	}
}

func (c *CarDispatchGrpc) CheckCarSchedulability(ctx context.Context, req *dispatchV1.CheckCarSchedulabilityRequest, filters ...filterc.Filter) (*dispatchV1.CheckCarSchedulabilityReply, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.CheckCarSchedulability(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.CheckCarSchedulability error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) CheckCarReachability(ctx context.Context, req *dispatchV1.CheckCarReachabilityRequest, filters ...filterc.Filter) (*dispatchV1.CheckCarReachabilityReply, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.CheckCarReachability(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.CheckCarReachability error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) StartScheTask(ctx context.Context, req *dispatchV1.StartScheTaskRequest, filters ...filterc.Filter) (*dispatchV1.ScheTask, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.StartScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.StartScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) PauseScheTask(ctx context.Context, req *dispatchV1.PauseScheTaskRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.PauseScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.PauseScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) PauseScheTaskTemp(ctx context.Context, req *dispatchV1.PauseScheTaskTempRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.PauseScheTaskTemp(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.PauseScheTaskTemp error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) RestartScheTask(ctx context.Context, req *dispatchV1.RestartScheTaskRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.RestartScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.RestartScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) GetScheTask(ctx context.Context, req *dispatchV1.GetScheTaskRequest, filters ...filterc.Filter) (*dispatchV1.ScheTask, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.GetScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.GetScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) GetLastScheTask(ctx context.Context, req *dispatchV1.GetLastScheTaskRequest, filters ...filterc.Filter) (*dispatchV1.ScheTask, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.GetLastScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.GetLastScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) GetScheTaskEvents(ctx context.Context, req *dispatchV1.GetScheTaskEventsRequest, filters ...filterc.Filter) (*dispatchV1.GetScheTaskEventsReply, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.GetScheTaskEvents(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.GetScheTaskEvents error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) CancelScheTask(ctx context.Context, req *dispatchV1.CancelScheTaskRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.CancelScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.CancelScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) FinishScheTask(ctx context.Context, req *dispatchV1.FinishScheTaskRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.FinishScheTask(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.FinishScheTask error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}

func (c *CarDispatchGrpc) ReleaseUseRightsNotify(ctx context.Context, req *dispatchV1.ReleaseUseRightsNotifyRequest, filters ...filterc.Filter) (*emptypb.Empty, error) {
	cli, err := c.client.CarDispatchClient(ctx, filters...)
	if err != nil {
		return nil, fmt.Errorf("c.CarDispatchClient error: %w", err)
	}
	reply, err := cli.ReleaseUseRightsNotify(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("cli.ReleaseUseRightsNotify error: %w", errc.FromGrpcServiceError(err))
	}
	return reply, nil
}
