package service

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/biz"
	"grmicro/app/portal/webadmin/internal/repo"
	"math"
	"time"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carorderV1 "grmicro/pkg/pb/micro/carorder/v1"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"grmicro/pkg/data/database/ent"

	"grmicro/pkg/libs/util"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

func (s *AdminService) GetRouteList(ctx context.Context, req *v1.GetRouteListRequest) (*v1.GetRouteListReply, error) {
	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, routes, err := s.biz.GetRouteList(ctx, &repo.GetRouteList{
		ScenicAreaId: scenicAreaId,
		Offset:       int(offset),
		Limit:        int(req.PageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetRouteList error: %w", err)
	}

	poiIdsMap := make(map[int]struct{})
	for _, val := range routes {
		for _, id := range val.PoiIds {
			poiIdsMap[id] = struct{}{}
		}
	}

	poisMap, err := s.getPois(ctx, util.MapKeys(poiIdsMap))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getPois error: %w", err)
	}

	var list []*v1.Route
	for _, val := range routes {
		var pois []*v1.POI
		for _, poiId := range val.PoiIds {
			pois = append(pois, poisMap[poiId])
		}

		scenicArea, err := s.biz.GetScenicArea(ctx, val.ScenicAreaID)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
		}

		list = append(list, &v1.Route{
			Id:             int32(val.ID),
			ScenicAreaId:   int32(scenicArea.ID),
			ScenicAreaName: scenicArea.Name,
			Type:           v1.RouteType(val.Type),
			Name:           val.Name,
			Pois:           pois,
			Remark:         val.Remark,
			CreateTime:     formatTime(val.CreateTime, 0),
			UpdateTime:     formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetRouteListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) CreateRoute(ctx context.Context, req *v1.CreateRouteRequest) (*v1.CreateRouteReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	route, err := s.biz.CreateRoute(ctx, &repo.CreateRoute{
		ScenicAreaId: scenicAreaId,
		Type:         int(req.Type),
		Name:         req.Name,
		PoiIds:       util.IntSlice(req.PoiIds),
		Remark:       req.Remark,
	})
	if err != nil {
		return nil, fmt.Errorf("biz.CreateRoute error: %w", err)
	}

	var pois []*v1.POI
	if len(route.PoiIds) > 0 {
		poisMap, err := s.getPois(ctx, route.PoiIds)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "getPois error: %w", err)
		}

		for _, poiId := range route.PoiIds {
			pois = append(pois, poisMap[poiId])
		}
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, route.ScenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
	}

	cars, err := s.biz.GetScenicAreaBusCars(ctx, route.ScenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicAreaBusCars error: %w", err)
	}
	var deviceIds []string
	for _, car := range cars {
		deviceIds = append(deviceIds, car.DeviceID)
	}

	if len(deviceIds) > 0 {
		go func(ctx context.Context, deviceIds []string) {
			for _, deviceId := range deviceIds {
				_, err := s.grpcc.CarControlGrpc().AdminUpdateFlightRoutes(ctx, &zzzV1.AdminUpdateFlightRoutesRequest{
					DeviceId: deviceId,
				})
				if err != nil {
					s.log.Errorw("AdminUpdateFlightRoutes error", "deviceId", deviceId, "error", err)
				} else {
					s.log.Infow("AdminUpdateFlightRoutes success", "deviceId", deviceId)
				}
			}
		}(s.operatorContext(context.Background(), adm.ID), deviceIds)
	}

	return &v1.CreateRouteReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.Route{
			Id:             int32(route.ID),
			ScenicAreaId:   int32(scenicArea.ID),
			ScenicAreaName: scenicArea.Name,
			Type:           v1.RouteType(route.Type),
			Name:           route.Name,
			Pois:           pois,
			Remark:         route.Remark,
			CreateTime:     formatTime(route.CreateTime, 0),
			UpdateTime:     formatTime(route.UpdateTime, 0),
		},
	}, nil
}

func (s *AdminService) UpdateRoute(ctx context.Context, req *v1.UpdateRouteRequest) (*v1.UpdateRouteReply, error) {
	route, err := s.biz.GetRoute(ctx, int(req.Id))
	if err != nil {
		return nil, fmt.Errorf("biz.GetRoute error: %w", err)
	}
	_, err = s.validateAdminScenicAreaID(ctx, int(route.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	route, err = s.biz.UpdateRoute(ctx, &repo.UpdateRoute{
		Id:     int(req.Id),
		Name:   req.Name,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, fmt.Errorf("biz.UpdateRoute error: %w", err)
	}
	var pois []*v1.POI
	if len(route.PoiIds) > 0 {
		poisMap, err := s.getPois(ctx, route.PoiIds)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "getPois error: %w", err)
		}

		for _, poiId := range route.PoiIds {
			pois = append(pois, poisMap[poiId])
		}
	}

	scenicArea, err := s.biz.GetScenicArea(ctx, route.ScenicAreaID)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
	}

	return &v1.UpdateRouteReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data: &v1.Route{
			Id:             int32(route.ID),
			ScenicAreaId:   int32(scenicArea.ID),
			ScenicAreaName: scenicArea.Name,
			Type:           v1.RouteType(route.Type),
			Name:           route.Name,
			Pois:           pois,
			Remark:         route.Remark,
			CreateTime:     formatTime(route.CreateTime, 0),
			UpdateTime:     formatTime(route.UpdateTime, 0),
		},
	}, nil
}

func (s *AdminService) DeleteRoute(ctx context.Context, req *v1.DeleteRouteRequest) (*v1.DeleteRouteReply, error) {
	route, err := s.biz.GetRoute(ctx, int(req.Id))
	if err != nil {
		return nil, fmt.Errorf("biz.GetRoute error: %w", err)
	}
	_, err = s.validateAdminScenicAreaID(ctx, int(route.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}
	err = s.biz.DeleteRoute(ctx, route.ID)
	if err != nil {
		return nil, fmt.Errorf("biz.UpdateRoute error: %w", err)
	}

	return &v1.DeleteRouteReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetCouponList(ctx context.Context, req *v1.GetCouponListRequest) (*v1.GetCouponListReply, error) {
	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, result, err := s.biz.GetCouponList(ctx, &repo.GetCouponList{
		ScenicAreaId: scenicAreaId,
		UserId:       int(req.UserId),
		Offset:       int(offset),
		Limit:        int(req.PageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetCouponList error: %w", err)
	}

	var list []*v1.Coupon
	for _, val := range result {
		var (
			scenicAreaId   int
			scenicAreaName string
		)
		if val.ScenicAreaID != nil {
			scenicAreaId = *val.ScenicAreaID
			scenicArea, err := s.biz.GetScenicArea(ctx, scenicAreaId)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
			}
			scenicAreaName = scenicArea.Name
		}
		list = append(list, &v1.Coupon{
			Id:             int32(val.ID),
			Name:           val.Name,
			CouponNo:       val.CouponNo,
			ScenicAreaId:   int32(scenicAreaId),
			ScenicAreaName: scenicAreaName,
			UserId:         int32(val.UserID),
			LimitAmount:    float32(val.LimitAmount) / 100,
			CouponAmount:   float32(val.CouponAmount) / 100,
			State:          int32(val.State),
			ValidStartTime: formatTime(val.ValidStartTime, 0),
			ValidEndTime:   formatTime(val.ValidEndTime, 0),
			CreateTime:     formatTime(val.CreateTime, 0),
			UpdateTime:     formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetCouponListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) IssueCoupon(ctx context.Context, req *v1.IssueCouponRequest) (*v1.IssueCouponReply, error) {
	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	startTime, err := time.ParseInLocation(time.DateTime, req.ValidStartTime, time.Local)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "time.ParseInLocation error: %w", err)
	}

	endTime, err := time.ParseInLocation(time.DateTime, req.ValidEndTime, time.Local)
	if err != nil {
		return nil, s.toSvcErrf(ctx, "time.ParseInLocation error: %w", err)
	}

	_, err = s.grpcc.CarOrderGrpc().IssueUserCoupon(ctx, &carorderV1.IssueUserCouponRequest{
		ScenicAreaId:   int32(scenicAreaId),
		Name:           req.Name,
		UserId:         req.UserId,
		LimitAmount:    int32(req.LimitAmount * 100),
		CouponAmount:   int32(req.CouponAmount * 100),
		ValidStartTime: timestamppb.New(startTime),
		ValidEndTime:   timestamppb.New(endTime),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "grpc.IssueUserCoupon error: %w", err)
	}

	return &v1.IssueCouponReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetOrderAppealList(ctx context.Context, req *v1.GetOrderAppealListRequest) (*v1.GetOrderAppealListReply, error) {
	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, result, err := s.biz.GetOrderAppealList(ctx, &repo.GetOrderAppealList{
		ScenicAreaId: scenicAreaId,
		State:        int(req.State),
		Offset:       int(offset),
		Limit:        int(req.PageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetCouponList error: %w", err)
	}

	fileCli, err := s.grpcc.FileStorageClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("svccli.FileStorageClient error: %w", err)
	}

	var list []*v1.OrderAppeal
	for _, val := range result {
		var stop *v1.Stop
		if val.EndStopID > 0 {
			poi, err := s.biz.GetPoi(ctx, val.EndStopID)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetPoi error: %w", err)
			}
			stop = &v1.Stop{
				Id:   int32(poi.ID),
				Name: poi.Name,
				Coord: &v1.Coord{
					WgsLon: poi.WgsLon,
					WgsLat: poi.WgsLat,
					GcjLon: poi.GcjLon,
					GcjLat: poi.GcjLat,
					BdLon:  poi.BdLon,
					BdLat:  poi.BdLat,
				},
			}
		}
		var image *v1.File
		if val.EndStopImageID > 0 {
			file, err := fileCli.GetFile(ctx, &fileV1.GetFileRequest{
				FileId: int32(val.EndStopImageID),
			})
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetFile error: %w", err)
			}
			image = &v1.File{
				Id:  int32(file.Id),
				Url: file.DownloadUrl,
			}
		}
		var refundTime time.Time
		if val.RefundTime != nil {
			refundTime = *val.RefundTime
		}
		var reviewTime time.Time
		if val.ReviewTime != nil {
			reviewTime = *val.ReviewTime
		}
		list = append(list, &v1.OrderAppeal{
			Id:            int32(val.ID),
			UserId:        uint32(val.UserID),
			OrderId:       uint32(val.OrderID),
			OrderNo:       val.OrderNo,
			Type:          int32(val.Type),
			EndStop:       stop,
			EndStopImage:  image,
			UserComment:   val.UserComment,
			State:         int32(val.State),
			RefundAmount:  float32(val.RefundAmount) / 100,
			ReviewComment: val.ReviewComment,
			RefundTime:    formatTime(refundTime, 0),
			ReviewTime:    formatTime(reviewTime, 0),
			CreateTime:    formatTime(val.CreateTime, 0),
		})
	}

	return &v1.GetOrderAppealListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) ReviewOrderAppeal(ctx context.Context, req *v1.ReviewOrderAppealRequest) (*v1.ReviewOrderAppealReply, error) {
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}

	err = s.biz.ReviewOrderAppeal(s.operatorContext(ctx, adm.ID), &repo.ReviewOrderAppeal{
		ScenicAreaId:  scenicAreaId,
		AppealId:      int(req.AppealId),
		ReviewResult:  req.ReviewResult,
		ReviewComment: req.ReviewComment,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.ReviewOrderAppeal error: %w", err)
	}

	return &v1.ReviewOrderAppealReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetCarFlightList(ctx context.Context, req *v1.GetCarFlightListRequest) (*v1.GetCarFlightListReply, error) {
	scenicAreaId, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "validateAdminScenicAreaID error: %w", err)
	}
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, result, err := s.biz.GetCarFlightList(ctx, &repo.GetCarFlightList{
		ScenicAreaId: scenicAreaId,
		CarId:        int(req.CarId),
		RouteId:      int(req.RouteId),
		Offset:       int(offset),
		Limit:        int(req.PageSize),
	})
	if err != nil {
		return nil, fmt.Errorf("biz.GetCouponList error: %w", err)
	}

	var list []*v1.CarFlight
	for _, val := range result {
		var departureTime time.Time
		if val.DepartureTime != nil {
			departureTime = *val.DepartureTime
		}

		var stops []*v1.Stop
		poiMaps := make(map[int]*ent.Poi)
		if len(val.StopIds) > 0 {
			pois, err := s.biz.GetPoisByIds(ctx, val.StopIds)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetPois error: %w", err)
			}
			for _, poi := range pois {
				poiMaps[poi.ID] = poi
			}

			for _, stopId := range val.StopIds {
				poi := poiMaps[stopId]
				if poi != nil {
					stops = append(stops, &v1.Stop{
						Id:   int32(stopId),
						Name: poi.Name,
						Coord: &v1.Coord{
							WgsLon: poi.WgsLon,
							WgsLat: poi.WgsLat,
							GcjLon: poi.GcjLon,
							GcjLat: poi.GcjLat,
							BdLon:  poi.BdLon,
							BdLat:  poi.BdLat,
						},
					})
				} else {
					stops = append(stops, &v1.Stop{
						Id: int32(stopId),
					})
				}
			}
		}

		var passs []*v1.Stop
		if len(val.PassIds) > 0 {
			for _, stopId := range val.PassIds {
				poi := poiMaps[stopId]
				if poi != nil {
					passs = append(passs, &v1.Stop{
						Id:   int32(stopId),
						Name: poi.Name,
						Coord: &v1.Coord{
							WgsLon: poi.WgsLon,
							WgsLat: poi.WgsLat,
							GcjLon: poi.GcjLon,
							GcjLat: poi.GcjLat,
							BdLon:  poi.BdLon,
							BdLat:  poi.BdLat,
						},
					})
				} else {
					passs = append(passs, &v1.Stop{
						Id: int32(stopId),
					})
				}
			}
		}

		var stocks []*v1.CarFlight_Stock
		if len(val.StopStock) > 0 {
			for _, stock := range val.StopStock {
				stopName := ""
				if poiMaps[stock.StopId] != nil {
					stopName = poiMaps[stock.StopId].Name
				}
				stocks = append(stocks, &v1.CarFlight_Stock{
					StopId:   int32(stock.StopId),
					StopName: stopName,
					Sales:    int32(stock.Sales),
					Ups:      int32(stock.Ups),
					Downs:    int32(stock.Downs),
				})
			}
		}

		list = append(list, &v1.CarFlight{
			Id:            int32(val.ID),
			FlightNo:      val.FlightNo,
			CarId:         int32(val.CarID),
			CarName:       val.CarName,
			RouteId:       int32(val.RouteID),
			RouteName:     val.RouteName,
			DepartureTime: formatTime(departureTime, 0),
			SeatsNum:      int32(val.SeatsNum),
			State:         int32(val.State),
			Stops:         stops,
			Passs:         passs,
			Stocks:        stocks,
		})
	}

	return &v1.GetCarFlightListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) getPois(ctx context.Context, poiIds []int) (map[int]*v1.POI, error) {

	pois, err := s.biz.GetPoisByIds(ctx, poiIds)
	if err != nil {
		return nil, fmt.Errorf("biz.GetPois error: %w", err)
	}

	fileIDMap := make(map[int]struct{})
	poiExtIDMap := make(map[int]struct{})
	scenicAreaIDMap := make(map[int]struct{})
	filesMap := make(map[int]string)
	poisMap := make(map[int]*ent.Poi)
	poiYokeesMap := make(map[int]*ent.PoiExtendYokee)
	scenicAreasMap := make(map[int]*ent.ScenicArea)
	for _, poi := range pois {
		poisMap[poi.ID] = poi
		if poi.ExtendYokeeID != nil {
			poiExtIDMap[*poi.ExtendYokeeID] = struct{}{}
		}

		for _, imgID := range poi.ImageIds {
			if imgID > 0 {
				fileIDMap[imgID] = struct{}{}
			}
		}

		if poi.AudioID > 0 {
			fileIDMap[poi.AudioID] = struct{}{}
		}

		if poi.VideoID > 0 {
			fileIDMap[poi.VideoID] = struct{}{}
		}

		if poi.ScenicAreaID > 0 {
			scenicAreaIDMap[poi.ScenicAreaID] = struct{}{}
		}
	}

	if len(poiExtIDMap) > 0 {
		poiExtIDs := make([]int, 0, len(poiExtIDMap))
		for id := range poiExtIDMap {
			poiExtIDs = append(poiExtIDs, id)
		}

		poiYokees, err := s.biz.GetPoiExtendYokees(ctx, poiExtIDs)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.GetPoiExtendYokees error: %w", err)
		}
		for _, poiYokee := range poiYokees {
			poiYokeesMap[poiYokee.ID] = poiYokee
		}
	}

	if len(fileIDMap) > 0 {
		fileIDs := make([]int, 0, len(fileIDMap))
		for k := range fileIDMap {
			fileIDs = append(fileIDs, k)
		}

		files, err := s.biz.FindFileListByIDs(ctx, fileIDs)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindFileListByIDs error: %w", err)
		}
		for _, file := range files {
			filesMap[file.ID] = file.FilePath
		}
	}

	if len(scenicAreaIDMap) > 0 {
		scenicAreaIDs := make([]int, 0, len(scenicAreaIDMap))
		for k := range scenicAreaIDMap {
			scenicAreaIDs = append(scenicAreaIDs, k)
		}

		scenicAreas, err := s.biz.FindScenicAreaListByIDs(ctx, scenicAreaIDs)
		if err != nil {
			return nil, s.toSvcErrf(ctx, "biz.FindScenicAreaListByIDs error: %w", err)
		}

		for _, scenicArea := range scenicAreas {
			scenicAreasMap[scenicArea.ID] = scenicArea
		}
	}

	var list []*v1.POI
	for _, poi := range pois {
		var images []*v1.File
		var audio *v1.File
		var video *v1.File
		for _, imageId := range poi.ImageIds {
			images = append(images, &v1.File{
				Id:  int32(imageId),
				Url: filesMap[imageId],
			})
		}
		if poi.AudioID > 0 {
			audio = &v1.File{
				Id:  int32(poi.AudioID),
				Url: filesMap[poi.AudioID],
			}
		}
		scenicArea := scenicAreasMap[poi.ScenicAreaID]

		var yokeeStopId int
		var yokeeStopName string
		if poi.ExtendYokeeID != nil {
			yokeeStopId = poiYokeesMap[*poi.ExtendYokeeID].YokeeStopID
			yokeeStopName = poiYokeesMap[*poi.ExtendYokeeID].YokeeStopName
		}

		list = append(list, &v1.POI{
			Id:                  int32(poi.ID),
			Name:                poi.Name,
			Category:            v1.POI_Type(poi.Type),
			ScenicAreaID:        int32(poi.ScenicAreaID),
			ScenicAreaName:      scenicAreasMap[poi.ScenicAreaID].Name,
			Longitude:           poi.WgsLon,
			Latitude:            poi.WgsLat,
			IntroText:           poi.IntroText,
			Images:              images,
			IntroAudio:          audio,
			IntroVideo:          video,
			BroadcastRadius:     int32(poi.BroadcastRadius),
			ParkingRadius:       int32(poi.ParkingRadius),
			ScenicAreaLongitude: scenicArea.WgsLon,
			ScenicAreaLatitude:  scenicArea.WgsLat,
			Level:               int32(poi.Level),
			StopHeading:         poi.StopHeading,
			IsYokee:             poi.ExtendYokeeID != nil,
			YokeeStopId:         int32(yokeeStopId),
			YokeeStopName:       yokeeStopName,
		})
	}

	result := make(map[int]*v1.POI)
	for _, poi := range list {
		result[int(poi.Id)] = poi
	}

	return result, nil
}
