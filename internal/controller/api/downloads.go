package api

import (
	downloads "client-app/internal/api/v1/downloads"
	"client-app/internal/service"
	"context"
)

// 下载管理控制器
type cDownloads struct{}

func Downloads() *cDownloads {
	return &cDownloads{}
}

// CreateDownload 创建下载任务
func (c *cDownloads) CreateDownload(ctx context.Context, req *downloads.CreateDownloadReq) (res *downloads.CreateDownloadRes, err error) {
	download, err := service.Downloads().CreateDownload(ctx, &req.CreateDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.CreateDownloadRes{
		Download: download,
	}, nil
}

// GetDownloads 获取下载列表
func (c *cDownloads) GetDownloads(ctx context.Context, req *downloads.GetDownloadsReq) (res *downloads.GetDownloadsRes, err error) {
	items, pagination, statistics, err := service.Downloads().GetDownloads(ctx, &req.DownloadsListInp)
	if err != nil {
		return nil, err
	}

	return &downloads.GetDownloadsRes{
		Items:      items,
		Pagination: pagination,
		Statistics: statistics,
	}, nil
}

// GetDownloadDetail 获取下载详情
func (c *cDownloads) GetDownloadDetail(ctx context.Context, req *downloads.GetDownloadDetailReq) (res *downloads.GetDownloadDetailRes, err error) {
	download, err := service.Downloads().GetDownloadDetail(ctx, &req.GetDownloadDetailInp)
	if err != nil {
		return nil, err
	}

	return &downloads.GetDownloadDetailRes{
		Download: download,
	}, nil
}

// StartDownload 开始下载
func (c *cDownloads) StartDownload(ctx context.Context, req *downloads.StartDownloadReq) (res *downloads.StartDownloadRes, err error) {
	download, err := service.Downloads().StartDownload(ctx, &req.StartDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.StartDownloadRes{
		Download: download,
	}, nil
}

// PauseDownload 暂停下载
func (c *cDownloads) PauseDownload(ctx context.Context, req *downloads.PauseDownloadReq) (res *downloads.PauseDownloadRes, err error) {
	download, err := service.Downloads().PauseDownload(ctx, &req.PauseDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.PauseDownloadRes{
		Download: download,
	}, nil
}

// CancelDownload 取消下载
func (c *cDownloads) CancelDownload(ctx context.Context, req *downloads.CancelDownloadReq) (res *downloads.CancelDownloadRes, err error) {
	err = service.Downloads().CancelDownload(ctx, &req.CancelDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.CancelDownloadRes{
		Message: "下载已取消",
	}, nil
}

// RetryDownload 重新下载
func (c *cDownloads) RetryDownload(ctx context.Context, req *downloads.RetryDownloadReq) (res *downloads.RetryDownloadRes, err error) {
	download, err := service.Downloads().RetryDownload(ctx, &req.RetryDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.RetryDownloadRes{
		Download: download,
	}, nil
}

// GetDownloadProgress 获取下载进度
func (c *cDownloads) GetDownloadProgress(ctx context.Context, req *downloads.GetDownloadProgressReq) (res *downloads.GetDownloadProgressRes, err error) {
	progress, err := service.Downloads().GetDownloadProgress(ctx, &req.GetDownloadProgressInp)
	if err != nil {
		return nil, err
	}

	return &downloads.GetDownloadProgressRes{
		Progress: progress,
	}, nil
}

// BatchDownload 批量下载
func (c *cDownloads) BatchDownload(ctx context.Context, req *downloads.BatchDownloadReq) (res *downloads.BatchDownloadRes, err error) {
	batchId, downloadList, summary, err := service.Downloads().BatchDownload(ctx, &req.BatchDownloadInp)
	if err != nil {
		return nil, err
	}

	return &downloads.BatchDownloadRes{
		BatchId:   batchId,
		Downloads: downloadList,
		Summary:   summary,
	}, nil
}

// GetDownloadStats 获取下载统计
func (c *cDownloads) GetDownloadStats(ctx context.Context, req *downloads.GetDownloadStatsReq) (res *downloads.GetDownloadStatsRes, err error) {
	overview, recentActivity, typeBreakdown, categoryBreakdown, speedHistory, err := service.Downloads().GetDownloadStats(ctx, &req.GetDownloadStatsInp)
	if err != nil {
		return nil, err
	}

	return &downloads.GetDownloadStatsRes{
		Overview:          overview,
		RecentActivity:    recentActivity,
		TypeBreakdown:     typeBreakdown,
		CategoryBreakdown: categoryBreakdown,
		SpeedHistory:      speedHistory,
	}, nil
}

// CleanupDownloads 清理下载历史
func (c *cDownloads) CleanupDownloads(ctx context.Context, req *downloads.CleanupDownloadsReq) (res *downloads.CleanupDownloadsRes, err error) {
	cleanedCount, freedSpace, err := service.Downloads().CleanupDownloads(ctx, &req.CleanupDownloadsInp)
	if err != nil {
		return nil, err
	}

	return &downloads.CleanupDownloadsRes{
		CleanedCount: cleanedCount,
		FreedSpace:   freedSpace,
	}, nil
}
