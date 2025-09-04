package categories

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取分类列表请求
type GetCategoriesReq struct {
	g.Meta `path:"/categories" method:"get" summary:"获取分类列表" tags:"分类管理"`
	sysin.CategoriesListInp
}

type GetCategoriesRes struct {
	Categories []*sysout.CategoryModel `json:"categories"`
}

// 获取分类详情请求
type GetCategoryReq struct {
	g.Meta `path:"/categories/{categoryId}" method:"get" summary:"获取分类详情" tags:"分类管理"`
	sysin.CategoryDetailInp
}

type GetCategoryRes struct {
	Category      *sysout.CategoryDetailModel `json:"category"`
	Statistics    *sysout.CategoryStatsModel  `json:"statistics"`
	Subcategories []*sysout.CategoryModel     `json:"subcategories"`
}

// 获取分类资源请求
type GetCategoryResourcesReq struct {
	g.Meta `path:"/categories/{categoryId}/resources" method:"get" summary:"获取分类资源" tags:"分类管理"`
	sysin.CategoryResourcesInp
}

type GetCategoryResourcesRes struct {
	Category   *sysout.CategoryModel        `json:"category"`
	Resources  []*sysout.ResourceModel      `json:"resources"`
	Pagination *sysout.PaginationModel      `json:"pagination"`
	Filters    *sysout.ResourceFiltersModel `json:"filters"`
}

// 获取热门分类请求
type GetTrendingCategoriesReq struct {
	g.Meta `path:"/categories/trending" method:"get" summary:"获取热门分类" tags:"分类管理"`
	sysin.TrendingCategoriesInp
}

type GetTrendingCategoriesRes struct {
	Period     string                          `json:"period"`
	Categories []*sysout.CategoryTrendingModel `json:"categories"`
	UpdatedAt  string                          `json:"updated_at"`
}

// 搜索分类请求
type SearchCategoriesReq struct {
	g.Meta `path:"/categories/search" method:"get" summary:"搜索分类" tags:"分类管理"`
	sysin.SearchCategoriesInp
}

type SearchCategoriesRes struct {
	Query      string                        `json:"query"`
	Categories []*sysout.CategorySearchModel `json:"categories"`
}

// 获取分类统计请求
type GetCategoriesStatsReq struct {
	g.Meta `path:"/categories/stats" method:"get" summary:"获取分类统计" tags:"分类管理"`
	sysin.CategoriesStatsInp
}

type GetCategoriesStatsRes struct {
	Overview         *sysout.CategoriesOverviewModel `json:"overview"`
	TopCategories    []*sysout.CategoryStatsModel    `json:"top_categories"`
	CategoryGrowth   []*sysout.CategoryGrowthModel   `json:"category_growth"`
	TypeDistribution []*sysout.TypeDistributionModel `json:"type_distribution"`
}

// 获取分类路径请求
type GetCategoryPathReq struct {
	g.Meta `path:"/categories/{categoryId}/path" method:"get" summary:"获取分类路径" tags:"分类管理"`
	sysin.CategoryPathInp
}

type GetCategoryPathRes struct {
	Path []*sysout.CategoryPathModel `json:"path"`
}

// 获取相关分类请求
type GetRelatedCategoriesReq struct {
	g.Meta `path:"/categories/{categoryId}/related" method:"get" summary:"获取相关分类" tags:"分类管理"`
	sysin.RelatedCategoriesInp
}

type GetRelatedCategoriesRes struct {
	Category *sysout.CategoryModel          `json:"category"`
	Related  []*sysout.CategoryRelatedModel `json:"related"`
}
