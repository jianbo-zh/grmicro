package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/parkmap/internal/repo"
	"net/url"
	"os"
	"path/filepath"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"

	"strconv"
	"strings"
	"time"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/proto"

	configV1 "grmicro/pkg/pb/config/v1"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

type ParkMap struct {
	appConf *configV1.App
	repo    repo.IParkMapRepo
	log     *log.Helper
	grpcc   grpcc.IClient
}

func NewParkMap(appConf *configV1.App, repo repo.IParkMapRepo, grpcc grpcc.IClient, logger log.Logger) *ParkMap {
	return &ParkMap{
		appConf: appConf,
		repo:    repo,
		log:     log.NewHelper(logger),
		grpcc:   grpcc,
	}
}

// CreateMapVersion 创建地图版本
func (biz *ParkMap) CreateMapVersion(ctx context.Context, scenicAreaID int, name string, remark string) (*ent.MapVersion, error) {
	version := time.Now().Format("20060102150405.000000")

	scenicArea, err := biz.repo.GetScenicArea(ctx, scenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
	}

	// 景区pois
	poiList, err := biz.repo.GetPois(ctx, scenicAreaID, nil)
	if err != nil {
		return nil, fmt.Errorf("repo.GetPois error: %w", err)
	}

	// 景区地图
	hdmap, err := biz.repo.GetScenicAreaMap(ctx, scenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetScenicAreaMap error: %w", err)
	}

	var fileIDs []int
	for _, poi := range poiList {
		if len(poi.ImageIds) > 0 {
			fileIDs = append(fileIDs, poi.ImageIds...)
		}
		if poi.AudioID > 0 {
			fileIDs = append(fileIDs, poi.AudioID)
		}
		if poi.VideoID > 0 {
			fileIDs = append(fileIDs, poi.VideoID)
		}
	}

	fileIDs = append(fileIDs, hdmap.BaseMapFileID, hdmap.RoutingMapFileID, hdmap.SimMapFileID, hdmap.FenceMapFileID, hdmap.CaruiMapFileID)

	fileMap := make(map[int]*ent.File)
	if len((fileIDs)) > 0 {
		files, err := biz.repo.GetFilesByIDs(ctx, fileIDs)
		if err != nil {
			return nil, fmt.Errorf("repo.GetFilesByIDs error: %w", err)
		}

		for _, file := range files {
			fileMap[file.ID] = file
		}
	}

	var pois []*zzzv1.MapManifest_ParkMap_POI
	for _, poi := range poiList {
		var images []*zzzv1.MapManifest_ParkMap_File
		for _, imgID := range poi.ImageIds {
			if file, ok := fileMap[imgID]; ok {
				images = append(images, &zzzv1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
				})
			}
		}
		var audioFile *zzzv1.MapManifest_ParkMap_File
		if poi.AudioID > 0 {
			if file, ok := fileMap[poi.AudioID]; ok {
				audioFile = &zzzv1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
				}
			}
		}

		var videoFile *zzzv1.MapManifest_ParkMap_File
		if poi.VideoID > 0 {
			if file, ok := fileMap[poi.VideoID]; ok {
				videoFile = &zzzv1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
				}
			}
		}

		pois = append(pois, &zzzv1.MapManifest_ParkMap_POI{
			Id:                util.ToPtr(int32(poi.ID)),
			Name:              &poi.Name,
			Type:              (*zzzv1.MapManifest_ParkMap_POI_Type)(util.ToPtr(int32(poi.Type))),
			Alias:             util.ToPtr(poi.Alias),
			WgsLon:            util.ToPtr(poi.WgsLon),
			WgsLat:            util.ToPtr(poi.WgsLat),
			GcjLon:            util.ToPtr(poi.GcjLon),
			GcjLat:            util.ToPtr(poi.GcjLat),
			BdLon:             util.ToPtr(poi.BdLon),
			BdLat:             util.ToPtr(poi.BdLat),
			IntroText:         util.ToPtr(poi.IntroText),
			ImageFiles:        images,
			AudioFile:         audioFile,
			VedioFile:         videoFile,
			AudioRadius:       util.ToPtr(int32(poi.BroadcastRadius)),
			ParkingAreaRadius: util.ToPtr(int32(poi.ParkingRadius)),
			Level:             util.ToPtr(int32(poi.Level)),
		})
	}

	var baseMap *zzzv1.MapManifest_ParkMap_File
	if hdmap.BaseMapFileID > 0 {
		if file, ok := fileMap[hdmap.BaseMapFileID]; ok {
			baseMap = &zzzv1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
			}
		}
	}

	var routingMap *zzzv1.MapManifest_ParkMap_File
	if hdmap.RoutingMapFileID > 0 {
		if file, ok := fileMap[hdmap.RoutingMapFileID]; ok {
			routingMap = &zzzv1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
			}
		}
	}

	var simMap *zzzv1.MapManifest_ParkMap_File
	if hdmap.SimMapFileID > 0 {
		if file, ok := fileMap[hdmap.SimMapFileID]; ok {
			simMap = &zzzv1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
			}
		}
	}

	var fenceMap *zzzv1.MapManifest_ParkMap_File
	if hdmap.FenceMapFileID > 0 {
		if file, ok := fileMap[hdmap.FenceMapFileID]; ok {
			fenceMap = &zzzv1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
			}
		}
	}

	var caruiMap *zzzv1.MapManifest_ParkMap_File
	if hdmap.CaruiMapFileID > 0 {
		if file, ok := fileMap[hdmap.CaruiMapFileID]; ok {
			caruiMap = &zzzv1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(biz.DownloadUrl(file.FilePath)),
			}
		}
	}

	var caruiSwcoord *zzzv1.MapManifest_ParkMap_GpsLoc
	if hdmap.CaruiSwCoord != "" {
		swCoord := strings.Split(hdmap.CaruiSwCoord, ",")
		if len(swCoord) != 2 {
			return nil, fmt.Errorf("caruiswcoord format error")
		}
		swlon, err := strconv.ParseFloat(strings.TrimSpace(swCoord[0]), 64)
		if err != nil {
			return nil, fmt.Errorf("strconv.ParseFloat caruiswcoord lon error: %w", err)
		}
		swlat, err := strconv.ParseFloat(strings.TrimSpace(swCoord[1]), 64)
		if err != nil {
			return nil, fmt.Errorf("strconv.ParseFloat caruiswcoord lat error: %w", err)
		}
		swfull := lonlat.WGS84ToFull(swlon, swlat)
		caruiSwcoord = &zzzv1.MapManifest_ParkMap_GpsLoc{
			WgsLon: util.ToPtr(swfull.WgsLon),
			WgsLat: util.ToPtr(swfull.WgsLat),
			GcjLon: util.ToPtr(swfull.GcjLon),
			GcjLat: util.ToPtr(swfull.GcjLat),
			BdLon:  util.ToPtr(swfull.BdLon),
			BdLat:  util.ToPtr(swfull.BdLat),
		}
	}

	var caruiNecoord *zzzv1.MapManifest_ParkMap_GpsLoc
	if hdmap.CaruiNeCoord != "" {
		neCoord := strings.Split(hdmap.CaruiNeCoord, ",")
		if len(neCoord) != 2 {
			return nil, fmt.Errorf("caruinecoord format error")
		}
		nelon, err := strconv.ParseFloat(strings.TrimSpace(neCoord[0]), 64)
		if err != nil {
			return nil, fmt.Errorf("strconv.ParseFloat caruinecoord lon error: %w", err)
		}
		nelat, err := strconv.ParseFloat(strings.TrimSpace(neCoord[1]), 64)
		if err != nil {
			return nil, fmt.Errorf("strconv.ParseFloat caruinecoord lat error: %w", err)
		}

		nefull := lonlat.WGS84ToFull(nelon, nelat)
		caruiNecoord = &zzzv1.MapManifest_ParkMap_GpsLoc{
			WgsLon: util.ToPtr(nefull.WgsLon),
			WgsLat: util.ToPtr(nefull.WgsLat),
			GcjLon: util.ToPtr(nefull.GcjLon),
			GcjLat: util.ToPtr(nefull.GcjLat),
			BdLon:  util.ToPtr(nefull.BdLon),
			BdLat:  util.ToPtr(nefull.BdLat),
		}
	}

	bs, err := proto.Marshal(&zzzv1.MapManifest_ParkMap{
		Version:      util.ToPtr(version),
		ScenicAreaId: util.ToPtr(int32(scenicAreaID)),
		Pois:         pois,
		HdMaps:       &zzzv1.MapManifest_ParkMap_HDMaps{BaseMap: baseMap, RoutingMap: routingMap, SimMap: simMap, FenceMap: fenceMap},
		Timezone:     util.ToPtr(int32(scenicArea.Timezone)),
		Bgms: []*zzzv1.MapManifest_ParkMap_File{
			{
				FileName:    util.ToPtr("fad009bda015a92702827b425f5d388a11036782.mp3"),
				DownloadUrl: util.ToPtr(biz.DownloadUrl("/assets/1_1_6/fad009bda015a92702827b425f5d388a11036782.mp3")),
			},
		},
		Map: &zzzv1.MapManifest_ParkMap_MapLayer{
			Southwest: caruiSwcoord,
			Northeast: caruiNecoord,
			LayerFile: caruiMap,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("proto.Marshal error: %w", err)
	}

	file, err := biz.grpcc.FileStorageGrpc().SaveFile(ctx, &fileV1.SaveFileRequest{
		ScenicAreaId: int32(scenicAreaID),
		Group:        "map",
		FileType:     int32(fieldtype.FileType_Protobuf),
		FileCategory: int32(fieldtype.FileCategory_Map),
		FileSuffix:   ".pb",
		MimeType:     "application/protobuf",
		FileData:     bs,
		StorageType:  int32(fieldtype.StorageType_Local),
	})
	if err != nil {
		return nil, fmt.Errorf("filebiz.SaveFile error: %w", err)
	}

	mapVersion, err := biz.repo.CreateMapVersion(ctx, &ent.MapVersion{
		ScenicAreaID: scenicAreaID,
		Version:      version,
		FileID:       int(file.Id),
		FilePath:     file.FilePath,
		Name:         name,
		Remark:       remark,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateMapVersion error: %w", err)
	}

	return mapVersion, nil
}

// GetMapVersions 版本地图列表
func (biz *ParkMap) GetMapVersions(ctx context.Context, scenicAreaIDs []int, name string, offset int, limit int) (int, []*ent.MapVersion, error) {
	return biz.repo.GetMapVersions(ctx, scenicAreaIDs, name, offset, limit)
}

// GetMapVersion 版本地图
func (biz *ParkMap) GetMapVersion(ctx context.Context, scenicAreaID int, version string) (*ent.MapVersion, error) {
	mapVersion, err := biz.repo.GetMapVersion(ctx, scenicAreaID, version)
	if err != nil {
		return nil, fmt.Errorf("repo.GetMapVersion error: %w", err)
	}
	return mapVersion, nil
}

// GetVersionMap 获取景区地图
func (biz *ParkMap) GetVersionMap(ctx context.Context, scenicAreaID int, version string) (*zzzv1.MapManifest, error) {
	var (
		mapVersion *ent.MapVersion
		err        error
	)

	if version != "" {
		mapVersion, err = biz.repo.GetMapVersion(ctx, scenicAreaID, version)
		if err != nil {
			return nil, fmt.Errorf("repo.GetMapVersion error: %w", err)
		}
	} else {
		mapVersion, err = biz.repo.GetMapVersionNewest(ctx, scenicAreaID)
		if err != nil {
			return nil, fmt.Errorf("repo.GetMapVersionNewest error: %w", err)
		}
	}

	bs, err := os.ReadFile(biz.FullPath(mapVersion.FilePath))
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile error: %w", err)
	}

	var parkMap zzzv1.MapManifest_ParkMap
	err = proto.Unmarshal(bs, &parkMap)
	if err != nil {
		return nil, fmt.Errorf("proto.Unmarshal error: %w", err)
	}

	return &zzzv1.MapManifest{
		MaxForwardS: util.ToPtr(float64(100)),
		MaxBackS:    util.ToPtr(float64(100)),
		MaxL:        util.ToPtr(float64(100)),
		ParkMap:     &parkMap,
	}, nil
}

// GetVersionMap 获取景区地图
func (biz *ParkMap) GetVersionPois(ctx context.Context, scenicAreaID int, types []int, levels []int, version string) ([]*zzzv1.MapManifest_ParkMap_POI, error) {
	var (
		mapVersion *ent.MapVersion
		err        error
	)

	if version != "" {
		mapVersion, err = biz.repo.GetMapVersion(ctx, scenicAreaID, version)
		if err != nil {
			return nil, fmt.Errorf("repo.GetMapVersion error: %w", err)
		}
	} else {
		mapVersion, err = biz.repo.GetMapVersionNewest(ctx, scenicAreaID)
		if err != nil {
			return nil, fmt.Errorf("repo.GetMapVersionNewest error: %w", err)
		}
	}

	bs, err := os.ReadFile(biz.FullPath(mapVersion.FilePath))
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile error: %w", err)
	}

	var parkMap zzzv1.MapManifest_ParkMap
	err = proto.Unmarshal(bs, &parkMap)
	if err != nil {
		return nil, fmt.Errorf("proto.Unmarshal error: %w", err)
	}

	var pois []*zzzv1.MapManifest_ParkMap_POI
	for _, poi := range parkMap.Pois {
		if len(types) > 0 {
			if len(levels) > 0 {
				if util.InSlice(int(poi.GetType()), types) && util.InSlice(int(poi.GetLevel()), levels) {
					pois = append(pois, poi)
				}
			} else if util.InSlice(int(poi.GetType()), types) {
				pois = append(pois, poi)
			}

		} else if len(levels) > 0 {
			if util.InSlice(int(poi.GetLevel()), levels) {
				pois = append(pois, poi)
			}
		}
	}

	return pois, nil
}

// FullPath 存储文件
func (biz *ParkMap) FullPath(filePath string) string {
	return filepath.Join(biz.appConf.FileStorage.PubLfs.StoragePath, filePath)
}

// DownloadUrl 下载链接
func (biz *ParkMap) DownloadUrl(filePath string) string {
	result, err := url.JoinPath(biz.appConf.FileStorage.PubLfs.StaticResourceUrl, filePath)
	if err != nil {
		return ""
	}
	return result
}
