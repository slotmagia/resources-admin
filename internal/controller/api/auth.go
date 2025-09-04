package api

import (
	auth "client-app/internal/api/v1/auth"
	"client-app/internal/service"
	"context"
)

// 认证控制器
type cAuth struct{}

func Auth() *cAuth {
	return &cAuth{}
}

// Register 用户注册
func (c *cAuth) Register(ctx context.Context, req *auth.RegisterReq) (res *auth.RegisterRes, err error) {
	user, token, refreshToken, expiresIn, err := service.Auth().Register(ctx, &req.UserRegisterInp)
	if err != nil {
		return nil, err
	}

	return &auth.RegisterRes{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

// Login 用户登录
func (c *cAuth) Login(ctx context.Context, req *auth.LoginReq) (res *auth.LoginRes, err error) {
	user, token, refreshToken, expiresIn, err := service.Auth().Login(ctx, &req.UserAuthLoginInp)
	if err != nil {
		return nil, err
	}

	return &auth.LoginRes{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

// RefreshToken 刷新令牌
func (c *cAuth) RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error) {
	token, refreshToken, expiresIn, err := service.Auth().RefreshToken(ctx, &req.RefreshTokenInp)
	if err != nil {
		return nil, err
	}

	return &auth.RefreshTokenRes{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

// Logout 用户登出
func (c *cAuth) Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error) {
	err = service.Auth().Logout(ctx, &req.UserLogoutInp)
	if err != nil {
		return nil, err
	}

	return &auth.LogoutRes{
		Message: "登出成功",
	}, nil
}

// ForgotPassword 忘记密码
func (c *cAuth) ForgotPassword(ctx context.Context, req *auth.ForgotPasswordReq) (res *auth.ForgotPasswordRes, err error) {
	err = service.Auth().ForgotPassword(ctx, &req.ForgotPasswordInp)
	if err != nil {
		return nil, err
	}

	return &auth.ForgotPasswordRes{
		Message: "密码重置邮件已发送，请查收邮箱",
	}, nil
}

// ResetPassword 重置密码
func (c *cAuth) ResetPassword(ctx context.Context, req *auth.ResetPasswordReq) (res *auth.ResetPasswordRes, err error) {
	err = service.Auth().ResetPassword(ctx, &req.ResetPasswordInp)
	if err != nil {
		return nil, err
	}

	return &auth.ResetPasswordRes{
		Message: "密码重置成功，请使用新密码登录",
	}, nil
}

// ChangePassword 修改密码
func (c *cAuth) ChangePassword(ctx context.Context, req *auth.ChangePasswordReq) (res *auth.ChangePasswordRes, err error) {
	err = service.Auth().ChangePassword(ctx, &req.ChangePasswordInp)
	if err != nil {
		return nil, err
	}

	return &auth.ChangePasswordRes{
		Message: "密码修改成功",
	}, nil
}

// VerifyEmail 验证邮箱
func (c *cAuth) VerifyEmail(ctx context.Context, req *auth.VerifyEmailReq) (res *auth.VerifyEmailRes, err error) {
	err = service.Auth().VerifyEmail(ctx, &req.VerifyEmailInp)
	if err != nil {
		return nil, err
	}

	return &auth.VerifyEmailRes{
		Message: "邮箱验证成功",
	}, nil
}

// ResendVerification 重发验证邮件
func (c *cAuth) ResendVerification(ctx context.Context, req *auth.ResendVerificationReq) (res *auth.ResendVerificationRes, err error) {
	err = service.Auth().ResendVerification(ctx)
	if err != nil {
		return nil, err
	}

	return &auth.ResendVerificationRes{
		Message: "验证邮件已重新发送",
	}, nil
}

// OAuthLogin 第三方登录
func (c *cAuth) OAuthLogin(ctx context.Context, req *auth.OAuthLoginReq) (res *auth.OAuthLoginRes, err error) {
	user, token, refreshToken, expiresIn, isNewUser, err := service.Auth().OAuthLogin(ctx, &req.OAuthLoginInp)
	if err != nil {
		return nil, err
	}

	return &auth.OAuthLoginRes{
		User:         user,
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		IsNewUser:    isNewUser,
	}, nil
}
