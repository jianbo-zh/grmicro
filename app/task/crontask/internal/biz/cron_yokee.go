package biz

import (
	"context"
	"fmt"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	carflightV1 "grmicro/pkg/pb/micro/carflight/v1"
)

func (biz *CronBiz) SyncYokeeCar(ctx context.Context) error {
	deviceIds, err := biz.repo.GetCarsConnected(ctx)
	if err != nil {
		return fmt.Errorf("repo.GetCarsConnected error: %w", err)
	}

	for _, deviceId := range deviceIds {
		car, err := biz.repo.GetCarByDeviceID(ctx, deviceId)
		if err != nil {
			if ent.IsNotFound(err) {
				continue
			}
			return fmt.Errorf("repo.GetCarByDeviceID error: %w", err)

		} else if car.OperationMode != int(fieldtype.CarOperationModel_PublicBus) {
			continue
		}

		vehicleName, exists := biz.yokeeVehicleName[deviceId]
		if !exists {
			carExtendYokee, err := biz.repo.GetCarExtendYokee(ctx, car.ID)
			if err != nil {
				return fmt.Errorf("repo.GetCarExtendYokee error: %w", err)
			}
			biz.yokeeVehicleName[deviceId] = carExtendYokee.YokeeVehicleName
			vehicleName = biz.yokeeVehicleName[deviceId]
		}

		detail, err := biz.grpcc.CarFlightGrpc().GetYokeeCarDetail(ctx, &carflightV1.GetYokeeCarDetailRequest{
			VehicleName: vehicleName,
		})
		if err != nil {
			return fmt.Errorf("grpc.GetYokeeCarDetail error: %w", err)
		}

		var goals []cache.Goal
		for _, goal := range detail.Goals {
			goals = append(goals, cache.Goal{
				StopId:    int(goal.StopId),
				StopName:  goal.StopName,
				GoalIndex: int(goal.GoalIndex),
			})
		}

		err = biz.repo.SetYokeeCarDetail(ctx, deviceId, &cache.YokeeCarDetail{
			Id:                 int(detail.Id),
			Name:               detail.Name,
			StationId:          int(detail.StationId),
			LonWgs84:           detail.LonWgs84,
			LatWgs84:           detail.LatWgs84,
			LonGcj02:           detail.LonGcj02,
			LatGcj02:           detail.LatGcj02,
			Online:             detail.Online,
			BatteryCharging:    detail.BatteryCharging,
			BatteryPower:       detail.BatteryPower,
			BusinessStatus:     detail.BusinessStatus,
			BusinessStatusName: detail.BusinessStatusName,
			DispatchId:         detail.DispatchId,
			CurrentGoalIndex:   detail.CurrentGoalIndex,
			Goals:              goals,
			NoLoadEndurance:    detail.NoLoadEndurance,
			FullLoadEndurance:  detail.FullLoadEndurance,
			MaxSpeed:           detail.MaxSpeed,
			UpdateTime:         time.Now(),
		})
		if err != nil {
			return fmt.Errorf("repo.SetYokeeCarDetail")
		}

		currYokeeStopIndex := 0
		if detail.CurrentGoalIndex > 0 {
			for i, goal := range detail.Goals {
				if detail.CurrentGoalIndex == goal.GoalIndex {
					currYokeeStopIndex = i
					break
				}
			}
		}

		currState := &VehicleState{
			DispatchId:     int(detail.DispatchId),
			Status:         detail.BusinessStatus,
			YokeeStopIndex: currYokeeStopIndex,
		}

		lastState, exists := biz.yokeeVehicleState[deviceId]
		if !exists {
			biz.yokeeVehicleState[deviceId] = currState

		} else if currState.DispatchId != lastState.DispatchId ||
			currState.Status != lastState.Status ||
			currState.YokeeStopIndex != lastState.YokeeStopIndex {

			biz.yokeeVehicleState[deviceId] = currState

			if car.UseFlightID > 0 {
				flight, err := biz.grpcc.CarFlightGrpc().GetFlight(ctx, &carflightV1.GetFlightRequest{
					FlightId: int32(car.UseFlightID),
				})
				if err != nil {
					return fmt.Errorf("grpc.GetFlight error: %w", err)
				}

				if currYokeeStopIndex >= len(flight.StopIds) {
					biz.log.Warnf("flight %d yokee stop not match", flight.Id)
					continue
				}

				if currState.Status == "ONWAY" || currState.Status == "BACK" {
					// 去往下一个停靠点或最后一个停靠点
					currStopIndex := currYokeeStopIndex
					currStopId := flight.StopIds[currStopIndex]
					_, err = biz.grpcc.CarFlightGrpc().GotoNextStop(ctx, &carflightV1.GotoNextStopRequest{
						DeviceId:  deviceId,
						FlightId:  flight.Id,
						StopId:    int32(currStopId),
						StopIndex: int32(currStopIndex),
					})
					if err != nil {
						return fmt.Errorf("grpc.GotoNextStop error: %w", err)
					}

				} else if currState.Status == "ATSTOP" {
					// 到达停靠点
					currStopIndex := currYokeeStopIndex
					currStopId := flight.StopIds[currStopIndex]
					_, err = biz.grpcc.CarFlightGrpc().ArrivalStop(ctx, &carflightV1.ArrivalStopRequest{
						DeviceId:  deviceId,
						FlightId:  flight.Id,
						StopId:    int32(currStopId),
						StopIndex: int32(currStopIndex),
					})
					if err != nil {
						return fmt.Errorf("grpc.ArrivalStop error: %w", err)
					}

					// 通知更新座位信息
					go biz.notifyUpdateFlightSeat(ctx, deviceId, currStopIndex, flight)

				} else if currState.Status == "IDLE" && lastState.Status == "BACK" {
					// 到达最后一个停靠点
					currStopIndex := lastState.YokeeStopIndex
					currStopId := flight.StopIds[lastState.YokeeStopIndex]
					_, err = biz.grpcc.CarFlightGrpc().ArrivalStop(ctx, &carflightV1.ArrivalStopRequest{
						DeviceId:  deviceId,
						FlightId:  flight.Id,
						StopId:    int32(currStopId),
						StopIndex: int32(currStopIndex),
					})
					if err != nil {
						return fmt.Errorf("grpc.ArrivalStop error: %w", err)
					}

					// 通知更新座位信息
					go biz.notifyUpdateFlightSeat(ctx, deviceId, currStopIndex, flight)
				}
			}
		}

		if car.UseFlightID > 0 {
			// 更新班次车辆坐标
			_, err = biz.grpcc.CarFlightGrpc().UpdateFlightCoord(ctx, &carflightV1.UpdateFlightCoordRequest{
				FlightId: int32(car.UseFlightID),
				Coord: &zzzV1.Coord{
					LonWgs84: detail.LonWgs84,
					LatWgs84: detail.LatWgs84,
				},
			})
			if err != nil {
				return fmt.Errorf("grpc.UpdateFlightCoord error: %w", err)
			}
		}
	}

	return nil
}

func (biz *CronBiz) notifyUpdateFlightSeat(ctx context.Context, deviceId string, currStopIndex int, flight *carflightV1.Flight) {
	car, err := biz.repo.GetCarByDeviceID(ctx, deviceId)
	if err != nil {
		biz.log.Errorf("repo.GetCarByDeviceID error: %s", err.Error())
		return
	}

	var currStopStock *carflightV1.FlightStock_StopStock
	for i, stopStock := range flight.Stock.StopStocks {
		if i == currStopIndex {
			currStopStock = stopStock
			break
		}
	}

	if currStopStock == nil {
		biz.log.Errorf("can not foud curr stop stock")
		return
	}

	seatTable, err := biz.repo.GetCarSeatTable(ctx, deviceId)
	if err != nil {
		biz.log.Errorf("repo.GetCarSeatTable error: %s", err.Error())
		return
	}
	if len(seatTable) == 0 {
		seatTable = make([]bool, car.Passengers)
	}

	ctxg := biz.operatorContext(ctx)
	_, err = biz.grpcc.CarControlGrpc().TaskSystemUpdateFlightSeat(ctxg, &zzzV1.TaskSystemUpdateFlightSeatRequest{
		DeviceId:     deviceId,
		StopId:       flight.CurrStopId,
		SaledSeatNum: uint32(currStopStock.Sales),
		GetOnNum:     uint32(currStopStock.Ups),
		GetOffNum:    uint32(currStopStock.Downs),
		TotalSeatNum: uint32(car.Passengers),
		RowSeatNum:   3,
		SeatTable:    seatTable,
	})
	if err != nil {
		biz.log.Errorf("grpc.TaskSystemUpdateFlightSeat error: %s", err.Error())
	}
}
