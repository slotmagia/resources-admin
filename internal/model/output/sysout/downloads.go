package sysout

import (
	"client-app/internal/model/entity"
	"time"
)

// DownloadModel 下载模型
type DownloadModel struct {
	Id                 int64   `json:"id"`
	ResourceId         int64   `json:"resource_id"`
	ResourceTitle      string  `json:"resource_title"`
	ResourceType       string  `json:"resource_type,omitempty"`
	ResourceThumbnail  string  `json:"resource_thumbnail,omitempty"`
	FileName           string  `json:"file_name"`
	FileSize           int64   `json:"file_size"`
	Downloaded         int64   `json:"downloaded"`
	Status             string  `json:"status"`
	Progress           float64 `json:"progress"`
	Speed              int64   `json:"speed,omitempty"`
	RemainingTime      int64   `json:"remaining_time,omitempty"`
	Quality            string  `json:"quality"`
	DownloadUrl        string  `json:"download_url"`
	ExpiresAt          string  `json:"expires_at"`
	CreatedAt          string  `json:"created_at"`
	StartedAt          string  `json:"started_at,omitempty"`
	CompletedAt        string  `json:"completed_at,omitempty"`
	PausedAt           string  `json:"paused_at,omitempty"`
	DownloadCount      int     `json:"download_count"`
	RemainingDownloads int     `json:"remaining_downloads"`
	Error              string  `json:"error,omitempty"`
	RetryCount         int     `json:"retry_count,omitempty"`
}

// DownloadDetailModel 下载详情模型
type DownloadDetailModel struct {
	DownloadModel
	Chunks []*DownloadChunkModel `json:"chunks,omitempty"`
}

// DownloadChunkModel 下载分块模型
type DownloadChunkModel struct {
	Index  int    `json:"index"`
	Start  int64  `json:"start"`
	End    int64  `json:"end"`
	Status string `json:"status"`
}

// DownloadStatusModel 下载状态模型
type DownloadStatusModel struct {
	Id         int64  `json:"id"`
	Status     string `json:"status"`
	StartedAt  string `json:"started_at,omitempty"`
	PausedAt   string `json:"paused_at,omitempty"`
	Downloaded int64  `json:"downloaded,omitempty"`
	ResumeFrom int64  `json:"resume_from,omitempty"`
	RetryCount int    `json:"retry_count,omitempty"`
	Error      string `json:"error,omitempty"`
}

// DownloadProgressModel 下载进度模型
type DownloadProgressModel struct {
	DownloadId    int64   `json:"download_id"`
	Status        string  `json:"status"`
	Progress      float64 `json:"progress"`
	Downloaded    int64   `json:"downloaded"`
	FileSize      int64   `json:"file_size"`
	Speed         int64   `json:"speed"`
	RemainingTime int64   `json:"remaining_time"`
	ETA           string  `json:"eta,omitempty"`
	UpdatedAt     string  `json:"updated_at"`
}

// BatchDownloadModel 批量下载模型
type BatchDownloadModel struct {
	ResourceId int64  `json:"resource_id"`
	DownloadId int64  `json:"download_id,omitempty"`
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
}

// BatchSummaryModel 批量下载汇总模型
type BatchSummaryModel struct {
	Total      int   `json:"total"`
	Successful int   `json:"successful"`
	Failed     int   `json:"failed"`
	TotalSize  int64 `json:"total_size"`
}

// DownloadStatsModel 下载统计模型
type DownloadStatsModel struct {
	TotalDownloads     int64 `json:"total_downloads"`
	TotalSize          int64 `json:"total_size"`
	CompletedDownloads int64 `json:"completed_downloads"`
	FailedDownloads    int64 `json:"failed_downloads"`
	ActiveDownloads    int64 `json:"active_downloads"`
}

// DownloadStatsOverviewModel 下载统计概览模型
type DownloadStatsOverviewModel struct {
	TotalDownloads     int64 `json:"total_downloads"`
	TotalSize          int64 `json:"total_size"`
	CompletedDownloads int64 `json:"completed_downloads"`
	FailedDownloads    int64 `json:"failed_downloads"`
	AverageSpeed       int64 `json:"average_speed"`
	TotalTime          int64 `json:"total_time"`
}

// DownloadActivityModel 下载活动模型
type DownloadActivityModel struct {
	Date      string `json:"date"`
	Downloads int64  `json:"downloads"`
	Size      int64  `json:"size"`
}

// DownloadTypeStatsModel 下载类型统计模型
type DownloadTypeStatsModel struct {
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Size       int64   `json:"size"`
	Percentage float64 `json:"percentage"`
}

// DownloadCategoryStatsModel 下载分类统计模型
type DownloadCategoryStatsModel struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
	Size     int64  `json:"size"`
}

// DownloadSpeedModel 下载速度模型
type DownloadSpeedModel struct {
	Timestamp string `json:"timestamp"`
	Speed     int64  `json:"speed"`
}

// ConvertToDownloadModel 转换为下载模型
func ConvertToDownloadModel(download *entity.Download, resource *entity.Resource) *DownloadModel {
	if download == nil {
		return nil
	}

	model := &DownloadModel{
		Id:                 download.Id,
		ResourceId:         download.ResourceId,
		FileName:           download.FileName,
		FileSize:           download.FileSize,
		Downloaded:         download.Downloaded,
		Status:             download.Status,
		Progress:           download.Progress,
		Speed:              download.Speed,
		RemainingTime:      download.RemainingTime,
		Quality:            download.Quality,
		DownloadUrl:        download.DownloadUrl,
		ExpiresAt:          download.ExpiresAt.Format("2006-01-02T15:04:05Z"),
		CreatedAt:          download.CreatedAt.Format("2006-01-02T15:04:05Z"),
		DownloadCount:      download.DownloadCount,
		RemainingDownloads: download.RemainingDownloads,
		Error:              download.Error,
		RetryCount:         download.RetryCount,
	}

	if download.StartedAt != nil {
		model.StartedAt = download.StartedAt.Format("2006-01-02T15:04:05Z")
	}
	if download.CompletedAt != nil {
		model.CompletedAt = download.CompletedAt.Format("2006-01-02T15:04:05Z")
	}
	if download.PausedAt != nil {
		model.PausedAt = download.PausedAt.Format("2006-01-02T15:04:05Z")
	}

	if resource != nil {
		model.ResourceTitle = resource.Title
		model.ResourceType = resource.FileType
		model.ResourceThumbnail = resource.Images
	}

	return model
}

// ConvertToDownloadDetailModel 转换为下载详情模型
func ConvertToDownloadDetailModel(download *entity.Download, resource *entity.Resource, chunks []*entity.DownloadChunk) *DownloadDetailModel {
	if download == nil {
		return nil
	}

	model := &DownloadDetailModel{
		DownloadModel: *ConvertToDownloadModel(download, resource),
	}

	if len(chunks) > 0 {
		model.Chunks = make([]*DownloadChunkModel, 0, len(chunks))
		for _, chunk := range chunks {
			model.Chunks = append(model.Chunks, &DownloadChunkModel{
				Index:  chunk.Index,
				Start:  chunk.Start,
				End:    chunk.End,
				Status: chunk.Status,
			})
		}
	}

	return model
}

// ConvertToDownloadStatusModel 转换为下载状态模型
func ConvertToDownloadStatusModel(download *entity.Download) *DownloadStatusModel {
	if download == nil {
		return nil
	}

	model := &DownloadStatusModel{
		Id:         download.Id,
		Status:     download.Status,
		Downloaded: download.Downloaded,
		ResumeFrom: download.ResumeFrom,
		RetryCount: download.RetryCount,
		Error:      download.Error,
	}

	if download.StartedAt != nil {
		model.StartedAt = download.StartedAt.Format("2006-01-02T15:04:05Z")
	}
	if download.PausedAt != nil {
		model.PausedAt = download.PausedAt.Format("2006-01-02T15:04:05Z")
	}

	return model
}

// BuildDownloadProgressModel 构建下载进度模型
func BuildDownloadProgressModel(download *entity.Download) *DownloadProgressModel {
	if download == nil {
		return nil
	}

	model := &DownloadProgressModel{
		DownloadId:    download.Id,
		Status:        download.Status,
		Progress:      download.Progress,
		Downloaded:    download.Downloaded,
		FileSize:      download.FileSize,
		Speed:         download.Speed,
		RemainingTime: download.RemainingTime,
		UpdatedAt:     download.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	// 计算预计完成时间
	if download.RemainingTime > 0 {
		eta := download.UpdatedAt.Add(time.Duration(download.RemainingTime) * time.Second)
		model.ETA = eta.Format("2006-01-02T15:04:05Z")
	}

	return model
}

// BuildDownloadStatsModel 构建下载统计模型
func BuildDownloadStatsModel(totalDownloads, totalSize, completedDownloads, failedDownloads, activeDownloads int64) *DownloadStatsModel {
	return &DownloadStatsModel{
		TotalDownloads:     totalDownloads,
		TotalSize:          totalSize,
		CompletedDownloads: completedDownloads,
		FailedDownloads:    failedDownloads,
		ActiveDownloads:    activeDownloads,
	}
}

// BuildDownloadStatsOverviewModel 构建下载统计概览模型
func BuildDownloadStatsOverviewModel(totalDownloads, totalSize, completedDownloads, failedDownloads, averageSpeed, totalTime int64) *DownloadStatsOverviewModel {
	return &DownloadStatsOverviewModel{
		TotalDownloads:     totalDownloads,
		TotalSize:          totalSize,
		CompletedDownloads: completedDownloads,
		FailedDownloads:    failedDownloads,
		AverageSpeed:       averageSpeed,
		TotalTime:          totalTime,
	}
}

// BuildBatchSummaryModel 构建批量下载汇总模型
func BuildBatchSummaryModel(total, successful, failed int, totalSize int64) *BatchSummaryModel {
	return &BatchSummaryModel{
		Total:      total,
		Successful: successful,
		Failed:     failed,
		TotalSize:  totalSize,
	}
}
