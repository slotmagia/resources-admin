package upload

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取上传配置请求
type ConfigReq struct {
	g.Meta `path:"/upload/config" method:"get" summary:"获取上传配置" tags:"文件上传"`
}

type ConfigRes struct {
	Config *sysout.UploadConfigModel `json:"config"`
}

// 初始化上传请求
type InitReq struct {
	g.Meta `path:"/upload/init" method:"post" summary:"初始化上传" tags:"文件上传"`
	sysin.InitUploadInp
}

type InitRes struct {
	Upload  *sysout.UploadModel `json:"upload"`
	Message string              `json:"message"`
}

// 上传文件分块请求
type ChunkReq struct {
	g.Meta     `path:"/upload/chunk/{uploadId}/{chunkIndex}" method:"post" summary:"上传文件分块" tags:"文件上传"`
	UploadId   string `json:"upload_id" v:"required#上传任务ID不能为空" dc:"上传任务ID"`
	ChunkIndex int    `json:"chunk_index" v:"required|min:0#分块索引不能为空|分块索引不能小于0" dc:"分块索引"`
	sysin.ChunkUploadInp
}

type ChunkRes struct {
	UploadId   string                      `json:"upload_id"`
	ChunkIndex int                         `json:"chunk_index"`
	ChunkSize  int64                       `json:"chunk_size"`
	Uploaded   bool                        `json:"uploaded"`
	Progress   *sysout.UploadProgressModel `json:"progress"`
}

// 完成上传请求
type CompleteReq struct {
	g.Meta   `path:"/upload/complete/{uploadId}" method:"post" summary:"完成上传" tags:"文件上传"`
	UploadId string `json:"upload_id" v:"required#上传任务ID不能为空" dc:"上传任务ID"`
	sysin.CompleteUploadInp
}

type CompleteRes struct {
	File    *sysout.UploadedFileModel `json:"file"`
	Message string                    `json:"message"`
}

// 获取上传进度请求
type ProgressReq struct {
	g.Meta   `path:"/upload/progress/{uploadId}" method:"get" summary:"获取上传进度" tags:"文件上传"`
	UploadId string `json:"upload_id" v:"required#上传任务ID不能为空" dc:"上传任务ID"`
}

type ProgressRes struct {
	Progress *sysout.UploadProgressModel `json:"progress"`
}
