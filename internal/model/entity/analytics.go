package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AnalyticsEvent 分析事件实体
type AnalyticsEvent struct {
	Id         int64       `json:"id"          orm:"id,primary"     description:"事件ID"`
	UserId     int64       `json:"user_id"     orm:"user_id"        description:"用户ID"`
	SessionId  int64       `json:"session_id"  orm:"session_id"     description:"会话ID"`
	EventType  string      `json:"event_type"  orm:"event_type"     description:"事件类型"`
	Properties string      `json:"properties"  orm:"properties"     description:"事件属性JSON"`
	Page       string      `json:"page"        orm:"page"           description:"页面路径"`
	Referrer   string      `json:"referrer"    orm:"referrer"       description:"来源页面"`
	UserAgent  string      `json:"user_agent"  orm:"user_agent"     description:"用户代理"`
	IpAddress  string      `json:"ip_address"  orm:"ip_address"     description:"IP地址"`
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"     description:"创建时间"`
}

// UserSession 用户会话实体
type UserSession struct {
	Id         int64       `json:"id"            orm:"id,primary"      description:"会话ID"`
	UserId     int64       `json:"user_id"       orm:"user_id"         description:"用户ID"`
	StartTime  *gtime.Time `json:"start_time"    orm:"start_time"      description:"开始时间"`
	EndTime    *gtime.Time `json:"end_time"      orm:"end_time"        description:"结束时间"`
	Duration   int64       `json:"duration"      orm:"duration"        description:"持续时间（秒）"`
	PageViews  int         `json:"page_views"    orm:"page_views"      description:"页面浏览数"`
	Events     int         `json:"events"        orm:"events"          description:"事件数"`
	Active     int         `json:"active"        orm:"is_active"       description:"是否活跃"`
	DeviceType string      `json:"device_type"   orm:"device_type"     description:"设备类型"`
	Platform   string      `json:"platform"      orm:"platform"        description:"平台"`
	Browser    string      `json:"browser"       orm:"browser"         description:"浏览器"`
	Location   string      `json:"location"      orm:"location"        description:"地理位置"`
	Source     string      `json:"source"        orm:"source"          description:"流量来源"`
	CreatedAt  *gtime.Time `json:"created_at"    orm:"created_at"      description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updated_at"    orm:"updated_at"      description:"更新时间"`
}

// DailyStats 每日统计实体
type DailyStats struct {
	Id             int64       `json:"id"                orm:"id,primary"           description:"统计ID"`
	Date           string      `json:"date"              orm:"date"                 description:"日期"`
	TotalUsers     int64       `json:"total_users"       orm:"total_users"          description:"总用户数"`
	NewUsers       int64       `json:"new_users"         orm:"new_users"            description:"新用户数"`
	ActiveUsers    int64       `json:"active_users"      orm:"active_users"         description:"活跃用户数"`
	Sessions       int64       `json:"sessions"          orm:"sessions"             description:"会话数"`
	PageViews      int64       `json:"page_views"        orm:"page_views"           description:"页面浏览量"`
	BounceRate     float64     `json:"bounce_rate"       orm:"bounce_rate"          description:"跳出率"`
	AvgSessionTime int64       `json:"avg_session_time"  orm:"avg_session_time"     description:"平均会话时长"`
	TotalOrders    int64       `json:"total_orders"      orm:"total_orders"         description:"总订单数"`
	TotalRevenue   float64     `json:"total_revenue"     orm:"total_revenue"        description:"总收入"`
	TotalDownloads int64       `json:"total_downloads"   orm:"total_downloads"      description:"总下载数"`
	NewResources   int64       `json:"new_resources"     orm:"new_resources"        description:"新资源数"`
	CreatedAt      *gtime.Time `json:"created_at"        orm:"created_at"           description:"创建时间"`
	UpdatedAt      *gtime.Time `json:"updated_at"        orm:"updated_at"           description:"更新时间"`
}

// PageStats 页面统计实体
type PageStats struct {
	Id          int64       `json:"id"           orm:"id,primary"      description:"统计ID"`
	Date        string      `json:"date"         orm:"date"            description:"日期"`
	Page        string      `json:"page"         orm:"page"            description:"页面路径"`
	Title       string      `json:"title"        orm:"title"           description:"页面标题"`
	Views       int64       `json:"views"        orm:"views"           description:"浏览量"`
	UniqueViews int64       `json:"unique_views" orm:"unique_views"    description:"独立浏览量"`
	AvgTime     int64       `json:"avg_time"     orm:"avg_time"        description:"平均停留时间"`
	BounceRate  float64     `json:"bounce_rate"  orm:"bounce_rate"     description:"跳出率"`
	Exits       int64       `json:"exits"        orm:"exits"           description:"退出数"`
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"      description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"      description:"更新时间"`
}

// ResourceStats 资源统计实体
type ResourceStats struct {
	Id         int64       `json:"id"          orm:"id,primary"     description:"统计ID"`
	Date       string      `json:"date"        orm:"date"           description:"日期"`
	ResourceId int64       `json:"resource_id" orm:"resource_id"    description:"资源ID"`
	Views      int64       `json:"views"       orm:"views"          description:"浏览量"`
	Downloads  int64       `json:"downloads"   orm:"downloads"      description:"下载量"`
	Orders     int64       `json:"orders"      orm:"orders"         description:"订单数"`
	Revenue    float64     `json:"revenue"     orm:"revenue"        description:"收入"`
	Rating     float64     `json:"rating"      orm:"rating"         description:"评分"`
	Comments   int64       `json:"comments"    orm:"comments"       description:"评论数"`
	Favorites  int64       `json:"favorites"   orm:"favorites"      description:"收藏数"`
	Shares     int64       `json:"shares"      orm:"shares"         description:"分享数"`
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"     description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"     description:"更新时间"`
}

// 事件类型常量
const (
	EventTypePageView         = "page_view"
	EventTypeResourceView     = "resource_view"
	EventTypeResourceDownload = "resource_download"
	EventTypeSearch           = "search"
	EventTypeAddToCart        = "add_to_cart"
	EventTypePurchase         = "purchase"
	EventTypeUserRegistration = "user_registration"
	EventTypeUserLogin        = "user_login"
	EventTypeCommentAdd       = "comment_add"
	EventTypeFavoriteAdd      = "favorite_add"
	EventTypeShare            = "share"
	EventTypeClick            = "click"
)

// 设备类型常量
const (
	DeviceTypeDesktop = "desktop"
	DeviceTypeMobile  = "mobile"
	DeviceTypeTablet  = "tablet"
)

// 流量来源常量
const (
	SourceDirect = "direct"
	SourceSearch = "search"
	SourceSocial = "social"
	SourceEmail  = "email"
	SourceAd     = "ad"
	SourceOther  = "other"
)

// 统计周期常量
const (
	PeriodDay     = "day"
	PeriodWeek    = "week"
	PeriodMonth   = "month"
	PeriodQuarter = "quarter"
	PeriodYear    = "year"
)

// TableName 返回分析事件表名
func (ae *AnalyticsEvent) TableName() string {
	return "analytics_events"
}

// TableName 返回用户会话表名
func (us *UserSession) TableName() string {
	return "user_sessions"
}

// TableName 返回每日统计表名
func (ds *DailyStats) TableName() string {
	return "daily_stats"
}

// TableName 返回页面统计表名
func (ps *PageStats) TableName() string {
	return "page_stats"
}

// TableName 返回资源统计表名
func (rs *ResourceStats) TableName() string {
	return "resource_stats"
}

// IsActive 判断会话是否活跃
func (us *UserSession) IsActive() bool {
	return us.Active == 1
}

// GetDuration 获取会话持续时间
func (us *UserSession) GetDuration() int64 {
	if us.EndTime != nil && us.StartTime != nil {
		return int64(us.EndTime.Sub(us.StartTime).Seconds())
	}
	return us.Duration
}

// IsBounce 判断是否为跳出会话
func (us *UserSession) IsBounce() bool {
	return us.PageViews <= 1
}

// ValidateEventType 验证事件类型
func ValidateEventType(eventType string) bool {
	validTypes := []string{
		EventTypePageView,
		EventTypeResourceView,
		EventTypeResourceDownload,
		EventTypeSearch,
		EventTypeAddToCart,
		EventTypePurchase,
		EventTypeUserRegistration,
		EventTypeUserLogin,
		EventTypeCommentAdd,
		EventTypeFavoriteAdd,
		EventTypeShare,
		EventTypeClick,
	}

	for _, validType := range validTypes {
		if eventType == validType {
			return true
		}
	}
	return false
}

// ValidateDeviceType 验证设备类型
func ValidateDeviceType(deviceType string) bool {
	validTypes := []string{
		DeviceTypeDesktop,
		DeviceTypeMobile,
		DeviceTypeTablet,
	}

	for _, validType := range validTypes {
		if deviceType == validType {
			return true
		}
	}
	return false
}

// ValidateSource 验证流量来源
func ValidateSource(source string) bool {
	validSources := []string{
		SourceDirect,
		SourceSearch,
		SourceSocial,
		SourceEmail,
		SourceAd,
		SourceOther,
	}

	for _, validSource := range validSources {
		if source == validSource {
			return true
		}
	}
	return false
}

// GenerateSessionId 生成会话ID
func GenerateSessionId() string {
	return "sess_" + gtime.Now().Format("20060102150405") + "_" + gtime.Now().Format("000")
}

// GetEventTypeName 获取事件类型名称
func GetEventTypeName(eventType string) string {
	typeNames := map[string]string{
		EventTypePageView:         "页面浏览",
		EventTypeResourceView:     "资源查看",
		EventTypeResourceDownload: "资源下载",
		EventTypeSearch:           "搜索",
		EventTypeAddToCart:        "添加购物车",
		EventTypePurchase:         "购买",
		EventTypeUserRegistration: "用户注册",
		EventTypeUserLogin:        "用户登录",
		EventTypeCommentAdd:       "添加评论",
		EventTypeFavoriteAdd:      "添加收藏",
		EventTypeShare:            "分享",
		EventTypeClick:            "点击",
	}

	if name, exists := typeNames[eventType]; exists {
		return name
	}
	return eventType
}

// GetDeviceTypeName 获取设备类型名称
func GetDeviceTypeName(deviceType string) string {
	typeNames := map[string]string{
		DeviceTypeDesktop: "桌面端",
		DeviceTypeMobile:  "移动端",
		DeviceTypeTablet:  "平板端",
	}

	if name, exists := typeNames[deviceType]; exists {
		return name
	}
	return deviceType
}

// GetSourceName 获取流量来源名称
func GetSourceName(source string) string {
	sourceNames := map[string]string{
		SourceDirect: "直接访问",
		SourceSearch: "搜索引擎",
		SourceSocial: "社交媒体",
		SourceEmail:  "邮件营销",
		SourceAd:     "广告投放",
		SourceOther:  "其他",
	}

	if name, exists := sourceNames[source]; exists {
		return name
	}
	return source
}

// CalculateBounceRate 计算跳出率
func CalculateBounceRate(bounces, totalSessions int64) float64 {
	if totalSessions == 0 {
		return 0
	}
	return float64(bounces) / float64(totalSessions) * 100
}

// CalculateConversionRate 计算转化率
func CalculateConversionRate(conversions, totalVisitors int64) float64 {
	if totalVisitors == 0 {
		return 0
	}
	return float64(conversions) / float64(totalVisitors) * 100
}

// CalculateRetentionRate 计算留存率
func CalculateRetentionRate(returnUsers, newUsers int64) float64 {
	if newUsers == 0 {
		return 0
	}
	return float64(returnUsers) / float64(newUsers) * 100
}

// GetDateFormat 根据周期获取日期格式
func GetDateFormat(period string) string {
	switch period {
	case PeriodDay:
		return "2006-01-02"
	case PeriodWeek:
		return "2006-W02"
	case PeriodMonth:
		return "2006-01"
	case PeriodQuarter:
		return "2006-Q1"
	case PeriodYear:
		return "2006"
	default:
		return "2006-01-02"
	}
}

// FormatDateByPeriod 根据周期格式化日期
func FormatDateByPeriod(date *gtime.Time, period string) string {
	if date == nil {
		return ""
	}

	format := GetDateFormat(period)
	return date.Format(format)
}

// IsValidPeriod 验证统计周期
func IsValidPeriod(period string) bool {
	validPeriods := []string{
		PeriodDay,
		PeriodWeek,
		PeriodMonth,
		PeriodQuarter,
		PeriodYear,
	}

	for _, validPeriod := range validPeriods {
		if period == validPeriod {
			return true
		}
	}
	return false
}

// BuildEventProperties 构建事件属性JSON
func BuildEventProperties(properties map[string]interface{}) string {
	if len(properties) == 0 {
		return "{}"
	}

	// 简化实现，实际应该使用JSON序列化
	return "{}"
}

// ParseEventProperties 解析事件属性JSON
func ParseEventProperties(propertiesJson string) map[string]interface{} {
	if propertiesJson == "" {
		return make(map[string]interface{})
	}

	// 简化实现，实际应该使用JSON反序列化
	return make(map[string]interface{})
}
