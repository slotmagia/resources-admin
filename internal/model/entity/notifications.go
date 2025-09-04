package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Notification 通知实体
type Notification struct {
	Id        int64       `json:"id"         orm:"id,primary"    description:"通知ID"`
	UserId    int64       `json:"user_id"    orm:"user_id"       description:"用户ID"`
	Type      string      `json:"type"       orm:"type"          description:"通知类型"`
	Title     string      `json:"title"      orm:"title"         description:"通知标题"`
	Message   string      `json:"message"    orm:"message"       description:"通知消息"`
	Data      string      `json:"data"       orm:"data"          description:"通知数据JSON"`
	Priority  string      `json:"priority"   orm:"priority"      description:"优先级"`
	Actions   string      `json:"actions"    orm:"actions"       description:"通知操作JSON"`
	Read      int         `json:"read"       orm:"read"          description:"是否已读"`
	ReadAt    *gtime.Time `json:"read_at"    orm:"read_at"       description:"已读时间"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"    description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at"    description:"更新时间"`
	ExpiresAt *gtime.Time `json:"expires_at" orm:"expires_at"    description:"过期时间"`
	DeletedAt *gtime.Time `json:"deleted_at" orm:"deleted_at"    description:"删除时间"`
}

// NotificationSettings 通知设置实体
type NotificationSettings struct {
	Id            int64       `json:"id"             orm:"id,primary"       description:"设置ID"`
	UserId        int64       `json:"user_id"        orm:"user_id"          description:"用户ID"`
	EmailSettings string      `json:"email_settings" orm:"email_settings"   description:"邮件通知设置JSON"`
	PushSettings  string      `json:"push_settings"  orm:"push_settings"    description:"推送通知设置JSON"`
	SMSSettings   string      `json:"sms_settings"   orm:"sms_settings"     description:"短信通知设置JSON"`
	InAppSettings string      `json:"in_app_settings" orm:"in_app_settings" description:"应用内通知设置JSON"`
	CreatedAt     *gtime.Time `json:"created_at"     orm:"created_at"       description:"创建时间"`
	UpdatedAt     *gtime.Time `json:"updated_at"     orm:"updated_at"       description:"更新时间"`
}

// PushSubscription 推送订阅实体
type PushSubscription struct {
	Id         int64       `json:"id"            orm:"id,primary"     description:"订阅ID"`
	UserId     int64       `json:"user_id"       orm:"user_id"        description:"用户ID"`
	Endpoint   string      `json:"endpoint"      orm:"endpoint"       description:"推送端点"`
	P256dhKey  string      `json:"p256dh_key"    orm:"p256dh_key"     description:"P256DH密钥"`
	AuthKey    string      `json:"auth_key"      orm:"auth_key"       description:"Auth密钥"`
	UserAgent  string      `json:"user_agent"    orm:"user_agent"     description:"用户代理"`
	IPAddress  string      `json:"ip_address"    orm:"ip_address"     description:"IP地址"`
	Active     int         `json:"active"        orm:"active"         description:"是否激活"`
	CreatedAt  *gtime.Time `json:"created_at"    orm:"created_at"     description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updated_at"    orm:"updated_at"     description:"更新时间"`
	LastUsedAt *gtime.Time `json:"last_used_at"  orm:"last_used_at"   description:"最后使用时间"`
}

// NotificationLog 通知发送日志实体
type NotificationLog struct {
	Id             int64       `json:"id"              orm:"id,primary"        description:"日志ID"`
	NotificationId int64       `json:"notification_id" orm:"notification_id"   description:"通知ID"`
	UserId         int64       `json:"user_id"         orm:"user_id"           description:"用户ID"`
	Channel        string      `json:"channel"         orm:"channel"           description:"发送渠道"`
	Status         string      `json:"status"          orm:"status"            description:"发送状态"`
	ErrorMessage   string      `json:"error_message"   orm:"error_message"     description:"错误信息"`
	SentAt         *gtime.Time `json:"sent_at"         orm:"sent_at"           description:"发送时间"`
	CreatedAt      *gtime.Time `json:"created_at"      orm:"created_at"        description:"创建时间"`
}

// 通知类型常量
const (
	NotificationTypeOrderCompleted           = "order_completed"
	NotificationTypeOrderFailed              = "order_failed"
	NotificationTypeResourceUpdated          = "resource_updated"
	NotificationTypeCommentReply             = "comment_reply"
	NotificationTypeSystemAnnouncement       = "system_announcement"
	NotificationTypePromotion                = "promotion"
	NotificationTypeSecurityAlert            = "security_alert"
	NotificationTypeVipExpiry                = "vip_expiry"
	NotificationTypeDownloadCompleted        = "download_completed"
	NotificationTypeFavoriteResourceDiscount = "favorite_resource_discount"
)

// 通知优先级常量
const (
	NotificationPriorityLow    = "low"
	NotificationPriorityMedium = "medium"
	NotificationPriorityHigh   = "high"
)

// 通知状态常量
const (
	NotificationStatusUnread = 0 // 未读
	NotificationStatusRead   = 1 // 已读
)

// 发送渠道常量
const (
	NotificationChannelEmail = "email"
	NotificationChannelPush  = "push"
	NotificationChannelSMS   = "sms"
	NotificationChannelInApp = "in_app"
)

// 发送状态常量
const (
	NotificationSendStatusPending = "pending" // 待发送
	NotificationSendStatusSent    = "sent"    // 已发送
	NotificationSendStatusFailed  = "failed"  // 发送失败
)

// 通知频率常量
const (
	NotificationFrequencyImmediate = "immediate" // 立即
	NotificationFrequencyDaily     = "daily"     // 每日
	NotificationFrequencyWeekly    = "weekly"    // 每周
)

// 通知限制常量
const (
	MaxNotificationTitleLength   = 100  // 最大标题长度
	MaxNotificationMessageLength = 500  // 最大消息长度
	MaxNotificationDataSize      = 2048 // 最大数据大小
	MaxNotificationActionsCount  = 5    // 最大操作数量
	NotificationRetentionDays    = 30   // 通知保留天数
	MaxUnreadNotifications       = 1000 // 最大未读通知数量
)

// TableName 返回通知表名
func (n *Notification) TableName() string {
	return "notifications"
}

// TableName 返回通知设置表名
func (ns *NotificationSettings) TableName() string {
	return "notification_settings"
}

// TableName 返回推送订阅表名
func (ps *PushSubscription) TableName() string {
	return "push_subscriptions"
}

// TableName 返回通知日志表名
func (nl *NotificationLog) TableName() string {
	return "notification_logs"
}

// IsRead 判断通知是否已读
func (n *Notification) IsRead() bool {
	return n.Read == NotificationStatusRead
}

// IsExpired 判断通知是否过期
func (n *Notification) IsExpired() bool {
	if n.ExpiresAt == nil {
		return false
	}
	return gtime.Now().After(n.ExpiresAt)
}

// IsDeleted 判断通知是否删除
func (n *Notification) IsDeleted() bool {
	return n.DeletedAt != nil
}

// CanRead 判断是否可以标记为已读
func (n *Notification) CanRead() bool {
	return !n.IsRead() && !n.IsExpired() && !n.IsDeleted()
}

// IsHighPriority 判断是否为高优先级
func (n *Notification) IsHighPriority() bool {
	return n.Priority == NotificationPriorityHigh
}

// IsActive 判断推送订阅是否激活
func (ps *PushSubscription) IsActive() bool {
	return ps.Active == 1
}

// IsExpired 判断推送订阅是否过期（超过30天未使用）
func (ps *PushSubscription) IsExpired() bool {
	if ps.LastUsedAt == nil {
		// 如果从未使用，检查创建时间
		return gtime.Now().Sub(ps.CreatedAt).Hours() > 30*24
	}
	return gtime.Now().Sub(ps.LastUsedAt).Hours() > 30*24
}

// GenerateNotificationId 生成通知ID
func GenerateNotificationId() string {
	return "notif_" + gtime.Now().Format("20060102150405") + "_" + gtime.Now().Format("000")
}

// ValidateNotificationType 验证通知类型
func ValidateNotificationType(notificationType string) bool {
	validTypes := []string{
		NotificationTypeOrderCompleted,
		NotificationTypeOrderFailed,
		NotificationTypeResourceUpdated,
		NotificationTypeCommentReply,
		NotificationTypeSystemAnnouncement,
		NotificationTypePromotion,
		NotificationTypeSecurityAlert,
		NotificationTypeVipExpiry,
		NotificationTypeDownloadCompleted,
		NotificationTypeFavoriteResourceDiscount,
	}

	for _, validType := range validTypes {
		if notificationType == validType {
			return true
		}
	}
	return false
}

// ValidateNotificationPriority 验证通知优先级
func ValidateNotificationPriority(priority string) bool {
	validPriorities := []string{
		NotificationPriorityLow,
		NotificationPriorityMedium,
		NotificationPriorityHigh,
	}

	for _, validPriority := range validPriorities {
		if priority == validPriority {
			return true
		}
	}
	return false
}

// GetNotificationTypeDefaultPriority 获取通知类型的默认优先级
func GetNotificationTypeDefaultPriority(notificationType string) string {
	highPriorityTypes := []string{
		NotificationTypeOrderCompleted,
		NotificationTypeOrderFailed,
		NotificationTypeSystemAnnouncement,
		NotificationTypeSecurityAlert,
	}

	lowPriorityTypes := []string{
		NotificationTypePromotion,
		NotificationTypeDownloadCompleted,
	}

	for _, highType := range highPriorityTypes {
		if notificationType == highType {
			return NotificationPriorityHigh
		}
	}

	for _, lowType := range lowPriorityTypes {
		if notificationType == lowType {
			return NotificationPriorityLow
		}
	}

	return NotificationPriorityMedium
}

// CalculateNotificationExpiry 计算通知过期时间
func CalculateNotificationExpiry(notificationType string) *gtime.Time {
	// 根据通知类型设置不同的过期时间
	var days int

	switch notificationType {
	case NotificationTypeSystemAnnouncement:
		days = 7 // 系统公告保留7天
	case NotificationTypePromotion:
		days = 3 // 促销活动保留3天
	case NotificationTypeSecurityAlert:
		days = 30 // 安全提醒保留30天
	default:
		days = 30 // 默认保留30天
	}

	return gtime.Now().AddDate(0, 0, days)
}

// ShouldSendNotification 判断是否应该发送通知
func ShouldSendNotification(settings *NotificationSettings, channel, notificationType string) bool {
	if settings == nil {
		return false
	}

	// 这里应该解析设置JSON并检查对应渠道和类型是否启用
	// 简化实现，默认返回true
	return true
}

// GetNotificationRetentionDate 获取通知保留截止日期
func GetNotificationRetentionDate() *gtime.Time {
	return gtime.Now().AddDate(0, 0, -NotificationRetentionDays)
}

// BuildNotificationData 构建通知数据
func BuildNotificationData(data map[string]interface{}) string {
	if len(data) == 0 {
		return ""
	}

	// 简化实现，实际应该使用JSON序列化
	return "{}"
}

// BuildNotificationActions 构建通知操作
func BuildNotificationActions(actions []map[string]interface{}) string {
	if len(actions) == 0 {
		return ""
	}

	// 简化实现，实际应该使用JSON序列化
	return "[]"
}

// CleanupExpiredNotifications 清理过期通知
func CleanupExpiredNotifications() error {
	// 这里应该实现清理过期通知的逻辑
	// 删除超过保留期限的通知
	return nil
}

// GetNotificationTypeName 获取通知类型显示名称
func GetNotificationTypeName(notificationType string) string {
	typeNames := map[string]string{
		NotificationTypeOrderCompleted:           "订单完成",
		NotificationTypeOrderFailed:              "订单失败",
		NotificationTypeResourceUpdated:          "资源更新",
		NotificationTypeCommentReply:             "评论回复",
		NotificationTypeSystemAnnouncement:       "系统公告",
		NotificationTypePromotion:                "促销活动",
		NotificationTypeSecurityAlert:            "安全提醒",
		NotificationTypeVipExpiry:                "VIP到期提醒",
		NotificationTypeDownloadCompleted:        "下载完成",
		NotificationTypeFavoriteResourceDiscount: "收藏资源降价",
	}

	if name, exists := typeNames[notificationType]; exists {
		return name
	}
	return "未知通知"
}

// GetPriorityLevel 获取优先级数值
func GetPriorityLevel(priority string) int {
	switch priority {
	case NotificationPriorityHigh:
		return 3
	case NotificationPriorityMedium:
		return 2
	case NotificationPriorityLow:
		return 1
	default:
		return 2
	}
}
