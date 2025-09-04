package sysout

import (
	"client-app/internal/model/entity"
)

// CategoryDetailModel 分类详情模型
type CategoryDetailModel struct {
	CategoryModel
	SeoTitle    string `json:"seo_title,omitempty"`
	SeoDesc     string `json:"seo_desc,omitempty"`
	SeoKeywords string `json:"seo_keywords,omitempty"`
}

// CategoryStatsModel 分类统计模型
type CategoryStatsModel struct {
	Id               int64                    `json:"id,omitempty"`
	Name             string                   `json:"name,omitempty"`
	TotalResources   int64                    `json:"total_resources"`
	FreeResources    int64                    `json:"free_resources"`
	PaidResources    int64                    `json:"paid_resources"`
	AveragePrice     float64                  `json:"average_price"`
	AverageRating    float64                  `json:"average_rating"`
	TotalDownloads   int64                    `json:"total_downloads"`
	DownloadCount    int64                    `json:"download_count,omitempty"`
	Revenue          float64                  `json:"revenue,omitempty"`
	TypeDistribution []*TypeDistributionModel `json:"type_distribution,omitempty"`
}

// CategoryTrendingModel 热门分类模型
type CategoryTrendingModel struct {
	Id            int64   `json:"id"`
	Name          string  `json:"name"`
	Icon          string  `json:"icon,omitempty"`
	ResourceCount int64   `json:"resource_count"`
	ViewCount     int64   `json:"view_count"`
	DownloadCount int64   `json:"download_count"`
	Rank          int     `json:"rank"`
	RankChange    int     `json:"rank_change"`
	TrendingScore float64 `json:"trending_score"`
}

// CategorySearchModel 分类搜索模型
type CategorySearchModel struct {
	Id              int64   `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	ResourceCount   int64   `json:"resource_count"`
	RelevanceScore  float64 `json:"relevance_score"`
	HighlightedName string  `json:"highlighted_name"`
}

// CategoryPathModel 分类路径模型
type CategoryPathModel struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Level int    `json:"level"`
}

// CategoryRelatedModel 相关分类模型
type CategoryRelatedModel struct {
	Id            int64   `json:"id"`
	Name          string  `json:"name"`
	ResourceCount int64   `json:"resource_count"`
	Similarity    float64 `json:"similarity"`
	Reason        string  `json:"reason"`
}

// CategoriesOverviewModel 分类概览模型
type CategoriesOverviewModel struct {
	TotalCategories             int64   `json:"total_categories"`
	TotalResources              int64   `json:"total_resources"`
	TotalDownloads              int64   `json:"total_downloads"`
	AverageResourcesPerCategory float64 `json:"average_resources_per_category"`
}

// CategoryGrowthModel 分类增长模型
type CategoryGrowthModel struct {
	CategoryId   int64   `json:"category_id"`
	Name         string  `json:"name"`
	GrowthRate   float64 `json:"growth_rate"`
	NewResources int64   `json:"new_resources"`
}

// TypeDistributionModel 类型分布模型
type TypeDistributionModel struct {
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// ResourceFiltersModel 资源筛选模型
type ResourceFiltersModel struct {
	Types      []*TypeDistributionModel `json:"types"`
	PriceRange *PriceRangeModel         `json:"price_range"`
	Authors    []*AuthorFilterModel     `json:"authors"`
}

// PriceRangeModel 价格范围模型
type PriceRangeModel struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// AuthorFilterModel 作者筛选模型
type AuthorFilterModel struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// ConvertToCategoryModel 转换为分类模型
func ConvertToCategoryModel(category *entity.Category) *CategoryModel {
	if category == nil {
		return nil
	}

	model := &CategoryModel{
		Id:          category.Id,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
		Icon:        category.Icon,
		Banner:      category.Banner,
		Color:       category.Color,
		Level:       category.Level,
		ParentId:    category.ParentId,
		CreatedAt:   category.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   category.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return model
}

// ConvertToCategoryDetailModel 转换为分类详情模型
func ConvertToCategoryDetailModel(category *entity.Category) *CategoryDetailModel {
	if category == nil {
		return nil
	}

	base := ConvertToCategoryModel(category)
	return &CategoryDetailModel{
		CategoryModel: *base,
		SeoTitle:      category.SeoTitle,
		SeoDesc:       category.SeoDesc,
		SeoKeywords:   category.SeoKeywords,
	}
}

// ConvertToCategoryStatsModel 转换为分类统计模型
func ConvertToCategoryStatsModel(stats *entity.CategoryStats) *CategoryStatsModel {
	if stats == nil {
		return nil
	}

	return &CategoryStatsModel{
		TotalResources: stats.ResourceCount,
		FreeResources:  stats.FreeResources,
		PaidResources:  stats.PaidResources,
		AveragePrice:   stats.AveragePrice,
		AverageRating:  stats.AverageRating,
		TotalDownloads: stats.TotalDownloads,
		DownloadCount:  stats.DownloadCount,
		Revenue:        stats.Revenue,
	}
}

// ConvertToCategoryTrendingModel 转换为热门分类模型
func ConvertToCategoryTrendingModel(trending *entity.CategoryTrending) *CategoryTrendingModel {
	if trending == nil {
		return nil
	}

	return &CategoryTrendingModel{
		Id:            trending.Id,
		Name:          trending.Name,
		Icon:          trending.Icon,
		ViewCount:     trending.ViewCount,
		DownloadCount: trending.DownloadCount,
		Rank:          trending.Rank,
		RankChange:    trending.RankChange,
		TrendingScore: trending.TrendingScore,
	}
}

// BuildCategoryPath 构建分类路径
func BuildCategoryPath(categories []*entity.Category) []*CategoryPathModel {
	paths := make([]*CategoryPathModel, 0, len(categories))
	for _, cat := range categories {
		paths = append(paths, &CategoryPathModel{
			Id:    cat.Id,
			Name:  cat.Name,
			Slug:  cat.Slug,
			Level: cat.Level,
		})
	}
	return paths
}
