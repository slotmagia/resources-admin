package api

import (
	orders "client-app/internal/api/v1/orders"
	"client-app/internal/service"
	"context"
)

// 订单控制器
type cOrders struct{}

func Orders() *cOrders {
	return &cOrders{}
}

// CreateOrder 创建订单
func (c *cOrders) CreateOrder(ctx context.Context, req *orders.CreateOrderReq) (res *orders.CreateOrderRes, err error) {
	out, err := service.Orders().CreateOrder(ctx, &req.CreateOrderInp)
	if err != nil {
		return nil, err
	}

	return &orders.CreateOrderRes{
		OrderModel: out,
	}, nil
}

// GetOrderList 获取订单列表
func (c *cOrders) GetOrderList(ctx context.Context, req *orders.OrderListReq) (res *orders.OrderListRes, err error) {
	out, err := service.Orders().GetOrderList(ctx, &req.OrderListInp)
	if err != nil {
		return nil, err
	}

	return &orders.OrderListRes{
		OrderListModel: out,
	}, nil
}

// GetOrderDetail 获取订单详情
func (c *cOrders) GetOrderDetail(ctx context.Context, req *orders.OrderDetailReq) (res *orders.OrderDetailRes, err error) {
	out, err := service.Orders().GetOrderDetail(ctx, &req.OrderDetailInp)
	if err != nil {
		return nil, err
	}

	return &orders.OrderDetailRes{
		OrderDetailModel: out,
	}, nil
}

// CancelOrder 取消订单
func (c *cOrders) CancelOrder(ctx context.Context, req *orders.CancelOrderReq) (res *orders.CancelOrderRes, err error) {
	err = service.Orders().CancelOrder(ctx, &req.CancelOrderInp)
	if err != nil {
		return nil, err
	}

	return &orders.CancelOrderRes{
		Message: "订单取消成功",
	}, nil
}

// ConfirmOrder 确认收货
func (c *cOrders) ConfirmOrder(ctx context.Context, req *orders.ConfirmOrderReq) (res *orders.ConfirmOrderRes, err error) {
	err = service.Orders().ConfirmOrder(ctx, &req.ConfirmOrderInp)
	if err != nil {
		return nil, err
	}

	return &orders.ConfirmOrderRes{
		Message: "确认收货成功",
	}, nil
}
