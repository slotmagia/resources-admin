package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sFavorites struct{}

func init() {
	service.RegisterFavorites(NewFavorites())
}

func NewFavorites() *sFavorites {
	return &sFavorites{}
}

// GetFavorites 获取收藏列表
func (s *sFavorites) GetFavorites(ctx context.Context, in *sysin.FavoritesListInp) ([]*sysout.FavoriteModel, *sysout.PaginationModel, *sysout.FavoritesSummaryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, nil, nil, gerror.New("用户未登录")
	}

	// 构建查询条件
	query := g.DB().Model("favorites f").
		LeftJoin("resources r", "f.resource_id = r.id").
		LeftJoin("favorite_folders ff", "f.folder_id = ff.id").
		Where("f.user_id = ? AND f.deleted_at IS NULL AND r.deleted_at IS NULL", userId)

	// 分类筛选
	if in.Category != "" {
		query = query.LeftJoin("categories c", "r.category_id = c.id").
			Where("c.name = ?", in.Category)
	}

	// 类型筛选
	if in.Type != "" {
		query = query.Where("r.type = ?", in.Type)
	}

	// 收藏夹分组筛选
	if in.FolderId != "" {
		folderId := gconv.Int64(in.FolderId)
		if folderId > 0 {
			query = query.Where("f.folder_id = ?", folderId)
		}
	}

	// 排序
	switch in.SortBy {
	case "oldest":
		query = query.Order("f.created_at ASC")
	case "title":
		query = query.Order("r.title ASC")
	case "price":
		query = query.Order("r.price ASC")
	default: // latest
		query = query.Order("f.created_at DESC")
	}

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询收藏总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.Fields("f.*, r.*, ff.name as folder_name").
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询收藏列表失败: %v", err)
	}

	// 转换为输出模型
	items := make([]*sysout.FavoriteModel, 0, len(results))
	for _, result := range results {
		// 构建收藏模型
		favorite := &entity.Favorite{
			Id:         gconv.Int64(result["id"]),
			UserId:     gconv.Int64(result["user_id"]),
			ResourceId: gconv.Int64(result["resource_id"]),
			FolderId:   gconv.Int64(result["folder_id"]),
			Notes:      gconv.String(result["notes"]),
			CreatedAt:  gconv.GTime(result["created_at"]),
			UpdatedAt:  gconv.GTime(result["updated_at"]),
		}

		// 构建资源模型
		resource := &entity.Resource{
			Id:          gconv.Int64(result["resource_id"]),
			Title:       gconv.String(result["title"]),
			Description: gconv.String(result["description"]),
			FileType:    gconv.String(result["type"]),
			Price:       gconv.Float64(result["price"]),
			Images:      gconv.String(result["thumbnail"]),
			Rating:      gconv.Float64(result["rating"]),
			CreatedAt:   gconv.GTime(result["created_at"]),
		}

		folderName := gconv.String(result["folder_name"])
		if folderName == "" {
			folderName = entity.DefaultFolderName
		}

		model := sysout.ConvertToFavoriteModel(favorite, resource, folderName)
		items = append(items, model)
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

	// 构建汇总信息
	summary, err := s.buildFavoritesSummary(ctx, userId, in.Category, in.Type, in.FolderId)
	if err != nil {
		g.Log().Warning(ctx, "构建收藏汇总失败:", err)
	}

	return items, pagination, summary, nil
}

// AddFavorite 添加收藏
func (s *sFavorites) AddFavorite(ctx context.Context, in *sysin.AddFavoriteInp) (*sysout.FavoriteModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查资源是否存在
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.ResourceId).Scan(&resource)
	if err != nil {
		return nil, gerror.Newf("查询资源失败: %v", err)
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
	}

	// 检查是否已收藏
	count, err := g.DB().Model("favorites").
		Where("user_id = ? AND resource_id = ? AND deleted_at IS NULL", userId, in.ResourceId).
		Count()
	if err != nil {
		return nil, gerror.Newf("检查收藏状态失败: %v", err)
	}
	if count > 0 {
		return nil, gerror.New("资源已收藏")
	}

	// 确定收藏夹分组
	folderId := in.FolderId
	if folderId == nil {
		// 获取默认分组
		defaultFolder, err := s.getOrCreateDefaultFolder(ctx, userId)
		if err != nil {
			return nil, err
		}
		folderId = &defaultFolder.Id
	} else {
		// 验证分组是否存在且属于当前用户
		var folder *entity.FavoriteFolder
		err := g.DB().Model("favorite_folders").
			Where("id = ? AND user_id = ? AND deleted_at IS NULL", *folderId, userId).
			Scan(&folder)
		if err != nil || folder == nil {
			return nil, gerror.New("收藏夹分组不存在")
		}
	}

	// 创建收藏记录
	favorite := &entity.Favorite{
		UserId:     userId,
		ResourceId: in.ResourceId,
		FolderId:   *folderId,
		Notes:      in.Notes,
		CreatedAt:  gtime.Now(),
		UpdatedAt:  gtime.Now(),
	}

	result, err := g.DB().Model("favorites").Data(favorite).Insert()
	if err != nil {
		return nil, gerror.Newf("添加收藏失败: %v", err)
	}

	favoriteId, _ := result.LastInsertId()
	favorite.Id = favoriteId

	// 获取分组名称
	folderName, _ := s.getFolderName(ctx, *folderId)

	return sysout.ConvertToFavoriteModel(favorite, resource, folderName), nil
}

// RemoveFavorite 移除收藏
func (s *sFavorites) RemoveFavorite(ctx context.Context, in *sysin.RemoveFavoriteInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 检查收藏是否存在且属于当前用户
	var favorite *entity.Favorite
	err := g.DB().Model("favorites").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.FavoriteId, userId).
		Scan(&favorite)
	if err != nil {
		return gerror.Newf("查询收藏失败: %v", err)
	}
	if favorite == nil {
		return gerror.New("收藏记录不存在")
	}

	// 软删除收藏记录
	_, err = g.DB().Model("favorites").
		Where("id = ?", in.FavoriteId).
		Data(g.Map{"deleted_at": gtime.Now()}).
		Update()
	if err != nil {
		return gerror.Newf("删除收藏失败: %v", err)
	}

	return nil
}

// BatchFavorites 批量操作收藏
func (s *sFavorites) BatchFavorites(ctx context.Context, in *sysin.BatchFavoritesInp) (int, int, int, []*sysout.BatchResultModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, 0, 0, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, 0, 0, nil, gerror.New("用户未登录")
	}

	var results []*sysout.BatchResultModel
	successful := 0
	failed := 0

	switch in.Action {
	case "add":
		// 批量添加收藏
		for _, resourceId := range in.ResourceIds {
			addInp := &sysin.AddFavoriteInp{
				ResourceId: resourceId,
				FolderId:   in.FolderId,
			}
			_, err := s.AddFavorite(ctx, addInp)

			result := &sysout.BatchResultModel{
				ResourceId: resourceId,
			}

			if err != nil {
				result.Status = "failed"
				result.Message = err.Error()
				failed++
			} else {
				result.Status = "success"
				successful++
			}

			results = append(results, result)
		}

	case "remove":
		// 批量移除收藏
		for _, favoriteId := range in.FavoriteIds {
			removeInp := &sysin.RemoveFavoriteInp{
				FavoriteId: favoriteId,
			}
			err := s.RemoveFavorite(ctx, removeInp)

			result := &sysout.BatchResultModel{
				FavoriteId: favoriteId,
			}

			if err != nil {
				result.Status = "failed"
				result.Message = err.Error()
				failed++
			} else {
				result.Status = "success"
				successful++
			}

			results = append(results, result)
		}

	case "move":
		// 批量移动收藏
		for _, favoriteId := range in.FavoriteIds {
			updateInp := &sysin.UpdateFavoriteInp{
				FavoriteId: favoriteId,
				FolderId:   in.FolderId,
			}
			_, err := s.UpdateFavorite(ctx, updateInp)

			result := &sysout.BatchResultModel{
				FavoriteId: favoriteId,
			}

			if err != nil {
				result.Status = "failed"
				result.Message = err.Error()
				failed++
			} else {
				result.Status = "success"
				successful++
			}

			results = append(results, result)
		}
	}

	processed := successful + failed
	return processed, successful, failed, results, nil
}

// UpdateFavorite 更新收藏信息
func (s *sFavorites) UpdateFavorite(ctx context.Context, in *sysin.UpdateFavoriteInp) (*sysout.FavoriteModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查收藏是否存在且属于当前用户
	var favorite *entity.Favorite
	err := g.DB().Model("favorites").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.FavoriteId, userId).
		Scan(&favorite)
	if err != nil {
		return nil, gerror.Newf("查询收藏失败: %v", err)
	}
	if favorite == nil {
		return nil, gerror.New("收藏记录不存在")
	}

	// 构建更新数据
	updateData := g.Map{
		"updated_at": gtime.Now(),
	}

	if in.FolderId != nil {
		// 验证分组是否存在且属于当前用户
		var folder *entity.FavoriteFolder
		err := g.DB().Model("favorite_folders").
			Where("id = ? AND user_id = ? AND deleted_at IS NULL", *in.FolderId, userId).
			Scan(&folder)
		if err != nil || folder == nil {
			return nil, gerror.New("收藏夹分组不存在")
		}
		updateData["folder_id"] = *in.FolderId
		favorite.FolderId = *in.FolderId
	}

	if in.Notes != "" {
		updateData["notes"] = in.Notes
		favorite.Notes = in.Notes
	}

	// 更新收藏记录
	_, err = g.DB().Model("favorites").Where("id = ?", in.FavoriteId).Data(updateData).Update()
	if err != nil {
		return nil, gerror.Newf("更新收藏失败: %v", err)
	}

	// 获取资源信息
	var resource *entity.Resource
	g.DB().Model("resources").Where("id = ?", favorite.ResourceId).Scan(&resource)

	// 获取分组名称
	folderName, _ := s.getFolderName(ctx, favorite.FolderId)

	return sysout.ConvertToFavoriteModel(favorite, resource, folderName), nil
}

// GetFolders 获取收藏夹分组
func (s *sFavorites) GetFolders(ctx context.Context) ([]*sysout.FavoriteFolderModel, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询用户的收藏夹分组
	var folders []*entity.FavoriteFolder
	err := g.DB().Model("favorite_folders").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Order("is_default DESC, sort_order ASC, created_at ASC").
		Scan(&folders)
	if err != nil {
		return nil, gerror.Newf("查询收藏夹分组失败: %v", err)
	}

	// 如果没有分组，创建默认分组
	if len(folders) == 0 {
		defaultFolder, err := s.createDefaultFolder(ctx, userId)
		if err != nil {
			return nil, err
		}
		folders = []*entity.FavoriteFolder{defaultFolder}
	}

	// 转换为输出模型并统计资源数量
	result := make([]*sysout.FavoriteFolderModel, 0, len(folders))
	for _, folder := range folders {
		model := sysout.ConvertToFavoriteFolderModel(folder)

		// 统计分组内的资源数量
		count, _ := g.DB().Model("favorites").
			Where("folder_id = ? AND deleted_at IS NULL", folder.Id).
			Count()
		model.ResourceCount = int64(count)

		result = append(result, model)
	}

	return result, nil
}

// CreateFolder 创建收藏夹分组
func (s *sFavorites) CreateFolder(ctx context.Context, in *sysin.CreateFolderInp) (*sysout.FavoriteFolderModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查分组数量限制
	count, err := g.DB().Model("favorite_folders").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Count()
	if err != nil {
		return nil, gerror.Newf("查询分组数量失败: %v", err)
	}
	if count >= entity.MaxFoldersPerUser {
		return nil, gerror.Newf("超过最大分组数量限制(%d)", entity.MaxFoldersPerUser)
	}

	// 检查分组名称是否已存在
	existCount, err := g.DB().Model("favorite_folders").
		Where("user_id = ? AND name = ? AND deleted_at IS NULL", userId, in.Name).
		Count()
	if err != nil {
		return nil, gerror.Newf("检查分组名称失败: %v", err)
	}
	if existCount > 0 {
		return nil, gerror.New("分组名称已存在")
	}

	// 创建分组
	folder := &entity.FavoriteFolder{
		UserId:      userId,
		Name:        in.Name,
		Description: in.Description,
		Color:       in.Color,
		IsDefault:   false,
		SortOrder:   int(count) + 1,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}

	result, err := g.DB().Model("favorite_folders").Data(folder).Insert()
	if err != nil {
		return nil, gerror.Newf("创建分组失败: %v", err)
	}

	folderId, _ := result.LastInsertId()
	folder.Id = folderId

	model := sysout.ConvertToFavoriteFolderModel(folder)
	model.ResourceCount = 0

	return model, nil
}

// UpdateFolder 更新收藏夹分组
func (s *sFavorites) UpdateFolder(ctx context.Context, in *sysin.UpdateFolderInp) (*sysout.FavoriteFolderModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查分组是否存在且属于当前用户
	var folder *entity.FavoriteFolder
	err := g.DB().Model("favorite_folders").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.FolderId, userId).
		Scan(&folder)
	if err != nil {
		return nil, gerror.Newf("查询分组失败: %v", err)
	}
	if folder == nil {
		return nil, gerror.New("收藏夹分组不存在")
	}

	// 构建更新数据
	updateData := g.Map{
		"updated_at": gtime.Now(),
	}

	if in.Name != "" {
		// 检查新名称是否已存在
		existCount, err := g.DB().Model("favorite_folders").
			Where("user_id = ? AND name = ? AND id != ? AND deleted_at IS NULL", userId, in.Name, in.FolderId).
			Count()
		if err != nil {
			return nil, gerror.Newf("检查分组名称失败: %v", err)
		}
		if existCount > 0 {
			return nil, gerror.New("分组名称已存在")
		}
		updateData["name"] = in.Name
		folder.Name = in.Name
	}

	if in.Description != "" {
		updateData["description"] = in.Description
		folder.Description = in.Description
	}

	if in.Color != "" {
		updateData["color"] = in.Color
		folder.Color = in.Color
	}

	// 更新分组
	_, err = g.DB().Model("favorite_folders").Where("id = ?", in.FolderId).Data(updateData).Update()
	if err != nil {
		return nil, gerror.Newf("更新分组失败: %v", err)
	}

	// 统计资源数量
	count, _ := g.DB().Model("favorites").
		Where("folder_id = ? AND deleted_at IS NULL", folder.Id).
		Count()

	model := sysout.ConvertToFavoriteFolderModel(folder)
	model.ResourceCount = int64(count)

	return model, nil
}

// DeleteFolder 删除收藏夹分组
func (s *sFavorites) DeleteFolder(ctx context.Context, in *sysin.DeleteFolderInp) (int, *sysout.FavoriteFolderModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, nil, gerror.New("用户未登录")
	}

	// 检查分组是否存在且属于当前用户
	var folder *entity.FavoriteFolder
	err := g.DB().Model("favorite_folders").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.FolderId, userId).
		Scan(&folder)
	if err != nil {
		return 0, nil, gerror.Newf("查询分组失败: %v", err)
	}
	if folder == nil {
		return 0, nil, gerror.New("收藏夹分组不存在")
	}

	// 检查是否为默认分组
	if folder.IsDefaultFolder() {
		return 0, nil, gerror.New("默认分组不能删除")
	}

	// 获取默认分组
	defaultFolder, err := s.getOrCreateDefaultFolder(ctx, userId)
	if err != nil {
		return 0, nil, err
	}

	// 统计需要移动的收藏数量
	moveCount, err := g.DB().Model("favorites").
		Where("folder_id = ? AND deleted_at IS NULL", in.FolderId).
		Count()
	if err != nil {
		return 0, nil, gerror.Newf("统计收藏数量失败: %v", err)
	}

	// 开始事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 将分组内的收藏移动到默认分组
		if moveCount > 0 {
			_, err := tx.Model("favorites").
				Where("folder_id = ? AND deleted_at IS NULL", in.FolderId).
				Data(g.Map{"folder_id": defaultFolder.Id, "updated_at": gtime.Now()}).
				Update()
			if err != nil {
				return gerror.Newf("移动收藏失败: %v", err)
			}
		}

		// 删除分组
		_, err := tx.Model("favorite_folders").
			Where("id = ?", in.FolderId).
			Data(g.Map{"deleted_at": gtime.Now()}).
			Update()
		if err != nil {
			return gerror.Newf("删除分组失败: %v", err)
		}

		return nil
	})

	if err != nil {
		return 0, nil, err
	}

	targetFolderModel := sysout.ConvertToFavoriteFolderModel(defaultFolder)
	return int(moveCount), targetFolderModel, nil
}

// CheckFavorites 检查收藏状态
func (s *sFavorites) CheckFavorites(ctx context.Context, in *sysin.CheckFavoritesInp) ([]*sysout.FavoriteCheckModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 解析资源ID列表
	resourceIdStrs := strings.Split(in.ResourceIds, ",")
	resourceIds := make([]int64, 0, len(resourceIdStrs))
	for _, idStr := range resourceIdStrs {
		if id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64); err == nil && id > 0 {
			resourceIds = append(resourceIds, id)
		}
	}

	if len(resourceIds) == 0 {
		return []*sysout.FavoriteCheckModel{}, nil
	}

	// 查询收藏状态
	var favorites []*entity.Favorite
	err := g.DB().Model("favorites").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		WhereIn("resource_id", resourceIds).
		Scan(&favorites)
	if err != nil {
		return nil, gerror.Newf("查询收藏状态失败: %v", err)
	}

	// 构建收藏状态映射
	favoriteMap := make(map[int64]*entity.Favorite)
	for _, favorite := range favorites {
		favoriteMap[favorite.ResourceId] = favorite
	}

	// 构建结果
	results := make([]*sysout.FavoriteCheckModel, 0, len(resourceIds))
	for _, resourceId := range resourceIds {
		result := &sysout.FavoriteCheckModel{
			ResourceId: resourceId,
			Favorited:  false,
		}

		if favorite, exists := favoriteMap[resourceId]; exists {
			result.Favorited = true
			result.FavoriteId = favorite.Id
			result.FolderId = favorite.FolderId
			result.FavoritedAt = favorite.CreatedAt.Format("2006-01-02T15:04:05Z")
		}

		results = append(results, result)
	}

	return results, nil
}

// GetFavoriteStats 获取收藏统计
func (s *sFavorites) GetFavoriteStats(ctx context.Context) (*sysout.FavoriteStatsOverviewModel, []*sysout.FavoriteCategoryStatsModel, []*sysout.FavoriteTypeStatsModel, []*sysout.FavoriteActivityModel, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, nil, nil, nil, gerror.New("用户未登录")
	}

	// 获取概览统计
	overview, err := s.getFavoriteStatsOverview(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取分类统计
	categoryStats, err := s.getFavoriteCategoryStats(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取类型统计
	typeStats, err := s.getFavoriteTypeStats(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取最近活动
	recentActivity, err := s.getFavoriteRecentActivity(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return overview, categoryStats, typeStats, recentActivity, nil
}

// 辅助方法

// getOrCreateDefaultFolder 获取或创建默认分组
func (s *sFavorites) getOrCreateDefaultFolder(ctx context.Context, userId int64) (*entity.FavoriteFolder, error) {
	// 查找默认分组
	var folder *entity.FavoriteFolder
	err := g.DB().Model("favorite_folders").
		Where("user_id = ? AND is_default = ? AND deleted_at IS NULL", userId, true).
		Scan(&folder)
	if err != nil {
		return nil, gerror.Newf("查询默认分组失败: %v", err)
	}

	if folder != nil {
		return folder, nil
	}

	// 创建默认分组
	return s.createDefaultFolder(ctx, userId)
}

// createDefaultFolder 创建默认分组
func (s *sFavorites) createDefaultFolder(ctx context.Context, userId int64) (*entity.FavoriteFolder, error) {
	folder := &entity.FavoriteFolder{
		UserId:      userId,
		Name:        entity.DefaultFolderName,
		Description: "系统默认收藏夹",
		Color:       entity.DefaultFolderColor,
		IsDefault:   true,
		SortOrder:   0,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}

	result, err := g.DB().Model("favorite_folders").Data(folder).Insert()
	if err != nil {
		return nil, gerror.Newf("创建默认分组失败: %v", err)
	}

	folderId, _ := result.LastInsertId()
	folder.Id = folderId

	return folder, nil
}

// getFolderName 获取分组名称
func (s *sFavorites) getFolderName(ctx context.Context, folderId int64) (string, error) {
	var name string
	err := g.DB().Model("favorite_folders").
		Fields("name").
		Where("id = ? AND deleted_at IS NULL", folderId).
		Scan(&name)
	if err != nil || name == "" {
		return entity.DefaultFolderName, err
	}
	return name, nil
}

// buildFavoritesSummary 构建收藏汇总
func (s *sFavorites) buildFavoritesSummary(ctx context.Context, userId int64, category, resourceType, folderId string) (*sysout.FavoritesSummaryModel, error) {
	// 构建查询条件
	query := g.DB().Model("favorites f").
		LeftJoin("resources r", "f.resource_id = r.id").
		Where("f.user_id = ? AND f.deleted_at IS NULL AND r.deleted_at IS NULL", userId)

	if category != "" {
		query = query.LeftJoin("categories c", "r.category_id = c.id").
			Where("c.name = ?", category)
	}

	if resourceType != "" {
		query = query.Where("r.type = ?", resourceType)
	}

	if folderId != "" && gconv.Int64(folderId) > 0 {
		query = query.Where("f.folder_id = ?", folderId)
	}

	// 统计总数和总价值
	var result map[string]interface{}
	err := query.Fields("COUNT(*) as total_favorites, COALESCE(SUM(r.price), 0) as total_value").
		Scan(&result)
	if err != nil {
		return nil, err
	}

	totalFavorites := gconv.Int64(result["total_favorites"])
	totalValue := gconv.Float64(result["total_value"])

	// 获取分类统计
	categoryStats, _ := s.getFavoriteCategoryStats(ctx, userId)

	return sysout.BuildFavoritesSummary(totalFavorites, totalValue, categoryStats), nil
}

// getFavoriteStatsOverview 获取收藏统计概览
func (s *sFavorites) getFavoriteStatsOverview(ctx context.Context, userId int64) (*sysout.FavoriteStatsOverviewModel, error) {
	// 统计收藏总数和总价值
	var result map[string]interface{}
	err := g.DB().Model("favorites f").
		LeftJoin("resources r", "f.resource_id = r.id").
		Where("f.user_id = ? AND f.deleted_at IS NULL AND r.deleted_at IS NULL", userId).
		Fields("COUNT(*) as total_favorites, COALESCE(SUM(r.price), 0) as total_value, COALESCE(AVG(r.price), 0) as average_price").
		Scan(&result)
	if err != nil {
		return nil, err
	}

	totalFavorites := gconv.Int64(result["total_favorites"])
	totalValue := gconv.Float64(result["total_value"])
	averagePrice := gconv.Float64(result["average_price"])

	// 统计分组数量
	totalFolders, _ := g.DB().Model("favorite_folders").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Count()

	return sysout.BuildFavoriteStatsOverview(totalFavorites, int64(totalFolders), totalValue, averagePrice), nil
}

// getFavoriteCategoryStats 获取收藏分类统计
func (s *sFavorites) getFavoriteCategoryStats(ctx context.Context, userId int64) ([]*sysout.FavoriteCategoryStatsModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("favorites f").
		LeftJoin("resources r", "f.resource_id = r.id").
		LeftJoin("categories c", "r.category_id = c.id").
		Where("f.user_id = ? AND f.deleted_at IS NULL AND r.deleted_at IS NULL", userId).
		Fields("c.name as category, COUNT(*) as count, COALESCE(SUM(r.price), 0) as value").
		Group("c.id, c.name").
		Order("count DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	// 计算总数用于百分比计算
	var totalCount int64
	for _, result := range results {
		totalCount += gconv.Int64(result["count"])
	}

	stats := make([]*sysout.FavoriteCategoryStatsModel, 0, len(results))
	for _, result := range results {
		count := gconv.Int64(result["count"])
		percentage := float64(0)
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}

		stat := &sysout.FavoriteCategoryStatsModel{
			Category:   gconv.String(result["category"]),
			Count:      count,
			Value:      gconv.Float64(result["value"]),
			Percentage: percentage,
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// getFavoriteTypeStats 获取收藏类型统计
func (s *sFavorites) getFavoriteTypeStats(ctx context.Context, userId int64) ([]*sysout.FavoriteTypeStatsModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("favorites f").
		LeftJoin("resources r", "f.resource_id = r.id").
		Where("f.user_id = ? AND f.deleted_at IS NULL AND r.deleted_at IS NULL", userId).
		Fields("r.type, COUNT(*) as count").
		Group("r.type").
		Order("count DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	// 计算总数用于百分比计算
	var totalCount int64
	for _, result := range results {
		totalCount += gconv.Int64(result["count"])
	}

	// 类型名称映射
	typeNames := map[string]string{
		"video":    "视频教程",
		"document": "技术文档",
		"code":     "代码资源",
		"tool":     "开发工具",
	}

	stats := make([]*sysout.FavoriteTypeStatsModel, 0, len(results))
	for _, result := range results {
		resourceType := gconv.String(result["type"])
		count := gconv.Int64(result["count"])
		percentage := float64(0)
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}

		typeName := typeNames[resourceType]
		if typeName == "" {
			typeName = resourceType
		}

		stat := &sysout.FavoriteTypeStatsModel{
			Type:       resourceType,
			Name:       typeName,
			Count:      count,
			Percentage: percentage,
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// getFavoriteRecentActivity 获取最近收藏活动
func (s *sFavorites) getFavoriteRecentActivity(ctx context.Context, userId int64) ([]*sysout.FavoriteActivityModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("favorites").
		Where("user_id = ? AND deleted_at IS NULL AND created_at >= ?", userId, gtime.Now().AddDate(0, 0, -30)).
		Fields("DATE(created_at) as date, COUNT(*) as count").
		Group("DATE(created_at)").
		Order("date DESC").
		Limit(30).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	activities := make([]*sysout.FavoriteActivityModel, 0, len(results))
	for _, result := range results {
		activity := &sysout.FavoriteActivityModel{
			Date:  gconv.String(result["date"]),
			Count: gconv.Int64(result["count"]),
		}
		activities = append(activities, activity)
	}

	return activities, nil
}
