package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type ISearch interface {
	// 搜索功能
	Search(ctx context.Context, in *sysin.SearchInp) (results []*sysout.SearchResultModel, pagination *sysout.PaginationModel, facets *sysout.SearchFacetsModel, searchTime float64, suggestions []string, err error)
	GetSuggestions(ctx context.Context, in *sysin.SuggestionsInp) (suggestions []*sysout.SearchSuggestionModel, responseTime float64, err error)
	GetTrendingKeywords(ctx context.Context, in *sysin.TrendingSearchInp) (keywords []*sysout.TrendingKeywordModel, updatedAt string, err error)

	// 搜索历史
	GetSearchHistory(ctx context.Context, in *sysin.SearchHistoryInp) (history []*sysout.SearchHistoryModel, err error)
	SaveSearch(ctx context.Context, in *sysin.SaveSearchInp) (err error)
	ClearSearchHistory(ctx context.Context, in *sysin.ClearHistoryInp) (err error)
}

var serviceSearch ISearch

func Search() ISearch {
	return serviceSearch
}

func RegisterSearch(i ISearch) {
	serviceSearch = i
}
