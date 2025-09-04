package sysin

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 通知列表输入
type NotificationListInp struct {
	Page     int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit    int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Type     string `json:"type" dc:"通知类型筛选"`
	Read     *bool  `json:"read" dc:"是否已读筛选"`
	Priority string `json:"priority" v:"in:,low,medium,high#优先级无效" dc:"优先级筛选"`
}

func (in *NotificationListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}

	in.Type = strings.TrimSpace(in.Type)
	in.Priority = strings.TrimSpace(in.Priority)

	return g.Validator().Data(in).Run(gctx.New())
}

// 批量标记已读输入
type BatchMarkReadInp struct {
	NotificationIds []string `json:"notification_ids" dc:"通知ID列表"`
	Type            string   `json:"type" dc:"按类型标记"`
}

func (in *BatchMarkReadInp) Filter(ctx g.Ctx) error {
	in.Type = strings.TrimSpace(in.Type)

	// 清理通知ID列表
	for i, id := range in.NotificationIds {
		in.NotificationIds[i] = strings.TrimSpace(id)
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 更新通知设置输入
type UpdateNotificationSettingsInp struct {
	Email *NotificationChannelSettingsInp `json:"email" dc:"邮件通知设置"`
	Push  *NotificationChannelSettingsInp `json:"push" dc:"推送通知设置"`
	SMS   *NotificationChannelSettingsInp `json:"sms" dc:"短信通知设置"`
	InApp *NotificationChannelSettingsInp `json:"in_app" dc:"应用内通知设置"`
}

func (in *UpdateNotificationSettingsInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 通知渠道设置输入
type NotificationChannelSettingsInp struct {
	Enabled   *bool           `json:"enabled" dc:"是否启用"`
	Types     map[string]bool `json:"types" dc:"通知类型设置"`
	Frequency string          `json:"frequency" v:"in:,immediate,daily,weekly#频率无效" dc:"通知频率"`
}

// 发送测试通知输入
type SendTestNotificationInp struct {
	Type    string `json:"type" v:"required|in:email,push,sms#通知类型不能为空|通知类型无效" dc:"通知类型"`
	Message string `json:"message" v:"max:200#测试消息长度不能超过200字符" dc:"测试消息"`
}

func (in *SendTestNotificationInp) Filter(ctx g.Ctx) error {
	in.Type = strings.TrimSpace(in.Type)
	in.Message = strings.TrimSpace(in.Message)

	if in.Message == "" {
		in.Message = "这是一条测试通知"
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 订阅推送通知输入
type SubscribePushInp struct {
	Subscription *PushSubscriptionInp `json:"subscription" v:"required#推送订阅信息不能为空" dc:"推送订阅信息"`
}

func (in *SubscribePushInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 推送订阅信息输入
type PushSubscriptionInp struct {
	Endpoint string                `json:"endpoint" v:"required|url#推送端点不能为空|推送端点格式无效" dc:"推送端点"`
	Keys     *PushSubscriptionKeys `json:"keys" v:"required#推送密钥不能为空" dc:"推送密钥"`
}

// 推送订阅密钥
type PushSubscriptionKeys struct {
	P256dh string `json:"p256dh" v:"required#P256DH密钥不能为空" dc:"P256DH密钥"`
	Auth   string `json:"auth" v:"required#Auth密钥不能为空" dc:"Auth密钥"`
}

// 创建通知输入（内部使用）
type CreateNotificationInp struct {
	UserId    int64                  `json:"user_id" v:"required|min:1#用户ID不能为空|用户ID无效" dc:"用户ID"`
	Type      string                 `json:"type" v:"required#通知类型不能为空" dc:"通知类型"`
	Title     string                 `json:"title" v:"required|length:1,100#标题不能为空|标题长度在1-100字符之间" dc:"标题"`
	Message   string                 `json:"message" v:"required|length:1,500#消息内容不能为空|消息内容长度在1-500字符之间" dc:"消息内容"`
	Data      map[string]interface{} `json:"data" dc:"通知数据"`
	Priority  string                 `json:"priority" v:"in:low,medium,high#优先级无效" dc:"优先级"`
	Actions   []*NotificationAction  `json:"actions" dc:"通知操作"`
	ExpiresAt *string                `json:"expires_at" dc:"过期时间"`
}

func (in *CreateNotificationInp) Filter(ctx g.Ctx) error {
	in.Type = strings.TrimSpace(in.Type)
	in.Title = strings.TrimSpace(in.Title)
	in.Message = strings.TrimSpace(in.Message)
	in.Priority = strings.TrimSpace(in.Priority)

	if in.Priority == "" {
		in.Priority = "medium"
	}

	return g.Validator().Data(in).Run(gctx.New())
}

// 通知操作
type NotificationAction struct {
	Type   string `json:"type" v:"required|in:link,button,dismiss#操作类型不能为空|操作类型无效" dc:"操作类型"`
	Label  string `json:"label" v:"required|length:1,50#操作标签不能为空|操作标签长度在1-50字符之间" dc:"操作标签"`
	URL    string `json:"url" dc:"操作URL"`
	Action string `json:"action" dc:"操作动作"`
}

// 验证通知类型
func ValidateNotificationType(notificationType string) bool {
	validTypes := []string{
		"order_completed",
		"order_failed",
		"resource_updated",
		"comment_reply",
		"system_announcement",
		"promotion",
		"security_alert",
		"vip_expiry",
		"download_completed",
		"favorite_resource_discount",
	}

	for _, validType := range validTypes {
		if notificationType == validType {
			return true
		}
	}
	return false
}

// 验证通知优先级
func ValidateNotificationPriority(priority string) bool {
	validPriorities := []string{"low", "medium", "high"}

	for _, validPriority := range validPriorities {
		if priority == validPriority {
			return true
		}
	}
	return false
}

// 获取通知类型的默认优先级
func GetDefaultPriority(notificationType string) string {
	highPriorityTypes := []string{
		"order_completed",
		"order_failed",
		"system_announcement",
		"security_alert",
	}

	lowPriorityTypes := []string{
		"promotion",
		"download_completed",
	}

	for _, highType := range highPriorityTypes {
		if notificationType == highType {
			return "high"
		}
	}

	for _, lowType := range lowPriorityTypes {
		if notificationType == lowType {
			return "low"
		}
	}

	return "medium"
}

// 获取通知类型的显示名称
func GetNotificationTypeName(notificationType string) string {
	typeNames := map[string]string{
		"order_completed":            "订单完成",
		"order_failed":               "订单失败",
		"resource_updated":           "资源更新",
		"comment_reply":              "评论回复",
		"system_announcement":        "系统公告",
		"promotion":                  "促销活动",
		"security_alert":             "安全提醒",
		"vip_expiry":                 "VIP到期提醒",
		"download_completed":         "下载完成",
		"favorite_resource_discount": "收藏资源降价",
	}

	if name, exists := typeNames[notificationType]; exists {
		return name
	}
	return "未知通知"
}
