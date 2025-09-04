package api

import (
	search "client-app/internal/api/v1/search"
	"client-app/internal/service"
	"context"
)

// 搜索服务控制器
type cSearch struct{}

func Search() *cSearch {
	return &cSearch{}
}

// Search 全文搜索
func (c *cSearch) Search(ctx context.Context, req *search.SearchReq) (res *search.SearchRes, err error) {
	results, pagination, facets, searchTime, suggestions, err := service.Search().Search(ctx, &req.SearchInp)
	if err != nil {
		return nil, err
	}

	return &search.SearchRes{
		Query:       req.Q,
		Results:     results,
		Pagination:  pagination,
		Facets:      facets,
		SearchTime:  searchTime,
		Suggestions: suggestions,
	}, nil
}

// Suggestions 搜索建议
func (c *cSearch) Suggestions(ctx context.Context, req *search.SuggestionsReq) (res *search.SuggestionsRes, err error) {
	suggestions, responseTime, err := service.Search().GetSuggestions(ctx, &req.SuggestionsInp)
	if err != nil {
		return nil, err
	}

	return &search.SuggestionsRes{
		Query:        req.Q,
		Suggestions:  suggestions,
		ResponseTime: responseTime,
	}, nil
}

// Trending 热门搜索
func (c *cSearch) Trending(ctx context.Context, req *search.TrendingReq) (res *search.TrendingRes, err error) {
	keywords, updatedAt, err := service.Search().GetTrendingKeywords(ctx, &req.TrendingSearchInp)
	if err != nil {
		return nil, err
	}

	return &search.TrendingRes{
		Period:    req.Period,
		Keywords:  keywords,
		UpdatedAt: updatedAt,
	}, nil
}

// SearchHistory 搜索历史
func (c *cSearch) SearchHistory(ctx context.Context, req *search.SearchHistoryReq) (res *search.SearchHistoryRes, err error) {
	history, err := service.Search().GetSearchHistory(ctx, &req.SearchHistoryInp)
	if err != nil {
		return nil, err
	}

	return &search.SearchHistoryRes{
		History: history,
	}, nil
}

// SaveSearch 保存搜索
func (c *cSearch) SaveSearch(ctx context.Context, req *search.SaveSearchReq) (res *search.SaveSearchRes, err error) {
	err = service.Search().SaveSearch(ctx, &req.SaveSearchInp)
	if err != nil {
		return nil, err
	}

	return &search.SaveSearchRes{
		Message: "搜索记录已保存",
	}, nil
}

// ClearHistory 清除搜索历史
func (c *cSearch) ClearHistory(ctx context.Context, req *search.ClearHistoryReq) (res *search.ClearHistoryRes, err error) {
	err = service.Search().ClearSearchHistory(ctx, &req.ClearHistoryInp)
	if err != nil {
		return nil, err
	}

	return &search.ClearHistoryRes{
		Message: "搜索历史已清除",
	}, nil
}
