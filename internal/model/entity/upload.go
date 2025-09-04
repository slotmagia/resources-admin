package entity

import (
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

// Upload 上传任务实体
type Upload struct {
	Id          int64                  `json:"id"            orm:"id,primary"       description:"上传任务ID"`
	UploadToken string                 `json:"upload_token"  orm:"upload_token"     description:"上传令牌"`
	UserId      int64                  `json:"user_id"       orm:"user_id"          description:"用户ID"`
	FileName    string                 `json:"file_name"     orm:"file_name"        description:"文件名"`
	FileSize    int64                  `json:"file_size"     orm:"file_size"        description:"文件大小"`
	FileType    string                 `json:"file_type"     orm:"file_type"        description:"文件类型"`
	FileMd5     string                 `json:"file_md5"      orm:"file_md5"         description:"文件MD5"`
	Status      string                 `json:"status"        orm:"status"           description:"状态"`
	Purpose     string                 `json:"purpose"       orm:"purpose"          description:"上传目的"`
	ChunkSize   int64                  `json:"chunk_size"    orm:"chunk_size"       description:"分块大小"`
	TotalChunks int                    `json:"total_chunks"  orm:"total_chunks"     description:"总分块数"`
	Metadata    map[string]interface{} `json:"metadata"      orm:"metadata"         description:"元数据"`
	RetryCount  int                    `json:"retry_count"   orm:"retry_count"      description:"重试次数"`
	ExpiresAt   *gtime.Time            `json:"expires_at"    orm:"expires_at"       description:"过期时间"`
	StartedAt   *gtime.Time            `json:"started_at"    orm:"started_at"       description:"开始时间"`
	LastChunkAt *gtime.Time            `json:"last_chunk_at" orm:"last_chunk_at"    description:"最后分块时间"`
	CreatedAt   *gtime.Time            `json:"created_at"    orm:"created_at"       description:"创建时间"`
	UpdatedAt   *gtime.Time            `json:"updated_at"    orm:"updated_at"       description:"更新时间"`
}

// UploadChunk 上传分块实体
type UploadChunk struct {
	Id        int64       `json:"id"         orm:"id,primary"    description:"分块ID"`
	UploadId  int64       `json:"upload_id"  orm:"upload_id"     description:"上传任务ID"`
	Index     int         `json:"index"      orm:"index"         description:"分块索引"`
	StartByte int64       `json:"start_byte" orm:"start_byte"    description:"起始字节"`
	EndByte   int64       `json:"end_byte"   orm:"end_byte"      description:"结束字节"`
	Size      int64       `json:"size"       orm:"size"          description:"分块大小"`
	Status    string      `json:"status"     orm:"status"        description:"状态"`
	Md5       string      `json:"md5"        orm:"md5"           description:"分块MD5"`
	FilePath  string      `json:"file_path"  orm:"file_path"     description:"文件路径"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"    description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at"    description:"更新时间"`
}

// UploadedFile 已上传文件实体
type UploadedFile struct {
	Id            int64                  `json:"id"             orm:"id,primary"        description:"文件ID"`
	UploadId      int64                  `json:"upload_id"      orm:"upload_id"         description:"上传任务ID"`
	UserId        int64                  `json:"user_id"        orm:"user_id"           description:"用户ID"`
	FileName      string                 `json:"file_name"      orm:"file_name"         description:"文件名"`
	OriginalName  string                 `json:"original_name"  orm:"original_name"     description:"原始文件名"`
	FileSize      int64                  `json:"file_size"      orm:"file_size"         description:"文件大小"`
	FileType      string                 `json:"file_type"      orm:"file_type"         description:"文件类型"`
	FileMd5       string                 `json:"file_md5"       orm:"file_md5"          description:"文件MD5"`
	FilePath      string                 `json:"file_path"      orm:"file_path"         description:"文件路径"`
	ThumbnailPath string                 `json:"thumbnail_path" orm:"thumbnail_path"    description:"缩略图路径"`
	Status        string                 `json:"status"         orm:"status"            description:"状态"`
	Purpose       string                 `json:"purpose"        orm:"purpose"           description:"上传目的"`
	Metadata      map[string]interface{} `json:"metadata"       orm:"metadata"          description:"元数据"`
	CreatedAt     *gtime.Time            `json:"created_at"     orm:"created_at"        description:"创建时间"`
	UpdatedAt     *gtime.Time            `json:"updated_at"     orm:"updated_at"        description:"更新时间"`
	CompletedAt   *gtime.Time            `json:"completed_at"   orm:"completed_at"      description:"完成时间"`
	DeletedAt     *gtime.Time            `json:"deleted_at"     orm:"deleted_at"        description:"删除时间"`
}

// 上传状态常量
const (
	UploadStatusInitialized = "initialized" // 已初始化
	UploadStatusUploading   = "uploading"   // 上传中
	UploadStatusCompleted   = "completed"   // 已完成
	UploadStatusFailed      = "failed"      // 失败
	UploadStatusCancelled   = "cancelled"   // 已取消
	UploadStatusExpired     = "expired"     // 已过期
)

// 注意：分块状态常量已在downloads.go中定义

// 文件状态常量
const (
	FileStatusProcessing = "processing" // 处理中
	FileStatusCompleted  = "completed"  // 已完成
	FileStatusFailed     = "failed"     // 失败
)

// 上传目的常量
const (
	PurposeAvatar          = "avatar"           // 头像
	PurposeResourceContent = "resource_content" // 资源内容
	PurposeThumbnail       = "thumbnail"        // 缩略图
	PurposeAttachment      = "attachment"       // 附件
)

// 上传限制常量
const (
	MaxUploadRetries   = 3                      // 最大重试次数
	UploadTokenExpiry  = 24 * time.Hour         // 上传令牌过期时间
	ChunkUploadTimeout = 5 * time.Minute        // 分块上传超时时间
	DefaultChunkSize   = 1024 * 1024            // 默认分块大小 1MB
	MaxFileSize        = 2 * 1024 * 1024 * 1024 // 最大文件大小 2GB
	MaxAvatarSize      = 5 * 1024 * 1024        // 最大头像大小 5MB
	MaxThumbnailSize   = 10 * 1024 * 1024       // 最大缩略图大小 10MB
	MaxAttachmentSize  = 50 * 1024 * 1024       // 最大附件大小 50MB
)

// TableName 返回上传任务表名
func (u *Upload) TableName() string {
	return "uploads"
}

// TableName 返回上传分块表名
func (uc *UploadChunk) TableName() string {
	return "upload_chunks"
}

// TableName 返回已上传文件表名
func (uf *UploadedFile) TableName() string {
	return "uploaded_files"
}

// IsExpired 判断上传任务是否过期
func (u *Upload) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return gtime.Now().After(u.ExpiresAt)
}

// IsCompleted 判断上传任务是否完成
func (u *Upload) IsCompleted() bool {
	return u.Status == UploadStatusCompleted
}

// IsFailed 判断上传任务是否失败
func (u *Upload) IsFailed() bool {
	return u.Status == UploadStatusFailed
}

// IsCancelled 判断上传任务是否取消
func (u *Upload) IsCancelled() bool {
	return u.Status == UploadStatusCancelled
}

// CanRetry 判断是否可以重试
func (u *Upload) CanRetry() bool {
	return u.RetryCount < MaxUploadRetries && !u.IsExpired()
}

// GetProgress 获取上传进度
func (u *Upload) GetProgress(uploadedChunks int) float64 {
	if u.TotalChunks == 0 {
		return 0
	}
	return float64(uploadedChunks) / float64(u.TotalChunks) * 100
}

// IsCompleted 判断分块是否完成
func (uc *UploadChunk) IsCompleted() bool {
	return uc.Status == ChunkStatusCompleted
}

// IsFailed 判断分块是否失败
func (uc *UploadChunk) IsFailed() bool {
	return uc.Status == ChunkStatusFailed
}

// IsProcessing 判断文件是否处理中
func (uf *UploadedFile) IsProcessing() bool {
	return uf.Status == FileStatusProcessing
}

// IsCompleted 判断文件是否完成
func (uf *UploadedFile) IsCompleted() bool {
	return uf.Status == FileStatusCompleted
}

// IsFailed 判断文件是否失败
func (uf *UploadedFile) IsFailed() bool {
	return uf.Status == FileStatusFailed
}

// IsDeleted 判断文件是否删除
func (uf *UploadedFile) IsDeleted() bool {
	return uf.DeletedAt != nil
}

// ValidateUploadPurpose 验证上传目的
func ValidateUploadPurpose(purpose string) bool {
	validPurposes := []string{
		PurposeAvatar,
		PurposeResourceContent,
		PurposeThumbnail,
		PurposeAttachment,
	}

	for _, validPurpose := range validPurposes {
		if purpose == validPurpose {
			return true
		}
	}
	return false
}

// GetMaxFileSizeByPurpose 根据目的获取最大文件大小
func GetMaxFileSizeByPurpose(purpose string) int64 {
	switch purpose {
	case PurposeAvatar:
		return MaxAvatarSize
	case PurposeThumbnail:
		return MaxThumbnailSize
	case PurposeAttachment:
		return MaxAttachmentSize
	case PurposeResourceContent:
		return MaxFileSize
	default:
		return MaxFileSize
	}
}

// GenerateUploadToken 生成上传令牌
func GenerateUploadToken(uploadId string, userId int64) string {
	// 简化实现，实际应该使用更安全的令牌生成算法
	return "ut_" + uploadId + "_" + gtime.Now().Format("20060102150405")
}

// GenerateUploadId 生成上传ID
func GenerateUploadId() string {
	// 简化实现，实际应该使用UUID或其他唯一ID生成算法
	return "upload_" + gtime.Now().Format("20060102150405") + "_" + gtime.Now().Format("000")
}

// GenerateFileId 生成文件ID
func GenerateFileId() string {
	// 简化实现，实际应该使用UUID或其他唯一ID生成算法
	return "file_" + gtime.Now().Format("20060102150405") + "_" + gtime.Now().Format("000")
}

// CalculateChunkCount 计算分块数量
func CalculateChunkCount(fileSize, chunkSize int64) int {
	return int((fileSize + chunkSize - 1) / chunkSize)
}

// GetChunkRange 获取分块范围
func GetChunkRange(index int, chunkSize, fileSize int64) (start, end int64) {
	start = int64(index) * chunkSize
	end = start + chunkSize
	if end > fileSize {
		end = fileSize
	}
	return start, end
}

// ValidateChunkIndex 验证分块索引
func ValidateChunkIndex(index, totalChunks int) bool {
	return index >= 0 && index < totalChunks
}

// GetFileExtension 获取文件扩展名
func GetFileExtension(fileName string) string {
	for i := len(fileName) - 1; i >= 0; i-- {
		if fileName[i] == '.' {
			return fileName[i:]
		}
	}
	return ""
}

// IsImageFile 判断是否为图片文件
func IsImageFile(fileType string) bool {
	imageTypes := []string{
		"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp",
	}

	for _, imageType := range imageTypes {
		if fileType == imageType {
			return true
		}
	}
	return false
}

// IsVideoFile 判断是否为视频文件
func IsVideoFile(fileType string) bool {
	videoTypes := []string{
		"video/mp4", "video/avi", "video/mov", "video/wmv", "video/flv",
	}

	for _, videoType := range videoTypes {
		if fileType == videoType {
			return true
		}
	}
	return false
}

// IsAudioFile 判断是否为音频文件
func IsAudioFile(fileType string) bool {
	audioTypes := []string{
		"audio/mp3", "audio/wav", "audio/aac", "audio/ogg",
	}

	for _, audioType := range audioTypes {
		if fileType == audioType {
			return true
		}
	}
	return false
}

// BuildFilePath 构建文件路径
func BuildFilePath(purpose, fileName string) string {
	date := gtime.Now().Format("2006/01/02")
	return fmt.Sprintf("%s/%s/%s", purpose, date, fileName)
}

// BuildThumbnailPath 构建缩略图路径
func BuildThumbnailPath(purpose, fileName string) string {
	date := gtime.Now().Format("2006/01/02")
	ext := GetFileExtension(fileName)
	nameWithoutExt := fileName[:len(fileName)-len(ext)]
	return fmt.Sprintf("%s/%s/%s_thumb.jpg", purpose, date, nameWithoutExt)
}
