package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sCategories struct{}

func init() {
	service.RegisterCategories(NewCategories())
}

func NewCategories() *sCategories {
	return &sCategories{}
}

// GetCategories 获取分类列表
func (s *sCategories) GetCategories(ctx context.Context, in *sysin.CategoriesListInp) ([]*sysout.CategoryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 构建查询条件
	query := g.DB().Model("categories").Where("deleted_at IS NULL AND status = ?", entity.CategoryStatusActive)

	// 层级筛选
	if in.Level > 0 {
		query = query.Where("level = ?", in.Level)
	}

	// 父分类筛选
	if in.ParentId != nil {
		query = query.Where("parent_id = ?", *in.ParentId)
	} else if in.Level == 1 {
		query = query.Where("parent_id IS NULL")
	}

	// 排序
	query = query.Order("sort_order ASC, id ASC")

	// 查询分类
	var categories []*entity.Category
	err := query.Scan(&categories)
	if err != nil {
		return nil, gerror.Newf("查询分类失败: %v", err)
	}

	// 转换为输出模型
	result := make([]*sysout.CategoryModel, 0, len(categories))
	for _, category := range categories {
		model := sysout.ConvertToCategoryModel(category)

		// 如果需要包含资源数量统计
		if in.IncludeCount {
			count, _ := s.getCategoryResourceCount(ctx, category.Id, true)
			model.ResourceCount = count
		}

		// 查询子分类
		if category.Level < entity.CategoryLevel3 {
			children, _ := s.getSubcategories(ctx, category.Id)
			model.Children = children
		}

		result = append(result, model)
	}

	return result, nil
}

// GetCategory 获取分类详情
func (s *sCategories) GetCategory(ctx context.Context, in *sysin.CategoryDetailInp) (*sysout.CategoryDetailModel, *sysout.CategoryStatsModel, []*sysout.CategoryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 查询分类（支持ID或slug）
	var category *entity.Category
	query := g.DB().Model("categories").Where("deleted_at IS NULL AND status = ?", entity.CategoryStatusActive)

	if gconv.Int64(in.CategoryId) > 0 {
		query = query.Where("id = ?", in.CategoryId)
	} else {
		query = query.Where("slug = ?", in.CategoryId)
	}

	err := query.Scan(&category)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询分类失败: %v", err)
	}
	if category == nil {
		return nil, nil, nil, gerror.New("分类不存在")
	}

	// 转换为详情模型
	categoryModel := sysout.ConvertToCategoryDetailModel(category)

	// 获取分类统计
	statistics, err := s.getCategoryStatistics(ctx, category.Id)
	if err != nil {
		g.Log().Warning(ctx, "获取分类统计失败:", err)
	}

	// 获取子分类
	subcategories, err := s.getSubcategories(ctx, category.Id)
	if err != nil {
		g.Log().Warning(ctx, "获取子分类失败:", err)
	}

	return categoryModel, statistics, subcategories, nil
}

// GetCategoryResources 获取分类资源
func (s *sCategories) GetCategoryResources(ctx context.Context, in *sysin.CategoryResourcesInp) (*sysout.CategoryModel, []*sysout.ResourceModel, *sysout.PaginationModel, *sysout.ResourceFiltersModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	// 查询分类
	var category *entity.Category
	query := g.DB().Model("categories").Where("deleted_at IS NULL AND status = ?", entity.CategoryStatusActive)

	if gconv.Int64(in.CategoryId) > 0 {
		query = query.Where("id = ?", in.CategoryId)
	} else {
		query = query.Where("slug = ?", in.CategoryId)
	}

	err := query.Scan(&category)
	if err != nil {
		return nil, nil, nil, nil, gerror.Newf("查询分类失败: %v", err)
	}
	if category == nil {
		return nil, nil, nil, nil, gerror.New("分类不存在")
	}

	categoryModel := sysout.ConvertToCategoryModel(category)

	// 构建资源查询条件
	resourceQuery := g.DB().Model("resources").Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished)

	// 分类筛选
	if in.IncludeSubcategories {
		// 包含子分类资源
		categoryIds := []int64{category.Id}
		subcategoryIds, _ := s.getSubcategoryIds(ctx, category.Id)
		categoryIds = append(categoryIds, subcategoryIds...)
		resourceQuery = resourceQuery.WhereIn("category_id", categoryIds)
	} else {
		resourceQuery = resourceQuery.Where("category_id = ?", category.Id)
	}

	// 类型筛选
	if in.Type != "" {
		resourceQuery = resourceQuery.Where("type = ?", in.Type)
	}

	// 价格筛选
	if in.PriceMin > 0 {
		resourceQuery = resourceQuery.Where("price >= ?", in.PriceMin)
	}
	if in.PriceMax > 0 {
		resourceQuery = resourceQuery.Where("price <= ?", in.PriceMax)
	}

	// 评分筛选
	if in.Rating > 0 {
		resourceQuery = resourceQuery.Where("rating >= ?", in.Rating)
	}

	// 排序
	switch in.SortBy {
	case "popular":
		resourceQuery = resourceQuery.Order("download_count DESC, id DESC")
	case "price":
		resourceQuery = resourceQuery.Order("price ASC, id DESC")
	case "rating":
		resourceQuery = resourceQuery.Order("rating DESC, id DESC")
	default: // latest
		resourceQuery = resourceQuery.Order("created_at DESC, id DESC")
	}

	// 分页查询
	total, err := resourceQuery.Count()
	if err != nil {
		return nil, nil, nil, nil, gerror.Newf("查询资源总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var resources []*entity.Resource
	err = resourceQuery.Offset(offset).Limit(in.Limit).Scan(&resources)
	if err != nil {
		return nil, nil, nil, nil, gerror.Newf("查询资源失败: %v", err)
	}

	// 转换为输出模型
	resourceModels := make([]*sysout.ResourceModel, 0, len(resources))
	for _, resource := range resources {
		model := sysout.ConvertToResourceModel(resource)
		resourceModels = append(resourceModels, model)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	// 构建筛选信息
	filters, err := s.buildResourceFilters(ctx, category.Id, in.IncludeSubcategories)
	if err != nil {
		g.Log().Warning(ctx, "构建筛选信息失败:", err)
	}

	return categoryModel, resourceModels, pagination, filters, nil
}

// GetTrendingCategories 获取热门分类
func (s *sCategories) GetTrendingCategories(ctx context.Context, in *sysin.TrendingCategoriesInp) (string, []*sysout.CategoryTrendingModel, string, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", nil, "", err
	}

	// 构建查询条件
	query := g.DB().Model("categories c").
		LeftJoin("category_stats cs", "c.id = cs.category_id").
		Where("c.deleted_at IS NULL AND c.status = ?", entity.CategoryStatusActive)

	// 层级筛选
	if in.Level > 0 {
		query = query.Where("c.level = ?", in.Level)
	}

	// 根据时间范围计算热门分数（简化实现）
	var scoreField string
	switch in.Period {
	case "day":
		scoreField = "cs.view_count * 0.6 + cs.download_count * 0.4"
	case "week":
		scoreField = "cs.view_count * 0.5 + cs.download_count * 0.5"
	case "month":
		scoreField = "cs.view_count * 0.4 + cs.download_count * 0.6"
	default: // year
		scoreField = "cs.download_count * 0.7 + cs.view_count * 0.3"
	}

	// 查询热门分类
	var results []map[string]interface{}
	err := query.Fields("c.*, cs.view_count, cs.download_count, " + scoreField + " as trending_score").
		Order("trending_score DESC, c.id ASC").
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return "", nil, "", gerror.Newf("查询热门分类失败: %v", err)
	}

	// 转换为输出模型
	categories := make([]*sysout.CategoryTrendingModel, 0, len(results))
	for i, result := range results {
		model := &sysout.CategoryTrendingModel{
			Id:            gconv.Int64(result["id"]),
			Name:          gconv.String(result["name"]),
			Icon:          gconv.String(result["icon"]),
			ViewCount:     gconv.Int64(result["view_count"]),
			DownloadCount: gconv.Int64(result["download_count"]),
			Rank:          i + 1,
			RankChange:    0, // 简化实现，实际需要对比历史数据
			TrendingScore: gconv.Float64(result["trending_score"]),
		}
		categories = append(categories, model)
	}

	updatedAt := gtime.Now().Format("2006-01-02T15:04:05Z")
	return in.Period, categories, updatedAt, nil
}

// SearchCategories 搜索分类
func (s *sCategories) SearchCategories(ctx context.Context, in *sysin.SearchCategoriesInp) (string, []*sysout.CategorySearchModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", nil, err
	}

	// 构建搜索查询
	query := g.DB().Model("categories c").
		LeftJoin("category_stats cs", "c.id = cs.category_id").
		Where("c.deleted_at IS NULL AND c.status = ?", entity.CategoryStatusActive)

	// 搜索条件（简化实现，实际应该使用全文搜索）
	searchPattern := "%" + in.Query + "%"
	query = query.Where("c.name LIKE ? OR c.description LIKE ?", searchPattern, searchPattern)

	// 查询结果
	var results []map[string]interface{}
	err := query.Fields("c.*, cs.resource_count, 1.0 as relevance_score").
		Order("cs.resource_count DESC, c.id ASC").
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return "", nil, gerror.Newf("搜索分类失败: %v", err)
	}

	// 转换为输出模型
	categories := make([]*sysout.CategorySearchModel, 0, len(results))
	for _, result := range results {
		name := gconv.String(result["name"])
		highlightedName := strings.ReplaceAll(name, in.Query, "<em>"+in.Query+"</em>")

		model := &sysout.CategorySearchModel{
			Id:              gconv.Int64(result["id"]),
			Name:            name,
			Description:     gconv.String(result["description"]),
			ResourceCount:   gconv.Int64(result["resource_count"]),
			RelevanceScore:  gconv.Float64(result["relevance_score"]),
			HighlightedName: highlightedName,
		}
		categories = append(categories, model)
	}

	return in.Query, categories, nil
}

// GetCategoriesStats 获取分类统计
func (s *sCategories) GetCategoriesStats(ctx context.Context, in *sysin.CategoriesStatsInp) (*sysout.CategoriesOverviewModel, []*sysout.CategoryStatsModel, []*sysout.CategoryGrowthModel, []*sysout.TypeDistributionModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取概览统计
	overview, err := s.getCategoriesOverview(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取热门分类
	topCategories, err := s.getTopCategories(ctx, 10)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取分类增长数据（简化实现）
	categoryGrowth, err := s.getCategoryGrowth(ctx, in.Period)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取类型分布
	typeDistribution, err := s.getTypeDistribution(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return overview, topCategories, categoryGrowth, typeDistribution, nil
}

// GetCategoryPath 获取分类路径
func (s *sCategories) GetCategoryPath(ctx context.Context, in *sysin.CategoryPathInp) ([]*sysout.CategoryPathModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 递归查询分类路径
	path, err := s.buildCategoryPath(ctx, in.CategoryId)
	if err != nil {
		return nil, err
	}

	return path, nil
}

// GetRelatedCategories 获取相关分类
func (s *sCategories) GetRelatedCategories(ctx context.Context, in *sysin.RelatedCategoriesInp) (*sysout.CategoryModel, []*sysout.CategoryRelatedModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, err
	}

	// 查询当前分类
	var category *entity.Category
	err := g.DB().Model("categories").Where("id = ? AND deleted_at IS NULL", in.CategoryId).Scan(&category)
	if err != nil {
		return nil, nil, gerror.Newf("查询分类失败: %v", err)
	}
	if category == nil {
		return nil, nil, gerror.New("分类不存在")
	}

	categoryModel := sysout.ConvertToCategoryModel(category)

	// 查找相关分类（简化实现）
	related, err := s.findRelatedCategories(ctx, category, in.Limit)
	if err != nil {
		return nil, nil, err
	}

	return categoryModel, related, nil
}

// 辅助方法

// getCategoryResourceCount 获取分类资源数量
func (s *sCategories) getCategoryResourceCount(ctx context.Context, categoryId int64, includeSubcategories bool) (int64, error) {
	query := g.DB().Model("resources").Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished)

	if includeSubcategories {
		categoryIds := []int64{categoryId}
		subcategoryIds, _ := s.getSubcategoryIds(ctx, categoryId)
		categoryIds = append(categoryIds, subcategoryIds...)
		query = query.WhereIn("category_id", categoryIds)
	} else {
		query = query.Where("category_id = ?", categoryId)
	}

	count, err := query.Count()
	return int64(count), err
}

// getSubcategories 获取子分类
func (s *sCategories) getSubcategories(ctx context.Context, parentId int64) ([]*sysout.CategoryModel, error) {
	var categories []*entity.Category
	err := g.DB().Model("categories").
		Where("parent_id = ? AND deleted_at IS NULL AND status = ?", parentId, entity.CategoryStatusActive).
		Order("sort_order ASC, id ASC").
		Scan(&categories)
	if err != nil {
		return nil, err
	}

	result := make([]*sysout.CategoryModel, 0, len(categories))
	for _, category := range categories {
		model := sysout.ConvertToCategoryModel(category)
		count, _ := s.getCategoryResourceCount(ctx, category.Id, false)
		model.ResourceCount = count
		result = append(result, model)
	}

	return result, nil
}

// getSubcategoryIds 获取所有子分类ID
func (s *sCategories) getSubcategoryIds(ctx context.Context, parentId int64) ([]int64, error) {
	var ids []int64
	err := g.DB().Model("categories").
		Fields("id").
		Where("parent_id = ? AND deleted_at IS NULL AND status = ?", parentId, entity.CategoryStatusActive).
		Scan(&ids)
	return ids, err
}

// getCategoryStatistics 获取分类统计
func (s *sCategories) getCategoryStatistics(ctx context.Context, categoryId int64) (*sysout.CategoryStatsModel, error) {
	// 简化实现，实际应该从统计表查询
	totalResources, _ := s.getCategoryResourceCount(ctx, categoryId, true)

	return &sysout.CategoryStatsModel{
		TotalResources: totalResources,
		FreeResources:  totalResources / 3,     // 模拟数据
		PaidResources:  totalResources * 2 / 3, // 模拟数据
		AveragePrice:   89.50,                  // 模拟数据
		AverageRating:  4.6,                    // 模拟数据
		TotalDownloads: totalResources * 10,    // 模拟数据
	}, nil
}

// buildResourceFilters 构建资源筛选信息
func (s *sCategories) buildResourceFilters(ctx context.Context, categoryId int64, includeSubcategories bool) (*sysout.ResourceFiltersModel, error) {
	// 简化实现
	return &sysout.ResourceFiltersModel{
		Types: []*sysout.TypeDistributionModel{
			{Type: "video", Name: "视频教程", Count: 89, Percentage: 57.1},
			{Type: "document", Name: "技术文档", Count: 34, Percentage: 21.8},
		},
		PriceRange: &sysout.PriceRangeModel{Min: 0, Max: 299},
		Authors: []*sysout.AuthorFilterModel{
			{Id: 123, Name: "张老师", Count: 8},
		},
	}, nil
}

// getCategoriesOverview 获取分类概览
func (s *sCategories) getCategoriesOverview(ctx context.Context) (*sysout.CategoriesOverviewModel, error) {
	totalCategories, _ := g.DB().Model("categories").Where("deleted_at IS NULL AND status = ?", entity.CategoryStatusActive).Count()
	totalResources, _ := g.DB().Model("resources").Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished).Count()

	return &sysout.CategoriesOverviewModel{
		TotalCategories:             int64(totalCategories),
		TotalResources:              int64(totalResources),
		TotalDownloads:              123456, // 模拟数据
		AverageResourcesPerCategory: float64(totalResources) / float64(totalCategories),
	}, nil
}

// getTopCategories 获取热门分类
func (s *sCategories) getTopCategories(ctx context.Context, limit int) ([]*sysout.CategoryStatsModel, error) {
	// 简化实现
	return []*sysout.CategoryStatsModel{
		{Id: 1, Name: "前端开发", TotalResources: 156, DownloadCount: 12345, Revenue: 15678.90},
	}, nil
}

// getCategoryGrowth 获取分类增长数据
func (s *sCategories) getCategoryGrowth(ctx context.Context, period string) ([]*sysout.CategoryGrowthModel, error) {
	// 简化实现
	return []*sysout.CategoryGrowthModel{
		{CategoryId: 1, Name: "人工智能", GrowthRate: 45.2, NewResources: 23},
	}, nil
}

// getTypeDistribution 获取类型分布
func (s *sCategories) getTypeDistribution(ctx context.Context) ([]*sysout.TypeDistributionModel, error) {
	// 简化实现
	return []*sysout.TypeDistributionModel{
		{Type: "video", Name: "视频教程", Count: 1234, Percentage: 52.7},
		{Type: "document", Name: "技术文档", Count: 567, Percentage: 24.2},
	}, nil
}

// buildCategoryPath 构建分类路径
func (s *sCategories) buildCategoryPath(ctx context.Context, categoryId int64) ([]*sysout.CategoryPathModel, error) {
	var path []*sysout.CategoryPathModel
	currentId := categoryId

	for currentId > 0 {
		var category *entity.Category
		err := g.DB().Model("categories").Where("id = ? AND deleted_at IS NULL", currentId).Scan(&category)
		if err != nil || category == nil {
			break
		}

		pathItem := &sysout.CategoryPathModel{
			Id:    category.Id,
			Name:  category.Name,
			Slug:  category.Slug,
			Level: category.Level,
		}

		// 插入到路径开头
		path = append([]*sysout.CategoryPathModel{pathItem}, path...)

		// 继续查找父分类
		if category.ParentId != nil {
			currentId = *category.ParentId
		} else {
			break
		}
	}

	return path, nil
}

// findRelatedCategories 查找相关分类
func (s *sCategories) findRelatedCategories(ctx context.Context, category *entity.Category, limit int) ([]*sysout.CategoryRelatedModel, error) {
	// 简化实现：查找同级分类
	query := g.DB().Model("categories").
		Where("deleted_at IS NULL AND status = ? AND id != ?", entity.CategoryStatusActive, category.Id)

	if category.ParentId != nil {
		query = query.Where("parent_id = ?", *category.ParentId)
	} else {
		query = query.Where("parent_id IS NULL AND level = ?", category.Level)
	}

	var categories []*entity.Category
	err := query.Limit(limit).Scan(&categories)
	if err != nil {
		return nil, err
	}

	result := make([]*sysout.CategoryRelatedModel, 0, len(categories))
	for _, cat := range categories {
		count, _ := s.getCategoryResourceCount(ctx, cat.Id, false)
		model := &sysout.CategoryRelatedModel{
			Id:            cat.Id,
			Name:          cat.Name,
			ResourceCount: count,
			Similarity:    0.85, // 模拟相似度
			Reason:        "同级分类",
		}
		result = append(result, model)
	}

	return result, nil
}
