package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sOrders struct{}

func init() {
	service.RegisterOrders(NewOrders())
}

func NewOrders() *sOrders {
	return &sOrders{}
}

// CreateOrder 创建订单
func (s *sOrders) CreateOrder(ctx context.Context, in *sysin.CreateOrderInp) (*sysout.OrderModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 开始事务
	var result *sysout.OrderModel
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 查询购物车项
		var cartItems []*entity.CartItem
		err := tx.Model("cart_items").
			Where("id IN (?) AND user_id = ? AND deleted_at IS NULL", in.CartItemIds, userId).
			Scan(&cartItems)
		if err != nil {
			return gerror.Newf("查询购物车项失败: %v", err)
		}
		if len(cartItems) == 0 {
			return gerror.New("购物车项不存在")
		}

		// 计算总金额
		totalAmount := 0.0
		for _, item := range cartItems {
			// 查询资源价格
			var resource *entity.Resource
			err = tx.Model("resources").Where("id = ?", item.ResourceId).Scan(&resource)
			if err != nil || resource == nil {
				return gerror.Newf("资源不存在: %d", item.ResourceId)
			}
			totalAmount += resource.Price * float64(item.Quantity)
		}

		// 生成订单号
		orderNo := fmt.Sprintf("ORD%d%d", userId, time.Now().Unix())

		// 创建订单
		order := &entity.Order{
			OrderNo:     orderNo,
			UserId:      userId,
			TotalAmount: totalAmount,
			Status:      "pending",
			Address:     in.Address,
			Phone:       in.Phone,
			Remark:      in.Remark,
		}

		insertResult, err := tx.Model("orders").Data(order).Insert()
		if err != nil {
			return gerror.Newf("创建订单失败: %v", err)
		}

		orderId, _ := insertResult.LastInsertId()
		order.Id = orderId

		// 创建订单项
		for _, cartItem := range cartItems {
			var resource *entity.Resource
			tx.Model("resources").Where("id = ?", cartItem.ResourceId).Scan(&resource)

			orderItem := &entity.OrderItem{
				OrderId:    order.Id,
				ResourceId: cartItem.ResourceId,
				Quantity:   cartItem.Quantity,
				Price:      resource.Price,
			}

			_, err = tx.Model("order_items").Data(orderItem).Insert()
			if err != nil {
				return gerror.Newf("创建订单项失败: %v", err)
			}
		}

		// 创建订单时间线
		timeline := &entity.OrderTimeline{
			OrderId: order.Id,
			Status:  "pending",
			Remark:  "订单创建成功",
		}
		tx.Model("order_timeline").Data(timeline).Insert()

		// 删除购物车项
		_, err = tx.Model("cart_items").
			Where("id IN (?)", in.CartItemIds).
			Data(g.Map{
				"deleted_at": gtime.Now(),
			}).
			Update()
		if err != nil {
			return gerror.Newf("清理购物车失败: %v", err)
		}

		result = sysout.ConvertToOrderModel(order)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetOrderList 获取订单列表
func (s *sOrders) GetOrderList(ctx context.Context, in *sysin.OrderListInp) (*sysout.OrderListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 构建查询条件
	db := g.DB().Model("orders").Where("user_id = ? AND deleted_at IS NULL", userId)

	// 状态筛选
	if in.Status != "" {
		db = db.Where("status = ?", in.Status)
	}

	// 分页查询
	total, err := db.Count()
	if err != nil {
		return nil, gerror.Newf("查询订单总数失败: %v", err)
	}

	var orders []*entity.Order
	err = db.Order("created_at DESC").Page(in.Page, in.PageSize).Scan(&orders)
	if err != nil {
		return nil, gerror.Newf("查询订单列表失败: %v", err)
	}

	// 转换为输出模型
	list := make([]*sysout.OrderModel, len(orders))
	for i, order := range orders {
		list[i] = sysout.ConvertToOrderModel(order)
	}

	return &sysout.OrderListModel{
		List:  list,
		Total: total,
		Page:  in.Page,
		Size:  in.PageSize,
	}, nil
}

// GetOrderDetail 获取订单详情
func (s *sOrders) GetOrderDetail(ctx context.Context, in *sysin.OrderDetailInp) (*sysout.OrderDetailModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	currentUser := service.Middleware().GetCurrentUser(ctx)
	if currentUser == nil {
		return nil, gerror.New("用户未登录")
	}
	userId := currentUser.Id

	// 查询订单
	var order *entity.Order
	err := g.DB().Model("orders").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.Id, userId).
		Scan(&order)
	if err != nil {
		return nil, gerror.Newf("查询订单失败: %v", err)
	}
	if order == nil {
		return nil, gerror.New("订单不存在")
	}

	// 查询订单项
	var orderItems []*entity.OrderItem
	err = g.DB().Model("order_items").
		Where("order_id = ? AND deleted_at IS NULL", order.Id).
		Scan(&orderItems)
	if err != nil {
		return nil, gerror.Newf("查询订单项失败: %v", err)
	}

	// 转换订单项并加载资源信息
	items := make([]*sysout.OrderItemModel, len(orderItems))
	for i, item := range orderItems {
		items[i] = &sysout.OrderItemModel{
			Id:         item.Id,
			OrderId:    item.OrderId,
			ResourceId: item.ResourceId,
			Quantity:   item.Quantity,
			Price:      item.Price,
			TotalPrice: item.Price * float64(item.Quantity),
		}

		// 查询资源信息
		var resource *entity.Resource
		err = g.DB().Model("resources").Where("id = ?", item.ResourceId).Scan(&resource)
		if err == nil && resource != nil {
			items[i].Resource = sysout.ConvertToResourceModel(resource)
		}
	}

	// 查询订单时间线
	var timelines []*entity.OrderTimeline
	err = g.DB().Model("order_timeline").
		Where("order_id = ?", order.Id).
		Order("created_at ASC").
		Scan(&timelines)
	if err != nil {
		return nil, gerror.Newf("查询订单时间线失败: %v", err)
	}

	timelineModels := make([]*sysout.OrderTimelineModel, len(timelines))
	for i, timeline := range timelines {
		timelineModels[i] = &sysout.OrderTimelineModel{
			Status:     timeline.Status,
			StatusText: getOrderStatusText(timeline.Status),
			Remark:     timeline.Remark,
			CreatedAt:  timeline.CreatedAt,
		}
	}

	// 构建详情模型
	detail := &sysout.OrderDetailModel{
		OrderModel: sysout.ConvertToOrderModel(order),
		Timeline:   timelineModels,
	}
	detail.Items = items

	return detail, nil
}

// CancelOrder 取消订单
func (s *sOrders) CancelOrder(ctx context.Context, in *sysin.CancelOrderInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 开始事务
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 查询订单
		var order *entity.Order
		err := tx.Model("orders").
			Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.Id, userId).
			Scan(&order)
		if err != nil {
			return gerror.Newf("查询订单失败: %v", err)
		}
		if order == nil {
			return gerror.New("订单不存在")
		}

		// 检查订单状态
		if order.Status != "pending" {
			return gerror.New("订单状态不允许取消")
		}

		// 更新订单状态
		_, err = tx.Model("orders").
			Where("id = ?", in.Id).
			Data(g.Map{
				"status": "cancelled",
			}).
			Update()
		if err != nil {
			return gerror.Newf("取消订单失败: %v", err)
		}

		// 添加时间线记录
		timeline := &entity.OrderTimeline{
			OrderId: int64(in.Id),
			Status:  "cancelled",
			Remark:  in.Reason,
		}
		_, err = tx.Model("order_timeline").Data(timeline).Insert()
		if err != nil {
			return gerror.Newf("添加时间线记录失败: %v", err)
		}

		return nil
	})
}

// ConfirmOrder 确认收货
func (s *sOrders) ConfirmOrder(ctx context.Context, in *sysin.ConfirmOrderInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 开始事务
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 查询订单
		var order *entity.Order
		err := tx.Model("orders").
			Where("id = ? AND user_id = ? AND deleted_at IS NULL", in.Id, userId).
			Scan(&order)
		if err != nil {
			return gerror.Newf("查询订单失败: %v", err)
		}
		if order == nil {
			return gerror.New("订单不存在")
		}

		// 检查订单状态
		if order.Status != "shipping" {
			return gerror.New("订单状态不允许确认收货")
		}

		// 更新订单状态
		_, err = tx.Model("orders").
			Where("id = ?", in.Id).
			Data(g.Map{
				"status": "completed",
			}).
			Update()
		if err != nil {
			return gerror.Newf("确认收货失败: %v", err)
		}

		// 添加时间线记录
		timeline := &entity.OrderTimeline{
			OrderId: int64(in.Id),
			Status:  "completed",
			Remark:  "用户确认收货",
		}
		_, err = tx.Model("order_timeline").Data(timeline).Insert()
		if err != nil {
			return gerror.Newf("添加时间线记录失败: %v", err)
		}

		return nil
	})
}

// getOrderStatusText 获取订单状态文本
func getOrderStatusText(status string) string {
	statusMap := map[string]string{
		"pending":   "待付款",
		"paid":      "已付款",
		"shipping":  "配送中",
		"completed": "已完成",
		"cancelled": "已取消",
	}

	if text, ok := statusMap[status]; ok {
		return text
	}
	return "未知状态"
}
