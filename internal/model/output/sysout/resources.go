package sysout

import (
	"client-app/internal/model/entity"
	"fmt"

	"github.com/gogf/gf/v2/os/gtime"
)

// 资源模型
type ResourceModel struct {
	Id            int64       `json:"id"`
	Title         string      `json:"title"`
	Description   string      `json:"description"`
	CategoryId    int64       `json:"category_id"`
	CategoryName  string      `json:"category_name"`
	Price         float64     `json:"price"`
	OriginalPrice float64     `json:"original_price"`
	Downloads     int         `json:"downloads"`
	Rating        float64     `json:"rating"`
	RatingCount   int         `json:"rating_count"`
	FileSize      string      `json:"file_size"`
	FileType      string      `json:"file_type"`
	Tags          []string    `json:"tags"`
	Images        []string    `json:"images"`
	Status        int         `json:"status"`
	CreatedAt     *gtime.Time `json:"created_at"`
	UpdatedAt     *gtime.Time `json:"updated_at"`
}

// 资源列表模型
type ResourceListModel struct {
	List  []*ResourceModel `json:"list"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

// 搜索结果项模型
type SearchResourceModel struct {
	Id                     int64              `json:"id"`
	Title                  string             `json:"title"`
	Description            string             `json:"description"`
	Type                   string             `json:"type"`
	Category               string             `json:"category"`
	Thumbnail              string             `json:"thumbnail"`
	Tags                   []string           `json:"tags"`
	Author                 *SearchAuthorModel `json:"author"`
	Price                  float64            `json:"price"`
	OriginalPrice          float64            `json:"original_price"`
	Stats                  *SearchStatsModel  `json:"stats"`
	CreatedAt              string             `json:"created_at"`
	UpdatedAt              string             `json:"updated_at"`
	RelevanceScore         float64            `json:"relevance_score"`
	HighlightedTitle       string             `json:"highlighted_title"`
	HighlightedDescription string             `json:"highlighted_description"`
}

// 搜索作者模型
type SearchAuthorModel struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Verified bool   `json:"verified"`
}

// 搜索统计模型
type SearchStatsModel struct {
	Downloads   int     `json:"downloads"`
	Rating      float64 `json:"rating"`
	ReviewCount int     `json:"review_count"`
}

// 搜索分页模型
type SearchPaginationModel struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasMore    bool `json:"has_more"`
}

// 资源搜索响应模型
type ResourceSearchModel struct {
	Items       []*SearchResourceModel `json:"items"`
	Pagination  *SearchPaginationModel `json:"pagination"`
	Suggestions []string               `json:"suggestions"`
	SearchTime  int64                  `json:"search_time"`
}

// 资源详情模型
type ResourceDetailModel struct {
	*ResourceModel
	Content  string           `json:"content"`
	Author   *UserModel       `json:"author"`
	Comments []*CommentModel  `json:"comments"`
	Related  []*ResourceModel `json:"related"`
}

// 分类模型
type CategoryModel struct {
	Id            int64            `json:"id"`
	Name          string           `json:"name"`
	Slug          string           `json:"slug"`
	Description   string           `json:"description,omitempty"`
	Icon          string           `json:"icon,omitempty"`
	Banner        string           `json:"banner,omitempty"`
	Color         string           `json:"color,omitempty"`
	Level         int              `json:"level"`
	ParentId      *int64           `json:"parent_id,omitempty"`
	Path          []string         `json:"path,omitempty"`
	ResourceCount int64            `json:"resource_count,omitempty"`
	CreatedAt     string           `json:"created_at"`
	UpdatedAt     string           `json:"updated_at"`
	Children      []*CategoryModel `json:"children,omitempty"`
}

// 评论列表模型（简化版，用于资源详情）
type ResourceCommentListModel struct {
	List  []*CommentModel `json:"list"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

// 转换实体到资源模型
func ConvertToResourceModel(resource *entity.Resource) *ResourceModel {
	if resource == nil {
		return nil
	}

	return &ResourceModel{
		Id:            resource.Id,
		Title:         resource.Title,
		Description:   resource.Description,
		CategoryId:    resource.CategoryId,
		Price:         resource.Price,
		OriginalPrice: resource.OriginalPrice,
		Images:        []string{resource.Thumbnail},
		Downloads:     0,   // 统计数据需要从 resource_stats 表获取
		Rating:        0.0, // 统计数据需要从 resource_stats 表获取
		RatingCount:   0,   // 统计数据需要从 resource_stats 表获取
		FileSize:      formatFileSize(resource.FileSize),
		FileType:      resource.Type,
		Status:        getStatusCode(resource.Status),
		CreatedAt:     resource.CreatedAt,
		UpdatedAt:     resource.UpdatedAt,
	}
}

// ConvertToResourceModelWithStats 转换为带统计数据的资源模型
func ConvertToResourceModelWithStats(resource *entity.Resource, downloads int, rating float64, ratingCount int) *ResourceModel {
	if resource == nil {
		return nil
	}

	return &ResourceModel{
		Id:            resource.Id,
		Title:         resource.Title,
		Description:   resource.Description,
		CategoryId:    resource.CategoryId,
		Price:         resource.Price,
		OriginalPrice: resource.OriginalPrice,
		Downloads:     downloads,
		Rating:        rating,
		RatingCount:   ratingCount,
		FileSize:      formatFileSize(resource.FileSize),
		FileType:      resource.Type,
		Status:        getStatusCode(resource.Status),
		CreatedAt:     resource.CreatedAt,
		UpdatedAt:     resource.UpdatedAt,
	}
}

// formatFileSize 格式化文件大小
func formatFileSize(size int64) string {
	if size == 0 {
		return "0 B"
	}

	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(size)/float64(div), units[exp])
}

// getStatusCode 将状态字符串转换为状态码
func getStatusCode(status string) int {
	switch status {
	case entity.ResourceStatusDraft:
		return 0
	case entity.ResourceStatusPending:
		return 1
	case entity.ResourceStatusPublished:
		return 2
	case entity.ResourceStatusRejected:
		return 3
	case entity.ResourceStatusArchived:
		return 4
	default:
		return 0
	}
}
