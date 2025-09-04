package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 资源实体
type Resource struct {
	Id            int64       `json:"id" orm:"id,primary"`
	Title         string      `json:"title" orm:"title"`
	Description   string      `json:"description" orm:"description"`
	Content       string      `json:"content" orm:"content"`
	CategoryId    int64       `json:"category_id" orm:"category_id"`
	UserId        int64       `json:"user_id" orm:"user_id"`
	Price         float64     `json:"price" orm:"price"`
	OriginalPrice float64     `json:"original_price" orm:"original_price"`
	Downloads     int         `json:"downloads" orm:"downloads"`
	Views         int         `json:"views" orm:"views"`
	Rating        float64     `json:"rating" orm:"rating"`
	RatingCount   int         `json:"rating_count" orm:"rating_count"`
	FileUrl       string      `json:"file_url" orm:"file_url"`
	FileSize      string      `json:"file_size" orm:"file_size"`
	FileType      string      `json:"file_type" orm:"file_type"`
	Tags          string      `json:"tags" orm:"tags"`
	Images        string      `json:"images" orm:"images"`
	Status        int         `json:"status" orm:"status"`
	CreatedAt     *gtime.Time `json:"created_at" orm:"created_at"`
	UpdatedAt     *gtime.Time `json:"updated_at" orm:"updated_at"`
	DeletedAt     *gtime.Time `json:"deleted_at" orm:"deleted_at"`
}

// Category 已移至 categories.go

// Comment 评论实体已移至 comments.go
