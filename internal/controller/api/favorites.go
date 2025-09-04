package api

import (
	favorites "client-app/internal/api/v1/favorites"
	"client-app/internal/service"
	"context"
)

// 收藏夹控制器
type cFavorites struct{}

func Favorites() *cFavorites {
	return &cFavorites{}
}

// GetFavorites 获取收藏列表
func (c *cFavorites) GetFavorites(ctx context.Context, req *favorites.GetFavoritesReq) (res *favorites.GetFavoritesRes, err error) {
	items, pagination, summary, err := service.Favorites().GetFavorites(ctx, &req.FavoritesListInp)
	if err != nil {
		return nil, err
	}

	return &favorites.GetFavoritesRes{
		Items:      items,
		Pagination: pagination,
		Summary:    summary,
	}, nil
}

// AddFavorite 添加收藏
func (c *cFavorites) AddFavorite(ctx context.Context, req *favorites.AddFavoriteReq) (res *favorites.AddFavoriteRes, err error) {
	favorite, err := service.Favorites().AddFavorite(ctx, &req.AddFavoriteInp)
	if err != nil {
		return nil, err
	}

	return &favorites.AddFavoriteRes{
		Favorite: favorite,
	}, nil
}

// RemoveFavorite 移除收藏
func (c *cFavorites) RemoveFavorite(ctx context.Context, req *favorites.RemoveFavoriteReq) (res *favorites.RemoveFavoriteRes, err error) {
	err = service.Favorites().RemoveFavorite(ctx, &req.RemoveFavoriteInp)
	if err != nil {
		return nil, err
	}

	return &favorites.RemoveFavoriteRes{
		Message: "已取消收藏",
	}, nil
}

// BatchFavorites 批量操作收藏
func (c *cFavorites) BatchFavorites(ctx context.Context, req *favorites.BatchFavoritesReq) (res *favorites.BatchFavoritesRes, err error) {
	processed, successful, failed, results, err := service.Favorites().BatchFavorites(ctx, &req.BatchFavoritesInp)
	if err != nil {
		return nil, err
	}

	return &favorites.BatchFavoritesRes{
		Processed:  processed,
		Successful: successful,
		Failed:     failed,
		Results:    results,
	}, nil
}

// UpdateFavorite 更新收藏信息
func (c *cFavorites) UpdateFavorite(ctx context.Context, req *favorites.UpdateFavoriteReq) (res *favorites.UpdateFavoriteRes, err error) {
	favorite, err := service.Favorites().UpdateFavorite(ctx, &req.UpdateFavoriteInp)
	if err != nil {
		return nil, err
	}

	return &favorites.UpdateFavoriteRes{
		Favorite: favorite,
	}, nil
}

// GetFolders 获取收藏夹分组
func (c *cFavorites) GetFolders(ctx context.Context, req *favorites.GetFoldersReq) (res *favorites.GetFoldersRes, err error) {
	folders, err := service.Favorites().GetFolders(ctx)
	if err != nil {
		return nil, err
	}

	return &favorites.GetFoldersRes{
		Folders: folders,
	}, nil
}

// CreateFolder 创建收藏夹分组
func (c *cFavorites) CreateFolder(ctx context.Context, req *favorites.CreateFolderReq) (res *favorites.CreateFolderRes, err error) {
	folder, err := service.Favorites().CreateFolder(ctx, &req.CreateFolderInp)
	if err != nil {
		return nil, err
	}

	return &favorites.CreateFolderRes{
		Folder: folder,
	}, nil
}

// UpdateFolder 更新收藏夹分组
func (c *cFavorites) UpdateFolder(ctx context.Context, req *favorites.UpdateFolderReq) (res *favorites.UpdateFolderRes, err error) {
	folder, err := service.Favorites().UpdateFolder(ctx, &req.UpdateFolderInp)
	if err != nil {
		return nil, err
	}

	return &favorites.UpdateFolderRes{
		Folder: folder,
	}, nil
}

// DeleteFolder 删除收藏夹分组
func (c *cFavorites) DeleteFolder(ctx context.Context, req *favorites.DeleteFolderReq) (res *favorites.DeleteFolderRes, err error) {
	movedCount, targetFolder, err := service.Favorites().DeleteFolder(ctx, &req.DeleteFolderInp)
	if err != nil {
		return nil, err
	}

	return &favorites.DeleteFolderRes{
		MovedCount:   movedCount,
		TargetFolder: targetFolder,
	}, nil
}

// CheckFavorites 检查收藏状态
func (c *cFavorites) CheckFavorites(ctx context.Context, req *favorites.CheckFavoritesReq) (res *favorites.CheckFavoritesRes, err error) {
	favoriteList, err := service.Favorites().CheckFavorites(ctx, &req.CheckFavoritesInp)
	if err != nil {
		return nil, err
	}

	return &favorites.CheckFavoritesRes{
		Favorites: favoriteList,
	}, nil
}

// GetFavoriteStats 获取收藏统计
func (c *cFavorites) GetFavoriteStats(ctx context.Context, req *favorites.GetFavoriteStatsReq) (res *favorites.GetFavoriteStatsRes, err error) {
	overview, categoryStats, typeStats, recentActivity, err := service.Favorites().GetFavoriteStats(ctx)
	if err != nil {
		return nil, err
	}

	return &favorites.GetFavoriteStatsRes{
		Overview:       overview,
		CategoryStats:  categoryStats,
		TypeStats:      typeStats,
		RecentActivity: recentActivity,
	}, nil
}
