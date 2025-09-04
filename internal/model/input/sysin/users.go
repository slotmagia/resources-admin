package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
)

// 更新用户资料输入
type UpdateUserProfileInp struct {
	Name     string `json:"name" v:"length:1,50#用户名长度为1-50个字符" dc:"用户名"`
	Bio      string `json:"bio" v:"length:0,200#个人简介长度不能超过200个字符" dc:"个人简介"`
	Website  string `json:"website" v:"url#网站地址格式不正确" dc:"个人网站"`
	Company  string `json:"company" v:"length:0,100#公司名称长度不能超过100个字符" dc:"公司"`
	Location string `json:"location" v:"length:0,100#所在地长度不能超过100个字符" dc:"所在地"`
}

func (in *UpdateUserProfileInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 上传头像输入
type UploadAvatarInp struct {
	Avatar *ghttp.UploadFile `json:"avatar" v:"required#头像文件不能为空" dc:"头像文件"`
}

func (in *UploadAvatarInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 用户统计输入（扩展现有的UserStatsInp）
// 注意：UserStatsInp已在user.go中定义，这里不重复定义

// 用户购买历史输入
type UserPurchasesInp struct {
	Page      int    `json:"page" dc:"页码"`
	PageSize  int    `json:"page_size" dc:"每页数量"`
	Status    string `json:"status" v:"in:all,paid,pending,failed#订单状态参数错误" dc:"订单状态"`
	StartDate string `json:"start_date" v:"date#开始日期格式错误" dc:"开始日期"`
	EndDate   string `json:"end_date" v:"date#结束日期格式错误" dc:"结束日期"`
}

func (in *UserPurchasesInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	if in.Status == "" {
		in.Status = "all"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 用户下载历史输入
type UserDownloadsInp struct {
	Page         int    `json:"page" dc:"页码"`
	PageSize     int    `json:"page_size" dc:"每页数量"`
	ResourceType string `json:"resource_type" dc:"资源类型"`
}

func (in *UserDownloadsInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	return nil
}

// 用户收藏列表输入
type UserFavoritesInp struct {
	Page     int    `json:"page" dc:"页码"`
	PageSize int    `json:"page_size" dc:"每页数量"`
	Category string `json:"category" dc:"分类筛选"`
	Type     string `json:"type" dc:"类型筛选"`
}

func (in *UserFavoritesInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	return nil
}

// 删除账户输入
type DeleteAccountInp struct {
	Password string `json:"password" v:"required#密码不能为空" dc:"当前密码"`
	Reason   string `json:"reason" v:"length:0,200#删除原因长度不能超过200个字符" dc:"删除原因"`
}

func (in *DeleteAccountInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 用户公开信息输入
type UserPublicInfoInp struct {
	UserId int `json:"user_id" v:"required|min:1#用户ID不能为空" dc:"用户ID"`
}

func (in *UserPublicInfoInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 更新邮箱输入
type UpdateEmailInp struct {
	NewEmail string `json:"new_email" v:"required|email#新邮箱地址不能为空且格式要正确" dc:"新邮箱地址"`
	Password string `json:"password" v:"required#密码不能为空" dc:"当前密码"`
}

func (in *UpdateEmailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
