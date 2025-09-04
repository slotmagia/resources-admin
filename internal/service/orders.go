package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IOrders interface {
	// 订单基础操作
	CreateOrder(ctx context.Context, in *sysin.CreateOrderInp) (res *sysout.OrderModel, err error)
	GetOrderList(ctx context.Context, in *sysin.OrderListInp) (res *sysout.OrderListModel, err error)
	GetOrderDetail(ctx context.Context, in *sysin.OrderDetailInp) (res *sysout.OrderDetailModel, err error)
	CancelOrder(ctx context.Context, in *sysin.CancelOrderInp) (err error)
	ConfirmOrder(ctx context.Context, in *sysin.ConfirmOrderInp) (err error)
}

var serviceOrders IOrders

func Orders() IOrders {
	return serviceOrders
}

func RegisterOrders(i IOrders) {
	serviceOrders = i
}
