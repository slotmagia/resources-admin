// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"client-app/internal/consts"
	"client-app/internal/controller/api"
	"client-app/internal/service"
	"client-app/utility/simple"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Api 前台路由
func Api(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppApi), func(group *ghttp.RouterGroup) {
		// 不需要认证的公开接口
		group.Bind(
			api.Auth(),       // 认证接口（注册、登录等）
			api.Resources(),  // 资源浏览接口（公开）
			api.Categories(), // 分类管理接口（公开）
			api.Comments(),   // 评论系统接口（部分公开）
			api.Search(),     // 搜索服务接口（部分公开）
		)

		// 需要认证的受保护接口
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(
			api.Users(),     // 用户管理接口
			api.Cart(),      // 购物车接口（待实现）
			api.Orders(),    // 订单接口
			api.Favorites(), // 收藏夹接口
			api.Downloads(), // 下载管理接口
			// api.Upload(),        // 文件上传接口（暂时注释）
			api.Notifications(), // 通知系统接口
			api.Analytics(),     // 统计分析接口
		)
	})
}
