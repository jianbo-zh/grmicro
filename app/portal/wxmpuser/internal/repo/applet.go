package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/billingstrategy"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/file"
	"grmicro/pkg/data/database/ent/order"
	"grmicro/pkg/data/database/ent/poi"
	"grmicro/pkg/data/database/ent/route"
	"grmicro/pkg/data/database/ent/user"
	"grmicro/pkg/data/database/fieldstate"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

type AppletRepo struct {
	db    *database.Database
	cache *cache.Cache
	log   *log.Helper
}

// NewAppletRepo .
func NewAppletRepo(db *database.Database, cache *cache.Cache, logger log.Logger) IAppletRepo {
	return &AppletRepo{
		db:    db,
		cache: cache,
		log:   log.NewHelper(logger),
	}
}

func (r *AppletRepo) Tx(ctx context.Context) (IAppletRepo, error) {
	txdb, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	return &AppletRepo{
		db:    txdb,
		cache: r.cache,
		log:   r.log,
	}, nil
}

func (r *AppletRepo) Rollback() error {
	return r.db.Rollback()
}

func (r *AppletRepo) Commit() error {
	return r.db.Commit()
}

func (r *AppletRepo) GetUserByUsername(ctx context.Context, username string) (*ent.User, error) {
	return r.db.MainDB().User.Query().Where(user.UsernameEQ(username)).First(ctx)
}

func (r *AppletRepo) GetUserByOpenID(ctx context.Context, openID string) (*ent.User, error) {
	return r.db.MainDB().User.Query().Where(user.OpenIDEQ(openID)).Only(ctx)
}

func (r *AppletRepo) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return r.db.MainDB().User.Get(ctx, id)
}

func (r *AppletRepo) CreateUser(ctx context.Context, req *CreateUser) (*ent.User, error) {
	return r.db.MainDB().User.Create().
		SetOpenID(req.OpenID).
		SetNickname(req.Nickname).
		SetAvatarURL(req.AvatarURL).
		SetLoginTime(time.Now()).
		SetOrigin(int(req.Origin)).
		Save(ctx)
}

func (r *AppletRepo) UpdateUser(ctx context.Context, req *UpdateUser) (*ent.User, error) {
	update := r.db.MainDB().User.UpdateOneID(req.ID)

	if req.Nickname != "" {
		update = update.SetNickname(req.Nickname)
	}

	if req.Phone != "" {
		update = update.SetPhone(req.Phone)
	}

	if req.AvatarURL != "" {
		update = update.SetAvatarURL(req.AvatarURL)
	}

	return update.Save(ctx)
}

func (r *AppletRepo) UpdatePassword(ctx context.Context, userID int, passwdhash string) (*ent.User, error) {
	return r.db.MainDB().User.UpdateOneID(userID).SetPassword(passwdhash).Save(ctx)
}

func (r *AppletRepo) UpdateUserScenicArea(ctx context.Context, id int, scenicAreaID int) (*ent.User, error) {
	return r.db.MainDB().User.UpdateOneID(id).SetScenicAreaID(scenicAreaID).Save(ctx)
}

func (r *AppletRepo) GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error) {
	return r.db.MainDB().ScenicArea.Get(ctx, id)
}

func (r *AppletRepo) GetScenicAreas(ctx context.Context) ([]*ent.ScenicArea, error) {
	return r.db.MainDB().ScenicArea.Query().All(ctx)
}

func (r *AppletRepo) GetPOIs(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error) {
	return r.db.GetScenicAreaPois(ctx, scenicAreaID, nil)
}

func (r *AppletRepo) GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error) {
	return r.db.MainDB().Poi.Query().Where(poi.IDIn(ids...)).All(ctx)
}

func (r *AppletRepo) GetPoi(ctx context.Context, id int) (*ent.Poi, error) {
	return r.db.MainDB().Poi.Get(ctx, id)
}

func (r *AppletRepo) GetAliveCars(ctx context.Context, req *GetCars) ([]*ent.Car, error) {
	query := r.db.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(req.ScenicAreaID)).
		Where(car.AliveTimeGT(time.Now().Add(-2 * time.Second)))

	if len(req.State) > 0 {
		query.Where(car.StateIn(req.State...))
	}
	if len(req.UseState) > 0 {
		query.Where(car.UseStateIn(req.UseState...))
	}
	if len(req.DrivingState) > 0 {
		query.Where(car.DrivingStateIn(req.DrivingState...))
	}

	return query.All(ctx)
}

func (r *AppletRepo) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.MainDB().Car.Get(ctx, id)
}

func (r *AppletRepo) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	return r.db.GetCarByDeviceID(ctx, deviceID)
}

func (r *AppletRepo) GetModel(ctx context.Context, id int) (*ent.CarsModels, error) {
	return r.db.MainDB().CarsModels.Get(ctx, id)
}

func (r *AppletRepo) GetChargeStrategy(ctx context.Context, req *GetChargeStrategy) (*ent.BillingStrategy, error) {
	return r.db.MainDB().BillingStrategy.Query().
		Where(billingstrategy.ScenicAreaIDEQ(req.ScenicAreaID)).
		Where(billingstrategy.ModelIDEQ(req.ModelID)).
		Only(ctx)
}

func (r *AppletRepo) GetFile(ctx context.Context, id int) (*ent.File, error) {
	return r.db.MainDB().File.Get(ctx, id)
}

func (r *AppletRepo) GetFiles(ctx context.Context, ids []int) ([]*ent.File, error) {
	return r.db.MainDB().File.Query().Where(file.IDIn(ids...)).All(ctx)
}

func (r *AppletRepo) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return r.db.MainDB().Order.Get(ctx, id)
}

func (r *AppletRepo) GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error) {
	return r.db.MainDB().Order.Query().Where(order.OrderNoEQ(orderNo)).Only(ctx)
}

func (r *AppletRepo) UpdateOrderDepositPaid(ctx context.Context, req *UpdateOrderDepositPaid) (*ent.Order, error) {
	return r.db.MainDB().Order.UpdateOneID(req.OrderID).
		Where(order.OrderStateEQ(fieldstate.OrderState_PendingDeposit)).
		Where(order.DepositAmountEQ(int(req.DepositAmount))).
		SetOrderState(fieldstate.OrderState_PendingUseCar).
		SetDepositState(fieldstate.DepositState_Paid).
		Save(ctx)
}

func (r *AppletRepo) UpdateCarBooking(ctx context.Context, req *UpdateCarBooking) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(req.CarID).
		Where(car.StateEQ(fieldstate.CarState_OnOperating)).
		Where(car.UseStateEQ(fieldstate.CarUseState_Idle)).
		// Where(car.DrivingStateEQ(运营锁车))
		SetUseState(fieldstate.CarUseState_Booking).
		SetUseOrderID(req.OrderID).
		Save(ctx)
}

func (r *AppletRepo) UpdateCarIdle(ctx context.Context, req *UpdateCarIdle) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(req.CarID).
		Where(car.StateEQ(fieldstate.CarState_OnOperating)).
		Where(car.UseOrderIDEQ(req.OrderID)).
		SetUseState(fieldstate.CarUseState_Idle).
		SetUseOrderID(0).
		Save(ctx)
}

func (r *AppletRepo) FindOrderList(ctx context.Context, req *FindOrderList) (int, []*ent.Order, error) {
	query := r.db.MainDB().Order.Query().Where(order.UserIDEQ(req.UserID))
	if len(req.States) > 0 {
		query.Where(order.OrderStateIn(req.States...))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(order.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

func (r *AppletRepo) GetOrderStats(ctx context.Context, userID int) (*OrderStats, error) {
	var rows []struct {
		OrderState int `json:"order_state"`
		Count      int `json:"count"`
	}

	err := r.db.MainDB().Order.Query().Where(order.UserIDEQ(userID)).
		GroupBy(order.FieldOrderState).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	var stats OrderStats
	// 0-待付押金、1-待使用、2-进行中、4-待退押金、5-已完成、6-已取消
	for _, row := range rows {
		switch row.OrderState {
		case 1, 2:
			stats.DoingCount += row.Count
		case 4:
			stats.RefundingCount += row.Count
		case 5:
			stats.FinishCount += row.Count
		case 6:
			stats.CancelCount += row.Count
		}
	}

	return &stats, nil
}

func (r *AppletRepo) GetNearbyPOIs(ctx context.Context, deviceID string) ([]cache.PoiDis, error) {
	pois, err := r.cache.GetNearbyPOIs(ctx, deviceID)
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return nil, err
		}
	}
	return pois, nil
}

func (r *AppletRepo) AddFeedback(ctx context.Context, userID int, scenicAreaID int, content string) (*ent.Feedback, error) {
	return r.db.MainDB().Feedback.Create().
		SetUserID(userID).
		SetScenicAreaID(scenicAreaID).
		SetContent(content).
		Save(ctx)
}

func (r *AppletRepo) UpdateUserLoginTime(ctx context.Context, id int) error {
	return r.db.MainDB().User.UpdateOneID(id).SetLoginTime(time.Now()).Exec(ctx)
}

func (r *AppletRepo) GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error) {
	return r.db.MainDB().Route.Query().Where(route.ScenicAreaIDEQ(scenicAreaID)).All(ctx)
}
