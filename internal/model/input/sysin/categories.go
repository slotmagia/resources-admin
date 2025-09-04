package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 分类列表查询输入
type CategoriesListInp struct {
	IncludeCount bool   `json:"include_count" dc:"是否包含资源数量统计"`
	Level        int    `json:"level" v:"in:1,2,3#分类层级只能是1、2、3" dc:"分类层级"`
	ParentId     *int64 `json:"parent_id" dc:"父分类ID"`
}

func (in *CategoriesListInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 分类详情查询输入
type CategoryDetailInp struct {
	CategoryId string `json:"category_id" v:"required#分类ID不能为空" dc:"分类ID或slug"`
}

func (in *CategoryDetailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 分类资源查询输入
type CategoryResourcesInp struct {
	CategoryId           string  `json:"category_id" v:"required#分类ID不能为空" dc:"分类ID或slug"`
	Page                 int     `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit                int     `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Type                 string  `json:"type" dc:"资源类型筛选"`
	SortBy               string  `json:"sort_by" v:"in:latest,popular,price,rating#排序方式无效" dc:"排序方式"`
	PriceMin             float64 `json:"price_min" v:"min:0#最低价格不能小于0" dc:"最低价格"`
	PriceMax             float64 `json:"price_max" v:"min:0#最高价格不能小于0" dc:"最高价格"`
	Rating               float64 `json:"rating" v:"between:0,5#评分在0-5之间" dc:"最低评分"`
	IncludeSubcategories bool    `json:"include_subcategories" dc:"是否包含子分类资源"`
}

func (in *CategoryResourcesInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.SortBy == "" {
		in.SortBy = "latest"
	}
	if in.PriceMax > 0 && in.PriceMin > in.PriceMax {
		in.PriceMin = 0
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 热门分类查询输入
type TrendingCategoriesInp struct {
	Period string `json:"period" v:"in:day,week,month,year#时间范围无效" dc:"时间范围"`
	Limit  int    `json:"limit" v:"between:1,50#数量限制在1-50之间" dc:"数量限制"`
	Level  int    `json:"level" v:"in:1,2,3#分类层级只能是1、2、3" dc:"分类层级筛选"`
}

func (in *TrendingCategoriesInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "week"
	}
	if in.Limit <= 0 {
		in.Limit = 10
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 搜索分类输入
type SearchCategoriesInp struct {
	Query string `json:"q" v:"required|length:1,100#搜索关键词不能为空|搜索关键词长度在1-100之间" dc:"搜索关键词"`
	Limit int    `json:"limit" v:"between:1,50#结果数量在1-50之间" dc:"结果数量"`
}

func (in *SearchCategoriesInp) Filter(ctx g.Ctx) error {
	if in.Limit <= 0 {
		in.Limit = 20
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 分类统计查询输入
type CategoriesStatsInp struct {
	Period     string `json:"period" v:"in:day,week,month,year#统计周期无效" dc:"统计周期"`
	CategoryId *int64 `json:"category_id" dc:"特定分类ID"`
}

func (in *CategoriesStatsInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 分类路径查询输入
type CategoryPathInp struct {
	CategoryId int64 `json:"category_id" v:"required|min:1#分类ID不能为空|分类ID无效" dc:"分类ID"`
}

func (in *CategoryPathInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 相关分类查询输入
type RelatedCategoriesInp struct {
	CategoryId int64 `json:"category_id" v:"required|min:1#分类ID不能为空|分类ID无效" dc:"分类ID"`
	Limit      int   `json:"limit" v:"between:1,20#推荐数量在1-20之间" dc:"推荐数量"`
}

func (in *RelatedCategoriesInp) Filter(ctx g.Ctx) error {
	if in.Limit <= 0 {
		in.Limit = 5
	}
	return g.Validator().Data(in).Run(gctx.New())
}
