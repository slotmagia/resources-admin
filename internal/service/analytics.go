package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IAnalytics interface {
	// 概览统计
	GetOverviewStats(ctx context.Context, in *sysin.AnalyticsOverviewInp) (period string, dateRange *sysout.DateRangeModel, overview *sysout.AnalyticsOverviewModel, growth *sysout.GrowthModel, trends []*sysout.TrendDataModel, err error)

	// 用户统计
	GetUserStats(ctx context.Context, in *sysin.AnalyticsUsersInp) (userStats *sysout.AnalyticsUserStatsModel, demographics *sysout.DemographicsModel, registrationTrend []*sysout.TrendDataModel, activityTrend []*sysout.ActivityTrendModel, err error)

	// 资源统计
	GetResourceStats(ctx context.Context, in *sysin.AnalyticsResourcesInp) (resourceStats *sysout.ResourceStatsModel, topResources []*sysout.TopResourceModel, categoryStats []*sysout.AnalyticsCategoryStatsModel, typeStats []*sysout.TypeStatsModel, uploadTrend []*sysout.TrendDataModel, err error)

	// 销售统计
	GetSalesStats(ctx context.Context, in *sysin.AnalyticsSalesInp) (salesStats *sysout.SalesStatsModel, paymentMethods []*sysout.PaymentMethodModel, revenueTrend []*sysout.RevenueTrendModel, topProducts []*sysout.TopProductModel, err error)

	// 用户行为分析
	GetBehaviorStats(ctx context.Context, in *sysin.AnalyticsBehaviorInp) (pageViews *sysout.PageViewsModel, topPages []*sysout.TopPageModel, userFlow []*sysout.UserFlowModel, searchBehavior *sysout.SearchBehaviorModel, conversionFunnel []*sysout.ConversionStepModel, err error)

	// 实时统计
	GetRealtimeStats(ctx context.Context) (realtime *sysout.RealtimeStatsModel, recentActivity []*sysout.AnalyticsRecentActivityModel, topPages []*sysout.RealtimePageModel, trafficSources []*sysout.TrafficSourceModel, err error)

	// 自定义报表
	GenerateCustomReport(ctx context.Context, in *sysin.CustomReportInp) (report *sysout.CustomReportModel, err error)

	// 事件记录
	RecordEvents(ctx context.Context, in *sysin.RecordEventsInp) (result *sysout.EventRecordResultModel, err error)
}

var serviceAnalytics IAnalytics

func Analytics() IAnalytics {
	return serviceAnalytics
}

func RegisterAnalytics(i IAnalytics) {
	serviceAnalytics = i
}
