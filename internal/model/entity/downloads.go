package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Download 下载实体
type Download struct {
	Id                 int64       `json:"id"                   orm:"id,primary"              description:"下载ID"`
	UserId             int64       `json:"user_id"              orm:"user_id"                 description:"用户ID"`
	ResourceId         int64       `json:"resource_id"          orm:"resource_id"             description:"资源ID"`
	BatchId            int64       `json:"batch_id"             orm:"batch_id"                description:"批量下载ID"`
	FileName           string      `json:"file_name"            orm:"file_name"               description:"文件名"`
	FileSize           int64       `json:"file_size"            orm:"file_size"               description:"文件大小"`
	Downloaded         int64       `json:"downloaded"           orm:"downloaded"              description:"已下载大小"`
	Status             string      `json:"status"               orm:"status"                  description:"下载状态"`
	Progress           float64     `json:"progress"             orm:"progress"                description:"下载进度"`
	Speed              int64       `json:"speed"                orm:"speed"                   description:"下载速度"`
	RemainingTime      int64       `json:"remaining_time"       orm:"remaining_time"          description:"剩余时间"`
	Quality            string      `json:"quality"              orm:"quality"                 description:"下载质量"`
	DownloadUrl        string      `json:"download_url"         orm:"download_url"            description:"下载链接"`
	ExpiresAt          *gtime.Time `json:"expires_at"           orm:"expires_at"              description:"链接过期时间"`
	StartedAt          *gtime.Time `json:"started_at"           orm:"started_at"              description:"开始时间"`
	CompletedAt        *gtime.Time `json:"completed_at"         orm:"completed_at"            description:"完成时间"`
	PausedAt           *gtime.Time `json:"paused_at"            orm:"paused_at"               description:"暂停时间"`
	DownloadCount      int         `json:"download_count"       orm:"download_count"          description:"下载次数"`
	RemainingDownloads int         `json:"remaining_downloads"  orm:"remaining_downloads"     description:"剩余下载次数"`
	ResumeFrom         int64       `json:"resume_from"          orm:"resume_from"             description:"断点续传位置"`
	Error              string      `json:"error"                orm:"error"                   description:"错误信息"`
	RetryCount         int         `json:"retry_count"          orm:"retry_count"             description:"重试次数"`
	CreatedAt          *gtime.Time `json:"created_at"           orm:"created_at"              description:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updated_at"           orm:"updated_at"              description:"更新时间"`
	DeletedAt          *gtime.Time `json:"deleted_at"           orm:"deleted_at"              description:"删除时间"`
}

// DownloadChunk 下载分块实体
type DownloadChunk struct {
	Id         int64       `json:"id"          orm:"id,primary"     description:"分块ID"`
	DownloadId int64       `json:"download_id" orm:"download_id"    description:"下载ID"`
	Index      int         `json:"index"       orm:"index"          description:"分块索引"`
	Start      int64       `json:"start"       orm:"start"          description:"开始位置"`
	End        int64       `json:"end"         orm:"end"            description:"结束位置"`
	Status     string      `json:"status"      orm:"status"         description:"分块状态"`
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"     description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"     description:"更新时间"`
}

// DownloadStats 下载统计实体
type DownloadStats struct {
	UserId             int64 `json:"user_id"`
	TotalDownloads     int64 `json:"total_downloads"`
	TotalSize          int64 `json:"total_size"`
	CompletedDownloads int64 `json:"completed_downloads"`
	FailedDownloads    int64 `json:"failed_downloads"`
	ActiveDownloads    int64 `json:"active_downloads"`
	AverageSpeed       int64 `json:"average_speed"`
	TotalTime          int64 `json:"total_time"`
}

// DownloadWithResource 带资源信息的下载
type DownloadWithResource struct {
	Download
	Resource *Resource `json:"resource" description:"资源信息"`
}

// 下载状态常量
const (
	DownloadStatusPending     = "pending"     // 等待中
	DownloadStatusDownloading = "downloading" // 下载中
	DownloadStatusPaused      = "paused"      // 已暂停
	DownloadStatusCompleted   = "completed"   // 已完成
	DownloadStatusFailed      = "failed"      // 失败
	DownloadStatusCancelled   = "cancelled"   // 已取消
)

// 下载质量常量
const (
	DownloadQualityLow    = "low"    // 低质量
	DownloadQualityMedium = "medium" // 中等质量
	DownloadQualityHigh   = "high"   // 高质量
)

// 分块状态常量
const (
	ChunkStatusPending     = "pending"     // 等待中
	ChunkStatusDownloading = "downloading" // 下载中
	ChunkStatusCompleted   = "completed"   // 已完成
	ChunkStatusFailed      = "failed"      // 失败
)

// 下载限制常量
const (
	MaxDownloadsPerUser    = 100 // 每个用户最多同时下载数
	MaxRetryCount          = 3   // 最大重试次数
	DefaultDownloadLimit   = 10  // 默认下载次数限制
	DownloadUrlExpireHours = 24  // 下载链接过期时间（小时）
	MaxBatchDownloads      = 50  // 批量下载最大数量
)

// TableName 返回下载表名
func (d *Download) TableName() string {
	return "downloads"
}

// TableName 返回下载分块表名
func (dc *DownloadChunk) TableName() string {
	return "download_chunks"
}

// IsActive 判断下载是否活跃
func (d *Download) IsActive() bool {
	return d.Status == DownloadStatusDownloading || d.Status == DownloadStatusPending
}

// IsCompleted 判断下载是否完成
func (d *Download) IsCompleted() bool {
	return d.Status == DownloadStatusCompleted
}

// IsFailed 判断下载是否失败
func (d *Download) IsFailed() bool {
	return d.Status == DownloadStatusFailed
}

// CanRetry 判断是否可以重试
func (d *Download) CanRetry() bool {
	return d.IsFailed() && d.RetryCount < MaxRetryCount
}

// CanStart 判断是否可以开始下载
func (d *Download) CanStart() bool {
	return d.Status == DownloadStatusPending || d.Status == DownloadStatusPaused
}

// CanPause 判断是否可以暂停
func (d *Download) CanPause() bool {
	return d.Status == DownloadStatusDownloading
}

// CanCancel 判断是否可以取消
func (d *Download) CanCancel() bool {
	return d.Status != DownloadStatusCompleted && d.Status != DownloadStatusCancelled
}

// IsExpired 判断下载链接是否过期
func (d *Download) IsExpired() bool {
	if d.ExpiresAt == nil {
		return false
	}
	return gtime.Now().After(d.ExpiresAt)
}

// HasRemainingDownloads 判断是否还有剩余下载次数
func (d *Download) HasRemainingDownloads() bool {
	return d.RemainingDownloads > 0
}

// CalculateProgress 计算下载进度
func (d *Download) CalculateProgress() float64 {
	if d.FileSize <= 0 {
		return 0
	}
	progress := float64(d.Downloaded) / float64(d.FileSize) * 100
	if progress > 100 {
		progress = 100
	}
	return progress
}

// CalculateRemainingTime 计算剩余时间（秒）
func (d *Download) CalculateRemainingTime() int64 {
	if d.Speed <= 0 || d.Downloaded >= d.FileSize {
		return 0
	}
	remaining := d.FileSize - d.Downloaded
	return remaining / d.Speed
}

// UpdateProgress 更新下载进度
func (d *Download) UpdateProgress() {
	d.Progress = d.CalculateProgress()
	d.RemainingTime = d.CalculateRemainingTime()
}

// IncrementDownloadCount 增加下载次数
func (d *Download) IncrementDownloadCount() {
	d.DownloadCount++
	if d.RemainingDownloads > 0 {
		d.RemainingDownloads--
	}
}

// IncrementRetryCount 增加重试次数
func (d *Download) IncrementRetryCount() {
	d.RetryCount++
}

// ResetForRetry 重置下载状态用于重试
func (d *Download) ResetForRetry() {
	d.Status = DownloadStatusPending
	d.Downloaded = 0
	d.Progress = 0
	d.Speed = 0
	d.RemainingTime = 0
	d.ResumeFrom = 0
	d.Error = ""
	d.StartedAt = nil
	d.CompletedAt = nil
	d.PausedAt = nil
}

// ValidateQuality 验证下载质量
func ValidateQuality(quality string) bool {
	return quality == DownloadQualityLow || quality == DownloadQualityMedium || quality == DownloadQualityHigh
}

// ValidateStatus 验证下载状态
func ValidateStatus(status string) bool {
	validStatuses := []string{
		DownloadStatusPending,
		DownloadStatusDownloading,
		DownloadStatusPaused,
		DownloadStatusCompleted,
		DownloadStatusFailed,
		DownloadStatusCancelled,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// GetQualityName 获取质量名称
func GetQualityName(quality string) string {
	switch quality {
	case DownloadQualityLow:
		return "标清"
	case DownloadQualityMedium:
		return "高清"
	case DownloadQualityHigh:
		return "超清"
	default:
		return "未知"
	}
}

// GetStatusName 获取状态名称
func GetStatusName(status string) string {
	switch status {
	case DownloadStatusPending:
		return "等待中"
	case DownloadStatusDownloading:
		return "下载中"
	case DownloadStatusPaused:
		return "已暂停"
	case DownloadStatusCompleted:
		return "已完成"
	case DownloadStatusFailed:
		return "失败"
	case DownloadStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}
