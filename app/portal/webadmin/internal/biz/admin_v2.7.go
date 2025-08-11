package biz

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/lonlat"

	"grmicro/pkg/data/database/fieldtype"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	filestorageV1 "grmicro/pkg/pb/micro/filestorage/v1"
)

// GenerateMapManifest 生成地图清单文件
func (biz *AdminBiz) GenerateMapManifest(ctx context.Context, scenicAreaID int) (*filestorageV1.File, error) {
	version := time.Now().Format("20060102150405.000000")

	scenicArea, err := biz.repo.GetScenicArea(ctx, scenicAreaID)
	if err != nil {
		return nil, fmt.Errorf("repo.FindScenicArea error: %w", err)
	}

	// 景区pois
	poiList, err := biz.repo.GetPois(ctx, scenicAreaID)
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

	fileMap := make(map[int]*filestorageV1.File)
	if len((fileIDs)) > 0 {
		reply, err := biz.grpcc.FileStorageGrpc().GetFiles(ctx, &filestorageV1.GetFilesRequest{
			FileIds: util.IntTSlice[int32](fileIDs),
		})
		if err != nil {
			return nil, fmt.Errorf("grpc.GetFiles error: %w", err)
		}

		for _, file := range reply.Files {
			fileMap[int(file.Id)] = file
		}
	}

	var pois []*zzzV1.MapManifest_ParkMap_POI
	for _, poi := range poiList {
		var images []*zzzV1.MapManifest_ParkMap_File
		for _, imgID := range poi.ImageIds {
			if file, ok := fileMap[imgID]; ok {
				images = append(images, &zzzV1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(file.DownloadUrl),
				})
			}
		}
		var audioFile *zzzV1.MapManifest_ParkMap_File
		if poi.AudioID > 0 {
			if file, ok := fileMap[poi.AudioID]; ok {
				audioFile = &zzzV1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(file.DownloadUrl),
				}
			}
		}

		var videoFile *zzzV1.MapManifest_ParkMap_File
		if poi.VideoID > 0 {
			if file, ok := fileMap[poi.VideoID]; ok {
				videoFile = &zzzV1.MapManifest_ParkMap_File{
					FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
					DownloadUrl: util.ToPtr(file.DownloadUrl),
				}
			}
		}

		pois = append(pois, &zzzV1.MapManifest_ParkMap_POI{
			Id:                util.ToPtr(int32(poi.ID)),
			Name:              &poi.Name,
			Type:              (*zzzV1.MapManifest_ParkMap_POI_Type)(util.ToPtr(int32(poi.Type))),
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

	var baseMap *zzzV1.MapManifest_ParkMap_File
	if hdmap.BaseMapFileID > 0 {
		if file, ok := fileMap[hdmap.BaseMapFileID]; ok {
			baseMap = &zzzV1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(file.DownloadUrl),
			}
		}
	}

	var routingMap *zzzV1.MapManifest_ParkMap_File
	if hdmap.RoutingMapFileID > 0 {
		if file, ok := fileMap[hdmap.RoutingMapFileID]; ok {
			routingMap = &zzzV1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(file.DownloadUrl),
			}
		}
	}

	var simMap *zzzV1.MapManifest_ParkMap_File
	if hdmap.SimMapFileID > 0 {
		if file, ok := fileMap[hdmap.SimMapFileID]; ok {
			simMap = &zzzV1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(file.DownloadUrl),
			}
		}
	}

	var fenceMap *zzzV1.MapManifest_ParkMap_File
	if hdmap.FenceMapFileID > 0 {
		if file, ok := fileMap[hdmap.FenceMapFileID]; ok {
			fenceMap = &zzzV1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(file.DownloadUrl),
			}
		}
	}

	var caruiMap *zzzV1.MapManifest_ParkMap_File
	if hdmap.CaruiMapFileID > 0 {
		if file, ok := fileMap[hdmap.CaruiMapFileID]; ok {
			caruiMap = &zzzV1.MapManifest_ParkMap_File{
				FileName:    util.ToPtr(file.FileSha1 + file.FileSuffix),
				DownloadUrl: util.ToPtr(file.DownloadUrl),
			}
		}
	}

	var caruiSwcoord *zzzV1.MapManifest_ParkMap_GpsLoc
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
		caruiSwcoord = &zzzV1.MapManifest_ParkMap_GpsLoc{
			WgsLon: util.ToPtr(swfull.WgsLon),
			WgsLat: util.ToPtr(swfull.WgsLat),
			GcjLon: util.ToPtr(swfull.GcjLon),
			GcjLat: util.ToPtr(swfull.GcjLat),
			BdLon:  util.ToPtr(swfull.BdLon),
			BdLat:  util.ToPtr(swfull.BdLat),
		}
	}

	var caruiNecoord *zzzV1.MapManifest_ParkMap_GpsLoc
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
		caruiNecoord = &zzzV1.MapManifest_ParkMap_GpsLoc{
			WgsLon: util.ToPtr(nefull.WgsLon),
			WgsLat: util.ToPtr(nefull.WgsLat),
			GcjLon: util.ToPtr(nefull.GcjLon),
			GcjLat: util.ToPtr(nefull.GcjLat),
			BdLon:  util.ToPtr(nefull.BdLon),
			BdLat:  util.ToPtr(nefull.BdLat),
		}
	}

	bs, err := util.PrototextMarshal(&zzzV1.MapManifest{
		// bs, err := proto.Marshal(&zzzV1.MapManifest{
		MaxForwardS: util.ToPtr(float64(100)),
		MaxBackS:    util.ToPtr(float64(100)),
		MaxL:        util.ToPtr(float64(100)),
		ParkMap: &zzzV1.MapManifest_ParkMap{
			Version:      util.ToPtr(version),
			ScenicAreaId: util.ToPtr(int32(scenicAreaID)),
			Pois:         pois,
			HdMaps:       &zzzV1.MapManifest_ParkMap_HDMaps{BaseMap: baseMap, RoutingMap: routingMap, SimMap: simMap, FenceMap: fenceMap},
			Timezone:     util.ToPtr(int32(scenicArea.Timezone)),
			Bgms: []*zzzV1.MapManifest_ParkMap_File{
				{
					FileName:    util.ToPtr("fad009bda015a92702827b425f5d388a11036782.mp3"),
					DownloadUrl: util.ToPtr(biz.downloadUrl("/assets/1_1_6/fad009bda015a92702827b425f5d388a11036782.mp3")),
				},
			},
			Map: &zzzV1.MapManifest_ParkMap_MapLayer{
				Southwest: caruiSwcoord,
				Northeast: caruiNecoord,
				LayerFile: caruiMap,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("proto.Marshal error: %w", err)
	}

	// 需要OSS存储
	reply, err := biz.grpcc.FileStorageGrpc().SaveFile(ctx, &filestorageV1.SaveFileRequest{
		ScenicAreaId: int32(scenicAreaID),
		Group:        "map",
		FileType:     int32(fieldtype.FileType_Protobuf),
		FileCategory: int32(fieldtype.FileCategory_Map),
		FileSuffix:   ".pb.txt",
		MimeType:     "application/protobuf",
		FileData:     bs,
		StorageType:  int32(fieldtype.StorageType_OSS),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc.SaveFile error: %w", err)
	}

	return reply, nil
}

// downloadUrl 下载链接
func (biz *AdminBiz) downloadUrl(filePath string) string {
	result, err := url.JoinPath(biz.appConf.FileStorage.PubLfs.StaticResourceUrl, filePath)
	if err != nil {
		return ""
	}
	return result
}
