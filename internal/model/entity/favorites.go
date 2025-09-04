package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Favorite 收藏实体
type Favorite struct {
	Id         int64       `json:"id"          orm:"id,primary"     description:"收藏ID"`
	UserId     int64       `json:"user_id"     orm:"user_id"        description:"用户ID"`
	ResourceId int64       `json:"resource_id" orm:"resource_id"    description:"资源ID"`
	FolderId   int64       `json:"folder_id"   orm:"folder_id"      description:"收藏夹分组ID"`
	Notes      string      `json:"notes"       orm:"notes"          description:"收藏备注"`
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"     description:"收藏时间"`
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"     description:"更新时间"`
	DeletedAt  *gtime.Time `json:"deleted_at"  orm:"deleted_at"     description:"删除时间"`
}

// FavoriteFolder 收藏夹分组实体
type FavoriteFolder struct {
	Id          int64       `json:"id"          orm:"id,primary"     description:"分组ID"`
	UserId      int64       `json:"user_id"     orm:"user_id"        description:"用户ID"`
	Name        string      `json:"name"        orm:"name"           description:"分组名称"`
	Description string      `json:"description" orm:"description"    description:"分组描述"`
	Color       string      `json:"color"       orm:"color"          description:"分组颜色"`
	IsDefault   bool        `json:"is_default"  orm:"is_default"     description:"是否默认分组"`
	SortOrder   int         `json:"sort_order"  orm:"sort_order"     description:"排序顺序"`
	CreatedAt   *gtime.Time `json:"created_at"  orm:"created_at"     description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"  orm:"updated_at"     description:"更新时间"`
	DeletedAt   *gtime.Time `json:"deleted_at"  orm:"deleted_at"     description:"删除时间"`
}

// FavoriteWithResource 带资源信息的收藏
type FavoriteWithResource struct {
	Favorite
	Resource   *Resource `json:"resource"    description:"资源信息"`
	FolderName string    `json:"folder_name" description:"分组名称"`
}

// FavoriteStats 收藏统计
type FavoriteStats struct {
	UserId         int64   `json:"user_id"`
	TotalFavorites int64   `json:"total_favorites"`
	TotalFolders   int64   `json:"total_folders"`
	TotalValue     float64 `json:"total_value"`
	AveragePrice   float64 `json:"average_price"`
}

// FavoriteCategoryStats 收藏分类统计
type FavoriteCategoryStats struct {
	Category   string  `json:"category"`
	Count      int64   `json:"count"`
	Value      float64 `json:"value"`
	Percentage float64 `json:"percentage"`
}

// FavoriteTypeStats 收藏类型统计
type FavoriteTypeStats struct {
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// 收藏夹常量
const (
	DefaultFolderName   = "默认收藏夹"
	DefaultFolderColor  = "#6B7280"
	MaxFoldersPerUser   = 50   // 每个用户最多50个分组
	MaxFavoritesPerUser = 1000 // 每个用户最多1000个收藏
)

// TableName 返回收藏表名
func (f *Favorite) TableName() string {
	return "favorites"
}

// TableName 返回收藏夹分组表名
func (ff *FavoriteFolder) TableName() string {
	return "favorite_folders"
}

// IsDefaultFolder 判断是否为默认分组
func (ff *FavoriteFolder) IsDefaultFolder() bool {
	return ff.IsDefault
}

// CanDelete 判断分组是否可以删除
func (ff *FavoriteFolder) CanDelete() bool {
	return !ff.IsDefault
}

// GetDisplayName 获取显示名称
func (ff *FavoriteFolder) GetDisplayName() string {
	if ff.Name == "" {
		return DefaultFolderName
	}
	return ff.Name
}

// GetDisplayColor 获取显示颜色
func (ff *FavoriteFolder) GetDisplayColor() string {
	if ff.Color == "" {
		return DefaultFolderColor
	}
	return ff.Color
}

// ValidateFolderName 验证分组名称
func ValidateFolderName(name string) bool {
	return len(name) > 0 && len(name) <= 50
}

// ValidateFolderColor 验证分组颜色
func ValidateFolderColor(color string) bool {
	if color == "" {
		return true // 允许空值，使用默认颜色
	}
	// 简单的十六进制颜色验证
	if len(color) != 7 || color[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := color[i]
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
