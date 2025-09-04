package api

import (
	categories "client-app/internal/api/v1/categories"
	"client-app/internal/service"
	"context"
)

// 分类控制器
type cCategories struct{}

func Categories() *cCategories {
	return &cCategories{}
}

// GetCategories 获取分类列表
func (c *cCategories) GetCategories(ctx context.Context, req *categories.GetCategoriesReq) (res *categories.GetCategoriesRes, err error) {
	list, err := service.Categories().GetCategories(ctx, &req.CategoriesListInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetCategoriesRes{
		Categories: list,
	}, nil
}

// GetCategory 获取分类详情
func (c *cCategories) GetCategory(ctx context.Context, req *categories.GetCategoryReq) (res *categories.GetCategoryRes, err error) {
	category, statistics, subcategories, err := service.Categories().GetCategory(ctx, &req.CategoryDetailInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetCategoryRes{
		Category:      category,
		Statistics:    statistics,
		Subcategories: subcategories,
	}, nil
}

// GetCategoryResources 获取分类资源
func (c *cCategories) GetCategoryResources(ctx context.Context, req *categories.GetCategoryResourcesReq) (res *categories.GetCategoryResourcesRes, err error) {
	category, resources, pagination, filters, err := service.Categories().GetCategoryResources(ctx, &req.CategoryResourcesInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetCategoryResourcesRes{
		Category:   category,
		Resources:  resources,
		Pagination: pagination,
		Filters:    filters,
	}, nil
}

// GetTrendingCategories 获取热门分类
func (c *cCategories) GetTrendingCategories(ctx context.Context, req *categories.GetTrendingCategoriesReq) (res *categories.GetTrendingCategoriesRes, err error) {
	period, list, updatedAt, err := service.Categories().GetTrendingCategories(ctx, &req.TrendingCategoriesInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetTrendingCategoriesRes{
		Period:     period,
		Categories: list,
		UpdatedAt:  updatedAt,
	}, nil
}

// SearchCategories 搜索分类
func (c *cCategories) SearchCategories(ctx context.Context, req *categories.SearchCategoriesReq) (res *categories.SearchCategoriesRes, err error) {
	query, list, err := service.Categories().SearchCategories(ctx, &req.SearchCategoriesInp)
	if err != nil {
		return nil, err
	}

	return &categories.SearchCategoriesRes{
		Query:      query,
		Categories: list,
	}, nil
}

// GetCategoriesStats 获取分类统计
func (c *cCategories) GetCategoriesStats(ctx context.Context, req *categories.GetCategoriesStatsReq) (res *categories.GetCategoriesStatsRes, err error) {
	overview, topCategories, categoryGrowth, typeDistribution, err := service.Categories().GetCategoriesStats(ctx, &req.CategoriesStatsInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetCategoriesStatsRes{
		Overview:         overview,
		TopCategories:    topCategories,
		CategoryGrowth:   categoryGrowth,
		TypeDistribution: typeDistribution,
	}, nil
}

// GetCategoryPath 获取分类路径
func (c *cCategories) GetCategoryPath(ctx context.Context, req *categories.GetCategoryPathReq) (res *categories.GetCategoryPathRes, err error) {
	path, err := service.Categories().GetCategoryPath(ctx, &req.CategoryPathInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetCategoryPathRes{
		Path: path,
	}, nil
}

// GetRelatedCategories 获取相关分类
func (c *cCategories) GetRelatedCategories(ctx context.Context, req *categories.GetRelatedCategoriesReq) (res *categories.GetRelatedCategoriesRes, err error) {
	category, related, err := service.Categories().GetRelatedCategories(ctx, &req.RelatedCategoriesInp)
	if err != nil {
		return nil, err
	}

	return &categories.GetRelatedCategoriesRes{
		Category: category,
		Related:  related,
	}, nil
}
