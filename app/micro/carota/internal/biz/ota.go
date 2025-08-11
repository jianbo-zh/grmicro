package biz

import (
	"context"
	"encoding/base64"
	"fmt"
	"grmicro/app/micro/carota/internal/repo"
	"os"
	"strings"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/schema/types"

	"google.golang.org/protobuf/encoding/prototext"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/grpcc/metadatac"
	"grmicro/pkg/libs/snow"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/signature"

	"github.com/go-kratos/kratos/v2/log"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

type OTA struct {
	app    *configV1.App
	infra  *configV1.Infra
	otaTls *configV1.Tls

	repo  repo.IOTA
	grpcc grpcc.IClient

	log *log.Helper
}

func NewOTA(infra *configV1.Infra, app *configV1.App, repo repo.IOTA, grpcc grpcc.IClient, logger log.Logger) *OTA {
	if infra == nil || infra.Cert == nil || infra.Cert.Ota == nil {
		panic("config infra.cert.ota not found")
	}
	return &OTA{
		app:    app,
		otaTls: infra.Cert.Ota,
		repo:   repo,
		grpcc:  grpcc,
		log:    log.NewHelper(logger),
	}
}

// AddOtaBtree adds a new OTA btree entry.
func (c *OTA) AddOtaBtree(ctx context.Context, fileId int, name string, remark string) (*ent.OtaBtree, error) {
	// 检查文件是否存在
	if _, err := c.grpcc.FileStorageGrpc().GetFile(ctx, &filestorageV1.GetFileRequest{FileId: int32(fileId)}); err != nil {
		return nil, fmt.Errorf("grpc.GetFile error: %w", err)
	}

	obt, err := c.repo.CreateOtaBtree(ctx, &ent.OtaBtree{
		FileID: fileId,
		Name:   name,
		Remark: remark,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateOtaBtree error: %w", err)
	}
	return obt, nil
}

// DeleteOtaBtree deletes an OTA btree entry by its ID.
func (c *OTA) DeleteOtaBtree(ctx context.Context, id int) error {
	err := c.repo.DeleteOtaBtree(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.DeleteOtaBtree error: %w", err)
	}
	return nil
}

func (c *OTA) GetOtaBtreeList(ctx context.Context, req *repo.GetOtaBtreeList) (int, []*ent.OtaBtree, error) {
	return c.repo.GetOtaBtreeList(ctx, req)
}

type AddOtaVersion struct {
	Name            string
	Version         string
	OtaBtreeId      int32
	ScenicAreaId    int32
	CarModelId      int32
	ParkManifest    string
	OtaSourceFileId int32
}

// AddOtaVersion
func (c *OTA) AddOtaVersion(ctx context.Context, req *AddOtaVersion) (*ent.OtaVersion, error) {
	var otaSource zzzV1.OTASource

	if req.OtaSourceFileId > 0 {
		reply, err := c.grpcc.FileStorageGrpc().GetFileData(ctx, &filestorageV1.GetFileDataRequest{
			FileId: req.OtaSourceFileId,
		})
		if err != nil {
			return nil, fmt.Errorf("grpcc.GetFileData error: %w", err)
		}

		err = util.PrototextUnmarshal(reply.Data, &otaSource)
		if err != nil {
			return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
		}
	}

	// ParkManifest
	if req.ParkManifest != "" {
		parkManifest, err := c.parseOssUrl(zzzV1.SourceType_PARK_MANIFEST, req.Version, req.ParkManifest)
		if err != nil {
			return nil, fmt.Errorf("parseOssUrl error: %w", err)
		}
		otaSource.OssFile = append(otaSource.OssFile, parkManifest)
	}

	if len(otaSource.OssFile) == 0 && len(otaSource.DockerImage) == 0 {
		return nil, fmt.Errorf("otaSource.OssFile and otaSource.DockerImage cannot be both empty")
	}

	otaContentBs, err := prototext.Marshal(&otaSource)
	if err != nil {
		return nil, fmt.Errorf("prototext.Marshal error: %w", err)
	}

	pkBs, err := os.ReadFile(c.otaTls.SvrKey)
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile(%s) error: %w", c.otaTls.SvrKey, err)
	}
	rsaPk, err := signature.ParsePKCS8PrivateKey(pkBs)
	if err != nil {
		return nil, fmt.Errorf("signature.ParsePKCS8PrivateKey error: %w", err)
	}

	otaBtree, err := c.repo.GetOtaBtree(ctx, int(req.OtaBtreeId))
	if err != nil {
		return nil, fmt.Errorf("repo.GetOtaBtree error: %w", err)
	}
	reply, err := c.grpcc.FileStorageGrpc().GetFileData(ctx, &filestorageV1.GetFileDataRequest{
		FileId: int32(otaBtree.FileID),
	})
	if err != nil {
		return nil, fmt.Errorf("grpcc.GetFile error: %w", err)
	}

	btContentBs := reply.Data
	btContentSignature, err := signature.SignContent(rsaPk, string(btContentBs))
	if err != nil {
		return nil, fmt.Errorf("signature.SignContent error: %w", err)
	}

	otaContentSignature, err := signature.SignContent(rsaPk, string(otaContentBs))
	if err != nil {
		return nil, fmt.Errorf("signature.SignContent error: %w", err)
	}

	reqSource := int(zzzV1.OtaContent_DEV_SERVER)
	if strings.ToLower(c.app.Env) == "prod" || strings.ToLower(c.app.Env) == "production" {
		reqSource = int(zzzV1.OtaContent_PRO_SERVER)
	}

	otaversion := &ent.OtaVersion{
		Name:    req.Name,
		Version: req.Version,
		Content: types.OtaContent{
			ReqSource:           reqSource,
			BtContent:           base64.StdEncoding.EncodeToString(btContentBs),
			BtContentSignature:  base64.StdEncoding.EncodeToString(btContentSignature),
			OtaContent:          base64.StdEncoding.EncodeToString(otaContentBs),
			OtaContentSignature: base64.StdEncoding.EncodeToString(otaContentSignature),
		},
		State: int(fieldstate.OtaVersionState_Pending),
	}

	if req.ScenicAreaId > 0 {
		otaversion.ScenicAreaID = util.ToPtr(int(req.ScenicAreaId))
	}
	if req.CarModelId > 0 {
		otaversion.ModelID = util.ToPtr(int(req.CarModelId))
	}

	otaVersion, err := c.repo.AddOtaVersion(ctx, otaversion)
	if err != nil {
		return nil, fmt.Errorf("repo.AddOtaVersion error: %w", err)
	}

	return otaVersion, nil
}

// GetOtaVersionList
func (c *OTA) GetOtaVersionList(ctx context.Context, req *repo.GetOtaVersionList) (int, []*ent.OtaVersion, error) {
	total, list, err := c.repo.GetOtaVersionList(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetOtaVersionList error: %w", err)
	}
	for i, otaVersion := range list {
		if otaVersion.State == int(fieldstate.OtaVersionState_InProgress) {
			ov, err := c.SyncOtaVersionState(ctx, otaVersion)
			if err != nil {
				return 0, nil, fmt.Errorf("SyncOtaVersionState error: %w", err)
			}
			if ov.State != otaVersion.State {
				// 如果状态发生变化，则更新列表中的状态
				list[i].State = ov.State
			}
		}
	}

	return total, list, nil
}

func (c *OTA) DeleteOtaVersion(ctx context.Context, id int) error {
	return c.repo.DeleteOtaVersion(ctx, id)
}

func (c *OTA) GetOtaDeployList(ctx context.Context, req *repo.GetOtaDeployList) (int, []*ent.OtaDeploy, error) {
	return c.repo.GetOtaDeployList(ctx, req)
}

func (c *OTA) GetCarOtaDeploy(ctx context.Context, carId int, otaVersionId int) (*ent.OtaDeploy, error) {
	deploy, err := c.repo.GetOtaDeployByCarOtaVersion(ctx, carId, otaVersionId)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOtaDeployByCarOtaVersion error: %w", err)
	}
	return deploy, nil
}

func (c *OTA) SyncOtaVersionState(ctx context.Context, otaVersion *ent.OtaVersion) (*ent.OtaVersion, error) {
	if otaVersion == nil {
		return nil, fmt.Errorf("otaVersion cannot be nil")

	} else if util.InSlice(otaVersion.State, []int{
		int(fieldstate.OtaVersionState_Success),
		int(fieldstate.OtaVersionState_Failure),
		int(fieldstate.OtaVersionState_PartialFailure),
	}) {
		return otaVersion, nil // 如果不是进行中状态，则不需要检查状态
	}

	// 获取所有部署记录
	deploys, err := c.repo.GetOtaDeployByOtaVersion(ctx, otaVersion.ID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetOtaDeployByOtaVersion error: %w", err)
	}

	var pendingCount, inPregressCount, successCount, failureCount int
	for _, deploy := range deploys {
		switch fieldstate.OtaDeployState(deploy.State) {
		case fieldstate.OtaDeployState_Pending:
			pendingCount++
		case fieldstate.OtaDeployState_InProgress:
			inPregressCount++
		case fieldstate.OtaDeployState_Success:
			successCount++
		case fieldstate.OtaDeployState_Failure, fieldstate.OtaDeployState_PartialFailure:
			failureCount++
		}
	}

	var newState int

	if pendingCount == len(deploys) {
		newState = int(fieldstate.OtaVersionState_Pending)

	} else if pendingCount > 0 || inPregressCount > 0 {
		newState = int(fieldstate.OtaVersionState_InProgress)

	} else if successCount == len(deploys) {
		newState = int(fieldstate.OtaVersionState_Success)

	} else if failureCount == len(deploys) {
		newState = int(fieldstate.OtaVersionState_Failure)

	} else {
		newState = int(fieldstate.OtaVersionState_PartialFailure)
	}

	if otaVersion.State == newState {
		return otaVersion, nil // 如果状态没有变化，则不需要更新
	}

	otaVersion.State = newState
	otaVersion, err = c.repo.UpdateOtaVersionState(ctx, otaVersion)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateOtaVersionState error: %w", err)
	}

	return otaVersion, nil
}

func (c *OTA) DeployOtaVersion(ctx context.Context, otaVersionId int, carIds []int) error {
	operator := metadatac.ExtractOperator(ctx)
	if operator == nil {
		return fmt.Errorf("operator not found in context")
	}

	if len(carIds) == 0 {
		return fmt.Errorf("carIds cannot be empty")
	}
	otaVersion, err := c.repo.GetOtaVersion(ctx, otaVersionId)
	if err != nil {
		return fmt.Errorf("repo.GetOtaVersionById error: %w", err)
	}

	carsMap := make(map[int]*ent.Car)
	for _, carId := range carIds {
		car, err := c.repo.GetCar(ctx, carId)
		if err != nil {
			return fmt.Errorf("repo.GetCar error: %w", err)
		}
		if otaVersion.ScenicAreaID != nil && car.ScenicAreaID != *otaVersion.ScenicAreaID {
			return fmt.Errorf("car %d does not belong to the scenic area %d", carId, *otaVersion.ScenicAreaID)
		}
		if otaVersion.ModelID != nil && car.ModelID != *otaVersion.ModelID {
			return fmt.Errorf("car %d does not belong to the model %d", carId, *otaVersion.ModelID)
		}
		carsMap[car.ID] = car
	}

	var deploys []*ent.OtaDeploy

	// 延迟OTA部署
	defer func() {
		if len(deploys) > 0 {
			ctxg := metadatac.WithOperator(context.Background(), operator)
			go c.asyncDeployOtaVersion(ctxg, deploys)
		}
	}()

	for carId, car := range carsMap {
		deploy, err := c.repo.GetOtaDeployByCarOtaVersion(ctx, carId, otaVersion.ID)
		if err != nil {
			if !ent.IsNotFound(err) {
				return fmt.Errorf("repo.GetOtaDeployByCarOtaVersion error: %w", err)
			}
			deploy, err := c.repo.AddOtaDeploy(ctx, &ent.OtaDeploy{
				UUID:             snow.SnowId(),
				CarID:            car.ID,
				CarName:          car.CarName,
				DeviceID:         car.DeviceID,
				OtaVersionID:     otaVersion.ID,
				OtaVersionName:   otaVersion.Name,
				OtaVersionNumber: otaVersion.Version,
				State:            int(fieldstate.OtaDeployState_Pending),
			})
			if err != nil {
				return fmt.Errorf("repo.AddOtaDeploy error for car %d: %w", carId, err)
			}
			deploys = append(deploys, deploy)
			continue
		}
		// } else if deploy.State == int(fieldstate.OtaDeployState_Failure) || deploy.State == int(fieldstate.OtaDeployState_Success) {

		deploys = append(deploys, deploy)
	}

	if len(deploys) == 0 {
		return fmt.Errorf("no car to deploy ota")
	}

	// 更新版本状态
	otaVersion.State = int(fieldstate.OtaVersionState_InProgress)
	_, err = c.repo.UpdateOtaVersionState(ctx, otaVersion)
	if err != nil {
		return fmt.Errorf("repo.UpdateOtaVersionState error: %w", err)
	}

	return nil
}

func (c *OTA) UpdateOtaDeployProgress(ctx context.Context, deviceId string, otaProgress *zzzV1.OTAProgress) error {
	if otaProgress == nil || len(otaProgress.Progress) == 0 {
		return fmt.Errorf("otaProgress cannot be nil or empty")
	}

	// 获取设备对应的部署记录
	otaDeploy, err := c.repo.GetOtaDeployByDeviceUuid(ctx, deviceId, otaProgress.Uuid)
	if err != nil {
		return fmt.Errorf("repo.GetOtaDeployByDeviceUuid error: %w", err)
	}

	var upgrading, failed, successed int
	var pkgprogress []*types.PkgProgress
	for _, pkgProgress := range otaProgress.Progress {
		switch pkgProgress.OtaStage {
		case zzzV1.OTAProgress_PkgProgress_CHECK_SUCCESS:
			successed++
		case zzzV1.OTAProgress_PkgProgress_ROLLBACK_SUCCESS, zzzV1.OTAProgress_PkgProgress_ROLLBACK_FAILED,
			zzzV1.OTAProgress_PkgProgress_DOWNLOAD_FAILED, zzzV1.OTAProgress_PkgProgress_UPGRADE_FAILED:
			failed++
		default:
			upgrading++
		}
		pkgprogress = append(pkgprogress, &types.PkgProgress{
			Name:     pkgProgress.PkgName,
			Stage:    pkgProgress.Stage,
			Progress: pkgProgress.Progress,
			Result:   int(pkgProgress.OtaStage),
		})
	}

	oldState := otaDeploy.State

	if successed > 0 && failed == 0 && upgrading == 0 {
		otaDeploy.State = int(fieldstate.OtaDeployState_Success)
		otaDeploy.Errmsg = ""

	} else if successed == 0 && failed > 0 && upgrading == 0 {
		otaDeploy.State = int(fieldstate.OtaDeployState_Failure)
		otaDeploy.Errmsg = fmt.Sprintf("ota failed, successed: %d, failed: %d, upgrading: %d", successed, failed, upgrading)

	} else if successed > 0 && failed > 0 && upgrading == 0 {
		otaDeploy.State = int(fieldstate.OtaDeployState_PartialFailure)
		otaDeploy.Errmsg = fmt.Sprintf("ota partial failure, successed: %d, failed: %d, upgrading: %d", successed, failed, upgrading)
	}

	otaDeploy.Progress = types.OtaProgress{
		Progress:  pkgprogress,
		Completed: otaProgress.Completed,
	}

	_, err = c.repo.UpdateOtaDeployProgress(ctx, otaDeploy)
	if err != nil {
		return fmt.Errorf("repo.UpdateOtaDeployProgress error: %w", err)
	}

	if otaDeploy.State != oldState {
		otaVersion, err := c.repo.GetOtaVersion(ctx, otaDeploy.OtaVersionID)
		if err != nil {
			return fmt.Errorf("repo.GetOtaVersion error: %w", err)
		}
		_, err = c.SyncOtaVersionState(ctx, otaVersion)
		if err != nil {
			return fmt.Errorf("SyncOtaVersionState error: %w", err)
		}
	}

	return nil
}

func (c *OTA) asyncDeployOtaVersion(ctx context.Context, deploys []*ent.OtaDeploy) {
	otaVersionMap := make(map[int]*ent.OtaVersion)
	for _, deploy := range deploys {
		c.log.Infof("Starting OTA deployment for car %d (UUID: %d)", deploy.CarID, deploy.UUID)

		if _, ok := otaVersionMap[deploy.OtaVersionID]; !ok {
			otaVersion, err := c.repo.GetOtaVersion(ctx, deploy.OtaVersionID)
			if err != nil {
				c.log.Errorf("repo.GetOtaVersion error: %v", err)
				deploy.State = int(fieldstate.OtaDeployState_Failure)
				deploy.Errmsg = fmt.Sprintf("repo.GetOtaVersion error: %v", err)
				_, err = c.repo.UpdateOtaDeployState(ctx, deploy)
				if err != nil {
					c.log.Errorf("repo.UpdateOtaDeployState error: %v", err)
				}
				continue
			}
			otaVersionMap[deploy.OtaVersionID] = otaVersion
		}

		otaContent := otaVersionMap[deploy.OtaVersionID].Content

		reply, err := c.grpcc.CarControlGrpc().AdminDeployOtaVersion(ctx, &zzzV1.AdminDeployOtaVersionRequest{
			DeviceId: deploy.DeviceID,
			Data: &zzzV1.AdminDeployOtaVersionRequest_Data{
				Uuid: deploy.UUID,
				OtaContent: &zzzV1.OtaContent{
					ReqSource:           zzzV1.OtaContent_RequestSource(otaContent.ReqSource),
					BtContent:           otaContent.BtContent,
					BtContentSignature:  otaContent.BtContentSignature,
					OtaContent:          otaContent.OtaContent,
					OtaContentSignature: otaContent.OtaContentSignature,
				},
			},
		})
		if err != nil {
			c.log.Errorf("grpc.AdminDeployOtaVersion error: %v", err)
			deploy.State = int(fieldstate.OtaDeployState_Failure)
			deploy.Errmsg = fmt.Sprintf("grpc.AdminDeployOtaVersion error: %s", err)
			_, err = c.repo.UpdateOtaDeployState(ctx, deploy)
			if err != nil {
				c.log.Errorf("repo.UpdateOtaDeployState error: %v", err)
			}
			continue
		}

		if reply.OtaStatus != zzzV1.OTAStatus_STARTED {
			deploy.State = int(fieldstate.OtaDeployState_Failure)
			errmsg, exists := zzzV1.OTAStatus_name[int32(reply.OtaStatus)]
			if !exists {
				deploy.Errmsg = "ota failed, status: unknown"
			} else {
				deploy.Errmsg = fmt.Sprintf("ota failed, status: %s", errmsg)
			}

		} else {
			deploy.State = int(fieldstate.OtaDeployState_InProgress)
			deploy.Errmsg = ""
		}

		_, err = c.repo.UpdateOtaDeployState(ctx, deploy)
		if err != nil {
			c.log.Errorf("repo.UpdateOtaDeployState error: %v", err)
		}
	}
}

// parseOssUrl parses an OSS URL and returns an OssFile object.
// 格式：oss://joyorover-user.oss-cn-guangzhou.aliyuncs.com/ota/apollo_conf/std-mxr_g401-v3.0.0.alpha.3.tar.gz#sha1=1234567890abcdef1234567890abcdef12345678
func (c *OTA) parseOssUrl(sourceType zzzV1.SourceType, version string, ossUrl string) (*zzzV1.OssFile, error) {
	ossUrlSha1Parts := strings.SplitN(ossUrl, "#", 2)
	if len(ossUrlSha1Parts) != 2 {
		return nil, fmt.Errorf("invalid oss url format: %s", ossUrl)
	}

	// sha1=1234567890abcdef1234567890abcdef12345678
	fileSha1 := ossUrlSha1Parts[1]

	// ["joyorover-user.oss-cn-guangzhou.aliyuncs.com", "ota/apollo_conf/std-mxr_g401-v3.0.0.alpha.3.tar.gz"]
	ossUrlParts := strings.SplitN(strings.TrimPrefix(ossUrlSha1Parts[0], "oss://"), "/", 2)
	if len(ossUrlParts) != 2 {
		return nil, fmt.Errorf("invalid oss url format: %s", ossUrl)
	}
	// ota/apollo_conf/std-mxr_g401-v3.0.0.alpha.3.tar.gz
	object := ossUrlParts[1]
	// joyorover-user.oss-cn-guangzhou.aliyuncs.com
	bucketAndRegion := strings.SplitN(ossUrlParts[0], ".", 2)
	if len(bucketAndRegion) != 2 {
		return nil, fmt.Errorf("invalid oss url format: %s", ossUrl)
	}

	// joyorover-user
	bucket := bucketAndRegion[0]
	// oss-cn-guangzhou.aliyuncs.com
	endpoint := bucketAndRegion[1]
	// ["oss-cn-guangzhou", "aliyuncs.com"]
	endpointParts := strings.SplitN(endpoint, ".", 2)
	if len(endpointParts) != 2 {
		return nil, fmt.Errorf("invalid oss url format: %s", ossUrl)
	}
	// cn-guangzhou
	region := strings.TrimPrefix(endpointParts[0], "oss-")

	return &zzzV1.OssFile{
		SourceType: sourceType,
		Version:    version,
		Region:     region,
		Endpoint:   endpoint,
		BucketName: bucket,
		ObjectName: object,
		Sha1:       fileSha1,
	}, nil
}

// parseDockerImageUrl parses a Docker image URL and returns a DockerImage object.
// 格式：crpi-u8ny3gbmioa38slc.cn-chengdu.personal.cr.aliyuncs.com/grandrace/arm:std-mxr_g401-v3.0.0.alpha.3#sha256=1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef
func (c *OTA) parseDockerImageUrl(sourceType zzzV1.SourceType, version string, imageUrl string) (*zzzV1.DockerImage, error) {
	imageSha256Parts := strings.SplitN(imageUrl, "#", 2)
	if len(imageSha256Parts) != 2 {
		return nil, fmt.Errorf("invalid docker image url format: %s", imageUrl)
	}

	// sha256=1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef
	imageSha256 := imageSha256Parts[1]

	// ["crpi-u8ny3gbmioa38slc.cn-chengdu.personal.cr.aliyuncs.com", "grandrace/arm:std-mxr_g401-v3.0.0.alpha.3"]
	imageParts := strings.SplitN(imageSha256Parts[0], "/", 2)
	if len(imageParts) != 2 {
		return nil, fmt.Errorf("invalid docker image url format: %s", imageUrl)
	}

	// ["grandrace/arm", "std-mxr_g401-v3.0.0.alpha.3"]
	imageNameTags := strings.SplitN(imageParts[1], ":", 2)
	if len(imageNameTags) != 2 {
		return nil, fmt.Errorf("invalid docker image url format: %s", imageUrl)
	}

	return &zzzV1.DockerImage{
		SourceType: sourceType,
		Version:    version,
		Registry:   imageParts[0],
		ImageName:  imageNameTags[0],
		Tag:        imageNameTags[1],
		ImageId:    imageSha256,
	}, nil
}
