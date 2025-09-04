package sysin

import (
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
)

// 概览统计输入
type AnalyticsOverviewInp struct {
	Period    string `json:"period" v:"in:day,week,month,quarter,year#统计周期无效" dc:"统计周期"`
	StartDate string `json:"start_date" v:"date#开始日期格式无效" dc:"开始日期"`
	EndDate   string `json:"end_date" v:"date#结束日期格式无效" dc:"结束日期"`
}

func (in *AnalyticsOverviewInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}

	in.StartDate = strings.TrimSpace(in.StartDate)
	in.EndDate = strings.TrimSpace(in.EndDate)

	// 验证日期范围
	if in.StartDate != "" && in.EndDate != "" {
		startTime, err := time.Parse("2006-01-02", in.StartDate)
		if err != nil {
			return gerror.New("开始日期格式无效")
		}
		endTime, err := time.Parse("2006-01-02", in.EndDate)
		if err != nil {
			return gerror.New("结束日期格式无效")
		}
		if startTime.After(endTime) {
			return gerror.New("开始日期不能晚于结束日期")
		}
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 用户统计输入
type AnalyticsUsersInp struct {
	Period string `json:"period" v:"in:day,week,month,quarter,year#统计周期无效" dc:"统计周期"`
	Metric string `json:"metric" v:"in:,registration,activity,retention#指标类型无效" dc:"指标筛选"`
}

func (in *AnalyticsUsersInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}

	in.Metric = strings.TrimSpace(in.Metric)

	return g.Validator().Data(in).Run(gctx.New())
}

// 资源统计输入
type AnalyticsResourcesInp struct {
	Period   string `json:"period" v:"in:day,week,month,quarter,year#统计周期无效" dc:"统计周期"`
	Category string `json:"category" dc:"分类筛选"`
	Type     string `json:"type" dc:"类型筛选"`
}

func (in *AnalyticsResourcesInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}

	in.Category = strings.TrimSpace(in.Category)
	in.Type = strings.TrimSpace(in.Type)

	return g.Validator().Data(in).Run(gctx.New())
}

// 销售统计输入
type AnalyticsSalesInp struct {
	Period   string `json:"period" v:"in:day,week,month,quarter,year#统计周期无效" dc:"统计周期"`
	Currency string `json:"currency" v:"in:,CNY,USD,EUR#货币单位无效" dc:"货币单位"`
}

func (in *AnalyticsSalesInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}
	if in.Currency == "" {
		in.Currency = "CNY"
	}

	in.Currency = strings.TrimSpace(in.Currency)

	return g.Validator().Data(in).Run(gctx.New())
}

// 用户行为分析输入
type AnalyticsBehaviorInp struct {
	Period string `json:"period" v:"in:day,week,month,quarter,year#统计周期无效" dc:"统计周期"`
	Event  string `json:"event" dc:"事件类型筛选"`
}

func (in *AnalyticsBehaviorInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month"
	}

	in.Event = strings.TrimSpace(in.Event)

	return g.Validator().Data(in).Run(gctx.New())
}

// 自定义报表输入
type CustomReportInp struct {
	Name       string                 `json:"name" v:"required|length:1,100#报表名称不能为空|报表名称长度在1-100字符之间" dc:"报表名称"`
	Metrics    []string               `json:"metrics" v:"required|min-length:1#指标列表不能为空|至少选择一个指标" dc:"指标列表"`
	Dimensions []string               `json:"dimensions" dc:"维度列表"`
	Filters    map[string]interface{} `json:"filters" dc:"筛选条件"`
	GroupBy    string                 `json:"group_by" dc:"分组字段"`
	OrderBy    string                 `json:"order_by" dc:"排序字段"`
	Limit      int                    `json:"limit" v:"between:1,1000#结果数量限制在1-1000之间" dc:"结果数量限制"`
}

func (in *CustomReportInp) Filter(ctx g.Ctx) error {
	in.Name = strings.TrimSpace(in.Name)
	in.GroupBy = strings.TrimSpace(in.GroupBy)
	in.OrderBy = strings.TrimSpace(in.OrderBy)

	if in.Limit <= 0 {
		in.Limit = 100
	}

	// 清理指标列表
	for i, metric := range in.Metrics {
		in.Metrics[i] = strings.TrimSpace(metric)
	}

	// 清理维度列表
	for i, dimension := range in.Dimensions {
		in.Dimensions[i] = strings.TrimSpace(dimension)
	}

	// 验证指标
	for _, metric := range in.Metrics {
		if !isValidMetric(metric) {
			return gerror.Newf("不支持的指标: %s", metric)
		}
	}

	// 验证维度
	for _, dimension := range in.Dimensions {
		if !isValidDimension(dimension) {
			return gerror.Newf("不支持的维度: %s", dimension)
		}
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 事件记录输入
type RecordEventsInp struct {
	Events []*AnalyticsEventInp `json:"events" v:"required|min-length:1#事件列表不能为空|至少包含一个事件" dc:"事件列表"`
}

func (in *RecordEventsInp) Filter(ctx g.Ctx) error {
	// 验证每个事件
	for _, event := range in.Events {
		if err := event.Filter(ctx); err != nil {
			return err
		}
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 分析事件输入
type AnalyticsEventInp struct {
	Type       string                 `json:"type" v:"required#事件类型不能为空" dc:"事件类型"`
	Properties map[string]interface{} `json:"properties" dc:"事件属性"`
}

func (in *AnalyticsEventInp) Filter(ctx g.Ctx) error {
	in.Type = strings.TrimSpace(in.Type)

	// 验证事件类型
	if !isValidEventType(in.Type) {
		return gerror.Newf("不支持的事件类型: %s", in.Type)
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 辅助函数

// isValidMetric 验证指标是否有效
func isValidMetric(metric string) bool {
	validMetrics := []string{
		"users", "revenue", "orders", "downloads", "views", "registrations",
		"active_users", "page_views", "sessions", "conversion_rate",
		"bounce_rate", "average_session_duration", "retention_rate",
	}

	for _, validMetric := range validMetrics {
		if metric == validMetric {
			return true
		}
	}
	return false
}

// isValidDimension 验证维度是否有效
func isValidDimension(dimension string) bool {
	validDimensions := []string{
		"date", "category", "type", "payment_method", "user_type",
		"device", "location", "source", "page", "event_type",
		"age_group", "gender", "platform",
	}

	for _, validDimension := range validDimensions {
		if dimension == validDimension {
			return true
		}
	}
	return false
}

// isValidEventType 验证事件类型是否有效
func isValidEventType(eventType string) bool {
	validEventTypes := []string{
		"page_view", "resource_view", "resource_download", "search",
		"add_to_cart", "purchase", "user_registration", "user_login",
		"comment_add", "favorite_add", "share", "click",
	}

	for _, validEventType := range validEventTypes {
		if eventType == validEventType {
			return true
		}
	}
	return false
}

// GetDateRange 根据周期获取日期范围
func GetDateRange(period string) (startDate, endDate *gtime.Time) {
	now := gtime.Now()

	switch period {
	case "day":
		startDate = now.StartOfDay()
		endDate = now.EndOfDay()
	case "week":
		startDate = now.StartOfWeek()
		endDate = now.EndOfWeek()
	case "month":
		startDate = now.StartOfMonth()
		endDate = now.EndOfMonth()
	case "quarter":
		startDate = now.StartOfQuarter()
		endDate = now.EndOfQuarter()
	case "year":
		startDate = now.StartOfYear()
		endDate = now.EndOfYear()
	default:
		// 默认为本月
		startDate = now.StartOfMonth()
		endDate = now.EndOfMonth()
	}

	return startDate, endDate
}

// GetPreviousDateRange 获取上一个周期的日期范围
func GetPreviousDateRange(period string) (startDate, endDate *gtime.Time) {
	now := gtime.Now()

	switch period {
	case "day":
		yesterday := now.AddDate(0, 0, -1)
		startDate = yesterday.StartOfDay()
		endDate = yesterday.EndOfDay()
	case "week":
		lastWeek := now.AddDate(0, 0, -7)
		startDate = lastWeek.StartOfWeek()
		endDate = lastWeek.EndOfWeek()
	case "month":
		lastMonth := now.AddDate(0, -1, 0)
		startDate = lastMonth.StartOfMonth()
		endDate = lastMonth.EndOfMonth()
	case "quarter":
		lastQuarter := now.AddDate(0, -3, 0)
		startDate = lastQuarter.StartOfQuarter()
		endDate = lastQuarter.EndOfQuarter()
	case "year":
		lastYear := now.AddDate(-1, 0, 0)
		startDate = lastYear.StartOfYear()
		endDate = lastYear.EndOfYear()
	default:
		// 默认为上月
		lastMonth := now.AddDate(0, -1, 0)
		startDate = lastMonth.StartOfMonth()
		endDate = lastMonth.EndOfMonth()
	}

	return startDate, endDate
}

// ValidateDateRange 验证日期范围
func ValidateDateRange(startDate, endDate string) error {
	if startDate == "" || endDate == "" {
		return nil
	}

	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return gerror.New("开始日期格式无效")
	}

	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return gerror.New("结束日期格式无效")
	}

	if start.After(end) {
		return gerror.New("开始日期不能晚于结束日期")
	}

	// 检查日期范围是否过大（最多1年）
	if end.Sub(start).Hours() > 365*24 {
		return gerror.New("日期范围不能超过1年")
	}

	return nil
}

// GetMetricDisplayName 获取指标显示名称
func GetMetricDisplayName(metric string) string {
	metricNames := map[string]string{
		"users":                    "用户数",
		"revenue":                  "收入",
		"orders":                   "订单数",
		"downloads":                "下载数",
		"views":                    "浏览数",
		"registrations":            "注册数",
		"active_users":             "活跃用户",
		"page_views":               "页面浏览量",
		"sessions":                 "会话数",
		"conversion_rate":          "转化率",
		"bounce_rate":              "跳出率",
		"average_session_duration": "平均会话时长",
		"retention_rate":           "留存率",
	}

	if name, exists := metricNames[metric]; exists {
		return name
	}
	return metric
}

// GetDimensionDisplayName 获取维度显示名称
func GetDimensionDisplayName(dimension string) string {
	dimensionNames := map[string]string{
		"date":           "日期",
		"category":       "分类",
		"type":           "类型",
		"payment_method": "支付方式",
		"user_type":      "用户类型",
		"device":         "设备",
		"location":       "地区",
		"source":         "来源",
		"page":           "页面",
		"event_type":     "事件类型",
		"age_group":      "年龄组",
		"gender":         "性别",
		"platform":       "平台",
	}

	if name, exists := dimensionNames[dimension]; exists {
		return name
	}
	return dimension
}
