package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 订单实体
type Order struct {
	Id          int64       `json:"id" orm:"id,primary"`
	OrderNo     string      `json:"order_no" orm:"order_no"`
	UserId      int64       `json:"user_id" orm:"user_id"`
	TotalAmount float64     `json:"total_amount" orm:"total_amount"`
	Status      string      `json:"status" orm:"status"`
	Address     string      `json:"address" orm:"address"`
	Phone       string      `json:"phone" orm:"phone"`
	Remark      string      `json:"remark" orm:"remark"`
	CreatedAt   *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt   *gtime.Time `json:"updated_at" orm:"updated_at"`
	DeletedAt   *gtime.Time `json:"deleted_at" orm:"deleted_at"`
}

// 订单项实体
type OrderItem struct {
	Id         int64       `json:"id" orm:"id,primary"`
	OrderId    int64       `json:"order_id" orm:"order_id"`
	ResourceId int64       `json:"resource_id" orm:"resource_id"`
	Quantity   int         `json:"quantity" orm:"quantity"`
	Price      float64     `json:"price" orm:"price"`
	CreatedAt  *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt  *gtime.Time `json:"updated_at" orm:"updated_at"`
	DeletedAt  *gtime.Time `json:"deleted_at" orm:"deleted_at"`
}

// 订单时间线实体
type OrderTimeline struct {
	Id        int64       `json:"id" orm:"id,primary"`
	OrderId   int64       `json:"order_id" orm:"order_id"`
	Status    string      `json:"status" orm:"status"`
	Remark    string      `json:"remark" orm:"remark"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"`
}
