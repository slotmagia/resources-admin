package api

import (
	notifications "client-app/internal/api/v1/notifications"
	"client-app/internal/service"
	"context"
	"fmt"
)

// 通知系统控制器
type cNotifications struct{}

func Notifications() *cNotifications {
	return &cNotifications{}
}

// List 获取通知列表
func (c *cNotifications) List(ctx context.Context, req *notifications.ListReq) (res *notifications.ListRes, err error) {
	listModel, err := service.Notifications().GetNotificationList(ctx, &req.NotificationListInp)
	if err != nil {
		return nil, err
	}

	return &notifications.ListRes{
		Notifications: listModel.Notifications,
		Pagination:    listModel.Pagination,
		Summary:       listModel.Summary,
	}, nil
}

// MarkRead 标记通知为已读
func (c *cNotifications) MarkRead(ctx context.Context, req *notifications.MarkReadReq) (res *notifications.MarkReadRes, err error) {
	readAt, err := service.Notifications().MarkNotificationRead(ctx, req.NotificationId)
	if err != nil {
		return nil, err
	}

	return &notifications.MarkReadRes{
		NotificationId: req.NotificationId,
		Read:           true,
		ReadAt:         readAt,
		Message:        "通知已标记为已读",
	}, nil
}

// BatchMarkRead 批量标记已读
func (c *cNotifications) BatchMarkRead(ctx context.Context, req *notifications.BatchMarkReadReq) (res *notifications.BatchMarkReadRes, err error) {
	markedCount, unreadCount, err := service.Notifications().BatchMarkRead(ctx, &req.BatchMarkReadInp)
	if err != nil {
		return nil, err
	}

	return &notifications.BatchMarkReadRes{
		MarkedCount: markedCount,
		UnreadCount: unreadCount,
		Message:     fmt.Sprintf("已标记 %d 条通知为已读", markedCount),
	}, nil
}

// Delete 删除通知
func (c *cNotifications) Delete(ctx context.Context, req *notifications.DeleteReq) (res *notifications.DeleteRes, err error) {
	err = service.Notifications().DeleteNotification(ctx, req.NotificationId)
	if err != nil {
		return nil, err
	}

	return &notifications.DeleteRes{
		Message: "通知已删除",
	}, nil
}

// Settings 获取通知设置
func (c *cNotifications) Settings(ctx context.Context, req *notifications.SettingsReq) (res *notifications.SettingsRes, err error) {
	settings, err := service.Notifications().GetNotificationSettings(ctx)
	if err != nil {
		return nil, err
	}

	return &notifications.SettingsRes{
		Settings: settings,
	}, nil
}

// UpdateSettings 更新通知设置
func (c *cNotifications) UpdateSettings(ctx context.Context, req *notifications.UpdateSettingsReq) (res *notifications.UpdateSettingsRes, err error) {
	err = service.Notifications().UpdateNotificationSettings(ctx, &req.UpdateNotificationSettingsInp)
	if err != nil {
		return nil, err
	}

	return &notifications.UpdateSettingsRes{
		Message: "通知设置已更新",
	}, nil
}

// UnreadCount 获取未读通知数量
func (c *cNotifications) UnreadCount(ctx context.Context, req *notifications.UnreadCountReq) (res *notifications.UnreadCountRes, err error) {
	countModel, err := service.Notifications().GetUnreadCount(ctx)
	if err != nil {
		return nil, err
	}

	return &notifications.UnreadCountRes{
		UnreadCount: countModel.UnreadCount,
		ByType:      countModel.ByType,
		ByPriority:  countModel.ByPriority,
	}, nil
}

// SendTest 发送测试通知
func (c *cNotifications) SendTest(ctx context.Context, req *notifications.SendTestReq) (res *notifications.SendTestRes, err error) {
	err = service.Notifications().SendTestNotification(ctx, &req.SendTestNotificationInp)
	if err != nil {
		return nil, err
	}

	return &notifications.SendTestRes{
		Message: "测试通知已发送",
	}, nil
}
