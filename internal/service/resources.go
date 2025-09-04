package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IResources interface {
	// 资源基础操作
	GetResourceList(ctx context.Context, in *sysin.ResourceListInp) (res *sysout.ResourceListModel, err error)
	GetResourceDetail(ctx context.Context, in *sysin.ResourceDetailInp) (res *sysout.ResourceDetailModel, err error)
	SearchResources(ctx context.Context, in *sysin.ResourceSearchInp) (res *sysout.ResourceSearchModel, err error)

	// 分类和热门
	GetResourceCategories(ctx context.Context) (res []*sysout.CategoryModel, err error)
	GetPopularResources(ctx context.Context, in *sysin.PopularResourcesInp) (res *sysout.ResourceListModel, err error)

	// 评论相关功能已迁移到独立的评论系统

	// 下载相关
	DownloadResource(ctx context.Context, in *sysin.ResourceDownloadInp) (downloadUrl string, err error)
}

var serviceResources IResources

func Resources() IResources {
	return serviceResources
}

func RegisterResources(i IResources) {
	serviceResources = i
}
