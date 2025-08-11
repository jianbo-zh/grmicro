package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strconv"

	"grmicro/app/micro/filestorage/internal/biz"

	"grmicro/pkg/data/database/fieldtype"

	confV1 "grmicro/pkg/pb/config/v1"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"

	fileV1 "grmicro/pkg/pb/micro/filestorage/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
)

type FileStorageService struct {
	fileV1.UnimplementedFileStorageServer

	app *confV1.App
	biz *biz.FileStorageBiz
	log *log.Helper
}

func NewFileStorageService(app *confV1.App, biz *biz.FileStorageBiz, logger log.Logger) *FileStorageService {
	return &FileStorageService{
		app: app,
		biz: biz,
		log: log.NewHelper(logger),
	}
}

func (s *FileStorageService) SaveFile(ctx context.Context, req *fileV1.SaveFileRequest) (*fileV1.File, error) {
	file, err := s.biz.SaveFile(ctx, &biz.SaveFile{
		ScenicAreaID: int(req.ScenicAreaId),
		CreatorID:    int(req.CreatorId),
		Group:        req.Group,
		FileType:     fieldtype.FileType(req.FileType),
		FileCategory: fieldtype.FileCategory(req.FileCategory),
		FileSuffix:   req.FileSuffix,
		MimeType:     req.MimeType,
		FileData:     req.FileData,
		StorageType:  int(req.StorageType),
	})
	if err != nil {
		return nil, errc.ToHttpServiceError(err)
	}

	return &fileV1.File{
		Id:           int32(file.ID),
		CreatorId:    int32(file.CreatorID),
		ScenicAreaId: int32(file.ScenicAreaID),
		FileCategory: int32(file.FileCategory),
		FileType:     int32(file.FileType),
		FileSha1:     file.FileSha1,
		FilePath:     file.FilePath,
		MimeType:     file.MimeType,
		FileSuffix:   file.FileSuffix,
		DownloadUrl:  file.DownloadUrl,
		Url:          file.DownloadUrl,
		CreateTime:   timestamppb.New(file.CreateTime),
		UpdateTime:   timestamppb.New(file.UpdateTime),
	}, nil
}

func (s *FileStorageService) GetFile(ctx context.Context, req *fileV1.GetFileRequest) (*fileV1.File, error) {
	file, err := s.biz.GetFile(ctx, int(req.FileId))
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &fileV1.File{
		Id:           int32(file.ID),
		CreatorId:    int32(file.CreatorID),
		ScenicAreaId: int32(file.ScenicAreaID),
		FileCategory: int32(file.FileCategory),
		FileType:     int32(file.FileType),
		FileSha1:     file.FileSha1,
		FilePath:     file.FilePath,
		MimeType:     file.MimeType,
		FileSuffix:   file.FileSuffix,
		DownloadUrl:  file.DownloadUrl,
		Url:          file.DownloadUrl,
		CreateTime:   timestamppb.New(file.CreateTime),
		UpdateTime:   timestamppb.New(file.UpdateTime),
	}, nil
}

func (s *FileStorageService) GetFileData(ctx context.Context, req *fileV1.GetFileDataRequest) (*fileV1.GetFileDataReply, error) {
	bs, err := s.biz.GetFileData(ctx, int(req.FileId))
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	return &fileV1.GetFileDataReply{
		Data: bs,
	}, nil
}

func (s *FileStorageService) GetFiles(ctx context.Context, req *fileV1.GetFilesRequest) (*fileV1.GetFilesReply, error) {
	files, err := s.biz.GetFiles(ctx, util.IntSlice(req.FileIds))
	if err != nil {
		return nil, errc.ToGrpcServiceError(err)
	}

	var list []*fileV1.File
	for _, file := range files {
		list = append(list, &fileV1.File{
			Id:           int32(file.ID),
			CreatorId:    int32(file.CreatorID),
			ScenicAreaId: int32(file.ScenicAreaID),
			FileCategory: int32(file.FileCategory),
			FileType:     int32(file.FileType),
			FileSha1:     file.FileSha1,
			FilePath:     file.FilePath,
			MimeType:     file.MimeType,
			FileSuffix:   file.FileSuffix,
			DownloadUrl:  file.DownloadUrl,
			Url:          file.DownloadUrl,
			CreateTime:   timestamppb.New(file.CreateTime),
			UpdateTime:   timestamppb.New(file.UpdateTime),
		})
	}

	return &fileV1.GetFilesReply{
		Files: list,
	}, nil
}

func (f *FileStorageService) RegisterFileRoute(srv *http.Server) {
	route := srv.Route("/")

	route.POST("/filestorage/file/upload-form", f.UploadFileForm)
}

func (f *FileStorageService) UploadFile(ctx context.Context, req *fileV1.UploadFileRequest) (*fileV1.UploadFileReply, error) {
	return nil, fmt.Errorf("use /filestorage/file/upload-form")
}

// UploadFileForm 表单上传文件
func (f *FileStorageService) UploadFileForm(ctx http.Context) error {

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

	file, err := f.biz.SaveFile(ctx, &biz.SaveFile{
		StorageType:  int(fieldtype.StorageType_Local),
		ScenicAreaID: scenicAreaID,
		CreatorID:    0,
		Group:        "assets",
		FileType:     fieldtype.FileType(fileType),
		FileCategory: fieldtype.FileCategory(fileCategory),
		FileSuffix:   fileSuffix,
		MimeType:     mimeType,
		FileData:     fileBs,
	})
	if err != nil {
		return fmt.Errorf("biz.SaveFile error: %w", err)
	}

	res := &fileV1.UploadFileReply{
		Code:    200,
		Message: "ok",
		File: &fileV1.File{
			Id:           int32(file.ID),
			CreatorId:    0,
			ScenicAreaId: int32(file.ScenicAreaID),
			FileCategory: int32(file.FileCategory),
			FileType:     int32(file.FileType),
			FileSha1:     file.FileSha1,
			FilePath:     file.FilePath,
			MimeType:     file.MimeType,
			FileSuffix:   file.FileSuffix,
			DownloadUrl:  file.DownloadUrl,
			Url:          file.DownloadUrl,
			CreateTime:   timestamppb.New(file.CreateTime),
			UpdateTime:   timestamppb.New(file.UpdateTime),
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
