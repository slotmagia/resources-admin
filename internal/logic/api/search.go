package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSearch struct{}

func init() {
	service.RegisterSearch(NewSearch())
}

func NewSearch() *sSearch {
	return &sSearch{}
}

// Search 全文搜索
func (s *sSearch) Search(ctx context.Context, in *sysin.SearchInp) ([]*sysout.SearchResultModel, *sysout.PaginationModel, *sysout.SearchFacetsModel, float64, []string, error) {
	startTime := time.Now()

	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, 0, nil, err
	}

	// 获取当前用户ID（可选）
	userId := gconv.Int64(ctx.Value("user_id"))

	// 构建基础搜索查询
	baseQuery := g.DB().Model("resources r").
		LeftJoin("users u", "r.author_id = u.id").
		LeftJoin("categories c", "r.category_id = c.id").
		LeftJoin("resource_stats rs", "r.id = rs.resource_id").
		Where("r.deleted_at IS NULL AND r.status = ?", entity.ResourceStatusPublished)

	// 关键词搜索
	searchKeyword := strings.TrimSpace(in.Q)
	if searchKeyword != "" {
		baseQuery = baseQuery.Where("(r.title LIKE ? OR r.description LIKE ? OR r.tags LIKE ?)",
			"%"+searchKeyword+"%", "%"+searchKeyword+"%", "%"+searchKeyword+"%")
	}

	// 应用筛选条件
	baseQuery = s.applyFilters(baseQuery, in)

	// 查询总数（不需要指定字段）
	total, err := baseQuery.Count()
	if err != nil {
		return nil, nil, nil, 0, nil, gerror.Newf("查询搜索结果总数失败: %v", err)
	}

	// 应用排序和字段选择
	query := s.applySorting(baseQuery, in).
		Fields("r.*, u.name as author_name, u.email_verified as author_verified, c.name as category_name, rs.downloads, rs.views, rs.rating, rs.review_count")

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, 0, nil, gerror.Newf("查询搜索结果失败: %v", err)
	}

	// 转换为输出模型
	searchResults := make([]*sysout.SearchResultModel, 0, len(results))
	for _, result := range results {
		resource := s.mapResultToResource(result)
		user := s.mapResultToUser(result)
		model := sysout.ConvertToSearchResultModel(resource, user, searchKeyword)

		// 设置分类名称
		if categoryName := gconv.String(result["category_name"]); categoryName != "" {
			model.Category = categoryName
		}

		searchResults = append(searchResults, model)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	// 构建分面信息
	facets, err := s.buildSearchFacets(ctx, in)
	if err != nil {
		g.Log().Warning(ctx, "构建搜索分面失败:", err)
	}

	// 获取搜索建议
	suggestions, err := s.getSearchSuggestions(ctx, searchKeyword, 5)
	if err != nil {
		g.Log().Warning(ctx, "获取搜索建议失败:", err)
	}

	// 记录搜索日志
	go s.logSearch(ctx, userId, in, int(total), time.Since(startTime).Seconds())

	// 保存搜索历史（如果用户已登录）
	if userId > 0 {
		go s.saveSearchToHistory(ctx, userId, searchKeyword, int(total))
	}

	searchTime := time.Since(startTime).Seconds()
	return searchResults, pagination, facets, searchTime, suggestions, nil
}

// GetSuggestions 获取搜索建议
func (s *sSearch) GetSuggestions(ctx context.Context, in *sysin.SuggestionsInp) ([]*sysout.SearchSuggestionModel, float64, error) {
	startTime := time.Now()

	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, 0, err
	}

	var suggestions []*sysout.SearchSuggestionModel

	// 根据类型获取不同的建议
	switch in.Type {
	case "keyword":
		keywordSuggestions, err := s.getKeywordSuggestions(ctx, in.Q, in.Limit)
		if err == nil {
			suggestions = append(suggestions, keywordSuggestions...)
		}
	case "category":
		categorySuggestions, err := s.getCategorySuggestions(ctx, in.Q, in.Limit)
		if err == nil {
			suggestions = append(suggestions, categorySuggestions...)
		}
	case "author":
		authorSuggestions, err := s.getAuthorSuggestions(ctx, in.Q, in.Limit)
		if err == nil {
			suggestions = append(suggestions, authorSuggestions...)
		}
	case "tag":
		tagSuggestions, err := s.getTagSuggestions(ctx, in.Q, in.Limit)
		if err == nil {
			suggestions = append(suggestions, tagSuggestions...)
		}
	default: // "all"
		// 获取所有类型的建议
		keywordSuggestions, _ := s.getKeywordSuggestions(ctx, in.Q, in.Limit/4)
		suggestions = append(suggestions, keywordSuggestions...)

		categorySuggestions, _ := s.getCategorySuggestions(ctx, in.Q, in.Limit/4)
		suggestions = append(suggestions, categorySuggestions...)

		authorSuggestions, _ := s.getAuthorSuggestions(ctx, in.Q, in.Limit/4)
		suggestions = append(suggestions, authorSuggestions...)

		tagSuggestions, _ := s.getTagSuggestions(ctx, in.Q, in.Limit/4)
		suggestions = append(suggestions, tagSuggestions...)
	}

	// 限制返回数量
	if len(suggestions) > in.Limit {
		suggestions = suggestions[:in.Limit]
	}

	responseTime := time.Since(startTime).Seconds()
	return suggestions, responseTime, nil
}

// GetTrendingKeywords 获取热门搜索关键词
func (s *sSearch) GetTrendingKeywords(ctx context.Context, in *sysin.TrendingSearchInp) ([]*sysout.TrendingKeywordModel, string, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, "", err
	}

	// 计算时间范围
	var startDate *gtime.Time
	switch in.Period {
	case "day":
		startDate = gtime.Now().AddDate(0, 0, -1)
	case "week":
		startDate = gtime.Now().AddDate(0, 0, -7)
	case "month":
		startDate = gtime.Now().AddDate(0, -1, 0)
	case "year":
		startDate = gtime.Now().AddDate(-1, 0, 0)
	default:
		startDate = gtime.Now().AddDate(0, 0, -7)
	}

	// 查询热门关键词
	query := g.DB().Model("search_keywords").
		Where("updated_at >= ?", startDate).
		Order("search_count DESC, updated_at DESC").
		Limit(in.Limit)

	// 分类筛选
	if in.Category != "" {
		query = query.Where("category = ?", in.Category)
	}

	var keywords []*entity.SearchKeyword
	err := query.Scan(&keywords)
	if err != nil {
		return nil, "", gerror.Newf("查询热门关键词失败: %v", err)
	}

	// 转换为输出模型
	trendingKeywords := make([]*sysout.TrendingKeywordModel, 0, len(keywords))
	for i, keyword := range keywords {
		model := sysout.ConvertToTrendingKeywordModel(
			keyword.Keyword,
			keyword.SearchCount,
			i+1, // 排名从1开始
			keyword.GetRankChange(),
			keyword.Category,
		)
		trendingKeywords = append(trendingKeywords, model)
	}

	updatedAt := gtime.Now().Format("2006-01-02T15:04:05Z")
	return trendingKeywords, updatedAt, nil
}

// GetSearchHistory 获取搜索历史
func (s *sSearch) GetSearchHistory(ctx context.Context, in *sysin.SearchHistoryInp) ([]*sysout.SearchHistoryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询搜索历史
	var histories []*entity.SearchHistory
	err := g.DB().Model("search_history").
		Where("user_id = ?", userId).
		Order("created_at DESC").
		Limit(in.Limit).
		Scan(&histories)
	if err != nil {
		return nil, gerror.Newf("查询搜索历史失败: %v", err)
	}

	// 转换为输出模型
	historyModels := make([]*sysout.SearchHistoryModel, 0, len(histories))
	for _, history := range histories {
		model := sysout.ConvertToSearchHistoryModel(history)
		historyModels = append(historyModels, model)
	}

	return historyModels, nil
}

// SaveSearch 保存搜索
func (s *sSearch) SaveSearch(ctx context.Context, in *sysin.SaveSearchInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	return s.saveSearchToHistory(ctx, userId, in.Keyword, in.ResultCount)
}

// ClearSearchHistory 清除搜索历史
func (s *sSearch) ClearSearchHistory(ctx context.Context, in *sysin.ClearHistoryInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 构建删除条件
	deleteQuery := g.DB().Model("search_history").Where("user_id = ?", userId)

	// 如果指定了关键词，只删除该关键词的历史
	if in.Keyword != "" {
		deleteQuery = deleteQuery.Where("keyword = ?", in.Keyword)
	}

	_, err := deleteQuery.Delete()
	if err != nil {
		return gerror.Newf("清除搜索历史失败: %v", err)
	}

	return nil
}

// 辅助方法

// applyFilters 应用搜索筛选条件
func (s *sSearch) applyFilters(query *gdb.Model, in *sysin.SearchInp) *gdb.Model {
	// 分类筛选
	if in.Category != "" {
		query = query.Where("c.name = ?", in.Category)
	}

	// 类型筛选
	if in.Type != "" {
		query = query.Where("r.file_type = ?", in.Type)
	}

	// 价格筛选
	if in.PriceMin > 0 {
		query = query.Where("r.price >= ?", in.PriceMin)
	}
	if in.PriceMax > 0 {
		query = query.Where("r.price <= ?", in.PriceMax)
	}

	// 评分筛选
	if in.Rating > 0 {
		query = query.Where("rs.rating >= ?", in.Rating)
	}

	// 作者筛选
	if in.Author != "" {
		query = query.Where("u.username LIKE ?", "%"+in.Author+"%")
	}

	// 标签筛选
	if in.Tags != "" {
		tags := strings.Split(in.Tags, ",")
		for _, tag := range tags {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				query = query.Where("r.tags LIKE ?", "%"+tag+"%")
			}
		}
	}

	// 时间范围筛选
	if in.DateRange != "" {
		var startDate *gtime.Time
		switch in.DateRange {
		case "today":
			startDate = gtime.Now().StartOfDay()
		case "week":
			startDate = gtime.Now().AddDate(0, 0, -7)
		case "month":
			startDate = gtime.Now().AddDate(0, -1, 0)
		case "year":
			startDate = gtime.Now().AddDate(-1, 0, 0)
		}
		if startDate != nil {
			query = query.Where("r.created_at >= ?", startDate)
		}
	}

	return query
}

// applySorting 应用搜索排序
func (s *sSearch) applySorting(query *gdb.Model, in *sysin.SearchInp) *gdb.Model {
	orderBy := ""

	switch in.SortBy {
	case "latest":
		orderBy = "r.created_at"
	case "popular":
		orderBy = "rs.downloads"
	case "price":
		orderBy = "r.price"
	case "rating":
		orderBy = "rs.rating"
	default: // relevance
		// 相关性排序（简化实现）
		orderBy = "rs.downloads DESC, rs.rating DESC, r.created_at"
		return query.Order(orderBy)
	}

	if in.SortOrder == "asc" {
		orderBy += " ASC"
	} else {
		orderBy += " DESC"
	}

	return query.Order(orderBy)
}

// buildSearchFacets 构建搜索分面
func (s *sSearch) buildSearchFacets(ctx context.Context, in *sysin.SearchInp) (*sysout.SearchFacetsModel, error) {
	// 获取分类分面
	categories, err := s.getCategoryFacets(ctx, in)
	if err != nil {
		return nil, err
	}

	// 获取类型分面
	types, err := s.getTypeFacets(ctx, in)
	if err != nil {
		return nil, err
	}

	// 获取价格范围分面
	priceRanges, err := s.getPriceRangeFacets(ctx, in)
	if err != nil {
		return nil, err
	}

	// 获取作者分面
	authors, err := s.getAuthorFacets(ctx, in)
	if err != nil {
		return nil, err
	}

	return sysout.BuildSearchFacetsModel(categories, types, priceRanges, authors), nil
}

// getCategoryFacets 获取分类分面
func (s *sSearch) getCategoryFacets(ctx context.Context, in *sysin.SearchInp) ([]*sysout.SearchFacetModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("resources r").
		LeftJoin("categories c", "r.category_id = c.id").
		Where("r.deleted_at IS NULL AND r.status = ?", entity.ResourceStatusPublished).
		Fields("c.name, COUNT(*) as count").
		Group("c.id, c.name").
		Order("count DESC").
		Limit(10).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	var facets []*sysout.SearchFacetModel
	for _, result := range results {
		name := gconv.String(result["name"])
		if name != "" {
			facet := &sysout.SearchFacetModel{
				Name:     name,
				Count:    gconv.Int64(result["count"]),
				Selected: name == in.Category,
			}
			facets = append(facets, facet)
		}
	}

	return facets, nil
}

// getTypeFacets 获取类型分面
func (s *sSearch) getTypeFacets(ctx context.Context, in *sysin.SearchInp) ([]*sysout.SearchTypeFacetModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("resources").
		Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished).
		Fields("file_type, COUNT(*) as count").
		Group("file_type").
		Order("count DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	typeCounts := make(map[string]int64)
	for _, result := range results {
		fileType := gconv.String(result["file_type"])
		count := gconv.Int64(result["count"])
		typeCounts[fileType] = count
	}

	return sysout.BuildSearchTypeFacets(typeCounts, in.Type), nil
}

// getPriceRangeFacets 获取价格范围分面
func (s *sSearch) getPriceRangeFacets(ctx context.Context, in *sysin.SearchInp) ([]*sysout.SearchPriceRangeModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("resources").
		Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished).
		Fields("price").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	priceCounts := make(map[string]int64)
	for _, result := range results {
		price := gconv.Float64(result["price"])
		priceRange := entity.GetPriceRange(price)
		priceCounts[priceRange]++
	}

	return sysout.BuildSearchPriceRanges(priceCounts), nil
}

// getAuthorFacets 获取作者分面
func (s *sSearch) getAuthorFacets(ctx context.Context, in *sysin.SearchInp) ([]*sysout.SearchAuthorFacetModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("resources r").
		LeftJoin("users u", "r.author_id = u.id").
		Where("r.deleted_at IS NULL AND r.status = ?", entity.ResourceStatusPublished).
		Fields("u.id, u.username, COUNT(*) as count").
		Group("u.id, u.username").
		Order("count DESC").
		Limit(10).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	var facets []*sysout.SearchAuthorFacetModel
	for _, result := range results {
		username := gconv.String(result["username"])
		if username != "" {
			facet := &sysout.SearchAuthorFacetModel{
				Id:    gconv.Int64(result["id"]),
				Name:  username,
				Count: gconv.Int64(result["count"]),
			}
			facets = append(facets, facet)
		}
	}

	return facets, nil
}

// getSearchSuggestions 获取搜索建议
func (s *sSearch) getSearchSuggestions(ctx context.Context, keyword string, limit int) ([]string, error) {
	if keyword == "" {
		return []string{}, nil
	}

	var suggestions []string

	// 从搜索建议表获取
	var results []map[string]interface{}
	err := g.DB().Model("search_suggestions").
		Where("text LIKE ? AND status = ?", "%"+keyword+"%", entity.SuggestionStatusActive).
		Order("count DESC, priority DESC").
		Limit(limit).
		Fields("text").
		Scan(&results)
	if err == nil {
		for _, result := range results {
			text := gconv.String(result["text"])
			if text != "" {
				suggestions = append(suggestions, text)
			}
		}
	}

	return suggestions, nil
}

// getKeywordSuggestions 获取关键词建议
func (s *sSearch) getKeywordSuggestions(ctx context.Context, prefix string, limit int) ([]*sysout.SearchSuggestionModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("search_keywords").
		Where("keyword LIKE ?", prefix+"%").
		Order("search_count DESC").
		Limit(limit).
		Fields("keyword, search_count").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	var suggestions []*sysout.SearchSuggestionModel
	for _, result := range results {
		keyword := gconv.String(result["keyword"])
		count := gconv.Int64(result["search_count"])
		suggestion := sysout.ConvertToSearchSuggestionModel(keyword, "keyword", count, prefix)
		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}

// getCategorySuggestions 获取分类建议
func (s *sSearch) getCategorySuggestions(ctx context.Context, prefix string, limit int) ([]*sysout.SearchSuggestionModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("categories").
		Where("name LIKE ? AND deleted_at IS NULL", "%"+prefix+"%").
		Order("sort ASC").
		Limit(limit).
		Fields("name").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	var suggestions []*sysout.SearchSuggestionModel
	for _, result := range results {
		name := gconv.String(result["name"])
		suggestion := sysout.ConvertToSearchSuggestionModel(name, "category", 0, prefix)
		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}

// getAuthorSuggestions 获取作者建议
func (s *sSearch) getAuthorSuggestions(ctx context.Context, prefix string, limit int) ([]*sysout.SearchSuggestionModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("users").
		Where("username LIKE ?", "%"+prefix+"%").
		Order("id ASC").
		Limit(limit).
		Fields("username").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	var suggestions []*sysout.SearchSuggestionModel
	for _, result := range results {
		username := gconv.String(result["username"])
		suggestion := sysout.ConvertToSearchSuggestionModel(username, "author", 0, prefix)
		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}

// getTagSuggestions 获取标签建议
func (s *sSearch) getTagSuggestions(ctx context.Context, prefix string, limit int) ([]*sysout.SearchSuggestionModel, error) {
	// 从资源标签中提取建议（简化实现）
	var results []map[string]interface{}
	err := g.DB().Model("resources").
		Where("tags LIKE ? AND deleted_at IS NULL", "%"+prefix+"%").
		Fields("tags").
		Limit(100).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	tagCounts := make(map[string]int64)
	for _, result := range results {
		tags := gconv.String(result["tags"])
		if tags != "" {
			tagList := strings.Split(tags, ",")
			for _, tag := range tagList {
				tag = strings.TrimSpace(tag)
				if strings.Contains(strings.ToLower(tag), strings.ToLower(prefix)) {
					tagCounts[tag]++
				}
			}
		}
	}

	var suggestions []*sysout.SearchSuggestionModel
	count := 0
	for tag, tagCount := range tagCounts {
		if count >= limit {
			break
		}
		suggestion := sysout.ConvertToSearchSuggestionModel(tag, "tag", tagCount, prefix)
		suggestions = append(suggestions, suggestion)
		count++
	}

	return suggestions, nil
}

// mapResultToResource 将查询结果映射为资源实体
func (s *sSearch) mapResultToResource(result map[string]interface{}) *entity.Resource {
	return &entity.Resource{
		Id:            gconv.Int64(result["id"]),
		Title:         gconv.String(result["title"]),
		Description:   gconv.String(result["description"]),
		Type:          gconv.String(result["type"]),
		Gallery:       gconv.String(result["gallery"]),
		Price:         gconv.Float64(result["price"]),
		OriginalPrice: gconv.Float64(result["original_price"]),
		Tags:          gconv.String(result["tags"]),
		CreatedAt:     gconv.GTime(result["created_at"]),
		AuthorId:      gconv.Int64(result["author_id"]),
		Status:        gconv.String(result["status"]),
		CategoryId:    gconv.Int64(result["category_id"]),
		FileSize:      gconv.Int64(result["file_size"]),
		Featured:      gconv.Bool(result["featured"]),
		Visibility:    gconv.String(result["visibility"]),
	}
}

// mapResultToUser 将查询结果映射为用户实体
func (s *sSearch) mapResultToUser(result map[string]interface{}) *entity.User {
	var emailVerifiedAt *gtime.Time
	if result["email_verified_at"] != nil {
		emailVerifiedAt = gconv.GTime(result["email_verified_at"])
	}

	return &entity.User{
		Id:              gconv.Int64(result["user_id"]),
		Name:            gconv.String(result["username"]),
		EmailVerifiedAt: emailVerifiedAt,
	}
}

// logSearch 记录搜索日志
func (s *sSearch) logSearch(ctx context.Context, userId int64, in *sysin.SearchInp, resultCount int, searchTime float64) {
	// 构建筛选条件JSON
	filters := entity.BuildSearchFilters(in.Category, in.Type, in.Author, in.Tags, in.DateRange, in.PriceMin, in.PriceMax, in.Rating)
	filtersJson, _ := json.Marshal(filters)

	// 创建搜索日志
	searchLog := &entity.SearchLog{
		UserId:      userId,
		Keyword:     in.Q,
		Filters:     string(filtersJson),
		ResultCount: resultCount,
		SearchTime:  searchTime,
		CreatedAt:   gtime.Now(),
	}

	// 异步保存日志
	_, err := g.DB().Model("search_logs").Data(searchLog).Insert()
	if err != nil {
		g.Log().Warning(ctx, "保存搜索日志失败:", err)
	}

	// 更新关键词统计
	s.updateKeywordStats(ctx, in.Q, resultCount)
}

// saveSearchToHistory 保存搜索到历史
func (s *sSearch) saveSearchToHistory(ctx context.Context, userId int64, keyword string, resultCount int) error {
	// 检查是否已存在相同的搜索记录
	var existingHistory *entity.SearchHistory
	g.DB().Model("search_history").
		Where("user_id = ? AND keyword = ?", userId, keyword).
		Scan(&existingHistory)

	if existingHistory != nil {
		// 更新现有记录
		_, err := g.DB().Model("search_history").
			Where("id = ?", existingHistory.Id).
			Data(g.Map{
				"result_count": resultCount,
				"updated_at":   gtime.Now(),
			}).
			Update()
		return err
	} else {
		// 创建新记录
		history := &entity.SearchHistory{
			UserId:      userId,
			Keyword:     keyword,
			ResultCount: resultCount,
			CreatedAt:   gtime.Now(),
			UpdatedAt:   gtime.Now(),
		}

		_, err := g.DB().Model("search_history").Data(history).Insert()
		if err != nil {
			return err
		}

		// 限制历史记录数量
		go s.limitSearchHistory(ctx, userId)
		return nil
	}
}

// updateKeywordStats 更新关键词统计
func (s *sSearch) updateKeywordStats(ctx context.Context, keyword string, resultCount int) {
	// 查找现有关键词记录
	var existingKeyword *entity.SearchKeyword
	g.DB().Model("search_keywords").
		Where("keyword = ?", keyword).
		Scan(&existingKeyword)

	if existingKeyword != nil {
		// 更新现有记录
		_, err := g.DB().Model("search_keywords").
			Where("id = ?", existingKeyword.Id).
			Data(g.Map{
				"search_count": gdb.Raw("search_count + 1"),
				"result_count": resultCount,
				"updated_at":   gtime.Now(),
			}).
			Update()
		if err != nil {
			g.Log().Warning(ctx, "更新关键词统计失败:", err)
		}
	} else {
		// 创建新记录
		searchKeyword := &entity.SearchKeyword{
			Keyword:     keyword,
			SearchCount: 1,
			ResultCount: resultCount,
			CreatedAt:   gtime.Now(),
			UpdatedAt:   gtime.Now(),
		}

		_, err := g.DB().Model("search_keywords").Data(searchKeyword).Insert()
		if err != nil {
			g.Log().Warning(ctx, "创建关键词统计失败:", err)
		}
	}
}

// limitSearchHistory 限制搜索历史数量
func (s *sSearch) limitSearchHistory(ctx context.Context, userId int64) {
	// 获取历史记录数量
	count, err := g.DB().Model("search_history").Where("user_id = ?", userId).Count()
	if err != nil {
		return
	}

	// 如果超过限制，删除最旧的记录
	if count > entity.MaxSearchHistoryCount {
		excess := count - entity.MaxSearchHistoryCount
		_, err = g.DB().Model("search_history").
			Where("user_id = ?", userId).
			Order("created_at ASC").
			Limit(int(excess)).
			Delete()
		if err != nil {
			g.Log().Warning(ctx, "清理搜索历史失败:", err)
		}
	}
}
