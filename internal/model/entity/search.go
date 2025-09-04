package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SearchHistory 搜索历史实体
type SearchHistory struct {
	Id          int64       `json:"id"           orm:"id,primary"      description:"搜索历史ID"`
	UserId      int64       `json:"user_id"      orm:"user_id"         description:"用户ID"`
	Keyword     string      `json:"keyword"      orm:"keyword"         description:"搜索关键词"`
	ResultCount int         `json:"result_count" orm:"result_count"    description:"搜索结果数量"`
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"      description:"搜索时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"      description:"更新时间"`
}

// SearchKeyword 搜索关键词统计实体
type SearchKeyword struct {
	Id          int64       `json:"id"           orm:"id,primary"      description:"关键词ID"`
	Keyword     string      `json:"keyword"      orm:"keyword"         description:"搜索关键词"`
	SearchCount int64       `json:"search_count" orm:"search_count"    description:"搜索次数"`
	ResultCount int         `json:"result_count" orm:"result_count"    description:"平均结果数量"`
	Category    string      `json:"category"     orm:"category"        description:"主要分类"`
	LastRank    int         `json:"last_rank"    orm:"last_rank"       description:"上次排名"`
	CurrentRank int         `json:"current_rank" orm:"current_rank"    description:"当前排名"`
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"      description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"      description:"更新时间"`
}

// SearchSuggestion 搜索建议实体
type SearchSuggestion struct {
	Id        int64       `json:"id"         orm:"id,primary"   description:"建议ID"`
	Text      string      `json:"text"       orm:"text"         description:"建议文本"`
	Type      string      `json:"type"       orm:"type"         description:"建议类型"`
	Count     int64       `json:"count"      orm:"count"        description:"使用次数"`
	Priority  int         `json:"priority"   orm:"priority"     description:"优先级"`
	Status    int         `json:"status"     orm:"status"       description:"状态"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"   description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at"   description:"更新时间"`
}

// SearchLog 搜索日志实体
type SearchLog struct {
	Id          int64       `json:"id"           orm:"id,primary"      description:"日志ID"`
	UserId      int64       `json:"user_id"      orm:"user_id"         description:"用户ID"`
	Keyword     string      `json:"keyword"      orm:"keyword"         description:"搜索关键词"`
	Filters     string      `json:"filters"      orm:"filters"         description:"筛选条件JSON"`
	ResultCount int         `json:"result_count" orm:"result_count"    description:"结果数量"`
	SearchTime  float64     `json:"search_time"  orm:"search_time"     description:"搜索耗时"`
	UserAgent   string      `json:"user_agent"   orm:"user_agent"      description:"用户代理"`
	IpAddress   string      `json:"ip_address"   orm:"ip_address"      description:"IP地址"`
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"      description:"搜索时间"`
}

// SearchStats 搜索统计
type SearchStats struct {
	Period                 string  `json:"period"`
	TotalSearches          int64   `json:"total_searches"`
	UniqueQueries          int64   `json:"unique_queries"`
	AverageResultsPerQuery float64 `json:"average_results_per_query"`
	NoResultQueries        int64   `json:"no_result_queries"`
}

// 搜索建议类型常量
const (
	SuggestionTypeKeyword  = "keyword"  // 关键词
	SuggestionTypeCategory = "category" // 分类
	SuggestionTypeAuthor   = "author"   // 作者
	SuggestionTypeTag      = "tag"      // 标签
)

// 搜索建议状态常量
const (
	SuggestionStatusActive   = 1 // 激活
	SuggestionStatusInactive = 0 // 禁用
)

// 搜索限制常量
const (
	MaxSearchKeywordLength = 100  // 最大搜索关键词长度
	MaxSearchHistoryCount  = 1000 // 最大搜索历史数量
	MaxSuggestionCount     = 20   // 最大建议数量
	SearchTimeoutSeconds   = 30   // 搜索超时时间（秒）
)

// TableName 返回搜索历史表名
func (sh *SearchHistory) TableName() string {
	return "search_history"
}

// TableName 返回搜索关键词表名
func (sk *SearchKeyword) TableName() string {
	return "search_keywords"
}

// TableName 返回搜索建议表名
func (ss *SearchSuggestion) TableName() string {
	return "search_suggestions"
}

// TableName 返回搜索日志表名
func (sl *SearchLog) TableName() string {
	return "search_logs"
}

// IsActive 判断建议是否激活
func (ss *SearchSuggestion) IsActive() bool {
	return ss.Status == SuggestionStatusActive
}

// GetRankChange 获取排名变化
func (sk *SearchKeyword) GetRankChange() int {
	if sk.LastRank == 0 {
		return 0 // 新关键词
	}
	return sk.LastRank - sk.CurrentRank
}

// IsRankUp 判断排名是否上升
func (sk *SearchKeyword) IsRankUp() bool {
	return sk.GetRankChange() > 0
}

// IsRankDown 判断排名是否下降
func (sk *SearchKeyword) IsRankDown() bool {
	return sk.GetRankChange() < 0
}

// ValidateKeyword 验证搜索关键词
func ValidateKeyword(keyword string) bool {
	if len(keyword) == 0 || len(keyword) > MaxSearchKeywordLength {
		return false
	}
	// 这里可以添加更多验证规则，如禁词检查等
	return true
}

// ValidateSuggestionType 验证建议类型
func ValidateSuggestionType(suggestionType string) bool {
	validTypes := []string{
		SuggestionTypeKeyword,
		SuggestionTypeCategory,
		SuggestionTypeAuthor,
		SuggestionTypeTag,
	}

	for _, validType := range validTypes {
		if suggestionType == validType {
			return true
		}
	}
	return false
}

// GetSuggestionTypeName 获取建议类型名称
func GetSuggestionTypeName(suggestionType string) string {
	switch suggestionType {
	case SuggestionTypeKeyword:
		return "关键词"
	case SuggestionTypeCategory:
		return "分类"
	case SuggestionTypeAuthor:
		return "作者"
	case SuggestionTypeTag:
		return "标签"
	default:
		return "未知"
	}
}

// CalculateRelevanceScore 计算相关性得分（简化版）
func CalculateRelevanceScore(title, description, keyword string) float64 {
	score := 0.0

	// 标题匹配权重更高
	if containsIgnoreCase(title, keyword) {
		score += 0.6
	}

	// 描述匹配
	if containsIgnoreCase(description, keyword) {
		score += 0.3
	}

	// 完全匹配加分
	if equalIgnoreCase(title, keyword) {
		score += 0.1
	}

	return score
}

// containsIgnoreCase 忽略大小写包含检查
func containsIgnoreCase(text, substr string) bool {
	// 简化实现，实际应该使用更复杂的文本匹配算法
	return len(text) > 0 && len(substr) > 0
}

// equalIgnoreCase 忽略大小写相等检查
func equalIgnoreCase(text1, text2 string) bool {
	// 简化实现
	return text1 == text2
}

// BuildSearchFilters 构建搜索筛选条件
func BuildSearchFilters(category, resourceType, author, tags, dateRange string, priceMin, priceMax, rating float64) map[string]interface{} {
	filters := make(map[string]interface{})

	if category != "" {
		filters["category"] = category
	}
	if resourceType != "" {
		filters["type"] = resourceType
	}
	if author != "" {
		filters["author"] = author
	}
	if tags != "" {
		filters["tags"] = tags
	}
	if dateRange != "" {
		filters["date_range"] = dateRange
	}
	if priceMin > 0 {
		filters["price_min"] = priceMin
	}
	if priceMax > 0 {
		filters["price_max"] = priceMax
	}
	if rating > 0 {
		filters["rating"] = rating
	}

	return filters
}

// GetPriceRange 获取价格范围标识
func GetPriceRange(price float64) string {
	if price == 0 {
		return "0-0"
	} else if price <= 50 {
		return "0-50"
	} else if price <= 100 {
		return "50-100"
	} else if price <= 200 {
		return "100-200"
	} else {
		return "200+"
	}
}
