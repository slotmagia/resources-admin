package favorites

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取收藏列表请求
type GetFavoritesReq struct {
	g.Meta `path:"/favorites" method:"get" summary:"获取收藏列表" tags:"收藏管理"`
	sysin.FavoritesListInp
}

type GetFavoritesRes struct {
	Items      []*sysout.FavoriteModel       `json:"items"`
	Pagination *sysout.PaginationModel       `json:"pagination"`
	Summary    *sysout.FavoritesSummaryModel `json:"summary"`
}

// 添加收藏请求
type AddFavoriteReq struct {
	g.Meta `path:"/favorites" method:"post" summary:"添加收藏" tags:"收藏管理"`
	sysin.AddFavoriteInp
}

type AddFavoriteRes struct {
	Favorite *sysout.FavoriteModel `json:"favorite"`
}

// 移除收藏请求
type RemoveFavoriteReq struct {
	g.Meta `path:"/favorites/{favoriteId}" method:"delete" summary:"移除收藏" tags:"收藏管理"`
	sysin.RemoveFavoriteInp
}

type RemoveFavoriteRes struct {
	Message string `json:"message"`
}

// 批量操作收藏请求
type BatchFavoritesReq struct {
	g.Meta `path:"/favorites/batch" method:"post" summary:"批量操作收藏" tags:"收藏管理"`
	sysin.BatchFavoritesInp
}

type BatchFavoritesRes struct {
	Processed  int                        `json:"processed"`
	Successful int                        `json:"successful"`
	Failed     int                        `json:"failed"`
	Results    []*sysout.BatchResultModel `json:"results"`
}

// 更新收藏信息请求
type UpdateFavoriteReq struct {
	g.Meta `path:"/favorites/{favoriteId}" method:"put" summary:"更新收藏信息" tags:"收藏管理"`
	sysin.UpdateFavoriteInp
}

type UpdateFavoriteRes struct {
	Favorite *sysout.FavoriteModel `json:"favorite"`
}

// 获取收藏夹分组请求
type GetFoldersReq struct {
	g.Meta `path:"/favorites/folders" method:"get" summary:"获取收藏夹分组" tags:"收藏管理"`
}

type GetFoldersRes struct {
	Folders []*sysout.FavoriteFolderModel `json:"folders"`
}

// 创建收藏夹分组请求
type CreateFolderReq struct {
	g.Meta `path:"/favorites/folders" method:"post" summary:"创建收藏夹分组" tags:"收藏管理"`
	sysin.CreateFolderInp
}

type CreateFolderRes struct {
	Folder *sysout.FavoriteFolderModel `json:"folder"`
}

// 更新收藏夹分组请求
type UpdateFolderReq struct {
	g.Meta `path:"/favorites/folders/{folderId}" method:"put" summary:"更新收藏夹分组" tags:"收藏管理"`
	sysin.UpdateFolderInp
}

type UpdateFolderRes struct {
	Folder *sysout.FavoriteFolderModel `json:"folder"`
}

// 删除收藏夹分组请求
type DeleteFolderReq struct {
	g.Meta `path:"/favorites/folders/{folderId}" method:"delete" summary:"删除收藏夹分组" tags:"收藏管理"`
	sysin.DeleteFolderInp
}

type DeleteFolderRes struct {
	MovedCount   int                         `json:"moved_count"`
	TargetFolder *sysout.FavoriteFolderModel `json:"target_folder"`
}

// 检查收藏状态请求
type CheckFavoritesReq struct {
	g.Meta `path:"/favorites/check" method:"get" summary:"检查收藏状态" tags:"收藏管理"`
	sysin.CheckFavoritesInp
}

type CheckFavoritesRes struct {
	Favorites []*sysout.FavoriteCheckModel `json:"favorites"`
}

// 获取收藏统计请求
type GetFavoriteStatsReq struct {
	g.Meta `path:"/favorites/stats" method:"get" summary:"获取收藏统计" tags:"收藏管理"`
}

type GetFavoriteStatsRes struct {
	Overview       *sysout.FavoriteStatsOverviewModel   `json:"overview"`
	CategoryStats  []*sysout.FavoriteCategoryStatsModel `json:"category_stats"`
	TypeStats      []*sysout.FavoriteTypeStatsModel     `json:"type_stats"`
	RecentActivity []*sysout.FavoriteActivityModel      `json:"recent_activity"`
}
