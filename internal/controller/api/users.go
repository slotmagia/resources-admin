package api

import (
	users "client-app/internal/api/v1/users"
	"client-app/internal/service"
	"context"
)

// 用户管理控制器
type cUsers struct{}

func Users() *cUsers {
	return &cUsers{}
}

// GetMe 获取当前用户信息
func (c *cUsers) GetMe(ctx context.Context, req *users.GetMeReq) (res *users.GetMeRes, err error) {
	out, err := service.Users().GetMe(ctx)
	if err != nil {
		return nil, err
	}

	return &users.GetMeRes{
		UserProfileModel: out,
	}, nil
}

// UpdateMe 更新用户信息
func (c *cUsers) UpdateMe(ctx context.Context, req *users.UpdateMeReq) (res *users.UpdateMeRes, err error) {
	out, err := service.Users().UpdateMe(ctx, &req.UpdateUserProfileInp)
	if err != nil {
		return nil, err
	}

	return &users.UpdateMeRes{
		UserProfileModel: out,
	}, nil
}

// UploadAvatar 上传用户头像
func (c *cUsers) UploadAvatar(ctx context.Context, req *users.UploadAvatarReq) (res *users.UploadAvatarRes, err error) {
	avatarUrl, err := service.Users().UploadAvatar(ctx, &req.UploadAvatarInp)
	if err != nil {
		return nil, err
	}

	return &users.UploadAvatarRes{
		Avatar:    avatarUrl,
		UpdatedAt: "2024-01-25T11:15:00Z", // 这里应该返回实际的更新时间
	}, nil
}

// GetUserStats 获取用户统计信息
func (c *cUsers) GetUserStats(ctx context.Context, req *users.GetUserStatsReq) (res *users.GetUserStatsRes, err error) {
	out, err := service.Users().GetUserStats(ctx, &req.UserStatsInp)
	if err != nil {
		return nil, err
	}

	return &users.GetUserStatsRes{
		UserStatsModel: out,
	}, nil
}

// GetUserPurchases 获取用户购买历史
func (c *cUsers) GetUserPurchases(ctx context.Context, req *users.GetUserPurchasesReq) (res *users.GetUserPurchasesRes, err error) {
	out, err := service.Users().GetUserPurchases(ctx, &req.UserPurchasesInp)
	if err != nil {
		return nil, err
	}

	return &users.GetUserPurchasesRes{
		UserPurchaseListModel: out,
	}, nil
}

// GetUserDownloads 获取用户下载历史
func (c *cUsers) GetUserDownloads(ctx context.Context, req *users.GetUserDownloadsReq) (res *users.GetUserDownloadsRes, err error) {
	out, err := service.Users().GetUserDownloads(ctx, &req.UserDownloadsInp)
	if err != nil {
		return nil, err
	}

	return &users.GetUserDownloadsRes{
		UserDownloadListModel: out,
	}, nil
}

// GetUserFavorites 获取用户收藏列表
func (c *cUsers) GetUserFavorites(ctx context.Context, req *users.GetUserFavoritesReq) (res *users.GetUserFavoritesRes, err error) {
	out, err := service.Users().GetUserFavorites(ctx, &req.UserFavoritesInp)
	if err != nil {
		return nil, err
	}

	return &users.GetUserFavoritesRes{
		UserFavoriteListModel: out,
	}, nil
}

// DeleteAccount 删除用户账户
func (c *cUsers) DeleteAccount(ctx context.Context, req *users.DeleteAccountReq) (res *users.DeleteAccountRes, err error) {
	err = service.Users().DeleteAccount(ctx, &req.DeleteAccountInp)
	if err != nil {
		return nil, err
	}

	return &users.DeleteAccountRes{
		Message: "账户删除成功，您的数据将在30天后永久删除",
	}, nil
}

// GetUserPublicInfo 获取用户公开信息
func (c *cUsers) GetUserPublicInfo(ctx context.Context, req *users.GetUserPublicInfoReq) (res *users.GetUserPublicInfoRes, err error) {
	out, err := service.Users().GetUserPublicInfo(ctx, &req.UserPublicInfoInp)
	if err != nil {
		return nil, err
	}

	return &users.GetUserPublicInfoRes{
		UserPublicInfoModel: out,
	}, nil
}

// UpdateEmail 更新邮箱地址
func (c *cUsers) UpdateEmail(ctx context.Context, req *users.UpdateEmailReq) (res *users.UpdateEmailRes, err error) {
	err = service.Users().UpdateEmail(ctx, &req.UpdateEmailInp)
	if err != nil {
		return nil, err
	}

	return &users.UpdateEmailRes{
		Message: "邮箱更新请求已提交，请查收新邮箱的验证邮件",
	}, nil
}
