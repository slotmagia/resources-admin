package sysout

// DateRangeModel 日期范围模型
type DateRangeModel struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// AnalyticsOverviewModel 概览统计模型
type AnalyticsOverviewModel struct {
	TotalUsers     int64   `json:"total_users"`
	NewUsers       int64   `json:"new_users"`
	ActiveUsers    int64   `json:"active_users"`
	TotalResources int64   `json:"total_resources"`
	NewResources   int64   `json:"new_resources"`
	TotalOrders    int64   `json:"total_orders"`
	TotalRevenue   float64 `json:"total_revenue"`
	TotalDownloads int64   `json:"total_downloads"`
}

// GrowthModel 增长模型
type GrowthModel struct {
	Users   *GrowthItemModel `json:"users"`
	Revenue *GrowthItemModel `json:"revenue"`
	Orders  *GrowthItemModel `json:"orders"`
}

// GrowthItemModel 增长项模型
type GrowthItemModel struct {
	Current       float64 `json:"current"`
	Previous      float64 `json:"previous"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"change_percent"`
}

// TrendDataModel 趋势数据模型
type TrendDataModel struct {
	Date    string  `json:"date"`
	Users   int64   `json:"users,omitempty"`
	Orders  int64   `json:"orders,omitempty"`
	Revenue float64 `json:"revenue,omitempty"`
	Value   float64 `json:"value,omitempty"`
}

// AnalyticsUserStatsModel 分析用户统计模型
type AnalyticsUserStatsModel struct {
	TotalUsers             int64   `json:"total_users"`
	NewUsers               int64   `json:"new_users"`
	ActiveUsers            int64   `json:"active_users"`
	RetentionRate          float64 `json:"retention_rate"`
	AverageSessionDuration int64   `json:"average_session_duration"`
	BounceRate             float64 `json:"bounce_rate"`
}

// DemographicsModel 人口统计模型
type DemographicsModel struct {
	AgeGroups []*DemographicItemModel `json:"age_groups"`
	Locations []*DemographicItemModel `json:"locations"`
	Devices   []*DemographicItemModel `json:"devices"`
}

// DemographicItemModel 人口统计项模型
type DemographicItemModel struct {
	Range      string  `json:"range,omitempty"`
	Country    string  `json:"country,omitempty"`
	Type       string  `json:"type,omitempty"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// ActivityTrendModel 活动趋势模型
type ActivityTrendModel struct {
	Date        string `json:"date"`
	ActiveUsers int64  `json:"active_users"`
	Sessions    int64  `json:"sessions"`
	PageViews   int64  `json:"page_views"`
}

// ResourceStatsModel 资源统计模型
type ResourceStatsModel struct {
	TotalResources int64   `json:"total_resources"`
	NewResources   int64   `json:"new_resources"`
	TotalViews     int64   `json:"total_views"`
	TotalDownloads int64   `json:"total_downloads"`
	AverageRating  float64 `json:"average_rating"`
	ConversionRate float64 `json:"conversion_rate"`
}

// TopResourceModel 热门资源模型
type TopResourceModel struct {
	Id        string  `json:"id"`
	Title     string  `json:"title"`
	Category  string  `json:"category"`
	Views     int64   `json:"views"`
	Downloads int64   `json:"downloads"`
	Revenue   float64 `json:"revenue"`
	Rating    float64 `json:"rating"`
}

// AnalyticsCategoryStatsModel 分析分类统计模型
type AnalyticsCategoryStatsModel struct {
	Category      string  `json:"category"`
	ResourceCount int64   `json:"resource_count"`
	Views         int64   `json:"views"`
	Downloads     int64   `json:"downloads"`
	Revenue       float64 `json:"revenue"`
}

// TypeStatsModel 类型统计模型
type TypeStatsModel struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	Count     int64  `json:"count"`
	Views     int64  `json:"views"`
	Downloads int64  `json:"downloads"`
}

// SalesStatsModel 销售统计模型
type SalesStatsModel struct {
	TotalOrders       int64   `json:"total_orders"`
	CompletedOrders   int64   `json:"completed_orders"`
	TotalRevenue      float64 `json:"total_revenue"`
	AverageOrderValue float64 `json:"average_order_value"`
	ConversionRate    float64 `json:"conversion_rate"`
	RefundRate        float64 `json:"refund_rate"`
}

// PaymentMethodModel 支付方式模型
type PaymentMethodModel struct {
	Method     string  `json:"method"`
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
}

// RevenueTrendModel 收入趋势模型
type RevenueTrendModel struct {
	Date    string  `json:"date"`
	Orders  int64   `json:"orders"`
	Revenue float64 `json:"revenue"`
	Refunds float64 `json:"refunds"`
}

// TopProductModel 热门产品模型
type TopProductModel struct {
	ResourceId string  `json:"resource_id"`
	Title      string  `json:"title"`
	Orders     int64   `json:"orders"`
	Revenue    float64 `json:"revenue"`
	Refunds    int64   `json:"refunds"`
}

// PageViewsModel 页面浏览模型
type PageViewsModel struct {
	Total       int64   `json:"total"`
	Unique      int64   `json:"unique"`
	AverageTime int64   `json:"average_time"`
	BounceRate  float64 `json:"bounce_rate"`
}

// TopPageModel 热门页面模型
type TopPageModel struct {
	Path        string  `json:"path"`
	Title       string  `json:"title"`
	Views       int64   `json:"views"`
	UniqueViews int64   `json:"unique_views"`
	AverageTime int64   `json:"average_time"`
	BounceRate  float64 `json:"bounce_rate"`
}

// UserFlowModel 用户流模型
type UserFlowModel struct {
	From       string  `json:"from"`
	To         string  `json:"to"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// SearchBehaviorModel 搜索行为模型
type SearchBehaviorModel struct {
	TotalSearches    int64               `json:"total_searches"`
	UniqueQueries    int64               `json:"unique_queries"`
	NoResultRate     float64             `json:"no_result_rate"`
	ClickThroughRate float64             `json:"click_through_rate"`
	TopQueries       []*SearchQueryModel `json:"top_queries"`
}

// SearchQueryModel 搜索查询模型
type SearchQueryModel struct {
	Query     string  `json:"query"`
	Count     int64   `json:"count"`
	ClickRate float64 `json:"click_rate"`
}

// ConversionStepModel 转化步骤模型
type ConversionStepModel struct {
	Step           string  `json:"step"`
	Users          int64   `json:"users"`
	ConversionRate float64 `json:"conversion_rate"`
}

// RealtimeStatsModel 实时统计模型
type RealtimeStatsModel struct {
	ActiveUsers int64   `json:"active_users"`
	PageViews   int64   `json:"page_views"`
	Orders      int64   `json:"orders"`
	Revenue     float64 `json:"revenue"`
	Timestamp   string  `json:"timestamp"`
}

// AnalyticsRecentActivityModel 分析最近活动模型
type AnalyticsRecentActivityModel struct {
	Type      string  `json:"type"`
	Message   string  `json:"message"`
	Amount    float64 `json:"amount,omitempty"`
	Timestamp string  `json:"timestamp"`
}

// RealtimePageModel 实时页面模型
type RealtimePageModel struct {
	Path        string  `json:"path"`
	ActiveUsers int64   `json:"active_users"`
	Percentage  float64 `json:"percentage"`
}

// TrafficSourceModel 流量来源模型
type TrafficSourceModel struct {
	Source     string  `json:"source"`
	Name       string  `json:"name"`
	Users      int64   `json:"users"`
	Percentage float64 `json:"percentage"`
}

// CustomReportModel 自定义报表模型
type CustomReportModel struct {
	Id          string                   `json:"id"`
	Name        string                   `json:"name"`
	GeneratedAt string                   `json:"generated_at"`
	Data        []map[string]interface{} `json:"data"`
	Summary     map[string]float64       `json:"summary"`
	DownloadUrl string                   `json:"download_url,omitempty"`
}

// EventRecordResultModel 事件记录结果模型
type EventRecordResultModel struct {
	Processed  int `json:"processed"`
	Successful int `json:"successful"`
	Failed     int `json:"failed"`
}

// 构建函数

// BuildDateRangeModel 构建日期范围模型
func BuildDateRangeModel(start, end string) *DateRangeModel {
	return &DateRangeModel{
		Start: start,
		End:   end,
	}
}

// BuildAnalyticsOverviewModel 构建概览统计模型
func BuildAnalyticsOverviewModel(totalUsers, newUsers, activeUsers, totalResources, newResources, totalOrders int64, totalRevenue float64, totalDownloads int64) *AnalyticsOverviewModel {
	return &AnalyticsOverviewModel{
		TotalUsers:     totalUsers,
		NewUsers:       newUsers,
		ActiveUsers:    activeUsers,
		TotalResources: totalResources,
		NewResources:   newResources,
		TotalOrders:    totalOrders,
		TotalRevenue:   totalRevenue,
		TotalDownloads: totalDownloads,
	}
}

// BuildGrowthModel 构建增长模型
func BuildGrowthModel(usersGrowth, revenueGrowth, ordersGrowth *GrowthItemModel) *GrowthModel {
	return &GrowthModel{
		Users:   usersGrowth,
		Revenue: revenueGrowth,
		Orders:  ordersGrowth,
	}
}

// BuildGrowthItemModel 构建增长项模型
func BuildGrowthItemModel(current, previous float64) *GrowthItemModel {
	change := current - previous
	changePercent := float64(0)
	if previous > 0 {
		changePercent = (change / previous) * 100
	}

	return &GrowthItemModel{
		Current:       current,
		Previous:      previous,
		Change:        change,
		ChangePercent: changePercent,
	}
}

// BuildAnalyticsUserStatsModel 构建分析用户统计模型
func BuildAnalyticsUserStatsModel(totalUsers, newUsers, activeUsers int64, retentionRate float64, avgSessionDuration int64, bounceRate float64) *AnalyticsUserStatsModel {
	return &AnalyticsUserStatsModel{
		TotalUsers:             totalUsers,
		NewUsers:               newUsers,
		ActiveUsers:            activeUsers,
		RetentionRate:          retentionRate,
		AverageSessionDuration: avgSessionDuration,
		BounceRate:             bounceRate,
	}
}

// BuildResourceStatsModel 构建资源统计模型
func BuildResourceStatsModel(totalResources, newResources, totalViews, totalDownloads int64, avgRating, conversionRate float64) *ResourceStatsModel {
	return &ResourceStatsModel{
		TotalResources: totalResources,
		NewResources:   newResources,
		TotalViews:     totalViews,
		TotalDownloads: totalDownloads,
		AverageRating:  avgRating,
		ConversionRate: conversionRate,
	}
}

// BuildSalesStatsModel 构建销售统计模型
func BuildSalesStatsModel(totalOrders, completedOrders int64, totalRevenue, avgOrderValue, conversionRate, refundRate float64) *SalesStatsModel {
	return &SalesStatsModel{
		TotalOrders:       totalOrders,
		CompletedOrders:   completedOrders,
		TotalRevenue:      totalRevenue,
		AverageOrderValue: avgOrderValue,
		ConversionRate:    conversionRate,
		RefundRate:        refundRate,
	}
}

// BuildPageViewsModel 构建页面浏览模型
func BuildPageViewsModel(total, unique int64, avgTime int64, bounceRate float64) *PageViewsModel {
	return &PageViewsModel{
		Total:       total,
		Unique:      unique,
		AverageTime: avgTime,
		BounceRate:  bounceRate,
	}
}

// BuildRealtimeStatsModel 构建实时统计模型
func BuildRealtimeStatsModel(activeUsers, pageViews, orders int64, revenue float64, timestamp string) *RealtimeStatsModel {
	return &RealtimeStatsModel{
		ActiveUsers: activeUsers,
		PageViews:   pageViews,
		Orders:      orders,
		Revenue:     revenue,
		Timestamp:   timestamp,
	}
}

// BuildSearchBehaviorModel 构建搜索行为模型
func BuildSearchBehaviorModel(totalSearches, uniqueQueries int64, noResultRate, clickThroughRate float64, topQueries []*SearchQueryModel) *SearchBehaviorModel {
	return &SearchBehaviorModel{
		TotalSearches:    totalSearches,
		UniqueQueries:    uniqueQueries,
		NoResultRate:     noResultRate,
		ClickThroughRate: clickThroughRate,
		TopQueries:       topQueries,
	}
}

// BuildEventRecordResultModel 构建事件记录结果模型
func BuildEventRecordResultModel(processed, successful, failed int) *EventRecordResultModel {
	return &EventRecordResultModel{
		Processed:  processed,
		Successful: successful,
		Failed:     failed,
	}
}

// CalculatePercentage 计算百分比
func CalculatePercentage(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

// FormatCurrency 格式化货币
func FormatCurrency(amount float64, currency string) string {
	switch currency {
	case "CNY":
		return "¥" + formatFloat(amount, 2)
	case "USD":
		return "$" + formatFloat(amount, 2)
	case "EUR":
		return "€" + formatFloat(amount, 2)
	default:
		return formatFloat(amount, 2)
	}
}

// formatFloat 格式化浮点数
func formatFloat(value float64, precision int) string {
	// 简化实现，实际应该使用更复杂的格式化
	return "0.00"
}

// GetPeriodDisplayName 获取周期显示名称
func GetPeriodDisplayName(period string) string {
	periodNames := map[string]string{
		"day":     "今日",
		"week":    "本周",
		"month":   "本月",
		"quarter": "本季度",
		"year":    "今年",
	}

	if name, exists := periodNames[period]; exists {
		return name
	}
	return period
}

// BuildTrendDataFromMap 从map构建趋势数据
func BuildTrendDataFromMap(data map[string]interface{}) *TrendDataModel {
	trend := &TrendDataModel{}

	if date, ok := data["date"].(string); ok {
		trend.Date = date
	}
	if users, ok := data["users"].(int64); ok {
		trend.Users = users
	}
	if orders, ok := data["orders"].(int64); ok {
		trend.Orders = orders
	}
	if revenue, ok := data["revenue"].(float64); ok {
		trend.Revenue = revenue
	}
	if value, ok := data["value"].(float64); ok {
		trend.Value = value
	}

	return trend
}

// AggregateMetrics 聚合指标
func AggregateMetrics(data []map[string]interface{}, metric string) float64 {
	total := float64(0)

	for _, item := range data {
		if value, ok := item[metric]; ok {
			switch v := value.(type) {
			case int64:
				total += float64(v)
			case float64:
				total += v
			case int:
				total += float64(v)
			}
		}
	}

	return total
}
