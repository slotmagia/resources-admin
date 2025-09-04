package users

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取当前用户信息请求
type GetMeReq struct {
	g.Meta `path:"/users/me" method:"get" summary:"获取当前用户信息" tags:"用户管理"`
}

type GetMeRes struct {
	*sysout.UserProfileModel
}

// 更新用户信息请求
type UpdateMeReq struct {
	g.Meta `path:"/users/me" method:"put" summary:"更新用户信息" tags:"用户管理"`
	sysin.UpdateUserProfileInp
}

type UpdateMeRes struct {
	*sysout.UserProfileModel
}

// 上传用户头像请求
type UploadAvatarReq struct {
	g.Meta `path:"/users/me/avatar" method:"post" summary:"上传用户头像" tags:"用户管理"`
	sysin.UploadAvatarInp
}

type UploadAvatarRes struct {
	Avatar    string `json:"avatar"`
	UpdatedAt string `json:"updated_at"`
}

// 获取用户统计信息请求
type GetUserStatsReq struct {
	g.Meta `path:"/users/me/stats" method:"get" summary:"获取用户统计信息" tags:"用户管理"`
	sysin.UserStatsInp
}

type GetUserStatsRes struct {
	*sysout.UserStatsModel
}

// 获取用户购买历史请求
type GetUserPurchasesReq struct {
	g.Meta `path:"/users/me/purchases" method:"get" summary:"获取用户购买历史" tags:"用户管理"`
	sysin.UserPurchasesInp
}

type GetUserPurchasesRes struct {
	*sysout.UserPurchaseListModel
}

// 获取用户下载历史请求
type GetUserDownloadsReq struct {
	g.Meta `path:"/users/me/downloads" method:"get" summary:"获取用户下载历史" tags:"用户管理"`
	sysin.UserDownloadsInp
}

type GetUserDownloadsRes struct {
	*sysout.UserDownloadListModel
}

// 获取用户收藏列表请求
type GetUserFavoritesReq struct {
	g.Meta `path:"/users/me/favorites" method:"get" summary:"获取用户收藏列表" tags:"用户管理"`
	sysin.UserFavoritesInp
}

type GetUserFavoritesRes struct {
	*sysout.UserFavoriteListModel
}

// 删除用户账户请求
type DeleteAccountReq struct {
	g.Meta `path:"/users/me" method:"delete" summary:"删除用户账户" tags:"用户管理"`
	sysin.DeleteAccountInp
}

type DeleteAccountRes struct {
	Message string `json:"message"`
}

// 获取用户公开信息请求
type GetUserPublicInfoReq struct {
	g.Meta `path:"/users/{userId}" method:"get" summary:"获取用户公开信息" tags:"用户管理"`
	sysin.UserPublicInfoInp
}

type GetUserPublicInfoRes struct {
	*sysout.UserPublicInfoModel
}

// 更新邮箱地址请求
type UpdateEmailReq struct {
	g.Meta `path:"/users/me/email" method:"put" summary:"更新邮箱地址" tags:"用户管理"`
	sysin.UpdateEmailInp
}

type UpdateEmailRes struct {
	Message string `json:"message"`
}
