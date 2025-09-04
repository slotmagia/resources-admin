package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 用户状态常量
const (
	UserStatusActive   = "active"   // 活跃
	UserStatusInactive = "inactive" // 非活跃
	UserStatusBanned   = "banned"   // 封禁
)

// 用户性别常量
const (
	UserGenderUnknown = 0 // 未知
	UserGenderMale    = 1 // 男
	UserGenderFemale  = 2 // 女
)

// 用户角色关联常量
const (
	IsNotPrimaryRole = 0 // 非主要角色
	IsPrimaryRole    = 1 // 主要角色
)

// 角色编码常量
const (
	RoleCodeSuperAdmin  = "super_admin"  // 超级管理员
	RoleCodeSystemAdmin = "system_admin" // 系统管理员
	RoleCodeNormalUser  = "normal_user"  // 普通用户
)

// User 用户实体
type User struct {
	Id              int64       `json:"id"                orm:"id,primary"          description:"用户ID"`
	Name            string      `json:"name"              orm:"name"                description:"用户名"`
	Email           string      `json:"email"             orm:"email"               description:"邮箱地址"`
	EmailVerified   bool        `json:"email_verified"    orm:"email_verified"      description:"邮箱是否验证"`
	EmailVerifiedAt *gtime.Time `json:"email_verified_at" orm:"email_verified_at"   description:"邮箱验证时间"`
	PasswordHash    string      `json:"-"                 orm:"password_hash"       description:"密码哈希"`
	Avatar          string      `json:"avatar"            orm:"avatar"              description:"头像URL"`
	Bio             string      `json:"bio"               orm:"bio"                 description:"个人简介"`
	Website         string      `json:"website"           orm:"website"             description:"个人网站"`
	Company         string      `json:"company"           orm:"company"             description:"公司"`
	Location        string      `json:"location"          orm:"location"            description:"所在地"`
	VipLevel        string      `json:"vip_level"         orm:"vip_level"           description:"VIP等级"`
	VipExpiry       *gtime.Time `json:"vip_expiry"        orm:"vip_expiry"          description:"VIP过期时间"`
	Verified        bool        `json:"verified"          orm:"verified"            description:"是否认证"`
	Status          string      `json:"status"            orm:"status"              description:"状态"`
	LastLoginAt     *gtime.Time `json:"last_login_at"     orm:"last_login_at"       description:"最后登录时间"`
	LastLoginIp     string      `json:"last_login_ip"     orm:"last_login_ip"       description:"最后登录IP"`
	LoginCount      int         `json:"login_count"       orm:"login_count"         description:"登录次数"`
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"          description:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"          description:"更新时间"`
}

// TableName 返回用户表名
func (u *User) TableName() string {
	return "users"
}

// IsActive 判断用户是否活跃
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsEmailVerified 判断邮箱是否已验证
func (u *User) IsEmailVerified() bool {
	return u.EmailVerified
}

// IsVerified 判断用户是否已认证
func (u *User) IsVerified() bool {
	return u.Verified
}

// GetDisplayName 获取显示名称
func (u *User) GetDisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.Email
}
