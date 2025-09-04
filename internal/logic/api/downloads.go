package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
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

type sDownloads struct{}

func init() {
	service.RegisterDownloads(NewDownloads())
}

func NewDownloads() *sDownloads {
	return &sDownloads{}
}

// CreateDownload 创建下载任务
func (s *sDownloads) CreateDownload(ctx context.Context, in *sysin.CreateDownloadInp) (*sysout.DownloadModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查资源是否存在
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.ResourceId).Scan(&resource)
	if err != nil {
		return nil, gerror.Newf("查询资源失败: %v", err)
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
	}

	// 检查用户是否有权限下载（这里简化处理，实际应该检查购买状态等）
	// TODO: 检查用户购买状态、会员权限等

	// 检查下载数量限制
	activeCount, err := g.DB().Model("downloads").
		Where("user_id = ? AND status IN (?, ?) AND deleted_at IS NULL",
			userId, entity.DownloadStatusPending, entity.DownloadStatusDownloading).
		Count()
	if err != nil {
		return nil, gerror.Newf("查询活跃下载数量失败: %v", err)
	}
	if activeCount >= entity.MaxDownloadsPerUser {
		return nil, gerror.Newf("同时下载数量不能超过%d个", entity.MaxDownloadsPerUser)
	}

	// 生成下载链接和文件名
	downloadUrl, err := s.generateDownloadUrl(ctx, int64(resource.Id), userId, in.Quality)
	if err != nil {
		return nil, err
	}

	fileName := s.generateFileName(resource.Title, resource.FileType, in.Quality)
	fileSize := s.getFileSize(resource, in.Quality)

	// 创建下载记录
	download := &entity.Download{
		UserId:             userId,
		ResourceId:         in.ResourceId,
		FileName:           fileName,
		FileSize:           fileSize,
		Downloaded:         0,
		Status:             entity.DownloadStatusPending,
		Progress:           0,
		Speed:              0,
		RemainingTime:      0,
		Quality:            in.Quality,
		DownloadUrl:        downloadUrl,
		ExpiresAt:          gtime.Now().Add(entity.DownloadUrlExpireHours * time.Hour),
		DownloadCount:      0,
		RemainingDownloads: entity.DefaultDownloadLimit,
		ResumeFrom:         0,
		RetryCount:         0,
		CreatedAt:          gtime.Now(),
		UpdatedAt:          gtime.Now(),
	}

	result, err := g.DB().Model("downloads").Data(download).Insert()
	if err != nil {
		return nil, gerror.Newf("创建下载任务失败: %v", err)
	}

	downloadId, _ := result.LastInsertId()
	download.Id = downloadId

	return sysout.ConvertToDownloadModel(download, resource), nil
}

// GetDownloads 获取下载列表
func (s *sDownloads) GetDownloads(ctx context.Context, in *sysin.DownloadsListInp) ([]*sysout.DownloadModel, *sysout.PaginationModel, *sysout.DownloadStatsModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, nil, nil, gerror.New("用户未登录")
	}

	// 构建查询条件
	query := g.DB().Model("downloads d").
		LeftJoin("resources r", "d.resource_id = r.id").
		Where("d.user_id = ? AND d.deleted_at IS NULL", userId)

	// 状态筛选
	if in.Status != "all" {
		query = query.Where("d.status = ?", in.Status)
	}

	// 资源类型筛选
	if in.ResourceType != "" {
		query = query.Where("r.file_type = ?", in.ResourceType)
	}

	// 日期筛选
	if in.StartDate != "" {
		query = query.Where("DATE(d.created_at) >= ?", in.StartDate)
	}
	if in.EndDate != "" {
		query = query.Where("DATE(d.created_at) <= ?", in.EndDate)
	}

	// 排序
	query = query.Order("d.created_at DESC")

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询下载总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.Fields("d.*, r.title as resource_title, r.file_type as resource_type, r.images as resource_thumbnail").
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询下载列表失败: %v", err)
	}

	// 转换为输出模型
	items := make([]*sysout.DownloadModel, 0, len(results))
	for _, result := range results {
		download := s.mapResultToDownload(result)
		resource := s.mapResultToResource(result)
		model := sysout.ConvertToDownloadModel(download, resource)
		items = append(items, model)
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

	// 构建统计信息
	statistics, err := s.getDownloadStatistics(ctx, userId)
	if err != nil {
		g.Log().Warning(ctx, "获取下载统计失败:", err)
	}

	return items, pagination, statistics, nil
}

// GetDownloadDetail 获取下载详情
func (s *sDownloads) GetDownloadDetail(ctx context.Context, in *sysin.GetDownloadDetailInp) (*sysout.DownloadDetailModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return nil, gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return nil, gerror.New("下载记录不存在")
	}

	// 查询资源信息
	var resource *entity.Resource
	g.DB().Model("resources").Where("id = ?", download.ResourceId).Scan(&resource)

	// 查询下载分块信息
	var chunks []*entity.DownloadChunk
	g.DB().Model("download_chunks").
		Where("download_id = ?", download.Id).
		Order("index ASC").
		Scan(&chunks)

	return sysout.ConvertToDownloadDetailModel(download, resource, chunks), nil
}

// StartDownload 开始下载
func (s *sDownloads) StartDownload(ctx context.Context, in *sysin.StartDownloadInp) (*sysout.DownloadStatusModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return nil, gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return nil, gerror.New("下载记录不存在")
	}

	// 检查下载状态
	if !download.CanStart() {
		return nil, gerror.Newf("当前状态(%s)不能开始下载", entity.GetStatusName(download.Status))
	}

	// 检查下载链接是否过期
	if download.IsExpired() {
		return nil, gerror.New("下载链接已过期，请重新创建下载任务")
	}

	// 检查剩余下载次数
	if !download.HasRemainingDownloads() {
		return nil, gerror.New("下载次数已用完")
	}

	// 更新下载状态
	updateData := g.Map{
		"status":     entity.DownloadStatusDownloading,
		"started_at": gtime.Now(),
		"updated_at": gtime.Now(),
	}

	if in.ResumeFrom > 0 {
		updateData["resume_from"] = in.ResumeFrom
		updateData["downloaded"] = in.ResumeFrom
		download.ResumeFrom = in.ResumeFrom
		download.Downloaded = in.ResumeFrom
	}

	_, err = g.DB().Model("downloads").Where("id = ?", in.DownloadId).Data(updateData).Update()
	if err != nil {
		return nil, gerror.Newf("更新下载状态失败: %v", err)
	}

	// 增加下载次数
	download.IncrementDownloadCount()
	g.DB().Model("downloads").Where("id = ?", in.DownloadId).Data(g.Map{
		"download_count":      download.DownloadCount,
		"remaining_downloads": download.RemainingDownloads,
	}).Update()

	download.Status = entity.DownloadStatusDownloading
	download.StartedAt = gtime.Now()

	return sysout.ConvertToDownloadStatusModel(download), nil
}

// PauseDownload 暂停下载
func (s *sDownloads) PauseDownload(ctx context.Context, in *sysin.PauseDownloadInp) (*sysout.DownloadStatusModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return nil, gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return nil, gerror.New("下载记录不存在")
	}

	// 检查下载状态
	if !download.CanPause() {
		return nil, gerror.Newf("当前状态(%s)不能暂停下载", entity.GetStatusName(download.Status))
	}

	// 更新下载状态
	_, err = g.DB().Model("downloads").Where("id = ?", in.DownloadId).Data(g.Map{
		"status":     entity.DownloadStatusPaused,
		"paused_at":  gtime.Now(),
		"updated_at": gtime.Now(),
	}).Update()
	if err != nil {
		return nil, gerror.Newf("更新下载状态失败: %v", err)
	}

	download.Status = entity.DownloadStatusPaused
	download.PausedAt = gtime.Now()

	return sysout.ConvertToDownloadStatusModel(download), nil
}

// CancelDownload 取消下载
func (s *sDownloads) CancelDownload(ctx context.Context, in *sysin.CancelDownloadInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return gerror.New("下载记录不存在")
	}

	// 检查下载状态
	if !download.CanCancel() {
		return gerror.Newf("当前状态(%s)不能取消下载", entity.GetStatusName(download.Status))
	}

	// 更新下载状态
	_, err = g.DB().Model("downloads").Where("id = ?", in.DownloadId).Data(g.Map{
		"status":     entity.DownloadStatusCancelled,
		"updated_at": gtime.Now(),
	}).Update()
	if err != nil {
		return gerror.Newf("更新下载状态失败: %v", err)
	}

	return nil
}

// RetryDownload 重新下载
func (s *sDownloads) RetryDownload(ctx context.Context, in *sysin.RetryDownloadInp) (*sysout.DownloadStatusModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return nil, gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return nil, gerror.New("下载记录不存在")
	}

	// 检查是否可以重试
	if !download.CanRetry() {
		return nil, gerror.New("下载任务不能重试")
	}

	// 重置下载状态
	download.ResetForRetry()
	download.IncrementRetryCount()

	// 更新数据库
	_, err = g.DB().Model("downloads").Where("id = ?", in.DownloadId).Data(g.Map{
		"status":         download.Status,
		"downloaded":     download.Downloaded,
		"progress":       download.Progress,
		"speed":          download.Speed,
		"remaining_time": download.RemainingTime,
		"resume_from":    download.ResumeFrom,
		"error":          download.Error,
		"retry_count":    download.RetryCount,
		"started_at":     nil,
		"completed_at":   nil,
		"paused_at":      nil,
		"updated_at":     gtime.Now(),
	}).Update()
	if err != nil {
		return nil, gerror.Newf("更新下载状态失败: %v", err)
	}

	return sysout.ConvertToDownloadStatusModel(download), nil
}

// GetDownloadProgress 获取下载进度
func (s *sDownloads) GetDownloadProgress(ctx context.Context, in *sysin.GetDownloadProgressInp) (*sysout.DownloadProgressModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询下载记录
	var download *entity.Download
	err := g.DB().Model("downloads").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.DownloadId, userId).
		Scan(&download)
	if err != nil {
		return nil, gerror.Newf("查询下载记录失败: %v", err)
	}
	if download == nil {
		return nil, gerror.New("下载记录不存在")
	}

	return sysout.BuildDownloadProgressModel(download), nil
}

// BatchDownload 批量下载
func (s *sDownloads) BatchDownload(ctx context.Context, in *sysin.BatchDownloadInp) (string, []*sysout.BatchDownloadModel, *sysout.BatchSummaryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return "", nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return "", nil, nil, gerror.New("用户未登录")
	}

	// 生成批次ID
	batchId, err := s.generateBatchId()
	if err != nil {
		return "", nil, nil, err
	}

	var results []*sysout.BatchDownloadModel
	var totalSize int64
	successful := 0
	failed := 0

	// 逐个创建下载任务
	for _, resourceId := range in.ResourceIds {
		result := &sysout.BatchDownloadModel{
			ResourceId: resourceId,
			Status:     "failed",
		}

		// 创建下载任务
		createInp := &sysin.CreateDownloadInp{
			ResourceId: resourceId,
			Quality:    in.Quality,
		}

		download, err := s.CreateDownload(ctx, createInp)
		if err != nil {
			result.Error = err.Error()
			failed++
		} else {
			result.DownloadId = download.Id
			result.Status = "created"
			totalSize += download.FileSize
			successful++

			// 更新批次ID
			g.DB().Model("downloads").Where("id = ?", download.Id).Data(g.Map{
				"batch_id": batchId,
			}).Update()
		}

		results = append(results, result)
	}

	// 构建汇总信息
	summary := sysout.BuildBatchSummaryModel(len(in.ResourceIds), successful, failed, totalSize)

	return batchId, results, summary, nil
}

// GetDownloadStats 获取下载统计
func (s *sDownloads) GetDownloadStats(ctx context.Context, in *sysin.GetDownloadStatsInp) (*sysout.DownloadStatsOverviewModel, []*sysout.DownloadActivityModel, []*sysout.DownloadTypeStatsModel, []*sysout.DownloadCategoryStatsModel, []*sysout.DownloadSpeedModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, nil, nil, nil, nil, gerror.New("用户未登录")
	}

	// 获取概览统计
	overview, err := s.getDownloadStatsOverview(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取最近活动
	recentActivity, err := s.getDownloadRecentActivity(ctx, userId, in.Period)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取类型统计
	typeBreakdown, err := s.getDownloadTypeStats(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取分类统计
	categoryBreakdown, err := s.getDownloadCategoryStats(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	// 获取速度历史
	speedHistory, err := s.getDownloadSpeedHistory(ctx, userId)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	return overview, recentActivity, typeBreakdown, categoryBreakdown, speedHistory, nil
}

// CleanupDownloads 清理下载历史
func (s *sDownloads) CleanupDownloads(ctx context.Context, in *sysin.CleanupDownloadsInp) (int64, int64, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, 0, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, 0, gerror.New("用户未登录")
	}

	// 计算清理日期
	cleanupDate := gtime.Now().AddDate(0, 0, -in.OlderThan)

	// 查询要清理的下载记录
	var downloads []*entity.Download
	err := g.DB().Model("downloads").
		Where("user_id = ? AND created_at < ? AND deleted_at IS NULL", userId, cleanupDate).
		WhereIn("status", in.Status).
		Scan(&downloads)
	if err != nil {
		return 0, 0, gerror.Newf("查询要清理的下载记录失败: %v", err)
	}

	if len(downloads) == 0 {
		return 0, 0, nil
	}

	// 计算释放的空间
	var freedSpace int64
	downloadIds := make([]int64, 0, len(downloads))
	for _, download := range downloads {
		if download.Status == entity.DownloadStatusCompleted {
			freedSpace += download.FileSize
		}
		downloadIds = append(downloadIds, download.Id)
	}

	// 开始事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 软删除下载记录
		_, err := tx.Model("downloads").
			WhereIn("id", downloadIds).
			Data(g.Map{"deleted_at": gtime.Now()}).
			Update()
		if err != nil {
			return gerror.Newf("删除下载记录失败: %v", err)
		}

		// 删除相关的下载分块记录
		_, err = tx.Model("download_chunks").
			WhereIn("download_id", downloadIds).
			Delete()
		if err != nil {
			return gerror.Newf("删除下载分块记录失败: %v", err)
		}

		return nil
	})

	if err != nil {
		return 0, 0, err
	}

	return int64(len(downloads)), freedSpace, nil
}

// 辅助方法

// generateDownloadUrl 生成下载链接
func (s *sDownloads) generateDownloadUrl(ctx context.Context, resourceId, userId int64, quality string) (string, error) {
	// 生成随机token
	token := make([]byte, 32)
	_, err := rand.Read(token)
	if err != nil {
		return "", gerror.Newf("生成下载token失败: %v", err)
	}

	tokenStr := hex.EncodeToString(token)

	// 构建下载URL（这里是示例，实际应该根据具体需求构建）
	downloadUrl := fmt.Sprintf("https://secure-download.example.com/dl_%d_%d?token=%s&quality=%s",
		resourceId, userId, tokenStr, quality)

	return downloadUrl, nil
}

// generateFileName 生成文件名
func (s *sDownloads) generateFileName(title, fileType, quality string) string {
	qualityName := entity.GetQualityName(quality)
	if fileType == "" {
		fileType = "zip"
	}
	return fmt.Sprintf("%s_%s.%s", title, qualityName, fileType)
}

// getFileSize 获取文件大小（根据质量）
func (s *sDownloads) getFileSize(resource *entity.Resource, quality string) int64 {
	// 这里是示例逻辑，实际应该根据资源和质量返回真实的文件大小
	baseSize := int64(1024 * 1024 * 100) // 100MB基础大小

	switch quality {
	case entity.DownloadQualityLow:
		return baseSize / 2
	case entity.DownloadQualityMedium:
		return baseSize
	case entity.DownloadQualityHigh:
		return baseSize * 2
	default:
		return baseSize
	}
}

// generateBatchId 生成批次ID
func (s *sDownloads) generateBatchId() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return "batch_" + hex.EncodeToString(bytes), nil
}

// mapResultToDownload 将查询结果映射为下载实体
func (s *sDownloads) mapResultToDownload(result map[string]interface{}) *entity.Download {
	return &entity.Download{
		Id:                 gconv.Int64(result["id"]),
		UserId:             gconv.Int64(result["user_id"]),
		ResourceId:         gconv.Int64(result["resource_id"]),
		BatchId:            gconv.Int64(result["batch_id"]),
		FileName:           gconv.String(result["file_name"]),
		FileSize:           gconv.Int64(result["file_size"]),
		Downloaded:         gconv.Int64(result["downloaded"]),
		Status:             gconv.String(result["status"]),
		Progress:           gconv.Float64(result["progress"]),
		Speed:              gconv.Int64(result["speed"]),
		RemainingTime:      gconv.Int64(result["remaining_time"]),
		Quality:            gconv.String(result["quality"]),
		DownloadUrl:        gconv.String(result["download_url"]),
		ExpiresAt:          gconv.GTime(result["expires_at"]),
		StartedAt:          gconv.GTime(result["started_at"]),
		CompletedAt:        gconv.GTime(result["completed_at"]),
		PausedAt:           gconv.GTime(result["paused_at"]),
		DownloadCount:      gconv.Int(result["download_count"]),
		RemainingDownloads: gconv.Int(result["remaining_downloads"]),
		ResumeFrom:         gconv.Int64(result["resume_from"]),
		Error:              gconv.String(result["error"]),
		RetryCount:         gconv.Int(result["retry_count"]),
		CreatedAt:          gconv.GTime(result["created_at"]),
		UpdatedAt:          gconv.GTime(result["updated_at"]),
	}
}

// mapResultToResource 将查询结果映射为资源实体
func (s *sDownloads) mapResultToResource(result map[string]interface{}) *entity.Resource {
	return &entity.Resource{
		Id:       gconv.Int64(result["resource_id"]),
		Title:    gconv.String(result["resource_title"]),
		FileType: gconv.String(result["resource_type"]),
		Images:   gconv.String(result["resource_thumbnail"]),
	}
}

// getDownloadStatistics 获取下载统计
func (s *sDownloads) getDownloadStatistics(ctx context.Context, userId int64) (*sysout.DownloadStatsModel, error) {
	var result map[string]interface{}
	err := g.DB().Model("downloads").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Fields(`
			COUNT(*) as total_downloads,
			COALESCE(SUM(file_size), 0) as total_size,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0) as completed_downloads,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) as failed_downloads,
			COALESCE(SUM(CASE WHEN status IN ('pending', 'downloading') THEN 1 ELSE 0 END), 0) as active_downloads
		`).
		Scan(&result)
	if err != nil {
		return nil, err
	}

	return sysout.BuildDownloadStatsModel(
		gconv.Int64(result["total_downloads"]),
		gconv.Int64(result["total_size"]),
		gconv.Int64(result["completed_downloads"]),
		gconv.Int64(result["failed_downloads"]),
		gconv.Int64(result["active_downloads"]),
	), nil
}

// getDownloadStatsOverview 获取下载统计概览
func (s *sDownloads) getDownloadStatsOverview(ctx context.Context, userId int64) (*sysout.DownloadStatsOverviewModel, error) {
	var result map[string]interface{}
	err := g.DB().Model("downloads").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Fields(`
			COUNT(*) as total_downloads,
			COALESCE(SUM(file_size), 0) as total_size,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0) as completed_downloads,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) as failed_downloads,
			COALESCE(AVG(speed), 0) as average_speed,
			COALESCE(SUM(CASE WHEN completed_at IS NOT NULL AND started_at IS NOT NULL 
				THEN TIMESTAMPDIFF(SECOND, started_at, completed_at) ELSE 0 END), 0) as total_time
		`).
		Scan(&result)
	if err != nil {
		return nil, err
	}

	return sysout.BuildDownloadStatsOverviewModel(
		gconv.Int64(result["total_downloads"]),
		gconv.Int64(result["total_size"]),
		gconv.Int64(result["completed_downloads"]),
		gconv.Int64(result["failed_downloads"]),
		gconv.Int64(result["average_speed"]),
		gconv.Int64(result["total_time"]),
	), nil
}

// getDownloadRecentActivity 获取最近下载活动
func (s *sDownloads) getDownloadRecentActivity(ctx context.Context, userId int64, period string) ([]*sysout.DownloadActivityModel, error) {
	var days int
	switch period {
	case "day":
		days = 7
	case "week":
		days = 30
	case "month":
		days = 90
	case "year":
		days = 365
	default:
		days = 30
	}

	var results []map[string]interface{}
	err := g.DB().Model("downloads").
		Where("user_id = ? AND deleted_at IS NULL AND created_at >= ?", userId, gtime.Now().AddDate(0, 0, -days)).
		Fields("DATE(created_at) as date, COUNT(*) as downloads, COALESCE(SUM(file_size), 0) as size").
		Group("DATE(created_at)").
		Order("date DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	activities := make([]*sysout.DownloadActivityModel, 0, len(results))
	for _, result := range results {
		activity := &sysout.DownloadActivityModel{
			Date:      gconv.String(result["date"]),
			Downloads: gconv.Int64(result["downloads"]),
			Size:      gconv.Int64(result["size"]),
		}
		activities = append(activities, activity)
	}

	return activities, nil
}

// getDownloadTypeStats 获取下载类型统计
func (s *sDownloads) getDownloadTypeStats(ctx context.Context, userId int64) ([]*sysout.DownloadTypeStatsModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("downloads d").
		LeftJoin("resources r", "d.resource_id = r.id").
		Where("d.user_id = ? AND d.deleted_at IS NULL", userId).
		Fields("r.file_type as type, COUNT(*) as count, COALESCE(SUM(d.file_size), 0) as size").
		Group("r.file_type").
		Order("count DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	// 计算总数用于百分比计算
	var totalCount int64
	for _, result := range results {
		totalCount += gconv.Int64(result["count"])
	}

	// 类型名称映射
	typeNames := map[string]string{
		"video":    "视频教程",
		"software": "软件工具",
		"document": "技术文档",
		"code":     "代码资源",
	}

	stats := make([]*sysout.DownloadTypeStatsModel, 0, len(results))
	for _, result := range results {
		fileType := gconv.String(result["type"])
		count := gconv.Int64(result["count"])
		size := gconv.Int64(result["size"])
		percentage := float64(0)
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}

		typeName := typeNames[fileType]
		if typeName == "" {
			typeName = fileType
		}

		stat := &sysout.DownloadTypeStatsModel{
			Type:       fileType,
			Name:       typeName,
			Count:      count,
			Size:       size,
			Percentage: percentage,
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// getDownloadCategoryStats 获取下载分类统计
func (s *sDownloads) getDownloadCategoryStats(ctx context.Context, userId int64) ([]*sysout.DownloadCategoryStatsModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("downloads d").
		LeftJoin("resources r", "d.resource_id = r.id").
		LeftJoin("categories c", "r.category_id = c.id").
		Where("d.user_id = ? AND d.deleted_at IS NULL", userId).
		Fields("c.name as category, COUNT(*) as count, COALESCE(SUM(d.file_size), 0) as size").
		Group("c.id, c.name").
		Order("count DESC").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	stats := make([]*sysout.DownloadCategoryStatsModel, 0, len(results))
	for _, result := range results {
		stat := &sysout.DownloadCategoryStatsModel{
			Category: gconv.String(result["category"]),
			Count:    gconv.Int64(result["count"]),
			Size:     gconv.Int64(result["size"]),
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// getDownloadSpeedHistory 获取下载速度历史
func (s *sDownloads) getDownloadSpeedHistory(ctx context.Context, userId int64) ([]*sysout.DownloadSpeedModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("downloads").
		Where("user_id = ? AND deleted_at IS NULL AND speed > 0 AND updated_at >= ?",
			userId, gtime.Now().AddDate(0, 0, -7)).
		Fields("updated_at as timestamp, speed").
		Order("updated_at DESC").
		Limit(100).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	speeds := make([]*sysout.DownloadSpeedModel, 0, len(results))
	for _, result := range results {
		speed := &sysout.DownloadSpeedModel{
			Timestamp: gconv.GTime(result["timestamp"]).Format("2006-01-02T15:04:05Z"),
			Speed:     gconv.Int64(result["speed"]),
		}
		speeds = append(speeds, speed)
	}

	return speeds, nil
}
