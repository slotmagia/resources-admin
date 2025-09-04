package notifications

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取通知列表请求
type ListReq struct {
	g.Meta `path:"/notifications" method:"get" summary:"获取通知列表" tags:"通知系统"`
	sysin.NotificationListInp
}

type ListRes struct {
	Notifications []*sysout.NotificationModel `json:"notifications"`
	Pagination    *sysout.PaginationModel     `json:"pagination"`
	Summary       *sysout.NotificationSummary `json:"summary"`
}

// 标记通知为已读请求
type MarkReadReq struct {
	g.Meta         `path:"/notifications/{notificationId}/read" method:"put" summary:"标记通知为已读" tags:"通知系统"`
	NotificationId string `json:"notification_id" v:"required#通知ID不能为空" dc:"通知ID"`
}

type MarkReadRes struct {
	NotificationId string `json:"notification_id"`
	Read           bool   `json:"read"`
	ReadAt         string `json:"read_at"`
	Message        string `json:"message"`
}

// 批量标记已读请求
type BatchMarkReadReq struct {
	g.Meta `path:"/notifications/mark-read" method:"put" summary:"批量标记已读" tags:"通知系统"`
	sysin.BatchMarkReadInp
}

type BatchMarkReadRes struct {
	MarkedCount int    `json:"marked_count"`
	UnreadCount int    `json:"unread_count"`
	Message     string `json:"message"`
}

// 删除通知请求
type DeleteReq struct {
	g.Meta         `path:"/notifications/{notificationId}" method:"delete" summary:"删除通知" tags:"通知系统"`
	NotificationId string `json:"notification_id" v:"required#通知ID不能为空" dc:"通知ID"`
}

type DeleteRes struct {
	Message string `json:"message"`
}

// 获取通知设置请求
type SettingsReq struct {
	g.Meta `path:"/notifications/settings" method:"get" summary:"获取通知设置" tags:"通知系统"`
}

type SettingsRes struct {
	Settings *sysout.NotificationSettingsModel `json:"settings"`
}

// 更新通知设置请求
type UpdateSettingsReq struct {
	g.Meta `path:"/notifications/settings" method:"put" summary:"更新通知设置" tags:"通知系统"`
	sysin.UpdateNotificationSettingsInp
}

type UpdateSettingsRes struct {
	Message string `json:"message"`
}

// 获取未读通知数量请求
type UnreadCountReq struct {
	g.Meta `path:"/notifications/unread-count" method:"get" summary:"获取未读通知数量" tags:"通知系统"`
}

type UnreadCountRes struct {
	UnreadCount int            `json:"unread_count"`
	ByType      map[string]int `json:"by_type"`
	ByPriority  map[string]int `json:"by_priority"`
}

// 发送测试通知请求
type SendTestReq struct {
	g.Meta `path:"/notifications/test" method:"post" summary:"发送测试通知" tags:"通知系统"`
	sysin.SendTestNotificationInp
}

type SendTestRes struct {
	Message string `json:"message"`
}
