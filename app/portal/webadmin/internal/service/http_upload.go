package service

import (
	"grmicro/app/portal/webadmin/internal/biz"
	"io"

	"encoding/json"
	"fmt"
	"path"
	"strconv"

	conf "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/grpcc"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
)

const (
	UploadFilePath = "/supermanage/file/upload1"
)

type FileUploadService struct {
	conf   *conf.App
	biz    *biz.AdminBiz
	logger *log.Helper
	svccli grpcc.IClient
}

func NewFileUploadService(conf *conf.App, svccli grpcc.IClient, biz *biz.AdminBiz, logger log.Logger) *FileUploadService {
	return &FileUploadService{
		conf:   conf,
		biz:    biz,
		svccli: svccli,
		logger: log.NewHelper(logger),
	}
}

func (f *FileUploadService) RegisterFileRoute(srv *http.Server) {
	route := srv.Route("/")

	// 系统日志
	route.POST(UploadFilePath, f.UploadFile)
}

// 上传文件
func (f *FileUploadService) UploadFile(ctx http.Context) error {

	request := ctx.Request()
	formFile, fileHeader, err := request.FormFile("fileData")
	if err != nil {
		return err
	}

	fileBs, err := io.ReadAll(formFile)
	if err != nil {
		formFile.Close()
		return fmt.Errorf("io.ReadAll error: %w", err)
	}
	formFile.Close()

	if len(fileBs) == 0 {
		return fmt.Errorf("no file upload")
	}

	scenicAreaID, err := strconv.Atoi(request.FormValue("scenicAreaID"))
	if err != nil {
		return fmt.Errorf("scenicAreaID must number")

	} else if scenicAreaID < 0 {
		return fmt.Errorf("scenicAreaID must gte 0")
	}

	fileType, err := strconv.Atoi(request.FormValue("fileType"))
	if err != nil {
		return fmt.Errorf("fileType must number")

	} else if fileType < 0 {
		return fmt.Errorf("fileType must gte 0")
	}

	fileCategory, err := strconv.Atoi(request.FormValue("fileCategory"))
	if err != nil {
		return fmt.Errorf("fileCategory must number")

	} else if fileCategory < 0 {
		return fmt.Errorf("fileCategory must gte 0")
	}

	fileSuffix := path.Ext(fileHeader.Filename)
	if len(fileSuffix) == 0 {
		fileSuffix = request.FormValue("fileSuffix")
		if len(fileSuffix) == 0 {
			return fmt.Errorf("fileSuffix can't empty")
		}
	}

	mimeType := request.FormValue("mimeType")

	file, err := f.svccli.FileStorageGrpc().SaveFile(ctx, &fileV1.SaveFileRequest{
		ScenicAreaId: int32(scenicAreaID),
		Group:        "assets",
		FileType:     int32(fileType),
		FileCategory: int32(fileCategory),
		FileSuffix:   fileSuffix,
		MimeType:     mimeType,
		FileData:     fileBs, //formFile,
		StorageType:  int32(fieldtype.StorageType_Local),
	})
	if err != nil {
		return fmt.Errorf("fileBiz.SaveFile error: %w", err)
	}

	res := UploadFileReply{
		Code:    200,
		Message: "ok",
		File: File{
			ID:  int(file.Id),
			Url: file.DownloadUrl,
		},
	}
	respBs, err := json.Marshal(&res)
	if err != nil {
		return fmt.Errorf("json.Marshal error: %w", err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Type", "application/json")
	w.Write(respBs)

	return nil
}

type File struct {
	ID  int    `json:"id,omitempty"`
	Url string `json:"url,omitempty"`
}
type UploadFileReply struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	File    File   `json:"file,omitempty"`
}
