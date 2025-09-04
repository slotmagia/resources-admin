package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IUpload interface {
	// 上传配置
	GetUploadConfig(ctx context.Context) (config *sysout.UploadConfigModel, err error)

	// 上传管理
	InitUpload(ctx context.Context, in *sysin.InitUploadInp) (upload *sysout.UploadModel, err error)
	UploadChunk(ctx context.Context, uploadId string, chunkIndex int, in *sysin.ChunkUploadInp) (chunkSize int64, progress *sysout.UploadProgressModel, err error)
	CompleteUpload(ctx context.Context, uploadId string, in *sysin.CompleteUploadInp) (file *sysout.UploadedFileModel, err error)
	CancelUpload(ctx context.Context, uploadId string) (err error)

	// 进度和状态
	GetUploadProgress(ctx context.Context, uploadId string) (progress *sysout.UploadProgressModel, err error)
	RetryUpload(ctx context.Context, uploadId string, in *sysin.RetryUploadInp) (retryModel *sysout.RetryUploadModel, err error)

	// 文件管理
	GetFileList(ctx context.Context, in *sysin.FileListInp) (files *sysout.FileListModel, err error)
	DeleteFile(ctx context.Context, fileId string) (err error)

	// 预签名URL
	GeneratePresignedUrl(ctx context.Context, in *sysin.PresignedUrlInp) (presignedUrl *sysout.PresignedUrlModel, err error)
}

var serviceUpload IUpload

func Upload() IUpload {
	return serviceUpload
}

func RegisterUpload(i IUpload) {
	serviceUpload = i
}
