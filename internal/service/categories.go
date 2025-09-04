package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type ICategories interface {
	// 分类基础功能
	GetCategories(ctx context.Context, in *sysin.CategoriesListInp) (categories []*sysout.CategoryModel, err error)
	GetCategory(ctx context.Context, in *sysin.CategoryDetailInp) (category *sysout.CategoryDetailModel, statistics *sysout.CategoryStatsModel, subcategories []*sysout.CategoryModel, err error)
	GetCategoryResources(ctx context.Context, in *sysin.CategoryResourcesInp) (category *sysout.CategoryModel, resources []*sysout.ResourceModel, pagination *sysout.PaginationModel, filters *sysout.ResourceFiltersModel, err error)

	// 分类发现功能
	GetTrendingCategories(ctx context.Context, in *sysin.TrendingCategoriesInp) (period string, categories []*sysout.CategoryTrendingModel, updatedAt string, err error)
	SearchCategories(ctx context.Context, in *sysin.SearchCategoriesInp) (query string, categories []*sysout.CategorySearchModel, err error)

	// 分类统计功能
	GetCategoriesStats(ctx context.Context, in *sysin.CategoriesStatsInp) (overview *sysout.CategoriesOverviewModel, topCategories []*sysout.CategoryStatsModel, categoryGrowth []*sysout.CategoryGrowthModel, typeDistribution []*sysout.TypeDistributionModel, err error)

	// 分类导航功能
	GetCategoryPath(ctx context.Context, in *sysin.CategoryPathInp) (path []*sysout.CategoryPathModel, err error)
	GetRelatedCategories(ctx context.Context, in *sysin.RelatedCategoriesInp) (category *sysout.CategoryModel, related []*sysout.CategoryRelatedModel, err error)
}

var serviceCategories ICategories

func Categories() ICategories {
	return serviceCategories
}

func RegisterCategories(i ICategories) {
	serviceCategories = i
}
