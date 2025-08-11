package service

import (
	"fmt"

	pd "grmicro/pkg/pb/parkdata/v2"

	"grmicro/pkg/libs/util"

	zzzv1 "grmicro/pkg/pb/zzz/v1"
)

var convert = &PbConvert{}

type PbConvert struct{}

func (t *PbConvert) FromRoutingPath(pb *pd.RoutingPath) (*zzzv1.RoutingPath, error) {
	bs, err := util.PrototextMarshal(pb)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextMarshal error: %w", err)
	}

	var pbzzz zzzv1.RoutingPath
	err = util.PrototextUnmarshal(bs, &pbzzz)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
	}

	return &pbzzz, nil
}

func (t *PbConvert) ToHdmapPath(msg *zzzv1.HDMapPath) (*pd.HDMapPath, error) {
	bs, err := util.PrototextMarshal(msg)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextMarshal error: %w", err)
	}

	var msg1 pd.HDMapPath
	err = util.PrototextUnmarshal(bs, &msg1)
	if err != nil {
		return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
	}

	return &msg1, nil
}

func (t *PbConvert) ToMapManifest(mapManifest *zzzv1.MapManifest) (*pd.MapManifest, error) {
	parkmap := mapManifest.ParkMap

	var pois []*pd.MapManifest_ParkMap_POI
	for _, poi := range parkmap.Pois {
		var imageFiles []*pd.MapManifest_ParkMap_File
		for _, image := range poi.ImageFiles {
			imageFiles = append(imageFiles, &pd.MapManifest_ParkMap_File{
				FileName:    image.FileName,
				DownloadUrl: image.DownloadUrl,
			})
		}
		var audioFile *pd.MapManifest_ParkMap_File
		if poi.AudioFile != nil {
			audioFile = &pd.MapManifest_ParkMap_File{
				FileName:    poi.AudioFile.FileName,
				DownloadUrl: poi.AudioFile.DownloadUrl,
			}
		}
		var videoFile *pd.MapManifest_ParkMap_File
		if poi.VedioFile != nil {
			videoFile = &pd.MapManifest_ParkMap_File{
				FileName:    poi.VedioFile.FileName,
				DownloadUrl: poi.VedioFile.DownloadUrl,
			}
		}
		pois = append(pois, &pd.MapManifest_ParkMap_POI{
			Id:                poi.Id,
			Name:              poi.Name,
			Type:              (*pd.MapManifest_ParkMap_POI_Type)(poi.Type),
			Alias:             poi.Alias,
			WgsLon:            poi.WgsLon,
			WgsLat:            poi.WgsLat,
			GcjLon:            poi.GcjLon,
			GcjLat:            poi.GcjLat,
			BdLon:             poi.BdLon,
			BdLat:             poi.BdLat,
			IntroText:         poi.IntroText,
			ImageFiles:        imageFiles,
			AudioFile:         audioFile,
			VedioFile:         videoFile,
			AudioRadius:       poi.AudioRadius,
			ParkingAreaRadius: poi.ParkingAreaRadius,
			Level:             poi.Level,
		})
	}

	var bgms []*pd.MapManifest_ParkMap_File
	for _, bgm := range parkmap.Bgms {
		bgms = append(bgms, &pd.MapManifest_ParkMap_File{
			FileName:    bgm.FileName,
			DownloadUrl: bgm.DownloadUrl,
		})
	}

	return &pd.MapManifest{
		MaxForwardS: mapManifest.MaxForwardS,
		MaxBackS:    mapManifest.MaxBackS,
		MaxL:        mapManifest.MaxL,
		ParkMap: &pd.MapManifest_ParkMap{
			Version:      parkmap.Version,
			ScenicAreaId: parkmap.ScenicAreaId,
			Pois:         pois,
			HdMaps: &pd.MapManifest_ParkMap_HDMaps{
				BaseMap: &pd.MapManifest_ParkMap_File{
					FileName:    parkmap.HdMaps.BaseMap.FileName,
					DownloadUrl: parkmap.HdMaps.BaseMap.DownloadUrl,
				},
				RoutingMap: &pd.MapManifest_ParkMap_File{
					FileName:    parkmap.HdMaps.RoutingMap.FileName,
					DownloadUrl: parkmap.HdMaps.RoutingMap.DownloadUrl,
				},
				SimMap: &pd.MapManifest_ParkMap_File{
					FileName:    parkmap.HdMaps.SimMap.FileName,
					DownloadUrl: parkmap.HdMaps.SimMap.DownloadUrl,
				},
				FenceMap: &pd.MapManifest_ParkMap_File{
					FileName:    parkmap.HdMaps.FenceMap.FileName,
					DownloadUrl: parkmap.HdMaps.FenceMap.DownloadUrl,
				},
			},
			Timezone: parkmap.Timezone,
			Bgms:     bgms,
			Map: &pd.MapManifest_ParkMap_MapLayer{
				Southwest: &pd.MapManifest_ParkMap_GpsLoc{
					WgsLon: parkmap.Map.Southwest.WgsLon,
					WgsLat: parkmap.Map.Southwest.WgsLat,
					GcjLon: parkmap.Map.Southwest.GcjLon,
					GcjLat: parkmap.Map.Southwest.GcjLat,
					BdLon:  parkmap.Map.Southwest.BdLon,
					BdLat:  parkmap.Map.Southwest.BdLat,
				},
				Northeast: &pd.MapManifest_ParkMap_GpsLoc{
					WgsLon: parkmap.Map.Northeast.WgsLon,
					WgsLat: parkmap.Map.Northeast.WgsLat,
					GcjLon: parkmap.Map.Northeast.GcjLon,
					GcjLat: parkmap.Map.Northeast.GcjLat,
					BdLon:  parkmap.Map.Northeast.BdLon,
					BdLat:  parkmap.Map.Northeast.BdLat,
				},
				LayerFile: &pd.MapManifest_ParkMap_File{
					FileName:    parkmap.Map.LayerFile.FileName,
					DownloadUrl: parkmap.Map.LayerFile.DownloadUrl,
				},
			},
		},
	}, nil
}
