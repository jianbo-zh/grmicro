package service

import (
	"grmicro/pkg/data/database/fieldtype"

	confV1 "grmicro/pkg/pb/micro/carconfig/v1"

	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"grmicro/app/portal/webadmin/internal/biz"
	"grmicro/app/portal/webadmin/internal/repo"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	conf "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/libs/grpcc"
	"grmicro/pkg/libs/util"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/xuri/excelize/v2"
	"google.golang.org/protobuf/proto"

	"grmicro/pkg/pb/apollo/hdmap"

	"github.com/im7mortal/UTM"
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
)

const (
	DLPath_SystemLog    = "/supermanage/systemlog/export"
	DLPath_SystemLogALL = "/supermanage/systemlog/export-all"

	DLPath_CarOperateLog    = "/supermanage/caroperatelog/export"
	DLPath_CarOperateLogALL = "/supermanage/caroperatelog/export-all"

	DLPath_CarConfig     = "/supermanage/car-config/config/download"
	DLPath_CarConfigPack = "/supermanage/car-config/config-pack/download"

	DLPath_DailyStats = "/supermanage/dailystats/export"

	DLPath_GeoJson = "/supermanage/geojson"
)

type FileDownloadService struct {
	app    *conf.App
	biz    *biz.AdminBiz
	logger *log.Helper
	svccli grpcc.IClient
}

func NewFileDownloadService(app *conf.App, biz *biz.AdminBiz, svccli grpcc.IClient, logger log.Logger) *FileDownloadService {
	return &FileDownloadService{
		app:    app,
		biz:    biz,
		svccli: svccli,
		logger: log.NewHelper(logger),
	}
}

func (f *FileDownloadService) RegisterFileRoute(srv *http.Server) {
	route := srv.Route("/")

	// 系统日志
	route.POST(DLPath_SystemLog, f.DownloadSystemLog)
	route.POST(DLPath_SystemLogALL, f.DownloadSystemLogAll)

	// 车辆操作日志
	route.POST(DLPath_CarOperateLog, f.DownloadCarOperateLog)
	route.POST(DLPath_CarOperateLogALL, f.DownloadCarOperateLogAll)

	// 车辆操作日志
	route.GET(DLPath_CarConfig, f.DownloadCarConfig)
	route.GET(DLPath_CarConfigPack, f.DownloadCarConfigPack)

	// 下载景区geojson
	route.GET(DLPath_GeoJson, f.DownloadGeoJSON)

	// 下载景区日报
	route.GET(DLPath_DailyStats, f.DownloadDailyStats)
}

type DownloadSystemLogReqeust struct {
	IDs []uint64 `json:"ids,omitempty"`
}

func (f *FileDownloadService) DownloadGeoJSON(ctx http.Context) error {
	sid := ctx.Query().Get("sid")
	scenicAreaID, err := strconv.Atoi(sid)
	if err != nil {
		return fmt.Errorf("param sid error: %w", err)
	}

	scenicArea, err := f.biz.GetScenicArea(ctx, scenicAreaID)
	if err != nil {
		return fmt.Errorf("uc.GetScenicArea error: %w", err)
	}

	baseMapPath, err := f.biz.GetScenicAreaMapBaseMapFilePath(ctx, scenicAreaID)
	if err != nil {
		return fmt.Errorf("get base map error: %w", err)
	}

	bs, err := convmap(baseMapPath, scenicArea.Timezone)
	if err != nil {
		return fmt.Errorf("convmap error: %w", err)
	}

	resp := ctx.Response()
	resp.Header().Set("Content-Type", "application/json")
	resp.Write(bs)

	return nil
}

func (f *FileDownloadService) DownloadSystemLog(ctx http.Context) error {

	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return fmt.Errorf("io.ReadAll error: %w", err)
	}

	var req DownloadSystemLogReqeust
	if err = json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("json.Unmarshal body error: %w", err)
	}

	if len(req.IDs) == 0 {
		return fmt.Errorf("request param error: %w", err)
	}

	logs, err := f.biz.FindSystemLogsByIDs(ctx, req.IDs)
	if err != nil {
		return fmt.Errorf("uc.FindSystemLogs error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Disposition", fmt.Sprintf("slog%s.csv", time.Now().Format("20060102150405")))
	w.Header().Set("Content-Type", "application/octet-stream")

	if len(logs) > 0 {
		fmt.Fprintf(w, "时间,用户,景区,来源IP,登录端,日志内容,状态,备注\n")

		for _, slog := range logs {
			// addr.Address
			fmt.Fprintf(w, "%s,%s,%s,%s,%s,\"%s\",%s,\"%s\"\n",
				time.Unix(int64(slog.Timestamp), 0).Format(time.DateTime), slog.User, slog.ScenicArea, slog.SourceIP, slog.LoginType, strings.ReplaceAll(slog.Content, "\"", "\"\""), slog.Status, slog.Remarks,
			)
		}
	} else {
		if _, err = w.Write([]byte("没有数据")); err != nil {
			return fmt.Errorf("write data error: %w", err)
		}
	}

	return nil
}

type DownloadSystemLogAllReqeust struct {
	User       string `json:"user,omitempty"`
	ClientIP   string `json:"clientIp,omitempty"`
	ScenicArea string `json:"scenicArea,omitempty"`
	Remark     string `json:"remark,omitempty"`
	StartTime  int32  `json:"startTime,omitempty"`
	EndTime    int32  `json:"endTime,omitempty"`
	Action     string `json:"action,omitempty"`
}

func (f *FileDownloadService) DownloadSystemLogAll(ctx http.Context) error {

	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return fmt.Errorf("io.ReadAll error: %w", err)
	}

	var req DownloadSystemLogAllReqeust
	if err = json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("json.Unmarshal body error: %w", err)
	}

	_, logs, err := f.biz.FindSystemLogs(ctx, &repo.FindSystemLogsRequest{
		User:       req.User,
		ClientIP:   req.ClientIP,
		ScenicArea: req.ScenicArea,
		Remark:     req.Remark,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Action:     req.Action,
		Offset:     0,
		Limit:      100000,
	})
	if err != nil {
		return fmt.Errorf("uc.FindSystemLogs error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Disposition", fmt.Sprintf("log%s.csv", time.Now().Format("20060102150405")))
	w.Header().Set("Content-Type", "application/octet-stream")

	if len(logs) > 0 {
		fmt.Fprintf(w, "时间,用户,景区,来源IP,登录端,日志内容,状态,备注\n")

		for _, slog := range logs {
			// addr.Address
			fmt.Fprintf(w, "%s,%s,%s,%s,%s,\"%s\",%s,\"%s\"\n",
				time.Unix(int64(slog.Timestamp), 0).Format(time.DateTime), slog.User, slog.ScenicArea, slog.SourceIP, slog.LoginType, slog.Content, slog.Status, slog.Remarks,
			)
		}
	} else {
		if _, err = w.Write([]byte("没有数据")); err != nil {
			return fmt.Errorf("write data error: %w", err)
		}
	}

	return nil
}

type DownloadCarOperateLogReqeust struct {
	IDs []int32 `json:"ids,omitempty"`
}

func (f *FileDownloadService) DownloadCarOperateLog(ctx http.Context) error {
	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return fmt.Errorf("io.ReadAll error: %w", err)
	}

	var req DownloadCarOperateLogReqeust
	if err = json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("json.Unmarshal body error: %w", err)
	}

	if len(req.IDs) == 0 {
		return fmt.Errorf("request param error: %w", err)
	}

	logs, err := f.biz.FindCarOperateLogsByIDs(ctx, req.IDs)
	if err != nil {
		return fmt.Errorf("uc.FindSystemLogs error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Disposition", fmt.Sprintf("car_operate_log_%s.csv", time.Now().Format("20060102150405")))
	w.Header().Set("Content-Type", "application/octet-stream")

	csvWriter := csv.NewWriter(w)

	if len(logs) > 0 {
		csvWriter.Write([]string{"时间", "车辆坐标", "当前里程(km)", "当前速度(km/h)", "当前电量(%)", "当前车辆状态", "车辆异常代码", "操作端", "操作人IP", "操作人ID", "操作人内容", "状态码", "备注"})

		for _, log := range logs {
			lonlat := "未知"
			if log.CarLongitude != nil {
				lonlat = fmt.Sprintf("%f,%f", *log.CarLongitude, *log.CarLatitude)
			}
			mileage := "未知"
			if log.CarMileage != nil {
				mileage = fmt.Sprintf("%f", *log.CarMileage)
			}
			speed := "未知"
			if log.CarSpeed != nil {
				speed = fmt.Sprintf("%f", *log.CarSpeed)
			}
			power := "未知"
			if log.CarPower != nil {
				power = fmt.Sprintf("%f", *log.CarPower)
			}
			carStatus := "未知"
			if log.CarStatus != nil {
				carStatus = *log.CarStatus
			}

			csvWriter.Write([]string{
				log.CreateTime.Format(time.DateTime),
				lonlat,
				mileage,
				speed,
				power,
				carStatus,
				"-",
				log.Origin,
				log.OriginIP,
				"", // todo:
				log.OperateAction,
				"200",
				log.OperateResult,
			})
		}
	} else {
		if err = csvWriter.Write([]string{"没有数据"}); err != nil {
			return fmt.Errorf("write data error: %w", err)
		}
	}

	csvWriter.Flush()

	if err = csvWriter.Error(); err != nil {
		return fmt.Errorf("csvWrite.Error: %w", err)
	}

	return nil
}

type FindCarOperateLogs struct {
	ScenicAreaID int32  `json:"scenic_area_id,omitempty"`
	CarID        int32  `json:"car_id,omitempty"`
	User         string `json:"user,omitempty"`
	Ip           string `json:"ip,omitempty"`
	StartTime    int32  `json:"start_time,omitempty"`
	EndTime      int32  `json:"end_time,omitempty"`
	Remark       string `json:"remark,omitempty"`
}

func (f *FileDownloadService) DownloadCarOperateLogAll(ctx http.Context) error {
	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return fmt.Errorf("io.ReadAll error: %w", err)
	}

	var req FindCarOperateLogs
	if err = json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("json.Unmarshal body error: %w", err)
	}

	logs, err := f.biz.FindCarOperateLogs(ctx, &repo.FindCarOperateLogs{
		CarID:        req.CarID,
		ScenicAreaID: int(req.ScenicAreaID),
		User:         req.User,
		Ip:           req.Ip,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Remark:       req.Remark,
	})
	if err != nil {
		return fmt.Errorf("uc.FindCarOperateLogs error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Disposition", fmt.Sprintf("car_operate_log_%s.csv", time.Now().Format("20060102150405")))
	w.Header().Set("Content-Type", "application/octet-stream")

	csvWriter := csv.NewWriter(w)

	if len(logs) > 0 {
		csvWriter.Write([]string{"时间", "车辆坐标", "当前里程(km)", "当前速度(km/h)", "当前电量(%)", "当前车辆状态", "车辆异常代码", "操作端", "操作人IP", "操作人ID", "操作人内容", "状态码", "备注"})

		for _, log := range logs {
			lonlat := "未知"
			if log.CarLongitude != nil {
				lonlat = fmt.Sprintf("%f,%f", *log.CarLongitude, *log.CarLatitude)
			}
			mileage := "未知"
			if log.CarMileage != nil {
				mileage = fmt.Sprintf("%f", *log.CarMileage)
			}
			speed := "未知"
			if log.CarSpeed != nil {
				speed = fmt.Sprintf("%f", *log.CarSpeed)
			}
			power := "未知"
			if log.CarPower != nil {
				power = fmt.Sprintf("%f", *log.CarPower)
			}
			carStatus := "未知"
			if log.CarStatus != nil {
				carStatus = *log.CarStatus
			}

			// addr.Address
			csvWriter.Write([]string{
				log.CreateTime.Format(time.DateTime),
				lonlat,
				mileage,
				speed,
				power,
				carStatus,
				"-",
				log.Origin,
				log.OriginIP,
				"", // todo:
				log.OperateAction,
				"200",
				log.OperateResult,
			})
		}
	} else {
		if err = csvWriter.Write([]string{"没有数据"}); err != nil {
			return fmt.Errorf("write data error: %w", err)
		}
	}

	csvWriter.Flush()

	if err = csvWriter.Error(); err != nil {
		return fmt.Errorf("csvWrite.Error: %w", err)
	}

	return nil
}

type DownloadCarConfigRequest struct {
	Id int32 `json:"id,omitempty"`
}

func (f *FileDownloadService) DownloadCarConfig(ctx http.Context) error {
	// body, err := io.ReadAll(ctx.Request().Body)
	// if err != nil {
	// 	return fmt.Errorf("io.ReadAll error: %w", err)
	// }

	// var req DownloadCarConfigRequest
	// if err = json.Unmarshal(body, &req); err != nil {
	// 	return fmt.Errorf("json.Unmarshal body error: %w", err)
	// }

	rid := ctx.Query().Get("id")
	if rid == "" {
		return fmt.Errorf("param id is empty")
	}
	configId, err := strconv.Atoi(rid)
	if err != nil {
		return fmt.Errorf("strconv.Atoi error: %w", err)
	}

	confCli, err := f.svccli.CarConfigClient(ctx)
	if err != nil {
		return fmt.Errorf("svccli.CarConfigClient error: %w", err)
	}

	conf, err := confCli.GetCarConfig(ctx, &confV1.GetCarConfigRequest{ConfigId: int32(configId)})
	if err != nil {
		return fmt.Errorf("confproxy.GetCarConfig error: %w", err)
	}

	var filedata []byte
	if conf.ContentField == int32(fieldtype.CarConfigContentField_PbText) {
		filedata = []byte(conf.ContentPbtext)

	} else if conf.ContentField == int32(fieldtype.CarConfigContentField_FileID) {
		file, err := f.biz.GetFile(ctx, int(conf.ContentFileId))
		if err != nil {
			return fmt.Errorf("biz.GetFile error: %w", err)
		}

		filedata, err = os.ReadFile(path.Join(f.app.FileStorage.PubLfs.StoragePath, file.FilePath))
		if err != nil {
			return fmt.Errorf("os.ReadFile error: %w", err)
		}
	} else {
		return fmt.Errorf("unknown content field")
	}

	w := ctx.Response()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", url.QueryEscape(path.Base(conf.SavePath))))
	// w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	// w.Header().Set("Content-Length", fmt.Sprintf("%d", len(filedata)))
	w.Write(filedata)

	return nil
}

type DownloadCarConfigPackRequest struct {
	Id int32 `json:"id,omitempty"`
}

func (f *FileDownloadService) DownloadCarConfigPack(ctx http.Context) error {
	// body, err := io.ReadAll(ctx.Request().Body)
	// if err != nil {
	// 	return fmt.Errorf("io.ReadAll error: %w", err)
	// }

	// var req DownloadCarConfigRequest
	// if err = json.Unmarshal(body, &req); err != nil {
	// 	return fmt.Errorf("json.Unmarshal body error: %w", err)
	// }

	rid := ctx.Query().Get("id")
	if rid == "" {
		return fmt.Errorf("param id is empty")
	}
	configPackId, err := strconv.Atoi(rid)
	if err != nil {
		return fmt.Errorf("strconv.Atoi error: %w", err)
	}

	confCli, err := f.svccli.CarConfigClient(ctx)
	if err != nil {
		return fmt.Errorf("svccli.CarConfigClient error: %w", err)
	}

	confPack, err := confCli.GetCarConfigPack(ctx, &confV1.GetCarConfigPackRequest{ConfigPackId: int32(configPackId)})
	if err != nil {
		return fmt.Errorf("confproxy.GetCarConfigPack error: %w", err)
	}

	reply2, err := confCli.GetCarConfigs(ctx, &confV1.GetCarConfigsRequest{
		ConfigIds: confPack.ConfigIds,
	})
	if err != nil {
		return fmt.Errorf("confproxy.GetCarConfigs error: %w", err)
	}

	downloadDir := path.Join(f.app.FileStorage.PubLfs.StoragePath, "download")
	confPackDir := path.Join(downloadDir, fmt.Sprintf("confpack_%s", confPack.Version))
	err = os.MkdirAll(confPackDir, 0755)
	if err != nil {
		return fmt.Errorf("os.MkdirAll error: %w", err)
	}
	defer os.Remove(confPackDir)

	for _, conf := range reply2.Data {
		fname := fmt.Sprintf("%s_%s", conf.Version, path.Base(conf.SavePath))
		fpath := path.Join(confPackDir, fname)
		if conf.ContentField == int32(fieldtype.CarConfigContentField_PbText) {
			err = os.WriteFile(fpath, []byte(conf.ContentPbtext), 0644)
			if err != nil {
				return fmt.Errorf("os.WriteFile error: %w", err)
			}

		} else if conf.ContentField == int32(fieldtype.CarConfigContentField_FileID) {
			file, err := f.biz.GetFile(ctx, int(conf.ContentFileId))
			if err != nil {
				return fmt.Errorf("biz.GetFile error: %w", err)
			}

			err = copyFile(path.Join(f.app.FileStorage.PubLfs.StoragePath, file.FilePath), fpath)
			if err != nil {
				return fmt.Errorf("copyFile error: %w", err)
			}
		} else {
			return fmt.Errorf("unknown content field")
		}
	}

	zipfile := confPackDir + ".zip"
	err = zipDir(zipfile, confPackDir)
	if err != nil {
		return fmt.Errorf("zip dir error: %w", err)
	}
	defer os.Remove(zipfile)

	zipBs, err := os.ReadFile(zipfile)
	if err != nil {
		return fmt.Errorf("os.ReadFile error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", url.QueryEscape(path.Base(zipfile))))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(zipBs)))
	w.Write(zipBs)

	return nil
}

func copyFile(srcFile string, dstFile string) error {
	fs, err := os.Open(srcFile)
	if err != nil {
		return fmt.Errorf("os.Open srcfile error: %w", err)
	}
	defer fs.Close()

	fd, err := os.OpenFile(dstFile, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("os.OpenFile error: %w", err)
	}
	defer fd.Close()

	_, err = io.Copy(fd, fs)
	if err != nil {
		return fmt.Errorf("io.Copy error: %w", err)
	}

	return nil
}

func zipDir(dst, src string) (err error) {
	dstabs, err := filepath.Abs(dst)
	if err != nil {
		return fmt.Errorf("filepath.abs dst error: %w", err)
	}

	srcabs, err := filepath.Abs(src)
	if err != nil {
		return fmt.Errorf("filepath.abs src error: %w", err)
	}

	fw, err := os.Create(dstabs)
	if err != nil {
		return fmt.Errorf("os.Create error: %w", err)
	}
	defer fw.Close()

	zw := zip.NewWriter(fw)
	defer zw.Close()

	dprefix := path.Dir(srcabs)

	return filepath.Walk(srcabs, func(path string, fi os.FileInfo, errBack error) (err error) {
		if errBack != nil {
			return errBack
		}

		fh, err := zip.FileInfoHeader(fi)
		if err != nil {
			return
		}

		fh.Name = strings.TrimPrefix(strings.TrimPrefix(path, dprefix), string(filepath.Separator))
		if fi.IsDir() {
			fh.Name += "/"
		}

		w, err := zw.CreateHeader(fh)
		if err != nil {
			return
		}

		if !fh.Mode().IsRegular() {
			return nil
		}

		fr, err := os.Open(path)
		if err != nil {
			return
		}
		defer fr.Close()

		_, err = io.Copy(w, fr)
		if err != nil {
			return
		}

		return nil
	})
}

func convmap(hmapFile string, utmTz int) ([]byte, error) {
	bs, err := os.ReadFile(hmapFile)
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile error: %w", err)
	}
	var mm hdmap.Map
	if err = proto.Unmarshal(bs, &mm); err != nil {
		if err = util.PrototextUnmarshal(bs, &mm); err != nil {
			return nil, fmt.Errorf("util.PrototextUnmarshal error: %w", err)
		}
	}

	fc := geojson.NewFeatureCollection()

	for i, lane := range mm.Lane {
		// 左边线
		lline := orb.LineString{}
		for _, point := range lane.GetLeftBoundary().Curve.Segment[0].GetLineSegment().Point {
			lat, lon, err := UTM.ToLatLon(*point.X, *point.Y, utmTz, "", true)
			if err != nil {
				return nil, fmt.Errorf("UTM.ToLatLon error1: %w", err)
			}

			lline = append(lline, orb.Point{lon, lat})
		}

		ft := geojson.NewFeature(lline)
		ft.Properties["name"] = "left line" + strconv.Itoa(i)
		ft.Properties["fill"] = "red"
		ft.Properties["fill-opacity"] = 0.5
		ft.Properties["stroke-width"] = 1
		fc.Features = append(fc.Features, ft)

		// 中线
		mline := orb.LineString{}
		for _, point := range lane.CentralCurve.Segment[0].GetLineSegment().Point {
			lat, lon, err := UTM.ToLatLon(*point.X, *point.Y, utmTz, "", true)
			if err != nil {
				return nil, fmt.Errorf("UTM.ToLatLon error2: %w", err)
			}

			mline = append(mline, orb.Point{lon, lat})
		}

		ft2 := geojson.NewFeature(mline)
		ft2.Properties["name"] = "center line" + strconv.Itoa(i)
		ft2.Properties["fill"] = "grey"
		ft2.Properties["fill-opacity"] = 0.5
		ft2.Properties["stroke-width"] = 1
		fc.Features = append(fc.Features, ft2)

		// 右边线
		rline := orb.LineString{}
		for _, point := range lane.GetRightBoundary().Curve.Segment[0].GetLineSegment().Point {
			lat, lon, err := UTM.ToLatLon(*point.X, *point.Y, utmTz, "", true)
			if err != nil {
				return nil, fmt.Errorf("UTM.ToLatLon error3: %w", err)
			}

			rline = append(rline, orb.Point{lon, lat})
		}

		ft3 := geojson.NewFeature(rline)
		ft3.Properties["name"] = "right line" + strconv.Itoa(i)
		ft3.Properties["fill"] = "red"
		ft3.Properties["fill-opacity"] = 0.5
		ft3.Properties["stroke-width"] = 1
		fc.Features = append(fc.Features, ft3)
	}

	bs, err = fc.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("fc.MarshalJSON error: %w", err)
	}

	return bs, nil
}

type DailyStatsRequest struct {
	ScenicAreaID int32 `json:"scenic_area_id,omitempty"`
}

func (f *FileDownloadService) DownloadDailyStats(ctx http.Context) error {
	sci := ctx.Query().Get("scenic_area_id")
	if sci == "" {
		return fmt.Errorf("param scenic_area_id is empty")
	}
	// body, err := io.ReadAll(ctx.Request().Body)
	// if err != nil {
	// 	return fmt.Errorf("io.ReadAll error: %w", err)
	// }

	// var req DailyStatsRequest
	// if err = json.Unmarshal(body, &req); err != nil {
	// 	return fmt.Errorf("json.Unmarshal body error: %w", err)
	// }

	scenicAreaID, err := strconv.Atoi(sci)
	if err != nil {
		return fmt.Errorf("strconv.Atoi error: %w", err)
	}

	scenicArea, err := f.biz.GetScenicArea(ctx, int(scenicAreaID))
	if err != nil {
		return fmt.Errorf("uc.GetScenicArea error: %w", err)
	}

	list, err := f.biz.GetDailyStats(ctx, scenicArea.ID)
	if err != nil {
		return fmt.Errorf("uc.GetDailyStats error: %w", err)
	}

	var datas []*DailyData
	for _, val := range list {
		datas = append(datas, &DailyData{
			Date:                 val.StatsTime,
			OrderAmount:          float64(val.OrderAmount) / 100,
			OrderCount:           val.OrderCountFinish,
			OrderDuration:        val.OrderDuration / 60,
			OrderDistance:        float64(val.OrderMileage / 1000),
			LoginUserCount:       val.UserCountLogin,
			OrderUserCount:       val.UserCountOrder,
			OperationCarCount:    val.CarCountOperation,
			OperationCarDuration: int(val.CarOperationNormalDuration),
		})
	}

	ef := excelize.NewFile()
	defer func() {
		if err := ef.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	ef.SetDocProps(&excelize.DocProperties{
		Language: "zh-CN",
	})

	index, err := makeSheet2("日报_汇总", ef, datas)
	if err != nil {
		return fmt.Errorf("make sheet error: %w", err)
	}

	ef.SetActiveSheet(index)

	tmpfile := path.Join(os.TempDir(), "dailystats_"+strconv.FormatInt(time.Now().UnixNano(), 10)+".xlsx")
	defer func() {
		os.Remove(tmpfile)
	}()

	if err := ef.SaveAs(tmpfile); err != nil {
		return fmt.Errorf("save file error: %w, file: %s", err, tmpfile)
	}

	excelBs, err := os.ReadFile(tmpfile)
	if err != nil {
		return fmt.Errorf("os.ReadFile error: %w", err)
	}

	w := ctx.Response()
	filename := fmt.Sprintf("运营日报_%s_%s", scenicArea.Name, time.Now().Format("20060102"))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename* = UTF-8''%s.xlsx", url.QueryEscape(filename)))
	w.Header().Set("Content-Type", "application/vnd.ms-excel")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(excelBs)))

	w.Write(excelBs)

	return nil
}

type DailyData struct {
	Date                 time.Time
	Col                  string
	OrderAmount          float64
	OrderCount           int
	OrderDuration        int
	OrderDistance        float64
	LoginUserCount       int
	OrderUserCount       int
	OperationCarCount    int
	OperationCarDuration int
}

func makeSheet2(sheet string, f *excelize.File, datas []*DailyData) (int, error) {
	for i, v := range datas {
		v.Col = convertToTitle(i + 4)
	}

	lastcf := datas[len(datas)-1].Col

	colorBlue := "#225686"
	colorWhite := "#FFFFFF"
	colorGold := "#FDE7DA"
	colorBlack := "#000000"
	bgGray := "#424040"

	index, err := f.NewSheet(sheet)
	if err != nil {
		return 0, fmt.Errorf("f.NewSheet error: %w", err)
	}

	f.SetSheetView(sheet, -1, &excelize.ViewOptions{
		ShowGridLines: util.ToPtr(false),
	})

	f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		XSplit:      3,
		YSplit:      11,
		TopLeftCell: "D12",
		ActivePane:  "bottomRight",
	})

	f.SetColWidth(sheet, "A", "A", 1.97)
	for _, row := range []int{1, 2, 3, 4, 5} {
		f.SetRowHeight(sheet, row, 17)
	}

	// 深灰色背景
	style, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
	})
	err = f.SetCellStyle(sheet, "A1", lastcf+"6", style)
	if err != nil {
		return 0, fmt.Errorf("f.SetCellStyle error: %w", err)
	}

	// 白色加粗
	styleWhiteBold, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{},
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font:   &excelize.Font{Bold: true, Color: colorWhite, Size: 11},
	})
	f.SetCellStr(sheet, "B3", "久游智行运营报表")
	f.SetCellStyle(sheet, "B3", "B3", styleWhiteBold)

	f.SetCellStr(sheet, "B4", time.Now().Format("2006年01月"))
	f.SetCellStyle(sheet, "B4", "B4", styleWhiteBold)

	// 白色斜体
	styleWhiteItalic, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{},
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font:   &excelize.Font{Italic: true, Color: colorWhite, Size: 10},
	})
	f.SetCellStr(sheet, "B6", "*数据源：后台运营管理系统")
	f.SetCellStyle(sheet, "B6", "B6", styleWhiteItalic)

	styleHead2, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true, Color: colorBlue, Size: 11, Family: "微软雅黑"},
		Border: []excelize.Border{{Type: "bottom", Color: colorBlack, Style: 6}},
	})

	// 一、订单情况
	f.SetCellStr(sheet, "B8", "一、订单情况")
	f.SetCellStyle(sheet, "B8", lastcf+"8", styleHead2)

	f.SetRowHeight(sheet, 9, 8)

	for _, i := range []int{0, 1, 2, 3, 4, 5, 6} {
		f.SetRowHeight(sheet, 10+i, 20)
	}

	f.MergeCell(sheet, "B10", "C10")
	f.MergeCell(sheet, "B11", "C11")
	f.MergeCell(sheet, "B12", "C12")
	f.MergeCell(sheet, "B13", "C13")
	f.MergeCell(sheet, "B14", "C14")
	f.MergeCell(sheet, "B15", "C15")
	f.MergeCell(sheet, "B16", "C16")

	styleHead2Date, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font: &excelize.Font{Color: colorWhite, Size: 10},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})

	dateFormat := "yyyy/m/d"
	styleHead2DateValue, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font: &excelize.Font{Color: colorWhite, Size: 10},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
		CustomNumFmt: &dateFormat,
	})

	styleHead2DateWeek, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font: &excelize.Font{Color: colorWhite, Size: 10},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
		CustomNumFmt: util.ToPtr("dddd"),
	})

	styleHead2DateWeekEnd, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{bgGray}, Shading: 0},
		Font: &excelize.Font{Color: colorGold, Size: 10},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
		CustomNumFmt: util.ToPtr("dddd"),
	})

	f.SetCellStr(sheet, "B10", "日期")
	f.SetCellStyle(sheet, "B10", "C11", styleHead2Date)
	f.SetCellStyle(sheet, "D10", lastcf+"10", styleHead2DateValue)
	f.SetCellStyle(sheet, "D11", lastcf+"11", styleHead2DateWeek)

	for _, data := range datas {
		f.SetCellValue(sheet, data.Col+"10", data.Date)
		if data.Date.Weekday() == time.Saturday || data.Date.Weekday() == time.Sunday {
			f.SetCellStyle(sheet, data.Col+"11", data.Col+"11", styleHead2DateWeekEnd)
		}
		f.SetCellFormula(sheet, data.Col+"11", "="+data.Col+"10")
	}

	// head3
	styleHead3, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Font:      &excelize.Font{Color: colorBlue, Size: 10, Family: "微软雅黑"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	f.SetCellStyle(sheet, "B12", "C16", styleHead3)
	f.SetCellStr(sheet, "B12", "累计订单额（元）")
	f.SetCellStr(sheet, "B13", "当日订单额（元）")
	f.SetCellStr(sheet, "B14", "累计订单笔数（个）")
	f.SetCellStr(sheet, "B15", "当日订单笔数（个）")
	f.SetCellStr(sheet, "B16", "当日笔单价（元）")

	styleHead3Value, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Font:      &excelize.Font{Color: colorBlue, Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		NumFmt:    1,
	})

	styleHead3ValueFloat, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Font:      &excelize.Font{Color: colorBlue, Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		NumFmt:    2,
	})
	f.SetCellStyle(sheet, "D12", lastcf+"13", styleHead3ValueFloat)
	f.SetCellStyle(sheet, "D14", lastcf+"16", styleHead3Value)

	// header3-value
	var lastCol string
	for i, data := range datas {
		if i == 0 {
			f.SetCellFloat(sheet, data.Col+"13", data.OrderAmount, 2, 64) // 当日订单金额
			f.SetCellFormula(sheet, data.Col+"12", "="+data.Col+"13")
			f.SetCellInt(sheet, data.Col+"15", int64(data.OrderCount)) // 当日订单数
			f.SetCellFormula(sheet, data.Col+"14", "="+data.Col+"15")
			f.SetCellFormula(sheet, data.Col+"16", "="+data.Col+"13/"+data.Col+"15")
		} else {
			f.SetCellFloat(sheet, data.Col+"13", data.OrderAmount, 2, 64)           // 当日订单金额
			f.SetCellFormula(sheet, data.Col+"12", "="+lastCol+"12+"+data.Col+"13") // 累积订单金额
			f.SetCellInt(sheet, data.Col+"15", int64(data.OrderCount))              // 当日订单数
			f.SetCellFormula(sheet, data.Col+"14", "="+lastCol+"14+"+data.Col+"15")
			f.SetCellFormula(sheet, data.Col+"16", "="+data.Col+"13/"+data.Col+"15")
		}
		lastCol = data.Col
	}

	// remark
	f.SetRowHeight(sheet, 17, 9.6)
	f.SetRowHeight(sheet, 19, 9.6)

	styleRemark, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Color: colorBlue, Size: 9},
		Alignment: &excelize.Alignment{Horizontal: "left"},
	})

	f.SetCellStyle(sheet, "B18", "B18", styleRemark)
	f.SetCellStr(sheet, "B18", "*笔单价=订单金额÷订单笔数")

	f.SetCellStr(sheet, "B20", "日期")
	f.MergeCell(sheet, "B20", "C20")
	f.SetCellStyle(sheet, "B20", "C20", styleHead2Date)
	f.SetCellStyle(sheet, "C20", lastcf+"20", styleHead2DateValue)

	f.SetCellValue(sheet, "D20", time.Now())

	for _, data := range datas {
		f.SetCellValue(sheet, data.Col+"20", data.Date)
	}

	for _, i := range []int{0, 1, 2, 3} {
		f.SetRowHeight(sheet, 21+i, 20)
	}

	f.SetCellStyle(sheet, "B21", "C24", styleHead3)
	f.SetCellStr(sheet, "B21", "订单时长（分钟）")
	f.SetCellStr(sheet, "B22", "笔均订单时长（分钟）")
	f.SetCellStr(sheet, "B23", "订单距离（公里）")
	f.SetCellStr(sheet, "B24", "笔均订单距离（公里）")

	f.SetCellStyle(sheet, "D21", lastcf+"22", styleHead3Value)
	f.SetCellStyle(sheet, "D23", lastcf+"24", styleHead3ValueFloat)

	for i, data := range datas {
		col := data.Col
		if i == 0 {
			f.SetCellInt(sheet, col+"21", int64(data.OrderDuration))
			f.SetCellFormula(sheet, col+"22", "="+col+"21/"+col+"15")
			f.SetCellFloat(sheet, col+"23", data.OrderDistance, 2, 32)
			f.SetCellFormula(sheet, col+"24", "="+col+"23/"+col+"15")
		} else {
			f.SetCellInt(sheet, col+"21", int64(data.OrderDuration))
			f.SetCellFormula(sheet, col+"22", "="+col+"21/"+col+"15")
			f.SetCellFloat(sheet, col+"23", data.OrderDistance, 2, 32)
			f.SetCellFormula(sheet, col+"24", "="+col+"23/"+col+"15")
		}
	}

	// 二、用户情况
	f.SetCellStr(sheet, "B27", "二、用户情况")
	f.SetCellStyle(sheet, "B27", lastcf+"27", styleHead2)

	f.SetRowHeight(sheet, 28, 8)

	f.MergeCell(sheet, "B29", "C29")
	f.MergeCell(sheet, "B30", "C30")
	f.MergeCell(sheet, "B31", "C31")
	f.MergeCell(sheet, "B32", "C32")
	f.MergeCell(sheet, "B33", "C33")

	for _, i := range []int{0, 1, 2, 3, 4} {
		f.SetRowHeight(sheet, 29+i, 20)
	}

	f.SetCellStyle(sheet, "B29", "C29", styleHead2Date)
	f.SetCellStyle(sheet, "D29", lastcf+"29", styleHead2DateValue)
	f.SetCellStr(sheet, "B29", "日期")

	f.SetCellValue(sheet, "D29", time.Now())
	for _, data := range datas {
		f.SetCellValue(sheet, data.Col+"29", data.Date)
	}

	f.SetCellStyle(sheet, "B30", "C33", styleHead3)
	f.SetCellStr(sheet, "B30", "累计用户数（个）")
	f.SetCellStr(sheet, "B31", "当日登录用户数（个）")
	f.SetCellStr(sheet, "B32", "累计下单用户数（个）")
	f.SetCellStr(sheet, "B33", "当日登录且下单用户数（个）")

	f.SetCellStyle(sheet, "D30", lastcf+"33", styleHead3Value)
	for i, data := range datas {
		col := data.Col
		if i == 0 {
			f.SetCellInt(sheet, col+"31", int64(data.LoginUserCount))
			f.SetCellFormula(sheet, col+"30", "="+col+"31")
			f.SetCellInt(sheet, col+"33", int64(data.OrderUserCount))
			f.SetCellFormula(sheet, col+"32", "="+col+"33")
		} else {
			f.SetCellInt(sheet, col+"31", int64(data.LoginUserCount))
			f.SetCellFormula(sheet, col+"30", "="+lastCol+"30+"+col+"31")
			f.SetCellInt(sheet, col+"33", int64(data.OrderUserCount))
			f.SetCellFormula(sheet, col+"32", "="+lastCol+"32+"+col+"33")
		}
		lastCol = col
	}

	f.SetRowHeight(sheet, 34, 9.6)
	f.SetRowHeight(sheet, 35, 9.6)

	f.MergeCell(sheet, "B36", "C36")
	f.MergeCell(sheet, "B37", "C37")

	f.SetCellStyle(sheet, "B36", "C36", styleHead2Date)
	f.SetCellStyle(sheet, "D36", lastcf+"36", styleHead2DateValue)
	f.SetCellStr(sheet, "B36", "日期")

	for _, data := range datas {
		f.SetCellValue(sheet, data.Col+"36", data.Date)
	}
	f.SetCellStyle(sheet, "B37", "C37", styleHead3)
	f.SetCellStr(sheet, "B37", "当日转化率")

	styleHead3ValuePercent, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Font:      &excelize.Font{Color: colorBlue, Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		NumFmt:    10,
	})

	f.SetCellStyle(sheet, "D37", lastcf+"37", styleHead3ValuePercent)
	for _, data := range datas {
		f.SetCellFormula(sheet, data.Col+"37", "="+data.Col+"33/"+data.Col+"31")
	}

	f.SetCellStyle(sheet, "B39", "B39", styleRemark)
	f.SetCellStr(sheet, "B39", "*当日转化率：当日登录且下单用户数÷当日登录用户数")

	// 三、车辆情况
	f.SetCellStr(sheet, "B41", "三、车辆情况")
	f.SetCellStyle(sheet, "B41", lastcf+"41", styleHead2)

	f.SetRowHeight(sheet, 42, 8)

	f.MergeCell(sheet, "B43", "C43")
	f.MergeCell(sheet, "B44", "C44")
	f.MergeCell(sheet, "B45", "C45")
	f.MergeCell(sheet, "B46", "C46")
	f.MergeCell(sheet, "B47", "C47")

	for _, i := range []int{0, 1, 2, 3, 4} {
		f.SetRowHeight(sheet, 43+i, 20)
	}

	f.SetCellStyle(sheet, "B43", "C43", styleHead2Date)
	f.SetCellStyle(sheet, "D43", lastcf+"43", styleHead2DateValue)
	f.SetCellStr(sheet, "B43", "日期")

	for _, data := range datas {
		f.SetCellValue(sheet, data.Col+"43", data.Date)
	}
	f.SetCellStyle(sheet, "B44", "C47", styleHead3)
	f.SetCellStr(sheet, "B44", "运营车辆数（辆）")
	f.SetCellStr(sheet, "B45", "运营时长（分钟）")
	f.SetCellStr(sheet, "B46", "订单时长（分钟）")
	f.SetCellStr(sheet, "B47", "单车使用率")

	styleHead3ValuePercentZero, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: colorBlack, Style: 1},
			{Type: "top", Color: colorBlack, Style: 1},
			{Type: "right", Color: colorBlack, Style: 1},
			{Type: "bottom", Color: colorBlack, Style: 1},
		},
		Font:      &excelize.Font{Color: colorBlue, Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		NumFmt:    9,
	})

	f.SetCellStyle(sheet, "D44", lastcf+"46", styleHead3Value)
	f.SetCellStyle(sheet, "D47", lastcf+"47", styleHead3ValuePercentZero)
	for _, data := range datas {
		col := data.Col
		f.SetCellInt(sheet, col+"44", int64(data.OperationCarCount))
		f.SetCellInt(sheet, col+"45", int64(data.OperationCarDuration/60))
		f.SetCellFormula(sheet, col+"46", "="+col+"21")
		f.SetCellFormula(sheet, col+"47", "="+col+"46/"+col+"45")
	}

	f.SetCellStyle(sheet, "B49", "B50", styleRemark)
	f.SetCellStr(sheet, "B49", "*运营时长：指漫游车当天从开始运营到结束运营的时间")
	f.SetCellStr(sheet, "B50", "*单车使用率：订单时长÷车辆运营时长")

	return index, nil
}

func convertToTitle(n int) string {
	result := ""
	for n > 0 {
		m := n % 26
		if m == 0 {
			m = 26
			n -= 1
		}
		n = n / 26
		result = string(m+64) + result
	}
	return result
}
