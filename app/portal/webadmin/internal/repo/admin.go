package repo

import (
	"context"
	"fmt"
	"time"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/access"
	"grmicro/pkg/data/database/ent/account"
	"grmicro/pkg/data/database/ent/appversion"
	"grmicro/pkg/data/database/ent/billingstrategy"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/caralarm"
	"grmicro/pkg/data/database/ent/carcumulative"
	"grmicro/pkg/data/database/ent/carlogupload"
	"grmicro/pkg/data/database/ent/carsflight"
	"grmicro/pkg/data/database/ent/carsmodels"
	"grmicro/pkg/data/database/ent/carsmodelsgroups"
	"grmicro/pkg/data/database/ent/carsmodelsgroupsparams"
	"grmicro/pkg/data/database/ent/carsoperatelog"
	"grmicro/pkg/data/database/ent/coupon"
	"grmicro/pkg/data/database/ent/feedback"
	"grmicro/pkg/data/database/ent/file"
	"grmicro/pkg/data/database/ent/operationuser"
	"grmicro/pkg/data/database/ent/order"
	"grmicro/pkg/data/database/ent/orderappeal"
	"grmicro/pkg/data/database/ent/orderrefund"
	"grmicro/pkg/data/database/ent/paytxbill"
	"grmicro/pkg/data/database/ent/poi"
	"grmicro/pkg/data/database/ent/poiextendyokee"
	"grmicro/pkg/data/database/ent/profitreceiver"
	"grmicro/pkg/data/database/ent/role"
	"grmicro/pkg/data/database/ent/route"
	"grmicro/pkg/data/database/ent/scenicarea"
	"grmicro/pkg/data/database/ent/scenicareamap"
	"grmicro/pkg/data/database/ent/sshaccount"
	"grmicro/pkg/data/database/ent/statsdaily"
	"grmicro/pkg/data/database/ent/statsdailycar"
	"grmicro/pkg/data/database/ent/statsdailyscenicarea"
	"grmicro/pkg/data/database/ent/statshourlycar"
	"grmicro/pkg/data/database/ent/statshourlyscenicarea"
	"grmicro/pkg/data/database/ent/systemconfig"
	"grmicro/pkg/data/database/ent/systemlog"
	"grmicro/pkg/data/database/ent/user"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/errc"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/go-kratos/kratos/v2/log"
)

type AdminRepo struct {
	mysql *database.Database
	redis *cache.Cache
	log   *log.Helper
}

func NewAdminRepo(mysql *database.Database, redis *cache.Cache, logger log.Logger) IAdminRepo {
	return &AdminRepo{
		mysql: mysql,
		redis: redis,
		log:   log.NewHelper(logger),
	}
}

func (r *AdminRepo) FindScenicAreaList(ctx context.Context, req *FindScenicAreaList) (int, []*ent.ScenicArea, error) {

	query := r.mysql.MainDB().ScenicArea.Query()
	if req.SearchName != "" {
		query.Where(scenicarea.NameContains(req.SearchName))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(scenicarea.IDIn(req.ScenicAreaIDs...))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}
	return count, list, nil
}

func (r *AdminRepo) FindScenicAreaListByName(ctx context.Context, name string) ([]*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.Query().Where(scenicarea.NameContains(name)).All(ctx)
}

func (r *AdminRepo) FindScenicAreaListByIDs(ctx context.Context, ids []int) ([]*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.Query().Where(scenicarea.IDIn(ids...)).All(ctx)
}

func (r *AdminRepo) GetScenicArea(ctx context.Context, id int) (*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.Get(ctx, id)
}

func (r *AdminRepo) GetScenicAreaExtendYokee(ctx context.Context, extendYokeeId int) (*ent.ScenicAreaExtendYokee, error) {
	return r.mysql.MainDB().ScenicAreaExtendYokee.Get(ctx, extendYokeeId)
}

func (r *AdminRepo) GetScenicAreaList(ctx context.Context, scenicAreaIDs []int) ([]*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.Query().
		Where(scenicarea.IDIn(scenicAreaIDs...)).
		All(ctx)
}

func (r *AdminRepo) GetAllScenicAreaIDs(ctx context.Context) ([]int, error) {
	return r.mysql.MainDB().ScenicArea.Query().IDs(ctx)
}

func (r *AdminRepo) CreateScenicArea(ctx context.Context, req *CreateScenicArea) (*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.Create().
		SetCode(req.Code).
		SetName(req.Name).
		SetAddress(req.Address).
		SetManager(req.Manager).
		SetPhone(req.Phone).
		SetTimezone(req.Timezone).
		SetMchID(req.MchId).
		SetMchName(req.MchName).
		SetWgsLon(req.WgsLon).
		SetWgsLat(req.WgsLat).
		SetGcjLon(req.GcjLon).
		SetGcjLat(req.GcjLat).
		SetBdLon(req.BdLon).
		SetBdLat(req.BdLat).
		Save(ctx)
}

func (r *AdminRepo) CreateScenicAreaExtendYokee(ctx context.Context, req *CreateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error) {
	return r.mysql.MainDB().ScenicAreaExtendYokee.Create().
		SetID(req.ScenicAreaId).
		SetScenicAreaID(req.ScenicAreaId).
		SetYokeeAppID(req.YokeeAppId).
		SetYokeeAppKey(req.YokeeAppKey).
		SetYokeeOrgID(req.YokeeOrgId).
		SetYokeeOrgName(req.YokeeOrgName).
		SetYokeeStationID(req.YokeeStationId).
		SetYokeeStationName(req.YokeeStationName).
		Save(ctx)
}

func (r *AdminRepo) UpdateScenicAreaExtendYokee(ctx context.Context, req *UpdateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error) {
	return r.mysql.MainDB().ScenicAreaExtendYokee.UpdateOneID(req.ExtendYokeeID).
		SetYokeeAppID(req.YokeeAppId).
		SetYokeeAppKey(req.YokeeAppKey).
		SetYokeeOrgID(req.YokeeOrgId).
		SetYokeeOrgName(req.YokeeOrgName).
		SetYokeeStationID(req.YokeeStationId).
		SetYokeeStationName(req.YokeeStationName).
		Save(ctx)
}

func (r *AdminRepo) UpdateScenicArea(ctx context.Context, req *UpdateScenicArea) (*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.UpdateOneID(req.ID).
		SetCode(req.Code).
		SetName(req.Name).
		SetAddress(req.Address).
		SetManager(req.Manager).
		SetPhone(req.Phone).
		SetTimezone(req.Timezone).
		SetMchID(req.MchId).
		SetMchName(req.MchName).
		SetWgsLon(req.WgsLon).
		SetWgsLat(req.WgsLat).
		SetGcjLon(req.GcjLon).
		SetGcjLat(req.GcjLat).
		SetBdLon(req.BdLon).
		SetBdLat(req.BdLat).
		Save(ctx)
}

func (r *AdminRepo) UpdateScenicAreaExtendYokeeId(ctx context.Context, scenicAreaId int, extendYokeeId int) (*ent.ScenicArea, error) {
	return r.mysql.MainDB().ScenicArea.UpdateOneID(scenicAreaId).
		SetExtendYokeeID(extendYokeeId).
		Save(ctx)
}

func (r *AdminRepo) DeleteScenicArea(ctx context.Context, id int) error {
	return r.mysql.MainDB().ScenicArea.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) DeleteScenicAreaExtendYokee(ctx context.Context, id int) error {
	return r.mysql.MainDB().ScenicAreaExtendYokee.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) FindAccountList(ctx context.Context, req *FindAccountList) (int, []*ent.Account, error) {
	query := r.mysql.MainDB().Account.Query()

	if req.Name != "" {
		query.Where(account.NameContains(req.Name))
	}

	if req.Account != "" {
		query.Where(account.AccountContains(req.Account))
	}

	if len(req.ScenicAreaIDs) != 0 {
		query.Where(account.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}

	if req.RoleID != 0 {
		query.Where(account.RoleIDEQ(req.RoleID))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	lists, err := query.Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query all error: %w", err)
	}
	return total, lists, nil
}

func (r *AdminRepo) GetAccount(ctx context.Context, id int) (*ent.Account, error) {
	return r.mysql.MainDB().Account.Get(ctx, id)
}

func (r *AdminRepo) FindAccount(ctx context.Context, id int, scenicAreaIDs []int) (*ent.Account, error) {
	query := r.mysql.MainDB().Account.Query().Where(account.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query.Where(account.ScenicAreaIDIn(scenicAreaIDs...))
	}
	info, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) FindAccountByAccount(ctx context.Context, a string) (*ent.Account, error) {
	info, err := r.mysql.MainDB().Account.
		Query().
		Where(account.AccountEQ(a)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateAccount(ctx context.Context, req *CreateAccount) (*ent.Account, error) {
	create := r.mysql.MainDB().Account.
		Create().
		SetName(req.Name).
		SetAccount(req.Account).
		SetPassword(req.Password).
		SetRoleID(req.RoleID).
		SetIsSuper(req.IsSuper)

	if req.ScenicAreaID > 0 {
		create.SetScenicAreaID(req.ScenicAreaID)
	}

	return create.Save(ctx)
}

func (r *AdminRepo) UpdateAccount(ctx context.Context, req *UpdateAccount) (int, error) {
	update := r.mysql.MainDB().Account.Update().Where(account.IDEQ(req.ID)).
		SetName(req.Name).
		SetRoleID(req.RoleID).
		SetScenicAreaID(req.ScenicAreaID).
		SetIsSuper(req.IsSuper)

	if req.ScenicAreaID > 0 {
		update.SetScenicAreaID(req.ScenicAreaID)
	} else {
		update.ClearScenicAreaID()
	}

	return update.Save(ctx)
}

// UpdateAccountPassword 修改账号密码
func (r *AdminRepo) UpdateAccountPassword(ctx context.Context, req *UpdateAccountPassword) (int, error) {
	return r.mysql.MainDB().Account.Update().
		Where(account.IDEQ(req.ID)).
		SetPassword(req.Password).
		Save(ctx)
}

// UpdateAccountTokenHash 修改账号tokenHash
func (r *AdminRepo) UpdateAccountTokenHash(ctx context.Context, req *UpdateAccountTokenHash) (*ent.Account, error) {
	return r.mysql.MainDB().Account.UpdateOneID(req.ID).
		SetTokenHash(req.TokenHash).
		Save(ctx)
}

func (r *AdminRepo) DelAccount(ctx context.Context, id int, scenicAreaIDs []int) (int, error) {
	// 尝试删除ID为id的背景景区
	query := r.mysql.MainDB().Account.Delete().Where(account.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query.Where(account.ScenicAreaIDIn(scenicAreaIDs...))
	}

	affectedRows, err := query.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) FindRoleCount(ctx context.Context, req *ListBaseRequest) (int, error) {
	q := r.mysql.MainDB().Role.Query()

	// 如果Name不为空，则添加模糊匹配条件
	if req.SearchName != "" {
		q = q.Where(role.NameContains(req.SearchName))
	}

	// 查询总条数
	totalCount, err := q.
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return totalCount, nil

}

func (r *AdminRepo) FindRoleListPage(ctx context.Context, req *ListBaseRequest) ([]*ent.Role, error) {
	q := r.mysql.MainDB().Role.Query()
	if req.SearchName != "" {
		q = q.Where(role.NameContains(req.SearchName))
	}

	lists, err := q.Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindRole(ctx context.Context, id int) (*ent.Role, error) {
	info, err := r.mysql.MainDB().Role.
		Query().
		Where(role.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateRole(ctx context.Context, req *ent.Role) (*ent.Role, error) {
	saved, err := r.mysql.MainDB().Role.
		Create().
		SetName(req.Name).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *AdminRepo) UpdateRole(ctx context.Context, req *ent.Role) (int, error) {

	// 更新操作
	update := r.mysql.MainDB().Role.Update().Where(role.IDEQ(req.ID))
	if req.Name != "" {
		update = update.SetName(req.Name)
	}

	// 执行更新操作并保存结果
	reqData, err := update.Save(ctx)
	if err != nil {
		return 0, err
	}

	return reqData, nil
}

func (r *AdminRepo) DelRole(ctx context.Context, id int) (int, error) {
	// 尝试删除ID为id的背景景区
	affectedRows, err := r.mysql.MainDB().Role.
		Delete().
		Where(role.IDEQ(id)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) UpdateRoleToAccess(ctx context.Context, req *BackgroundRoleAccess) (int, error) {
	// 更新操作
	return r.mysql.MainDB().Role.Update().
		Where(role.IDEQ(req.ID)).
		SetAccessIds(req.AccessIDs).
		Save(ctx)
}

func (r *AdminRepo) FindAccessList(ctx context.Context) ([]*ent.Access, error) {
	lists, err := r.mysql.MainDB().Access.
		Query().
		All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindAccessListByIds(ctx context.Context, ids []int) ([]*ent.Access, error) {

	lists, err := r.mysql.MainDB().Access.Query().Where(access.IDIn(ids...)).All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindAccess(ctx context.Context, id int) (*ent.Access, error) {
	info, err := r.mysql.MainDB().Access.
		Query().
		Where(access.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateAccess(ctx context.Context, req *ent.Access) (*ent.Access, error) {

	saved, err := r.mysql.MainDB().Access.
		Create().
		SetName(req.Name).
		SetPid(req.Pid).
		SetURL(req.URL).
		SetSort(req.Sort).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *AdminRepo) CreateSystemAccess(ctx context.Context, sal []*ent.Access) error {
	for _, acc := range sal {
		res, err := r.mysql.MainDB().Access.Get(ctx, acc.ID)
		if err != nil {
			if !ent.IsNotFound(err) {
				return fmt.Errorf("db.Get access error: %w", err)
			}
			_, err = r.mysql.MainDB().Access.Create().
				SetID(acc.ID).
				SetPid(acc.Pid).
				SetCode(acc.Code).
				SetName(acc.Name).
				SetURL(acc.URL).
				SetSort(acc.Sort).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("db.Create system access error: %w", err)
			}

		} else if res.Pid != acc.Pid || res.Code != acc.Code || res.Name != acc.Name || res.URL != acc.URL || res.Sort != acc.Sort {
			_, err = r.mysql.MainDB().Access.UpdateOneID(acc.ID).
				SetPid(acc.Pid).
				SetCode(acc.Code).
				SetName(acc.Name).
				SetURL(acc.URL).
				SetSort(acc.Sort).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("db.Update system access error: %w", err)
			}
		}
	}

	return nil
}

func (r *AdminRepo) CreateSystemAccessSentinel(ctx context.Context, id int) error {
	SentinelCode := "_AccessSentinel"
	acc, err := r.mysql.MainDB().Access.Get(ctx, id)
	if err != nil {
		if !ent.IsNotFound(err) {
			return fmt.Errorf("db.GetAccess error: %w", err)
		}
		err = r.mysql.MainDB().Access.Create().
			SetID(id).
			SetPid(0).
			SetCode(SentinelCode).
			SetName("边界哨兵").
			SetURL("").
			SetSort(0).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("db.create access sentinel error: %w", err)
		}

		err = r.mysql.MainDB().Access.DeleteOneID(id).Exec(ctx)
		if err != nil {
			return fmt.Errorf("db.Delete access sentinel error: %w", err)
		}

	} else if acc.Code == SentinelCode {
		err = r.mysql.MainDB().Access.DeleteOneID(id).Exec(ctx)
		if err != nil {
			return fmt.Errorf("db.Delete access sentinel error: %w", err)
		}
	}

	return nil
}

func (r *AdminRepo) UpdateAccess(ctx context.Context, req *ent.Access) (int, error) {

	// 更新操作
	update := r.mysql.MainDB().Access.Update().Where(access.IDEQ(req.ID))
	if req.Name != "" {
		update = update.SetName(req.Name)
	}
	if req.URL != "" {
		update = update.SetURL(req.URL)
	}
	if req.Sort > 0 {
		update = update.SetSort(req.Sort)
	}
	if req.Pid > 0 {
		update = update.SetPid(req.Pid)
	}
	// 执行更新操作并保存结果
	reqData, err := update.Save(ctx)
	if err != nil {
		return 0, err
	}

	return reqData, nil
}

func (r *AdminRepo) DelAccess(ctx context.Context, id int) (int, error) {
	// 尝试删除ID为id的背景景区
	affectedRows, err := r.mysql.MainDB().Access.
		Delete().
		Where(access.IDEQ(id)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) FindCarsModelsCount(ctx context.Context, req *ListBaseRequest) (int, error) {
	q := r.mysql.MainDB().CarsModels.Query()

	// 如果Name不为空，则添加模糊匹配条件
	if req.SearchName != "" {
		// q = q.Where(carsmodels.ModelNameContains(req.SearchName))
		q.Where(carsmodels.Or(carsmodels.ModelNameContains(req.SearchName),
			carsmodels.ModelRemarkContains(req.SearchName)))
	}

	// 查询总条数
	totalCount, err := q.Count(ctx)
	if err != nil {
		return 0, err
	}
	return totalCount, nil
}

func (r *AdminRepo) GetCarCountByModel(ctx context.Context, modelID int) (int, error) {
	// r.mysql.MainDB().CarsModels.Query().Where(carsmodels)
	return 0, nil
}

func (r *AdminRepo) FindCarsModelsListPage(ctx context.Context, req *ListBaseRequest) ([]*ent.CarsModels, error) {

	q := r.mysql.MainDB().CarsModels.Query()
	if req.SearchName != "" {
		q.Where(carsmodels.Or(carsmodels.ModelNameContains(req.SearchName),
			carsmodels.ModelRemarkContains(req.SearchName)))
	}

	lists, err := q.Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindCarsModelsListByIds(ctx context.Context, ids []int) ([]*ent.CarsModels, error) {

	lists, err := r.mysql.MainDB().CarsModels.
		Query().
		Where(carsmodels.IDIn(ids...)).
		All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindCarsModels(ctx context.Context, id int) (*ent.CarsModels, error) {
	info, err := r.mysql.MainDB().CarsModels.
		Query().
		Where(carsmodels.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateCarsModels(ctx context.Context, req *ent.CarsModels) (*ent.CarsModels, error) {
	saved, err := r.mysql.MainDB().CarsModels.
		Create().
		SetModelName(req.ModelName).
		SetModelRemark(req.ModelRemark).
		SetVehicleDescFileID(req.VehicleDescFileID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *AdminRepo) UpdateCarsModels(ctx context.Context, req *ent.CarsModels) (int, error) {
	// 更新操作
	update := r.mysql.MainDB().CarsModels.Update().Where(carsmodels.IDEQ(req.ID))
	if req.ModelName != "" {
		update = update.SetModelName(req.ModelName)
	}
	if req.ModelRemark != "" {
		update = update.SetModelRemark(req.ModelRemark)
	}
	if req.VehicleDescFileID > 0 {
		update = update.SetVehicleDescFileID(req.VehicleDescFileID)
	}

	// 执行更新操作并保存结果
	reqData, err := update.Save(ctx)
	if err != nil {
		return 0, err
	}

	return reqData, nil
}

func (r *AdminRepo) UpdateModelCarIncr(ctx context.Context, modelID int) (*ent.CarsModels, error) {
	return r.mysql.MainDB().CarsModels.UpdateOneID(modelID).AddCarIncr(1).Save(ctx)
}

func (r *AdminRepo) DelCarsModels(ctx context.Context, id int) (int, error) {
	// 尝试删除ID为id的背景景区
	affectedRows, err := r.mysql.MainDB().CarsModels.
		Delete().
		Where(carsmodels.IDEQ(id)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) FindCarsModelsGroupsCount(ctx context.Context, req *ListBaseRequest) (int, error) {

	q := r.mysql.MainDB().CarsModelsGroups.Query().Where(carsmodelsgroups.ModelIDEQ(req.ModelID))

	// 如果Name不为空，则添加模糊匹配条件
	if req.SearchName != "" {
		q = q.Where(carsmodelsgroups.GroupNameContains(req.SearchName))
	}

	// 查询总条数
	totalCount, err := q.
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return totalCount, nil

}

func (r *AdminRepo) FindCarsModelsGroupsListPage(ctx context.Context, req *ListBaseRequest) ([]*ent.CarsModelsGroups, error) {

	q := r.mysql.MainDB().CarsModelsGroups.Query().Where(carsmodelsgroups.ModelIDEQ(req.ModelID))
	if req.SearchName != "" {
		q = q.Where(carsmodelsgroups.GroupNameContains(req.SearchName))
	}

	lists, err := q.Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindCarsModelsGroupsListByIds(ctx context.Context, ids []int) ([]*ent.CarsModelsGroups, error) {

	lists, err := r.mysql.MainDB().CarsModelsGroups.
		Query().
		Where(carsmodelsgroups.IDIn(ids...)).
		All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindCarsModelsGroups(ctx context.Context, id int) (*ent.CarsModelsGroups, error) {

	info, err := r.mysql.MainDB().CarsModelsGroups.
		Query().
		Where(carsmodelsgroups.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateCarsModelsGroups(ctx context.Context, req *ent.CarsModelsGroups) (*ent.CarsModelsGroups, error) {

	saved, err := r.mysql.MainDB().CarsModelsGroups.
		Create().
		SetGroupName(req.GroupName).
		SetModelID(req.ModelID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *AdminRepo) UpdateCarsModelsGroups(ctx context.Context, req *ent.CarsModelsGroups) (int, error) {

	// 更新操作
	update := r.mysql.MainDB().CarsModelsGroups.Update().Where(carsmodelsgroups.IDEQ(req.ID))
	if req.GroupName != "" {
		update = update.SetGroupName(req.GroupName)
	}
	// 执行更新操作并保存结果
	reqData, err := update.Save(ctx)
	if err != nil {
		return 0, err
	}

	return reqData, nil
}

func (r *AdminRepo) DelCarsModelsGroups(ctx context.Context, id int) (int, error) {
	// 尝试删除ID为id的背景景区
	affectedRows, err := r.mysql.MainDB().CarsModelsGroups.
		Delete().
		Where(carsmodelsgroups.IDEQ(id)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) FindCarsModelsParamsList(ctx context.Context, param *FindCarsModelsParamsList) (int, []*ent.CarsModelsGroupsParams, error) {
	query := r.mysql.MainDB().CarsModelsGroupsParams.Query().Where(carsmodelsgroupsparams.GroupIDEQ(param.GroupID))
	if param.SearchName != "" {
		query.Where(carsmodelsgroupsparams.ParamNameContains(param.SearchName))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	params, err := query.Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, params, nil
}

func (r *AdminRepo) FindCarsModelsParams(ctx context.Context, id int) (*ent.CarsModelsGroupsParams, error) {
	params, err := r.mysql.MainDB().CarsModelsGroupsParams.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return params, err
}

func (r *AdminRepo) CreateCarsModelsParams(ctx context.Context, param *CreateCarsModelsParams) (*ent.CarsModelsGroupsParams, error) {
	create := r.mysql.MainDB().CarsModelsGroupsParams.Create().
		SetModelID(int(param.ModelId)).
		SetGroupID(int(param.GroupId)).
		SetParamRemark(param.ParamRemark).
		SetParamName(param.ParamName)

	switch param.ParamType {
	case "int":
		return create.SetParamType(carsmodelsgroupsparams.ParamTypeInt).
			SetValueRange(param.ValueRange).
			Save(ctx)
	case "double":
		return create.SetParamType(carsmodelsgroupsparams.ParamTypeDouble).
			SetValueRange(param.ValueRange).
			Save(ctx)
	case "string":
		return create.SetParamType(carsmodelsgroupsparams.ParamTypeString).
			SetValueRange(param.ValueRange).
			Save(ctx)
	default:
		return nil, fmt.Errorf("param type error")
	}
}

func (r *AdminRepo) UpdateCarsModelsParams(ctx context.Context, param *UpdateCarsModelsParams) (*ent.CarsModelsGroupsParams, error) {
	update := r.mysql.MainDB().CarsModelsGroupsParams.UpdateOneID(param.Id).
		SetParamRemark(param.ParamRemark).
		SetParamName(param.ParamName)

	switch param.ParamType {
	case "int":
		return update.SetParamType(carsmodelsgroupsparams.ParamTypeInt).
			SetValueRange(param.ValueRange).
			Save(ctx)
	case "double":
		return update.SetParamType(carsmodelsgroupsparams.ParamTypeDouble).
			SetValueRange(param.ValueRange).
			Save(ctx)
	case "string":
		return update.SetParamType(carsmodelsgroupsparams.ParamTypeString).
			SetValueRange(param.ValueRange).
			Save(ctx)
	default:
		return nil, fmt.Errorf("param type error")
	}
}

func (r *AdminRepo) DeleteCarsModelsParams(ctx context.Context, id int) error {
	return r.mysql.MainDB().CarsModelsGroupsParams.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) FindCarsCount(ctx context.Context, req *CarsListRequest) (int, error) {
	query := r.mysql.MainDB().Car.Query()

	if req.CarName != "" {
		query.Where(car.CarNameContains(req.CarName))
	}
	if req.DeviceID != "" {
		query.Where(car.DeviceIDContains(req.DeviceID))
	}
	if req.LicensePlate != "" {
		query.Where(car.LicensePlateContains(req.LicensePlate))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(car.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}
	if req.ModelID > 0 {
		query.Where(car.ModelIDEQ(req.ModelID))
	}
	if req.Status > 0 {
		query.Where(car.StateEQ(req.Status))
	}
	if req.UseStatus > 0 {
		query.Where(car.UseStateEQ(req.UseStatus))
	}

	// 查询总条数
	totalCount, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return totalCount, nil
}

func (r *AdminRepo) FindCarsListPage(ctx context.Context, req *CarsListRequest) ([]*ent.Car, error) {
	query := r.mysql.MainDB().Car.Query().WithBackgroundScenicArea().WithCarsModels()
	if req.CarName != "" {
		query.Where(car.CarNameContains(req.CarName))
	}
	if req.DeviceID != "" {
		query.Where(car.DeviceIDContains(req.DeviceID))
	}
	if req.LicensePlate != "" {
		query.Where(car.LicensePlateContains(req.LicensePlate))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(car.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}
	if req.ModelID > 0 {
		query.Where(car.ModelIDEQ(req.ModelID))
	}
	if req.Status > 0 {
		query.Where(car.StateEQ(req.Status))
	}
	if req.UseStatus > 0 {
		query.Where(car.UseStateEQ(req.UseStatus))
	}

	lists, err := query.Order(car.ByID(sql.OrderDesc())).Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}

	return lists, nil
}

func (r *AdminRepo) FindCarsListByIds(ctx context.Context, ids []int, scenicAreaID int) ([]*ent.Car, error) {

	lists, err := r.mysql.MainDB().Car.Query().
		Where(car.IDIn(ids...)).
		Where(car.ScenicAreaIDEQ(scenicAreaID)).
		All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return lists, nil
}

func (r *AdminRepo) FindCars(ctx context.Context, id int, scenicAreaIDs []int) (*ent.Car, error) {

	query := r.mysql.MainDB().Car.Query().Where(car.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query.Where(car.ScenicAreaIDIn(scenicAreaIDs...))
	}

	info, err := query.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) FindCarByDevice(ctx context.Context, deviceID string) (*ent.Car, error) {

	info, err := r.mysql.MainDB().Car.
		Query().
		Where(car.DeviceIDEQ(deviceID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) FindCarByActivateCode(ctx context.Context, activateCode string) (*ent.Car, error) {
	info, err := r.mysql.MainDB().Car.Query().
		Where(car.ActivateCodeEQ(activateCode)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return info, nil
}

func (r *AdminRepo) CreateCars(ctx context.Context, req *ent.Car) (*ent.Car, error) {
	saved, err := r.mysql.MainDB().Car.
		Create().
		SetCarName(req.CarName).
		SetScenicAreaID(req.ScenicAreaID).
		SetDeviceID(req.DeviceID).
		SetActivateCode(req.ActivateCode).
		SetModelID(req.ModelID).
		SetImages(nil).
		SetProduceTime(req.ProduceTime).
		SetPassengers(req.Passengers).
		SetLicensePlate(req.LicensePlate).
		SetPowerThreshold(req.PowerThreshold).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *AdminRepo) CreateCarExtendYokee(ctx context.Context, req *CreateCarExtendYokee) (*ent.CarExtendYokee, error) {
	return r.mysql.MainDB().CarExtendYokee.Create().
		SetID(req.CarId).
		SetCarID(req.CarId).
		SetYokeeVehicleID(req.YokeeVehicleId).
		SetYokeeVehicleName(req.YokeeVehicleName).
		Save(ctx)
}

func (r *AdminRepo) UpdateCars(ctx context.Context, req *ent.Car) (int, error) {

	// 更新操作
	update := r.mysql.MainDB().Car.Update().Where(car.IDEQ(req.ID))
	if req.CarName != "" {
		update = update.SetCarName(req.CarName)
	}
	if req.ScenicAreaID != 0 {
		update = update.SetScenicAreaID(req.ScenicAreaID)
	}
	if req.ModelID != 0 {
		update = update.SetModelID(req.ModelID)
	}
	if !req.ProduceTime.IsZero() {
		update = update.SetProduceTime(req.ProduceTime)
	}
	if req.Passengers != 0 {
		update = update.SetPassengers(req.Passengers)
	}
	if req.LicensePlate != "" {
		update = update.SetLicensePlate(req.LicensePlate)
	}
	if req.PowerThreshold > 0 {
		update = update.SetPowerThreshold(req.PowerThreshold)
	}
	// 执行更新操作并保存结果
	reqData, err := update.Save(ctx)
	if err != nil {
		return 0, err
	}

	return reqData, nil
}

func (r *AdminRepo) UpdateCarExtendYokee(ctx context.Context, req *UpdateCarExtendYokee) (*ent.CarExtendYokee, error) {
	return r.mysql.MainDB().CarExtendYokee.UpdateOneID(req.ExtendYokeeId).
		SetYokeeVehicleID(req.YokeeVehicleId).
		SetYokeeVehicleName(req.YokeeVehicleName).
		Save(ctx)
}

func (r *AdminRepo) UnbindCars(ctx context.Context, id int) (int, error) {
	// return r.mysql.MainDB().Car.Update().Where(car.IDEQ(id)).
	// 	SetBindingStatus(0).
	// 	Save(ctx)
	return 0, nil
}

func (r *AdminRepo) DelCars(ctx context.Context, id int, scenicAreaIDs []int) (int, error) {
	// 尝试删除ID为id的背景景区
	query := r.mysql.MainDB().Car.Delete().Where(car.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query.Where(car.ScenicAreaIDIn(scenicAreaIDs...))
	}

	affectedRows, err := query.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return affectedRows, nil
}

func (r *AdminRepo) DelCarExtendYokee(ctx context.Context, extendYokeeId int) error {
	return r.mysql.MainDB().CarExtendYokee.DeleteOneID(extendYokeeId).Exec(ctx)
}

func (r *AdminRepo) FindOperationUserList(ctx context.Context, req *FindOperationUserList) (int, []*ent.OperationUser, error) {

	query := r.mysql.MainDB().OperationUser.Query()
	if req.Username != "" {
		query = query.Where(operationuser.UsernameEQ(req.Username))
	}
	if req.Phone != "" {
		query = query.Where(operationuser.PhoneEQ(req.Phone))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query = query.Where(func(s *sql.Selector) {
			predicates := make([]*sql.Predicate, 0, len(req.ScenicAreaIDs))
			for _, id := range req.ScenicAreaIDs {
				predicates = append(predicates, sqljson.ValueContains(operationuser.FieldScenicAreaIds, id))
			}
			s.Where(sql.Or(predicates...))
		})
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Limit(req.Limit).Offset(req.Offset).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) FindOperationUser(ctx context.Context, id int, scenicAreaIDs []int) (*ent.OperationUser, error) {
	query := r.mysql.MainDB().OperationUser.Query().Where(operationuser.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query = query.Where(func(s *sql.Selector) {
			predicates := make([]*sql.Predicate, 0, len(scenicAreaIDs))
			for _, scenicAreaID := range scenicAreaIDs {
				predicates = append(predicates, sqljson.ValueContains(operationuser.FieldScenicAreaIds, scenicAreaID))
			}
			s.Where(sql.Or(predicates...))
		})
	}

	return query.First(ctx)
}

func (r *AdminRepo) CreateOperationUser(ctx context.Context, req *CreateOperationUser) (*ent.OperationUser, error) {
	return r.mysql.MainDB().OperationUser.Create().
		SetUsername(req.Username).
		SetPhone(req.Phone).
		SetPassword(req.Password).
		SetScenicAreaIds(req.ScenicAreaIDs).
		Save(ctx)
}

func (r *AdminRepo) UpdateOperationUser(ctx context.Context, req *UpdateOperationUser) (*ent.OperationUser, error) {
	return r.mysql.MainDB().OperationUser.UpdateOneID(req.ID).
		SetUsername(req.Username).
		SetPhone(req.Phone).
		SetScenicAreaIds(req.ScenicAreaIDs).
		Save(ctx)
}

func (r *AdminRepo) UpdateOperationUserPassword(ctx context.Context, req *UpdateOperationUserPassword) (int, error) {
	return r.mysql.MainDB().OperationUser.Update().Where(operationuser.IDEQ(req.ID)).
		SetPassword(req.Password).
		Save(ctx)
}

func (r *AdminRepo) DelOperationUser(ctx context.Context, id int, scenicAreaIDs []int) error {
	del := r.mysql.MainDB().OperationUser.DeleteOneID(id)
	if len(scenicAreaIDs) > 0 {
		del = del.Where(func(s *sql.Selector) {
			predicates := make([]*sql.Predicate, 0, len(scenicAreaIDs))
			for _, scenicAreaID := range scenicAreaIDs {
				predicates = append(predicates, sqljson.ValueContains(operationuser.FieldScenicAreaIds, scenicAreaID))
			}
			s.Where(sql.Or(predicates...))
		})
	}
	return del.Exec(ctx)
}

func (r *AdminRepo) FindSystemLogsByIDs(ctx context.Context, ids []uint64) ([]*ent.SystemLog, error) {
	return r.mysql.MainDB().SystemLog.Query().
		Where(systemlog.IDIn(ids...)).
		All(ctx)
}

func (r *AdminRepo) FindSystemLogs(ctx context.Context, req *FindSystemLogsRequest) (int, []*ent.SystemLog, error) {
	q := r.mysql.MainDB().SystemLog.Query()

	// 如果Name不为空，则添加模糊匹配条件
	if req.User != "" {
		q = q.Where(systemlog.UserEQ(req.User))
	}
	if req.ClientIP != "" {
		q = q.Where(systemlog.SourceIPEQ(req.ClientIP))
	}
	if req.ScenicArea != "" {
		q = q.Where(systemlog.ScenicAreaEQ(req.ScenicArea))
	}
	if req.Remark != "" {
		q = q.Where(systemlog.RemarksContains(req.Remark))
	}
	if req.Action != "" {
		q = q.Where(systemlog.ActionEQ(req.Action))
	}
	if req.StartTime > 0 {
		q = q.Where(systemlog.TimestampGTE(int(req.StartTime)))
	}
	if req.EndTime > 0 {
		q = q.Where(systemlog.TimestampLTE(int(req.EndTime)))
	}

	// 查询总条数
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return 0, nil, err
	}

	list, err := q.Offset(req.Offset).Limit(req.Limit).
		Order(systemlog.ByID(sql.OrderDesc())).
		All(ctx)
	if err != nil {
		return 0, nil, err
	}
	return total, list, nil

}

func (r *AdminRepo) CreateSystemLog(ctx context.Context, slog *ent.SystemLog) (*ent.SystemLog, error) {
	systemLog, err := r.mysql.MainDB().SystemLog.
		Create().
		SetUser(slog.User).
		SetSourceIP(slog.SourceIP).
		SetScenicArea(slog.ScenicArea).
		SetAction(slog.Action).
		SetLoginType(slog.LoginType).
		SetContent(slog.Content).
		SetStatus(slog.Status).
		SetRemarks(slog.Remarks).
		SetTimestamp(slog.Timestamp).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return systemLog, nil
}
func (r *AdminRepo) SetRedis(ctx context.Context, key string, val string, time time.Duration) error {

	err := r.redis.Client().Set(ctx, key, val, time).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *AdminRepo) DelRedis(ctx context.Context, key string) error {

	err := r.redis.Client().Del(ctx, key).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *AdminRepo) GetRedis(ctx context.Context, key string) (string, error) {
	// 读取 Redis 键值对
	val, err := r.redis.Client().Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

func (r *AdminRepo) GetRoleInfoByID(ctx context.Context, id int) (*ent.Role, error) {
	info, err := r.mysql.MainDB().Role.
		Query().
		Where(role.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			// 没有找到记录，返回空值和nil错误
			return nil, nil
		}
		return nil, err
	}
	return info, nil

}

// CreateFile 添加文件
func (r *AdminRepo) CreateFile(ctx context.Context, file *ent.File) (*ent.File, error) {
	return r.mysql.CreateFile(ctx, file)
}

// GetFile 获取文件
func (r *AdminRepo) GetFile(ctx context.Context, id int) (*ent.File, error) {
	return r.mysql.MainDB().File.Get(ctx, id)
}

func (r *AdminRepo) GetFilesByIDs(ctx context.Context, ids []int) ([]*ent.File, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.mysql.MainDB().File.Query().Where(file.IDIn(ids...)).All(ctx)
}

// FindFileListByIDs 文件列表（byIDs）
func (r *AdminRepo) FindFileListByIDs(ctx context.Context, ids []int) ([]*ent.File, error) {
	return r.mysql.MainDB().File.Query().Where(file.IDIn(ids...)).All(ctx)
}

// CreatePOI 添加poi点
func (r *AdminRepo) CreatePOI(ctx context.Context, epoi *ent.Poi) (*ent.Poi, error) {
	return r.mysql.CreatePOI(ctx, epoi)
}

// BindPoiExtendYokeeId
func (r *AdminRepo) BindPoiExtendYokeeId(ctx context.Context, poiId int, extendYokeeId int) (*ent.Poi, error) {
	return r.mysql.MainDB().Poi.UpdateOneID(poiId).
		SetExtendYokeeID(extendYokeeId).
		Save(ctx)
}

func (r *AdminRepo) CreatePoiExtendYokee(ctx context.Context, req *CreatePoiExtendYokee) (*ent.PoiExtendYokee, error) {
	return r.mysql.MainDB().PoiExtendYokee.Create().
		SetPoiID(req.PoiId).
		SetYokeeStationID(req.YokeeStationId).
		SetYokeeStationName(req.YokeeStationName).
		SetYokeeStopID(req.YokeeStopId).
		SetYokeeStopName(req.YokeeStopName).
		Save(ctx)
}

func (r *AdminRepo) GetPoiExtendYokee(ctx context.Context, extendYokeeId int) (*ent.PoiExtendYokee, error) {
	return r.mysql.MainDB().PoiExtendYokee.Get(ctx, extendYokeeId)
}

// UpdatePOI 更新poi点
func (r *AdminRepo) UpdatePOI(ctx context.Context, epoi *ent.Poi) (int, error) {
	return r.mysql.MainDB().Poi.Update().Where(poi.IDEQ(epoi.ID)).
		SetName(epoi.Name).
		SetType(epoi.Type).
		SetWgsLon(epoi.WgsLon).
		SetWgsLat(epoi.WgsLat).
		SetGcjLon(epoi.GcjLon).
		SetGcjLat(epoi.GcjLat).
		SetBdLon(epoi.BdLon).
		SetBdLat(epoi.BdLat).
		SetIntroText(epoi.IntroText).
		SetImageIds(epoi.ImageIds).
		SetAudioID(epoi.AudioID).
		SetVideoID(epoi.VideoID).
		SetBroadcastRadius(epoi.BroadcastRadius).
		SetParkingRadius(epoi.ParkingRadius).
		SetStopHeading(epoi.StopHeading).
		Save(ctx)
}

func (r *AdminRepo) UpdatePoiExtendYokee(ctx context.Context, req *UpdatePoiExtendYokee) (*ent.PoiExtendYokee, error) {
	return r.mysql.MainDB().PoiExtendYokee.UpdateOneID(req.ExtendYokeeID).
		SetYokeeStopID(req.YokeeStopId).
		SetYokeeStopName(req.YokeeStopName).
		SetYokeeStationID(req.YokeeStationId).
		SetYokeeStationName(req.YokeeStationName).
		Save(ctx)
}

// DeletePOI 删除poi点
func (r *AdminRepo) DeletePOI(ctx context.Context, id int) error {
	return r.mysql.MainDB().Poi.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) DeletePoiExtendYokee(ctx context.Context, extendYokeeId int) error {
	return r.mysql.MainDB().PoiExtendYokee.DeleteOneID(extendYokeeId).Exec(ctx)
}

// FindPOIList 查找poi点
func (r *AdminRepo) FindPOIList(ctx context.Context, param *FindPOIList) (int, []*ent.Poi, error) {
	poiQuery := r.mysql.MainDB().Poi.Query()

	if len(param.ScenicAreaIDs) > 0 {
		poiQuery.Where(poi.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}

	if param.Name != "" {
		poiQuery.Where(poi.NameContains(param.Name))
	}

	if param.Type > 0 {
		poiQuery.Where(poi.TypeEQ(param.Type))
	}

	if param.Latitude != 0 && param.Longitude != 0 {
		poiQuery.Where(poi.BdLonEQ(param.Latitude)).Where(poi.BdLatEQ(param.Longitude))
	}

	total, err := poiQuery.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("poiQuery.Count error: %w", err)
	}

	pois, err := poiQuery.Order(poi.ByID(sql.OrderDesc())).Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("poiQuery.All error: %w", err)
	}

	return total, pois, nil
}

// FindCarOperateLogList 用户操作日志
func (r *AdminRepo) FindCarOperateLogList(ctx context.Context, param *FindCarOperateLogList) (int, []*ent.CarsOperateLog, error) {
	query := r.mysql.MainDB().CarsOperateLog.Query()
	if param.CarID > 0 {
		query.Where(carsoperatelog.CarIDEQ(int(param.CarID)))
	}

	if len(param.ScenicAreaIDs) > 0 {
		query.Where(carsoperatelog.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}

	if param.Ip != "" {
		query.Where(carsoperatelog.OriginIPEQ(param.Ip))
	}

	if param.StartTime > 0 {
		query.Where(carsoperatelog.CreateTimeGTE(time.Unix(int64(param.StartTime), 0)))
	}
	if param.EndTime > 0 {
		query.Where(carsoperatelog.CreateTimeLTE(time.Unix(int64(param.EndTime), 0)))
	}

	if param.Remark != "" {
		query.Where(carsoperatelog.OperateResultContains(param.Remark))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(carsoperatelog.ByID(sql.OrderDesc())).Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

// FindCarOperateLogsByIDs 查找车辆操作日志（ByIDs）
func (r *AdminRepo) FindCarOperateLogsByIDs(ctx context.Context, ids []int) ([]*ent.CarsOperateLog, error) {
	return r.mysql.MainDB().CarsOperateLog.Query().Where(carsoperatelog.IDIn(ids...)).All(ctx)
}

// FindCarOperateLogs 查找车辆操作日志
func (r *AdminRepo) FindCarOperateLogs(ctx context.Context, param *FindCarOperateLogs) ([]*ent.CarsOperateLog, error) {
	query := r.mysql.MainDB().CarsOperateLog.Query().Where(carsoperatelog.DeviceID(param.DeviceID))

	if param.ScenicAreaID > 0 {
		query.Where(carsoperatelog.ScenicAreaIDEQ(param.ScenicAreaID))
	}
	if param.Ip != "" {
		query.Where(carsoperatelog.OriginIPEQ(param.Ip))
	}

	if param.StartTime > 0 {
		query.Where(carsoperatelog.CreateTimeGTE(time.Unix(int64(param.StartTime), 0)))
	}
	if param.EndTime > 0 {
		query.Where(carsoperatelog.CreateTimeLTE(time.Unix(int64(param.EndTime), 0)))
	}

	if param.Remark != "" {
		query.Where(carsoperatelog.OperateResultContains(param.Remark))
	}

	return query.All(ctx)
}

func (r *AdminRepo) CreateProfitReceiver(ctx context.Context, param *ent.ProfitReceiver) (*ent.ProfitReceiver, error) {
	return r.mysql.MainDB().ProfitReceiver.Create().
		SetMchID(param.MchID).
		SetScenicAreaID(param.ScenicAreaID).
		SetPhone(param.Phone).
		SetReceiverType(param.ReceiverType).
		SetReceiverAccount(param.ReceiverAccount).
		SetReceiverName(param.ReceiverName).
		SetSharingRatio(param.SharingRatio).
		Save(ctx)
}

func (r *AdminRepo) UpdateProfitReceiver(ctx context.Context, param *ent.ProfitReceiver) (int, error) {
	return r.mysql.MainDB().ProfitReceiver.Update().Where(profitreceiver.IDEQ(param.ID)).
		SetPhone(param.Phone).
		SetSharingRatio(param.SharingRatio).
		Save(ctx)
}

func (r *AdminRepo) DeleteProfitReceiver(ctx context.Context, id int) error {
	return r.mysql.MainDB().ProfitReceiver.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) GetProfitReceiver(ctx context.Context, id int, scenicAreaIDs []int) (*ent.ProfitReceiver, error) {
	query := r.mysql.MainDB().ProfitReceiver.Query().Where(profitreceiver.IDEQ(id))
	if len(scenicAreaIDs) > 0 {
		query.Where(profitreceiver.ScenicAreaIDIn(scenicAreaIDs...))
	}
	return query.First(ctx)
}

func (r *AdminRepo) GetEnableProfitReceivers(ctx context.Context, scenicAreaID int) ([]*ent.ProfitReceiver, error) {
	return r.mysql.GetEnableProfitReceivers(ctx, scenicAreaID)
}

func (r *AdminRepo) GetProfitReceiverList(ctx context.Context, param *GetProfitReceiverList) (int, []*ent.ProfitReceiver, error) {
	query := r.mysql.MainDB().ProfitReceiver.Query()
	if param.Name != "" {
		query.Where(profitreceiver.ReceiverNameContains(param.Name))
	}
	if len(param.ScenicAreaIDs) > 0 {
		query.Where(profitreceiver.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query count error: %w", err)
	}

	list, err := query.Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query all error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) GetPayTxBillList(ctx context.Context, param *GetPayTxBillList) (int, []*ent.PayTxBill, error) {
	query := r.mysql.MainDB().PayTxBill.Query()
	if param.TxID != "" {
		query.Where(paytxbill.TxIDEQ(param.TxID))
	}
	if param.OrderNo != "" {
		query.Where(paytxbill.OrderNoEQ(param.OrderNo))
	}
	if len(param.ScenicAreaIDs) > 0 {
		query.Where(paytxbill.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}
	if param.AccountName != "" {
		query.Where(paytxbill.TxAccountNameEQ(param.AccountName))
	}
	if param.TxType > 0 {
		query.Where(paytxbill.TxTypeEQ(param.TxType))
	}
	if param.TxChannel > 0 {
		query.Where(paytxbill.TxChannelEQ(param.TxChannel))
	}
	if param.StartTime > 0 {
		query.Where(paytxbill.CreateTimeGTE(time.Unix(int64(param.StartTime), 0)))
	}
	if param.EndTime > 0 {
		query.Where(paytxbill.CreateTimeLTE(time.Unix(int64(param.EndTime), 0)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query count error: %w", err)
	}

	list, err := query.Order(paytxbill.ByID(sql.OrderDesc())).
		Offset(param.Offset).
		Limit(param.Limit).
		All(ctx)

	return total, list, err
}

func (r *AdminRepo) CreateBillingStrategy(ctx context.Context, param *ent.BillingStrategy) (*ent.BillingStrategy, error) {
	return r.mysql.MainDB().BillingStrategy.Create().
		SetName(param.Name).
		SetScenicAreaID(param.ScenicAreaID).
		SetModelID(param.ModelID).
		SetMainMode(param.MainMode).
		SetStartTimePrice(param.StartTimePrice).
		SetStartTimeUnit(param.StartTimeUnit).
		SetNormalTimePrice(param.NormalTimePrice).
		SetNormalTimeUnit(param.NormalTimeUnit).
		SetStartMileagePrice(param.StartMileagePrice).
		SetStartMileageUnit(param.StartMileageUnit).
		SetNormalMileagePrice(param.NormalMileagePrice).
		SetNormalMileageUnit(param.NormalMileageUnit).
		SetStartStopPrice(param.StartStopPrice).
		SetStartStopUnit(param.StartStopUnit).
		SetNormalStopPrice(param.NormalStopPrice).
		SetNormalStopUnit(param.NormalStopUnit).
		SetCappedAmount(param.CappedAmount).
		SetDepositAmount(param.DepositAmount).
		Save(ctx)
}

func (r *AdminRepo) UpdateBillingStrategy(ctx context.Context, param *ent.BillingStrategy) error {
	return r.mysql.MainDB().BillingStrategy.UpdateOneID(param.ID).
		SetName(param.Name).
		SetScenicAreaID(param.ScenicAreaID).
		SetModelID(param.ModelID).
		SetMainMode(param.MainMode).
		SetStartTimePrice(param.StartTimePrice).
		SetStartTimeUnit(param.StartTimeUnit).
		SetNormalTimePrice(param.NormalTimePrice).
		SetNormalTimeUnit(param.NormalTimeUnit).
		SetStartMileagePrice(param.StartMileagePrice).
		SetStartMileageUnit(param.StartMileageUnit).
		SetNormalMileagePrice(param.NormalMileagePrice).
		SetNormalMileageUnit(param.NormalMileageUnit).
		SetCappedAmount(param.CappedAmount).
		SetDepositAmount(param.DepositAmount).
		Exec(ctx)
}

func (r *AdminRepo) DeleteBillingStrategy(ctx context.Context, id int, scenicAreaIDs []int) error {
	del := r.mysql.MainDB().BillingStrategy.DeleteOneID(id)
	if len(scenicAreaIDs) > 0 {
		del.Where(billingstrategy.ScenicAreaIDIn(scenicAreaIDs...))
	}
	return del.Exec(ctx)
}

func (r *AdminRepo) GetBillingStrategy(ctx context.Context, scenicAreaID int, modelID int) (*ent.BillingStrategy, error) {
	return r.mysql.MainDB().BillingStrategy.Query().
		Where(billingstrategy.ScenicAreaIDEQ(scenicAreaID)).
		Where(billingstrategy.ModelIDEQ(modelID)).
		First(ctx)
}

func (r *AdminRepo) GetBillingStrategyList(ctx context.Context, param *GetBillingStrategyList) (int, []*ent.BillingStrategy, error) {
	query := r.mysql.MainDB().BillingStrategy.Query()
	if param.Name != "" {
		query.Where(billingstrategy.NameContains(param.Name))
	}
	if len(param.ScenicAreaIDs) > 0 {
		query.Where(billingstrategy.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) ExistScenicAreaMap(ctx context.Context, scenicAreaID int) (bool, error) {
	return r.mysql.MainDB().ScenicAreaMap.Query().Where(scenicareamap.ScenicAreaIDEQ(scenicAreaID)).Exist(ctx)
}

func (r *AdminRepo) GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error) {
	return r.mysql.MainDB().ScenicAreaMap.Query().Where(scenicareamap.ScenicAreaIDEQ(scenicAreaID)).First(ctx)
}

func (r *AdminRepo) CreateScenicAreaMap(ctx context.Context, param CreateScenicAreaMap) (*ent.ScenicAreaMap, error) {
	return r.mysql.MainDB().ScenicAreaMap.Create().
		SetName(param.Name).
		SetScenicAreaID(param.ScenicAreaID).
		SetBaseMapFileID(param.BaseMapFileID).
		SetRoutingMapFileID(param.RoutingMapFileID).
		SetSimMapFileID(param.SimMapFileID).
		SetFenceMapFileID(param.FenceMapFileID).
		Save(ctx)
}

func (r *AdminRepo) UpdateScenicAreaMap(ctx context.Context, param UpdateScenicAreaMap) error {
	_, err := r.mysql.MainDB().ScenicAreaMap.Update().
		Where(scenicareamap.ScenicAreaIDEQ(param.ScenicAreaID)).
		SetName(param.Name).
		SetScenicAreaID(param.ScenicAreaID).
		SetBaseMapFileID(param.BaseMapFileID).
		SetRoutingMapFileID(param.RoutingMapFileID).
		SetSimMapFileID(param.SimMapFileID).
		SetFenceMapFileID(param.FenceMapFileID).
		SetCaruiMapFileID(param.CaruiMapFileID).
		SetCaruiNeCoord(param.CaruiNeCoord).
		SetCaruiSwCoord(param.CaruiSwCoord).
		Save(ctx)
	return err
}

func (r *AdminRepo) DeleteScenicAreaMap(ctx context.Context, scenicAreaID int) error {
	_, err := r.mysql.MainDB().ScenicAreaMap.Delete().
		Where(scenicareamap.ScenicAreaIDEQ(scenicAreaID)).
		Exec(ctx)
	return err
}

func (r *AdminRepo) ListScenicAreaMap(ctx context.Context, param *ListScenicAreaMap) (int, []*ent.ScenicAreaMap, error) {
	query := r.mysql.MainDB().ScenicAreaMap.Query()
	if param.Name != "" {
		query.Where(scenicareamap.NameContains(param.Name))
	}
	if len(param.ScenicAreaIDs) > 0 {
		query.Where(scenicareamap.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}
	if param.StartTime > 0 {
		query.Where(scenicareamap.UpdateTimeGTE(time.Unix(int64(param.StartTime), 0)))
	}
	if param.EntTime > 0 {
		query.Where(scenicareamap.UpdateTimeLTE(time.Unix(int64(param.EntTime), 0)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) GetUserList(ctx context.Context, param *GetUserList) (int, []*ent.User, error) {
	query := r.mysql.MainDB().User.Query()
	if len(param.ScenicAreaIDs) > 0 {
		query.Where(user.ScenicAreaIDIn(param.ScenicAreaIDs...))
	}
	if param.Keywords != "" {
		query.Where(user.Or(
			user.UsernameContains(param.Keywords),
			user.NicknameContains(param.Keywords),
			user.PhoneContains(param.Keywords),
		))
	}

	if int(param.UserOrigin) != 0 {
		query.Where(user.OriginEQ(int(param.UserOrigin)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	users, err := query.Offset(param.Offset).Limit(param.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	var scenicAreaIDs []int
	for _, user := range users {
		if user.ScenicAreaID > 0 {
			scenicAreaIDs = append(scenicAreaIDs, user.ScenicAreaID)
		}
	}
	if len(scenicAreaIDs) > 0 {
		scenicAreas, err := r.mysql.MainDB().ScenicArea.Query().
			Select(scenicarea.FieldID, scenicarea.FieldName).
			Where(scenicarea.IDIn(scenicAreaIDs...)).
			All(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("query.All error: %w", err)
		}

		samap := make(map[int]string)
		for _, scenicArea := range scenicAreas {
			samap[scenicArea.ID] = scenicArea.Name
		}

		for _, user := range users {
			if name, exists := samap[user.ScenicAreaID]; exists {
				user.ScenicAreaName = name
			}
		}
	}

	return total, users, nil
}

func (r *AdminRepo) SetUserCls(ctx context.Context, scenicAreaId int, userId int, userCls fieldtype.UserCls) error {
	return r.mysql.MainDB().User.UpdateOneID(userId).
		Where(user.ScenicAreaIDEQ(scenicAreaId)).
		SetUserCls(int(userCls)).
		Exec(ctx)
}

func (r *AdminRepo) CreateAppUser(ctx context.Context, user *ent.User) (*ent.User, error) {
	return r.mysql.MainDB().User.Create().
		SetScenicAreaID(user.ScenicAreaID).
		SetOpenID(user.OpenID).
		SetNillableUsername(user.Username).
		SetPassword(user.Password).
		SetNickname(user.Nickname).
		SetAvatarURL(user.AvatarURL).
		SetLoginTime(time.Now()).
		SetOrigin(user.Origin).
		Save(ctx)
}

// UpdateAppUserPassword 修改APP用户密码
func (r *AdminRepo) UpdateAppUserPassword(ctx context.Context, req *UpdateAppUserPassword) (int, error) {
	update := r.mysql.MainDB().User.Update().Where(user.IDEQ(req.ID))
	if len(req.ScenicAreaIDs) > 0 {
		update.Where(user.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}

	return update.SetPassword(req.Password).Save(ctx)
}

func (r *AdminRepo) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return r.mysql.GetUser(ctx, id)
}

// FindOrderList 获取订单列表
func (r *AdminRepo) FindOrderList(ctx context.Context, req *FindOrderList) (int, []*ent.Order, error) {
	query := r.mysql.MainDB().Order.Query()
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(order.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}
	if req.OrderNo != "" {
		query.Where(order.OrderNoContains(req.OrderNo))
	}
	if req.Nickname != "" {
		query.Where(order.NicknameContains(req.Nickname))
	}
	if req.Phone != "" {
		query.Where(order.PhoneEQ(req.Phone))
	}
	if req.CarLicensePlate != "" {
		query.Where(order.CarLicensePlateEQ(req.CarLicensePlate))
	}
	if req.OrderState > 0 {
		query.Where(order.OrderStateEQ(req.OrderState))
	}
	if req.DepositState > 0 {
		query.Where(order.DepositStateEQ(req.DepositState))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(order.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) FindSystemConfigs(ctx context.Context, req *FindSystemConfigs) ([]*ent.SystemConfig, error) {
	return r.mysql.MainDB().SystemConfig.Query().
		Where(systemconfig.GroupEQ(systemconfig.Group(req.GroupName))).
		All(ctx)
}
func (r *AdminRepo) UpdateSystemConfigs(ctx context.Context, req *UpdateSystemConfigs) error {
	for key, val := range req.Configs {
		_, err := r.mysql.MainDB().SystemConfig.Update().
			Where(systemconfig.GroupEQ(systemconfig.Group(req.GroupName))).
			Where(systemconfig.KeyEQ(key)).
			SetValue(val).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("update key %s error: %w", key, err)
		}
	}
	return nil
}

func (r *AdminRepo) FindCarMonitorList(ctx context.Context, req *FindCarMonitorList) (int, []*ent.Car, error) {
	query := r.mysql.MainDB().Car.Query()
	if req.CarName != "" {
		query.Where(car.CarNameContains(req.CarName))
	}
	if req.DeviceId != "" {
		query.Where(car.DeviceIDEQ(req.DeviceId))
	}
	if req.LicensePlate != "" {
		query.Where(car.LicensePlateEQ(req.LicensePlate))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(car.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}
	if req.ModelId > 0 {
		query.Where(car.ModelIDEQ(req.ModelId))
	}
	if req.State > 0 {
		query.Where(car.StateEQ(req.State))
	}
	if req.UseState > 0 {
		query.Where(car.UseStateEQ(req.UseState))
	}
	if req.DrivingState > 0 {
		query.Where(car.DrivingStateEQ(req.DrivingState))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query count error: %w", err)
	}

	list, err := query.Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query all error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) GetPois(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error) {
	return r.mysql.GetScenicAreaPois(ctx, scenicAreaID, nil)
}

func (r *AdminRepo) GetPoi(ctx context.Context, id int) (*ent.Poi, error) {
	return r.mysql.MainDB().Poi.Get(ctx, id)
}

func (r *AdminRepo) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return r.mysql.GetCar(ctx, id)
}

func (r *AdminRepo) GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error) {
	return r.mysql.GetCarByDeviceID(ctx, deviceId)
}

func (r *AdminRepo) GetCarsByIDs(ctx context.Context, ids []int) ([]*ent.Car, error) {
	return r.mysql.GetCarsByIDs(ctx, ids)
}

func (r *AdminRepo) GetFeedbackList(ctx context.Context, req *GetFeedbackList) (int, []*ent.Feedback, error) {
	query := r.mysql.MainDB().Feedback.Query()

	if len(req.UserIDs) > 0 {
		query.Where(feedback.UserIDIn(req.UserIDs...))
	}
	if len(req.ScenicAreaIDs) > 0 {
		query.Where(feedback.ScenicAreaIDIn(req.ScenicAreaIDs...))
	}
	if !req.StartTime.IsZero() {
		query.Where(feedback.CreateTimeGTE(req.StartTime))
	}
	if !req.EntTime.IsZero() {
		query.Where(feedback.CreateTimeLTE(req.EntTime))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(feedback.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, list, nil
}

func (r *AdminRepo) GetUserIDs(ctx context.Context, nickname string) ([]int, error) {
	return r.mysql.MainDB().User.Query().Where(user.NicknameContains(nickname)).IDs(ctx)
}

func (r *AdminRepo) GetScenicAreaDailyStats1(ctx context.Context, scenicAreaID int) ([]*ent.StatsDailyScenicArea, error) {
	return r.mysql.MainDB().StatsDailyScenicArea.Query().
		Where(statsdailyscenicarea.ScenicAreaIDEQ(scenicAreaID)).
		Order(statsdailyscenicarea.ByStatsTime(sql.OrderAsc())).
		All(ctx)
}

func (r *AdminRepo) GetScenicAreaCarModelIDs(ctx context.Context, scenicAreaID int) ([]int, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaID)).
		Unique(true).
		Select(car.FieldModelID).
		Ints(ctx)
}

func (r *AdminRepo) GetScenicAreaCarIDs(ctx context.Context, scenicAreaID int, modelID int) ([]int, error) {
	query := r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaID))

	if modelID > 0 {
		query.Where(car.ModelIDEQ(modelID))
	}
	return query.IDs(ctx)
}

func (r *AdminRepo) GetScenicAreasCarIDs(ctx context.Context, scenicAreaIDs []int) ([]int, error) {
	return r.mysql.MainDB().Car.Query().Where(car.ScenicAreaIDIn(scenicAreaIDs...)).IDs(ctx)
}

func (r *AdminRepo) GetUserCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error) {
	query := r.mysql.MainDB().User.Query().Where(user.ScenicAreaIDIn(scenicAreaIDs...))
	if !stime.IsZero() && !etime.IsZero() {
		query.Where(user.CreateTimeGTE(stime))
		query.Where(user.CreateTimeLT(etime))
	}

	return query.Count(ctx)
}

func (r *AdminRepo) GetActivatedCarCount(ctx context.Context, scenicAreaIDs []int) (int, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(car.RegisterTimeNotNil()).
		Count(ctx)
}

func (r *AdminRepo) GetOnlineCarCount(ctx context.Context, scenicAreaIDs []int, stime time.Time) (int, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(car.AliveTimeGT(stime)).
		Count(ctx)
}

func (r *AdminRepo) GetOperationCarCount(ctx context.Context, scenicAreaIDs []int) (int, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(car.StateEQ(fieldstate.CarState_OnOperating)).
		Where(car.DrivingStateIn(
			int(fieldstate.DrivingState_Operation_Auto),
			int(fieldstate.DrivingState_Operation_Manual),
			int(fieldstate.DrivingState_Operation_Lock),
		)).
		Count(ctx)
}

func (r *AdminRepo) GetFormalOrderCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error) {
	query := r.mysql.MainDB().Order.Query().Where(order.ScenicAreaIDIn(scenicAreaIDs...)).Where(order.IsTestOrderEQ(false))
	if !stime.IsZero() && !etime.IsZero() {
		query.Where(order.CreateTimeGTE(stime))
		query.Where(order.CreateTimeLT(etime))
	}
	return query.Count(ctx)
}

func (r *AdminRepo) GetUsingFormalOrderCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error) {
	query := r.mysql.MainDB().Order.Query().Where(order.ScenicAreaIDIn(scenicAreaIDs...)).Where(order.IsTestOrderEQ(false))
	query.Where(order.OrderStateEQ(fieldstate.OrderState_UsingCar))
	if !stime.IsZero() && !etime.IsZero() {
		query.Where(order.CreateTimeGTE(stime))
		query.Where(order.CreateTimeLT(etime))
	}
	return query.Count(ctx)
}

func (r *AdminRepo) GetFinishOrderAmount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error) {

	var result []struct {
		Sum *int `json:"sum,omitempty"`
	}

	query := r.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(order.OrderStateEQ(fieldstate.OrderState_Completed))

	if !stime.IsZero() && !etime.IsZero() {
		query.Where(order.FinishTimeGTE(stime))
		query.Where(order.FinishTimeLT(etime))
	}

	err := query.Aggregate(ent.Sum(order.FieldOrderAmount)).Scan(ctx, &result)
	if err != nil {
		return 0, fmt.Errorf("db.query error: %w", err)
	}
	if len(result) > 0 && result[0].Sum != nil {
		return *result[0].Sum, nil
	}

	return 0, nil
}

func (r *AdminRepo) GetOrderDuration(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error) {

	var result []struct {
		Sum *int `json:"sum,omitempty"`
	}

	query := r.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(order.IsTestOrder(false))

	if !stime.IsZero() && !etime.IsZero() {
		query.Where(order.FinishTimeGTE(stime))
		query.Where(order.FinishTimeLT(etime))
	}

	err := query.Aggregate(ent.Sum(order.FieldUseTimeSecond)).Scan(ctx, &result)
	if err != nil {
		return 0, fmt.Errorf("db.query error: %w", err)
	}
	if len(result) > 0 && result[0].Sum != nil {
		return *result[0].Sum, nil
	}

	return 0, nil
}

func (r *AdminRepo) GetCarDeviceIDsByScenicAreaIDs(ctx context.Context, scenicAreaIDs []int) ([]string, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDIn(scenicAreaIDs...)).
		Select(car.FieldDeviceID).
		Strings(ctx)
}

type MonthOrderAmountStats struct {
	M   int `json:"m,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderAmountStats, error) {
	var stats []*MonthOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldM).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderAmountStats struct {
	D   int `json:"d,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderAmountStats, error) {
	var stats []*DayOrderAmountStats
	query := r.mysql.MainDB().StatsDailyScenicArea.Query().
		Where(statsdailyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statsdailyscenicarea.YEQ(year)).
		Where(statsdailyscenicarea.MEQ(month))

	if period > 0 {
		query.Where(statsdailyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statsdailyscenicarea.ByD(sql.OrderAsc())).
		GroupBy(statsdailyscenicarea.FieldD).
		Aggregate(ent.Sum(statsdailyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type WeekdayOrderAmountStats struct {
	Weekday int `json:"weekday,omitempty"`
	Sum     int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaWeekdayOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderAmountStats, error) {
	var stats []*WeekdayOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldWeekday).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderAmountTrend struct {
	H   int `json:"h,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderAmountTrend, error) {
	var stats []*HourOrderAmountTrend
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.MEQ(month)).
		Where(statshourlyscenicarea.DEQ(day))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByH(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldH).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type YearOrderAmountTrend2 struct {
	Y   int `json:"y,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaYearOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountTrend2, error) {
	var stats []*YearOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.Order(statshourlyscenicarea.ByY(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldY).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type MonthOrderAmountTrend2 struct {
	Y   int `json:"y,omitempty"`
	M   int `json:"m,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountTrend2, error) {
	var stats []*MonthOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(
		statshourlyscenicarea.ByY(sql.OrderAsc()),
		statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldY, statshourlyscenicarea.FieldM).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderAmountTrend2 struct {
	Y   int `json:"y,omitempty"`
	M   int `json:"m,omitempty"`
	D   int `json:"d,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountTrend2, error) {
	var stats []*DayOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Order(statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
		).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderAmountTrend2 struct {
	Y   int `json:"y,omitempty"`
	M   int `json:"m,omitempty"`
	D   int `json:"d,omitempty"`
	H   int `json:"h,omitempty"`
	Sum int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountTrend2, error) {
	var stats []*HourOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
			statshourlyscenicarea.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
			statshourlyscenicarea.FieldH,
		).
		Aggregate(ent.Sum(statshourlyscenicarea.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type ScenicOrderAmountStats struct {
	ScenicAreaId int `json:"scenic_area_id,omitempty"`
	Sum          int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetScenicAreaOrderAmountDaily(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*ScenicOrderAmountStats, error) {
	var stats []*ScenicOrderAmountStats
	query := r.mysql.MainDB().StatsDailyCar.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statsdailycar.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statsdailycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statsdailycar.PeriodEQ(period))
	}

	err := query.Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("sum")) }).
		Limit(10).
		GroupBy(statsdailycar.FieldScenicAreaID).
		Aggregate(ent.As(ent.Sum(statsdailycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetScenicAreaOrderAmountHourly(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, limit int) ([]*ScenicOrderAmountStats, error) {
	var stats []*ScenicOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyCar.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("sum")) }).
		Limit(limit).
		GroupBy(statshourlycar.FieldScenicAreaID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetStatsDays(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (int, error) {
	query := r.mysql.MainDB().StatsDailyCar.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statsdailycar.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statsdailycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statsdailycar.PeriodEQ(period))
	}

	return query.Count(ctx)
}

type ScenicAreaStats struct {
	ScenicAreaId        int     `json:"scenic_area_id,omitempty"`
	OrderAmount         int     `json:"order_amount,omitempty"`
	OrderCountFinish    int     `json:"order_count_finish,omitempty"`
	OrderCountCancel    int     `json:"order_count_cancel,omitempty"`
	OrderDuration       int     `json:"order_duration,omitempty"`
	CarOperationMileage float32 `json:"car_operation_mileage,omitempty"`
	CarMaintainMileage  float32 `json:"car_maintain_mileage,omitempty"`
}

func (r *AdminRepo) GetScenicAreasStatsHourly(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ScenicAreaStats, error) {
	var stats []*ScenicAreaStats

	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	total := 0
	if len(scenicAreaIDs) > 0 {
		total = len(scenicAreaIDs)
	} else {
		count, err := query.Clone().Select(statshourlyscenicarea.FieldScenicAreaID).Unique(true).Count(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("db.Count error: %w", err)
		}
		total = count
	}

	err := query.
		Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("order_amount")) }).
		Offset(offset).
		Limit(limit).
		GroupBy(statshourlyscenicarea.FieldScenicAreaID).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationMileage), "car_operation_mileage"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarMaintainMileage), "car_maintain_mileage"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return 0, nil, fmt.Errorf("db query error: %w", err)
	}

	return total, stats, nil
}

func (r *AdminRepo) GetScenicAreas(ctx context.Context, scenicAreaIDs []int, offset int, limit int) (int, []*ent.ScenicArea, error) {
	query := r.mysql.MainDB().ScenicArea.Query().
		Where(scenicarea.IDIn(scenicAreaIDs...)).
		Order(scenicarea.ByID(sql.OrderDesc()))

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

type CarOrderAmountStats struct {
	CarId int `json:"car_id,omitempty"`
	Sum   int `json:"sum,omitempty"`
}

func (r *AdminRepo) GetYearCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats
	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlycar.YEQ(year)).
		Order(func(s *sql.Selector) {
			s.OrderBy(sql.Desc("sum"))
		}).
		Limit(10).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetMonthCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats
	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Order(func(s *sql.Selector) {
			s.OrderBy(sql.Desc("sum"))
		}).
		Limit(10).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetWeekdayCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats
	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.WeekEQ(week)).
		Order(func(s *sql.Selector) {
			s.OrderBy(sql.Desc("sum"))
		}).
		Limit(10).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetDayCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats
	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day)).
		Order(func(s *sql.Selector) {
			s.OrderBy(sql.Desc("sum"))
		}).
		Limit(10).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarOrderAmountTrendCustom(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats
	err := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlycar.StatsTimeGTE(stime)).
		Where(statshourlycar.CreateTimeLT(etime)).
		Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("sum")) }).
		Limit(10).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarList(ctx context.Context, scenicAreaIDs []int, offset int, limit int) (int, []*ent.Car, error) {
	query := r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDIn(scenicAreaIDs...))

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(car.ByScenicAreaID(sql.OrderDesc())).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) GetFirstOrder(ctx context.Context) (*ent.Order, error) {
	return r.mysql.MainDB().Order.Query().Order(order.ByID(sql.OrderAsc())).First(ctx)
}

type OrderStats struct {
	ScenicAreaID  int `json:"scenic_area_id,omitempty"`
	CarID         int `json:"car_id,omitempty"`
	OrderCount    int `json:"order_count,omitempty"`
	OrderAmount   int `json:"order_amount,omitempty"`
	OrderDuration int `json:"order_duration,omitempty"`
	OrderDistance int `json:"order_distance,omitempty"`
}

func (r *AdminRepo) GetFinishOrderStats(ctx context.Context, stime, etime time.Time) ([]*OrderStats, error) {
	var stats []*OrderStats
	err := r.mysql.MainDB().Order.Query().
		Where(order.OrderStateEQ(fieldstate.OrderState_Completed)).
		Where(order.FinishTimeGTE(stime)).
		Where(order.FinishTimeLT(etime)).
		GroupBy(
			order.FieldScenicAreaID,
			order.FieldCarID,
		).
		Aggregate(
			ent.As(ent.Count(), "order_count"),
			ent.As(ent.Sum(order.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(order.FieldUseTimeSecond), "order_duration"),
			ent.As(ent.Sum(order.FieldUseMileageMeter), "order_distance"),
		).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db.query error: %w", err)
	}

	return stats, nil
}

type OrderCount struct {
	ScenicAreaID int `json:"scenic_area_id,omitempty"`
	CarID        int `json:"car_id,omitempty"`
	Count        int `json:"count,omitempty"`
}

func (r *AdminRepo) GetCreateOrderCount(ctx context.Context, stime, etime time.Time) ([]*OrderCount, error) {
	var stats []*OrderCount
	err := r.mysql.MainDB().Order.Query().
		Where(order.CreateTimeGTE(stime)).
		Where(order.CreateTimeLT(etime)).
		GroupBy(
			order.FieldScenicAreaID,
			order.FieldCarID,
		).
		Aggregate(ent.Count()).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db.query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetAllCars(ctx context.Context) ([]*ent.Car, error) {
	return r.mysql.MainDB().Car.Query().All(ctx)
}

func (r *AdminRepo) GetScenicAreaUserCount(ctx context.Context, scenicAreaID int, stime time.Time, etime time.Time) (int, error) {
	return r.mysql.MainDB().User.Query().
		Where(user.CreateTimeGTE(stime)).
		Where(user.CreateTimeLT(etime)).
		Where(user.ScenicAreaIDEQ(scenicAreaID)).
		Count(ctx)
}

func (r *AdminRepo) UpdateCarNextMapVersion(ctx context.Context, carID int, mapversion string) error {
	return r.mysql.MainDB().Car.UpdateOneID(carID).
		SetNextMapVersion(mapversion).
		SetNextMapVersionState("").
		SetNextMapVersionProcess(0).
		Exec(ctx)
}

func (r *AdminRepo) GetModelByID(ctx context.Context, modelID int) (*ent.CarsModels, error) {
	return r.mysql.MainDB().CarsModels.Get(ctx, modelID)
}

func (r *AdminRepo) GetScenicAreaModelCarIDs(ctx context.Context, scenicAreaIds []int, modelId int, carIds []int) ([]int, error) {
	if len(scenicAreaIds) == 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param scenicAreaIds is empty")
	}
	query := r.mysql.MainDB().Car.Query().Where(car.ScenicAreaIDIn(scenicAreaIds...))
	if modelId > 0 {
		query.Where(car.ModelIDEQ(modelId))
	}
	if len(carIds) > 0 {
		query.Where(car.IDIn(carIds...))
	}
	return query.IDs(ctx)
}

func (r *AdminRepo) GetCarVersions(ctx context.Context, scenicAreaId int, modelId int, carId int) ([]string, error) {
	query := r.mysql.MainDB().Car.Query()
	if scenicAreaId > 0 {
		query.Where(car.ScenicAreaIDEQ(scenicAreaId))
	}
	if modelId > 0 {
		query.Where(car.ModelIDEQ(modelId))
	}
	if carId > 0 {
		query.Where(car.IDEQ(carId))
	}

	return query.Unique(true).
		Order(car.ByGrAutoVersion(sql.OrderDesc())).
		Select(car.FieldGrAutoVersion).
		Strings(ctx)
}

func (r *AdminRepo) GetAppVersionList(ctx context.Context, req *GetAppVersionListReq) (int, []*ent.AppVersion, error) {
	query := r.mysql.MainDB().AppVersion.Query()

	if req.Platform != "" {
		query.Where(appversion.PlatformEQ(req.Platform))
	}

	if req.AppName != "" {
		query.Where(appversion.AppNameEQ(req.AppName))
	}

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Offset(req.Offset).Limit(req.Limit).Order(appversion.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) AddAppVersion(ctx context.Context, req *ent.AppVersion) (*ent.AppVersion, error) {
	return r.mysql.MainDB().AppVersion.Create().
		SetPlatform(req.Platform).
		SetAppName(req.AppName).
		SetVersion(req.Version).
		SetContent(req.Content).
		SetFileID(req.FileID).
		SetIsForceUpgrade(req.IsForceUpgrade).
		SetState(int(fieldstate.AppVersionState_PreRelease)).
		SetPublishTime(time.Now()).
		Save(ctx)
}

func (r *AdminRepo) PublishAppVersion(ctx context.Context, id int, publishTime time.Time) (*ent.AppVersion, error) {
	return r.mysql.MainDB().AppVersion.UpdateOneID(id).
		Where(appversion.StateEQ(int(fieldstate.AppVersionState_PreRelease))).
		SetState(int(fieldstate.AppVersionState_Release)).
		SetPublishTime(publishTime).
		Save(ctx)
}

func (r *AdminRepo) TerminateAppVersion(ctx context.Context, id int) (*ent.AppVersion, error) {
	return r.mysql.MainDB().AppVersion.UpdateOneID(id).
		Where(appversion.StateIn(
			int(fieldstate.AppVersionState_PreRelease),
			int(fieldstate.AppVersionState_Release)),
		).
		SetState(int(fieldstate.AppVersionState_Termination)).
		Save(ctx)
}

func (r *AdminRepo) LastestAppVersion(ctx context.Context, req *LastestAppVersionReq) (*ent.AppVersion, error) {
	return r.mysql.MainDB().AppVersion.Query().
		Where(appversion.PlatformEQ(req.Platform)).
		Where(appversion.AppNameEQ(req.AppName)).
		Order(appversion.ByID(sql.OrderDesc())).
		First(ctx)
}

func (r *AdminRepo) GetCarCumulatives(ctx context.Context, carIDs []int) ([]*ent.CarCumulative, error) {
	return r.mysql.MainDB().CarCumulative.Query().Where(carcumulative.CarIDIn(carIDs...)).All(ctx)
}

type ScenicAreaDailyStats struct {
	Days                     int     `json:"days,omitempty"`
	OrderAmount              int     `json:"order_amount,omitempty"`
	OrderDuration            int     `json:"order_duration,omitempty"`
	OrderCountFinish         int     `json:"order_count_finish,omitempty"`
	OrderCountCancel         int     `json:"order_count_cancel,omitempty"`
	CarCountOperation        int     `json:"car_count_operation,omitempty"`
	CarOperationDuration     float32 `json:"car_duration_operation,omitempty"`
	CarOperationAutoDuration float32 `json:"car_duration_operation_auto,omitempty"`
	CarOperationFaultTimes   int     `json:"car_operation_fault_times,omitempty"`
	CarMaintainFaultTimes    int     `json:"car_maintain_fault_times,omitempty"`
	CarOperationMileage      float32 `json:"car_operation_mileage,omitempty"`
	CarMaintainMileage       float32 `json:"car_maintain_mileage,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDailyStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (*ScenicAreaDailyStats, error) {
	var stats []*ScenicAreaDailyStats

	query := r.mysql.MainDB().StatsDailyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statsdailyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}

	if !stime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statsdailyscenicarea.PeriodEQ(period))
	}

	err := query.
		Aggregate(
			ent.As(ent.Count(), "days"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarCountOperation), "car_count_operation"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarOperationNormalDuration), "car_duration_operation"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarOperationAutoDuration), "car_duration_operation_auto"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarOperationFaultTimes), "car_operation_fault_times"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarMaintainFaultTimes), "car_maintain_fault_times"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarOperationMileage), "car_operation_mileage"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldCarMaintainMileage), "car_maintain_mileage"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &ScenicAreaDailyStats{}, nil
	}

	return stats[0], nil
}

type ScenicAreaHourlyStats struct {
	Hours                    int     `json:"hours,omitempty"`
	OrderAmount              int     `json:"order_amount,omitempty"`
	OrderDuration            int     `json:"order_duration,omitempty"`
	OrderCountFinish         int     `json:"order_count_finish,omitempty"`
	OrderCountCancel         int     `json:"order_count_cancel,omitempty"`
	CarCountOperation        int     `json:"car_count_operation,omitempty"`
	CarOperationDuration     float32 `json:"car_duration_operation,omitempty"`
	CarOperationAutoDuration float32 `json:"car_duration_operation_auto,omitempty"`
	CarOperationFaultTimes   int     `json:"car_operation_fault_times,omitempty"`
	CarMaintainFaultTimes    int     `json:"car_maintain_fault_times,omitempty"`
	CarOperationMileage      float32 `json:"car_operation_mileage,omitempty"`
	CarMaintainMileage       float32 `json:"car_maintain_mileage,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourlyStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (*ScenicAreaHourlyStats, error) {
	var stats []*ScenicAreaHourlyStats

	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}

	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Aggregate(
			ent.As(ent.Count(), "hours"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarCountOperation), "car_count_operation"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationAutoDuration), "car_duration_operation_auto"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationNormalDuration), "car_duration_operation"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationFaultTimes), "car_operation_fault_times"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarMaintainFaultTimes), "car_maintain_fault_times"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarOperationMileage), "car_operation_mileage"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldCarMaintainMileage), "car_maintain_mileage"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &ScenicAreaHourlyStats{}, nil
	}

	return stats[0], nil
}

func (r *AdminRepo) GetScenicAreaActivedCarCount(ctx context.Context, scenicAreaId int) (int, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaId)).
		Where(car.RegisterTimeNotNil()).
		Count(ctx)
}

type ScenicAreaCarCount struct {
	ScenicAreaID int     `json:"scenic_area_id,omitempty"`
	AvgCount     float32 `json:"avg_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaCarCountDayAvgOperation(ctx context.Context, scenicAreaId int, stime time.Time, etime time.Time, period int) (float32, error) {
	query := r.mysql.MainDB().StatsDailyScenicArea.Query().
		Where(statsdailyscenicarea.ScenicAreaIDEQ(scenicAreaId))

	if !stime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeLT(etime))
	}

	if period != 0 {
		query.Where(statsdailyscenicarea.PeriodEQ(period))
	}

	var gets []*ScenicAreaCarCount
	err := query.
		GroupBy(statsdailyscenicarea.FieldScenicAreaID).
		Aggregate(func(s *sql.Selector) string {
			return sql.As(sql.Avg(s.C(statsdailyscenicarea.FieldCarCountOperation)), "avg_count")
		}).
		Scan(ctx, &gets)
	if err != nil {
		return 0, fmt.Errorf("db.Get error: %w", err)
	}

	if len(gets) > 0 {
		return gets[0].AvgCount, nil
	}

	return 0, nil
}

type MonthOrderAmountAvg struct {
	M     int `json:"m,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderAmountAvg, error) {
	var stats []*MonthOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderAmountAvg struct {
	D     int `json:"d,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderAmountAvg, error) {
	var stats []*DayOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.MEQ(month))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByD(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldD).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type WeekdayOrderAmountAvg struct {
	Weekday int `json:"weekday,omitempty"`
	Sum     int `json:"sum,omitempty"`
	Count   int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaWeekdayOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderAmountAvg, error) {
	var stats []*WeekdayOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldWeekday).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderAmountAvg struct {
	H     int `json:"h,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderAmountAvg, error) {
	var stats []*HourOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.MEQ(month)).
		Where(statshourlyscenicarea.DEQ(day))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByH(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type YearOrderAmountAvg2 struct {
	Y     int `json:"y,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaYearOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountAvg2, error) {
	var stats []*YearOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.Order(statshourlyscenicarea.ByY(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldY).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type MonthOrderAmountAvg2 struct {
	Y     int `json:"y,omitempty"`
	M     int `json:"m,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountAvg2, error) {
	var stats []*MonthOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(
		statshourlyscenicarea.ByY(sql.OrderAsc()),
		statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldY, statshourlyscenicarea.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderAmountAvg2 struct {
	Y     int `json:"y,omitempty"`
	M     int `json:"m,omitempty"`
	D     int `json:"d,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountAvg2, error) {
	var stats []*DayOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderAmountAvg2 struct {
	Y     int `json:"y,omitempty"`
	M     int `json:"m,omitempty"`
	D     int `json:"d,omitempty"`
	H     int `json:"h,omitempty"`
	Sum   int `json:"sum,omitempty"`
	Count int `json:"count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountAvg2, error) {
	var stats []*HourOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
			statshourlyscenicarea.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
			statshourlyscenicarea.FieldH,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type MonthOrderCountTrend struct {
	M           int `json:"m,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderCountTrend, error) {
	var stats []*MonthOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderCountTrend struct {
	D           int `json:"d,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderCountTrend, error) {
	var stats []*DayOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.MEQ(month))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByD(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldD).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type WeekdayOrderCountTrend struct {
	Weekday     int `json:"weekday,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaWeekdayOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderCountTrend, error) {
	var stats []*WeekdayOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldWeekday).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderCountTrend struct {
	H           int `json:"h,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderCountTrend, error) {
	var stats []*HourOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query().
		Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...)).
		Where(statshourlyscenicarea.YEQ(year)).
		Where(statshourlyscenicarea.MEQ(month)).
		Where(statshourlyscenicarea.DEQ(day))

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(statshourlyscenicarea.ByH(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type YearOrderCountTrend2 struct {
	Y           int `json:"y,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaYearOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderCountTrend2, error) {
	var stats []*YearOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.Order(statshourlyscenicarea.ByY(sql.OrderAsc())).
		GroupBy(statshourlyscenicarea.FieldY).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type MonthOrderCountTrend2 struct {
	Y           int `json:"y,omitempty"`
	M           int `json:"m,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaMonthOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderCountTrend2, error) {
	var stats []*MonthOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.Order(
		statshourlyscenicarea.ByY(sql.OrderAsc()),
		statshourlyscenicarea.ByM(sql.OrderAsc())).
		GroupBy(
			statshourlyscenicarea.FieldY, statshourlyscenicarea.FieldM,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderCountTrend2 struct {
	Y           int `json:"y,omitempty"`
	M           int `json:"m,omitempty"`
	D           int `json:"d,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderCountTrend2, error) {
	var stats []*DayOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()

	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type HourOrderCountTrend2 struct {
	Y           int `json:"y,omitempty"`
	M           int `json:"m,omitempty"`
	D           int `json:"d,omitempty"`
	H           int `json:"h,omitempty"`
	FinishCount int `json:"finish_count,omitempty"`
	CancelCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountTrend2, error) {
	var stats []*HourOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlyscenicarea.ByY(sql.OrderAsc()),
			statshourlyscenicarea.ByM(sql.OrderAsc()),
			statshourlyscenicarea.ByD(sql.OrderAsc()),
			statshourlyscenicarea.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlyscenicarea.FieldY,
			statshourlyscenicarea.FieldM,
			statshourlyscenicarea.FieldD,
			statshourlyscenicarea.FieldH,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type DayOrderStats struct {
	Year             int `json:"y,omitempty"`
	Month            int `json:"m,omitempty"`
	Day              int `json:"d,omitempty"`
	OrderAmount      int `json:"order_amount,omitempty"`
	OrderCountFinish int `json:"finish_count,omitempty"`
	OrderCountCancel int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaDayOrderStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error) {
	var stats []*DayOrderStats
	query := r.mysql.MainDB().StatsDailyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statsdailyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statsdailyscenicarea.PeriodEQ(period))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	err = query.Offset(offset).Limit(limit).
		Order(
			statsdailyscenicarea.ByY(sql.OrderDesc()),
			statsdailyscenicarea.ByM(sql.OrderDesc()),
			statsdailyscenicarea.ByD(sql.OrderDesc()),
		).
		GroupBy(
			statsdailyscenicarea.FieldY,
			statsdailyscenicarea.FieldM,
			statsdailyscenicarea.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statsdailyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Query error: %w", err)
	}

	return total, stats, nil
}

type HourOrderCountStats struct {
	H                int `json:"h,omitempty"`
	FinishOrderCount int `json:"finish_count,omitempty"`
	CancelOrderCount int `json:"cancel_count,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderCountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountStats, error) {
	var stats []*HourOrderCountStats

	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Order(statshourlyscenicarea.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db.Query error: %w", err)
	}

	return stats, nil
}

type HourOrderAmountStats struct {
	H           int `json:"h,omitempty"`
	OrderAmount int `json:"order_amount,omitempty"`
}

func (r *AdminRepo) GetScenicAreaHourOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountStats, error) {
	var stats []*HourOrderAmountStats

	query := r.mysql.MainDB().StatsHourlyScenicArea.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlyscenicarea.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlyscenicarea.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlyscenicarea.PeriodEQ(period))
	}

	err := query.
		Order(statshourlyscenicarea.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlyscenicarea.FieldOrderAmount), "order_amount"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db.Query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, limit int) ([]*CarOrderAmountStats, error) {
	var stats []*CarOrderAmountStats

	query := r.mysql.MainDB().StatsHourlyCar.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	if limit > 0 {
		query.Limit(limit)
	}

	err := query.
		Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("sum")) }).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum")).
		Scan(ctx, &stats)

	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

type CarDrivingStats struct {
	CarId                  int     `json:"car_id,omitempty"`
	OrderAmount            int     `json:"order_amount,omitempty"`
	OperationManualMileage float32 `json:"operation_manual_mileage,omitempty"`
	OperationAutoMileage   float32 `json:"operation_auto_mileage,omitempty"`
	OperationFaultTimes    int     `json:"operation_fault_times,omitempty"`
	MaintainManualMileage  float32 `json:"maintain_manual_mileage,omitempty"`
	MaintainAutoMileage    float32 `json:"maintain_auto_mileage,omitempty"`
	MaintainRemoteMileage  float32 `json:"maintain_remote_mileage,omitempty"`
	MaintainFaultTimes     int     `json:"maintain_fault_times,omitempty"`
	OrderCountFinish       int     `json:"order_count_finish,omitempty"`
	OrderCountCancel       int     `json:"order_count_cancel,omitempty"`
}

func (r *AdminRepo) GetCarsDrivingStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*CarDrivingStats, error) {
	var stats []*CarDrivingStats

	query := r.mysql.MainDB().StatsHourlyCar.Query()
	if len(scenicAreaIDs) > 0 {
		query.Where(statshourlycar.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	total, err := query.Clone().Select(statshourlycar.FieldCarID).Unique(true).Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	err = query.
		Order(func(s *sql.Selector) { s.OrderBy(sql.Desc("order_amount")) }).
		Offset(offset).
		Limit(limit).
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualMileage), "operation_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoMileage), "operation_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationFaultTimes), "operation_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainManualMileage), "maintain_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainAutoMileage), "maintain_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainRemoteMileage), "maintain_remote_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainFaultTimes), "maintain_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "order_count_cancel"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return 0, nil, fmt.Errorf("db query error: %w", err)
	}

	return total, stats, nil
}

type CarOperationStats struct {
	CarId                   int     `json:"car_id,omitempty"`
	Days                    int     `json:"days,omitempty"`
	OrderAmount             int     `json:"order_amount,omitempty"`
	OrderCountFinish        int     `json:"order_count_finish,omitempty"`
	OrderCountCancel        int     `json:"order_count_cancel,omitempty"`
	OperationLockDuration   float32 `json:"operation_lock_duration,omitempty"`
	OperationManualDuration float32 `json:"operation_manual_duration,omitempty"`
	OperationAutoDuration   float32 `json:"operation_auto_duration,omitempty"`
}

func (r *AdminRepo) GetCarOperationStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, gteSec int) (*CarOperationStats, error) {
	var stats []*CarOperationStats

	query := r.mysql.MainDB().StatsDailyCar.Query().Where(statsdailycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statsdailycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statsdailycar.PeriodEQ(period))
	}

	query.Where(func(s *sql.Selector) {
		s.Where(sql.P(func(b *sql.Builder) {
			b.Ident("operation_lock_duration").WriteByte('+')
			b.Ident("operation_manual_duration").WriteByte('+')
			b.Ident("operation_auto_duration").WriteOp(sql.OpGTE).Arg(gteSec)
		}))
	})

	err := query.
		GroupBy(statsdailycar.FieldCarID).
		Aggregate(
			ent.As(ent.Count(), "days"),
			ent.As(ent.Sum(statsdailycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statsdailycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statsdailycar.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statsdailycar.FieldOperationLockDuration), "operation_lock_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOperationAutoDuration), "operation_auto_duration"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &CarOperationStats{
			CarId:                   carId,
			Days:                    0,
			OperationLockDuration:   0,
			OperationManualDuration: 0,
			OperationAutoDuration:   0,
		}, nil
	}

	return stats[0], nil
}

type CarOperationStatsHourly struct {
	CarId                   int     `json:"car_id,omitempty"`
	OrderAmount             int     `json:"order_amount,omitempty"`
	OrderCountFinish        int     `json:"order_count_finish,omitempty"`
	OrderCountCancel        int     `json:"order_count_cancel,omitempty"`
	OperationLockDuration   float32 `json:"operation_lock_duration,omitempty"`
	OperationManualDuration float32 `json:"operation_manual_duration,omitempty"`
	OperationAutoDuration   float32 `json:"operation_auto_duration,omitempty"`
}

func (r *AdminRepo) GetCarOperationStatsHourly(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, gteSec int) (*CarOperationStatsHourly, error) {
	var stats []*CarOperationStatsHourly

	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	query.Where(func(s *sql.Selector) {
		s.Where(sql.P(func(b *sql.Builder) {
			b.Ident("operation_lock_duration").WriteByte('+')
			b.Ident("operation_manual_duration").WriteByte('+')
			b.Ident("operation_auto_duration").WriteOp(sql.OpGTE).Arg(gteSec)
		}))
	})

	err := query.
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statshourlycar.FieldOperationLockDuration), "operation_lock_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoDuration), "operation_auto_duration"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &CarOperationStatsHourly{
			CarId: carId,
		}, nil
	}

	return stats[0], nil
}

type CarDailyStats struct {
	CarId                   int     `json:"car_id,omitempty"`
	Days                    int     `json:"days,omitempty"`
	OrderAmount             int     `json:"order_amount,omitempty"`
	OrderCountFinish        int     `json:"order_count_finish,omitempty"`
	OrderCountCancel        int     `json:"order_count_cancel,omitempty"`
	OrderDuration           int     `json:"order_duration,omitempty"`
	OrderScore              int     `json:"order_score,omitempty"`
	OperationManualMileage  float32 `json:"operation_manual_mileage,omitempty"`
	OperationAutoMileage    float32 `json:"operation_auto_mileage,omitempty"`
	MaintainManualMileage   float32 `json:"maintain_manual_mileage,omitempty"`
	MaintainAutoMileage     float32 `json:"maintain_auto_mileage,omitempty"`
	MaintainRemoteMileage   float32 `json:"maintain_remote_mileage,omitempty"`
	OperationLockDuration   float32 `json:"operation_lock_duration,omitempty"`
	OperationManualDuration float32 `json:"operation_manual_duration,omitempty"`
	OperationAutoDuration   float32 `json:"operation_auto_duration,omitempty"`
	OperationFaultTimes     int     `json:"operation_fault_times,omitempty"`
	MaintainFaultTimes      int     `json:"maintain_fault_times,omitempty"`
	AlarmTimes              int     `json:"alarm_times,omitempty"`
}

func (r *AdminRepo) GetCarDailyStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) (*CarDailyStats, error) {
	var stats []*CarDailyStats

	query := r.mysql.MainDB().StatsDailyCar.Query()
	if carId > 0 {
		query.Where(statsdailycar.CarIDEQ(carId))
	}
	if !stime.IsZero() {
		query.Where(statsdailycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statsdailycar.StatsTimeLT(etime))
	}
	if period != 0 {
		query.Where(statsdailycar.PeriodEQ(period))
	}

	err := query.
		GroupBy(statsdailycar.FieldCarID).
		Aggregate(
			ent.As(ent.Count(), "days"),
			ent.As(ent.Sum(statsdailycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statsdailycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statsdailycar.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statsdailycar.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOrderScore), "order_score"),
			ent.As(ent.Sum(statsdailycar.FieldOperationManualMileage), "operation_manual_mileage"),
			ent.As(ent.Sum(statsdailycar.FieldOperationAutoMileage), "operation_auto_mileage"),
			ent.As(ent.Sum(statsdailycar.FieldMaintainManualMileage), "maintain_manual_mileage"),
			ent.As(ent.Sum(statsdailycar.FieldMaintainAutoMileage), "maintain_auto_mileage"),
			ent.As(ent.Sum(statsdailycar.FieldMaintainRemoteMileage), "maintain_remote_mileage"),
			ent.As(ent.Sum(statsdailycar.FieldOperationLockDuration), "operation_lock_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOperationAutoDuration), "operation_auto_duration"),
			ent.As(ent.Sum(statsdailycar.FieldOperationFaultTimes), "operation_fault_times"),
			ent.As(ent.Sum(statsdailycar.FieldMaintainFaultTimes), "maintain_fault_times"),
			ent.As(ent.Sum(statsdailycar.FieldAlarmTimes), "alarm_times"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &CarDailyStats{CarId: carId}, nil
	}

	return stats[0], nil
}

type CarHourlyStats struct {
	CarId                   int     `json:"car_id,omitempty"`
	OrderAmount             int     `json:"order_amount,omitempty"`
	OrderCountFinish        int     `json:"order_count_finish,omitempty"`
	OrderCountCancel        int     `json:"order_count_cancel,omitempty"`
	OrderDuration           int     `json:"order_duration,omitempty"`
	OrderScore              int     `json:"order_score,omitempty"`
	OperationManualMileage  float32 `json:"operation_manual_mileage,omitempty"`
	OperationAutoMileage    float32 `json:"operation_auto_mileage,omitempty"`
	MaintainManualMileage   float32 `json:"maintain_manual_mileage,omitempty"`
	MaintainAutoMileage     float32 `json:"maintain_auto_mileage,omitempty"`
	MaintainRemoteMileage   float32 `json:"maintain_remote_mileage,omitempty"`
	OperationLockDuration   float32 `json:"operation_lock_duration,omitempty"`
	OperationManualDuration float32 `json:"operation_manual_duration,omitempty"`
	OperationAutoDuration   float32 `json:"operation_auto_duration,omitempty"`
	OperationFaultTimes     int     `json:"operation_fault_times,omitempty"`
	MaintainFaultTimes      int     `json:"maintain_fault_times,omitempty"`
	AlarmTimes              int     `json:"alarm_times,omitempty"`
}

func (r *AdminRepo) GetCarHourlyStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) (*CarHourlyStats, error) {
	var stats []*CarHourlyStats

	query := r.mysql.MainDB().StatsHourlyCar.Query()
	if carId > 0 {
		query.Where(statshourlycar.CarIDEQ(carId))
	}
	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}
	if period != 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statshourlycar.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOrderScore), "order_score"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualMileage), "operation_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoMileage), "operation_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainManualMileage), "maintain_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainAutoMileage), "maintain_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainRemoteMileage), "maintain_remote_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationLockDuration), "operation_lock_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoDuration), "operation_auto_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationFaultTimes), "operation_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainFaultTimes), "maintain_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldAlarmTimes), "alarm_times"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return &CarHourlyStats{CarId: carId}, nil
	}

	return stats[0], nil
}

func (r *AdminRepo) GetCarMonthOrderAmountTrend(ctx context.Context, carId int, year int, period int) ([]*MonthOrderAmountStats, error) {
	var stats []*MonthOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByM(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldM).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarDayOrderAmountTrend(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderAmountStats, error) {
	var stats []*DayOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByD(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldD).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarWeekdayOrderAmountTrend(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderAmountStats, error) {
	var stats []*WeekdayOrderAmountStats
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldWeekday).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarHourOrderAmountTrend(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderAmountTrend, error) {
	var stats []*HourOrderAmountTrend
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarYearOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountTrend2, error) {
	var stats []*YearOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.Order(statshourlycar.ByY(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldY).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarMonthOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountTrend2, error) {
	var stats []*MonthOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
		).
		Aggregate(ent.Sum(statsdailycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarDayOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountTrend2, error) {
	var stats []*DayOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
		).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarHourOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountTrend2, error) {
	var stats []*HourOrderAmountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
			statshourlycar.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
			statshourlycar.FieldH,
		).
		Aggregate(ent.Sum(statshourlycar.FieldOrderAmount)).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarMonthOrderAmountAvg(ctx context.Context, carId int, year int, period int) ([]*MonthOrderAmountAvg, error) {
	var stats []*MonthOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByM(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarDayOrderAmountAvg(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderAmountAvg, error) {
	var stats []*DayOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByD(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldD).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarWeekdayOrderAmountAvg(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderAmountAvg, error) {
	var stats []*WeekdayOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldWeekday).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarHourOrderAmountAvg(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderAmountAvg, error) {
	var stats []*HourOrderAmountAvg
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarYearOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountAvg2, error) {
	var stats []*YearOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.Order(statshourlycar.ByY(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldY).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarMonthOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountAvg2, error) {
	var stats []*MonthOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(
		statshourlycar.ByY(sql.OrderAsc()),
		statshourlycar.ByM(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldY, statshourlycar.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarDayOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountAvg2, error) {
	var stats []*DayOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}
func (r *AdminRepo) GetCarHourOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountAvg2, error) {
	var stats []*HourOrderAmountAvg2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
			statshourlycar.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
			statshourlycar.FieldH,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "sum"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarMonthOrderCountTrend(ctx context.Context, carId int, year int, period int) ([]*MonthOrderCountTrend, error) {
	var stats []*MonthOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByM(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldM).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarDayOrderCountTrend(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderCountTrend, error) {
	var stats []*DayOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByD(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldD).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarWeekdayOrderCountTrend(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderCountTrend, error) {
	var stats []*WeekdayOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.WeekEQ(week))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByWeekday(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldWeekday).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarHourOrderCountTrend(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderCountTrend, error) {
	var stats []*HourOrderCountTrend
	query := r.mysql.MainDB().StatsHourlyCar.Query().
		Where(statshourlycar.CarIDEQ(carId)).
		Where(statshourlycar.YEQ(year)).
		Where(statshourlycar.MEQ(month)).
		Where(statshourlycar.DEQ(day))

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.Order(statshourlycar.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarYearOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderCountTrend2, error) {
	var stats []*YearOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.Order(statshourlycar.ByY(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldY).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarMonthOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderCountTrend2, error) {
	var stats []*MonthOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarDayOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderCountTrend2, error) {
	var stats []*DayOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarHourOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountTrend2, error) {
	var stats []*HourOrderCountTrend2
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}
	err := query.
		Order(
			statshourlycar.ByY(sql.OrderAsc()),
			statshourlycar.ByM(sql.OrderAsc()),
			statshourlycar.ByD(sql.OrderAsc()),
			statshourlycar.ByH(sql.OrderAsc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
			statshourlycar.FieldH,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarDayOrderStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error) {
	var stats []*DayOrderStats
	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	err = query.Offset(offset).Limit(limit).
		Order(
			statshourlycar.ByY(sql.OrderDesc()),
			statshourlycar.ByM(sql.OrderDesc()),
			statshourlycar.ByD(sql.OrderDesc()),
		).
		GroupBy(
			statshourlycar.FieldY,
			statshourlycar.FieldM,
			statshourlycar.FieldD,
		).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Query error: %w", err)
	}

	return total, stats, nil
}

func (r *AdminRepo) GetCarHourOrderCountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountStats, error) {
	var stats []*HourOrderCountStats

	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(statshourlycar.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "finish_count"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "cancel_count"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db.Query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarHourOrderAmountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountStats, error) {
	var stats []*HourOrderAmountStats

	query := r.mysql.MainDB().StatsHourlyCar.Query().Where(statshourlycar.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}

	if period > 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		Order(statshourlycar.ByH(sql.OrderAsc())).
		GroupBy(statshourlycar.FieldH).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db.Query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarOrderList(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.Order, error) {
	query := r.mysql.MainDB().Order.Query().Where(order.CarIDEQ(carId))

	if !stime.IsZero() {
		query.Where(order.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(order.Or(order.CreateTimeLT(etime), order.FinishTimeLT(etime)))
	}
	if period > 0 {
		query.Where(order.PeriodEQ(period))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	list, err := query.Order(order.ByID(sql.OrderDesc())).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Query error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) GetCarAlarmList(ctx context.Context, deviceId string, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.CarAlarm, error) {
	query := r.mysql.MainDB().CarAlarm.Query().Where(caralarm.DeviceIDEQ(deviceId))

	if !stime.IsZero() {
		query.Where(caralarm.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(caralarm.CreateTimeLT(etime))
	}
	// if period > 0 {
	// 	query.Where(caralarm.PeriodEQ(period))
	// }

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	list, err := query.Order(caralarm.ByID(sql.OrderDesc())).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Query error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) GetStatsDaily(ctx context.Context, scenicAreaId int) ([]*ent.StatsDaily, error) {
	return r.mysql.MainDB().StatsDaily.Query().
		Where(statsdaily.ScenicAreaIDEQ(scenicAreaId)).
		Order(statsdaily.ByID(sql.OrderAsc())).
		All(ctx)
}

func (r *AdminRepo) GetScenicAreaStatsDaily(ctx context.Context, scenicAreaId int, year int, month int, day int) (*ent.StatsDailyScenicArea, error) {
	return r.mysql.MainDB().StatsDailyScenicArea.Query().
		Where(statsdailyscenicarea.ScenicAreaIDEQ(scenicAreaId)).
		Where(statsdailyscenicarea.YEQ(year)).
		Where(statsdailyscenicarea.MEQ(month)).
		Where(statsdailyscenicarea.DEQ(day)).
		First(ctx)
}

func (r *AdminRepo) GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return r.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.CreateTimeGTE(startTime)).
		Where(order.CreateTimeLT(endTime)).
		All(ctx)
}

func (r *AdminRepo) GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error) {
	return r.mysql.MainDB().Order.Query().
		Where(order.ScenicAreaIDEQ(scenicAreaID)).
		Where(order.OrderStateIn(fieldstate.OrderState_Completed, fieldstate.OrderState_Cancelled)).
		Where(order.FinishTimeGTE(startTime)).
		Where(order.FinishTimeLT(endTime)).
		All(ctx)
}

func (r *AdminRepo) AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error) {
	return r.mysql.MainDB().StatsDailyScenicArea.Create().
		SetScenicAreaID(dailyStats.ScenicAreaID).
		SetY(dailyStats.Y).
		SetM(dailyStats.M).
		SetD(dailyStats.D).
		SetWeek(dailyStats.Week).
		SetWeekday(dailyStats.Weekday).
		SetPeriod(dailyStats.Period).
		SetUserCountLogin(dailyStats.UserCountLogin).
		SetUserCountRegister(dailyStats.UserCountRegister).
		SetUserCountOrder(dailyStats.UserCountOrder).
		SetOrderCountCreate(dailyStats.OrderCountCreate).
		SetOrderCountFinish(dailyStats.OrderCountFinish).
		SetOrderCountCancel(dailyStats.OrderCountCancel).
		SetOrderAmount(dailyStats.OrderAmount).
		SetOrderDuration(dailyStats.OrderDuration).
		SetOrderMileage(dailyStats.OrderMileage).
		SetCarCountDeploy(dailyStats.CarCountDeploy).
		SetCarCountOperation(dailyStats.CarCountOperation).
		SetCarOperationNormalDuration(dailyStats.CarOperationNormalDuration).
		SetCarOperationFaultDuration(dailyStats.CarOperationFaultDuration).
		SetCarOperationMileage(dailyStats.CarOperationMileage).
		SetCarOperationFaultTimes(dailyStats.CarOperationFaultTimes).
		SetCarMaintainNormalDuration(dailyStats.CarMaintainNormalDuration).
		SetCarMaintainFaultDuration(dailyStats.CarMaintainFaultDuration).
		SetCarMaintainMileage(dailyStats.CarMaintainMileage).
		SetCarMaintainFaultTimes(dailyStats.CarMaintainFaultTimes).
		SetCarAlarmTimes(dailyStats.CarAlarmTimes).
		SetStatsTime(dailyStats.StatsTime).
		Save(ctx)
}

func (r *AdminRepo) GetScenicAreaCarHourlyStats(ctx context.Context, scenicAreaIds []int, stime time.Time, etime time.Time, period int) ([]*CarHourlyStats, error) {
	var stats []*CarHourlyStats

	query := r.mysql.MainDB().StatsHourlyCar.Query()
	if len(scenicAreaIds) > 0 {
		query.Where(statshourlycar.ScenicAreaIDIn(scenicAreaIds...))
	}
	if !stime.IsZero() {
		query.Where(statshourlycar.StatsTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(statshourlycar.StatsTimeLT(etime))
	}
	if period != 0 {
		query.Where(statshourlycar.PeriodEQ(period))
	}

	err := query.
		GroupBy(statshourlycar.FieldCarID).
		Aggregate(
			ent.As(ent.Sum(statshourlycar.FieldOrderAmount), "order_amount"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountFinish), "order_count_finish"),
			ent.As(ent.Sum(statshourlycar.FieldOrderCountCancel), "order_count_cancel"),
			ent.As(ent.Sum(statshourlycar.FieldOrderDuration), "order_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOrderScore), "order_score"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualMileage), "operation_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoMileage), "operation_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainManualMileage), "maintain_manual_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainAutoMileage), "maintain_auto_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainRemoteMileage), "maintain_remote_mileage"),
			ent.As(ent.Sum(statshourlycar.FieldOperationLockDuration), "operation_lock_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationManualDuration), "operation_manual_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationAutoDuration), "operation_auto_duration"),
			ent.As(ent.Sum(statshourlycar.FieldOperationFaultTimes), "operation_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldMaintainFaultTimes), "maintain_fault_times"),
			ent.As(ent.Sum(statshourlycar.FieldAlarmTimes), "alarm_times"),
		).
		Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	if len(stats) == 0 {
		return nil, nil
	}

	return stats, nil
}

func (r *AdminRepo) GetCarAlarmLevelRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmLevelRank, error) {
	var stats []*AlarmLevelRank
	query := r.mysql.MainDB().CarAlarm.Query().Where(caralarm.DeviceIDEQ(deviceId))
	if !stime.IsZero() {
		query.Where(caralarm.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(caralarm.CreateTimeLT(etime))
	}

	err := query.GroupBy(caralarm.FieldLevel).Aggregate(ent.Count()).Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarAlarmModuleRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmModuleRank, error) {
	var stats []*AlarmModuleRank
	query := r.mysql.MainDB().CarAlarm.Query().Where(caralarm.DeviceIDEQ(deviceId))
	if !stime.IsZero() {
		query.Where(caralarm.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(caralarm.CreateTimeLT(etime))
	}

	err := query.GroupBy(caralarm.FieldModuleName).Aggregate(ent.Count()).Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarAlarmIDRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmIDRank, error) {
	var stats []*AlarmIDRank
	query := r.mysql.MainDB().CarAlarm.Query().Where(caralarm.DeviceIDEQ(deviceId))
	if !stime.IsZero() {
		query.Where(caralarm.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(caralarm.CreateTimeLT(etime))
	}

	err := query.GroupBy(caralarm.FieldAlarmID, caralarm.FieldDesc).Aggregate(ent.Count()).Scan(ctx, &stats)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}

	return stats, nil
}

func (r *AdminRepo) GetCarLogUploadList(ctx context.Context, carId int, offset int, limit int) (int, []*ent.CarLogUpload, error) {
	query := r.mysql.MainDB().CarLogUpload.Query().Where(carlogupload.CarIDEQ(carId))

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Count error: %w", err)
	}

	list, err := query.Order(carlogupload.ByID(sql.OrderDesc())).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("db.Query error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) AddCarLogUploadQueue(ctx context.Context, carId int, deviceId string, uuid int64, downloadUrl string) (*ent.CarLogUpload, error) {
	return r.mysql.MainDB().CarLogUpload.Create().
		SetCarID(carId).
		SetDeviceID(deviceId).
		SetUUID(uuid).
		SetDownloadURL(downloadUrl).
		Save(ctx)
}

func (r *AdminRepo) GetOrderRefundList(ctx context.Context, req *GetOrderRefundListReq) (int, []*ent.OrderRefund, error) {
	query := r.mysql.MainDB().OrderRefund.Query()
	if len(req.ScenicAreaIds) > 0 {
		query.Where(orderrefund.ScenicAreaIDIn(req.ScenicAreaIds...))
	}
	if req.Type >= 0 {
		query.Where(orderrefund.TypeEQ(req.Type))
	}
	if req.State > 0 {
		query.Where(orderrefund.StateEQ(req.State))
	}
	if req.OrderNo != "" {
		query.Where(orderrefund.OrderNoEQ(req.OrderNo))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Offset(req.Offset).Limit(req.Limit).Order(orderrefund.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) GetOperationUser(ctx context.Context, id int) (*ent.OperationUser, error) {
	return r.mysql.MainDB().OperationUser.Get(ctx, id)
}

type RefundStats struct {
	RefundAmount int `json:"refund_amount,omitempty"`
}

func (r *AdminRepo) GetOrderRefundAmount(ctx context.Context, scenicAreaIDs []int, typ fieldtype.OrderRefundType, stime time.Time, etime time.Time) (int, error) {
	var stats []*RefundStats

	query0 := r.mysql.MainDB().Order.Query().Where(order.IsTestOrderEQ(true))
	if len(scenicAreaIDs) > 0 {
		query0.Where(order.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query0.Where(order.CreateTimeGTE(stime))
	}
	if !etime.IsZero() {
		query0.Where(order.CreateTimeLT(etime))
	}

	testOrderIds, err := query0.IDs(ctx)
	if err != nil {
		return 0, fmt.Errorf("db query error: %w", err)
	}

	query := r.mysql.MainDB().OrderRefund.Query().
		Where(orderrefund.TypeEQ(int(typ))).
		Where(orderrefund.StateEQ(fieldstate.OrderRefundState_Refunded))

	if len(testOrderIds) > 0 {
		query.Where(orderrefund.OrderIDNotIn(testOrderIds...))
	}

	if len(scenicAreaIDs) > 0 {
		query.Where(orderrefund.ScenicAreaIDIn(scenicAreaIDs...))
	}
	if !stime.IsZero() {
		query.Where(orderrefund.FinishTimeGTE(stime))
	}
	if !etime.IsZero() {
		query.Where(orderrefund.FinishTimeLT(etime))
	}

	err = query.Aggregate(ent.As(ent.Sum(orderrefund.FieldRefundAmount), "refund_amount")).Scan(ctx, &stats)
	if err != nil {
		return 0, fmt.Errorf("db query error: %w", err)
	}
	if len(stats) == 0 {
		return 0, nil
	}

	return stats[0].RefundAmount, nil
}

func (r *AdminRepo) GetOrderRefunds(ctx context.Context) ([]*ent.OrderRefund, error) {
	return r.mysql.MainDB().OrderRefund.Query().Where(orderrefund.ScenicAreaIDEQ(0)).All(ctx)
}

func (r *AdminRepo) GetOrder(ctx context.Context, orderId int) (*ent.Order, error) {
	return r.mysql.GetOrder(ctx, orderId)
}

func (r *AdminRepo) UpdateOrderRefunds(ctx context.Context, refundId int, scenicAreaId int, orderNo string, ftime time.Time) error {
	update := r.mysql.MainDB().OrderRefund.UpdateOneID(refundId).
		SetScenicAreaID(scenicAreaId).
		SetOrderNo(orderNo)

	if !ftime.IsZero() {
		update.SetFinishTime(ftime)
	}

	return update.Exec(ctx)
}

func (r *AdminRepo) GetPoiExtendYokees(ctx context.Context, extendYokeeIds []int) ([]*ent.PoiExtendYokee, error) {
	return r.mysql.MainDB().PoiExtendYokee.Query().
		Where(poiextendyokee.IDIn(extendYokeeIds...)).
		All(ctx)
}

func (r *AdminRepo) GetPoisByIds(ctx context.Context, poiIds []int) ([]*ent.Poi, error) {
	return r.mysql.MainDB().Poi.Query().Where(poi.IDIn(poiIds...)).All(ctx)
}

func (r *AdminRepo) GetRouteList(ctx context.Context, req *GetRouteList) (int, []*ent.Route, error) {
	query := r.mysql.MainDB().Route.Query()
	if req.ScenicAreaId > 0 {
		query.Where(route.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	list, err := query.Order(route.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}
	return count, list, nil
}

func (r *AdminRepo) CreateRoute(ctx context.Context, req *ent.Route) (*ent.Route, error) {
	return r.mysql.MainDB().Route.Create().
		SetScenicAreaID(req.ScenicAreaID).
		SetType(req.Type).
		SetName(req.Name).
		SetPoiIds(req.PoiIds).
		SetRoutingPath(req.RoutingPath).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *AdminRepo) GetRoute(ctx context.Context, id int) (*ent.Route, error) {
	return r.mysql.MainDB().Route.Get(ctx, id)
}

func (r *AdminRepo) UpdateRoute(ctx context.Context, req *UpdateRoute) (*ent.Route, error) {
	return r.mysql.MainDB().Route.UpdateOneID(req.Id).
		SetName(req.Name).
		SetRemark(req.Remark).
		Save(ctx)
}

func (r *AdminRepo) DeleteRoute(ctx context.Context, id int) error {
	return r.mysql.MainDB().Route.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) GetCouponList(ctx context.Context, req *GetCouponList) (int, []*ent.Coupon, error) {
	query := r.mysql.MainDB().Coupon.Query()
	if req.ScenicAreaId > 0 {
		query.Where(coupon.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	if req.UserId > 0 {
		query.Where(coupon.UserIDEQ(req.UserId))
	}

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}
	list, err := query.Order(coupon.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Order error: %w", err)
	}

	return count, list, nil
}

func (r *AdminRepo) CreateCoupon(ctx context.Context, req *ent.Coupon) (*ent.Coupon, error) {
	return r.mysql.MainDB().Coupon.Create().
		SetNillableScenicAreaID(req.ScenicAreaID).
		SetName(req.Name).
		SetCouponNo(req.CouponNo).
		SetUserID(req.UserID).
		SetLimitAmount(req.LimitAmount).
		SetCouponAmount(req.CouponAmount).
		SetState(req.State).
		SetValidStartTime(req.ValidStartTime).
		SetValidEndTime(req.ValidEndTime).
		Save(ctx)
}

func (r *AdminRepo) GetOrderAppealList(ctx context.Context, req *GetOrderAppealList) (int, []*ent.OrderAppeal, error) {
	query := r.mysql.MainDB().OrderAppeal.Query()
	if req.ScenicAreaId > 0 {
		query.Where(orderappeal.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	if req.State > 0 {
		query.Where(orderappeal.StateEQ(req.State))
	}
	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}
	list, err := query.Order(orderappeal.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}
	return count, list, nil
}

func (r *AdminRepo) GetCarFlightList(ctx context.Context, req *GetCarFlightList) (int, []*ent.CarsFlight, error) {
	query := r.mysql.MainDB().CarsFlight.Query()
	if req.ScenicAreaId > 0 {
		query.Where(carsflight.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	if req.CarId > 0 {
		query.Where(carsflight.CarIDEQ(req.CarId))
	}
	if req.RouteId > 0 {
		query.Where(carsflight.RouteIDEQ(req.RouteId))
	}
	count, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}
	list, err := query.Order(carsflight.ByID(sql.OrderDesc())).Offset(req.Offset).Limit(req.Limit).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}
	return count, list, nil
}

func (r *AdminRepo) GetCarExtendYokee(ctx context.Context, extendId int) (*ent.CarExtendYokee, error) {
	return r.mysql.MainDB().CarExtendYokee.Get(ctx, extendId)
}

func (r *AdminRepo) GetScenicAreaBusCars(ctx context.Context, scenicAreaId int) ([]*ent.Car, error) {
	return r.mysql.MainDB().Car.Query().
		Where(car.ScenicAreaIDEQ(scenicAreaId)).
		Where(car.OperationModeEQ(int(fieldtype.CarOperationModel_PublicBus))).
		All(ctx)
}

func (r *AdminRepo) UpdateCarExtendYokeeId(ctx context.Context, carId int, extendYokeeId int) (*ent.Car, error) {
	return r.mysql.MainDB().Car.UpdateOneID(carId).
		SetExtendYokeeID(extendYokeeId).
		Save(ctx)
}

func (r *AdminRepo) GetSshAccount(ctx context.Context, id int) (*ent.SshAccount, error) {
	return r.mysql.MainDB().SshAccount.Get(ctx, id)
}

func (r *AdminRepo) GetUsingSshAccounts(ctx context.Context) ([]*ent.SshAccount, error) {
	return r.mysql.MainDB().SshAccount.Query().Where(sshaccount.StateEQ(int(fieldstate.SshAccountState_Using))).All(ctx)
}

func (r *AdminRepo) GetSshAccountList(ctx context.Context, req *GetSshAccountList) (int, []*ent.SshAccount, error) {
	query := r.mysql.MainDB().SshAccount.Query()
	if req.Type != "" {
		query.Where(sshaccount.TypeEQ(req.Type))
	}
	if req.Username != "" {
		query.Where(sshaccount.UsernameContains(req.Username))
	}
	if req.State > 0 {
		query.Where(sshaccount.StateEQ(int(req.State)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	data, err := query.Offset(req.Offset).Limit(req.Limit).Order(sshaccount.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return total, data, nil
}

func (r *AdminRepo) CreateSshAccount(ctx context.Context, req *CreateSshAccount) (*ent.SshAccount, error) {
	return r.mysql.MainDB().SshAccount.Create().
		SetType(req.Type).
		SetUsername(req.Username).
		SetPassword(req.Password).
		Save(ctx)
}

func (r *AdminRepo) UpdateSshAccount(ctx context.Context, req *UpdateSshAccount) (*ent.SshAccount, error) {
	return r.mysql.MainDB().SshAccount.UpdateOneID(req.Id).
		SetType(req.Type).
		SetUsername(req.Username).
		SetPassword(req.Password).
		Save(ctx)
}

func (r *AdminRepo) DeleteSshAccount(ctx context.Context, id int) error {
	return r.mysql.MainDB().SshAccount.DeleteOneID(id).Exec(ctx)
}

func (r *AdminRepo) UpdateLoginSshAccount(ctx context.Context, id int, carId int, scenicAreaId int) error {
	return r.mysql.MainDB().SshAccount.UpdateOneID(id).
		Where(sshaccount.StateEQ(int(fieldstate.SshAccountState_Unuse))).
		SetState(int(fieldstate.SshAccountState_Using)).
		SetCarID(carId).
		SetScenicAreaID(scenicAreaId).
		SetUseTime(time.Now()).
		Exec(ctx)
}

func (r *AdminRepo) UpdateLogoutSshAccount(ctx context.Context, id int, carid int) error {
	return r.mysql.MainDB().SshAccount.UpdateOneID(id).
		Where(sshaccount.StateEQ(int(fieldstate.SshAccountState_Using))).
		Where(sshaccount.CarIDEQ(carid)).
		SetState(int(fieldstate.SshAccountState_Unuse)).
		ClearCarID().
		ClearScenicAreaID().
		ClearUseTime().
		Exec(ctx)
}
