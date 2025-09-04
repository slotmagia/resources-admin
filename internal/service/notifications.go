package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type INotifications interface {
	// 通知管理
	GetNotificationList(ctx context.Context, in *sysin.NotificationListInp) (list *sysout.NotificationListModel, err error)
	MarkNotificationRead(ctx context.Context, notificationId string) (readAt string, err error)
	BatchMarkRead(ctx context.Context, in *sysin.BatchMarkReadInp) (markedCount, unreadCount int, err error)
	DeleteNotification(ctx context.Context, notificationId string) (err error)

	// 通知设置
	GetNotificationSettings(ctx context.Context) (settings *sysout.NotificationSettingsModel, err error)
	UpdateNotificationSettings(ctx context.Context, in *sysin.UpdateNotificationSettingsInp) (err error)

	// 通知统计
	GetUnreadCount(ctx context.Context) (count *sysout.UnreadCountModel, err error)

	// 测试和订阅
	SendTestNotification(ctx context.Context, in *sysin.SendTestNotificationInp) (err error)
	SubscribePush(ctx context.Context, in *sysin.SubscribePushInp) (err error)
	UnsubscribePush(ctx context.Context) (err error)

	// 内部方法（用于其他模块创建通知）
	CreateNotification(ctx context.Context, in *sysin.CreateNotificationInp) (notificationId string, err error)
	SendNotification(ctx context.Context, notificationId string, channels []string) (err error)
}

var serviceNotifications INotifications

func Notifications() INotifications {
	return serviceNotifications
}

func RegisterNotifications(i INotifications) {
	serviceNotifications = i
}
