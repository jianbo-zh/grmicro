package repo

import (
	"context"
	"errors"
	"fmt"

	"grmicro/pkg/data/cache"
	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/car"
	"grmicro/pkg/data/database/ent/carconfig"
	"grmicro/pkg/data/database/ent/carconfigdownload"
	"grmicro/pkg/data/database/ent/carcumulative"
	"grmicro/pkg/data/database/ent/carlogupload"
	"grmicro/pkg/data/database/ent/file"
	"grmicro/pkg/data/database/ent/poi"
	"grmicro/pkg/data/database/ent/route"
	"grmicro/pkg/data/database/fieldstate"

	"time"

	"grmicro/pkg/data/influxdb"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// CarinfoRepo is a Carinfo repo.
type IParkdataRepo interface {
	GetSetCarData(ctx context.Context, deviceID string, key string, val []byte) ([]byte, error)
	GetCarData(ctx context.Context, deviceID string, key string) ([]byte, error)
	GetCarDatas(ctx context.Context, deviceID string) (map[string][]byte, error)
	ClearCarDatas(ctx context.Context, deviceID string) error

	ClearCarConnect(ctx context.Context) error
	SetCarConnected(ctx context.Context, deviceID string) error
	SetCarDisconnected(ctx context.Context, deviceID string) error
	CheckCarConnect(ctx context.Context, deviceID string) (bool, error)

	WriteTimeSeriesData(ctx context.Context, measurement string, ts time.Time, tags map[string]string, fields map[string]interface{}) error

	GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error)
	GetCarByActivateCode(ctx context.Context, activateCode string) (*ent.Car, error)
	UpdateCarActivated(ctx context.Context, id int) (*ent.Car, error)
	UpdateCarActivateTime(ctx context.Context, id int) (*ent.Car, error)
	UpdateCarBindingStatus(ctx context.Context, deviceID string) (int, error)
	UpdateCarVersion(ctx context.Context, deviceID string, autoVersion string, uiVersion string, mapVersion string) (int, error)
	UpdateCarMapVersion(ctx context.Context, deviceID string, version string) (int, error)
	UpdateCarMapVersionProcess(ctx context.Context, deviceID string, state string, process int, isFinish bool) (int, error)
	UpdateCarConfigProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) (int, error)
	GetCarConfigDownload(ctx context.Context, deviceID string, uuid int64) (*ent.CarConfigDownload, error)
	GetCarConfigs(ctx context.Context, configIDs []int) ([]*ent.CarConfig, error)
	// UpdateCarConfigStatus(ctx context.Context, deviceID string, configPath string, version string, remark string) (int, error)

	GetCarAliveTime(ctx context.Context, deviceID string) (time.Time, error)
	SetCarAliveTime(ctx context.Context, deviceID string, aliveTime time.Time) error

	UpdateCarDrivingState(ctx context.Context, id int, drivingState int) (*ent.Car, error)
	UpdateCarDrivingStateInvalid(ctx context.Context, id int) (*ent.Car, error)

	UpdateCarPowerRemaining(ctx context.Context, deviceID string, powerRemaining int) (int, error)
	AddNearbyPOI(ctx context.Context, deviceID string, pois []cache.PoiDis) error

	GetUser(ctx context.Context, id int) (*ent.User, error)
	GetCar(ctx context.Context, carID int) (*ent.Car, error)
	GetOrder(ctx context.Context, orderId int) (*ent.Order, error)
	GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error)
	GetOrderBillingByOrderID(ctx context.Context, orderID int) (*ent.OrderBilling, error)

	UpdateOrderBillingStart(ctx context.Context, id int) (*ent.OrderBilling, error)
	UpdateOrderBillingStop(ctx context.Context, id int, incrSec float64) (*ent.OrderBilling, error)
	IncrOrderBillingMeter(ctx context.Context, id int, distance float64) (*ent.OrderBilling, error)

	GetMapVersion(ctx context.Context, scenicAreaID int, version string) (*ent.MapVersion, error)
	GetMapVersionNewest(ctx context.Context, scenicAreaID int) (*ent.MapVersion, error)

	GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error)
	GetScenicAreaPois(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error)
	GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error)

	GetFile(ctx context.Context, id int) (*ent.File, error)
	GetFilesByIDs(ctx context.Context, fileIDs []int) ([]*ent.File, error)

	AddCarOperationLog(ctx context.Context, req *ent.CarsOperateLog) (*ent.CarsOperateLog, error)

	GetCarState(ctx context.Context, deviceID string) (*cache.CarState, error)
	SetCarState(ctx context.Context, deviceID string, carState *cache.CarState) error
	DelCarState(ctx context.Context, deviceID string) error

	IncrCarCumulativeMileage(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, mileage float32) error
	IncrCarCumulativeTime(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, sec float32) error
	IncrCarCumulativeTimes(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, times uint32) error
	IncrCarCumulativeAlarm(ctx context.Context, carID int, deviceID string, times uint32) error

	AddAlarmInfo(ctx context.Context, alarmInfo *ent.CarAlarm) (*ent.CarAlarm, error)
	UpdateCarLogUploadProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) (int, error)
	UpdateCarProxyId(ctx context.Context, deviceId string, carproxyId string) (int, error)

	GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error)
	GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error)

	GetYokeeCarDetail(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error)
	GetCarExtendYokee(ctx context.Context, extendYokeeId int) (*ent.CarExtendYokee, error)
}

type ParkDataRepo struct {
	db       *database.Database
	cache    *cache.Cache
	influxdb *influxdb.InfluxDB
	log      *log.Helper
}

func NewParkDataRepo(db *database.Database, cache *cache.Cache, influxdb *influxdb.InfluxDB, logger log.Logger) IParkdataRepo {
	return &ParkDataRepo{
		db:       db,
		cache:    cache,
		influxdb: influxdb,
		log:      log.NewHelper(logger),
	}
}

func (r *ParkDataRepo) GetCarState(ctx context.Context, deviceID string) (*cache.CarState, error) {
	return r.cache.GetCarState(ctx, deviceID)
}

func (r *ParkDataRepo) SetCarState(ctx context.Context, deviceID string, carState *cache.CarState) error {
	return r.cache.SetCarState(ctx, deviceID, carState)
}

func (r *ParkDataRepo) DelCarState(ctx context.Context, deviceID string) error {
	return r.cache.DelCarState(ctx, deviceID)
}

// SetCarData 设置车辆数据
func (r *ParkDataRepo) GetSetCarData(ctx context.Context, deviceID string, key string, val []byte) ([]byte, error) {
	return r.cache.GetSetCarData(ctx, deviceID, key, val)
}

// GetCarData 获取车辆数据
func (r *ParkDataRepo) GetCarData(ctx context.Context, deviceID string, key string) ([]byte, error) {
	return r.cache.GetCarData(ctx, deviceID, key)
}

// GetCarAllData 获取车辆所有数据
func (r *ParkDataRepo) GetCarDatas(ctx context.Context, deviceID string) (map[string][]byte, error) {
	return r.cache.GetCarDatas(ctx, deviceID)
}

// DelCarAllData 删除车辆数据
func (r *ParkDataRepo) ClearCarDatas(ctx context.Context, deviceID string) error {
	return r.cache.ClearCarDatas(ctx, deviceID)
}

// AddNearbyPOI 添加车辆附近POI点
func (r *ParkDataRepo) AddNearbyPOI(ctx context.Context, deviceID string, pois []cache.PoiDis) error {
	return r.cache.AddNearbyPOI(ctx, deviceID, pois)
}

func (r *ParkDataRepo) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.GetCar(ctx, id)
}

// GetUser 获取用户信息
func (r *ParkDataRepo) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return r.db.GetUser(ctx, id)
}

// GetOrder 获取订单信息
func (r *ParkDataRepo) GetOrder(ctx context.Context, id int) (*ent.Order, error) {
	return r.db.GetOrder(ctx, id)
}

// GetOrder 获取订单信息
func (r *ParkDataRepo) GetOrderByOrderNo(ctx context.Context, orderNo string) (*ent.Order, error) {
	return r.db.GetOrderByOrderNo(ctx, orderNo)
}

// GetOrderBillingByOrderID 获取订单账单
func (r *ParkDataRepo) GetOrderBillingByOrderID(ctx context.Context, orderID int) (*ent.OrderBilling, error) {
	return r.db.GetOrderBillingByOrderID(ctx, orderID)
}

// GetCarByDeviceID 通过设备ID查找车辆，没找到返回nil
func (r *ParkDataRepo) GetCarByDeviceID(ctx context.Context, deviceID string) (*ent.Car, error) {
	return r.db.MainDB().Car.Query().Where(car.DeviceIDEQ(deviceID)).First(ctx)
}

// GetCarByActivateCode 通过设备ID查找车辆，没找到返回nil
func (r *ParkDataRepo) GetCarByActivateCode(ctx context.Context, activateCode string) (*ent.Car, error) {
	return r.db.MainDB().Car.Query().Where(car.ActivateCodeEQ(activateCode)).First(ctx)
}

// UpdateCarActivated 更新车辆已激活
func (r *ParkDataRepo) UpdateCarActivated(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(id).
		Where(car.StateEQ(fieldstate.CarState_Inactivated)).
		SetState(fieldstate.CarState_OnOperating).
		SetRegisterTime(time.Now()).
		Save(ctx)
}

func (r *ParkDataRepo) UpdateCarActivateTime(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(id).
		Where(car.StateNEQ(fieldstate.CarState_Inactivated)).
		SetRegisterTime(time.Now()).
		Save(ctx)
}

// GetCarAliveTime 查看车辆在线时间
func (r *ParkDataRepo) GetCarAliveTime(ctx context.Context, deviceID string) (time.Time, error) {
	return r.cache.GetCarAliveTime(ctx, deviceID)
}

// SetCarAliveTime 设置车辆在线时间
func (r *ParkDataRepo) SetCarAliveTime(ctx context.Context, deviceID string, aliveTime time.Time) error {
	_, err := r.db.UpdateCarAliveTime(ctx, deviceID, aliveTime)
	if err != nil {
		return fmt.Errorf("db.UpdateCarAlive error: %w", err)
	}

	err = r.cache.SetCarAliveTime(ctx, deviceID, aliveTime)
	if err != nil {
		return fmt.Errorf("cache.SetCarAliveTime error: %w", err)
	}

	return nil
}

func (r *ParkDataRepo) ClearCarConnect(ctx context.Context) error {
	return r.cache.ClearCarConnect(ctx)
}

func (r *ParkDataRepo) SetCarConnected(ctx context.Context, deviceID string) error {
	return r.cache.SetCarConnected(ctx, deviceID)
}
func (r *ParkDataRepo) SetCarDisconnected(ctx context.Context, deviceID string) error {
	return r.cache.SetCarDisconnected(ctx, deviceID)
}

func (r *ParkDataRepo) CheckCarConnect(ctx context.Context, deviceID string) (bool, error) {
	isOnline, err := r.cache.CheckCarConnect(ctx, deviceID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, fmt.Errorf("cache.CheckCarConnect error: %w", err)
	}
	return isOnline, nil
}

// UpdateCarBindingStatus 更新车辆绑定状态
func (r *ParkDataRepo) UpdateCarBindingStatus(ctx context.Context, deviceID string) (int, error) {
	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
		SetState(1).
		Save(ctx)
}

func (r *ParkDataRepo) UpdateCarVersion(ctx context.Context, deviceID string, grAutoVersion string, grUIVersion string, mapVersion string) (int, error) {
	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
		SetGrAutoVersion(grAutoVersion).
		SetGrUIVersion(grUIVersion).
		SetMapVersion(mapVersion).
		Save(ctx)
}

// UpdateCarMapVersion 更新车辆版本
func (r *ParkDataRepo) UpdateCarMapVersion(ctx context.Context, deviceID string, version string) (int, error) {
	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
		SetMapVersion(version).
		Save(ctx)
}

// UpdateCarMapVersion 更新车辆下载版本进度
func (r *ParkDataRepo) UpdateCarMapVersionProcess(ctx context.Context, deviceID string, state string, process int, isFinish bool) (int, error) {
	if isFinish {
		thecar, err := r.db.MainDB().Car.Query().Where(car.DeviceIDEQ(deviceID)).First(ctx)
		if err != nil {
			return 0, fmt.Errorf("db.Query error: %w", err)
		}
		return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
			SetMapVersion(thecar.NextMapVersion).
			SetNextMapVersionState(state).
			SetNextMapVersionProcess(process).
			Save(ctx)
	}

	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
		SetNextMapVersionState(state).
		SetNextMapVersionProcess(process).
		Save(ctx)
}

// UpdateCarConfigProcess 更新车辆配置下载进度
func (r *ParkDataRepo) UpdateCarConfigProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) (int, error) {
	return r.db.MainDB().CarConfigDownload.Update().Where(carconfigdownload.DeviceIDEQ(deviceID)).
		Where(carconfigdownload.UUIDEQ(uuid)).
		SetDownloadState(state).
		SetDownloadProcess(process).
		Save(ctx)
}

// UpdateCarLogUploadProcess 更新车辆上报进度
func (r *ParkDataRepo) UpdateCarLogUploadProcess(ctx context.Context, deviceID string, uuid int64, state string, process int) (int, error) {
	return r.db.MainDB().CarLogUpload.Update().Where(carlogupload.DeviceIDEQ(deviceID)).
		Where(carlogupload.UUIDEQ(uuid)).
		SetUploadState(state).
		SetUploadProcess(process).
		Save(ctx)
}

func (r *ParkDataRepo) GetCarConfigDownload(ctx context.Context, deviceID string, uuid int64) (*ent.CarConfigDownload, error) {
	return r.db.MainDB().CarConfigDownload.Query().
		Where(carconfigdownload.DeviceIDEQ(deviceID)).
		Where(carconfigdownload.UUIDEQ(uuid)).
		First(ctx)
}

func (r *ParkDataRepo) GetCarConfigs(ctx context.Context, configIDs []int) ([]*ent.CarConfig, error) {
	return r.db.MainDB().CarConfig.Query().
		Where(carconfig.IDIn(configIDs...)).
		All(ctx)
}

// func (r *Parkdata) UpdateCarConfigStatus(ctx context.Context, deviceID string, configPath string, version string, remark string) (int, error) {
// 	affectRows, err := r.db.MainDB().CarConfigStatus.Update().
// 		Where(carconfigstatus.DeviceIDEQ(deviceID)).
// 		Where(carconfigstatus.NameEQ(configPath)).
// 		SetVersion(version).
// 		SetRemark(remark).
// 		Save(ctx)
// 	if err != nil {
// 		return 0, fmt.Errorf("db.Update error: %w", err)
// 	}

// 	if affectRows <= 0 {
// 		_, err = r.db.MainDB().CarConfigStatus.Create().
// 			SetDeviceID(deviceID).
// 			SetName(configPath).
// 			SetVersion(version).
// 			SetRemark(remark).
// 			Save(ctx)
// 		if err != nil {
// 			return 0, fmt.Errorf("db.Create error: %w", err)
// 		}

// 		return 1, nil
// 	}

// 	return affectRows, nil
// }

// UpdateCarDrivingState 更新车辆驾驶状态
func (r *ParkDataRepo) UpdateCarDrivingState(ctx context.Context, id int, drivingState int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(id).
		SetDrivingState(drivingState).
		SetDrivingStateTime(time.Now()).
		SetIsDrivingStateValid(1).
		Save(ctx)
}

// UpdateCarDrivingStateInvalid 更新车辆驾驶状态时间为0（离线）
func (r *ParkDataRepo) UpdateCarDrivingStateInvalid(ctx context.Context, id int) (*ent.Car, error) {
	return r.db.MainDB().Car.UpdateOneID(id).
		SetIsDrivingStateValid(0).
		Save(ctx)
}

// UpdateCarDrivingState 更新车辆驾驶状态
func (r *ParkDataRepo) UpdateCarPowerRemaining(ctx context.Context, deviceID string, powerRemaining int) (int, error) {
	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceID)).
		SetPowerRemaining(powerRemaining).
		Save(ctx)
}

// UpdateOrderBillingStart 车辆计费开始
func (r *ParkDataRepo) UpdateOrderBillingStart(ctx context.Context, id int) (*ent.OrderBilling, error) {
	return r.db.UpdateOrderBillingStart(ctx, id)
}

// UpdateOrderBillingStop 暂停计费
func (r *ParkDataRepo) UpdateOrderBillingStop(ctx context.Context, id int, incrSec float64) (*ent.OrderBilling, error) {
	return r.db.UpdateOrderBillingStop(ctx, id, incrSec)
}

func (r *ParkDataRepo) IncrOrderBillingMeter(ctx context.Context, id int, distance float64) (*ent.OrderBilling, error) {
	return r.db.IncrOrderBillingMeter(ctx, id, distance)
}

// WriteTimeSeriesData 记录指标数据
func (r *ParkDataRepo) WriteTimeSeriesData(ctx context.Context, measurement string, ts time.Time, tags map[string]string, fields map[string]interface{}) error {
	r.influxdb.WritePoint(write.NewPoint(measurement, tags, fields, ts))
	return nil
}

func (r *ParkDataRepo) GetMapVersion(ctx context.Context, scenicAreaID int, version string) (*ent.MapVersion, error) {
	return r.db.GetMapVersion(ctx, scenicAreaID, version)
}

func (r *ParkDataRepo) GetMapVersionNewest(ctx context.Context, scenicAreaID int) (*ent.MapVersion, error) {
	return r.db.GetMapVersionNewest(ctx, scenicAreaID)
}

func (r *ParkDataRepo) GetScenicArea(ctx context.Context, scenicAreaID int) (*ent.ScenicArea, error) {
	return r.db.GetScenicArea(ctx, scenicAreaID)
}

func (r *ParkDataRepo) GetScenicAreaPois(ctx context.Context, scenicAreaID int) ([]*ent.Poi, error) {
	return r.db.GetScenicAreaPois(ctx, scenicAreaID, nil)
}

func (r *ParkDataRepo) GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error) {
	return r.db.GetScenicAreaMap(ctx, scenicAreaID)
}

func (r *ParkDataRepo) GetFile(ctx context.Context, id int) (*ent.File, error) {
	return r.db.MainDB().File.Get(ctx, id)
}

func (r *ParkDataRepo) GetFilesByIDs(ctx context.Context, fileIDs []int) ([]*ent.File, error) {
	return r.db.MainDB().File.Query().Where(file.IDIn(fileIDs...)).All(ctx)
}

func (r *ParkDataRepo) AddCarOperationLog(ctx context.Context, req *ent.CarsOperateLog) (*ent.CarsOperateLog, error) {

	return r.db.MainDB().CarsOperateLog.Create().
		SetScenicAreaID(req.ScenicAreaID).
		SetOrigin(req.Origin).
		SetOriginIP(req.OriginIP).
		SetOriginUID(req.OriginUID).
		SetCarID(req.CarID).
		SetDeviceID(req.DeviceID).
		SetOperateAction(req.OperateAction).
		SetOperateResult(req.OperateResult).
		SetOperateState(req.OperateState).
		SetNillableCarLatitude(req.CarLatitude).
		SetNillableCarLongitude(req.CarLongitude).
		SetNillableCarMileage(req.CarMileage).
		SetNillableCarPower(req.CarPower).
		SetNillableCarSpeed(req.CarSpeed).
		SetNillableCarStatus(req.CarStatus).
		Save(ctx)
}

func (r *ParkDataRepo) IncrCarCumulativeTime(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, sec float32) error {
	return r.db.IncrCarCumulativeTime(ctx, carID, deviceID, drivingState, sec)
}

func (r *ParkDataRepo) IncrCarCumulativeTimes(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, times uint32) error {
	update := r.db.MainDB().CarCumulative.Update().Where(carcumulative.DeviceIDEQ(deviceID))

	switch drivingState {
	case fieldstate.DrivingState_Operation_Lock:
		if rows, err := update.AddOperationLockTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation lock times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationLockTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation lock times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Operation_Manual:
		if rows, err := update.AddOperationManualTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation manual times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationManualTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation manual times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Operation_Auto:
		if rows, err := update.AddOperationAutoTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation auto times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationAutoTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation auto times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Operation_Fault:
		if rows, err := update.AddOperationFaultTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation fault times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationFaultTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation fault times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Lock:
		if rows, err := update.AddMaintainLockTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain lock times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainLockTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain lock times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Manual:
		if rows, err := update.AddMaintainManualTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain manual times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainManualTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain manual times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Auto:
		if rows, err := update.AddMaintainAutoTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain auto times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainAutoTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain auto times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Remote:
		if rows, err := update.AddMaintainRemoteTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain remote times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainRemoteTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain remote times error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Fault:
		if rows, err := update.AddMaintainFaultTimes(int32(times)).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain fault times error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainFaultTimes(times).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain fault times error: %w", err)
			}
		}
	}

	return nil
}

func (r *ParkDataRepo) IncrCarCumulativeAlarm(ctx context.Context, carID int, deviceID string, alarmTimes uint32) error {
	rows, err := r.db.MainDB().CarCumulative.Update().Where(carcumulative.DeviceIDEQ(deviceID)).AddAlarmTimes(int32(alarmTimes)).Save(ctx)
	if err != nil {
		return fmt.Errorf("db.Update carcumulative alarm times error: %w", err)
	}

	if rows == 0 {
		if _, err = r.db.MainDB().CarCumulative.Create().
			SetCarID(carID).
			SetDeviceID(deviceID).
			SetAlarmTimes(alarmTimes).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Create carcumulative alarm times error: %w", err)
		}
	}
	return nil
}

func (r *ParkDataRepo) IncrCarCumulativeMileage(ctx context.Context, carID int, deviceID string, drivingState fieldstate.DrivingState, mileage float32) error {
	update := r.db.MainDB().CarCumulative.Update().Where(carcumulative.CarIDEQ(carID))

	switch drivingState {
	case fieldstate.DrivingState_Operation_Manual:
		if rows, err := update.AddOperationManualMileage(mileage).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation manual mileage error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationManualMileage(mileage).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation manual mileage error: %w", err)
			}
		}
	case fieldstate.DrivingState_Operation_Auto:
		if rows, err := update.AddOperationAutoMileage(mileage).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative operation auto mileage error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetOperationAutoMileage(mileage).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative operation auto mileage error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Manual:
		if rows, err := update.AddMaintainManualMileage(mileage).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain manual mileage error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainManualMileage(mileage).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain manual mileage error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Auto:
		if rows, err := update.AddMaintainAutoMileage(mileage).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain auto mileage error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainAutoMileage(mileage).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain auto mileage error: %w", err)
			}
		}
	case fieldstate.DrivingState_Maintain_Remote:
		if rows, err := update.AddMaintainRemoteMileage(mileage).
			Save(ctx); err != nil {
			return fmt.Errorf("db.Update carcumulative maintain remote mileage error: %w", err)

		} else if rows == 0 {
			if _, err = r.db.MainDB().CarCumulative.Create().
				SetCarID(carID).
				SetDeviceID(deviceID).
				SetMaintainRemoteMileage(mileage).
				Save(ctx); err != nil {
				return fmt.Errorf("db.Create carcumulative maintain remote mileage error: %w", err)
			}
		}
	}

	return nil
}

func (r *ParkDataRepo) AddAlarmInfo(ctx context.Context, alarmInfo *ent.CarAlarm) (*ent.CarAlarm, error) {
	return r.db.MainDB().CarAlarm.Create().
		SetDeviceID(alarmInfo.DeviceID).
		SetAlarmID(alarmInfo.AlarmID).
		SetModuleName(alarmInfo.ModuleName).
		SetType(alarmInfo.Type).
		SetLevel(alarmInfo.Level).
		SetCanIgnore(alarmInfo.CanIgnore).
		SetEffectState(alarmInfo.EffectState).
		SetDesc(alarmInfo.Desc).
		SetUUID(alarmInfo.UUID).
		SetAssociatedIds(alarmInfo.AssociatedIds).
		Save(ctx)
}

func (r *ParkDataRepo) UpdateCarProxyId(ctx context.Context, deviceId string, carproxyId string) (int, error) {
	return r.db.MainDB().Car.Update().Where(car.DeviceIDEQ(deviceId)).
		SetCarproxyID(carproxyId).
		Save(ctx)
}

func (r *ParkDataRepo) GetScenicAreaRoutes(ctx context.Context, scenicAreaID int) ([]*ent.Route, error) {
	return r.db.MainDB().Route.Query().
		Where(route.ScenicAreaIDEQ(scenicAreaID)).
		Order(route.ByID(sql.OrderDesc())).
		All(ctx)
}
func (r *ParkDataRepo) GetPoisByIds(ctx context.Context, ids []int) ([]*ent.Poi, error) {
	return r.db.MainDB().Poi.Query().
		Where(poi.IDIn(ids...)).
		All(ctx)
}

func (r *ParkDataRepo) GetRouteById(ctx context.Context, routeId int64) (*ent.Route, error) {
	return r.db.MainDB().Route.Get(ctx, int(routeId))
}

func (r *ParkDataRepo) GetYokeeCarDetail(ctx context.Context, deviceId string) (*cache.YokeeCarDetail, error) {
	return r.cache.GetYokeeCarDetail(ctx, deviceId)
}

func (r *ParkDataRepo) GetCarExtendYokee(ctx context.Context, extendYokeeId int) (*ent.CarExtendYokee, error) {
	return r.db.MainDB().CarExtendYokee.Get(ctx, extendYokeeId)
}
