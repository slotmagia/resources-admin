package sysout

import (
	"client-app/internal/model/entity"

	"github.com/gogf/gf/v2/os/gtime"
)

// UserModel 用户基础信息模型
type UserModel struct {
	Id              int64       `json:"id"               description:"用户ID"`
	Name            string      `json:"name"             description:"用户名"`
	Email           string      `json:"email"            description:"邮箱地址"`
	EmailVerified   bool        `json:"email_verified"   description:"邮箱是否验证"`
	EmailVerifiedAt *gtime.Time `json:"email_verified_at" description:"邮箱验证时间"`
	Avatar          string      `json:"avatar"           description:"头像URL"`
	Bio             string      `json:"bio"              description:"个人简介"`
	Website         string      `json:"website"          description:"个人网站"`
	Company         string      `json:"company"          description:"公司"`
	Location        string      `json:"location"         description:"所在地"`
	VipLevel        string      `json:"vip_level"        description:"VIP等级"`
	VipExpiry       *gtime.Time `json:"vip_expiry"       description:"VIP过期时间"`
	Verified        bool        `json:"verified"         description:"是否认证"`
	Status          string      `json:"status"           description:"状态"`
	LastLoginAt     *gtime.Time `json:"last_login_at"    description:"最后登录时间"`
	LastLoginIp     string      `json:"last_login_ip"    description:"最后登录IP"`
	LoginCount      int         `json:"login_count"      description:"登录次数"`
	CreatedAt       *gtime.Time `json:"created_at"       description:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updated_at"       description:"更新时间"`
}

// UserListModel 用户列表响应模型
type UserListModel struct {
	List     []*UserModel `json:"list"     description:"用户列表"`
	Total    int          `json:"total"    description:"总数量"`
	Page     int          `json:"page"     description:"当前页码"`
	PageSize int          `json:"pageSize" description:"每页数量"`
}

// UserDetailModel 用户详情响应模型
type UserDetailModel struct {
	UserModel
	// 角色相关字段已移除，前端用户不需要复杂的角色权限系统
}

// 系统级用户统计已移除，专注于前端用户个人统计功能

// LoginTokenModel 登录令牌响应模型
type LoginTokenModel struct {
	AccessToken  string     `json:"accessToken"  description:"访问令牌"`
	RefreshToken string     `json:"refreshToken" description:"刷新令牌"`
	TokenType    string     `json:"tokenType"    description:"令牌类型"`
	ExpiresIn    int64      `json:"expiresIn"    description:"过期时间（秒）"`
	UserInfo     *UserModel `json:"userInfo"     description:"用户信息"`
	Permissions  []string   `json:"permissions"  description:"权限列表"`
	MenuIds      []int64    `json:"menuIds"      description:"菜单ID列表"`
}

// ConvertToUserModel 将用户实体转换为用户模型
func ConvertToUserModel(user *entity.User) *UserModel {
	if user == nil {
		return nil
	}

	return &UserModel{
		Id:              user.Id,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerified:   user.EmailVerified,
		EmailVerifiedAt: user.EmailVerifiedAt,
		Avatar:          user.Avatar,
		Bio:             user.Bio,
		Website:         user.Website,
		Company:         user.Company,
		Location:        user.Location,
		VipLevel:        user.VipLevel,
		VipExpiry:       user.VipExpiry,
		Verified:        user.Verified,
		Status:          user.Status,
		LastLoginAt:     user.LastLoginAt,
		LastLoginIp:     user.LastLoginIp,
		LoginCount:      user.LoginCount,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}
}

// ConvertToUserDetailModel 将用户信息转换为用户详情模型
func ConvertToUserDetailModel(user *entity.User) *UserDetailModel {
	if user == nil {
		return nil
	}

	userModel := ConvertToUserModel(user)

	return &UserDetailModel{
		UserModel: *userModel,
		// 角色相关字段已移除，前端用户不需要复杂的角色权限系统
	}
}

// 系统管理员统计功能已移除，专注于前端用户个人功能

// calculateSecurityLevel 计算用户安全等级
func calculateSecurityLevel(user *entity.User) int {
	level := 1 // 基础等级

	if user.IsEmailVerified() {
		level++
	}
	if user.IsVerified() {
		level++
	}

	return level
}

// ConvertToLoginTokenModel 将登录信息转换为令牌模型
func ConvertToLoginTokenModel(accessToken, refreshToken string, expiresIn int64,
	user *entity.User, permissions []string, menuIds []int64) *LoginTokenModel {

	userModel := ConvertToUserModel(user)

	return &LoginTokenModel{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		UserInfo:     userModel,
		Permissions:  permissions,
		MenuIds:      menuIds,
	}
}
