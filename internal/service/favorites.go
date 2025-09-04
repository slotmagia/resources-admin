package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IFavorites interface {
	// 收藏基础功能
	GetFavorites(ctx context.Context, in *sysin.FavoritesListInp) (items []*sysout.FavoriteModel, pagination *sysout.PaginationModel, summary *sysout.FavoritesSummaryModel, err error)
	AddFavorite(ctx context.Context, in *sysin.AddFavoriteInp) (favorite *sysout.FavoriteModel, err error)
	RemoveFavorite(ctx context.Context, in *sysin.RemoveFavoriteInp) (err error)
	UpdateFavorite(ctx context.Context, in *sysin.UpdateFavoriteInp) (favorite *sysout.FavoriteModel, err error)

	// 批量操作
	BatchFavorites(ctx context.Context, in *sysin.BatchFavoritesInp) (processed int, successful int, failed int, results []*sysout.BatchResultModel, err error)

	// 收藏夹分组管理
	GetFolders(ctx context.Context) (folders []*sysout.FavoriteFolderModel, err error)
	CreateFolder(ctx context.Context, in *sysin.CreateFolderInp) (folder *sysout.FavoriteFolderModel, err error)
	UpdateFolder(ctx context.Context, in *sysin.UpdateFolderInp) (folder *sysout.FavoriteFolderModel, err error)
	DeleteFolder(ctx context.Context, in *sysin.DeleteFolderInp) (movedCount int, targetFolder *sysout.FavoriteFolderModel, err error)

	// 收藏状态和统计
	CheckFavorites(ctx context.Context, in *sysin.CheckFavoritesInp) (favorites []*sysout.FavoriteCheckModel, err error)
	GetFavoriteStats(ctx context.Context) (overview *sysout.FavoriteStatsOverviewModel, categoryStats []*sysout.FavoriteCategoryStatsModel, typeStats []*sysout.FavoriteTypeStatsModel, recentActivity []*sysout.FavoriteActivityModel, err error)
}

var serviceFavorites IFavorites

func Favorites() IFavorites {
	return serviceFavorites
}

func RegisterFavorites(i IFavorites) {
	serviceFavorites = i
}
