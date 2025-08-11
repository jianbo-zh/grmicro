package service

import (
	"encoding/base64"
	"fmt"

	pd "grmicro/pkg/pb/parkdata/v3"

	"grmicro/pkg/libs/util"

	zzzv1 "grmicro/pkg/pb/zzz/v1"

	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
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

func (t *PbConvert) FromQueryLogBagFilesRes(v3 *pd.QueryLogBagFilesRes) *zzzv1.AdminQueryLogBagFilesReply_Data {
	if v3 == nil {
		return nil
	}

	var moduleFiles []*zzzv1.AdminQueryLogBagFilesReply_Data_ModuleFiles
	for _, file := range v3.ModuleFiles {
		var moduleName string
		if file.ModuleName != nil {
			moduleName = *file.ModuleName
		}

		var files []*zzzv1.AdminQueryLogBagFilesReply_Data_File
		for _, f := range file.Files {
			files = append(files, &zzzv1.AdminQueryLogBagFilesReply_Data_File{
				FileName:      f.GetFileName(),
				FileSizeBytes: f.GetFileSizeBytes(),
				CreateTime:    t.fromTimestamp(f.CreateTime),
			})
		}

		moduleFiles = append(moduleFiles, &zzzv1.AdminQueryLogBagFilesReply_Data_ModuleFiles{
			ModuleName: moduleName,
			Files:      files,
		})
	}
	return &zzzv1.AdminQueryLogBagFilesReply_Data{
		ModuleFiles: moduleFiles,
	}
}

func (t *PbConvert) FromOTAResponse(v3 pd.OTAResponse_OTAStatus) zzzv1.OTAStatus {
	switch v3 {
	case pd.OTAResponse_STARTED:
		return zzzv1.OTAStatus_STARTED
	case pd.OTAResponse_FAILED:
		return zzzv1.OTAStatus_FAILED
	case pd.OTAResponse_INVALID_SIGNATURE:
		return zzzv1.OTAStatus_INVALID_SIGNATURE
	case pd.OTAResponse_BUSY:
		return zzzv1.OTAStatus_BUSY
	case pd.OTAResponse_UNKNOWN:
		fallthrough
	default:
		return zzzv1.OTAStatus_UNKNOWN
	}
}

func (t *PbConvert) ToQueryLogBagFilesReq(v1 *zzzv1.AdminQueryLogBagFilesRequest_Data) *pd.QueryLogBagFilesReq {
	if v1 == nil {
		return nil
	}
	return &pd.QueryLogBagFilesReq{
		ModuleNames: v1.ModuleNames,
		StartTime:   t.toTimestamp(v1.StartTime),
		EndTime:     t.toTimestamp(v1.EndTime),
	}
}

func (t *PbConvert) FromUploadLogBagFilesRes(v3 *pd.UploadLogBagFilesRes) *zzzv1.AdminUploadLogBagFilesReply_Data {
	if v3 == nil {
		return nil
	}

	var dlname string
	if v3.DlName != nil {
		dlname = *v3.DlName
	}

	return &zzzv1.AdminUploadLogBagFilesReply_Data{
		DlName: dlname,
	}
}

func (t *PbConvert) ToUploadLogBagFilesReq(v1 *zzzv1.AdminUploadLogBagFilesRequest_Data) *pd.UploadLogBagFilesReq {
	if v1 == nil {
		return nil
	}

	var auth *pd.UploadLogBagFilesReq_Auth
	if v1.Auth != nil {
		auth = &pd.UploadLogBagFilesReq_Auth{
			Host:     &v1.Auth.Host,
			Port:     &v1.Auth.Port,
			Username: &v1.Auth.Username,
			Password: &v1.Auth.Password,
		}
	}

	return &pd.UploadLogBagFilesReq{
		TaskId:    &v1.TaskId,
		FileNames: v1.FileNames,
		Auth:      auth,
	}
}

func (t *PbConvert) ToRemoteOperationLoginReq(v1 *zzzv1.AdminRemoteOperationLoginRequest_Data) *pd.RemoteOperationLoginReq {
	if v1 == nil {
		return nil
	}
	return &pd.RemoteOperationLoginReq{
		VpnTool:  &v1.VpnTool,
		User:     &v1.User,
		Password: &v1.Password,
	}
}

func (t *PbConvert) ToRemoteOperationLogoutReq(v1 *zzzv1.AdminRemoteOperationLogoutRequest_Data) *pd.RemoteOperationLogoutReq {
	if v1 == nil {
		return nil
	}
	return &pd.RemoteOperationLogoutReq{
		VpnTool: &v1.VpnTool,
	}
}

func (t *PbConvert) ToOTARequest(v1 *zzzv1.AdminDeployOtaVersionRequest_Data) (*pd.OTARequest, error) {
	if v1 == nil || v1.OtaContent == nil {
		return nil, fmt.Errorf("invalid OTA request data: %v", v1)
	}

	btContentBs, err := base64.StdEncoding.DecodeString(v1.OtaContent.BtContent)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error for BtContent: %w", err)
	}

	btContentSignBs, err := base64.StdEncoding.DecodeString(v1.OtaContent.BtContentSignature)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error for BtContentSignature: %w", err)
	}

	otaContentBs, err := base64.StdEncoding.DecodeString(v1.OtaContent.OtaContent)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error for OtaContent: %w", err)
	}
	otaContentSignBs, err := base64.StdEncoding.DecodeString(v1.OtaContent.OtaContentSignature)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error for OtaContentSignature: %w", err)
	}

	return &pd.OTARequest{
		Uuid:               v1.Uuid,
		ReqSource:          pd.OTARequest_RequestSource(v1.OtaContent.ReqSource),
		BtContent:          string(btContentBs),
		BtSignature:        btContentSignBs,
		OtaSource:          string(otaContentBs),
		OtaSourceSignature: otaContentSignBs,
	}, nil
}

func (t *PbConvert) toTimestamp(v1 *timestamppb.Timestamp) *pd.Timestamp {
	if v1 == nil {
		return nil
	}
	return &pd.Timestamp{
		Seconds: &v1.Seconds,
		Nanos:   &v1.Nanos,
	}
}

func (t *PbConvert) fromTimestamp(v3 *pd.Timestamp) *timestamppb.Timestamp {
	if v3 == nil {
		return nil
	}
	return &timestamppb.Timestamp{
		Seconds: v3.GetSeconds(),
		Nanos:   v3.GetNanos(),
	}
}
