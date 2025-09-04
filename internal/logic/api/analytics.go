package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sAnalytics struct{}

func init() {
	service.RegisterAnalytics(NewAnalytics())
}

func NewAnalytics() *sAnalytics {
	return &sAnalytics{}
}

// GetOverviewStats 获取概览统计
func (s *sAnalytics) GetOverviewStats(ctx context.Context, in *sysin.AnalyticsOverviewInp) (string, *sysout.DateRangeModel, *sysout.AnalyticsOverviewModel, *sysout.GrowthModel, []*sysout.TrendDataModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", nil, nil, nil, nil, err
	}

	// 获取日期范围
	var startDate, endDate *gtime.Time
	if in.StartDate != "" && in.EndDate != "" {
		startDate = gconv.GTime(in.StartDate)
		endDate = gconv.GTime(in.EndDate)
	} else {
		startDate, endDate = sysin.GetDateRange(in.Period)
	}

	// 构建日期范围模型
	dateRange := sysout.BuildDateRangeModel(
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
	)

	// 获取当前周期统计
	overview, err := s.getOverviewData(ctx, startDate, endDate)
	if err != nil {
		return "", nil, nil, nil, nil, err
	}

	// 获取上一周期统计（用于计算增长）
	prevStartDate, prevEndDate := sysin.GetPreviousDateRange(in.Period)
	prevOverview, err := s.getOverviewData(ctx, prevStartDate, prevEndDate)
	if err != nil {
		g.Log().Warning(ctx, "获取上一周期统计失败:", err)
		prevOverview = &sysout.AnalyticsOverviewModel{} // 使用空数据
	}

	// 计算增长
	growth := sysout.BuildGrowthModel(
		sysout.BuildGrowthItemModel(float64(overview.TotalUsers), float64(prevOverview.TotalUsers)),
		sysout.BuildGrowthItemModel(overview.TotalRevenue, prevOverview.TotalRevenue),
		sysout.BuildGrowthItemModel(float64(overview.TotalOrders), float64(prevOverview.TotalOrders)),
	)

	// 获取趋势数据
	trends, err := s.getTrendData(ctx, startDate, endDate, in.Period)
	if err != nil {
		g.Log().Warning(ctx, "获取趋势数据失败:", err)
		trends = []*sysout.TrendDataModel{} // 使用空数据
	}

	return in.Period, dateRange, overview, growth, trends, nil
}

// GetUserStats 获取用户统计
func (s *sAnalytics) GetUserStats(ctx context.Context, in *sysin.AnalyticsUsersInp) (*sysout.AnalyticsUserStatsModel, *sysout.DemographicsModel, []*sysout.TrendDataModel, []*sysout.ActivityTrendModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取日期范围
	startDate, endDate := sysin.GetDateRange(in.Period)

	// 获取用户统计
	userStats, err := s.getUserStatsData(ctx, startDate, endDate)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取人口统计
	demographics, err := s.getDemographicsData(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取人口统计失败:", err)
		demographics = &sysout.DemographicsModel{}
	}

	// 获取注册趋势
	registrationTrend, err := s.getRegistrationTrend(ctx, startDate, endDate, in.Period)
	if err != nil {
		g.Log().Warning(ctx, "获取注册趋势失败:", err)
		registrationTrend = []*sysout.TrendDataModel{}
	}

	// 获取活动趋势
	activityTrend, err := s.getActivityTrend(ctx, startDate, endDate, in.Period)
	if err != nil {
		g.Log().Warning(ctx, "获取活动趋势失败:", err)
		activityTrend = []*sysout.ActivityTrendModel{}
	}

	return userStats, demographics, registrationTrend, activityTrend, nil
}

// GetResourceStats 获取资源统计
func (s *sAnalytics) GetResourceStats(ctx context.Context, in *sysin.AnalyticsResourcesInp) (*sysout.ResourceStatsModel, []*sysout.TopResourceModel, []*sysout.AnalyticsCategoryStatsModel, []*sysout.TypeStatsModel, []*sysout.TrendDataModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取日期范围
	startDate, endDate := sysin.GetDateRange(in.Period)

	// 获取资源统计
	resourceStats, err := s.getResourceStatsData(ctx, startDate, endDate, in.Category, in.Type)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取热门资源
	topResources, err := s.getTopResources(ctx, startDate, endDate, in.Category, in.Type)
	if err != nil {
		g.Log().Warning(ctx, "获取热门资源失败:", err)
		topResources = []*sysout.TopResourceModel{}
	}

	// 获取分类统计
	categoryStats, err := s.getCategoryStatsData(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取分类统计失败:", err)
		categoryStats = []*sysout.AnalyticsCategoryStatsModel{}
	}

	// 获取类型统计
	typeStats, err := s.getTypeStatsData(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取类型统计失败:", err)
		typeStats = []*sysout.TypeStatsModel{}
	}

	// 获取上传趋势
	uploadTrend, err := s.getUploadTrend(ctx, startDate, endDate, in.Period)
	if err != nil {
		g.Log().Warning(ctx, "获取上传趋势失败:", err)
		uploadTrend = []*sysout.TrendDataModel{}
	}

	return resourceStats, topResources, categoryStats, typeStats, uploadTrend, nil
}

// GetSalesStats 获取销售统计
func (s *sAnalytics) GetSalesStats(ctx context.Context, in *sysin.AnalyticsSalesInp) (*sysout.SalesStatsModel, []*sysout.PaymentMethodModel, []*sysout.RevenueTrendModel, []*sysout.TopProductModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取日期范围
	startDate, endDate := sysin.GetDateRange(in.Period)

	// 获取销售统计
	salesStats, err := s.getSalesStatsData(ctx, startDate, endDate)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取支付方式统计
	paymentMethods, err := s.getPaymentMethodStats(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取支付方式统计失败:", err)
		paymentMethods = []*sysout.PaymentMethodModel{}
	}

	// 获取收入趋势
	revenueTrend, err := s.getRevenueTrend(ctx, startDate, endDate, in.Period)
	if err != nil {
		g.Log().Warning(ctx, "获取收入趋势失败:", err)
		revenueTrend = []*sysout.RevenueTrendModel{}
	}

	// 获取热门产品
	topProducts, err := s.getTopProducts(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取热门产品失败:", err)
		topProducts = []*sysout.TopProductModel{}
	}

	return salesStats, paymentMethods, revenueTrend, topProducts, nil
}

// GetBehaviorStats 获取用户行为分析
func (s *sAnalytics) GetBehaviorStats(ctx context.Context, in *sysin.AnalyticsBehaviorInp) (*sysout.PageViewsModel, []*sysout.TopPageModel, []*sysout.UserFlowModel, *sysout.SearchBehaviorModel, []*sysout.ConversionStepModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取日期范围
	startDate, endDate := sysin.GetDateRange(in.Period)

	// 获取页面浏览统计
	pageViews, err := s.getPageViewsData(ctx, startDate, endDate)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取热门页面
	topPages, err := s.getTopPages(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取热门页面失败:", err)
		topPages = []*sysout.TopPageModel{}
	}

	// 获取用户流
	userFlow, err := s.getUserFlow(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取用户流失败:", err)
		userFlow = []*sysout.UserFlowModel{}
	}

	// 获取搜索行为
	searchBehavior, err := s.getSearchBehavior(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取搜索行为失败:", err)
		searchBehavior = &sysout.SearchBehaviorModel{}
	}

	// 获取转化漏斗
	conversionFunnel, err := s.getConversionFunnel(ctx, startDate, endDate)
	if err != nil {
		g.Log().Warning(ctx, "获取转化漏斗失败:", err)
		conversionFunnel = []*sysout.ConversionStepModel{}
	}

	return pageViews, topPages, userFlow, searchBehavior, conversionFunnel, nil
}

// GetRealtimeStats 获取实时统计
func (s *sAnalytics) GetRealtimeStats(ctx context.Context) (*sysout.RealtimeStatsModel, []*sysout.AnalyticsRecentActivityModel, []*sysout.RealtimePageModel, []*sysout.TrafficSourceModel, error) {
	// 获取实时统计
	realtime, err := s.getRealtimeData(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取最近活动
	recentActivity, err := s.getRecentActivity(ctx)
	if err != nil {
		g.Log().Warning(ctx, "获取最近活动失败:", err)
		recentActivity = []*sysout.AnalyticsRecentActivityModel{}
	}

	// 获取实时热门页面
	topPages, err := s.getRealtimeTopPages(ctx)
	if err != nil {
		g.Log().Warning(ctx, "获取实时热门页面失败:", err)
		topPages = []*sysout.RealtimePageModel{}
	}

	// 获取流量来源
	trafficSources, err := s.getTrafficSources(ctx)
	if err != nil {
		g.Log().Warning(ctx, "获取流量来源失败:", err)
		trafficSources = []*sysout.TrafficSourceModel{}
	}

	return realtime, recentActivity, topPages, trafficSources, nil
}

// GenerateCustomReport 生成自定义报表
func (s *sAnalytics) GenerateCustomReport(ctx context.Context, in *sysin.CustomReportInp) (*sysout.CustomReportModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 简化实现，实际应该根据指标和维度动态生成报表
	reportId := "report_" + gtime.Now().Format("20060102150405")

	report := &sysout.CustomReportModel{
		Id:          reportId,
		Name:        in.Name,
		GeneratedAt: gtime.Now().Format("2006-01-02T15:04:05Z"),
		Data:        []map[string]interface{}{},
		Summary:     map[string]float64{},
	}

	return report, nil
}

// RecordEvents 记录事件
func (s *sAnalytics) RecordEvents(ctx context.Context, in *sysin.RecordEventsInp) (*sysout.EventRecordResultModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	processed := len(in.Events)
	successful := 0
	failed := 0

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))

	// 处理每个事件
	for _, eventInp := range in.Events {
		err := s.recordSingleEvent(ctx, userId, eventInp)
		if err != nil {
			failed++
			g.Log().Warning(ctx, "记录事件失败:", err)
		} else {
			successful++
		}
	}

	return sysout.BuildEventRecordResultModel(processed, successful, failed), nil
}

// 辅助方法

// getOverviewData 获取概览数据
func (s *sAnalytics) getOverviewData(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.AnalyticsOverviewModel, error) {
	// 查询用户数据
	totalUsers, err := g.DB().Model("users").Where("created_at <= ?", endDate).Count()
	if err != nil {
		return nil, gerror.Newf("查询总用户数失败: %v", err)
	}

	newUsers, err := g.DB().Model("users").Where("created_at BETWEEN ? AND ?", startDate, endDate).Count()
	if err != nil {
		return nil, gerror.Newf("查询新用户数失败: %v", err)
	}

	// 查询活跃用户数（简化实现）
	activeUsers := newUsers // 简化处理

	// 查询资源数据
	totalResources, err := g.DB().Model("resources").Where("created_at <= ? AND deleted_at IS NULL", endDate).Count()
	if err != nil {
		return nil, gerror.Newf("查询总资源数失败: %v", err)
	}

	newResources, err := g.DB().Model("resources").Where("created_at BETWEEN ? AND ? AND deleted_at IS NULL", startDate, endDate).Count()
	if err != nil {
		return nil, gerror.Newf("查询新资源数失败: %v", err)
	}

	// 查询下载数据
	totalDownloads, err := g.DB().Model("downloads").Where("created_at BETWEEN ? AND ?", startDate, endDate).Count()
	if err != nil {
		return nil, gerror.Newf("查询总下载数失败: %v", err)
	}

	// 简化实现，订单和收入数据使用模拟数据
	totalOrders := int64(0)
	totalRevenue := float64(0)

	return sysout.BuildAnalyticsOverviewModel(
		int64(totalUsers),
		int64(newUsers),
		int64(activeUsers),
		int64(totalResources),
		int64(newResources),
		totalOrders,
		totalRevenue,
		int64(totalDownloads),
	), nil
}

// getTrendData 获取趋势数据
func (s *sAnalytics) getTrendData(ctx context.Context, startDate, endDate *gtime.Time, period string) ([]*sysout.TrendDataModel, error) {
	// 简化实现，返回空数据
	return []*sysout.TrendDataModel{}, nil
}

// getUserStatsData 获取用户统计数据
func (s *sAnalytics) getUserStatsData(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.AnalyticsUserStatsModel, error) {
	// 查询用户统计
	totalUsers, _ := g.DB().Model("users").Where("created_at <= ?", endDate).Count()
	newUsers, _ := g.DB().Model("users").Where("created_at BETWEEN ? AND ?", startDate, endDate).Count()
	activeUsers := newUsers // 简化处理

	return sysout.BuildAnalyticsUserStatsModel(
		int64(totalUsers),
		int64(newUsers),
		int64(activeUsers),
		68.5, // 留存率
		1800, // 平均会话时长
		32.1, // 跳出率
	), nil
}

// getDemographicsData 获取人口统计数据
func (s *sAnalytics) getDemographicsData(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.DemographicsModel, error) {
	// 简化实现，返回模拟数据
	return &sysout.DemographicsModel{
		AgeGroups: []*sysout.DemographicItemModel{},
		Locations: []*sysout.DemographicItemModel{},
		Devices:   []*sysout.DemographicItemModel{},
	}, nil
}

// getRegistrationTrend 获取注册趋势
func (s *sAnalytics) getRegistrationTrend(ctx context.Context, startDate, endDate *gtime.Time, period string) ([]*sysout.TrendDataModel, error) {
	// 简化实现，返回空数据
	return []*sysout.TrendDataModel{}, nil
}

// getActivityTrend 获取活动趋势
func (s *sAnalytics) getActivityTrend(ctx context.Context, startDate, endDate *gtime.Time, period string) ([]*sysout.ActivityTrendModel, error) {
	// 简化实现，返回空数据
	return []*sysout.ActivityTrendModel{}, nil
}

// getResourceStatsData 获取资源统计数据
func (s *sAnalytics) getResourceStatsData(ctx context.Context, startDate, endDate *gtime.Time, category, resourceType string) (*sysout.ResourceStatsModel, error) {
	// 构建查询条件
	query := g.DB().Model("resources").Where("deleted_at IS NULL")

	if category != "" {
		query = query.Where("category_id IN (SELECT id FROM categories WHERE name = ?)", category)
	}
	if resourceType != "" {
		query = query.Where("file_type = ?", resourceType)
	}

	totalResources, _ := query.Where("created_at <= ?", endDate).Count()
	newResources, _ := query.Where("created_at BETWEEN ? AND ?", startDate, endDate).Count()

	// 查询浏览和下载数据（简化实现）
	totalViews := int64(0)
	totalDownloads, _ := g.DB().Model("downloads").Where("created_at BETWEEN ? AND ?", startDate, endDate).Count()

	return sysout.BuildResourceStatsModel(
		int64(totalResources),
		int64(newResources),
		totalViews,
		int64(totalDownloads),
		4.6,  // 平均评分
		12.5, // 转化率
	), nil
}

// 其他辅助方法的简化实现
func (s *sAnalytics) getTopResources(ctx context.Context, startDate, endDate *gtime.Time, category, resourceType string) ([]*sysout.TopResourceModel, error) {
	return []*sysout.TopResourceModel{}, nil
}

func (s *sAnalytics) getCategoryStatsData(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.AnalyticsCategoryStatsModel, error) {
	return []*sysout.AnalyticsCategoryStatsModel{}, nil
}

func (s *sAnalytics) getTypeStatsData(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.TypeStatsModel, error) {
	return []*sysout.TypeStatsModel{}, nil
}

func (s *sAnalytics) getUploadTrend(ctx context.Context, startDate, endDate *gtime.Time, period string) ([]*sysout.TrendDataModel, error) {
	return []*sysout.TrendDataModel{}, nil
}

func (s *sAnalytics) getSalesStatsData(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.SalesStatsModel, error) {
	return sysout.BuildSalesStatsModel(0, 0, 0, 0, 0, 0), nil
}

func (s *sAnalytics) getPaymentMethodStats(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.PaymentMethodModel, error) {
	return []*sysout.PaymentMethodModel{}, nil
}

func (s *sAnalytics) getRevenueTrend(ctx context.Context, startDate, endDate *gtime.Time, period string) ([]*sysout.RevenueTrendModel, error) {
	return []*sysout.RevenueTrendModel{}, nil
}

func (s *sAnalytics) getTopProducts(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.TopProductModel, error) {
	return []*sysout.TopProductModel{}, nil
}

func (s *sAnalytics) getPageViewsData(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.PageViewsModel, error) {
	return sysout.BuildPageViewsModel(0, 0, 0, 0), nil
}

func (s *sAnalytics) getTopPages(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.TopPageModel, error) {
	return []*sysout.TopPageModel{}, nil
}

func (s *sAnalytics) getUserFlow(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.UserFlowModel, error) {
	return []*sysout.UserFlowModel{}, nil
}

func (s *sAnalytics) getSearchBehavior(ctx context.Context, startDate, endDate *gtime.Time) (*sysout.SearchBehaviorModel, error) {
	return sysout.BuildSearchBehaviorModel(0, 0, 0, 0, []*sysout.SearchQueryModel{}), nil
}

func (s *sAnalytics) getConversionFunnel(ctx context.Context, startDate, endDate *gtime.Time) ([]*sysout.ConversionStepModel, error) {
	return []*sysout.ConversionStepModel{}, nil
}

func (s *sAnalytics) getRealtimeData(ctx context.Context) (*sysout.RealtimeStatsModel, error) {
	return sysout.BuildRealtimeStatsModel(0, 0, 0, 0, gtime.Now().Format("2006-01-02T15:04:05Z")), nil
}

func (s *sAnalytics) getRecentActivity(ctx context.Context) ([]*sysout.AnalyticsRecentActivityModel, error) {
	return []*sysout.AnalyticsRecentActivityModel{}, nil
}

func (s *sAnalytics) getRealtimeTopPages(ctx context.Context) ([]*sysout.RealtimePageModel, error) {
	return []*sysout.RealtimePageModel{}, nil
}

func (s *sAnalytics) getTrafficSources(ctx context.Context) ([]*sysout.TrafficSourceModel, error) {
	return []*sysout.TrafficSourceModel{}, nil
}

// recordSingleEvent 记录单个事件
func (s *sAnalytics) recordSingleEvent(ctx context.Context, userId int64, eventInp *sysin.AnalyticsEventInp) error {
	// 创建事件记录
	event := &entity.AnalyticsEvent{
		UserId:     userId,
		EventType:  eventInp.Type,
		Properties: entity.BuildEventProperties(eventInp.Properties),
		CreatedAt:  gtime.Now(),
	}

	// 从属性中提取页面信息
	if page, ok := eventInp.Properties["page"].(string); ok {
		event.Page = page
	}
	if referrer, ok := eventInp.Properties["referrer"].(string); ok {
		event.Referrer = referrer
	}

	// 保存事件
	_, err := g.DB().Model("analytics_events").Data(event).Insert()
	if err != nil {
		return gerror.Newf("保存事件失败: %v", err)
	}

	return nil
}
