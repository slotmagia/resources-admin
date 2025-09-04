package auth

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 用户注册请求
type RegisterReq struct {
	g.Meta `path:"/auth/register" method:"post" summary:"用户注册" tags:"用户认证"`
	sysin.UserRegisterInp
}

type RegisterRes struct {
	User         *sysout.UserModel `json:"user"`
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token"`
	ExpiresIn    int64             `json:"expires_in"`
}

// 用户登录请求
type LoginReq struct {
	g.Meta `path:"/auth/login" method:"post" summary:"用户登录" tags:"用户认证"`
	sysin.UserAuthLoginInp
}

type LoginRes struct {
	User         *sysout.UserModel `json:"user"`
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token"`
	ExpiresIn    int64             `json:"expires_in"`
}

// 刷新令牌请求
type RefreshTokenReq struct {
	g.Meta `path:"/auth/refresh" method:"post" summary:"刷新令牌" tags:"用户认证"`
	sysin.RefreshTokenInp
}

type RefreshTokenRes struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// 用户登出请求
type LogoutReq struct {
	g.Meta `path:"/auth/logout" method:"post" summary:"用户登出" tags:"用户认证"`
	sysin.UserLogoutInp
}

type LogoutRes struct {
	Message string `json:"message"`
}

// 忘记密码请求
type ForgotPasswordReq struct {
	g.Meta `path:"/auth/forgot-password" method:"post" summary:"忘记密码" tags:"用户认证"`
	sysin.ForgotPasswordInp
}

type ForgotPasswordRes struct {
	Message string `json:"message"`
}

// 重置密码请求
type ResetPasswordReq struct {
	g.Meta `path:"/auth/reset-password" method:"post" summary:"重置密码" tags:"用户认证"`
	sysin.ResetPasswordInp
}

type ResetPasswordRes struct {
	Message string `json:"message"`
}

// 修改密码请求
type ChangePasswordReq struct {
	g.Meta `path:"/auth/change-password" method:"put" summary:"修改密码" tags:"用户认证"`
	sysin.ChangePasswordInp
}

type ChangePasswordRes struct {
	Message string `json:"message"`
}

// 验证邮箱请求
type VerifyEmailReq struct {
	g.Meta `path:"/auth/verify-email" method:"post" summary:"验证邮箱" tags:"用户认证"`
	sysin.VerifyEmailInp
}

type VerifyEmailRes struct {
	Message string `json:"message"`
}

// 重发验证邮件请求
type ResendVerificationReq struct {
	g.Meta `path:"/auth/resend-verification" method:"post" summary:"重发验证邮件" tags:"用户认证"`
}

type ResendVerificationRes struct {
	Message string `json:"message"`
}

// 第三方登录请求
type OAuthLoginReq struct {
	g.Meta `path:"/auth/oauth/{provider}" method:"post" summary:"第三方登录" tags:"用户认证"`
	sysin.OAuthLoginInp
}

type OAuthLoginRes struct {
	User         *sysout.UserModel `json:"user"`
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token"`
	ExpiresIn    int64             `json:"expires_in"`
	IsNewUser    bool              `json:"is_new_user"`
}
