package biz

import (
	"context"
	"fmt"
	"time"

	"grmicro/pkg/data/database/ent"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/util/lonlat"

	"github.com/patrickmn/go-cache"

	zzzV1 "grmicro/pkg/pb/zzz/v1"
)

type RoutingPlanning struct {
	grpcc grpcc.IClient
	cache *cache.Cache
}

func NewRoutingPlanning(grpcc grpcc.IClient) *RoutingPlanning {
	return &RoutingPlanning{
		grpcc: grpcc,
		cache: cache.New(5*time.Minute, 10*time.Minute),
	}
}

func (r *RoutingPlanning) PlanRoutingPath(ctx context.Context, car *ent.Car, start *lonlat.Coord, dest *lonlat.Coord, heading float64, isAroundObstacles bool) (*RoutingPath, error) {
	ctxg := r.operatorContext(ctx)
	reply, err := r.grpcc.CarControlGrpc().DispatchPlanPath(ctxg, &zzzV1.DispatchPlanPathRequest{
		DeviceId: car.DeviceID,
		Data: &zzzV1.DispatchPlanPathRequest_Data{
			Start: &zzzV1.Coord{
				LonWgs84: start.Lon,
				LatWgs84: start.Lat,
			},
			End: &zzzV1.Coord{
				LonWgs84: dest.Lon,
				LatWgs84: dest.Lat,
			},
			Heading:           heading,
			MapVersion:        car.MapVersion,
			IsAroundObstacles: isAroundObstacles,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("carproxy.DispatchRoutingPath error: %w", err)

	} else if reply == nil || reply.RoutingPath == nil {
		return nil, fmt.Errorf("reply or reply.RoutingPath is nil")

	} else if len(reply.RoutingPath.Path) == 0 || len(reply.RoutingPath.HdmapPaths) == 0 {
		return nil, errc.ErrCarPoiUnreachable
	}

	fmt.Println("reply.RoutingPath: ", reply.RoutingPath)

	rpath := &RoutingPath{
		DeviceID:    car.DeviceID,
		MapVersion:  car.MapVersion,
		Start:       start,
		Dest:        dest,
		Heading:     heading,
		RoutingPath: reply.RoutingPath,
	}

	// 缓存路径规划
	r.cache.Set(car.DeviceID, rpath, 5*time.Minute)

	return rpath, nil
}

// GetRoutingPathCache 获取路由路径缓存
func (r *RoutingPlanning) GetRoutingPathCache(ctx context.Context, deviceID string) (*RoutingPath, error) {
	result, ok := r.cache.Get(deviceID)
	if !ok {
		return nil, errc.ErrNotFound
	}

	rpathCache, ok := result.(*RoutingPath)
	if !ok {
		return nil, errc.NewError(errc.CodeTypeAssertFailed, "type assert failed: RoutingPath")
	}

	return rpathCache, nil
}

func (b *RoutingPlanning) operatorContext(ctx context.Context) context.Context {
	return metadatac.WithOperator(ctx, &zzzV1.Operator{
		Origin:   zzzV1.Operator_ORIGIN_DISPATCH_SYSTEM,
		Role:     zzzV1.Operator_ROLE_DISPATCH_SYSTEM,
		UserId:   0,
		ClientIp: "",
	})
}
