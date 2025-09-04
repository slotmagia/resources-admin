package api

import (
	analytics "client-app/internal/api/v1/analytics"
	"client-app/internal/service"
	"context"
)

// 统计分析控制器
type cAnalytics struct{}

func Analytics() *cAnalytics {
	return &cAnalytics{}
}

// Overview 获取概览统计
func (c *cAnalytics) Overview(ctx context.Context, req *analytics.OverviewReq) (res *analytics.OverviewRes, err error) {
	period, dateRange, overview, growth, trends, err := service.Analytics().GetOverviewStats(ctx, &req.AnalyticsOverviewInp)
	if err != nil {
		return nil, err
	}

	return &analytics.OverviewRes{
		Period:    period,
		DateRange: dateRange,
		Overview:  overview,
		Growth:    growth,
		Trends:    trends,
	}, nil
}

// Users 获取用户统计
func (c *cAnalytics) Users(ctx context.Context, req *analytics.UsersReq) (res *analytics.UsersRes, err error) {
	userStats, demographics, registrationTrend, activityTrend, err := service.Analytics().GetUserStats(ctx, &req.AnalyticsUsersInp)
	if err != nil {
		return nil, err
	}

	return &analytics.UsersRes{
		UserStats:         userStats,
		Demographics:      demographics,
		RegistrationTrend: registrationTrend,
		ActivityTrend:     activityTrend,
	}, nil
}

// Resources 获取资源统计
func (c *cAnalytics) Resources(ctx context.Context, req *analytics.ResourcesReq) (res *analytics.ResourcesRes, err error) {
	resourceStats, topResources, categoryStats, typeStats, uploadTrend, err := service.Analytics().GetResourceStats(ctx, &req.AnalyticsResourcesInp)
	if err != nil {
		return nil, err
	}

	return &analytics.ResourcesRes{
		ResourceStats: resourceStats,
		TopResources:  topResources,
		CategoryStats: categoryStats,
		TypeStats:     typeStats,
		UploadTrend:   uploadTrend,
	}, nil
}

// Sales 获取销售统计
func (c *cAnalytics) Sales(ctx context.Context, req *analytics.SalesReq) (res *analytics.SalesRes, err error) {
	salesStats, paymentMethods, revenueTrend, topProducts, err := service.Analytics().GetSalesStats(ctx, &req.AnalyticsSalesInp)
	if err != nil {
		return nil, err
	}

	return &analytics.SalesRes{
		SalesStats:     salesStats,
		PaymentMethods: paymentMethods,
		RevenueTrend:   revenueTrend,
		TopProducts:    topProducts,
	}, nil
}

// Behavior 获取用户行为分析
func (c *cAnalytics) Behavior(ctx context.Context, req *analytics.BehaviorReq) (res *analytics.BehaviorRes, err error) {
	pageViews, topPages, userFlow, searchBehavior, conversionFunnel, err := service.Analytics().GetBehaviorStats(ctx, &req.AnalyticsBehaviorInp)
	if err != nil {
		return nil, err
	}

	return &analytics.BehaviorRes{
		PageViews:        pageViews,
		TopPages:         topPages,
		UserFlow:         userFlow,
		SearchBehavior:   searchBehavior,
		ConversionFunnel: conversionFunnel,
	}, nil
}

// Realtime 获取实时统计
func (c *cAnalytics) Realtime(ctx context.Context, req *analytics.RealtimeReq) (res *analytics.RealtimeRes, err error) {
	realtime, recentActivity, topPages, trafficSources, err := service.Analytics().GetRealtimeStats(ctx)
	if err != nil {
		return nil, err
	}

	return &analytics.RealtimeRes{
		Realtime:       realtime,
		RecentActivity: recentActivity,
		TopPages:       topPages,
		TrafficSources: trafficSources,
	}, nil
}
