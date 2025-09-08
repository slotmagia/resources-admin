package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sResources struct{}

func init() {
	service.RegisterResources(NewResources())
}

func NewResources() *sResources {
	return &sResources{}
}

// GetResourceList 获取资源列表
func (s *sResources) GetResourceList(ctx context.Context, in *sysin.ResourceListInp) (*sysout.ResourceListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 构建基础查询条件
	baseQuery := g.DB().Model("resources r").
		LeftJoin("resource_stats rs", "r.id = rs.resource_id").
		Where("r.deleted_at IS NULL AND r.status = ?", entity.ResourceStatusPublished)

	// 分类筛选
	if in.CategoryId > 0 {
		baseQuery = baseQuery.Where("r.category_id = ?", in.CategoryId)
	}

	// 关键词搜索
	if in.Keyword != "" {
		baseQuery = baseQuery.Where("r.title LIKE ? OR r.description LIKE ?", "%"+in.Keyword+"%", "%"+in.Keyword+"%")
	}

	// 排序 - 将前端参数映射到数据库字段
	var orderBy string
	switch in.SortBy {
	case "latest":
		orderBy = fmt.Sprintf("r.created_at %s", in.SortOrder)
	case "popular":
		orderBy = fmt.Sprintf("rs.downloads %s", in.SortOrder)
	case "rating":
		orderBy = fmt.Sprintf("rs.rating %s", in.SortOrder)
	case "price":
		orderBy = fmt.Sprintf("r.price %s", in.SortOrder)
	case "created_at":
		orderBy = fmt.Sprintf("r.created_at %s", in.SortOrder)
	case "downloads":
		orderBy = fmt.Sprintf("rs.downloads %s", in.SortOrder)
	default:
		orderBy = fmt.Sprintf("r.created_at %s", in.SortOrder)
	}

	// 查询总数（不需要指定字段）
	total, err := baseQuery.Count()
	if err != nil {
		return nil, gerror.Newf("查询资源总数失败: %v", err)
	}

	// 查询数据（指定字段和排序）
	var resources []*entity.Resource
	err = baseQuery.
		Fields("r.id,r.title,r.description,r.content,r.category_id,r.price,r.thumbnail,r.original_price,r.file_size,r.tags,r.status,r.created_at,r.updated_at,r.deleted_at").
		Order(orderBy).
		Page(in.Page, in.PageSize).
		Scan(&resources)
	if err != nil {
		return nil, gerror.Newf("查询资源列表失败: %v", err)
	}

	// 转换为输出模型
	list := make([]*sysout.ResourceModel, len(resources))
	for i, resource := range resources {
		list[i] = sysout.ConvertToResourceModel(resource)
		// 处理标签和图片
		if resource.Tags != "" {
			list[i].Tags = strings.Split(resource.Tags, ",")
		}
		if resource.Gallery != "" {
			list[i].Images = strings.Split(resource.Gallery, ",")
		}
	}

	return &sysout.ResourceListModel{
		List:  list,
		Total: total,
		Page:  in.Page,
		Size:  in.PageSize,
	}, nil
}

// GetResourceDetail 获取资源详情
func (s *sResources) GetResourceDetail(ctx context.Context, in *sysin.ResourceDetailInp) (*sysout.ResourceDetailModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 查询资源详情
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.Id).Scan(&resource)
	if err != nil {
		return nil, gerror.Newf("查询资源详情失败: %v", err)
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
	}

	// 增加浏览量
	_, err = g.DB().Model("resources").Where("id = ?", in.Id).Increment("views", 1)
	if err != nil {
		g.Log().Warning(ctx, "更新浏览量失败:", err)
	}

	// 转换为输出模型
	model := sysout.ConvertToResourceModel(resource)
	if resource.Tags != "" {
		model.Tags = strings.Split(resource.Tags, ",")
	}
	if resource.Gallery != "" {
		model.Images = strings.Split(resource.Gallery, ",")
	}

	// 构建详情模型
	detail := &sysout.ResourceDetailModel{
		ResourceModel: model,
		Content:       resource.Content,
	}

	// 查询作者信息
	var user *entity.User
	err = g.DB().Model("users").Where("id = ?", resource.AuthorId).Scan(&user)
	if err == nil && user != nil {
		detail.Author = &sysout.UserModel{
			Id:     user.Id,
			Name:   user.Name,
			Avatar: user.Avatar,
		}
	}

	// 查询相关资源
	var relatedResources []*entity.Resource
	err = g.DB().Model("resources r").
		LeftJoin("resource_stats rs", "r.id = rs.resource_id").
		Fields("r.id,r.title,r.description,r.content,r.category_id,r.price,r.thumbnail,r.original_price,r.file_size,r.tags,r.status,r.created_at,r.updated_at,r.deleted_at").
		Where("r.category_id = ? AND r.id != ? AND r.deleted_at IS NULL AND r.status = ?", resource.CategoryId, resource.Id, entity.ResourceStatusPublished).
		Order("rs.downloads DESC").
		Limit(5).
		Scan(&relatedResources)
	if err == nil {
		related := make([]*sysout.ResourceModel, len(relatedResources))
		for i, r := range relatedResources {
			related[i] = sysout.ConvertToResourceModel(r)
		}
		detail.Related = related
	}

	return detail, nil
}

// SearchResources 搜索资源
func (s *sResources) SearchResources(ctx context.Context, in *sysin.ResourceSearchInp) (*sysout.ResourceSearchModel, error) {
	startTime := gtime.Now()

	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 构建基础搜索条件
	baseQuery := g.DB().Model("resources r").
		LeftJoin("users u", "r.author_id = u.id").
		LeftJoin("categories c", "r.category_id = c.id").
		LeftJoin("resource_stats rs", "r.id = rs.resource_id").
		Where("r.status = ?", entity.ResourceStatusPublished)

	// 关键词搜索
	if in.Q != "" {
		baseQuery = baseQuery.Where("(r.title LIKE ? OR r.description LIKE ? OR r.tags LIKE ?)",
			"%"+in.Q+"%", "%"+in.Q+"%", "%"+in.Q+"%")
	}

	// 分类筛选
	if in.Category != "" {
		baseQuery = baseQuery.Where("c.slug = ? OR c.name = ?", in.Category, in.Category)
	}

	// 类型筛选
	if in.Type != "" {
		baseQuery = baseQuery.Where("r.file_type = ?", in.Type)
	}

	// 价格筛选
	if in.PriceMin > 0 {
		baseQuery = baseQuery.Where("r.price >= ?", in.PriceMin)
	}
	if in.PriceMax > 0 {
		baseQuery = baseQuery.Where("r.price <= ?", in.PriceMax)
	}

	// 评分筛选
	if in.Rating > 0 {
		baseQuery = baseQuery.Where("rs.rating >= ?", in.Rating)
	}

	// 排序条件
	var orderBy string
	switch in.SortBy {
	case "latest":
		orderBy = "r.created_at DESC"
	case "popular":
		orderBy = "rs.downloads DESC"
	case "price":
		orderBy = "r.price ASC"
	case "rating":
		orderBy = "rs.rating DESC"
	default: // relevance
		orderBy = "rs.downloads DESC, rs.rating DESC, r.created_at DESC"
	}

	// 查询总数（不需要指定字段）
	total, err := baseQuery.Count()
	if err != nil {
		return nil, gerror.Newf("搜索资源总数失败: %v", err)
	}

	// 查询结果（指定字段和排序）
	var results []map[string]interface{}
	err = baseQuery.
		Fields("r.*, r.author_id, u.name as author_name, u.email_verified as author_verified, c.name as category_name, rs.downloads, rs.views, rs.rating, rs.review_count").
		Order(orderBy).
		Page(in.Page, in.Limit).
		Scan(&results)
	if err != nil {
		return nil, gerror.Newf("搜索资源失败: %v", err)
	}

	// 转换为搜索结果模型
	items := make([]*sysout.SearchResourceModel, len(results))
	for i, result := range results {
		items[i] = s.convertToSearchResourceModel(result, in.Q)
	}

	// 计算分页信息
	totalPages := (total + in.Limit - 1) / in.Limit
	hasMore := in.Page < totalPages

	// 生成搜索建议（简化实现）
	suggestions := s.generateSearchSuggestions(ctx, in.Q)

	// 计算搜索耗时
	searchTime := float64(gtime.Now().Sub(startTime).Nanoseconds()) / 1e9

	return &sysout.ResourceSearchModel{
		Items: items,
		Pagination: &sysout.SearchPaginationModel{
			Page:       in.Page,
			Limit:      in.Limit,
			Total:      total,
			TotalPages: totalPages,
			HasMore:    hasMore,
		},
		Suggestions: suggestions,
		SearchTime:  int64(searchTime * 1000), // 转换为毫秒
	}, nil
}

// convertToSearchResourceModel 转换数据库结果为搜索资源模型
func (s *sResources) convertToSearchResourceModel(result map[string]interface{}, query string) *sysout.SearchResourceModel {
	// 处理标签
	var tags []string
	if tagsStr := gconv.String(result["tags"]); tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
	}

	// 处理缩略图
	thumbnail := ""
	if imagesStr := gconv.String(result["images"]); imagesStr != "" {
		images := strings.Split(imagesStr, ",")
		if len(images) > 0 {
			thumbnail = images[0]
		}
	}

	// 生成高亮标题和描述
	title := gconv.String(result["title"])
	description := gconv.String(result["description"])
	highlightedTitle := s.highlightText(title, query)
	highlightedDescription := s.highlightText(description, query)

	// 计算相关性得分（简化实现）
	relevanceScore := s.calculateRelevanceScore(title, description, gconv.String(result["tags"]), query)

	return &sysout.SearchResourceModel{
		Id:          gconv.Int64(result["id"]),
		Title:       title,
		Description: description,
		Type:        gconv.String(result["file_type"]),
		Category:    gconv.String(result["category_name"]),
		Thumbnail:   thumbnail,
		Price:       gconv.Float64(result["price"]),
		Author: &sysout.SearchAuthorModel{
			Id:       gconv.Int64(result["author_id"]),
			Name:     gconv.String(result["author_name"]),
			Verified: gconv.Bool(result["author_verified"]),
		},
		Stats: &sysout.SearchStatsModel{
			Downloads:   gconv.Int(result["downloads"]),
			Rating:      gconv.Float64(result["rating"]),
			ReviewCount: gconv.Int(result["review_count"]),
		},
		Tags:                   tags,
		RelevanceScore:         relevanceScore,
		HighlightedTitle:       highlightedTitle,
		HighlightedDescription: highlightedDescription,
	}
}

// highlightText 高亮显示搜索关键词
func (s *sResources) highlightText(text, query string) string {
	if query == "" {
		return text
	}

	// 简化实现：用<em>标签包围匹配的关键词
	keywords := strings.Fields(query)
	result := text

	for _, keyword := range keywords {
		if keyword != "" {
			// 不区分大小写的替换
			re := regexp.MustCompile("(?i)" + regexp.QuoteMeta(keyword))
			result = re.ReplaceAllStringFunc(result, func(match string) string {
				return "<em>" + match + "</em>"
			})
		}
	}

	return result
}

// calculateRelevanceScore 计算相关性得分
func (s *sResources) calculateRelevanceScore(title, description, tags, query string) float64 {
	if query == "" {
		return 0.0
	}

	score := 0.0
	keywords := strings.Fields(strings.ToLower(query))

	titleLower := strings.ToLower(title)
	descLower := strings.ToLower(description)
	tagsLower := strings.ToLower(tags)

	for _, keyword := range keywords {
		// 标题匹配权重最高
		if strings.Contains(titleLower, keyword) {
			score += 0.5
		}
		// 标签匹配权重中等
		if strings.Contains(tagsLower, keyword) {
			score += 0.3
		}
		// 描述匹配权重最低
		if strings.Contains(descLower, keyword) {
			score += 0.2
		}
	}

	// 归一化到0-1之间
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// generateSearchSuggestions 生成搜索建议
func (s *sResources) generateSearchSuggestions(ctx context.Context, query string) []string {
	// 简化实现：返回一些固定的建议
	suggestions := []string{
		"React教程",
		"Vue.js开发",
		"Node.js后端",
		"Python爬虫",
		"机器学习",
		"前端框架",
		"数据库设计",
		"微服务架构",
	}

	// 如果有查询词，可以基于查询词生成相关建议
	if query != "" {
		// 这里可以实现更复杂的建议算法
		// 比如基于历史搜索、热门搜索等
	}

	// 返回前3个建议
	if len(suggestions) > 3 {
		suggestions = suggestions[:3]
	}

	return suggestions
}

// GetResourceCategories 获取资源分类
func (s *sResources) GetResourceCategories(ctx context.Context) ([]*sysout.CategoryModel, error) {
	var categories []*entity.Category
	err := g.DB().Model("categories").
		Where("deleted_at IS NULL AND status = ?", entity.ResourceStatusPublished).
		Order("sort ASC, id ASC").
		Scan(&categories)
	if err != nil {
		return nil, gerror.Newf("查询分类失败: %v", err)
	}

	// 转换为输出模型
	list := make([]*sysout.CategoryModel, len(categories))
	for i, category := range categories {
		list[i] = &sysout.CategoryModel{
			Id:        category.Id,
			Name:      category.Name,
			ParentId:  category.ParentId,
			Level:     category.Level,
			CreatedAt: category.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt: category.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return list, nil
}

// GetPopularResources 获取热门资源
func (s *sResources) GetPopularResources(ctx context.Context, in *sysin.PopularResourcesInp) (*sysout.ResourceListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 查询热门资源
	var resources []*entity.Resource
	err := g.DB().Model("resources r").
		LeftJoin("resource_stats rs", "r.id = rs.resource_id").
		Fields("r.id,r.title,r.description,r.content,r.category_id,r.price,r.original_price,r.file_size,r.tags,r.status,r.created_at,r.updated_at,r.deleted_at").
		Where("r.deleted_at IS NULL AND r.status = ?", entity.ResourceStatusPublished).
		Order("rs.downloads DESC, rs.rating DESC").
		Limit(in.Limit).
		Scan(&resources)
	if err != nil {
		return nil, gerror.Newf("查询热门资源失败: %v", err)
	}

	// 转换为输出模型
	list := make([]*sysout.ResourceModel, len(resources))
	for i, resource := range resources {
		list[i] = sysout.ConvertToResourceModel(resource)
		if resource.Tags != "" {
			list[i].Tags = strings.Split(resource.Tags, ",")
		}
		if resource.Gallery != "" {
			list[i].Images = strings.Split(resource.Gallery, ",")
		}
	}

	return &sysout.ResourceListModel{
		List:  list,
		Total: len(list),
		Page:  1,
		Size:  in.Limit,
	}, nil
}

// DownloadResource 下载资源
func (s *sResources) DownloadResource(ctx context.Context, in *sysin.ResourceDownloadInp) (string, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", err
	}

	// 查询资源
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.ResourceId).Scan(&resource)
	if err != nil {
		return "", gerror.Newf("查询资源失败: %v", err)
	}
	if resource == nil {
		return "", gerror.New("资源不存在")
	}

	// 增加下载量
	_, err = g.DB().Model("resources").Where("id = ?", in.ResourceId).Increment("downloads", 1)
	if err != nil {
		g.Log().Warning(ctx, "更新下载量失败:", err)
	}

	// 返回下载链接（这里简化处理，实际应该生成安全的下载链接）
	downloadUrl := fmt.Sprintf("/download/%d/%s", resource.Id, resource.Title)
	return downloadUrl, nil
}

// 评论相关方法已迁移到独立的评论系统
