package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 创建订单输入
type CreateOrderInp struct {
	CartItemIds []int  `json:"cart_item_ids" v:"required#购物车项ID不能为空" dc:"购物车项ID列表"`
	Address     string `json:"address" v:"required|length:1,200#地址不能为空且长度不能超过200字符" dc:"收货地址"`
	Phone       string `json:"phone" v:"required|phone#手机号不能为空且格式不正确" dc:"联系电话"`
	Remark      string `json:"remark" v:"length:0,100#备注长度不能超过100字符" dc:"订单备注"`
}

func (in *CreateOrderInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 订单列表输入
type OrderListInp struct {
	Page     int    `json:"page" dc:"页码"`
	PageSize int    `json:"page_size" dc:"每页数量"`
	Status   string `json:"status" dc:"订单状态"`
}

func (in *OrderListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 10
	}
	return nil
}

// 订单详情输入
type OrderDetailInp struct {
	Id int `json:"id" v:"required|min:1#订单ID不能为空" dc:"订单ID"`
}

func (in *OrderDetailInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 取消订单输入
type CancelOrderInp struct {
	Id     int    `json:"id" v:"required|min:1#订单ID不能为空" dc:"订单ID"`
	Reason string `json:"reason" v:"required|length:1,100#取消原因不能为空且长度不能超过100字符" dc:"取消原因"`
}

func (in *CancelOrderInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 确认收货输入
type ConfirmOrderInp struct {
	Id int `json:"id" v:"required|min:1#订单ID不能为空" dc:"订单ID"`
}

func (in *ConfirmOrderInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
