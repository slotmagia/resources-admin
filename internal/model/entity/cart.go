package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 购物车项实体
type CartItem struct {
	Id         int64       `json:"id" orm:"id,primary"`
	UserId     int64       `json:"user_id" orm:"user_id"`
	ResourceId int64       `json:"resource_id" orm:"resource_id"`
	Quantity   int         `json:"quantity" orm:"quantity"`
	Price      float64     `json:"price" orm:"price"`
	CreatedAt  *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt  *gtime.Time `json:"updated_at" orm:"updated_at"`
	DeletedAt  *gtime.Time `json:"deleted_at" orm:"deleted_at"`
}
