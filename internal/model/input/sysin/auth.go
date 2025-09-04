package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 用户注册输入
type UserRegisterInp struct {
	Name            string `json:"name" v:"required|length:2,50#用户名不能为空|用户名长度为2-50个字符" dc:"用户名"`
	Email           string `json:"email" v:"required|email#邮箱不能为空|邮箱格式不正确" dc:"邮箱地址"`
	Password        string `json:"password" v:"required|length:6,128#密码不能为空|密码长度为6-128个字符" dc:"密码"`
	ConfirmPassword string `json:"confirm_password" v:"required|same:Password#确认密码不能为空|两次密码输入不一致" dc:"确认密码"`
	AgreeTerms      bool   `json:"agree_terms" v:"required|eq:true#必须同意服务条款" dc:"是否同意服务条款"`
}

func (in *UserRegisterInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 用户认证登录输入
type UserAuthLoginInp struct {
	Email      string `json:"email" v:"required|email#邮箱不能为空|邮箱格式不正确" dc:"邮箱地址"`
	Password   string `json:"password" v:"required#密码不能为空" dc:"密码"`
	RememberMe bool   `json:"remember_me" dc:"是否记住登录状态"`
}

func (in *UserAuthLoginInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 刷新令牌输入
type RefreshTokenInp struct {
	RefreshToken string `json:"refresh_token" v:"required#刷新令牌不能为空" dc:"刷新令牌"`
}

func (in *RefreshTokenInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 忘记密码输入
type ForgotPasswordInp struct {
	Email string `json:"email" v:"required|email#邮箱不能为空|邮箱格式不正确" dc:"注册邮箱"`
}

func (in *ForgotPasswordInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 重置密码输入
type ResetPasswordInp struct {
	Token           string `json:"token" v:"required#重置令牌不能为空" dc:"重置令牌"`
	Password        string `json:"password" v:"required|length:6,128#密码不能为空|密码长度为6-128个字符" dc:"新密码"`
	ConfirmPassword string `json:"confirm_password" v:"required|same:Password#确认密码不能为空|两次密码输入不一致" dc:"确认新密码"`
}

func (in *ResetPasswordInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 修改密码输入
type ChangePasswordInp struct {
	CurrentPassword string `json:"current_password" v:"required#当前密码不能为空" dc:"当前密码"`
	NewPassword     string `json:"new_password" v:"required|length:6,128#新密码不能为空|密码长度为6-128个字符" dc:"新密码"`
	ConfirmPassword string `json:"confirm_password" v:"required|same:NewPassword#确认密码不能为空|两次密码输入不一致" dc:"确认新密码"`
}

func (in *ChangePasswordInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 验证邮箱输入
type VerifyEmailInp struct {
	Token string `json:"token" v:"required#验证令牌不能为空" dc:"验证令牌"`
}

func (in *VerifyEmailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 第三方登录输入
type OAuthLoginInp struct {
	Provider    string `json:"provider" v:"required|in:google,github,wechat#第三方平台不能为空|不支持的第三方平台" dc:"第三方平台标识"`
	Code        string `json:"code" v:"required#授权码不能为空" dc:"授权码"`
	State       string `json:"state" dc:"状态参数"`
	RedirectUri string `json:"redirect_uri" v:"required|url#回调地址不能为空|回调地址格式不正确" dc:"回调地址"`
}

func (in *OAuthLoginInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
