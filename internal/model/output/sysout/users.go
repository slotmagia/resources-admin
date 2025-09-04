package sysout

import (
	"client-app/internal/model/entity"

	"github.com/gogf/gf/v2/os/gtime"
)

// 用户资料模型
type UserProfileModel struct {
	Id          int64                   `json:"id"`
	Username    string                  `json:"username"`
	Nickname    string                  `json:"nickname"`
	Email       string                  `json:"email"`
	Avatar      string                  `json:"avatar"`
	Bio         string                  `json:"bio"`
	Website     string                  `json:"website"`
	Company     string                  `json:"company"`
	Location    string                  `json:"location"`
	VipLevel    string                  `json:"vip_level"`
	VipExpiry   *gtime.Time             `json:"vip_expiry"`
	Verified    bool                    `json:"verified"`
	CreatedAt   *gtime.Time             `json:"created_at"`
	UpdatedAt   *gtime.Time             `json:"updated_at"`
	LastLoginAt *gtime.Time             `json:"last_login_at"`
	Stats       *UserStatsOverviewModel `json:"stats"`
}

// 用户统计概览模型
type UserStatsOverviewModel struct {
	PurchasedResources int     `json:"purchased_resources"`
	DownloadCount      int     `json:"download_count"`
	FavoriteCount      int     `json:"favorite_count"`
	TotalSpent         float64 `json:"total_spent"`
	MemberDays         int     `json:"member_days"`
}

// 用户统计详细模型
type UserStatsModel struct {
	Overview       *UserStatsOverviewModel   `json:"overview"`
	RecentActivity *RecentActivityModel      `json:"recent_activity"`
	CategoryStats  []*UserCategoryStatsModel `json:"category_stats"`
	MonthlyStats   []*MonthlyStatsModel      `json:"monthly_stats"`
}

// 最近活动模型
type RecentActivityModel struct {
	LastPurchase *gtime.Time `json:"last_purchase"`
	LastDownload *gtime.Time `json:"last_download"`
	LastLogin    *gtime.Time `json:"last_login"`
}

// 用户分类统计模型
type UserCategoryStatsModel struct {
	Category string  `json:"category"`
	Count    int     `json:"count"`
	Spent    float64 `json:"spent"`
}

// 月度统计模型
type MonthlyStatsModel struct {
	Month     string  `json:"month"`
	Purchases int     `json:"purchases"`
	Downloads int     `json:"downloads"`
	Spent     float64 `json:"spent"`
}

// 用户购买记录模型
type UserPurchaseModel struct {
	OrderId           string      `json:"order_id"`
	ResourceId        int64       `json:"resource_id"`
	ResourceTitle     string      `json:"resource_title"`
	ResourceThumbnail string      `json:"resource_thumbnail"`
	Price             float64     `json:"price"`
	Status            string      `json:"status"`
	PurchasedAt       *gtime.Time `json:"purchased_at"`
	DownloadUrl       string      `json:"download_url"`
}

// 用户购买列表模型
type UserPurchaseListModel struct {
	Items      []*UserPurchaseModel `json:"items"`
	Pagination *PaginationModel     `json:"pagination"`
}

// 用户下载记录模型
type UserDownloadModel struct {
	Id             int         `json:"id"`
	ResourceId     int         `json:"resource_id"`
	ResourceTitle  string      `json:"resource_title"`
	ResourceType   string      `json:"resource_type"`
	FileSize       int64       `json:"file_size"`
	DownloadedAt   *gtime.Time `json:"downloaded_at"`
	DownloadCount  int         `json:"download_count"`
	LastDownloadAt *gtime.Time `json:"last_download_at"`
}

// 用户下载列表模型
type UserDownloadListModel struct {
	Items      []*UserDownloadModel `json:"items"`
	Pagination *PaginationModel     `json:"pagination"`
}

// 用户收藏模型
type UserFavoriteModel struct {
	Id          int            `json:"id"`
	Resource    *ResourceModel `json:"resource"`
	FavoritedAt *gtime.Time    `json:"favorited_at"`
}

// 用户收藏列表模型
type UserFavoriteListModel struct {
	Items      []*UserFavoriteModel `json:"items"`
	Pagination *PaginationModel     `json:"pagination"`
}

// 用户公开信息模型
type UserPublicInfoModel struct {
	Id          int               `json:"id"`
	Username    string            `json:"username"`
	Nickname    string            `json:"nickname"`
	Avatar      string            `json:"avatar"`
	Bio         string            `json:"bio"`
	Website     string            `json:"website"`
	Company     string            `json:"company"`
	Location    string            `json:"location"`
	Verified    bool              `json:"verified"`
	JoinedAt    *gtime.Time       `json:"joined_at"`
	PublicStats *PublicStatsModel `json:"public_stats"`
}

// 公开统计模型
type PublicStatsModel struct {
	ResourcesShared int     `json:"resources_shared"`
	TotalDownloads  int     `json:"total_downloads"`
	AverageRating   float64 `json:"average_rating"`
}

// 分页模型
type PaginationModel struct {
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasMore    bool `json:"has_more"`
}

// 转换用户实体到用户资料模型
func ConvertToUserProfileModel(user *entity.User) *UserProfileModel {
	if user == nil {
		return nil
	}

	return &UserProfileModel{
		Id:          user.Id,
		Username:    user.Name,
		Nickname:    user.Name, // 使用Name作为Nickname
		Email:       user.Email,
		Avatar:      user.Avatar,
		Bio:         user.Bio,
		Website:     user.Website,
		Company:     user.Company,
		Location:    user.Location,
		VipLevel:    user.VipLevel,
		VipExpiry:   user.VipExpiry,
		Verified:    user.Status == entity.UserStatusActive,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}

// 转换用户实体到公开信息模型
func ConvertToUserPublicInfoModel(user *entity.User) *UserPublicInfoModel {
	if user == nil {
		return nil
	}

	return &UserPublicInfoModel{
		Id:       int(user.Id),
		Username: user.Name,
		Nickname: user.Name, // 使用Name作为Nickname
		Avatar:   user.Avatar,
		Bio:      user.Bio,
		Website:  user.Website,
		Company:  user.Company,
		Location: user.Location,
		Verified: user.Status == entity.UserStatusActive,
		JoinedAt: user.CreatedAt,
	}
}
