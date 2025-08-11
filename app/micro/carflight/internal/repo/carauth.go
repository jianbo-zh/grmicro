package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/carsflight"
	"grmicro/pkg/data/database/ent/poi"
	"grmicro/pkg/data/database/ent/poiextendyokee"
	"grmicro/pkg/data/database/ent/route"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/schema/types"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	"entgo.io/ent/dialect/sql"
)

type ICarFlightRepo interface {
	GetCar(ctx context.Context, carId int) (*ent.Car, error)
	GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error)
	GetRoute(ctx context.Context, routeId int) (*ent.Route, error)
	CreateFlight(ctx context.Context, req *ent.CarsFlight) (*ent.CarsFlight, error)
	UpdateCarFlightBooking(ctx context.Context, carId int, flightId int) (*ent.Car, error)
	GetCarExtendYokee(ctx context.Context, extendId int) (*ent.CarExtendYokee, error)
	GetFlight(ctx context.Context, flightId int) (*ent.CarsFlight, error)
	UpdateFlightDeparture(ctx context.Context, flightId int, extendYokeeId int) (*ent.CarsFlight, error)
	CreateFlightExtendYokee(ctx context.Context, req *ent.CarsFlightExtendYokee) (*ent.CarsFlightExtendYokee, error)
	GetFlightExtendYokee(ctx context.Context, extendId int) (*ent.CarsFlightExtendYokee, error)
	GetScenicAreaFlights(ctx context.Context, scenicAreaId int, states []int) ([]*ent.CarsFlight, error)
	GetScenicAreaRoutes(ctx context.Context, scenicAreaId int, types []int) ([]*ent.Route, error)
	GetRoutesFlights(ctx context.Context, routeIds []int, states []int) ([]*ent.CarsFlight, error)

	UpdateFlightStock(ctx context.Context, flightId int, stocks []types.StopStock) (*ent.CarsFlight, error)
	UpdateFlightAtstop(ctx context.Context, flightId int, atStopId int, atStopIndex int) (*ent.CarsFlight, error)
	UpdateFlightFinish(ctx context.Context, flightId int, atStopId int, atStopIndex int) (*ent.CarsFlight, error)
	UpdateFlightGoway(ctx context.Context, flightId int, nextStopIndex int) (*ent.CarsFlight, error)
	UpdateFlightCancel(ctx context.Context, flightId int) (*ent.CarsFlight, error)
	UpdateCarFlightIdle(ctx context.Context, carId int, flightId int) (*ent.Car, error)
	UpdateCarFlightDispatching(ctx context.Context, carId int, flightId int) (*ent.Car, error)
	GetPois(ctx context.Context, poiIds []int) ([]*ent.Poi, error)
	GetPoiExtendYokees(ctx context.Context, poiIds []int) ([]*ent.PoiExtendYokee, error)
	UpdateRoutePath(ctx context.Context, routeId int, rp *types.RoutingPath) (*ent.Route, error)

	CreateFlightTrace(ctx context.Context, flightId int, coord *zzzV1.Coord) error
	AppendFlightTrace(ctx context.Context, flightId int, coord *zzzV1.Coord) error
	GetFlightTraces(ctx context.Context, flightId int) ([]*zzzV1.Coord, error)
	GetYokeeCarDetail(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error)

	GetCarSeatTable(ctx context.Context, deviceId string) ([]bool, error)
	UpdateCarSeatTable(ctx context.Context, deviceId string, seatTable []bool) error
}

type CarFlightRepo struct {
	db    *database.Database
	cache *cache.Cache
}

func NewCarFlightRepo(db *database.Database, cache *cache.Cache) ICarFlightRepo {
	return &CarFlightRepo{db: db, cache: cache}
}

func (c *CarFlightRepo) GetCar(ctx context.Context, carId int) (*ent.Car, error) {
	return c.db.MainDB().Car.Get(ctx, carId)
}

func (c *CarFlightRepo) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return c.db.MainDB().Car.Query().Where(car.DeviceIDEQ(deviceId)).First(ctx)
}

func (c *CarFlightRepo) GetRoute(ctx context.Context, routeId int) (*ent.Route, error) {
	return c.db.MainDB().Route.Get(ctx, routeId)
}

func (c *CarFlightRepo) CreateFlight(ctx context.Context, req *ent.CarsFlight) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.Create().
		SetScenicAreaID(req.ScenicAreaID).
		SetFlightNo(req.FlightNo).
		SetCarID(req.CarID).
		SetCarName(req.CarName).
		SetDeviceID(req.DeviceID).
		SetRouteID(req.RouteID).
		SetRouteName(req.RouteName).
		SetSeatsNum(req.SeatsNum).
		SetState(req.State).
		SetStopIds(req.StopIds).
		SetPassIds(req.PassIds).
		SetRemark(req.Remark).
		SetStopStock(req.StopStock).
		SetMaxSpeedLimit(req.MaxSpeedLimit).
		Save(ctx)

}

func (c *CarFlightRepo) UpdateCarFlightBooking(ctx context.Context, carId int, flightId int) (*ent.Car, error) {
	return c.db.MainDB().Car.UpdateOneID(carId).
		Where(car.UseStateEQ(fieldstate.CarUseState_Idle)).
		SetUseState(fieldstate.CarUseState_Booking).
		SetUseFlightID(flightId).Save(ctx)
}

func (c *CarFlightRepo) GetCarExtendYokee(ctx context.Context, extendId int) (*ent.CarExtendYokee, error) {
	return c.db.MainDB().CarExtendYokee.Get(ctx, extendId)
}

func (c *CarFlightRepo) GetFlight(ctx context.Context, flightId int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.Get(ctx, flightId)
}

func (c *CarFlightRepo) CreateFlightExtendYokee(ctx context.Context, req *ent.CarsFlightExtendYokee) (*ent.CarsFlightExtendYokee, error) {
	return c.db.MainDB().CarsFlightExtendYokee.Create().
		SetFlightID(req.FlightID).
		SetYokeeDispatchID(req.YokeeDispatchID).
		Save(ctx)
}

func (c *CarFlightRepo) GetFlightExtendYokee(ctx context.Context, extendId int) (*ent.CarsFlightExtendYokee, error) {
	return c.db.MainDB().CarsFlightExtendYokee.Get(ctx, extendId)
}

func (c *CarFlightRepo) UpdateFlightDeparture(ctx context.Context, flightId int, extendYokeeId int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		SetState(int(fieldstate.CarFlightState_Onway)).
		SetExtendYokeeID(extendYokeeId).
		SetDepartureTime(time.Now()).
		Save(ctx)
}

func (c *CarFlightRepo) GetScenicAreaFlights(ctx context.Context, scenicAreaId int, states []int) ([]*ent.CarsFlight, error) {
	query := c.db.MainDB().CarsFlight.Query().Where(carsflight.ScenicAreaIDEQ(scenicAreaId))
	if len(states) > 0 {
		query.Where(carsflight.StateIn(states...))
	}
	return query.Order(carsflight.ByID(sql.OrderDesc())).All(ctx)
}

func (c *CarFlightRepo) GetScenicAreaRoutes(ctx context.Context, scenicAreaId int, types []int) ([]*ent.Route, error) {
	query := c.db.MainDB().Route.Query().Where(route.ScenicAreaIDEQ(scenicAreaId))
	if len(types) > 0 {
		query.Where(route.TypeIn(types...))
	}
	return query.Order(route.ByID(sql.OrderDesc())).All(ctx)
}

func (c *CarFlightRepo) GetRoutesFlights(ctx context.Context, routeIds []int, states []int) ([]*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.Query().
		Where(carsflight.RouteIDIn(routeIds...)).
		Where(carsflight.StateIn(states...)).
		All(ctx)
}

func (c *CarFlightRepo) UpdateFlightStock(ctx context.Context, flightId int, stocks []types.StopStock) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		Where(carsflight.StateNotIn(int(fieldstate.CarFlightState_Finish), int(fieldstate.CarFlightState_Cancel))).
		SetStopStock(stocks).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateFlightAtstop(ctx context.Context, flightId int, atStopId int, atStopIndex int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		SetState(int(fieldstate.CarFlightState_Atstop)).
		SetCurrStopIndex(atStopIndex).
		AppendPassIds([]int{atStopId}).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateFlightFinish(ctx context.Context, flightId int, atStopId int, atStopIndex int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		SetState(int(fieldstate.CarFlightState_Finish)).
		SetCurrStopIndex(atStopIndex).
		AppendPassIds([]int{atStopId}).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateFlightGoway(ctx context.Context, flightId int, nextStopIndex int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		SetState(int(fieldstate.CarFlightState_Onway)).
		SetCurrStopIndex(nextStopIndex).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateFlightCancel(ctx context.Context, flightId int) (*ent.CarsFlight, error) {
	return c.db.MainDB().CarsFlight.UpdateOneID(flightId).
		SetState(int(fieldstate.CarFlightState_Cancel)).
		SetFinishTime(time.Now()).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateCarFlightIdle(ctx context.Context, carId int, flightId int) (*ent.Car, error) {
	return c.db.MainDB().Car.UpdateOneID(carId).
		Where(car.UseFlightIDEQ(flightId)).
		SetUseState(fieldstate.CarUseState_Idle).
		SetUseFlightID(0).
		Save(ctx)
}

func (c *CarFlightRepo) UpdateCarFlightDispatching(ctx context.Context, carId int, flightId int) (*ent.Car, error) {
	return c.db.MainDB().Car.UpdateOneID(carId).
		Where(car.UseStateEQ(fieldstate.CarUseState_Booking)).
		Where(car.UseFlightIDEQ(flightId)).
		SetUseState(fieldstate.CarUseState_Dispatching).
		Save(ctx)
}

func (c *CarFlightRepo) GetPois(ctx context.Context, poiIds []int) ([]*ent.Poi, error) {
	return c.db.MainDB().Poi.Query().
		Where(poi.IDIn(poiIds...)).
		All(ctx)
}

func (c *CarFlightRepo) GetPoiExtendYokees(ctx context.Context, poiIds []int) ([]*ent.PoiExtendYokee, error) {
	return c.db.MainDB().PoiExtendYokee.Query().
		Where(poiextendyokee.PoiIDIn(poiIds...)).
		All(ctx)
}

func (c *CarFlightRepo) UpdateRoutePath(ctx context.Context, routeId int, rp *types.RoutingPath) (*ent.Route, error) {
	return c.db.MainDB().Route.UpdateOneID(routeId).
		SetRoutingPath(rp).
		Save(ctx)
}

func (c *CarFlightRepo) CreateFlightTrace(ctx context.Context, flightId int, coord *zzzV1.Coord) error {
	return c.cache.CreateFlightTrace(ctx, flightId, coord)
}

func (c *CarFlightRepo) AppendFlightTrace(ctx context.Context, flightId int, coord *zzzV1.Coord) error {
	return c.cache.AppendFlightTrace(ctx, flightId, coord)
}

func (c *CarFlightRepo) GetFlightTraces(ctx context.Context, flightId int) ([]*zzzV1.Coord, error) {
	return c.cache.GetFlightTraces(ctx, flightId)
}

func (c *CarFlightRepo) GetYokeeCarDetail(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error) {
	return c.cache.GetYokeeCarDetail(ctx, deviceId)
}

func (c *CarFlightRepo) GetCarSeatTable(ctx context.Context, deviceId string) ([]bool, error) {
	return c.cache.GetCarSeatTable(ctx, deviceId)
}

func (c *CarFlightRepo) UpdateCarSeatTable(ctx context.Context, deviceId string, seatTable []bool) error {
	return c.cache.UpdateCarSeatTable(ctx, deviceId, seatTable)
}
