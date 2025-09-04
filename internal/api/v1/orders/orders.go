package orders

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 创建订单请求
type CreateOrderReq struct {
	g.Meta `path:"/orders" method:"post" summary:"创建订单" tags:"订单管理"`
	sysin.CreateOrderInp
}

type CreateOrderRes struct {
	*sysout.OrderModel
}

// 订单列表请求
type OrderListReq struct {
	g.Meta `path:"/orders" method:"get" summary:"获取订单列表" tags:"订单管理"`
	sysin.OrderListInp
}

type OrderListRes struct {
	*sysout.OrderListModel
}

// 订单详情请求
type OrderDetailReq struct {
	g.Meta `path:"/orders/{id}" method:"get" summary:"获取订单详情" tags:"订单管理"`
	sysin.OrderDetailInp
}

type OrderDetailRes struct {
	*sysout.OrderDetailModel
}

// 取消订单请求
type CancelOrderReq struct {
	g.Meta `path:"/orders/{id}/cancel" method:"put" summary:"取消订单" tags:"订单管理"`
	sysin.CancelOrderInp
}

type CancelOrderRes struct {
	Message string `json:"message"`
}

// 确认收货请求
type ConfirmOrderReq struct {
	g.Meta `path:"/orders/{id}/confirm" method:"put" summary:"确认收货" tags:"订单管理"`
	sysin.ConfirmOrderInp
}

type ConfirmOrderRes struct {
	Message string `json:"message"`
}
