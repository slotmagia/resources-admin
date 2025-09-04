package sysin

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 创建下载任务输入
type CreateDownloadInp struct {
	ResourceId int64  `json:"resource_id" v:"required|min:1#资源ID不能为空|资源ID无效" dc:"资源ID"`
	Quality    string `json:"quality" v:"in:low,medium,high#下载质量无效" dc:"下载质量"`
}

func (in *CreateDownloadInp) Filter(ctx g.Ctx) error {
	if in.Quality == "" {
		in.Quality = "high" // 默认高质量
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 下载列表查询输入
type DownloadsListInp struct {
	Page         int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit        int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	Status       string `json:"status" v:"in:all,pending,downloading,paused,completed,failed,cancelled#状态无效" dc:"状态筛选"`
	ResourceType string `json:"resource_type" dc:"资源类型筛选"`
	StartDate    string `json:"start_date" v:"date#开始日期格式不正确" dc:"开始日期"`
	EndDate      string `json:"end_date" v:"date#结束日期格式不正确" dc:"结束日期"`
}

func (in *DownloadsListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.Status == "" {
		in.Status = "all"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 获取下载详情输入
type GetDownloadDetailInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
}

func (in *GetDownloadDetailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 开始下载输入
type StartDownloadInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
	ResumeFrom int64 `json:"resume_from" v:"min:0#断点续传位置无效" dc:"断点续传位置"`
}

func (in *StartDownloadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 暂停下载输入
type PauseDownloadInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
}

func (in *PauseDownloadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 取消下载输入
type CancelDownloadInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
}

func (in *CancelDownloadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 重新下载输入
type RetryDownloadInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
}

func (in *RetryDownloadInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 获取下载进度输入
type GetDownloadProgressInp struct {
	DownloadId int64 `json:"download_id" v:"required|min:1#下载ID不能为空|下载ID无效" dc:"下载任务ID"`
}

func (in *GetDownloadProgressInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 批量下载输入
type BatchDownloadInp struct {
	ResourceIds   []int64 `json:"resource_ids" v:"required|length:1,50#资源ID列表不能为空|资源数量在1-50之间" dc:"资源ID列表"`
	Quality       string  `json:"quality" v:"in:low,medium,high#下载质量无效" dc:"统一下载质量"`
	CreateArchive bool    `json:"create_archive" dc:"是否创建压缩包"`
}

func (in *BatchDownloadInp) Filter(ctx g.Ctx) error {
	if in.Quality == "" {
		in.Quality = "high" // 默认高质量
	}
	if len(in.ResourceIds) == 0 {
		return gerror.New("资源ID列表不能为空")
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 获取下载统计输入
type GetDownloadStatsInp struct {
	Period string `json:"period" v:"in:day,week,month,year#统计周期无效" dc:"统计周期"`
}

func (in *GetDownloadStatsInp) Filter(ctx g.Ctx) error {
	if in.Period == "" {
		in.Period = "month" // 默认月度统计
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 清理下载历史输入
type CleanupDownloadsInp struct {
	OlderThan int      `json:"older_than" v:"between:1,365#清理天数在1-365之间" dc:"清理多少天前的记录"`
	Status    []string `json:"status" v:"required#要清理的状态不能为空" dc:"要清理的状态"`
}

func (in *CleanupDownloadsInp) Filter(ctx g.Ctx) error {
	if in.OlderThan <= 0 {
		in.OlderThan = 30 // 默认30天
	}
	if len(in.Status) == 0 {
		in.Status = []string{"completed", "failed", "cancelled"} // 默认清理状态
	}

	// 验证状态值
	validStatus := map[string]bool{
		"pending":     true,
		"downloading": true,
		"paused":      true,
		"completed":   true,
		"failed":      true,
		"cancelled":   true,
	}

	for _, status := range in.Status {
		if !validStatus[status] {
			return gerror.Newf("无效的状态值: %s", status)
		}
	}

	return g.Validator().Data(in).Run(gctx.New())
}
