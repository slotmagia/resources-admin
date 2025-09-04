package sysout

import (
	"client-app/internal/model/entity"

	"github.com/gogf/gf/v2/os/gtime"
)

// 购物车项模型
type CartItemModel struct {
	Id         int64          `json:"id"`
	UserId     int64          `json:"user_id"`
	ResourceId int64          `json:"resource_id"`
	Resource   *ResourceModel `json:"resource"`
	Quantity   int            `json:"quantity"`
	Price      float64        `json:"price"`
	TotalPrice float64        `json:"total_price"`
	CreatedAt  *gtime.Time    `json:"created_at"`
	UpdatedAt  *gtime.Time    `json:"updated_at"`
}

// 购物车列表模型
type CartListModel struct {
	Items      []*CartItemModel `json:"items"`
	TotalCount int              `json:"total_count"`
	TotalPrice float64          `json:"total_price"`
}

// 转换实体到购物车项模型
func ConvertToCartItemModel(cartItem *entity.CartItem) *CartItemModel {
	if cartItem == nil {
		return nil
	}

	model := &CartItemModel{
		Id:         cartItem.Id,
		UserId:     cartItem.UserId,
		ResourceId: cartItem.ResourceId,
		Quantity:   cartItem.Quantity,
		Price:      cartItem.Price,
		TotalPrice: cartItem.Price * float64(cartItem.Quantity),
		CreatedAt:  cartItem.CreatedAt,
		UpdatedAt:  cartItem.UpdatedAt,
	}

	return model
}
