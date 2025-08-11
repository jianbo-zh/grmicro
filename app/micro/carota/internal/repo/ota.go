package repo

import (
	"context"
	"fmt"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/otabtree"
	"grmicro/pkg/data/database/ent/otadeploy"
	"grmicro/pkg/data/database/ent/otaversion"

	"entgo.io/ent/dialect/sql"
)

type IOTA interface {
	CreateOtaBtree(ctx context.Context, req *ent.OtaBtree) (*ent.OtaBtree, error)
	DeleteOtaBtree(ctx context.Context, id int) error
	GetOtaBtree(ctx context.Context, id int) (*ent.OtaBtree, error)
	GetOtaBtreeList(ctx context.Context, req *GetOtaBtreeList) (int, []*ent.OtaBtree, error)
	AddOtaVersion(ctx context.Context, req *ent.OtaVersion) (*ent.OtaVersion, error)
	GetOtaVersionList(ctx context.Context, req *GetOtaVersionList) (int, []*ent.OtaVersion, error)
	GetOtaVersion(ctx context.Context, id int) (*ent.OtaVersion, error)
	UpdateOtaVersionState(ctx context.Context, version *ent.OtaVersion) (*ent.OtaVersion, error)
	DeleteOtaVersion(ctx context.Context, id int) error
	GetOtaDeployList(ctx context.Context, req *GetOtaDeployList) (int, []*ent.OtaDeploy, error)
	GetCar(ctx context.Context, id int) (*ent.Car, error)
	AddOtaDeploy(ctx context.Context, req *ent.OtaDeploy) (*ent.OtaDeploy, error)
	GetOtaDeployByDeviceUuid(ctx context.Context, deviceId string, uuid int64) (*ent.OtaDeploy, error)
	GetOtaDeployByOtaVersion(ctx context.Context, otaVersionId int) ([]*ent.OtaDeploy, error)
	UpdateOtaDeployState(ctx context.Context, deploy *ent.OtaDeploy) (*ent.OtaDeploy, error)
	GetOtaDeployByCarOtaVersion(ctx context.Context, carId int, otaVersionId int) (*ent.OtaDeploy, error)
	UpdateOtaDeployProgress(ctx context.Context, deploy *ent.OtaDeploy) (*ent.OtaDeploy, error)
}

type GetOtaBtreeList struct {
	Name   string
	Offset int
	Limit  int
}

type GetOtaVersionList struct {
	ScenicAreaId int
	ModelId      int
	Name         string
	Version      string
	Offset       int
	Limit        int
}

type GetOtaDeployList struct {
	OtaVersionId int
	Offset       int
	Limit        int
}

type OTA struct {
	db *database.Database
}

func NewOTA(db *database.Database) IOTA {
	return &OTA{db: db}
}

// CreateOtaBtree
func (c *OTA) CreateOtaBtree(ctx context.Context, req *ent.OtaBtree) (*ent.OtaBtree, error) {
	return c.db.MainDB().OtaBtree.Create().
		SetFileID(req.FileID).
		SetName(req.Name).
		SetRemark(req.Remark).
		Save(ctx)
}

// GetOtaBtree
func (c *OTA) GetOtaBtree(ctx context.Context, id int) (*ent.OtaBtree, error) {
	return c.db.MainDB().OtaBtree.Get(ctx, id)
}

// DeleteOtaBtree
func (c *OTA) DeleteOtaBtree(ctx context.Context, id int) error {
	return c.db.MainDB().OtaBtree.DeleteOneID(id).Exec(ctx)
}

// GetOtaBtreeList
func (c *OTA) GetOtaBtreeList(ctx context.Context, req *GetOtaBtreeList) (int, []*ent.OtaBtree, error) {
	query := c.db.MainDB().OtaBtree.Query()
	if req.Name != "" {
		query = query.Where(otabtree.NameContains(req.Name))
	}

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	otaBtrees, err := query.Offset(req.Offset).Limit(req.Limit).Order(otabtree.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, otaBtrees, nil
}

// AddOtaVersion
func (c *OTA) AddOtaVersion(ctx context.Context, req *ent.OtaVersion) (*ent.OtaVersion, error) {
	return c.db.MainDB().OtaVersion.Create().
		SetNillableScenicAreaID(req.ScenicAreaID).
		SetNillableModelID(req.ModelID).
		SetName(req.Name).
		SetVersion(req.Version).
		SetContent(req.Content).
		SetState(req.State).
		Save(ctx)
}

// GetOtaVersionList
func (c *OTA) GetOtaVersionList(ctx context.Context, req *GetOtaVersionList) (int, []*ent.OtaVersion, error) {
	query := c.db.MainDB().OtaVersion.Query()
	if req.ScenicAreaId > 0 {
		query.Where(otaversion.ScenicAreaIDEQ(req.ScenicAreaId))
	}
	if req.ModelId > 0 {
		query.Where(otaversion.ModelIDEQ(req.ModelId))
	}
	if req.Name != "" {
		query.Where(otaversion.NameContains(req.Name))
	}
	if req.Version != "" {
		query.Where(otaversion.VersionContains(req.Version))
	}

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	otaVersions, err := query.Offset(req.Offset).Limit(req.Limit).Order(otaversion.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}
	return count, otaVersions, nil
}

func (c *OTA) GetOtaVersion(ctx context.Context, id int) (*ent.OtaVersion, error) {
	return c.db.MainDB().OtaVersion.Get(ctx, id)
}

func (c *OTA) UpdateOtaVersionState(ctx context.Context, version *ent.OtaVersion) (*ent.OtaVersion, error) {
	return c.db.MainDB().OtaVersion.UpdateOneID(version.ID).
		SetState(version.State).
		Save(ctx)
}

// DeleteOtaVersion
func (c *OTA) DeleteOtaVersion(ctx context.Context, id int) error {
	return c.db.MainDB().OtaVersion.DeleteOneID(id).Exec(ctx)
}

// GetOtaDeployList
func (c *OTA) GetOtaDeployList(ctx context.Context, req *GetOtaDeployList) (int, []*ent.OtaDeploy, error) {
	query := c.db.MainDB().OtaDeploy.Query().Where(otadeploy.OtaVersionIDEQ(req.OtaVersionId))

	count, err := query.Count(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.Count error: %w", err)
	}

	otaDeploys, err := query.Offset(req.Offset).Limit(req.Limit).Order(otadeploy.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("query.All error: %w", err)
	}

	return count, otaDeploys, nil
}

func (c *OTA) GetCar(ctx context.Context, id int) (*ent.Car, error) {
	return c.db.MainDB().Car.Get(ctx, id)
}

func (c *OTA) AddOtaDeploy(ctx context.Context, req *ent.OtaDeploy) (*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.Create().
		SetUUID(req.UUID).
		SetCarID(req.CarID).
		SetCarName(req.CarName).
		SetDeviceID(req.DeviceID).
		SetOtaVersionID(req.OtaVersionID).
		SetOtaVersionName(req.OtaVersionName).
		SetOtaVersionNumber(req.OtaVersionNumber).
		SetState(req.State).
		SetErrmsg(req.Errmsg).
		SetProgress(req.Progress).
		Save(ctx)
}

func (c *OTA) GetOtaDeployByDeviceUuid(ctx context.Context, deviceId string, uuid int64) (*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.Query().
		Where(otadeploy.UUIDEQ(uuid)).
		Where(otadeploy.DeviceIDEQ(deviceId)).
		First(ctx)
}

func (c *OTA) GetOtaDeployByOtaVersion(ctx context.Context, otaVersionId int) ([]*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.Query().
		Where(otadeploy.OtaVersionIDEQ(otaVersionId)).
		Order(otadeploy.ByID(sql.OrderDesc())).
		All(ctx)
}

func (c *OTA) UpdateOtaDeployState(ctx context.Context, deploy *ent.OtaDeploy) (*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.UpdateOneID(deploy.ID).
		SetState(deploy.State).
		SetErrmsg(deploy.Errmsg).
		Save(ctx)
}

func (c *OTA) GetOtaDeployByCarOtaVersion(ctx context.Context, carId int, otaVersionId int) (*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.Query().
		Where(otadeploy.CarIDEQ(carId)).
		Where(otadeploy.OtaVersionIDEQ(otaVersionId)).
		First(ctx)
}

func (c *OTA) UpdateOtaDeployProgress(ctx context.Context, deploy *ent.OtaDeploy) (*ent.OtaDeploy, error) {
	return c.db.MainDB().OtaDeploy.UpdateOneID(deploy.ID).
		SetState(deploy.State).
		SetErrmsg(deploy.Errmsg).
		SetProgress(deploy.Progress).
		Save(ctx)
}
