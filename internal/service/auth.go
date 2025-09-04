package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IAuth interface {
	// 用户注册和登录
	Register(ctx context.Context, in *sysin.UserRegisterInp) (user *sysout.UserModel, token string, refreshToken string, expiresIn int64, err error)
	Login(ctx context.Context, in *sysin.UserAuthLoginInp) (user *sysout.UserModel, token string, refreshToken string, expiresIn int64, err error)
	Logout(ctx context.Context, in *sysin.UserLogoutInp) (err error)

	// 令牌管理
	RefreshToken(ctx context.Context, in *sysin.RefreshTokenInp) (token string, refreshToken string, expiresIn int64, err error)

	// 密码管理
	ForgotPassword(ctx context.Context, in *sysin.ForgotPasswordInp) (err error)
	ResetPassword(ctx context.Context, in *sysin.ResetPasswordInp) (err error)
	ChangePassword(ctx context.Context, in *sysin.ChangePasswordInp) (err error)

	// 邮箱验证
	VerifyEmail(ctx context.Context, in *sysin.VerifyEmailInp) (err error)
	ResendVerification(ctx context.Context) (err error)

	// 第三方登录
	OAuthLogin(ctx context.Context, in *sysin.OAuthLoginInp) (user *sysout.UserModel, token string, refreshToken string, expiresIn int64, isNewUser bool, err error)
}

var serviceAuth IAuth

func Auth() IAuth {
	return serviceAuth
}

func RegisterAuth(i IAuth) {
	serviceAuth = i
}
