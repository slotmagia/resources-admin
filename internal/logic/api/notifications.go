package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sNotifications struct{}

func init() {
	service.RegisterNotifications(NewNotifications())
}

func NewNotifications() *sNotifications {
	return &sNotifications{}
}

// GetNotificationList 获取通知列表
func (s *sNotifications) GetNotificationList(ctx context.Context, in *sysin.NotificationListInp) (*sysout.NotificationListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 构建查询条件
	query := g.DB().Model("notifications").Where("user_id = ? AND deleted_at IS NULL", userId)

	// 应用筛选条件
	if in.Type != "" {
		query = query.Where("type = ?", in.Type)
	}
	if in.Read != nil {
		if *in.Read {
			query = query.Where("read = ?", entity.NotificationStatusRead)
		} else {
			query = query.Where("read = ?", entity.NotificationStatusUnread)
		}
	}
	if in.Priority != "" {
		query = query.Where("priority = ?", in.Priority)
	}

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, gerror.Newf("查询通知总数失败: %v", err)
	}

	var notifications []*entity.Notification
	err = query.Order("created_at DESC").Page(in.Page, in.Limit).Scan(&notifications)
	if err != nil {
		return nil, gerror.Newf("查询通知列表失败: %v", err)
	}

	// 转换为输出模型
	notificationModels := make([]*sysout.NotificationModel, len(notifications))
	for i, notification := range notifications {
		notificationModels[i] = sysout.ConvertToNotificationModel(notification)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	// 获取通知摘要
	summary, err := s.getNotificationSummary(ctx, userId)
	if err != nil {
		g.Log().Warning(ctx, "获取通知摘要失败:", err)
	}

	return &sysout.NotificationListModel{
		Notifications: notificationModels,
		Pagination:    pagination,
		Summary:       summary,
	}, nil
}

// MarkNotificationRead 标记通知为已读
func (s *sNotifications) MarkNotificationRead(ctx context.Context, notificationId string) (string, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return "", gerror.New("用户未登录")
	}

	// 查询通知
	var notification *entity.Notification
	err := g.DB().Model("notifications").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", notificationId, userId).
		Scan(&notification)
	if err != nil {
		return "", gerror.Newf("查询通知失败: %v", err)
	}
	if notification == nil {
		return "", gerror.New("通知不存在")
	}

	// 检查是否可以标记为已读
	if !notification.CanRead() {
		return "", gerror.New("通知不能标记为已读")
	}

	// 更新通知状态
	readAt := gtime.Now()
	_, err = g.DB().Model("notifications").
		Where("id = ?", notificationId).
		Data(g.Map{
			"read":       entity.NotificationStatusRead,
			"read_at":    readAt,
			"updated_at": readAt,
		}).
		Update()
	if err != nil {
		return "", gerror.Newf("标记通知已读失败: %v", err)
	}

	return readAt.Format("2006-01-02T15:04:05Z"), nil
}

// BatchMarkRead 批量标记已读
func (s *sNotifications) BatchMarkRead(ctx context.Context, in *sysin.BatchMarkReadInp) (int, int, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, 0, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, 0, gerror.New("用户未登录")
	}

	// 构建更新条件
	query := g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread)

	// 按通知ID筛选
	if len(in.NotificationIds) > 0 {
		query = query.Where("id IN (?)", in.NotificationIds)
	}

	// 按类型筛选
	if in.Type != "" {
		query = query.Where("type = ?", in.Type)
	}

	// 批量更新
	readAt := gtime.Now()
	result, err := query.Data(g.Map{
		"read":       entity.NotificationStatusRead,
		"read_at":    readAt,
		"updated_at": readAt,
	}).Update()
	if err != nil {
		return 0, 0, gerror.Newf("批量标记已读失败: %v", err)
	}

	markedCount, _ := result.RowsAffected()

	// 获取剩余未读数量
	unreadCount, err := g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread).
		Count()
	if err != nil {
		g.Log().Warning(ctx, "查询未读数量失败:", err)
	}

	return int(markedCount), int(unreadCount), nil
}

// DeleteNotification 删除通知
func (s *sNotifications) DeleteNotification(ctx context.Context, notificationId string) error {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 软删除通知
	_, err := g.DB().Model("notifications").
		Where("id = ? AND user_id = ?", notificationId, userId).
		Data(g.Map{
			"deleted_at": gtime.Now(),
			"updated_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("删除通知失败: %v", err)
	}

	return nil
}

// GetNotificationSettings 获取通知设置
func (s *sNotifications) GetNotificationSettings(ctx context.Context) (*sysout.NotificationSettingsModel, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询用户通知设置
	var settings *entity.NotificationSettings
	err := g.DB().Model("notification_settings").Where("user_id = ?", userId).Scan(&settings)
	if err != nil {
		return nil, gerror.Newf("查询通知设置失败: %v", err)
	}

	// 如果没有设置，返回默认设置
	if settings == nil {
		return sysout.BuildDefaultNotificationSettings(), nil
	}

	// 转换为输出模型
	settingsModel := sysout.ConvertToNotificationSettingsModel(settings)
	if settingsModel == nil {
		return sysout.BuildDefaultNotificationSettings(), nil
	}

	return settingsModel, nil
}

// UpdateNotificationSettings 更新通知设置
func (s *sNotifications) UpdateNotificationSettings(ctx context.Context, in *sysin.UpdateNotificationSettingsInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 获取现有设置
	existingSettings, err := s.GetNotificationSettings(ctx)
	if err != nil {
		return err
	}

	// 构建更新的设置
	updatedSettings := &sysout.NotificationSettingsModel{}
	if in.Email != nil {
		updatedSettings.Email = &sysout.NotificationChannelModel{
			Enabled:   in.Email.Enabled != nil && *in.Email.Enabled,
			Types:     in.Email.Types,
			Frequency: in.Email.Frequency,
		}
	}
	if in.Push != nil {
		updatedSettings.Push = &sysout.NotificationChannelModel{
			Enabled: in.Push.Enabled != nil && *in.Push.Enabled,
			Types:   in.Push.Types,
		}
	}
	if in.SMS != nil {
		updatedSettings.SMS = &sysout.NotificationChannelModel{
			Enabled: in.SMS.Enabled != nil && *in.SMS.Enabled,
			Types:   in.SMS.Types,
		}
	}
	if in.InApp != nil {
		updatedSettings.InApp = &sysout.NotificationChannelModel{
			Enabled: in.InApp.Enabled != nil && *in.InApp.Enabled,
			Types:   in.InApp.Types,
		}
	}

	// 合并设置
	mergedSettings := sysout.MergeNotificationSettings(existingSettings, updatedSettings)

	// 序列化设置
	emailSettingsJson, _ := json.Marshal(mergedSettings.Email)
	pushSettingsJson, _ := json.Marshal(mergedSettings.Push)
	smsSettingsJson, _ := json.Marshal(mergedSettings.SMS)
	inAppSettingsJson, _ := json.Marshal(mergedSettings.InApp)

	// 保存设置
	settingsData := &entity.NotificationSettings{
		UserId:        userId,
		EmailSettings: string(emailSettingsJson),
		PushSettings:  string(pushSettingsJson),
		SMSSettings:   string(smsSettingsJson),
		InAppSettings: string(inAppSettingsJson),
		UpdatedAt:     gtime.Now(),
	}

	// 检查是否已存在设置
	var existingRecord *entity.NotificationSettings
	g.DB().Model("notification_settings").Where("user_id = ?", userId).Scan(&existingRecord)

	if existingRecord != nil {
		// 更新现有设置
		_, err = g.DB().Model("notification_settings").
			Where("user_id = ?", userId).
			Data(settingsData).
			Update()
	} else {
		// 创建新设置
		settingsData.CreatedAt = gtime.Now()
		_, err = g.DB().Model("notification_settings").Data(settingsData).Insert()
	}

	if err != nil {
		return gerror.Newf("保存通知设置失败: %v", err)
	}

	return nil
}

// GetUnreadCount 获取未读通知数量
func (s *sNotifications) GetUnreadCount(ctx context.Context) (*sysout.UnreadCountModel, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询总未读数量
	unreadCount, err := g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread).
		Count()
	if err != nil {
		return nil, gerror.Newf("查询未读数量失败: %v", err)
	}

	// 按类型统计
	var typeResults []map[string]interface{}
	err = g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread).
		Fields("type, COUNT(*) as count").
		Group("type").
		Scan(&typeResults)
	if err != nil {
		return nil, gerror.Newf("按类型统计失败: %v", err)
	}

	byType := make(map[string]int)
	for _, result := range typeResults {
		notificationType := gconv.String(result["type"])
		count := gconv.Int(result["count"])
		byType[notificationType] = count
	}

	// 按优先级统计
	var priorityResults []map[string]interface{}
	err = g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread).
		Fields("priority, COUNT(*) as count").
		Group("priority").
		Scan(&priorityResults)
	if err != nil {
		return nil, gerror.Newf("按优先级统计失败: %v", err)
	}

	byPriority := make(map[string]int)
	for _, result := range priorityResults {
		priority := gconv.String(result["priority"])
		count := gconv.Int(result["count"])
		byPriority[priority] = count
	}

	return sysout.BuildUnreadCountModel(int(unreadCount), byType, byPriority), nil
}

// SendTestNotification 发送测试通知
func (s *sNotifications) SendTestNotification(ctx context.Context, in *sysin.SendTestNotificationInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 创建测试通知
	createInp := &sysin.CreateNotificationInp{
		UserId:   userId,
		Type:     "system_announcement",
		Title:    "测试通知",
		Message:  in.Message,
		Priority: "medium",
	}

	notificationId, err := s.CreateNotification(ctx, createInp)
	if err != nil {
		return err
	}

	// 发送通知
	channels := []string{in.Type}
	err = s.SendNotification(ctx, notificationId, channels)
	if err != nil {
		g.Log().Warning(ctx, "发送测试通知失败:", err)
	}

	return nil
}

// SubscribePush 订阅推送通知
func (s *sNotifications) SubscribePush(ctx context.Context, in *sysin.SubscribePushInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 创建推送订阅记录
	subscription := &entity.PushSubscription{
		UserId:     userId,
		Endpoint:   in.Subscription.Endpoint,
		P256dhKey:  in.Subscription.Keys.P256dh,
		AuthKey:    in.Subscription.Keys.Auth,
		Active:     1,
		CreatedAt:  gtime.Now(),
		UpdatedAt:  gtime.Now(),
		LastUsedAt: gtime.Now(),
	}

	// 检查是否已存在相同的订阅
	var existing *entity.PushSubscription
	g.DB().Model("push_subscriptions").
		Where("user_id = ? AND endpoint = ?", userId, in.Subscription.Endpoint).
		Scan(&existing)

	if existing != nil {
		// 更新现有订阅
		_, err := g.DB().Model("push_subscriptions").
			Where("id = ?", existing.Id).
			Data(g.Map{
				"p256dh_key":   subscription.P256dhKey,
				"auth_key":     subscription.AuthKey,
				"active":       1,
				"updated_at":   gtime.Now(),
				"last_used_at": gtime.Now(),
			}).
			Update()
		if err != nil {
			return gerror.Newf("更新推送订阅失败: %v", err)
		}
	} else {
		// 创建新订阅
		_, err := g.DB().Model("push_subscriptions").Data(subscription).Insert()
		if err != nil {
			return gerror.Newf("创建推送订阅失败: %v", err)
		}
	}

	return nil
}

// UnsubscribePush 取消推送订阅
func (s *sNotifications) UnsubscribePush(ctx context.Context) error {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 禁用用户的所有推送订阅
	_, err := g.DB().Model("push_subscriptions").
		Where("user_id = ?", userId).
		Data(g.Map{
			"active":     0,
			"updated_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("取消推送订阅失败: %v", err)
	}

	return nil
}

// CreateNotification 创建通知（内部方法）
func (s *sNotifications) CreateNotification(ctx context.Context, in *sysin.CreateNotificationInp) (string, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", err
	}

	// 创建通知记录
	notification := &entity.Notification{
		UserId:    in.UserId,
		Type:      in.Type,
		Title:     in.Title,
		Message:   in.Message,
		Priority:  in.Priority,
		Read:      entity.NotificationStatusUnread,
		CreatedAt: gtime.Now(),
		UpdatedAt: gtime.Now(),
	}

	// 处理通知数据
	if len(in.Data) > 0 {
		dataJson, err := json.Marshal(in.Data)
		if err == nil {
			notification.Data = string(dataJson)
		}
	}

	// 处理通知操作
	if len(in.Actions) > 0 {
		actionsJson, err := json.Marshal(in.Actions)
		if err == nil {
			notification.Actions = string(actionsJson)
		}
	}

	// 设置过期时间
	if in.ExpiresAt != nil {
		if expiresAt := gconv.GTime(*in.ExpiresAt); expiresAt != nil {
			notification.ExpiresAt = expiresAt
		}
	} else {
		notification.ExpiresAt = entity.CalculateNotificationExpiry(in.Type)
	}

	// 保存通知
	result, err := g.DB().Model("notifications").Data(notification).Insert()
	if err != nil {
		return "", gerror.Newf("创建通知失败: %v", err)
	}

	// 获取插入的ID
	insertId, _ := result.LastInsertId()
	return gconv.String(insertId), nil
}

// SendNotification 发送通知（内部方法）
func (s *sNotifications) SendNotification(ctx context.Context, notificationId string, channels []string) error {
	// 查询通知
	var notification *entity.Notification
	err := g.DB().Model("notifications").Where("id = ?", notificationId).Scan(&notification)
	if err != nil {
		return gerror.Newf("查询通知失败: %v", err)
	}
	if notification == nil {
		return gerror.New("通知不存在")
	}

	// 获取用户通知设置
	settings, err := s.getNotificationSettingsEntity(ctx, notification.UserId)
	if err != nil {
		return err
	}

	// 发送到各个渠道
	for _, channel := range channels {
		if entity.ShouldSendNotification(settings, channel, notification.Type) {
			err := s.sendToChannel(ctx, notification, channel)
			s.logNotificationSend(ctx, notificationId, notification.UserId, channel, err)
		}
	}

	return nil
}

// 辅助方法

// getNotificationSummary 获取通知摘要
func (s *sNotifications) getNotificationSummary(ctx context.Context, userId int64) (*sysout.NotificationSummary, error) {
	// 查询总通知数
	totalNotifications, err := g.DB().Model("notifications").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询未读数量
	unreadCount, err := g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND deleted_at IS NULL", userId, entity.NotificationStatusUnread).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询高优先级未读数量
	highPriorityCount, err := g.DB().Model("notifications").
		Where("user_id = ? AND read = ? AND priority = ? AND deleted_at IS NULL",
			userId, entity.NotificationStatusUnread, entity.NotificationPriorityHigh).
		Count()
	if err != nil {
		return nil, err
	}

	return sysout.BuildNotificationSummary(int(totalNotifications), int(unreadCount), int(highPriorityCount)), nil
}

// getNotificationSettingsEntity 获取通知设置实体
func (s *sNotifications) getNotificationSettingsEntity(ctx context.Context, userId int64) (*entity.NotificationSettings, error) {
	var settings *entity.NotificationSettings
	err := g.DB().Model("notification_settings").Where("user_id = ?", userId).Scan(&settings)
	if err != nil {
		return nil, gerror.Newf("查询通知设置失败: %v", err)
	}
	return settings, nil
}

// sendToChannel 发送到指定渠道
func (s *sNotifications) sendToChannel(ctx context.Context, notification *entity.Notification, channel string) error {
	// 简化实现，实际应该调用相应的发送服务
	switch channel {
	case entity.NotificationChannelEmail:
		return s.sendEmail(ctx, notification)
	case entity.NotificationChannelPush:
		return s.sendPush(ctx, notification)
	case entity.NotificationChannelSMS:
		return s.sendSMS(ctx, notification)
	case entity.NotificationChannelInApp:
		// 应用内通知已经通过数据库存储，无需额外发送
		return nil
	default:
		return gerror.New("不支持的通知渠道")
	}
}

// sendEmail 发送邮件通知
func (s *sNotifications) sendEmail(ctx context.Context, notification *entity.Notification) error {
	// 简化实现，实际应该调用邮件服务
	g.Log().Info(ctx, "发送邮件通知:", notification.Title)
	return nil
}

// sendPush 发送推送通知
func (s *sNotifications) sendPush(ctx context.Context, notification *entity.Notification) error {
	// 简化实现，实际应该调用推送服务
	g.Log().Info(ctx, "发送推送通知:", notification.Title)
	return nil
}

// sendSMS 发送短信通知
func (s *sNotifications) sendSMS(ctx context.Context, notification *entity.Notification) error {
	// 简化实现，实际应该调用短信服务
	g.Log().Info(ctx, "发送短信通知:", notification.Title)
	return nil
}

// logNotificationSend 记录通知发送日志
func (s *sNotifications) logNotificationSend(ctx context.Context, notificationId string, userId int64, channel string, sendErr error) {
	status := entity.NotificationSendStatusSent
	errorMessage := ""

	if sendErr != nil {
		status = entity.NotificationSendStatusFailed
		errorMessage = sendErr.Error()
	}

	log := &entity.NotificationLog{
		NotificationId: gconv.Int64(notificationId),
		UserId:         userId,
		Channel:        channel,
		Status:         status,
		ErrorMessage:   errorMessage,
		SentAt:         gtime.Now(),
		CreatedAt:      gtime.Now(),
	}

	_, err := g.DB().Model("notification_logs").Data(log).Insert()
	if err != nil {
		g.Log().Warning(ctx, "记录通知发送日志失败:", err)
	}
}
