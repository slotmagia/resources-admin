package api

import (
	cart "client-app/internal/api/v1/cart"
	"client-app/internal/service"
	"context"
)

// 购物车控制器
type cCart struct{}

func Cart() *cCart {
	return &cCart{}
}

// GetCartList 获取购物车列表
func (c *cCart) GetCartList(ctx context.Context, req *cart.CartListReq) (res *cart.CartListRes, err error) {
	out, err := service.Cart().GetCartList(ctx)
	if err != nil {
		return nil, err
	}

	return &cart.CartListRes{
		CartListModel: out,
	}, nil
}

// GetCartItems 获取购物车项列表（别名方法）
func (c *cCart) GetCartItems(ctx context.Context, req *cart.CartItemsReq) (res *cart.CartItemsRes, err error) {
	out, err := service.Cart().GetCartList(ctx)
	if err != nil {
		return nil, err
	}

	return &cart.CartItemsRes{
		CartListModel: out,
	}, nil
}

// AddToCart 添加到购物车
func (c *cCart) AddToCart(ctx context.Context, req *cart.AddToCartReq) (res *cart.AddToCartRes, err error) {
	out, err := service.Cart().AddToCart(ctx, &req.AddToCartInp)
	if err != nil {
		return nil, err
	}

	return &cart.AddToCartRes{
		CartItemModel: out,
	}, nil
}

// UpdateCartItem 更新购物车项
func (c *cCart) UpdateCartItem(ctx context.Context, req *cart.UpdateCartItemReq) (res *cart.UpdateCartItemRes, err error) {
	out, err := service.Cart().UpdateCartItem(ctx, &req.UpdateCartItemInp)
	if err != nil {
		return nil, err
	}

	return &cart.UpdateCartItemRes{
		CartItemModel: out,
	}, nil
}

// RemoveCartItem 删除购物车项
func (c *cCart) RemoveCartItem(ctx context.Context, req *cart.RemoveCartItemReq) (res *cart.RemoveCartItemRes, err error) {
	err = service.Cart().RemoveCartItem(ctx, &req.RemoveCartItemInp)
	if err != nil {
		return nil, err
	}

	return &cart.RemoveCartItemRes{
		Message: "删除成功",
	}, nil
}

// ClearCart 清空购物车
func (c *cCart) ClearCart(ctx context.Context, req *cart.ClearCartReq) (res *cart.ClearCartRes, err error) {
	err = service.Cart().ClearCart(ctx)
	if err != nil {
		return nil, err
	}

	return &cart.ClearCartRes{
		Message: "清空成功",
	}, nil
}
