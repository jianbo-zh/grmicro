package repo

import (
	"context"
	"time"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"
)

type IAdminRepo interface {
	FindScenicAreaListByName(context.Context, string) ([]*ent.ScenicArea, error)
	FindScenicAreaListByIDs(context.Context, []int) ([]*ent.ScenicArea, error)

	FindScenicAreaList(context.Context, *FindScenicAreaList) (int, []*ent.ScenicArea, error)
	GetScenicArea(context.Context, int) (*ent.ScenicArea, error)
	GetScenicAreaExtendYokee(ctx context.Context, scenicAreaId int) (*ent.ScenicAreaExtendYokee, error)
	GetScenicAreaList(context.Context, []int) ([]*ent.ScenicArea, error)
	GetAllScenicAreaIDs(ctx context.Context) ([]int, error)
	CreateScenicArea(context.Context, *CreateScenicArea) (*ent.ScenicArea, error)
	UpdateScenicArea(context.Context, *UpdateScenicArea) (*ent.ScenicArea, error)
	UpdateScenicAreaExtendYokeeId(ctx context.Context, scenicAreaId int, extendYokeeId int) (*ent.ScenicArea, error)
	DeleteScenicArea(context.Context, int) error
	DeleteScenicAreaExtendYokee(context.Context, int) error

	FindAccountList(context.Context, *FindAccountList) (int, []*ent.Account, error)
	GetAccount(context.Context, int) (*ent.Account, error)
	FindAccount(context.Context, int, []int) (*ent.Account, error)
	CreateAccount(context.Context, *CreateAccount) (*ent.Account, error)
	UpdateAccount(context.Context, *UpdateAccount) (int, error)
	UpdateAccountPassword(context.Context, *UpdateAccountPassword) (int, error)
	UpdateAccountTokenHash(ctx context.Context, req *UpdateAccountTokenHash) (*ent.Account, error)
	DelAccount(context.Context, int, []int) (int, error)
	FindAccountByAccount(context.Context, string) (*ent.Account, error)

	FindRoleListPage(context.Context, *ListBaseRequest) ([]*ent.Role, error)
	FindRole(context.Context, int) (*ent.Role, error)
	CreateRole(context.Context, *ent.Role) (*ent.Role, error)
	UpdateRole(context.Context, *ent.Role) (int, error)
	DelRole(context.Context, int) (int, error)
	FindRoleCount(context.Context, *ListBaseRequest) (int, error)
	UpdateRoleToAccess(context.Context, *BackgroundRoleAccess) (int, error)
	GetRoleInfoByID(context.Context, int) (*ent.Role, error)

	FindAccessList(context.Context) ([]*ent.Access, error)
	FindAccess(context.Context, int) (*ent.Access, error)
	CreateAccess(context.Context, *ent.Access) (*ent.Access, error)
	CreateSystemAccess(context.Context, []*ent.Access) error
	CreateSystemAccessSentinel(context.Context, int) error
	UpdateAccess(context.Context, *ent.Access) (int, error)
	DelAccess(context.Context, int) (int, error)
	FindAccessListByIds(context.Context, []int) ([]*ent.Access, error)

	FindCarsModelsListPage(context.Context, *ListBaseRequest) ([]*ent.CarsModels, error)
	FindCarsModels(context.Context, int) (*ent.CarsModels, error)
	CreateCarsModels(context.Context, *ent.CarsModels) (*ent.CarsModels, error)
	UpdateCarsModels(context.Context, *ent.CarsModels) (int, error)
	DelCarsModels(context.Context, int) (int, error)
	FindCarsModelsListByIds(context.Context, []int) ([]*ent.CarsModels, error)
	FindCarsModelsCount(context.Context, *ListBaseRequest) (int, error)

	UpdateModelCarIncr(ctx context.Context, modelID int) (*ent.CarsModels, error)

	FindCarsModelsGroupsListPage(context.Context, *ListBaseRequest) ([]*ent.CarsModelsGroups, error)
	FindCarsModelsGroups(context.Context, int) (*ent.CarsModelsGroups, error)
	CreateCarsModelsGroups(context.Context, *ent.CarsModelsGroups) (*ent.CarsModelsGroups, error)
	UpdateCarsModelsGroups(context.Context, *ent.CarsModelsGroups) (int, error)
	DelCarsModelsGroups(context.Context, int) (int, error)
	FindCarsModelsGroupsListByIds(context.Context, []int) ([]*ent.CarsModelsGroups, error)
	FindCarsModelsGroupsCount(context.Context, *ListBaseRequest) (int, error)

	FindCarsModelsParamsList(ctx context.Context, req *FindCarsModelsParamsList) (int, []*ent.CarsModelsGroupsParams, error)
	FindCarsModelsParams(ctx context.Context, id int) (*ent.CarsModelsGroupsParams, error)
	CreateCarsModelsParams(ctx context.Context, req *CreateCarsModelsParams) (*ent.CarsModelsGroupsParams, error)
	UpdateCarsModelsParams(ctx context.Context, req *UpdateCarsModelsParams) (*ent.CarsModelsGroupsParams, error)
	DeleteCarsModelsParams(ctx context.Context, id int) error

	FindCarsListPage(context.Context, *CarsListRequest) ([]*ent.Car, error)
	FindCars(context.Context, int, []int) (*ent.Car, error)
	CreateCars(context.Context, *ent.Car) (*ent.Car, error)
	CreateCarExtendYokee(ctx context.Context, req *CreateCarExtendYokee) (*ent.CarExtendYokee, error)
	UpdateCars(context.Context, *ent.Car) (int, error)
	UpdateCarExtendYokeeId(ctx context.Context, carId int, extendYokeeId int) (*ent.Car, error)
	UpdateCarExtendYokee(ctx context.Context, req *UpdateCarExtendYokee) (*ent.CarExtendYokee, error)
	DelCars(context.Context, int, []int) (int, error)
	DelCarExtendYokee(context.Context, int) error
	FindCarsListByIds(context.Context, []int, int) ([]*ent.Car, error)
	FindCarsCount(context.Context, *CarsListRequest) (int, error)
	FindCarByDevice(ctx context.Context, deviceID string) (*ent.Car, error)
	FindCarByActivateCode(ctx context.Context, activateCode string) (*ent.Car, error)
	UnbindCars(ctx context.Context, id int) (int, error)
	FindCarMonitorList(ctx context.Context, req *FindCarMonitorList) (int, []*ent.Car, error)

	FindOperationUserList(context.Context, *FindOperationUserList) (int, []*ent.OperationUser, error)
	FindOperationUser(context.Context, int, []int) (*ent.OperationUser, error)
	CreateOperationUser(context.Context, *CreateOperationUser) (*ent.OperationUser, error)
	UpdateOperationUser(context.Context, *UpdateOperationUser) (*ent.OperationUser, error)
	UpdateOperationUserPassword(context.Context, *UpdateOperationUserPassword) (int, error)
	DelOperationUser(context.Context, int, []int) error

	FindSystemLogs(ctx context.Context, req *FindSystemLogsRequest) (int, []*ent.SystemLog, error)
	FindSystemLogsByIDs(ctx context.Context, ids []uint64) ([]*ent.SystemLog, error)
	CreateSystemLog(context.Context, *ent.SystemLog) (*ent.SystemLog, error)

	GetRedis(context.Context, string) (string, error)
	DelRedis(context.Context, string) error
	SetRedis(context.Context, string, string, time.Duration) error

	CreateFile(context.Context, *ent.File) (*ent.File, error)
	GetFile(ctx context.Context, id int) (*ent.File, error)
	GetFilesByIDs(ctx context.Context, ids []int) ([]*ent.File, error)
	FindFileListByIDs(ctx context.Context, ids []int) ([]*ent.File, error)

	CreatePOI(ctx context.Context, poi *ent.Poi) (*ent.Poi, error)
	BindPoiExtendYokeeId(ctx context.Context, poiId int, extendYokeeId int) (*ent.Poi, error)
	CreatePoiExtendYokee(ctx context.Context, req *CreatePoiExtendYokee) (*ent.PoiExtendYokee, error)
	GetPoiExtendYokee(ctx context.Context, extendYokeeId int) (*ent.PoiExtendYokee, error)
	UpdatePOI(ctx context.Context, poi *ent.Poi) (int, error)
	UpdatePoiExtendYokee(ctx context.Context, req *UpdatePoiExtendYokee) (*ent.PoiExtendYokee, error)
	DeletePOI(ctx context.Context, id int) error
	DeletePoiExtendYokee(ctx context.Context, extendYokeeId int) error
	FindPOIList(ctx context.Context, req *FindPOIList) (int, []*ent.Poi, error)
	GetPois(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error)
	GetPoi(ctx context.Context, id int) (*ent.Poi, error)

	FindCarOperateLogList(ctx context.Context, req *FindCarOperateLogList) (int, []*ent.CarsOperateLog, error)

	FindCarOperateLogsByIDs(ctx context.Context, ids []int) ([]*ent.CarsOperateLog, error)
	FindCarOperateLogs(ctx context.Context, req *FindCarOperateLogs) ([]*ent.CarsOperateLog, error)

	CreateProfitReceiver(ctx context.Context, req *ent.ProfitReceiver) (*ent.ProfitReceiver, error)
	UpdateProfitReceiver(ctx context.Context, req *ent.ProfitReceiver) (int, error)
	DeleteProfitReceiver(ctx context.Context, id int) error
	GetProfitReceiver(ctx context.Context, id int, scenicAreaIDs []int) (*ent.ProfitReceiver, error)
	GetEnableProfitReceivers(ctx context.Context, scenicAreaID int) ([]*ent.ProfitReceiver, error)
	GetProfitReceiverList(ctx context.Context, req *GetProfitReceiverList) (int, []*ent.ProfitReceiver, error)
	GetPayTxBillList(ctx context.Context, req *GetPayTxBillList) (int, []*ent.PayTxBill, error)

	CreateBillingStrategy(ctx context.Context, req *ent.BillingStrategy) (*ent.BillingStrategy, error)
	UpdateBillingStrategy(ctx context.Context, req *ent.BillingStrategy) error
	DeleteBillingStrategy(ctx context.Context, req int, scenicAreaIDs []int) error
	GetBillingStrategy(ctx context.Context, scenicAreaID int, modelID int) (*ent.BillingStrategy, error)
	GetBillingStrategyList(ctx context.Context, req *GetBillingStrategyList) (int, []*ent.BillingStrategy, error)

	ExistScenicAreaMap(ctx context.Context, scenicAreaID int) (bool, error)
	GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error)
	CreateScenicAreaMap(ctx context.Context, req CreateScenicAreaMap) (*ent.ScenicAreaMap, error)
	DeleteScenicAreaMap(ctx context.Context, scenicAreaID int) error
	UpdateScenicAreaMap(ctx context.Context, req UpdateScenicAreaMap) error
	ListScenicAreaMap(ctx context.Context, req *ListScenicAreaMap) (int, []*ent.ScenicAreaMap, error)

	GetUserList(ctx context.Context, req *GetUserList) (int, []*ent.User, error)
	SetUserCls(ctx context.Context, scenicAreaId int, userId int, userCls fieldtype.UserCls) error
	CreateAppUser(context.Context, *ent.User) (*ent.User, error)
	UpdateAppUserPassword(context.Context, *UpdateAppUserPassword) (int, error)

	FindOrderList(ctx context.Context, req *FindOrderList) (int, []*ent.Order, error)

	FindSystemConfigs(ctx context.Context, req *FindSystemConfigs) ([]*ent.SystemConfig, error)
	UpdateSystemConfigs(ctx context.Context, req *UpdateSystemConfigs) error

	GetCar(ctx context.Context, id int) (*ent.Car, error)
	GetCarByDeviceID(ctx context.Context, deviceId string) (*ent.Car, error)
	GetCarsByIDs(ctx context.Context, ids []int) ([]*ent.Car, error)

	GetFeedbackList(ctx context.Context, req *GetFeedbackList) (int, []*ent.Feedback, error)
	GetUser(ctx context.Context, id int) (*ent.User, error)
	GetUserIDs(ctx context.Context, nickname string) ([]int, error)

	GetScenicAreaDailyStats1(ctx context.Context, scenicAreaID int) ([]*ent.StatsDailyScenicArea, error)
	GetScenicAreaCarModelIDs(ctx context.Context, scenicAreaID int) ([]int, error)
	GetScenicAreaCarIDs(ctx context.Context, scenicAreaID int, modelID int) ([]int, error)
	GetScenicAreasCarIDs(ctx context.Context, scenicAreaIDs []int) ([]int, error)

	GetUserCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error)
	GetActivatedCarCount(ctx context.Context, scenicAreaIDs []int) (int, error)
	GetOnlineCarCount(ctx context.Context, scenicAreaIDs []int, stime time.Time) (int, error)
	GetOperationCarCount(ctx context.Context, scenicAreaIDs []int) (int, error)
	GetFormalOrderCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error)
	GetUsingFormalOrderCount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error)
	GetFinishOrderAmount(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error)
	GetOrderDuration(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) (int, error)
	GetCarDeviceIDsByScenicAreaIDs(ctx context.Context, scenicAreaIDs []int) ([]string, error)

	GetScenicAreas(ctx context.Context, scenicAreaIDs []int, offset int, limit int) (int, []*ent.ScenicArea, error)

	GetYearCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int) ([]*CarOrderAmountStats, error)
	GetMonthCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int) ([]*CarOrderAmountStats, error)
	GetWeekdayCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int) ([]*CarOrderAmountStats, error)
	GetDayCarOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int) ([]*CarOrderAmountStats, error)

	GetCarOrderAmountTrendCustom(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time) ([]*CarOrderAmountStats, error)

	GetCarList(ctx context.Context, scenicAreaIDs []int, offset int, limit int) (int, []*ent.Car, error)

	GetFirstOrder(ctx context.Context) (*ent.Order, error)
	GetFinishOrderStats(ctx context.Context, stime, etime time.Time) ([]*OrderStats, error)
	GetCreateOrderCount(ctx context.Context, stime, etime time.Time) ([]*OrderCount, error)
	GetAllCars(ctx context.Context) ([]*ent.Car, error)

	UpdateCarNextMapVersion(ctx context.Context, carID int, mapversion string) error

	GetModelByID(ctx context.Context, modelID int) (*ent.CarsModels, error)
	GetScenicAreaModelCarIDs(ctx context.Context, scenicAreaIDs []int, modelId int, carIds []int) ([]int, error)

	GetCarVersions(ctx context.Context, scenicAreaId int, modelId int, carId int) ([]string, error)

	LastestAppVersion(ctx context.Context, req *LastestAppVersionReq) (*ent.AppVersion, error)
	GetAppVersionList(ctx context.Context, req *GetAppVersionListReq) (int, []*ent.AppVersion, error)
	AddAppVersion(ctx context.Context, req *ent.AppVersion) (*ent.AppVersion, error)
	PublishAppVersion(ctx context.Context, id int, publishTime time.Time) (*ent.AppVersion, error)
	TerminateAppVersion(ctx context.Context, id int) (*ent.AppVersion, error)

	GetCarCumulatives(ctx context.Context, carIDs []int) ([]*ent.CarCumulative, error)
	GetScenicAreaDailyStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (*ScenicAreaDailyStats, error)
	GetScenicAreaHourlyStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) (*ScenicAreaHourlyStats, error)

	GetScenicAreaMonthOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderAmountStats, error)
	GetScenicAreaDayOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderAmountStats, error)
	GetScenicAreaWeekdayOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderAmountStats, error)
	GetScenicAreaHourOrderAmountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderAmountTrend, error)

	GetScenicAreaYearOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountTrend2, error)
	GetScenicAreaMonthOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountTrend2, error)
	GetScenicAreaDayOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountTrend2, error)
	GetScenicAreaHourOrderAmountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountTrend2, error)

	GetScenicAreaOrderAmountDaily(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*ScenicOrderAmountStats, error)
	GetScenicAreaOrderAmountHourly(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, limit int) ([]*ScenicOrderAmountStats, error)
	GetScenicAreasStatsHourly(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ScenicAreaStats, error)
	GetScenicAreaActivedCarCount(ctx context.Context, scenicAreaId int) (int, error)
	GetScenicAreaCarCountDayAvgOperation(ctx context.Context, scenicAreaId int, stime time.Time, etime time.Time, period int) (float32, error)

	GetScenicAreaMonthOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderAmountAvg, error)
	GetScenicAreaDayOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderAmountAvg, error)
	GetScenicAreaWeekdayOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderAmountAvg, error)
	GetScenicAreaHourOrderAmountAvg(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderAmountAvg, error)

	GetScenicAreaYearOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountAvg2, error)
	GetScenicAreaMonthOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountAvg2, error)
	GetScenicAreaDayOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountAvg2, error)
	GetScenicAreaHourOrderAmountAvg2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountAvg2, error)

	GetScenicAreaMonthOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, period int) ([]*MonthOrderCountTrend, error)
	GetScenicAreaDayOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, period int) ([]*DayOrderCountTrend, error)
	GetScenicAreaWeekdayOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, week int, period int) ([]*WeekdayOrderCountTrend, error)
	GetScenicAreaHourOrderCountTrend(ctx context.Context, scenicAreaIDs []int, year int, month int, day int, period int) ([]*HourOrderCountTrend, error)

	GetScenicAreaYearOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*YearOrderCountTrend2, error)
	GetScenicAreaMonthOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*MonthOrderCountTrend2, error)
	GetScenicAreaDayOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*DayOrderCountTrend2, error)
	GetScenicAreaHourOrderCountTrend2(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountTrend2, error)

	GetScenicAreaDayOrderStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error)
	GetScenicAreaHourOrderCountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountStats, error)
	GetScenicAreaHourOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountStats, error)
	GetCarOrderAmountStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, limit int) ([]*CarOrderAmountStats, error)

	GetCarsDrivingStats(ctx context.Context, scenicAreaIDs []int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*CarDrivingStats, error)
	GetCarOperationStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, limitSec int) (*CarOperationStats, error)
	GetCarOperationStatsHourly(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, limitSec int) (*CarOperationStatsHourly, error)

	GetCarDailyStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) (*CarDailyStats, error)
	GetCarHourlyStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) (*CarHourlyStats, error)

	GetCarMonthOrderAmountTrend(ctx context.Context, carId int, year int, period int) ([]*MonthOrderAmountStats, error)
	GetCarDayOrderAmountTrend(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderAmountStats, error)
	GetCarWeekdayOrderAmountTrend(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderAmountStats, error)
	GetCarHourOrderAmountTrend(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderAmountTrend, error)
	GetCarYearOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountTrend2, error)
	GetCarMonthOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountTrend2, error)
	GetCarDayOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountTrend2, error)
	GetCarHourOrderAmountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountTrend2, error)

	GetCarMonthOrderAmountAvg(ctx context.Context, carId int, year int, period int) ([]*MonthOrderAmountAvg, error)
	GetCarDayOrderAmountAvg(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderAmountAvg, error)
	GetCarWeekdayOrderAmountAvg(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderAmountAvg, error)
	GetCarHourOrderAmountAvg(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderAmountAvg, error)
	GetCarYearOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderAmountAvg2, error)
	GetCarMonthOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderAmountAvg2, error)
	GetCarDayOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderAmountAvg2, error)
	GetCarHourOrderAmountAvg2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountAvg2, error)

	GetCarMonthOrderCountTrend(ctx context.Context, carId int, year int, period int) ([]*MonthOrderCountTrend, error)
	GetCarDayOrderCountTrend(ctx context.Context, carId int, year int, month int, period int) ([]*DayOrderCountTrend, error)
	GetCarWeekdayOrderCountTrend(ctx context.Context, carId int, year int, week int, period int) ([]*WeekdayOrderCountTrend, error)
	GetCarHourOrderCountTrend(ctx context.Context, carId int, year int, month int, day int, period int) ([]*HourOrderCountTrend, error)
	GetCarYearOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*YearOrderCountTrend2, error)
	GetCarMonthOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*MonthOrderCountTrend2, error)
	GetCarDayOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*DayOrderCountTrend2, error)
	GetCarHourOrderCountTrend2(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountTrend2, error)

	GetCarDayOrderStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*DayOrderStats, error)
	GetCarHourOrderCountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderCountStats, error)
	GetCarHourOrderAmountStats(ctx context.Context, carId int, stime time.Time, etime time.Time, period int) ([]*HourOrderAmountStats, error)

	GetCarOrderList(ctx context.Context, carId int, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.Order, error)
	GetCarAlarmList(ctx context.Context, deviceId string, stime time.Time, etime time.Time, period int, offset int, limit int) (int, []*ent.CarAlarm, error)
	GetStatsDaily(ctx context.Context, scenicAreaId int) ([]*ent.StatsDaily, error)
	GetScenicAreaStatsDaily(ctx context.Context, scenicAreaId int, year int, month int, day int) (*ent.StatsDailyScenicArea, error)

	GetScenicAreaCreatedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error)
	GetScenicAreaClosedOrders(ctx context.Context, scenicAreaID int, startTime, endTime time.Time) ([]*ent.Order, error)
	AddScenicAreaDailyStats(ctx context.Context, dailyStats *ent.StatsDailyScenicArea) (*ent.StatsDailyScenicArea, error)

	GetScenicAreaCarHourlyStats(ctx context.Context, scenicAreaIds []int, stime time.Time, etime time.Time, period int) ([]*CarHourlyStats, error)

	GetCarAlarmLevelRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmLevelRank, error)
	GetCarAlarmModuleRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmModuleRank, error)
	GetCarAlarmIDRank(ctx context.Context, deviceId string, stime time.Time, etime time.Time) ([]*AlarmIDRank, error)
	GetCarLogUploadList(ctx context.Context, carId int, offset int, limit int) (int, []*ent.CarLogUpload, error)
	AddCarLogUploadQueue(ctx context.Context, carId int, deviceId string, uuid int64, downloadUrl string) (*ent.CarLogUpload, error)

	GetOrderRefundList(ctx context.Context, req *GetOrderRefundListReq) (int, []*ent.OrderRefund, error)
	GetOperationUser(ctx context.Context, id int) (*ent.OperationUser, error)

	GetOrderRefundAmount(ctx context.Context, scenicAreaIDs []int, typ fieldtype.OrderRefundType, stime time.Time, etime time.Time) (int, error)

	GetOrderRefunds(ctx context.Context) ([]*ent.OrderRefund, error)
	GetOrder(ctx context.Context, orderId int) (*ent.Order, error)
	UpdateOrderRefunds(ctx context.Context, refundId int, scenicAreaId int, orderNo string, ftime time.Time) error

	CreateScenicAreaExtendYokee(context.Context, *CreateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error)
	UpdateScenicAreaExtendYokee(context.Context, *UpdateScenicAreaExtendYokee) (*ent.ScenicAreaExtendYokee, error)

	GetPoiExtendYokees(ctx context.Context, extendYokeeIds []int) ([]*ent.PoiExtendYokee, error)
	GetPoisByIds(ctx context.Context, poiIds []int) ([]*ent.Poi, error)
	GetRouteList(ctx context.Context, req *GetRouteList) (int, []*ent.Route, error)
	CreateRoute(ctx context.Context, req *ent.Route) (*ent.Route, error)
	GetRoute(ctx context.Context, id int) (*ent.Route, error)
	UpdateRoute(ctx context.Context, req *UpdateRoute) (*ent.Route, error)
	DeleteRoute(ctx context.Context, id int) error
	GetCouponList(ctx context.Context, req *GetCouponList) (int, []*ent.Coupon, error)
	CreateCoupon(ctx context.Context, req *ent.Coupon) (*ent.Coupon, error)
	GetOrderAppealList(ctx context.Context, req *GetOrderAppealList) (int, []*ent.OrderAppeal, error)
	GetCarFlightList(ctx context.Context, req *GetCarFlightList) (int, []*ent.CarsFlight, error)

	GetCarExtendYokee(ctx context.Context, extendId int) (*ent.CarExtendYokee, error)
	GetScenicAreaBusCars(ctx context.Context, scenicAreaID int) ([]*ent.Car, error)

	GetSshAccount(ctx context.Context, id int) (*ent.SshAccount, error)
	GetSshAccountList(ctx context.Context, req *GetSshAccountList) (int, []*ent.SshAccount, error)
	GetUsingSshAccounts(ctx context.Context) ([]*ent.SshAccount, error)
	CreateSshAccount(ctx context.Context, req *CreateSshAccount) (*ent.SshAccount, error)
	UpdateSshAccount(ctx context.Context, req *UpdateSshAccount) (*ent.SshAccount, error)
	DeleteSshAccount(ctx context.Context, id int) error
	UpdateLoginSshAccount(ctx context.Context, id int, carId int, scenicAreaId int) error
	UpdateLogoutSshAccount(ctx context.Context, id int, carid int) error
}

type UpdateSshAccount struct {
	Id       int
	Type     string
	Username string
	Password string
}

type CreateSshAccount struct {
	Type     string
	Username string
	Password string
}

type GetSshAccountList struct {
	Username string
	Type     string
	State    int32
	Offset   int
	Limit    int
}

type AlarmLevelRank struct {
	Level int `json:"level,omitempty"`
	Count int `json:"count,omitempty"`
}

type AlarmModuleRank struct {
	ModuleName string `json:"module_name,omitempty"`
	Count      int    `json:"count,omitempty"`
}

type AlarmIDRank struct {
	AlarmID int    `json:"alarm_id,omitempty"`
	Desc    string `json:"desc,omitempty"`
	Count   int    `json:"count,omitempty"`
}

type GetFeedbackList struct {
	UserIDs       []int
	ScenicAreaIDs []int
	StartTime     time.Time
	EntTime       time.Time
	Offset        int
	Limit         int
}

type FindScenicAreaList struct {
	ScenicAreaIDs []int
	SearchName    string
	Offset        int
	Limit         int
}

type CreateScenicArea struct {
	Code     string
	Name     string
	Address  string
	Manager  string
	Phone    string
	Timezone int
	MchId    string
	MchName  string
	WgsLon   float64
	WgsLat   float64
	GcjLon   float64
	GcjLat   float64
	BdLon    float64
	BdLat    float64
	IsYokee  bool
}

type CreateScenicAreaExtendYokee struct {
	ScenicAreaId     int
	YokeeAppId       string
	YokeeAppKey      string
	YokeeOrgId       int
	YokeeOrgName     string
	YokeeStationId   int
	YokeeStationName string
}

type UpdateScenicAreaExtendYokee struct {
	ExtendYokeeID    int
	YokeeAppId       string
	YokeeAppKey      string
	YokeeOrgId       int
	YokeeOrgName     string
	YokeeStationId   int
	YokeeStationName string
}

type UpdateScenicArea struct {
	ID       int
	Code     string
	Name     string
	Address  string
	Manager  string
	Phone    string
	Timezone int
	MchId    string
	MchName  string
	WgsLon   float64
	WgsLat   float64
	GcjLon   float64
	GcjLat   float64
	BdLon    float64
	BdLat    float64
}

type CreateCarExtendYokee struct {
	CarId            int
	YokeeVehicleId   int
	YokeeVehicleName string
}

type UpdateCarExtendYokee struct {
	ExtendYokeeId    int
	YokeeVehicleId   int
	YokeeVehicleName string
}

type FindAccountList struct {
	Name          string
	Account       string
	ScenicAreaIDs []int
	RoleID        int
	Offset        int
	Limit         int
}

type CreateAccount struct {
	Name         string
	Account      string
	Password     string
	RoleID       int
	ScenicAreaID int
	IsSuper      bool
}

type UpdateAccount struct {
	ID           int
	Name         string
	RoleID       int
	ScenicAreaID int
	IsSuper      bool
}

type UpdateAccountPassword struct {
	ScenicAreaIDs []int
	ID            int
	Password      string
}

type UpdateAccountTokenHash struct {
	ID        int
	TokenHash string
}

type ListBaseRequest struct {
	ModelID    int
	Offset     int
	Limit      int
	SearchName string
}

type BackgroundRoleAccess struct {
	ID        int
	AccessIDs []int
}

type FindCarsModelsParamsList struct {
	GroupID    int
	SearchName string
	Offset     int
	Limit      int
}

type CreateCarsModelsParams struct {
	ModelId     int32
	GroupId     int32
	ParamRemark string
	ParamName   string
	ParamType   string
	ValueRange  string
}

type UpdateCarsModelsParams struct {
	Id          int
	ParamRemark string
	ParamName   string
	ParamType   string
	ValueRange  string
}

type CarsListRequest struct {
	Offset        int
	Limit         int
	CarName       string
	DeviceID      string
	LicensePlate  string
	ScenicAreaIDs []int
	ModelID       int
	Status        int
	UseStatus     int
}

type FindCarMonitorList struct {
	CarName       string
	DeviceId      string
	LicensePlate  string
	ScenicAreaIDs []int
	ModelId       int
	State         int
	UseState      int
	DrivingState  int
	Offset        int
	Limit         int
}

type FindOperationUserList struct {
	Username      string
	Phone         string
	ScenicAreaIDs []int
	Offset        int
	Limit         int
}

type CreateOperationUser struct {
	Username      string
	Phone         string
	Password      string
	ScenicAreaIDs []int
}

type UpdateOperationUser struct {
	ID            int
	Username      string
	Phone         string
	ScenicAreaIDs []int
}

type UpdateOperationUserPassword struct {
	ID       int
	Password string
}

type FindSystemLogsRequest struct {
	User       string
	ClientIP   string
	ScenicArea string
	Remark     string
	StartTime  int32
	EndTime    int32
	Action     string
	Offset     int
	Limit      int
}

type FindPOIList struct {
	Name          string
	Type          int
	ScenicAreaIDs []int
	Longitude     float64
	Latitude      float64
	Offset        int
	Limit         int
}

type CreatePoiExtendYokee struct {
	PoiId            int
	YokeeStationId   int
	YokeeStationName string
	YokeeStopId      int
	YokeeStopName    string
}

type UpdatePoiExtendYokee struct {
	ExtendYokeeID    int
	YokeeStationId   int
	YokeeStationName string
	YokeeStopId      int
	YokeeStopName    string
}

type FindCarOperateLogList struct {
	CarID         int32
	ScenicAreaIDs []int
	User          string
	Ip            string
	StartTime     int32
	EndTime       int32
	Remark        string
	Offset        int
	Limit         int
}

type FindCarOperateLogs struct {
	CarID        int32
	ScenicAreaID int
	DeviceID     string
	User         string
	Ip           string
	StartTime    int32
	EndTime      int32
	Remark       string
}

type GetProfitReceiverList struct {
	ScenicAreaIDs []int
	Name          string
	Offset        int
	Limit         int
}

type GetPayTxBillList struct {
	TxID          string
	OrderNo       string
	ScenicAreaIDs []int
	AccountName   string
	TxType        int
	TxChannel     int
	StartTime     int
	EndTime       int
	Offset        int
	Limit         int
}

type GetBillingStrategyList struct {
	Name          string
	ScenicAreaIDs []int
	Offset        int
	Limit         int
}

type CreateScenicAreaMap struct {
	ScenicAreaID     int
	Name             string
	BaseMapFileID    int
	RoutingMapFileID int
	SimMapFileID     int
	FenceMapFileID   int
}

type UpdateScenicAreaMap struct {
	ScenicAreaID     int
	Name             string
	BaseMapFileID    int
	RoutingMapFileID int
	SimMapFileID     int
	FenceMapFileID   int
	CaruiMapFileID   int
	CaruiNeCoord     string
	CaruiSwCoord     string
}

type ListScenicAreaMap struct {
	Name          string
	ScenicAreaIDs []int
	StartTime     int
	EntTime       int
	Offset        int
	Limit         int
}

type GetUserList struct {
	ScenicAreaIDs []int
	UserOrigin    fieldtype.UserOrigin
	Keywords      string
	Offset        int
	Limit         int
}

type FindOrderList struct {
	OrderNo         string
	Nickname        string
	Phone           string
	CarLicensePlate string
	ScenicAreaIDs   []int
	OrderState      int
	DepositState    int
	Offset          int
	Limit           int
}

type FindSystemConfigs struct {
	GroupName string
}

type UpdateSystemConfigs struct {
	GroupName string
	Configs   map[string]string
}

type UpdateAppUserPassword struct {
	ScenicAreaIDs []int
	ID            int
	Password      string
}

type GetAppVersionListReq struct {
	Platform string
	AppName  string
	Offset   int
	Limit    int
}

type LastestAppVersionReq struct {
	Platform string
	AppName  string
}

type GetOrderRefundListReq struct {
	ScenicAreaIds []int
	Type          int
	State         int
	OrderNo       string
	Offset        int
	Limit         int
}

type GetRouteList struct {
	ScenicAreaId int
	Offset       int
	Limit        int
}
type CreateRoute struct {
	ScenicAreaId int
	Type         int
	Name         string
	PoiIds       []int
	Remark       string
}
type GetRoute struct {
}
type UpdateRoute struct {
	Id     int
	Name   string
	Remark string
}
type DeleteRoute struct {
}
type GetCouponList struct {
	ScenicAreaId int
	UserId       int
	Offset       int
	Limit        int
}
type CreateCoupon struct {
	ScenicAreaId   int
	Name           string
	UserId         int
	LimitAmount    int
	CouponAmount   int
	ValidStartTime time.Time
	ValidEndTime   time.Time
}
type GetOrderAppealList struct {
	ScenicAreaId int
	State        int
	Offset       int
	Limit        int
}
type ReviewOrderAppeal struct {
	ScenicAreaId  int
	AppealId      int
	ReviewResult  bool
	ReviewComment string
}

type GetCarFlightList struct {
	ScenicAreaId int
	CarId        int
	RouteId      int
	Offset       int
	Limit        int
}
