package resources

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 资源列表请求
type ResourceListReq struct {
	g.Meta `path:"/resources" method:"get" summary:"获取资源列表" tags:"资源管理"`
	sysin.ResourceListInp
}

type ResourceListRes struct {
	*sysout.ResourceListModel
}

// 资源详情请求
type ResourceDetailReq struct {
	g.Meta `path:"/resources/{id}" method:"get" summary:"获取资源详情" tags:"资源管理"`
	sysin.ResourceDetailInp
}

type ResourceDetailRes struct {
	*sysout.ResourceDetailModel
}

// 资源搜索请求
type ResourceSearchReq struct {
	g.Meta `path:"/resources/search" method:"get" summary:"搜索资源" tags:"资源管理"`
	sysin.ResourceSearchInp
}

type ResourceSearchRes struct {
	*sysout.ResourceSearchModel
}

// 资源分类请求
type ResourceCategoriesReq struct {
	g.Meta `path:"/resources/categories" method:"get" summary:"获取资源分类" tags:"资源管理"`
}

type ResourceCategoriesRes struct {
	List []*sysout.CategoryModel `json:"list"`
}

// 热门资源请求
type PopularResourcesReq struct {
	g.Meta `path:"/resources/popular" method:"get" summary:"获取热门资源" tags:"资源管理"`
	sysin.PopularResourcesInp
}

type PopularResourcesRes struct {
	*sysout.ResourceListModel
}

// 评论相关接口已迁移到独立的评论系统 (/comments)

// 资源下载请求
type ResourceDownloadReq struct {
	g.Meta `path:"/resources/{id}/download" method:"post" summary:"下载资源" tags:"资源管理"`
	sysin.ResourceDownloadInp
}

type ResourceDownloadRes struct {
	DownloadUrl string `json:"download_url"`
	Message     string `json:"message"`
}
