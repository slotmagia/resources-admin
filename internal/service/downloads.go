package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IDownloads interface {
	// 下载基础功能
	CreateDownload(ctx context.Context, in *sysin.CreateDownloadInp) (download *sysout.DownloadModel, err error)
	GetDownloads(ctx context.Context, in *sysin.DownloadsListInp) (items []*sysout.DownloadModel, pagination *sysout.PaginationModel, statistics *sysout.DownloadStatsModel, err error)
	GetDownloadDetail(ctx context.Context, in *sysin.GetDownloadDetailInp) (download *sysout.DownloadDetailModel, err error)

	// 下载控制
	StartDownload(ctx context.Context, in *sysin.StartDownloadInp) (download *sysout.DownloadStatusModel, err error)
	PauseDownload(ctx context.Context, in *sysin.PauseDownloadInp) (download *sysout.DownloadStatusModel, err error)
	CancelDownload(ctx context.Context, in *sysin.CancelDownloadInp) (err error)
	RetryDownload(ctx context.Context, in *sysin.RetryDownloadInp) (download *sysout.DownloadStatusModel, err error)

	// 下载进度和状态
	GetDownloadProgress(ctx context.Context, in *sysin.GetDownloadProgressInp) (progress *sysout.DownloadProgressModel, err error)

	// 批量下载
	BatchDownload(ctx context.Context, in *sysin.BatchDownloadInp) (batchId string, downloads []*sysout.BatchDownloadModel, summary *sysout.BatchSummaryModel, err error)

	// 统计和管理
	GetDownloadStats(ctx context.Context, in *sysin.GetDownloadStatsInp) (overview *sysout.DownloadStatsOverviewModel, recentActivity []*sysout.DownloadActivityModel, typeBreakdown []*sysout.DownloadTypeStatsModel, categoryBreakdown []*sysout.DownloadCategoryStatsModel, speedHistory []*sysout.DownloadSpeedModel, err error)
	CleanupDownloads(ctx context.Context, in *sysin.CleanupDownloadsInp) (cleanedCount int64, freedSpace int64, err error)
}

var serviceDownloads IDownloads

func Downloads() IDownloads {
	return serviceDownloads
}

func RegisterDownloads(i IDownloads) {
	serviceDownloads = i
}
