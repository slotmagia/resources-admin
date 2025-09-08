package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 资源状态常量
const (
	ResourceStatusDraft     = "draft"     // 草稿
	ResourceStatusPending   = "pending"   // 待审核
	ResourceStatusPublished = "published" // 已发布
	ResourceStatusRejected  = "rejected"  // 已拒绝
	ResourceStatusArchived  = "archived"  // 已归档
)

// 资源类型常量
const (
	ResourceTypeVideo    = "video"    // 视频
	ResourceTypeSoftware = "software" // 软件
	ResourceTypeDocument = "document" // 文档
	ResourceTypeArticle  = "article"  // 文章
	ResourceTypeFile     = "file"     // 文件
)

// 资源可见性常量
const (
	ResourceVisibilityPublic      = "public"       // 公开
	ResourceVisibilityPrivate     = "private"      // 私有
	ResourceVisibilityMembersOnly = "members_only" // 仅会员
)

// 资源实体
type Resource struct {
	Id             int64       `json:"id" orm:"id,primary"`
	Title          string      `json:"title" orm:"title"`
	Description    string      `json:"description" orm:"description"`
	Content        string      `json:"content" orm:"content"`
	Type           string      `json:"type" orm:"type"`
	CategoryId     int64       `json:"category_id" orm:"category_id"`
	Thumbnail      string      `json:"thumbnail" orm:"thumbnail"`
	Gallery        string      `json:"gallery" orm:"gallery"`
	Price          float64     `json:"price" orm:"price"`
	OriginalPrice  float64     `json:"original_price" orm:"original_price"`
	Currency       string      `json:"currency" orm:"currency"`
	FileSize       int64       `json:"file_size" orm:"file_size"`
	DownloadUrl    string      `json:"download_url" orm:"download_url"`
	PreviewUrl     string      `json:"preview_url" orm:"preview_url"`
	AuthorId       int64       `json:"author_id" orm:"author_id"`
	Specifications string      `json:"specifications" orm:"specifications"`
	Requirements   string      `json:"requirements" orm:"requirements"`
	Tags           string      `json:"tags" orm:"tags"`
	Featured       bool        `json:"featured" orm:"featured"`
	Status         string      `json:"status" orm:"status"`
	Visibility     string      `json:"visibility" orm:"visibility"`
	DownloadLimit  int         `json:"download_limit" orm:"download_limit"`
	LicenseType    string      `json:"license_type" orm:"license_type"`
	Version        string      `json:"version" orm:"version"`
	Language       string      `json:"language" orm:"language"`
	SeoTitle       string      `json:"seo_title" orm:"seo_title"`
	SeoDescription string      `json:"seo_description" orm:"seo_description"`
	SeoKeywords    string      `json:"seo_keywords" orm:"seo_keywords"`
	PublishedAt    *gtime.Time `json:"published_at" orm:"published_at"`
	CreatedAt      *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt      *gtime.Time `json:"updated_at" orm:"updated_at"`
	DeletedAt      *gtime.Time `json:"deleted_at" orm:"deleted_at"`
}

// TableName 返回资源表名
func (r *Resource) TableName() string {
	return "resources"
}

// IsPublished 判断资源是否已发布
func (r *Resource) IsPublished() bool {
	return r.Status == ResourceStatusPublished
}

// IsDraft 判断资源是否为草稿
func (r *Resource) IsDraft() bool {
	return r.Status == ResourceStatusDraft
}

// IsPending 判断资源是否待审核
func (r *Resource) IsPending() bool {
	return r.Status == ResourceStatusPending
}

// IsRejected 判断资源是否被拒绝
func (r *Resource) IsRejected() bool {
	return r.Status == ResourceStatusRejected
}

// IsArchived 判断资源是否已归档
func (r *Resource) IsArchived() bool {
	return r.Status == ResourceStatusArchived
}

// IsFree 判断资源是否免费
func (r *Resource) IsFree() bool {
	return r.Price == 0
}

// IsFeatured 判断资源是否精选
func (r *Resource) IsFeatured() bool {
	return r.Featured
}

// IsPublic 判断资源是否公开
func (r *Resource) IsPublic() bool {
	return r.Visibility == ResourceVisibilityPublic
}

// IsPrivate 判断资源是否私有
func (r *Resource) IsPrivate() bool {
	return r.Visibility == ResourceVisibilityPrivate
}

// IsMembersOnly 判断资源是否仅会员可见
func (r *Resource) IsMembersOnly() bool {
	return r.Visibility == ResourceVisibilityMembersOnly
}

// ValidateStatus 验证资源状态
func ValidateResourceStatus(status string) bool {
	validStatuses := []string{
		ResourceStatusDraft,
		ResourceStatusPending,
		ResourceStatusPublished,
		ResourceStatusRejected,
		ResourceStatusArchived,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// ValidateType 验证资源类型
func ValidateResourceType(resourceType string) bool {
	validTypes := []string{
		ResourceTypeVideo,
		ResourceTypeSoftware,
		ResourceTypeDocument,
		ResourceTypeArticle,
		ResourceTypeFile,
	}

	for _, validType := range validTypes {
		if resourceType == validType {
			return true
		}
	}
	return false
}

// ValidateVisibility 验证资源可见性
func ValidateResourceVisibility(visibility string) bool {
	validVisibilities := []string{
		ResourceVisibilityPublic,
		ResourceVisibilityPrivate,
		ResourceVisibilityMembersOnly,
	}

	for _, validVisibility := range validVisibilities {
		if visibility == validVisibility {
			return true
		}
	}
	return false
}

// GetStatusName 获取状态名称
func GetResourceStatusName(status string) string {
	switch status {
	case ResourceStatusDraft:
		return "草稿"
	case ResourceStatusPending:
		return "待审核"
	case ResourceStatusPublished:
		return "已发布"
	case ResourceStatusRejected:
		return "已拒绝"
	case ResourceStatusArchived:
		return "已归档"
	default:
		return "未知"
	}
}

// GetTypeName 获取类型名称
func GetResourceTypeName(resourceType string) string {
	switch resourceType {
	case ResourceTypeVideo:
		return "视频"
	case ResourceTypeSoftware:
		return "软件"
	case ResourceTypeDocument:
		return "文档"
	case ResourceTypeArticle:
		return "文章"
	case ResourceTypeFile:
		return "文件"
	default:
		return "未知"
	}
}

// GetVisibilityName 获取可见性名称
func GetResourceVisibilityName(visibility string) string {
	switch visibility {
	case ResourceVisibilityPublic:
		return "公开"
	case ResourceVisibilityPrivate:
		return "私有"
	case ResourceVisibilityMembersOnly:
		return "仅会员"
	default:
		return "未知"
	}
}

// Category 已移至 categories.go

// Comment 评论实体已移至 comments.go
