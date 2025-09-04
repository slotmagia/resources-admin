package downloads

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 创建下载任务请求
type CreateDownloadReq struct {
	g.Meta `path:"/downloads" method:"post" summary:"创建下载任务" tags:"下载管理"`
	sysin.CreateDownloadInp
}

type CreateDownloadRes struct {
	Download *sysout.DownloadModel `json:"download"`
}

// 获取下载列表请求
type GetDownloadsReq struct {
	g.Meta `path:"/downloads" method:"get" summary:"获取下载列表" tags:"下载管理"`
	sysin.DownloadsListInp
}

type GetDownloadsRes struct {
	Items      []*sysout.DownloadModel    `json:"items"`
	Pagination *sysout.PaginationModel    `json:"pagination"`
	Statistics *sysout.DownloadStatsModel `json:"statistics"`
}

// 获取下载详情请求
type GetDownloadDetailReq struct {
	g.Meta `path:"/downloads/{downloadId}" method:"get" summary:"获取下载详情" tags:"下载管理"`
	sysin.GetDownloadDetailInp
}

type GetDownloadDetailRes struct {
	Download *sysout.DownloadDetailModel `json:"download"`
}

// 开始下载请求
type StartDownloadReq struct {
	g.Meta `path:"/downloads/{downloadId}/start" method:"post" summary:"开始下载" tags:"下载管理"`
	sysin.StartDownloadInp
}

type StartDownloadRes struct {
	Download *sysout.DownloadStatusModel `json:"download"`
}

// 暂停下载请求
type PauseDownloadReq struct {
	g.Meta `path:"/downloads/{downloadId}/pause" method:"post" summary:"暂停下载" tags:"下载管理"`
	sysin.PauseDownloadInp
}

type PauseDownloadRes struct {
	Download *sysout.DownloadStatusModel `json:"download"`
}

// 取消下载请求
type CancelDownloadReq struct {
	g.Meta `path:"/downloads/{downloadId}/cancel" method:"post" summary:"取消下载" tags:"下载管理"`
	sysin.CancelDownloadInp
}

type CancelDownloadRes struct {
	Message string `json:"message"`
}

// 重新下载请求
type RetryDownloadReq struct {
	g.Meta `path:"/downloads/{downloadId}/retry" method:"post" summary:"重新下载" tags:"下载管理"`
	sysin.RetryDownloadInp
}

type RetryDownloadRes struct {
	Download *sysout.DownloadStatusModel `json:"download"`
}

// 获取下载进度请求
type GetDownloadProgressReq struct {
	g.Meta `path:"/downloads/{downloadId}/progress" method:"get" summary:"获取下载进度" tags:"下载管理"`
	sysin.GetDownloadProgressInp
}

type GetDownloadProgressRes struct {
	Progress *sysout.DownloadProgressModel `json:"progress"`
}

// 批量下载请求
type BatchDownloadReq struct {
	g.Meta `path:"/downloads/batch" method:"post" summary:"批量下载" tags:"下载管理"`
	sysin.BatchDownloadInp
}

type BatchDownloadRes struct {
	BatchId   string                       `json:"batch_id"`
	Downloads []*sysout.BatchDownloadModel `json:"downloads"`
	Summary   *sysout.BatchSummaryModel    `json:"summary"`
}

// 获取下载统计请求
type GetDownloadStatsReq struct {
	g.Meta `path:"/downloads/stats" method:"get" summary:"获取下载统计" tags:"下载管理"`
	sysin.GetDownloadStatsInp
}

type GetDownloadStatsRes struct {
	Overview          *sysout.DownloadStatsOverviewModel   `json:"overview"`
	RecentActivity    []*sysout.DownloadActivityModel      `json:"recent_activity"`
	TypeBreakdown     []*sysout.DownloadTypeStatsModel     `json:"type_breakdown"`
	CategoryBreakdown []*sysout.DownloadCategoryStatsModel `json:"category_breakdown"`
	SpeedHistory      []*sysout.DownloadSpeedModel         `json:"speed_history"`
}

// 清理下载历史请求
type CleanupDownloadsReq struct {
	g.Meta `path:"/downloads/cleanup" method:"delete" summary:"清理下载历史" tags:"下载管理"`
	sysin.CleanupDownloadsInp
}

type CleanupDownloadsRes struct {
	CleanedCount int64 `json:"cleaned_count"`
	FreedSpace   int64 `json:"freed_space"`
}
