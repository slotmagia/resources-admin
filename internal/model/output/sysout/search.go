package sysout

import (
	"client-app/internal/model/entity"
	"strings"
)

// SearchResultModel 搜索结果模型
type SearchResultModel struct {
	Id                     int64              `json:"id"`
	Title                  string             `json:"title"`
	Description            string             `json:"description"`
	Type                   string             `json:"type"`
	Category               string             `json:"category"`
	Thumbnail              string             `json:"thumbnail"`
	Price                  float64            `json:"price"`
	OriginalPrice          float64            `json:"original_price,omitempty"`
	Author                 *SearchAuthorModel `json:"author"`
	Stats                  *SearchStatsModel  `json:"stats"`
	Tags                   []string           `json:"tags"`
	CreatedAt              string             `json:"created_at"`
	RelevanceScore         float64            `json:"relevance_score"`
	HighlightedTitle       string             `json:"highlighted_title,omitempty"`
	HighlightedDescription string             `json:"highlighted_description,omitempty"`
}

// SearchAuthorModel 和 SearchStatsModel 已在 resources.go 中定义

// SearchFacetsModel 搜索分面模型
type SearchFacetsModel struct {
	Categories  []*SearchFacetModel       `json:"categories"`
	Types       []*SearchTypeFacetModel   `json:"types"`
	PriceRanges []*SearchPriceRangeModel  `json:"price_ranges"`
	Authors     []*SearchAuthorFacetModel `json:"authors"`
}

// SearchFacetModel 搜索分面项模型
type SearchFacetModel struct {
	Name     string `json:"name"`
	Count    int64  `json:"count"`
	Selected bool   `json:"selected"`
}

// SearchTypeFacetModel 搜索类型分面模型
type SearchTypeFacetModel struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Count    int64  `json:"count"`
	Selected bool   `json:"selected"`
}

// SearchPriceRangeModel 搜索价格范围模型
type SearchPriceRangeModel struct {
	Range string `json:"range"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// SearchAuthorFacetModel 搜索作者分面模型
type SearchAuthorFacetModel struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// SearchSuggestionModel 搜索建议模型
type SearchSuggestionModel struct {
	Text        string `json:"text"`
	Type        string `json:"type"`
	Count       int64  `json:"count"`
	Highlighted string `json:"highlighted,omitempty"`
}

// TrendingKeywordModel 热门关键词模型
type TrendingKeywordModel struct {
	Keyword     string `json:"keyword"`
	SearchCount int64  `json:"search_count"`
	Rank        int    `json:"rank"`
	RankChange  int    `json:"rank_change"`
	Category    string `json:"category,omitempty"`
}

// SearchHistoryModel 搜索历史模型
type SearchHistoryModel struct {
	Keyword     string `json:"keyword"`
	SearchedAt  string `json:"searched_at"`
	ResultCount int    `json:"result_count"`
}

// ConvertToSearchResultModel 转换为搜索结果模型
func ConvertToSearchResultModel(resource *entity.Resource, user *entity.User, keyword string) *SearchResultModel {
	if resource == nil {
		return nil
	}

	model := &SearchResultModel{
		Id:             int64(resource.Id),
		Title:          resource.Title,
		Description:    resource.Description,
		Type:           resource.Type,
		Category:       "", // 需要从分类表获取
		Thumbnail:      resource.Thumbnail,
		Price:          resource.Price,
		OriginalPrice:  resource.OriginalPrice,
		CreatedAt:      resource.CreatedAt.Format("2006-01-02T15:04:05Z"),
		RelevanceScore: 1.0, // 简化处理，实际应该计算相关性得分
	}

	// 处理标签
	if resource.Tags != "" {
		model.Tags = strings.Split(resource.Tags, ",")
	}

	// 处理作者信息
	if user != nil {
		model.Author = &SearchAuthorModel{
			Id:       user.Id,
			Name:     user.Name,
			Verified: user.IsEmailVerified(),
		}
	}

	// 处理统计信息（这些数据需要从 resource_stats 表获取）
	model.Stats = &SearchStatsModel{
		Downloads:   0,   // 需要从 resource_stats 表获取
		Rating:      0.0, // 需要从 resource_stats 表获取
		ReviewCount: 0,   // 需要从 resource_stats 表获取
	}

	// 生成高亮文本
	if keyword != "" {
		model.HighlightedTitle = highlightText(resource.Title, keyword)
		model.HighlightedDescription = highlightText(resource.Description, keyword)
	}

	return model
}

// ConvertToSearchResultModelWithStats 转换为带统计数据的搜索结果模型
func ConvertToSearchResultModelWithStats(resource *entity.Resource, user *entity.User, keyword string, downloads int, rating float64, reviewCount int) *SearchResultModel {
	if resource == nil {
		return nil
	}

	model := &SearchResultModel{
		Id:             int64(resource.Id),
		Title:          resource.Title,
		Description:    resource.Description,
		Type:           resource.Type,
		Category:       "", // 需要从分类表获取
		Thumbnail:      resource.Thumbnail,
		Price:          resource.Price,
		OriginalPrice:  resource.OriginalPrice,
		CreatedAt:      resource.CreatedAt.Format("2006-01-02T15:04:05Z"),
		RelevanceScore: 1.0, // 简化处理，实际应该计算相关性得分
	}

	// 处理标签
	if resource.Tags != "" {
		model.Tags = strings.Split(resource.Tags, ",")
	}

	// 处理作者信息
	if user != nil {
		model.Author = &SearchAuthorModel{
			Id:       int64(user.Id),
			Name:     user.Name,
			Verified: user.IsEmailVerified(),
		}
	}

	// 处理统计信息
	model.Stats = &SearchStatsModel{
		Downloads:   downloads,
		Rating:      rating,
		ReviewCount: reviewCount,
	}

	// 生成高亮文本
	if keyword != "" {
		model.HighlightedTitle = highlightText(resource.Title, keyword)
		model.HighlightedDescription = highlightText(resource.Description, keyword)
	}

	return model
}

// ConvertToSearchSuggestionModel 转换为搜索建议模型
func ConvertToSearchSuggestionModel(text, suggestionType string, count int64, keyword string) *SearchSuggestionModel {
	model := &SearchSuggestionModel{
		Text:  text,
		Type:  suggestionType,
		Count: count,
	}

	if keyword != "" {
		model.Highlighted = highlightText(text, keyword)
	}

	return model
}

// ConvertToTrendingKeywordModel 转换为热门关键词模型
func ConvertToTrendingKeywordModel(keyword string, searchCount int64, rank, rankChange int, category string) *TrendingKeywordModel {
	return &TrendingKeywordModel{
		Keyword:     keyword,
		SearchCount: searchCount,
		Rank:        rank,
		RankChange:  rankChange,
		Category:    category,
	}
}

// ConvertToSearchHistoryModel 转换为搜索历史模型
func ConvertToSearchHistoryModel(history *entity.SearchHistory) *SearchHistoryModel {
	if history == nil {
		return nil
	}

	return &SearchHistoryModel{
		Keyword:     history.Keyword,
		SearchedAt:  history.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ResultCount: history.ResultCount,
	}
}

// BuildSearchFacetsModel 构建搜索分面模型
func BuildSearchFacetsModel(categories []*SearchFacetModel, types []*SearchTypeFacetModel, priceRanges []*SearchPriceRangeModel, authors []*SearchAuthorFacetModel) *SearchFacetsModel {
	return &SearchFacetsModel{
		Categories:  categories,
		Types:       types,
		PriceRanges: priceRanges,
		Authors:     authors,
	}
}

// highlightText 高亮文本中的关键词
func highlightText(text, keyword string) string {
	if keyword == "" {
		return text
	}

	// 简化的高亮处理，实际应该使用更复杂的算法
	lowerText := strings.ToLower(text)
	lowerKeyword := strings.ToLower(keyword)

	if strings.Contains(lowerText, lowerKeyword) {
		// 找到关键词位置并添加高亮标签
		index := strings.Index(lowerText, lowerKeyword)
		if index >= 0 {
			before := text[:index]
			match := text[index : index+len(keyword)]
			after := text[index+len(keyword):]
			return before + "<em>" + match + "</em>" + after
		}
	}

	return text
}

// getTypeDisplayName 获取类型显示名称
func getTypeDisplayName(fileType string) string {
	switch fileType {
	case "video":
		return "视频教程"
	case "software":
		return "软件工具"
	case "document":
		return "技术文档"
	case "article":
		return "技术文章"
	case "file":
		return "文件资源"
	default:
		return "其他"
	}
}

// BuildSearchTypeFacets 构建搜索类型分面
func BuildSearchTypeFacets(typeCounts map[string]int64, selectedType string) []*SearchTypeFacetModel {
	var facets []*SearchTypeFacetModel

	for fileType, count := range typeCounts {
		facet := &SearchTypeFacetModel{
			Type:     fileType,
			Name:     getTypeDisplayName(fileType),
			Count:    count,
			Selected: fileType == selectedType,
		}
		facets = append(facets, facet)
	}

	return facets
}

// BuildSearchPriceRanges 构建搜索价格范围
func BuildSearchPriceRanges(priceCounts map[string]int64) []*SearchPriceRangeModel {
	var ranges []*SearchPriceRangeModel

	// 预定义价格范围
	priceRanges := map[string]string{
		"0-0":     "免费",
		"0-50":    "0-50元",
		"50-100":  "50-100元",
		"100-200": "100-200元",
		"200+":    "200元以上",
	}

	for rangeKey, rangeName := range priceRanges {
		if count, exists := priceCounts[rangeKey]; exists && count > 0 {
			ranges = append(ranges, &SearchPriceRangeModel{
				Range: rangeKey,
				Name:  rangeName,
				Count: count,
			})
		}
	}

	return ranges
}
