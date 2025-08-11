package biz

import (
	"bytes"
	"context"
	"crypto/sha1"
	"fmt"
	"grmicro/app/micro/filestorage/internal/repo"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldtype"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"

	confV1 "grmicro/pkg/pb/config/v1"
)

// 文件存储业务逻辑

type FileStorageBiz struct {
	appConf *confV1.App
	ossConf *confV1.Infra_Oss

	log *log.Helper

	ossCli *oss.Client

	pubOssStorage *confV1.App_FileStorage_OssStorage
	otaOssStorage *confV1.App_FileStorage_OssStorage

	localStorage *confV1.App_FileStorage_LfsStorage
	repo         repo.IFile
}

func NewFileStorageBiz(infra *confV1.Infra, appConf *confV1.App, repo repo.IFile, logger log.Logger) *FileStorageBiz {

	log := log.NewHelper(logger)

	ossConf := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider(infra.Oss.AccessKeyId, infra.Oss.AccessKeySecret)).
		WithRegion(infra.Oss.Region)

	log.Infof("init oss client, accessKeyId: %s, accessKeySecret: %s, region: %s", infra.Oss.AccessKeyId, infra.Oss.AccessKeySecret, infra.Oss.Region)

	return &FileStorageBiz{
		appConf:       appConf,
		ossConf:       infra.Oss,
		ossCli:        oss.NewClient(ossConf),
		pubOssStorage: appConf.FileStorage.PubOss,
		otaOssStorage: appConf.FileStorage.OtaOss,
		localStorage:  appConf.FileStorage.PubLfs,
		repo:          repo,
		log:           log,
	}
}

type SaveFile struct {
	StorageType  int
	ScenicAreaID int
	CreatorID    int
	Group        string // 分组 （asserts）
	FileType     fieldtype.FileType
	FileCategory fieldtype.FileCategory
	FileSuffix   string
	MimeType     string
	FileData     []byte
}

func (biz *FileStorageBiz) SaveFile(ctx context.Context, req *SaveFile) (*ent.File, error) {
	switch req.StorageType {

	case int(fieldtype.StorageType_OSS):
		return biz.saveFileOSS(ctx, req)

	case int(fieldtype.StorageType_Local):
		return biz.saveFileLocal(ctx, req)

	default:
		return nil, fmt.Errorf("unknown storage type %d", req.StorageType)
	}
}

func (biz *FileStorageBiz) saveFileLocal(ctx context.Context, req *SaveFile) (*ent.File, error) {
	tmpfile := filepath.Join(
		biz.localStorage.StoragePath, "tmp",
		strconv.FormatInt(time.Now().UnixMilli(), 10)+req.FileSuffix,
	)

	if _, err := os.Stat(tmpfile); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("os.Stat error: %w", err)
		}

		tmpdir := filepath.Dir(tmpfile)
		if _, err := os.Stat(tmpdir); err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("os.Stat error: %w", err)
			}
			if err = os.MkdirAll(tmpdir, 0755); err != nil {
				return nil, fmt.Errorf("os.MkdirAll error: %w", err)
			}
		}
	} else {
		// todo: 考虑uuid代替时间戳
		return nil, fmt.Errorf("tmp dir unavailable")
	}

	ofile, err := os.Create(tmpfile)
	if err != nil {
		return nil, fmt.Errorf("os.Create error: %w", err)
	}

	sha1hash := sha1.New()
	mwriter := io.MultiWriter(sha1hash, ofile)

	n, err := io.Copy(mwriter, bytes.NewReader(req.FileData))
	if err != nil {
		return nil, fmt.Errorf("io.Copy error: %w", err)

	} else if n == 0 {
		return nil, fmt.Errorf("file is empty")
	}

	fileSha1 := fmt.Sprintf("%x", sha1hash.Sum(nil))

	savefile := filepath.Join(
		biz.localStorage.StoragePath,
		req.Group,
		fmt.Sprintf("%d_%d_%d", req.ScenicAreaID, req.FileType, req.FileCategory),
		fmt.Sprintf("%s%s", fileSha1, req.FileSuffix),
	)

	if _, err := os.Stat(savefile); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("os.Stat error: %w", err)
		}

		savedir := filepath.Dir(savefile)
		if _, err := os.Stat(savedir); err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("os.Stat error: %w", err)
			}
			if err = os.MkdirAll(savedir, 0755); err != nil {
				return nil, fmt.Errorf("os.MkdirAll error: %w", err)
			}
		}
	}

	if err = os.Rename(tmpfile, savefile); err != nil {
		return nil, fmt.Errorf("os.Rename error: %w", err)
	}

	relativePath := strings.TrimPrefix(savefile, filepath.Join(biz.localStorage.StoragePath))

	file, err := biz.repo.CreateFile(ctx, &ent.File{
		ScenicAreaID: req.ScenicAreaID,
		CreatorID:    req.CreatorID,
		FileCategory: int(req.FileCategory),
		FileType:     int(req.FileType),
		FileSha1:     fileSha1,
		FilePath:     relativePath,
		MimeType:     req.MimeType,
		FileSuffix:   req.FileSuffix,
	})

	file.DownloadUrl = biz.downloadUrl(file.FilePath)
	return file, nil
}

func (biz *FileStorageBiz) saveFileOSS(ctx context.Context, req *SaveFile) (*ent.File, error) {

	var (
		fileKey  string
		filePath string
		result   *oss.PutObjectResult
		err      error
	)

	fileSha1 := fmt.Sprintf("%x", sha1.Sum(req.FileData))
	switch req.FileCategory {
	case fieldtype.FileCategory_Map:
		// 地图清单文件
		fileKey = "park_manifest/" + biz.buildOssFileKey(req.ScenicAreaID, req.FileCategory, fileSha1, req.FileSuffix)
		filePath = biz.buildOssFilePath(biz.otaOssStorage.Bucket, fileKey)
		result, err = biz.ossCli.PutObject(ctx, &oss.PutObjectRequest{
			Bucket: oss.Ptr(biz.otaOssStorage.Bucket),
			Key:    oss.Ptr(fileKey),
			Body:   bytes.NewReader(req.FileData),
		})
	default:
		// other
		fileKey = biz.buildOssFileKey(req.ScenicAreaID, req.FileCategory, fileSha1, req.FileSuffix)
		filePath = biz.buildOssFilePath(biz.pubOssStorage.Bucket, fileKey)
		result, err = biz.ossCli.PutObject(ctx, &oss.PutObjectRequest{
			Bucket: oss.Ptr(biz.pubOssStorage.Bucket),
			Key:    oss.Ptr(fileKey),
			Body:   bytes.NewReader(req.FileData),
		})
	}

	biz.log.Debugf("saveFileOSS, fileKey: %s, filePath: %s, result: %v, err: %v", fileKey, filePath, result, err)

	if err != nil {
		return nil, fmt.Errorf("client.PutObject error: %w", err)

	} else if result.StatusCode != 200 {
		return nil, fmt.Errorf("client.PutObject error: status %d %s", result.StatusCode, result.Status)
	}

	file, err := biz.repo.CreateFile(ctx, &ent.File{
		ScenicAreaID: req.ScenicAreaID,
		CreatorID:    req.CreatorID,
		FileCategory: int(req.FileCategory),
		FileType:     int(req.FileType),
		FileSha1:     fileSha1,
		FilePath:     filePath,
		MimeType:     req.MimeType,
		FileSuffix:   req.FileSuffix,
	})
	if err != nil {
		return nil, fmt.Errorf("repo.CreateFile error: %w", err)
	}

	file.DownloadUrl = biz.downloadUrl(file.FilePath)
	return file, nil
}

// DownloadUrl 下载链接
func (biz *FileStorageBiz) downloadUrl(filePath string) string {
	if strings.HasPrefix(filePath, "oss://") {
		u, err := url.Parse(filePath)
		if err != nil {
			return ""
		}

		hostParts := strings.Split(u.Host, ".")
		if len(hostParts) < 2 {
			return ""
		}

		result, err := biz.ossCli.Presign(context.TODO(), &oss.GetObjectRequest{
			Bucket: oss.Ptr(hostParts[0]),
			Key:    oss.Ptr(strings.TrimPrefix(u.Path, "/")),
		}, oss.PresignExpires(24*time.Hour))
		if err != nil {
			return ""
		}

		return result.URL
	}

	url, err := url.JoinPath(biz.localStorage.StaticResourceUrl, filePath)
	if err != nil {
		return ""
	}
	return url
}

// FullPath 存储文件
func (biz *FileStorageBiz) fullPath(filePath string) string {
	return filepath.Join(biz.localStorage.StoragePath, filePath)
}

// GetFile 获取文件
func (biz *FileStorageBiz) GetFile(ctx context.Context, fileID int) (*ent.File, error) {
	file, err := biz.repo.GetFile(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFile error: %w", err)
	}

	file.DownloadUrl = biz.downloadUrl(file.FilePath)
	return file, nil
}

// GetFileData 获取文件
func (biz *FileStorageBiz) GetFileData(ctx context.Context, fileID int) ([]byte, error) {
	file, err := biz.repo.GetFile(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFile error: %w", err)
	}

	bs, err := os.ReadFile(biz.fullPath(file.FilePath))
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile error: %w", err)
	}

	return bs, nil
}

// GetFile 获取文件
func (biz *FileStorageBiz) GetFiles(ctx context.Context, fileIDs []int) ([]*ent.File, error) {
	files, err := biz.repo.GetFiles(ctx, fileIDs)
	if err != nil {
		return nil, fmt.Errorf("repo.GetFiles error: %w", err)
	}
	for _, file := range files {
		file.DownloadUrl = biz.downloadUrl(file.FilePath)
	}

	return files, nil
}

func (biz *FileStorageBiz) buildOssFileKey(scenicAreaID int, fileCategory fieldtype.FileCategory, fileSha1, fileSuffix string) string {
	return fmt.Sprintf("park%d/%s/%s%s", scenicAreaID, fileCategory.String(), fileSha1, fileSuffix)
}

func (biz *FileStorageBiz) buildOssFilePath(bucket, ossFileKey string) string {
	return fmt.Sprintf("oss://%s.oss-%s.aliyuncs.com/%s", bucket, biz.ossConf.Region, ossFileKey)
}

func (biz *FileStorageBiz) parseOssFilePath(ossFilePath string) (region, bucket, fileKey string, err error) {
	if !strings.HasPrefix(ossFilePath, "oss://") {
		return "", "", "", fmt.Errorf("invalid oss file path: %s", ossFilePath)
	}

	u, err := url.Parse(ossFilePath)
	if err != nil {
		return "", "", "", fmt.Errorf("url.Parse error: %w", err)
	}

	hostParts := strings.Split(u.Host, ".")
	if len(hostParts) < 2 {
		return "", "", "", fmt.Errorf("invalid oss file path: %s", ossFilePath)
	}

	bucket = hostParts[0]
	region = hostParts[1]
	fileKey = strings.TrimPrefix(u.Path, "/")

	return region, bucket, fileKey, nil
}
