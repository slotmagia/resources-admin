package sysout

import (
	"client-app/internal/model/entity"

	"github.com/gogf/gf/v2/os/gtime"
)

// 订单模型
type OrderModel struct {
	Id          int64             `json:"id"`
	OrderNo     string            `json:"order_no"`
	UserId      int64             `json:"user_id"`
	TotalAmount float64           `json:"total_amount"`
	Status      string            `json:"status"`
	StatusText  string            `json:"status_text"`
	Address     string            `json:"address"`
	Phone       string            `json:"phone"`
	Remark      string            `json:"remark"`
	CreatedAt   *gtime.Time       `json:"created_at"`
	UpdatedAt   *gtime.Time       `json:"updated_at"`
	Items       []*OrderItemModel `json:"items,omitempty"`
}

// 订单项模型
type OrderItemModel struct {
	Id         int64          `json:"id"`
	OrderId    int64          `json:"order_id"`
	ResourceId int64          `json:"resource_id"`
	Resource   *ResourceModel `json:"resource"`
	Quantity   int            `json:"quantity"`
	Price      float64        `json:"price"`
	TotalPrice float64        `json:"total_price"`
}

// 订单列表模型
type OrderListModel struct {
	List  []*OrderModel `json:"list"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
}

// 订单详情模型
type OrderDetailModel struct {
	*OrderModel
	Timeline []*OrderTimelineModel `json:"timeline"`
}

// 订单时间线模型
type OrderTimelineModel struct {
	Status     string      `json:"status"`
	StatusText string      `json:"status_text"`
	Remark     string      `json:"remark"`
	CreatedAt  *gtime.Time `json:"created_at"`
}

// 转换实体到订单模型
func ConvertToOrderModel(order *entity.Order) *OrderModel {
	if order == nil {
		return nil
	}

	return &OrderModel{
		Id:          order.Id,
		OrderNo:     order.OrderNo,
		UserId:      order.UserId,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
		StatusText:  getOrderStatusText(order.Status),
		Address:     order.Address,
		Phone:       order.Phone,
		Remark:      order.Remark,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}
}

// 获取订单状态文本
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
