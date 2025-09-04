package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 添加到购物车输入
type AddToCartInp struct {
	ResourceId int `json:"resource_id" v:"required|min:1#资源ID不能为空" dc:"资源ID"`
	Quantity   int `json:"quantity" v:"min:1#数量不能小于1" dc:"数量"`
}

func (in *AddToCartInp) Filter(ctx g.Ctx) error {
	if in.Quantity <= 0 {
		in.Quantity = 1
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 更新购物车项输入
type UpdateCartItemInp struct {
	Id       int `json:"id" v:"required|min:1#购物车项ID不能为空" dc:"购物车项ID"`
	Quantity int `json:"quantity" v:"min:1#数量不能小于1" dc:"数量"`
}

func (in *UpdateCartItemInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 删除购物车项输入
type RemoveCartItemInp struct {
	Id int `json:"id" v:"required|min:1#购物车项ID不能为空" dc:"购物车项ID"`
}

func (in *RemoveCartItemInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}
