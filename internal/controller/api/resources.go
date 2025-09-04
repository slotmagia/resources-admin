package api

import (
	resources "client-app/internal/api/v1/resources"
	"client-app/internal/service"
	"context"
)

// 资源控制器
type cResources struct{}

func Resources() *cResources {
	return &cResources{}
}

// GetResourceList 获取资源列表
func (c *cResources) GetResourceList(ctx context.Context, req *resources.ResourceListReq) (res *resources.ResourceListRes, err error) {
	out, err := service.Resources().GetResourceList(ctx, &req.ResourceListInp)
	if err != nil {
		return nil, err
	}

	return &resources.ResourceListRes{
		ResourceListModel: out,
	}, nil
}

// GetResourceDetail 获取资源详情
func (c *cResources) GetResourceDetail(ctx context.Context, req *resources.ResourceDetailReq) (res *resources.ResourceDetailRes, err error) {
	out, err := service.Resources().GetResourceDetail(ctx, &req.ResourceDetailInp)
	if err != nil {
		return nil, err
	}

	return &resources.ResourceDetailRes{
		ResourceDetailModel: out,
	}, nil
}

// SearchResources 搜索资源
func (c *cResources) SearchResources(ctx context.Context, req *resources.ResourceSearchReq) (res *resources.ResourceSearchRes, err error) {
	out, err := service.Resources().SearchResources(ctx, &req.ResourceSearchInp)
	if err != nil {
		return nil, err
	}

	return &resources.ResourceSearchRes{
		ResourceSearchModel: out,
	}, nil
}

// GetResourceCategories 获取资源分类
func (c *cResources) GetResourceCategories(ctx context.Context, req *resources.ResourceCategoriesReq) (res *resources.ResourceCategoriesRes, err error) {
	out, err := service.Resources().GetResourceCategories(ctx)
	if err != nil {
		return nil, err
	}

	return &resources.ResourceCategoriesRes{
		List: out,
	}, nil
}

// GetPopularResources 获取热门资源
func (c *cResources) GetPopularResources(ctx context.Context, req *resources.PopularResourcesReq) (res *resources.PopularResourcesRes, err error) {
	out, err := service.Resources().GetPopularResources(ctx, &req.PopularResourcesInp)
	if err != nil {
		return nil, err
	}

	return &resources.PopularResourcesRes{
		ResourceListModel: out,
	}, nil
}

// 评论相关方法已迁移到独立的评论系统控制器

// DownloadResource 下载资源
func (c *cResources) DownloadResource(ctx context.Context, req *resources.ResourceDownloadReq) (res *resources.ResourceDownloadRes, err error) {
	downloadUrl, err := service.Resources().DownloadResource(ctx, &req.ResourceDownloadInp)
	if err != nil {
		return nil, err
	}

	return &resources.ResourceDownloadRes{
		DownloadUrl: downloadUrl,
		Message:     "下载链接生成成功",
	}, nil
}
