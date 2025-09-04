package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"client-app/utility/encrypt"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sUsers struct{}

func init() {
	service.RegisterUsers(NewUsers())
}

func NewUsers() *sUsers {
	return &sUsers{}
}

// getCurrentUserId 获取当前用户ID
func (s *sUsers) getCurrentUserId(ctx context.Context) (int64, error) {
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return 0, gerror.New("用户未登录")
	}
	return currentUser.Id, nil
}

// GetMe 获取当前用户信息
func (s *sUsers) GetMe(ctx context.Context) (*sysout.UserProfileModel, error) {
	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 查询用户信息
	var user *entity.User
	err = g.DB().Model("users").Where("id = ? AND deleted_at IS NULL", userId).Scan(&user)
	if err != nil {
		return nil, gerror.Newf("查询用户信息失败: %v", err)
	}
	if user == nil {
		return nil, gerror.New("用户不存在")
	}

	// 转换为输出模型
	profile := sysout.ConvertToUserProfileModel(user)

	// 获取用户统计信息
	stats, err := s.getUserStatsOverview(ctx, userId)
	if err == nil {
		profile.Stats = stats
	}

	return profile, nil
}

// UpdateMe 更新用户信息
func (s *sUsers) UpdateMe(ctx context.Context, in *sysin.UpdateUserProfileInp) (*sysout.UserProfileModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 构建更新数据
	updateData := g.Map{
		"updated_at": gtime.Now(),
	}

	if in.Name != "" {
		updateData["nickname"] = in.Name
	}
	if in.Bio != "" {
		updateData["bio"] = in.Bio
	}
	if in.Website != "" {
		updateData["website"] = in.Website
	}
	if in.Company != "" {
		updateData["company"] = in.Company
	}
	if in.Location != "" {
		updateData["location"] = in.Location
	}

	// 更新用户信息
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(updateData).Update()
	if err != nil {
		return nil, gerror.Newf("更新用户信息失败: %v", err)
	}

	// 返回更新后的用户信息
	return s.GetMe(ctx)
}

// UploadAvatar 上传用户头像
func (s *sUsers) UploadAvatar(ctx context.Context, in *sysin.UploadAvatarInp) (string, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return "", err
	}

	// 验证文件类型
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif"}
	fileExt := strings.ToLower(filepath.Ext(in.Avatar.Filename))
	allowed := false
	for _, ext := range allowedExts {
		if fileExt == ext {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", gerror.New("不支持的文件格式，仅支持 jpg、png、gif 格式")
	}

	// 验证文件大小（5MB）
	if in.Avatar.Size > 5*1024*1024 {
		return "", gerror.New("文件过大，最大支持5MB")
	}

	// 生成文件名
	fileName := fmt.Sprintf("avatar_%d_%d%s", userId, time.Now().Unix(), fileExt)
	uploadDir := "uploads/avatars/"

	// 确保上传目录存在
	if !gfile.Exists(uploadDir) {
		gfile.Mkdir(uploadDir)
	}

	// 保存文件
	filePath := uploadDir + fileName
	_, err = in.Avatar.Save(filePath)
	if err != nil {
		return "", gerror.Newf("保存头像文件失败: %v", err)
	}

	// 生成访问URL
	avatarUrl := "/uploads/avatars/" + fileName

	// 更新用户头像
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"avatar":     avatarUrl,
		"updated_at": gtime.Now(),
	}).Update()
	if err != nil {
		return "", gerror.Newf("更新用户头像失败: %v", err)
	}

	return avatarUrl, nil
}

// GetUserStats 获取用户统计信息
func (s *sUsers) GetUserStats(ctx context.Context, in *sysin.UserStatsInp) (*sysout.UserStatsModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 获取统计概览
	overview, err := s.getUserStatsOverview(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取最近活动
	recentActivity, err := s.getRecentActivity(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取分类统计
	categoryStats, err := s.getCategoryStats(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取月度统计
	monthlyStats, err := s.getMonthlyStats(ctx, userId, "all") // 暂时使用默认值
	if err != nil {
		return nil, err
	}

	return &sysout.UserStatsModel{
		Overview:       overview,
		RecentActivity: recentActivity,
		CategoryStats:  categoryStats,
		MonthlyStats:   monthlyStats,
	}, nil
}

// GetUserPurchases 获取用户购买历史
func (s *sUsers) GetUserPurchases(ctx context.Context, in *sysin.UserPurchasesInp) (*sysout.UserPurchaseListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 构建查询条件
	db := g.DB().Model("orders o").
		LeftJoin("order_items oi", "o.id = oi.order_id").
		LeftJoin("resources r", "oi.resource_id = r.id").
		Where("o.user_id = ? AND o.deleted_at IS NULL", userId)

	// 状态筛选
	if in.Status != "all" {
		db = db.Where("o.status = ?", in.Status)
	}

	// 日期筛选
	if in.StartDate != "" {
		db = db.Where("DATE(o.created_at) >= ?", in.StartDate)
	}
	if in.EndDate != "" {
		db = db.Where("DATE(o.created_at) <= ?", in.EndDate)
	}

	// 分页查询
	total, err := db.Count()
	if err != nil {
		return nil, gerror.Newf("查询购买历史总数失败: %v", err)
	}

	var records []gdb.Record
	records, err = db.Fields("o.order_no, oi.resource_id, r.title as resource_title, r.images as resource_thumbnail, oi.price, o.status, o.created_at as purchased_at").
		Order("o.created_at DESC").
		Page(in.Page, in.PageSize).
		All()
	if err != nil {
		return nil, gerror.Newf("查询购买历史失败: %v", err)
	}

	// 转换为输出模型
	items := make([]*sysout.UserPurchaseModel, len(records))
	for i, record := range records {
		thumbnail := ""
		if record["resource_thumbnail"].String() != "" {
			images := strings.Split(record["resource_thumbnail"].String(), ",")
			if len(images) > 0 {
				thumbnail = images[0]
			}
		}

		items[i] = &sysout.UserPurchaseModel{
			OrderId:           record["order_no"].String(),
			ResourceId:        record["resource_id"].Int64(),
			ResourceTitle:     record["resource_title"].String(),
			ResourceThumbnail: thumbnail,
			Price:             record["price"].Float64(),
			Status:            record["status"].String(),
			PurchasedAt:       record["purchased_at"].GTime(),
			DownloadUrl:       fmt.Sprintf("/api/resources/%d/download", record["resource_id"].Int()),
		}
	}

	// 构建分页信息
	totalPages := (total + in.PageSize - 1) / in.PageSize
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.PageSize,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	return &sysout.UserPurchaseListModel{
		Items:      items,
		Pagination: pagination,
	}, nil
}

// GetUserDownloads 获取用户下载历史
func (s *sUsers) GetUserDownloads(ctx context.Context, in *sysin.UserDownloadsInp) (*sysout.UserDownloadListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 构建查询条件
	db := g.DB().Model("user_downloads ud").
		LeftJoin("resources r", "ud.resource_id = r.id").
		Where("ud.user_id = ? AND ud.deleted_at IS NULL", userId)

	// 资源类型筛选
	if in.ResourceType != "" && in.ResourceType != "all" {
		db = db.Where("r.file_type = ?", in.ResourceType)
	}

	// 分页查询
	total, err := db.Count()
	if err != nil {
		return nil, gerror.Newf("查询下载历史总数失败: %v", err)
	}

	var records []gdb.Record
	records, err = db.Fields("ud.id, ud.resource_id, r.title as resource_title, r.file_type as resource_type, r.file_size, ud.download_count, ud.last_download_at, ud.created_at as downloaded_at").
		Order("ud.last_download_at DESC").
		Page(in.Page, in.PageSize).
		All()
	if err != nil {
		return nil, gerror.Newf("查询下载历史失败: %v", err)
	}

	// 转换为输出模型
	items := make([]*sysout.UserDownloadModel, len(records))
	for i, record := range records {
		fileSize := int64(0)
		if record["file_size"].String() != "" {
			// 这里需要解析文件大小字符串，简化处理
			fileSize = 1024 * 1024 // 默认1MB
		}

		items[i] = &sysout.UserDownloadModel{
			Id:             record["id"].Int(),
			ResourceId:     record["resource_id"].Int(),
			ResourceTitle:  record["resource_title"].String(),
			ResourceType:   record["resource_type"].String(),
			FileSize:       fileSize,
			DownloadedAt:   record["downloaded_at"].GTime(),
			DownloadCount:  record["download_count"].Int(),
			LastDownloadAt: record["last_download_at"].GTime(),
		}
	}

	// 构建分页信息
	totalPages := (total + in.PageSize - 1) / in.PageSize
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.PageSize,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	return &sysout.UserDownloadListModel{
		Items:      items,
		Pagination: pagination,
	}, nil
}

// GetUserFavorites 获取用户收藏列表
func (s *sUsers) GetUserFavorites(ctx context.Context, in *sysin.UserFavoritesInp) (*sysout.UserFavoriteListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return nil, err
	}

	// 构建查询条件
	db := g.DB().Model("user_favorites uf").
		LeftJoin("resources r", "uf.resource_id = r.id").
		Where("uf.user_id = ? AND uf.deleted_at IS NULL AND r.deleted_at IS NULL", userId)

	// 分类筛选
	if in.Category != "" {
		db = db.Where("r.category_id = ?", in.Category)
	}

	// 类型筛选
	if in.Type != "" {
		db = db.Where("r.file_type = ?", in.Type)
	}

	// 分页查询
	total, err := db.Count()
	if err != nil {
		return nil, gerror.Newf("查询收藏列表总数失败: %v", err)
	}

	var records []gdb.Record
	records, err = db.Fields("uf.id, uf.resource_id, r.*, uf.created_at as favorited_at").
		Order("uf.created_at DESC").
		Page(in.Page, in.PageSize).
		All()
	if err != nil {
		return nil, gerror.Newf("查询收藏列表失败: %v", err)
	}

	// 转换为输出模型
	items := make([]*sysout.UserFavoriteModel, len(records))
	for i, record := range records {
		// 构建资源模型
		resource := &sysout.ResourceModel{
			Id:          record["resource_id"].Int64(),
			Title:       record["title"].String(),
			Description: record["description"].String(),
			Price:       record["price"].Float64(),
			Downloads:   record["downloads"].Int(),
			Rating:      record["rating"].Float64(),
			RatingCount: record["rating_count"].Int(),
			FileSize:    record["file_size"].String(),
			FileType:    record["file_type"].String(),
			Status:      record["status"].Int(),
			CreatedAt:   record["created_at"].GTime(),
			UpdatedAt:   record["updated_at"].GTime(),
		}

		// 处理标签和图片
		if record["tags"].String() != "" {
			resource.Tags = strings.Split(record["tags"].String(), ",")
		}
		if record["images"].String() != "" {
			resource.Images = strings.Split(record["images"].String(), ",")
		}

		items[i] = &sysout.UserFavoriteModel{
			Id:          record["id"].Int(),
			Resource:    resource,
			FavoritedAt: record["favorited_at"].GTime(),
		}
	}

	// 构建分页信息
	totalPages := (total + in.PageSize - 1) / in.PageSize
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.PageSize,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	return &sysout.UserFavoriteListModel{
		Items:      items,
		Pagination: pagination,
	}, nil
}

// DeleteAccount 删除用户账户
func (s *sUsers) DeleteAccount(ctx context.Context, in *sysin.DeleteAccountInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return err
	}

	// 查询用户信息
	var user *entity.User
	err = g.DB().Model("users").Where("id = ? AND deleted_at IS NULL", userId).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户信息失败: %v", err)
	}
	if user == nil {
		return gerror.New("用户不存在")
	}

	// 验证密码
	if !encrypt.VerifyPassword(in.Password, user.PasswordHash) {
		return gerror.New("密码错误")
	}

	// 软删除用户
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"deleted_at": gtime.Now(),
		"remark":     in.Reason,
	}).Update()
	if err != nil {
		return gerror.Newf("删除用户账户失败: %v", err)
	}

	return nil
}

// GetUserPublicInfo 获取用户公开信息
func (s *sUsers) GetUserPublicInfo(ctx context.Context, in *sysin.UserPublicInfoInp) (*sysout.UserPublicInfoModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 查询用户信息
	var user *entity.User
	err := g.DB().Model("users").Where("id = ? AND deleted_at IS NULL", in.UserId).Scan(&user)
	if err != nil {
		return nil, gerror.Newf("查询用户信息失败: %v", err)
	}
	if user == nil {
		return nil, gerror.New("用户不存在")
	}

	// 转换为公开信息模型
	publicInfo := sysout.ConvertToUserPublicInfoModel(user)

	// 获取公开统计信息
	publicStats, err := s.getPublicStats(ctx, in.UserId)
	if err == nil {
		publicInfo.PublicStats = publicStats
	}

	return publicInfo, nil
}

// UpdateEmail 更新邮箱地址
func (s *sUsers) UpdateEmail(ctx context.Context, in *sysin.UpdateEmailInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId, err := s.getCurrentUserId(ctx)
	if err != nil {
		return err
	}

	// 查询用户信息
	var user *entity.User
	err = g.DB().Model("users").Where("id = ? AND deleted_at IS NULL", userId).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户信息失败: %v", err)
	}
	if user == nil {
		return gerror.New("用户不存在")
	}

	// 验证密码
	if !encrypt.VerifyPassword(in.Password, user.PasswordHash) {
		return gerror.New("密码错误")
	}

	// 检查新邮箱是否已被使用
	count, err := g.DB().Model("users").Where("email = ? AND id != ? AND deleted_at IS NULL", in.NewEmail, userId).Count()
	if err != nil {
		return gerror.Newf("检查邮箱是否存在失败: %v", err)
	}
	if count > 0 {
		return gerror.New("邮箱已被其他用户使用")
	}

	// 更新邮箱（这里简化处理，实际应该发送验证邮件）
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"email":      in.NewEmail,
		"updated_at": gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新邮箱失败: %v", err)
	}

	return nil
}

// 辅助方法

// getUserStatsOverview 获取用户统计概览
func (s *sUsers) getUserStatsOverview(ctx context.Context, userId int64) (*sysout.UserStatsOverviewModel, error) {
	// 查询购买资源数量
	purchasedCount, _ := g.DB().Model("orders").Where("user_id = ? AND status = 'completed'", userId).Count()

	// 查询下载次数
	downloadCount, _ := g.DB().Model("downloads").Where("user_id = ?", userId).Count()

	// 查询收藏数量
	favoriteCount, _ := g.DB().Model("favorites").Where("user_id = ? AND deleted_at IS NULL", userId).Count()

	// 查询总消费
	totalSpent, _ := g.DB().Model("orders").Where("user_id = ? AND status = 'completed'", userId).Sum("total_amount")

	// 计算会员天数
	var user *entity.User
	g.DB().Model("users").Where("id = ?", userId).Scan(&user)
	memberDays := 0
	if user != nil && user.CreatedAt != nil {
		duration := gtime.Now().Time.Sub(user.CreatedAt.Time)
		memberDays = int(duration.Hours() / 24)
	}

	return &sysout.UserStatsOverviewModel{
		PurchasedResources: purchasedCount,
		DownloadCount:      downloadCount,
		FavoriteCount:      favoriteCount,
		TotalSpent:         gconv.Float64(totalSpent),
		MemberDays:         memberDays,
	}, nil
}

// getRecentActivity 获取最近活动
func (s *sUsers) getRecentActivity(ctx context.Context, userId int64) (*sysout.RecentActivityModel, error) {
	// 查询最后购买时间
	var lastPurchase *gtime.Time
	record, _ := g.DB().Model("orders").Where("user_id = ? AND status = 'completed'", userId).Order("created_at DESC").One()
	if !record.IsEmpty() {
		lastPurchase = record["created_at"].GTime()
	}

	// 查询最后下载时间
	var lastDownload *gtime.Time
	record, _ = g.DB().Model("downloads").Where("user_id = ?", userId).Order("created_at DESC").One()
	if !record.IsEmpty() {
		lastDownload = record["created_at"].GTime()
	}

	// 查询最后登录时间
	var lastLogin *gtime.Time
	record, _ = g.DB().Model("users").Where("id = ?", userId).One()
	if !record.IsEmpty() {
		lastLogin = record["last_login_at"].GTime()
	}

	return &sysout.RecentActivityModel{
		LastPurchase: lastPurchase,
		LastDownload: lastDownload,
		LastLogin:    lastLogin,
	}, nil
}

// getCategoryStats 获取分类统计
func (s *sUsers) getCategoryStats(ctx context.Context, userId int64) ([]*sysout.UserCategoryStatsModel, error) {
	records, err := g.DB().Model("orders o").
		LeftJoin("order_items oi", "o.id = oi.order_id").
		LeftJoin("resources r", "oi.resource_id = r.id").
		LeftJoin("categories c", "r.category_id = c.id").
		Where("o.user_id = ? AND o.status = 'completed'", userId).
		Fields("c.name as category, COUNT(*) as count, SUM(oi.price) as spent").
		Group("c.id, c.name").
		All()
	if err != nil {
		return nil, err
	}

	stats := make([]*sysout.UserCategoryStatsModel, len(records))
	for i, record := range records {
		stats[i] = &sysout.UserCategoryStatsModel{
			Category: record["category"].String(),
			Count:    record["count"].Int(),
			Spent:    record["spent"].Float64(),
		}
	}

	return stats, nil
}

// getMonthlyStats 获取月度统计
func (s *sUsers) getMonthlyStats(ctx context.Context, userId int64, period string) ([]*sysout.MonthlyStatsModel, error) {
	// 根据周期确定查询范围
	var whereClause string
	switch period {
	case "year":
		whereClause = "o.created_at >= DATE_SUB(NOW(), INTERVAL 1 YEAR)"
	case "month":
		whereClause = "o.created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)"
	default:
		whereClause = "o.created_at >= DATE_SUB(NOW(), INTERVAL 6 MONTH)" // 默认6个月
	}

	records, err := g.DB().Model("orders o").
		Where("o.user_id = ? AND o.status = 'completed' AND "+whereClause, userId).
		Fields("DATE_FORMAT(o.created_at, '%Y-%m') as month, COUNT(*) as purchases, SUM(o.total_amount) as spent").
		Group("DATE_FORMAT(o.created_at, '%Y-%m')").
		Order("month DESC").
		All()
	if err != nil {
		return nil, err
	}

	stats := make([]*sysout.MonthlyStatsModel, len(records))
	for i, record := range records {
		// 查询该月的下载次数
		downloads, _ := g.DB().Model("downloads").
			Where("user_id = ? AND DATE_FORMAT(created_at, '%Y-%m') = ?", userId, record["month"].String()).
			Count()

		stats[i] = &sysout.MonthlyStatsModel{
			Month:     record["month"].String(),
			Purchases: record["purchases"].Int(),
			Downloads: downloads,
			Spent:     record["spent"].Float64(),
		}
	}

	return stats, nil
}

// getPublicStats 获取公开统计信息
func (s *sUsers) getPublicStats(ctx context.Context, userId int) (*sysout.PublicStatsModel, error) {
	// 查询用户分享的资源数量
	resourcesShared, _ := g.DB().Model("resources").Where("user_id = ? AND deleted_at IS NULL", userId).Count()

	// 查询总下载次数
	totalDownloads, _ := g.DB().Model("resources").Where("user_id = ? AND deleted_at IS NULL", userId).Sum("downloads")

	// 查询平均评分
	avgRating, _ := g.DB().Model("resources").Where("user_id = ? AND deleted_at IS NULL", userId).Avg("rating")

	return &sysout.PublicStatsModel{
		ResourcesShared: resourcesShared,
		TotalDownloads:  gconv.Int(totalDownloads),
		AverageRating:   gconv.Float64(avgRating),
	}, nil
}
