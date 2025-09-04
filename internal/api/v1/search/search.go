package search

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 全文搜索请求
type SearchReq struct {
	g.Meta `path:"/search" method:"get" summary:"全文搜索" tags:"搜索服务"`
	sysin.SearchInp
}

type SearchRes struct {
	Query       string                      `json:"query"`
	Results     []*sysout.SearchResultModel `json:"results"`
	Pagination  *sysout.PaginationModel     `json:"pagination"`
	Facets      *sysout.SearchFacetsModel   `json:"facets"`
	SearchTime  float64                     `json:"search_time"`
	Suggestions []string                    `json:"suggestions"`
}

// 搜索建议请求
type SuggestionsReq struct {
	g.Meta `path:"/search/suggestions" method:"get" summary:"搜索建议" tags:"搜索服务"`
	sysin.SuggestionsInp
}

type SuggestionsRes struct {
	Query        string                          `json:"query"`
	Suggestions  []*sysout.SearchSuggestionModel `json:"suggestions"`
	ResponseTime float64                         `json:"response_time"`
}

// 热门搜索请求
type TrendingReq struct {
	g.Meta `path:"/search/trending" method:"get" summary:"热门搜索" tags:"搜索服务"`
	sysin.TrendingSearchInp
}

type TrendingRes struct {
	Period    string                         `json:"period"`
	Keywords  []*sysout.TrendingKeywordModel `json:"keywords"`
	UpdatedAt string                         `json:"updated_at"`
}

// 搜索历史请求
type SearchHistoryReq struct {
	g.Meta `path:"/search/history" method:"get" summary:"搜索历史" tags:"搜索服务"`
	sysin.SearchHistoryInp
}

type SearchHistoryRes struct {
	History []*sysout.SearchHistoryModel `json:"history"`
}

// 保存搜索请求
type SaveSearchReq struct {
	g.Meta `path:"/search/history" method:"post" summary:"保存搜索" tags:"搜索服务"`
	sysin.SaveSearchInp
}

type SaveSearchRes struct {
	Message string `json:"message"`
}

// 清除搜索历史请求
type ClearHistoryReq struct {
	g.Meta `path:"/search/history" method:"delete" summary:"清除搜索历史" tags:"搜索服务"`
	sysin.ClearHistoryInp
}

type ClearHistoryRes struct {
	Message string `json:"message"`
}
