package sysout

import (
	"client-app/internal/model/entity"
)

// FavoriteModel 收藏模型
type FavoriteModel struct {
	Id          int64          `json:"id"`
	Resource    *ResourceModel `json:"resource"`
	FolderId    int64          `json:"folder_id"`
	FolderName  string         `json:"folder_name"`
	Notes       string         `json:"notes,omitempty"`
	FavoritedAt string         `json:"favorited_at"`
	UpdatedAt   string         `json:"updated_at,omitempty"`
}

// FavoriteFolderModel 收藏夹分组模型
type FavoriteFolderModel struct {
	Id            int64  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	Color         string `json:"color"`
	IsDefault     bool   `json:"is_default"`
	ResourceCount int64  `json:"resource_count"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// FavoritesSummaryModel 收藏汇总模型
type FavoritesSummaryModel struct {
	TotalFavorites    int64                         `json:"total_favorites"`
	TotalValue        float64                       `json:"total_value"`
	CategoryBreakdown []*FavoriteCategoryStatsModel `json:"category_breakdown"`
}

// FavoriteCategoryStatsModel 收藏分类统计模型
type FavoriteCategoryStatsModel struct {
	Category   string  `json:"category"`
	Count      int64   `json:"count"`
	Value      float64 `json:"value"`
	Percentage float64 `json:"percentage"`
}

// FavoriteTypeStatsModel 收藏类型统计模型
type FavoriteTypeStatsModel struct {
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// FavoriteStatsOverviewModel 收藏统计概览模型
type FavoriteStatsOverviewModel struct {
	TotalFavorites int64   `json:"total_favorites"`
	TotalFolders   int64   `json:"total_folders"`
	TotalValue     float64 `json:"total_value"`
	AveragePrice   float64 `json:"average_price"`
}

// FavoriteActivityModel 收藏活动模型
type FavoriteActivityModel struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// BatchResultModel 批量操作结果模型
type BatchResultModel struct {
	ResourceId int64  `json:"resource_id,omitempty"`
	FavoriteId int64  `json:"favorite_id,omitempty"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
}

// FavoriteCheckModel 收藏检查模型
type FavoriteCheckModel struct {
	ResourceId  int64  `json:"resource_id"`
	Favorited   bool   `json:"favorited"`
	FavoriteId  int64  `json:"favorite_id,omitempty"`
	FolderId    int64  `json:"folder_id,omitempty"`
	FavoritedAt string `json:"favorited_at,omitempty"`
}

// ConvertToFavoriteModel 转换为收藏模型
func ConvertToFavoriteModel(favorite *entity.Favorite, resource *entity.Resource, folderName string) *FavoriteModel {
	if favorite == nil {
		return nil
	}

	model := &FavoriteModel{
		Id:          favorite.Id,
		FolderId:    favorite.FolderId,
		FolderName:  folderName,
		Notes:       favorite.Notes,
		FavoritedAt: favorite.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if favorite.UpdatedAt != nil {
		model.UpdatedAt = favorite.UpdatedAt.Format("2006-01-02T15:04:05Z")
	}

	if resource != nil {
		model.Resource = ConvertToResourceModel(resource)
	}

	return model
}

// ConvertToFavoriteFolderModel 转换为收藏夹分组模型
func ConvertToFavoriteFolderModel(folder *entity.FavoriteFolder) *FavoriteFolderModel {
	if folder == nil {
		return nil
	}

	return &FavoriteFolderModel{
		Id:            folder.Id,
		Name:          folder.Name,
		Description:   folder.Description,
		Color:         folder.Color,
		IsDefault:     folder.IsDefault,
		ResourceCount: 0, // 需要单独查询
		CreatedAt:     folder.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     folder.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// BuildFavoritesSummary 构建收藏汇总
func BuildFavoritesSummary(totalFavorites int64, totalValue float64, categoryStats []*FavoriteCategoryStatsModel) *FavoritesSummaryModel {
	return &FavoritesSummaryModel{
		TotalFavorites:    totalFavorites,
		TotalValue:        totalValue,
		CategoryBreakdown: categoryStats,
	}
}

// BuildFavoriteStatsOverview 构建收藏统计概览
func BuildFavoriteStatsOverview(totalFavorites, totalFolders int64, totalValue, averagePrice float64) *FavoriteStatsOverviewModel {
	return &FavoriteStatsOverviewModel{
		TotalFavorites: totalFavorites,
		TotalFolders:   totalFolders,
		TotalValue:     totalValue,
		AveragePrice:   averagePrice,
	}
}
