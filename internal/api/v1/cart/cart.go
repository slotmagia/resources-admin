package cart

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取购物车请求
type CartListReq struct {
	g.Meta `path:"/cart" method:"get" summary:"获取购物车列表" tags:"购物车"`
}

// 获取购物车项请求（别名路由）
type CartItemsReq struct {
	g.Meta `path:"/cart/items" method:"get" summary:"获取购物车项列表" tags:"购物车"`
}

type CartItemsRes struct {
	*sysout.CartListModel
}

type CartListRes struct {
	*sysout.CartListModel
}

// 添加到购物车请求
type AddToCartReq struct {
	g.Meta `path:"/cart" method:"post" summary:"添加到购物车" tags:"购物车"`
	sysin.AddToCartInp
}

type AddToCartRes struct {
	*sysout.CartItemModel
}

// 更新购物车项请求
type UpdateCartItemReq struct {
	g.Meta `path:"/cart/{id}" method:"put" summary:"更新购物车项" tags:"购物车"`
	sysin.UpdateCartItemInp
}

type UpdateCartItemRes struct {
	*sysout.CartItemModel
}

// 删除购物车项请求
type RemoveCartItemReq struct {
	g.Meta `path:"/cart/{id}" method:"delete" summary:"删除购物车项" tags:"购物车"`
	sysin.RemoveCartItemInp
}

type RemoveCartItemRes struct {
	Message string `json:"message"`
}

// 清空购物车请求
type ClearCartReq struct {
	g.Meta `path:"/cart/clear" method:"delete" summary:"清空购物车" tags:"购物车"`
}

type ClearCartRes struct {
	Message string `json:"message"`
}
