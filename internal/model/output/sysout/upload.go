package sysout

import (
	"client-app/internal/model/entity"
	"fmt"
)

// UploadConfigModel 上传配置模型
type UploadConfigModel struct {
	MaxFileSize       int64    `json:"max_file_size"`      // 最大文件大小
	MaxFiles          int      `json:"max_files"`          // 最大文件数量
	AllowedTypes      []string `json:"allowed_types"`      // 允许的文件类型
	AllowedExtensions []string `json:"allowed_extensions"` // 允许的文件扩展名
	ChunkSize         int64    `json:"chunk_size"`         // 分块大小
	UploadUrl         string   `json:"upload_url"`         // 上传URL
	CdnUrl            string   `json:"cdn_url"`            // CDN URL
}

// UploadModel 上传任务模型
type UploadModel struct {
	Id          int64               `json:"id"`
	UploadToken string              `json:"upload_token"`
	FileName    string              `json:"file_name"`
	FileSize    int64               `json:"file_size"`
	FileType    string              `json:"file_type"`
	FileMd5     string              `json:"file_md5,omitempty"`
	Status      string              `json:"status"`
	Purpose     string              `json:"purpose"`
	Chunks      []*UploadChunkModel `json:"chunks"`
	TotalChunks int                 `json:"total_chunks"`
	Metadata    interface{}         `json:"metadata,omitempty"`
	ExpiresAt   string              `json:"expires_at"`
	CreatedAt   string              `json:"created_at"`
}

// UploadChunkModel 上传分块模型
type UploadChunkModel struct {
	Index     int    `json:"index"`
	Start     int64  `json:"start"`
	End       int64  `json:"end"`
	Size      int64  `json:"size"`
	UploadUrl string `json:"upload_url"`
	Status    string `json:"status,omitempty"`
	Md5       string `json:"md5,omitempty"`
}

// UploadProgressModel 上传进度模型
type UploadProgressModel struct {
	UploadId       int64   `json:"upload_id"`
	Status         string  `json:"status"`
	UploadedChunks int     `json:"uploaded_chunks"`
	TotalChunks    int     `json:"total_chunks"`
	UploadedSize   int64   `json:"uploaded_size"`
	TotalSize      int64   `json:"total_size"`
	Percentage     float64 `json:"percentage"`
	Speed          int64   `json:"speed,omitempty"`
	RemainingTime  int64   `json:"remaining_time,omitempty"`
	StartedAt      string  `json:"started_at,omitempty"`
	LastChunkAt    string  `json:"last_chunk_at,omitempty"`
	FailedChunks   []int   `json:"failed_chunks"`
	RetryCount     int     `json:"retry_count"`
}

// UploadedFileModel 已上传文件模型
type UploadedFileModel struct {
	Id           int64       `json:"id"`
	UploadId     int64       `json:"upload_id,omitempty"`
	FileName     string      `json:"file_name"`
	OriginalName string      `json:"original_name"`
	FileSize     int64       `json:"file_size"`
	FileType     string      `json:"file_type"`
	FileMd5      string      `json:"file_md5"`
	Url          string      `json:"url"`
	ThumbnailUrl string      `json:"thumbnail_url,omitempty"`
	Status       string      `json:"status"`
	Purpose      string      `json:"purpose"`
	Metadata     interface{} `json:"metadata,omitempty"`
	CreatedAt    string      `json:"created_at"`
	CompletedAt  string      `json:"completed_at,omitempty"`
}

// FileListModel 文件列表模型
type FileListModel struct {
	Files      []*UploadedFileModel `json:"files"`
	Pagination *PaginationModel     `json:"pagination"`
	Statistics *FileStatisticsModel `json:"statistics"`
}

// FileStatisticsModel 文件统计模型
type FileStatisticsModel struct {
	TotalFiles      int   `json:"total_files"`
	TotalSize       int64 `json:"total_size"`
	CompletedFiles  int   `json:"completed_files"`
	FailedFiles     int   `json:"failed_files"`
	ProcessingFiles int   `json:"processing_files"`
}

// PresignedUrlModel 预签名URL模型
type PresignedUrlModel struct {
	UploadUrl string                 `json:"upload_url"`
	FileUrl   string                 `json:"file_url"`
	Fields    map[string]interface{} `json:"fields"`
	ExpiresAt string                 `json:"expires_at"`
}

// RetryChunkModel 重试分块模型
type RetryChunkModel struct {
	Index     int    `json:"index"`
	UploadUrl string `json:"upload_url"`
}

// RetryUploadModel 重试上传模型
type RetryUploadModel struct {
	RetryChunks []*RetryChunkModel `json:"retry_chunks"`
	RetryCount  int                `json:"retry_count"`
}

// ConvertToUploadModel 转换为上传模型
func ConvertToUploadModel(upload *entity.Upload, chunks []*entity.UploadChunk, baseUrl string) *UploadModel {
	if upload == nil {
		return nil
	}

	model := &UploadModel{
		Id:          upload.Id,
		UploadToken: upload.UploadToken,
		FileName:    upload.FileName,
		FileSize:    upload.FileSize,
		FileType:    upload.FileType,
		FileMd5:     upload.FileMd5,
		Status:      upload.Status,
		Purpose:     upload.Purpose,
		TotalChunks: upload.TotalChunks,
		Metadata:    upload.Metadata,
		ExpiresAt:   upload.ExpiresAt.Format("2006-01-02T15:04:05Z"),
		CreatedAt:   upload.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	// 转换分块信息
	if len(chunks) > 0 {
		model.Chunks = make([]*UploadChunkModel, len(chunks))
		for i, chunk := range chunks {
			model.Chunks[i] = &UploadChunkModel{
				Index:     chunk.Index,
				Start:     chunk.StartByte,
				End:       chunk.EndByte,
				Size:      chunk.Size,
				UploadUrl: fmt.Sprintf("%s/upload/chunk/%s/%d", baseUrl, upload.Id, chunk.Index),
				Status:    chunk.Status,
				Md5:       chunk.Md5,
			}
		}
	}

	return model
}

// ConvertToUploadProgressModel 转换为上传进度模型
func ConvertToUploadProgressModel(upload *entity.Upload, uploadedChunks int, failedChunks []int) *UploadProgressModel {
	if upload == nil {
		return nil
	}

	uploadedSize := int64(uploadedChunks) * upload.ChunkSize
	if uploadedSize > upload.FileSize {
		uploadedSize = upload.FileSize
	}

	percentage := float64(0)
	if upload.FileSize > 0 {
		percentage = float64(uploadedSize) / float64(upload.FileSize) * 100
	}

	model := &UploadProgressModel{
		UploadId:       upload.Id,
		Status:         upload.Status,
		UploadedChunks: uploadedChunks,
		TotalChunks:    upload.TotalChunks,
		UploadedSize:   uploadedSize,
		TotalSize:      upload.FileSize,
		Percentage:     percentage,
		FailedChunks:   failedChunks,
		RetryCount:     upload.RetryCount,
	}

	if upload.StartedAt != nil {
		model.StartedAt = upload.StartedAt.Format("2006-01-02T15:04:05Z")
	}
	if upload.LastChunkAt != nil {
		model.LastChunkAt = upload.LastChunkAt.Format("2006-01-02T15:04:05Z")
	}

	// 计算上传速度和剩余时间
	if upload.StartedAt != nil && uploadedSize > 0 {
		elapsed := upload.LastChunkAt.Sub(upload.StartedAt).Seconds()
		if elapsed > 0 {
			model.Speed = int64(float64(uploadedSize) / elapsed)
			if model.Speed > 0 {
				remainingSize := upload.FileSize - uploadedSize
				model.RemainingTime = int64(float64(remainingSize) / float64(model.Speed))
			}
		}
	}

	return model
}

// ConvertToUploadedFileModel 转换为已上传文件模型
func ConvertToUploadedFileModel(file *entity.UploadedFile, cdnUrl string) *UploadedFileModel {
	if file == nil {
		return nil
	}

	model := &UploadedFileModel{
		Id:           file.Id,
		UploadId:     file.UploadId,
		FileName:     file.FileName,
		OriginalName: file.OriginalName,
		FileSize:     file.FileSize,
		FileType:     file.FileType,
		FileMd5:      file.FileMd5,
		Status:       file.Status,
		Purpose:      file.Purpose,
		Metadata:     file.Metadata,
		CreatedAt:    file.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	// 构建文件URL
	if file.FilePath != "" {
		model.Url = fmt.Sprintf("%s/%s", cdnUrl, file.FilePath)
	}

	// 构建缩略图URL
	if file.ThumbnailPath != "" {
		model.ThumbnailUrl = fmt.Sprintf("%s/%s", cdnUrl, file.ThumbnailPath)
	}

	if file.CompletedAt != nil {
		model.CompletedAt = file.CompletedAt.Format("2006-01-02T15:04:05Z")
	}

	return model
}

// BuildUploadConfigModel 构建上传配置模型
func BuildUploadConfigModel(baseUrl, cdnUrl string) *UploadConfigModel {
	return &UploadConfigModel{
		MaxFileSize: 2 * 1024 * 1024 * 1024, // 2GB
		MaxFiles:    100,
		AllowedTypes: []string{
			"image/jpeg", "image/png", "image/gif", "image/webp",
			"video/mp4", "video/avi", "video/mov",
			"audio/mp3", "audio/wav", "audio/aac",
			"application/pdf", "application/zip",
			"text/plain",
		},
		AllowedExtensions: []string{
			".jpg", ".jpeg", ".png", ".gif", ".webp",
			".mp4", ".avi", ".mov", ".wmv",
			".mp3", ".wav", ".aac", ".ogg",
			".pdf", ".doc", ".docx", ".txt",
			".zip", ".rar",
		},
		ChunkSize: 1024 * 1024, // 1MB
		UploadUrl: fmt.Sprintf("%s/upload", baseUrl),
		CdnUrl:    cdnUrl,
	}
}

// BuildFileStatisticsModel 构建文件统计模型
func BuildFileStatisticsModel(totalFiles, completedFiles, failedFiles, processingFiles int, totalSize int64) *FileStatisticsModel {
	return &FileStatisticsModel{
		TotalFiles:      totalFiles,
		TotalSize:       totalSize,
		CompletedFiles:  completedFiles,
		FailedFiles:     failedFiles,
		ProcessingFiles: processingFiles,
	}
}

// BuildPresignedUrlModel 构建预签名URL模型
func BuildPresignedUrlModel(uploadUrl, fileUrl string, fields map[string]interface{}, expiresAt string) *PresignedUrlModel {
	return &PresignedUrlModel{
		UploadUrl: uploadUrl,
		FileUrl:   fileUrl,
		Fields:    fields,
		ExpiresAt: expiresAt,
	}
}

// BuildRetryUploadModel 构建重试上传模型
func BuildRetryUploadModel(retryChunks []*RetryChunkModel, retryCount int) *RetryUploadModel {
	return &RetryUploadModel{
		RetryChunks: retryChunks,
		RetryCount:  retryCount,
	}
}
