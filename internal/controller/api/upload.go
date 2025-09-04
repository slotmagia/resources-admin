package api

import (
	upload "client-app/internal/api/v1/upload"
	"client-app/internal/service"
	"context"
)

// 文件上传控制器
type cUpload struct{}

func Upload() *cUpload {
	return &cUpload{}
}

// Config 获取上传配置
func (c *cUpload) Config(ctx context.Context, req *upload.ConfigReq) (res *upload.ConfigRes, err error) {
	config, err := service.Upload().GetUploadConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &upload.ConfigRes{
		Config: config,
	}, nil
}

// Init 初始化上传
func (c *cUpload) Init(ctx context.Context, req *upload.InitReq) (res *upload.InitRes, err error) {
	uploadModel, err := service.Upload().InitUpload(ctx, &req.InitUploadInp)
	if err != nil {
		return nil, err
	}

	return &upload.InitRes{
		Upload:  uploadModel,
		Message: "上传初始化成功",
	}, nil
}

// Chunk 上传文件分块
func (c *cUpload) Chunk(ctx context.Context, req *upload.ChunkReq) (res *upload.ChunkRes, err error) {
	chunkSize, progress, err := service.Upload().UploadChunk(ctx, req.UploadId, req.ChunkIndex, &req.ChunkUploadInp)
	if err != nil {
		return nil, err
	}

	return &upload.ChunkRes{
		UploadId:   req.UploadId,
		ChunkIndex: req.ChunkIndex,
		ChunkSize:  chunkSize,
		Uploaded:   true,
		Progress:   progress,
	}, nil
}

// Complete 完成上传
func (c *cUpload) Complete(ctx context.Context, req *upload.CompleteReq) (res *upload.CompleteRes, err error) {
	file, err := service.Upload().CompleteUpload(ctx, req.UploadId, &req.CompleteUploadInp)
	if err != nil {
		return nil, err
	}

	return &upload.CompleteRes{
		File:    file,
		Message: "文件上传完成",
	}, nil
}

// Progress 获取上传进度
func (c *cUpload) Progress(ctx context.Context, req *upload.ProgressReq) (res *upload.ProgressRes, err error) {
	progress, err := service.Upload().GetUploadProgress(ctx, req.UploadId)
	if err != nil {
		return nil, err
	}

	return &upload.ProgressRes{
		Progress: progress,
	}, nil
}
