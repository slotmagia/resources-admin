package sysin

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 初始化上传输入
type InitUploadInp struct {
	FileName string                 `json:"file_name" v:"required|length:1,255#文件名不能为空|文件名长度在1-255字符之间" dc:"文件名"`
	FileSize int64                  `json:"file_size" v:"required|min:1#文件大小不能为空|文件大小必须大于0" dc:"文件大小"`
	FileType string                 `json:"file_type" v:"required#文件类型不能为空" dc:"文件类型"`
	FileMd5  string                 `json:"file_md5" v:"length:32#MD5长度必须为32位" dc:"文件MD5"`
	Purpose  string                 `json:"purpose" v:"required|in:avatar,resource_content,thumbnail,attachment#上传目的不能为空|上传目的无效" dc:"上传目的"`
	Metadata map[string]interface{} `json:"metadata" dc:"元数据"`
}

func (in *InitUploadInp) Filter(ctx g.Ctx) error {
	in.FileName = strings.TrimSpace(in.FileName)
	in.FileType = strings.TrimSpace(in.FileType)
	in.FileMd5 = strings.TrimSpace(in.FileMd5)
	in.Purpose = strings.TrimSpace(in.Purpose)

	// 验证文件类型
	if !isValidFileType(in.FileType) {
		return gerror.New("不支持的文件类型")
	}

	// 验证文件大小
	maxSize := getMaxFileSize(in.Purpose)
	if in.FileSize > maxSize {
		return gerror.Newf("文件大小超过限制，最大允许 %d 字节", maxSize)
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 分块上传输入
type ChunkUploadInp struct {
	ChunkMd5 string `json:"chunk_md5" v:"length:32#分块MD5长度必须为32位" dc:"分块MD5"`
}

func (in *ChunkUploadInp) Filter(ctx g.Ctx) error {
	in.ChunkMd5 = strings.TrimSpace(in.ChunkMd5)
	return g.Validator().Data(in).Run(gctx.New())
}

// 完成上传输入
type CompleteUploadInp struct {
	ChunkMd5List []string `json:"chunk_md5_list" dc:"分块MD5列表"`
}

func (in *CompleteUploadInp) Filter(ctx g.Ctx) error {
	// 清理MD5列表
	for i, md5 := range in.ChunkMd5List {
		in.ChunkMd5List[i] = strings.TrimSpace(md5)
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 文件列表输入
type FileListInp struct {
	Page     int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit    int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Purpose  string `json:"purpose" v:"in:,avatar,resource_content,thumbnail,attachment#上传目的无效" dc:"用途筛选"`
	FileType string `json:"file_type" dc:"文件类型筛选"`
	Status   string `json:"status" v:"in:,processing,completed,failed#状态无效" dc:"状态筛选"`
}

func (in *FileListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}

	in.Purpose = strings.TrimSpace(in.Purpose)
	in.FileType = strings.TrimSpace(in.FileType)
	in.Status = strings.TrimSpace(in.Status)

	return g.Validator().Data(in).Run(gctx.New())
}

// 预签名URL输入
type PresignedUrlInp struct {
	FileName string `json:"file_name" v:"required|length:1,255#文件名不能为空|文件名长度在1-255字符之间" dc:"文件名"`
	FileType string `json:"file_type" v:"required#文件类型不能为空" dc:"文件类型"`
	FileSize int64  `json:"file_size" v:"required|min:1#文件大小不能为空|文件大小必须大于0" dc:"文件大小"`
	Purpose  string `json:"purpose" v:"required|in:avatar,resource_content,thumbnail,attachment#上传目的不能为空|上传目的无效" dc:"上传目的"`
}

func (in *PresignedUrlInp) Filter(ctx g.Ctx) error {
	in.FileName = strings.TrimSpace(in.FileName)
	in.FileType = strings.TrimSpace(in.FileType)
	in.Purpose = strings.TrimSpace(in.Purpose)

	// 验证文件类型
	if !isValidFileType(in.FileType) {
		return gerror.New("不支持的文件类型")
	}

	// 验证文件大小
	maxSize := getMaxFileSize(in.Purpose)
	if in.FileSize > maxSize {
		return gerror.Newf("文件大小超过限制，最大允许 %d 字节", maxSize)
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 重试上传输入
type RetryUploadInp struct {
	ChunkIndexes []int `json:"chunk_indexes" dc:"要重试的分块索引列表"`
}

func (in *RetryUploadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 辅助函数

// isValidFileType 验证文件类型
func isValidFileType(fileType string) bool {
	allowedTypes := []string{
		// 图片类型
		"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp",
		// 视频类型
		"video/mp4", "video/avi", "video/mov", "video/wmv", "video/flv",
		// 音频类型
		"audio/mp3", "audio/wav", "audio/aac", "audio/ogg",
		// 文档类型
		"application/pdf", "application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-powerpoint", "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"text/plain", "text/csv",
		// 压缩文件
		"application/zip", "application/x-rar-compressed", "application/x-7z-compressed",
		// 其他
		"application/octet-stream",
	}

	for _, allowedType := range allowedTypes {
		if fileType == allowedType {
			return true
		}
	}
	return false
}

// getMaxFileSize 获取最大文件大小
func getMaxFileSize(purpose string) int64 {
	switch purpose {
	case "avatar":
		return 5 * 1024 * 1024 // 5MB
	case "thumbnail":
		return 10 * 1024 * 1024 // 10MB
	case "attachment":
		return 50 * 1024 * 1024 // 50MB
	case "resource_content":
		return 2 * 1024 * 1024 * 1024 // 2GB
	default:
		return 100 * 1024 * 1024 // 100MB
	}
}

// getChunkSize 获取分块大小
func getChunkSize() int64 {
	return 1024 * 1024 // 1MB
}

// calculateChunkCount 计算分块数量
func calculateChunkCount(fileSize int64) int {
	chunkSize := getChunkSize()
	return int((fileSize + chunkSize - 1) / chunkSize)
}

// isValidFileExtension 验证文件扩展名
func isValidFileExtension(fileName string) bool {
	allowedExtensions := []string{
		// 图片
		".jpg", ".jpeg", ".png", ".gif", ".webp",
		// 视频
		".mp4", ".avi", ".mov", ".wmv", ".flv",
		// 音频
		".mp3", ".wav", ".aac", ".ogg",
		// 文档
		".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".csv",
		// 压缩文件
		".zip", ".rar", ".7z",
	}

	fileName = strings.ToLower(fileName)
	for _, ext := range allowedExtensions {
		if strings.HasSuffix(fileName, ext) {
			return true
		}
	}
	return false
}
