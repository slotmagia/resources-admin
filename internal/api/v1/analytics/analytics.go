package analytics

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取概览统计请求
type OverviewReq struct {
	g.Meta `path:"/analytics/overview" method:"get" summary:"获取概览统计" tags:"统计分析"`
	sysin.AnalyticsOverviewInp
}

type OverviewRes struct {
	Period    string                         `json:"period"`
	DateRange *sysout.DateRangeModel         `json:"date_range"`
	Overview  *sysout.AnalyticsOverviewModel `json:"overview"`
	Growth    *sysout.GrowthModel            `json:"growth"`
	Trends    []*sysout.TrendDataModel       `json:"trends"`
}

// 获取用户统计请求
type UsersReq struct {
	g.Meta `path:"/analytics/users" method:"get" summary:"获取用户统计" tags:"统计分析"`
	sysin.AnalyticsUsersInp
}

type UsersRes struct {
	UserStats         *sysout.AnalyticsUserStatsModel `json:"user_stats"`
	Demographics      *sysout.DemographicsModel       `json:"demographics"`
	RegistrationTrend []*sysout.TrendDataModel        `json:"registration_trend"`
	ActivityTrend     []*sysout.ActivityTrendModel    `json:"activity_trend"`
}

// 获取资源统计请求
type ResourcesReq struct {
	g.Meta `path:"/analytics/resources" method:"get" summary:"获取资源统计" tags:"统计分析"`
	sysin.AnalyticsResourcesInp
}

type ResourcesRes struct {
	ResourceStats *sysout.ResourceStatsModel            `json:"resource_stats"`
	TopResources  []*sysout.TopResourceModel            `json:"top_resources"`
	CategoryStats []*sysout.AnalyticsCategoryStatsModel `json:"category_stats"`
	TypeStats     []*sysout.TypeStatsModel              `json:"type_stats"`
	UploadTrend   []*sysout.TrendDataModel              `json:"upload_trend"`
}

// 获取销售统计请求
type SalesReq struct {
	g.Meta `path:"/analytics/sales" method:"get" summary:"获取销售统计" tags:"统计分析"`
	sysin.AnalyticsSalesInp
}

type SalesRes struct {
	SalesStats     *sysout.SalesStatsModel      `json:"sales_stats"`
	PaymentMethods []*sysout.PaymentMethodModel `json:"payment_methods"`
	RevenueTrend   []*sysout.RevenueTrendModel  `json:"revenue_trend"`
	TopProducts    []*sysout.TopProductModel    `json:"top_products"`
}

// 获取用户行为分析请求
type BehaviorReq struct {
	g.Meta `path:"/analytics/behavior" method:"get" summary:"获取用户行为分析" tags:"统计分析"`
	sysin.AnalyticsBehaviorInp
}

type BehaviorRes struct {
	PageViews        *sysout.PageViewsModel        `json:"page_views"`
	TopPages         []*sysout.TopPageModel        `json:"top_pages"`
	UserFlow         []*sysout.UserFlowModel       `json:"user_flow"`
	SearchBehavior   *sysout.SearchBehaviorModel   `json:"search_behavior"`
	ConversionFunnel []*sysout.ConversionStepModel `json:"conversion_funnel"`
}

// 获取实时统计请求
type RealtimeReq struct {
	g.Meta `path:"/analytics/realtime" method:"get" summary:"获取实时统计" tags:"统计分析"`
}

type RealtimeRes struct {
	Realtime       *sysout.RealtimeStatsModel             `json:"realtime"`
	RecentActivity []*sysout.AnalyticsRecentActivityModel `json:"recent_activity"`
	TopPages       []*sysout.RealtimePageModel            `json:"top_pages"`
	TrafficSources []*sysout.TrafficSourceModel           `json:"traffic_sources"`
}
