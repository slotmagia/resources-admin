package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Category 分类实体
type Category struct {
	Id          int64       `json:"id"          orm:"id,primary"     description:"分类ID"`
	Name        string      `json:"name"        orm:"name"           description:"分类名称"`
	Slug        string      `json:"slug"        orm:"slug"           description:"分类标识"`
	Description string      `json:"description" orm:"description"    description:"分类描述"`
	Icon        string      `json:"icon"        orm:"icon"           description:"分类图标"`
	Banner      string      `json:"banner"      orm:"banner"         description:"分类横幅"`
	Color       string      `json:"color"       orm:"color"          description:"分类颜色"`
	Level       int         `json:"level"       orm:"level"          description:"分类层级"`
	ParentId    *int64      `json:"parent_id"   orm:"parent_id"      description:"父分类ID"`
	SortOrder   int         `json:"sort_order"  orm:"sort_order"     description:"排序顺序"`
	Status      int         `json:"status"      orm:"status"         description:"分类状态"`
	SeoTitle    string      `json:"seo_title"   orm:"seo_title"      description:"SEO标题"`
	SeoDesc     string      `json:"seo_desc"    orm:"seo_desc"       description:"SEO描述"`
	SeoKeywords string      `json:"seo_keywords" orm:"seo_keywords"  description:"SEO关键词"`
	CreatedAt   *gtime.Time `json:"created_at"  orm:"created_at"     description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"  orm:"updated_at"     description:"更新时间"`
	DeletedAt   *gtime.Time `json:"deleted_at"  orm:"deleted_at"     description:"删除时间"`
}

// CategoryStats 分类统计
type CategoryStats struct {
	CategoryId     int64   `json:"category_id"`
	ResourceCount  int64   `json:"resource_count"`
	FreeResources  int64   `json:"free_resources"`
	PaidResources  int64   `json:"paid_resources"`
	AveragePrice   float64 `json:"average_price"`
	AverageRating  float64 `json:"average_rating"`
	TotalDownloads int64   `json:"total_downloads"`
	ViewCount      int64   `json:"view_count"`
	DownloadCount  int64   `json:"download_count"`
	Revenue        float64 `json:"revenue"`
}

// CategoryTrending 热门分类
type CategoryTrending struct {
	Category
	ViewCount     int64   `json:"view_count"`
	DownloadCount int64   `json:"download_count"`
	Rank          int     `json:"rank"`
	RankChange    int     `json:"rank_change"`
	TrendingScore float64 `json:"trending_score"`
}

// CategoryWithStats 带统计的分类
type CategoryWithStats struct {
	Category
	ResourceCount int64          `json:"resource_count"`
	Stats         *CategoryStats `json:"stats,omitempty"`
}

// CategoryPath 分类路径
type CategoryPath struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Level int    `json:"level"`
}

// CategoryRelated 相关分类
type CategoryRelated struct {
	Category
	Similarity float64 `json:"similarity"`
	Reason     string  `json:"reason"`
}

// 分类状态常量
const (
	CategoryStatusActive   = 1 // 启用
	CategoryStatusInactive = 0 // 禁用
)

// 分类层级常量
const (
	CategoryLevel1 = 1 // 一级分类
	CategoryLevel2 = 2 // 二级分类
	CategoryLevel3 = 3 // 三级分类
)

// TableName 返回分类表名
func (c *Category) TableName() string {
	return "categories"
}

// IsActive 判断分类是否启用
func (c *Category) IsActive() bool {
	return c.Status == CategoryStatusActive
}

// GetPath 获取分类路径（需要递归查询父分类）
func (c *Category) GetPath() []CategoryPath {
	// 这里应该递归查询父分类，简化实现
	return []CategoryPath{
		{
			Id:    c.Id,
			Name:  c.Name,
			Slug:  c.Slug,
			Level: c.Level,
		},
	}
}

// HasChildren 判断是否有子分类
func (c *Category) HasChildren() bool {
	// 这里应该查询数据库，简化实现
	return c.Level < CategoryLevel3
}

// ValidateLevel 验证分类层级
func ValidateLevel(level int) bool {
	return level >= CategoryLevel1 && level <= CategoryLevel3
}

// ValidateParent 验证父分类关系
func ValidateParent(level int, parentId *int64) bool {
	if level == CategoryLevel1 {
		return parentId == nil
	}
	return parentId != nil
}
