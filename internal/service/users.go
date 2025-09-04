package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IUsers interface {
	// 用户信息管理
	GetMe(ctx context.Context) (res *sysout.UserProfileModel, err error)
	UpdateMe(ctx context.Context, in *sysin.UpdateUserProfileInp) (res *sysout.UserProfileModel, err error)
	UploadAvatar(ctx context.Context, in *sysin.UploadAvatarInp) (avatarUrl string, err error)

	// 用户统计信息
	GetUserStats(ctx context.Context, in *sysin.UserStatsInp) (res *sysout.UserStatsModel, err error)

	// 用户历史记录
	GetUserPurchases(ctx context.Context, in *sysin.UserPurchasesInp) (res *sysout.UserPurchaseListModel, err error)
	GetUserDownloads(ctx context.Context, in *sysin.UserDownloadsInp) (res *sysout.UserDownloadListModel, err error)
	GetUserFavorites(ctx context.Context, in *sysin.UserFavoritesInp) (res *sysout.UserFavoriteListModel, err error)

	// 账户管理
	DeleteAccount(ctx context.Context, in *sysin.DeleteAccountInp) (err error)
	UpdateEmail(ctx context.Context, in *sysin.UpdateEmailInp) (err error)

	// 公开信息
	GetUserPublicInfo(ctx context.Context, in *sysin.UserPublicInfoInp) (res *sysout.UserPublicInfoModel, err error)
}

var serviceUsers IUsers

func Users() IUsers {
	return serviceUsers
}

func RegisterUsers(i IUsers) {
	serviceUsers = i
}
