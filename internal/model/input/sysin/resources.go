package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 资源列表输入
type ResourceListInp struct {
	Page       int    `json:"page" dc:"页码"`
	PageSize   int    `json:"page_size" dc:"每页数量"`
	CategoryId int    `json:"category_id" dc:"分类ID"`
	Keyword    string `json:"keyword" dc:"搜索关键词"`
	SortBy     string `json:"sort_by" dc:"排序方式：latest,popular,rating,price,created_at,downloads"`
	SortOrder  string `json:"sort_order" dc:"排序顺序：asc,desc"`
}

func (in *ResourceListInp) Filter(ctx g.Ctx) error {
	// 设置默认值
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	if in.SortBy == "" {
		in.SortBy = "latest"
	}
	if in.SortOrder == "" {
		in.SortOrder = "desc"
	}

	// 验证参数范围
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 || in.PageSize > 100 {
		in.PageSize = 20
	}

	// 验证排序字段
	validSortBy := []string{"latest", "popular", "rating", "price", "created_at", "downloads"}
	isValidSort := false
	for _, sort := range validSortBy {
		if in.SortBy == sort {
			isValidSort = true
			break
		}
	}
	if !isValidSort {
		in.SortBy = "latest"
	}

	// 验证排序顺序
	if in.SortOrder != "asc" && in.SortOrder != "desc" {
		in.SortOrder = "desc"
	}

	return nil
}

// 资源详情输入
type ResourceDetailInp struct {
	Id int `json:"id" v:"required|min:1#资源ID不能为空" dc:"资源ID"`
}

func (in *ResourceDetailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 资源搜索输入
type ResourceSearchInp struct {
	Q        string  `json:"q" dc:"搜索关键词"`
	Page     int     `json:"page" dc:"页码"`
	Limit    int     `json:"limit" dc:"每页数量"`
	Category string  `json:"category" dc:"分类筛选"`
	Type     string  `json:"type" dc:"类型筛选"`
	PriceMin float64 `json:"priceMin" dc:"最低价格"`
	PriceMax float64 `json:"priceMax" dc:"最高价格"`
	Rating   float64 `json:"rating" dc:"最低评分"`
	SortBy   string  `json:"sortBy" dc:"排序方式：relevance/latest/popular/price/rating"`
}

func (in *ResourceSearchInp) Filter(ctx g.Ctx) error {
	// 设置默认值
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.SortBy == "" {
		in.SortBy = "relevance"
	}

	// 验证参数范围
	if in.Page < 1 {
		in.Page = 1
	}
	if in.Limit < 1 || in.Limit > 100 {
		in.Limit = 20
	}
	if in.PriceMin < 0 {
		in.PriceMin = 0
	}
	if in.PriceMax < 0 {
		in.PriceMax = 0
	}
	if in.Rating < 0 {
		in.Rating = 0
	}
	if in.Rating > 5 {
		in.Rating = 5
	}

	// 验证排序方式
	validSortBy := []string{"relevance", "latest", "popular", "price", "rating"}
	isValidSort := false
	for _, sort := range validSortBy {
		if in.SortBy == sort {
			isValidSort = true
			break
		}
	}
	if !isValidSort {
		in.SortBy = "relevance"
	}

	return nil
}

// 热门资源输入
type PopularResourcesInp struct {
	Limit int `json:"limit" dc:"限制数量"`
	Days  int `json:"days" dc:"统计天数"`
}

func (in *PopularResourcesInp) Filter(ctx g.Ctx) error {
	if in.Limit <= 0 {
		in.Limit = 10
	}
	if in.Days <= 0 {
		in.Days = 7
	}
	return nil
}

// 资源评论输入
type ResourceCommentsInp struct {
	ResourceId int `json:"resource_id" v:"required|min:1#资源ID不能为空" dc:"资源ID"`
	Page       int `json:"page" dc:"页码"`
	PageSize   int `json:"page_size" dc:"每页数量"`
}

func (in *ResourceCommentsInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 10
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 资源下载输入
type ResourceDownloadInp struct {
	ResourceId int `json:"resource_id" v:"required|min:1#资源ID不能为空" dc:"资源ID"`
}

func (in *ResourceDownloadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
