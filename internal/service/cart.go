package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type ICart interface {
	// 购物车基础操作
	GetCartList(ctx context.Context) (res *sysout.CartListModel, err error)
	AddToCart(ctx context.Context, in *sysin.AddToCartInp) (res *sysout.CartItemModel, err error)
	UpdateCartItem(ctx context.Context, in *sysin.UpdateCartItemInp) (res *sysout.CartItemModel, err error)
	RemoveCartItem(ctx context.Context, in *sysin.RemoveCartItemInp) (err error)
	ClearCart(ctx context.Context) (err error)
}

var serviceCart ICart

func Cart() ICart {
	return serviceCart
}

func RegisterCart(i ICart) {
	serviceCart = i
}
