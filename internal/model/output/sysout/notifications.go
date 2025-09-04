package sysout

import (
	"client-app/internal/model/entity"
	"encoding/json"
)

// NotificationModel 通知模型
type NotificationModel struct {
	Id        int64                      `json:"id"`
	Type      string                     `json:"type"`
	Title     string                     `json:"title"`
	Message   string                     `json:"message"`
	Data      interface{}                `json:"data,omitempty"`
	Priority  string                     `json:"priority"`
	Read      bool                       `json:"read"`
	ReadAt    string                     `json:"read_at,omitempty"`
	CreatedAt string                     `json:"created_at"`
	ExpiresAt string                     `json:"expires_at,omitempty"`
	Actions   []*NotificationActionModel `json:"actions,omitempty"`
}

// NotificationActionModel 通知操作模型
type NotificationActionModel struct {
	Type   string `json:"type"`
	Label  string `json:"label"`
	URL    string `json:"url,omitempty"`
	Action string `json:"action,omitempty"`
}

// NotificationSummary 通知摘要模型
type NotificationSummary struct {
	TotalNotifications int `json:"total_notifications"`
	UnreadCount        int `json:"unread_count"`
	HighPriorityCount  int `json:"high_priority_count"`
}

// NotificationSettingsModel 通知设置模型
type NotificationSettingsModel struct {
	Email *NotificationChannelModel `json:"email"`
	Push  *NotificationChannelModel `json:"push"`
	SMS   *NotificationChannelModel `json:"sms"`
	InApp *NotificationChannelModel `json:"in_app"`
}

// NotificationChannelModel 通知渠道模型
type NotificationChannelModel struct {
	Enabled   bool            `json:"enabled"`
	Types     map[string]bool `json:"types"`
	Frequency string          `json:"frequency,omitempty"`
}

// NotificationListModel 通知列表模型
type NotificationListModel struct {
	Notifications []*NotificationModel `json:"notifications"`
	Pagination    *PaginationModel     `json:"pagination"`
	Summary       *NotificationSummary `json:"summary"`
}

// UnreadCountModel 未读数量模型
type UnreadCountModel struct {
	UnreadCount int            `json:"unread_count"`
	ByType      map[string]int `json:"by_type"`
	ByPriority  map[string]int `json:"by_priority"`
}

// ConvertToNotificationModel 转换为通知模型
func ConvertToNotificationModel(notification *entity.Notification) *NotificationModel {
	if notification == nil {
		return nil
	}

	model := &NotificationModel{
		Id:        notification.Id,
		Type:      notification.Type,
		Title:     notification.Title,
		Message:   notification.Message,
		Priority:  notification.Priority,
		Read:      notification.IsRead(),
		CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	// 处理数据字段
	if notification.Data != "" {
		var data interface{}
		if err := json.Unmarshal([]byte(notification.Data), &data); err == nil {
			model.Data = data
		}
	}

	// 处理已读时间
	if notification.ReadAt != nil {
		model.ReadAt = notification.ReadAt.Format("2006-01-02T15:04:05Z")
	}

	// 处理过期时间
	if notification.ExpiresAt != nil {
		model.ExpiresAt = notification.ExpiresAt.Format("2006-01-02T15:04:05Z")
	}

	// 处理操作列表
	if notification.Actions != "" {
		var actions []*NotificationActionModel
		if err := json.Unmarshal([]byte(notification.Actions), &actions); err == nil {
			model.Actions = actions
		}
	}

	return model
}

// ConvertToNotificationSettingsModel 转换为通知设置模型
func ConvertToNotificationSettingsModel(settings *entity.NotificationSettings) *NotificationSettingsModel {
	if settings == nil {
		return nil
	}

	model := &NotificationSettingsModel{}

	// 处理邮件设置
	if settings.EmailSettings != "" {
		var emailSettings *NotificationChannelModel
		if err := json.Unmarshal([]byte(settings.EmailSettings), &emailSettings); err == nil {
			model.Email = emailSettings
		}
	}

	// 处理推送设置
	if settings.PushSettings != "" {
		var pushSettings *NotificationChannelModel
		if err := json.Unmarshal([]byte(settings.PushSettings), &pushSettings); err == nil {
			model.Push = pushSettings
		}
	}

	// 处理短信设置
	if settings.SMSSettings != "" {
		var smsSettings *NotificationChannelModel
		if err := json.Unmarshal([]byte(settings.SMSSettings), &smsSettings); err == nil {
			model.SMS = smsSettings
		}
	}

	// 处理应用内设置
	if settings.InAppSettings != "" {
		var inAppSettings *NotificationChannelModel
		if err := json.Unmarshal([]byte(settings.InAppSettings), &inAppSettings); err == nil {
			model.InApp = inAppSettings
		}
	}

	return model
}

// BuildNotificationSummary 构建通知摘要
func BuildNotificationSummary(totalNotifications, unreadCount, highPriorityCount int) *NotificationSummary {
	return &NotificationSummary{
		TotalNotifications: totalNotifications,
		UnreadCount:        unreadCount,
		HighPriorityCount:  highPriorityCount,
	}
}

// BuildUnreadCountModel 构建未读数量模型
func BuildUnreadCountModel(unreadCount int, byType, byPriority map[string]int) *UnreadCountModel {
	return &UnreadCountModel{
		UnreadCount: unreadCount,
		ByType:      byType,
		ByPriority:  byPriority,
	}
}

// BuildDefaultNotificationSettings 构建默认通知设置
func BuildDefaultNotificationSettings() *NotificationSettingsModel {
	// 默认通知类型设置
	defaultTypes := map[string]bool{
		"order_completed":            true,
		"order_failed":               true,
		"resource_updated":           true,
		"comment_reply":              true,
		"system_announcement":        true,
		"promotion":                  false,
		"security_alert":             true,
		"vip_expiry":                 true,
		"download_completed":         false,
		"favorite_resource_discount": true,
	}

	return &NotificationSettingsModel{
		Email: &NotificationChannelModel{
			Enabled:   true,
			Types:     defaultTypes,
			Frequency: "immediate",
		},
		Push: &NotificationChannelModel{
			Enabled: true,
			Types:   defaultTypes,
		},
		SMS: &NotificationChannelModel{
			Enabled: false,
			Types: map[string]bool{
				"order_completed": true,
				"security_alert":  true,
			},
		},
		InApp: &NotificationChannelModel{
			Enabled: true,
			Types:   defaultTypes,
		},
	}
}

// MergeNotificationSettings 合并通知设置
func MergeNotificationSettings(existing, updates *NotificationSettingsModel) *NotificationSettingsModel {
	if existing == nil {
		existing = BuildDefaultNotificationSettings()
	}

	if updates == nil {
		return existing
	}

	// 合并邮件设置
	if updates.Email != nil {
		if existing.Email == nil {
			existing.Email = &NotificationChannelModel{}
		}
		mergeChannelSettings(existing.Email, updates.Email)
	}

	// 合并推送设置
	if updates.Push != nil {
		if existing.Push == nil {
			existing.Push = &NotificationChannelModel{}
		}
		mergeChannelSettings(existing.Push, updates.Push)
	}

	// 合并短信设置
	if updates.SMS != nil {
		if existing.SMS == nil {
			existing.SMS = &NotificationChannelModel{}
		}
		mergeChannelSettings(existing.SMS, updates.SMS)
	}

	// 合并应用内设置
	if updates.InApp != nil {
		if existing.InApp == nil {
			existing.InApp = &NotificationChannelModel{}
		}
		mergeChannelSettings(existing.InApp, updates.InApp)
	}

	return existing
}

// mergeChannelSettings 合并渠道设置
func mergeChannelSettings(existing, updates *NotificationChannelModel) {
	// 更新启用状态
	existing.Enabled = updates.Enabled

	// 更新频率设置
	if updates.Frequency != "" {
		existing.Frequency = updates.Frequency
	}

	// 合并类型设置
	if updates.Types != nil {
		if existing.Types == nil {
			existing.Types = make(map[string]bool)
		}
		for notificationType, enabled := range updates.Types {
			existing.Types[notificationType] = enabled
		}
	}
}

// ValidateNotificationAction 验证通知操作
func ValidateNotificationAction(action *NotificationActionModel) bool {
	if action == nil {
		return false
	}

	// 验证操作类型
	validTypes := []string{"link", "button", "dismiss"}
	validType := false
	for _, validActionType := range validTypes {
		if action.Type == validActionType {
			validType = true
			break
		}
	}

	if !validType {
		return false
	}

	// 验证标签
	if action.Label == "" {
		return false
	}

	// 链接类型需要URL
	if action.Type == "link" && action.URL == "" {
		return false
	}

	// 按钮类型需要动作
	if action.Type == "button" && action.Action == "" {
		return false
	}

	return true
}

// BuildNotificationActions 构建通知操作
func BuildNotificationActions(actions []*NotificationActionModel) string {
	if len(actions) == 0 {
		return ""
	}

	// 验证所有操作
	validActions := make([]*NotificationActionModel, 0, len(actions))
	for _, action := range actions {
		if ValidateNotificationAction(action) {
			validActions = append(validActions, action)
		}
	}

	if len(validActions) == 0 {
		return ""
	}

	// 序列化为JSON
	actionsJson, err := json.Marshal(validActions)
	if err != nil {
		return ""
	}

	return string(actionsJson)
}

// GetNotificationPriorityLevel 获取优先级数值
func GetNotificationPriorityLevel(priority string) int {
	switch priority {
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 2
	}
}

// FormatNotificationData 格式化通知数据
func FormatNotificationData(data map[string]interface{}) string {
	if len(data) == 0 {
		return ""
	}

	dataJson, err := json.Marshal(data)
	if err != nil {
		return ""
	}

	return string(dataJson)
}
