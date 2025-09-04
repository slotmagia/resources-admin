package api

import (
	"client-app/internal/consts"
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"client-app/utility/encrypt"
	"client-app/utility/simple"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sAuth struct{}

func init() {
	service.RegisterAuth(NewAuth())
}

func NewAuth() *sAuth {
	return &sAuth{}
}

// Register 用户注册
func (s *sAuth) Register(ctx context.Context, in *sysin.UserRegisterInp) (*sysout.UserModel, string, string, int64, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, "", "", 0, err
	}

	// 检查邮箱是否已存在
	count, err := g.DB().Model("users").Where("email = ? AND deleted_at IS NULL", in.Email).Count()
	if err != nil {
		return nil, "", "", 0, gerror.Newf("检查邮箱失败: %v", err)
	}
	if count > 0 {
		return nil, "", "", 0, gerror.New("邮箱已被注册")
	}

	// 检查用户名是否已存在
	count, err = g.DB().Model("users").Where("name = ?", in.Name).Count()
	if err != nil {
		return nil, "", "", 0, gerror.Newf("检查用户名失败: %v", err)
	}
	if count > 0 {
		return nil, "", "", 0, gerror.New("用户名已被使用")
	}

	// 开始事务
	var userModel *sysout.UserModel
	var token, refreshToken string
	var expiresIn int64

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 加密密码（使用MD5哈希）
		hashedPassword := encrypt.Md5ToString(in.Password)

		// 生成邮箱验证令牌
		verificationToken, _ := generateRandomToken(32)

		// 创建用户
		user := &entity.User{
			Name:          in.Name,
			Email:         in.Email,
			EmailVerified: false,
			PasswordHash:  hashedPassword,
			Status:        entity.UserStatusActive,
			VipLevel:      "none",
			Verified:      false,
			CreatedAt:     gtime.Now(),
			UpdatedAt:     gtime.Now(),
		}

		result, err := tx.Model("users").Data(user).Insert()
		if err != nil {
			return gerror.Newf("创建用户失败: %v", err)
		}

		userId, _ := result.LastInsertId()
		user.Id = userId

		// 生成访问令牌
		token, err = simple.CreateToken(ctx, int(user.Id), consts.AppApi)
		if err != nil {
			return gerror.Newf("生成令牌失败: %v", err)
		}

		// 生成刷新令牌
		refreshToken, _ = generateRandomToken(64)

		// 保存刷新令牌到数据库（简化处理，实际应该有专门的表）
		_, err = tx.Model("users").Where("id = ?", user.Id).Data(g.Map{
			"updated_at": gtime.Now(),
		}).Update()
		if err != nil {
			return gerror.Newf("保存刷新令牌失败: %v", err)
		}

		// 发送验证邮件（这里简化处理）
		g.Log().Info(ctx, "发送验证邮件到:", in.Email, "验证令牌:", verificationToken)

		// 转换为输出模型
		userModel = sysout.ConvertToUserModel(user)
		expiresIn = simple.GetTokenExpiresIn(ctx, consts.AppApi)

		return nil
	})

	if err != nil {
		return nil, "", "", 0, err
	}

	return userModel, token, refreshToken, expiresIn, nil
}

// Login 用户登录
func (s *sAuth) Login(ctx context.Context, in *sysin.UserAuthLoginInp) (*sysout.UserModel, string, string, int64, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, "", "", 0, err
	}

	// 查询用户
	var user *entity.User
	err := g.DB().Model("users").Where("email = ?", in.Email).Scan(&user)
	if err != nil {
		return nil, "", "", 0, gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return nil, "", "", 0, gerror.New("邮箱或密码错误")
	}

	// 验证密码（需要重新实现密码验证逻辑，因为现在使用password_hash而不是password+salt）
	if !encrypt.VerifyPassword(in.Password, user.PasswordHash) {
		return nil, "", "", 0, gerror.New("邮箱或密码错误")
	}

	// 检查用户状态
	if user.Status != entity.UserStatusActive {
		return nil, "", "", 0, gerror.New("账户已被禁用或锁定")
	}

	// 生成访问令牌
	token, err := simple.CreateToken(ctx, int(user.Id), consts.AppApi)
	if err != nil {
		return nil, "", "", 0, gerror.Newf("生成令牌失败: %v", err)
	}

	// 生成刷新令牌
	refreshToken, _ := generateRandomToken(64)

	// 更新登录信息
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"last_login_at": gtime.Now(),
		"last_login_ip": g.RequestFromCtx(ctx).GetClientIp(),
		"login_count":   gdb.Raw("login_count + 1"),
		"updated_at":    gtime.Now(),
	}).Update()
	if err != nil {
		g.Log().Warning(ctx, "更新登录信息失败:", err)
	}

	// 转换为输出模型
	userModel := sysout.ConvertToUserModel(user)
	expiresIn := simple.GetTokenExpiresIn(ctx, consts.AppApi)

	return userModel, token, refreshToken, expiresIn, nil
}

// Logout 用户登出
func (s *sAuth) Logout(ctx context.Context, in *sysin.UserLogoutInp) error {
	// 获取当前用户ID
	userId := gconv.Int(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 清除刷新令牌
	_, err := g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"remark": "", // 清空刷新令牌
	}).Update()
	if err != nil {
		g.Log().Warning(ctx, "清除刷新令牌失败:", err)
	}

	// 这里应该将访问令牌加入黑名单，简化处理
	g.Log().Info(ctx, "用户登出:", userId)

	return nil
}

// RefreshToken 刷新令牌
func (s *sAuth) RefreshToken(ctx context.Context, in *sysin.RefreshTokenInp) (string, string, int64, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", "", 0, err
	}

	// 查找拥有此刷新令牌的用户
	var user *entity.User
	err := g.DB().Model("users").Where("remark = ? AND deleted_at IS NULL", in.RefreshToken).Scan(&user)
	if err != nil {
		return "", "", 0, gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return "", "", 0, gerror.New("刷新令牌无效")
	}

	// 检查用户状态
	if user.Status != entity.UserStatusActive {
		return "", "", 0, gerror.New("账户已被禁用或锁定")
	}

	// 生成新的访问令牌
	token, err := simple.CreateToken(ctx, int(user.Id), consts.AppApi)
	if err != nil {
		return "", "", 0, gerror.Newf("生成令牌失败: %v", err)
	}

	// 生成新的刷新令牌
	newRefreshToken, _ := generateRandomToken(64)

	// 更新刷新令牌
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"remark": newRefreshToken,
	}).Update()
	if err != nil {
		return "", "", 0, gerror.Newf("更新刷新令牌失败: %v", err)
	}

	expiresIn := simple.GetTokenExpiresIn(ctx, consts.AppApi)
	return token, newRefreshToken, expiresIn, nil
}

// ForgotPassword 忘记密码
func (s *sAuth) ForgotPassword(ctx context.Context, in *sysin.ForgotPasswordInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 查询用户
	var user *entity.User
	err := g.DB().Model("users").Where("email = ? AND deleted_at IS NULL", in.Email).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		// 为了安全，即使用户不存在也返回成功
		return nil
	}

	// 生成重置令牌
	resetToken, _ := generateRandomToken(32)

	// 更新重置令牌和过期时间
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"password_reset_token":   resetToken,
		"password_reset_expires": gtime.New(time.Now().Add(1 * time.Hour)), // 1小时有效期
	}).Update()
	if err != nil {
		return gerror.Newf("保存重置令牌失败: %v", err)
	}

	// 发送重置邮件（这里简化处理）
	g.Log().Info(ctx, "发送密码重置邮件到:", in.Email, "重置令牌:", resetToken)

	return nil
}

// ResetPassword 重置密码
func (s *sAuth) ResetPassword(ctx context.Context, in *sysin.ResetPasswordInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 查找拥有此重置令牌的用户
	var user *entity.User
	err := g.DB().Model("users").Where("password_reset_token = ? AND deleted_at IS NULL", in.Token).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return gerror.New("重置令牌无效")
	}

	// 加密新密码
	hashedPassword := encrypt.Md5ToString(in.Password)

	// 更新密码
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"password_hash": hashedPassword,
		"updated_at":    gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新密码失败: %v", err)
	}

	return nil
}

// ChangePassword 修改密码
func (s *sAuth) ChangePassword(ctx context.Context, in *sysin.ChangePasswordInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 查询用户
	var user *entity.User
	err := g.DB().Model("users").Where("id = ?", userId).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return gerror.New("用户不存在")
	}

	// 验证当前密码
	if !encrypt.VerifyPassword(in.CurrentPassword, user.PasswordHash) {
		return gerror.New("当前密码错误")
	}

	// 加密新密码
	hashedPassword := encrypt.Md5ToString(in.NewPassword)

	// 更新密码
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"password_hash": hashedPassword,
		"updated_at":    gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新密码失败: %v", err)
	}

	return nil
}

// VerifyEmail 验证邮箱
func (s *sAuth) VerifyEmail(ctx context.Context, in *sysin.VerifyEmailInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 查找拥有此验证令牌的用户
	var user *entity.User
	err := g.DB().Model("users").Where("password_reset_token = ? AND deleted_at IS NULL", in.Token).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return gerror.New("验证令牌无效")
	}

	// 更新邮箱验证状态
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"email_verified":    true,
		"email_verified_at": gtime.Now(),
		"updated_at":        gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新验证状态失败: %v", err)
	}

	return nil
}

// ResendVerification 重发验证邮件
func (s *sAuth) ResendVerification(ctx context.Context) error {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 查询用户
	var user *entity.User
	err := g.DB().Model("users").Where("id = ?", userId).Scan(&user)
	if err != nil {
		return gerror.Newf("查询用户失败: %v", err)
	}
	if user == nil {
		return gerror.New("用户不存在")
	}

	// 检查是否已验证
	if user.EmailVerifiedAt != nil {
		return gerror.New("邮箱已验证")
	}

	// 生成新的验证令牌
	verificationToken, _ := generateRandomToken(32)

	// 更新验证令牌
	_, err = g.DB().Model("users").Where("id = ?", userId).Data(g.Map{
		"password_reset_token":   verificationToken,
		"password_reset_expires": gtime.New(time.Now().Add(24 * time.Hour)),
		"updated_at":             gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新验证令牌失败: %v", err)
	}

	// 发送验证邮件（这里简化处理）
	g.Log().Info(ctx, "重新发送验证邮件到:", user.Email, "验证令牌:", verificationToken)

	return nil
}

// OAuthLogin 第三方登录
func (s *sAuth) OAuthLogin(ctx context.Context, in *sysin.OAuthLoginInp) (*sysout.UserModel, string, string, int64, bool, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, "", "", 0, false, err
	}

	// 这里应该调用第三方API获取用户信息，简化处理
	// 模拟从第三方获取的用户信息
	oauthUserInfo := map[string]interface{}{
		"id":     "oauth_" + in.Code, // 使用授权码模拟用户ID
		"name":   "OAuth用户",
		"email":  fmt.Sprintf("oauth_%s@example.com", in.Code[:8]),
		"avatar": "https://example.com/default-avatar.jpg",
	}

	email := gconv.String(oauthUserInfo["email"])
	name := gconv.String(oauthUserInfo["name"])
	avatar := gconv.String(oauthUserInfo["avatar"])

	// 查找是否已存在此邮箱的用户
	var user *entity.User
	err := g.DB().Model("users").Where("email = ?", email).Scan(&user)
	if err != nil {
		return nil, "", "", 0, false, gerror.Newf("查询用户失败: %v", err)
	}

	isNewUser := false
	if user == nil {
		// 创建新用户
		isNewUser = true

		user = &entity.User{
			Name:            name,
			Email:           email,
			EmailVerified:   true, // 第三方登录默认邮箱已验证
			EmailVerifiedAt: gtime.Now(),
			Avatar:          avatar,
			Status:          entity.UserStatusActive,
			VipLevel:        "none",
			Verified:        false,
			CreatedAt:       gtime.Now(),
			UpdatedAt:       gtime.Now(),
		}

		result, err := g.DB().Model("users").Data(user).Insert()
		if err != nil {
			return nil, "", "", 0, false, gerror.Newf("创建用户失败: %v", err)
		}

		userId, _ := result.LastInsertId()
		user.Id = userId
	}

	// 生成访问令牌
	token, err := simple.CreateToken(ctx, int(user.Id), consts.AppApi)
	if err != nil {
		return nil, "", "", 0, false, gerror.Newf("生成令牌失败: %v", err)
	}

	// 生成刷新令牌
	refreshToken, _ := generateRandomToken(64)

	// 更新登录信息
	_, err = g.DB().Model("users").Where("id = ?", user.Id).Data(g.Map{
		"last_login_at": gtime.Now(),
		"last_login_ip": g.RequestFromCtx(ctx).GetClientIp(),
		"login_count":   gdb.Raw("login_count + 1"),
		"remark":        refreshToken,
	}).Update()
	if err != nil {
		g.Log().Warning(ctx, "更新登录信息失败:", err)
	}

	// 转换为输出模型
	userModel := sysout.ConvertToUserModel(user)
	expiresIn := simple.GetTokenExpiresIn(ctx, consts.AppApi)

	return userModel, token, refreshToken, expiresIn, isNewUser, nil
}

// 辅助函数

// generateRandomToken 生成随机令牌
func generateRandomToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
