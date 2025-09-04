package sysout

import (
	"client-app/internal/model/entity"
)

// CommentModel 评论模型
type CommentModel struct {
	Id           int64               `json:"id"`
	ResourceId   int64               `json:"resource_id"`
	Content      string              `json:"content"`
	Rating       *int                `json:"rating,omitempty"`
	Author       *CommentAuthorModel `json:"author"`
	CreatedAt    string              `json:"created_at"`
	UpdatedAt    string              `json:"updated_at,omitempty"`
	Edited       bool                `json:"edited,omitempty"`
	Likes        int64               `json:"likes"`
	Dislikes     int64               `json:"dislikes"`
	Liked        bool                `json:"liked"`
	Disliked     bool                `json:"disliked"`
	Helpful      bool                `json:"helpful"`
	HelpfulCount int64               `json:"helpful_count,omitempty"`
	ParentId     *int64              `json:"parent_id,omitempty"`
	Replies      []*CommentModel     `json:"replies,omitempty"`
	ReplyCount   int64               `json:"reply_count"`
	CanEdit      bool                `json:"can_edit"`
	CanDelete    bool                `json:"can_delete"`
	Reported     bool                `json:"reported"`
	Status       string              `json:"status,omitempty"`
}

// CommentAuthorModel 评论作者模型
type CommentAuthorModel struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar,omitempty"`
	Level    int    `json:"level"`
	Verified bool   `json:"verified"`
	VipLevel string `json:"vip_level"`
}

// CommentSummaryModel 评论汇总模型
type CommentSummaryModel struct {
	TotalComments      int64            `json:"total_comments"`
	AverageRating      float64          `json:"average_rating"`
	RatingDistribution map[string]int64 `json:"rating_distribution"`
	HasUserComment     bool             `json:"has_user_comment"`
	UserRating         *int             `json:"user_rating,omitempty"`
}

// UserCommentModel 用户评论模型
type UserCommentModel struct {
	Id         int64                 `json:"id"`
	Content    string                `json:"content"`
	Rating     *int                  `json:"rating,omitempty"`
	Resource   *CommentResourceModel `json:"resource"`
	CreatedAt  string                `json:"created_at"`
	Likes      int64                 `json:"likes"`
	ReplyCount int64                 `json:"reply_count"`
	CanEdit    bool                  `json:"can_edit"`
	CanDelete  bool                  `json:"can_delete"`
}

// CommentResourceModel 评论资源模型
type CommentResourceModel struct {
	Id        int64  `json:"id"`
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Type      string `json:"type"`
}

// UserCommentStatsModel 用户评论统计模型
type UserCommentStatsModel struct {
	TotalComments int64   `json:"total_comments"`
	AverageRating float64 `json:"average_rating"`
	TotalLikes    int64   `json:"total_likes"`
	TotalReplies  int64   `json:"total_replies"`
}

// CommentStatsOverviewModel 评论统计概览模型
type CommentStatsOverviewModel struct {
	TotalComments   int64   `json:"total_comments"`
	TotalReplies    int64   `json:"total_replies"`
	AverageRating   float64 `json:"average_rating"`
	TotalLikes      int64   `json:"total_likes"`
	TotalDislikes   int64   `json:"total_dislikes"`
	HelpfulComments int64   `json:"helpful_comments"`
}

// RatingDistModel 评分分布模型
type RatingDistModel struct {
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// CommentActivityModel 评论活动模型
type CommentActivityModel struct {
	Date          string  `json:"date"`
	Comments      int64   `json:"comments"`
	AverageRating float64 `json:"average_rating"`
}

// TopCommentModel 热门评论模型
type TopCommentModel struct {
	Id      int64  `json:"id"`
	Content string `json:"content"`
	Author  string `json:"author"`
	Likes   int64  `json:"likes"`
	Helpful bool   `json:"helpful"`
}

// ConvertToCommentModel 转换为评论模型
func ConvertToCommentModel(comment *entity.Comment, author *entity.User, currentUserId int64) *CommentModel {
	if comment == nil {
		return nil
	}

	model := &CommentModel{
		Id:           comment.Id,
		ResourceId:   comment.ResourceId,
		Content:      comment.Content,
		Rating:       comment.Rating,
		CreatedAt:    comment.CreatedAt.Format("2006-01-02T15:04:05Z"),
		Likes:        comment.Likes,
		Dislikes:     comment.Dislikes,
		Liked:        false, // 需要单独查询
		Disliked:     false, // 需要单独查询
		Helpful:      false, // 需要单独查询
		HelpfulCount: comment.HelpfulCount,
		ParentId:     comment.ParentId,
		ReplyCount:   comment.ReplyCount,
		CanEdit:      comment.UserId == currentUserId,
		CanDelete:    comment.UserId == currentUserId,
		Reported:     false, // 需要单独查询
		Status:       comment.Status,
	}

	if comment.UpdatedAt != nil {
		model.UpdatedAt = comment.UpdatedAt.Format("2006-01-02T15:04:05Z")
		model.Edited = comment.CreatedAt.Before(comment.UpdatedAt)
	}

	if author != nil {
		model.Author = &CommentAuthorModel{
			Id:       author.Id,
			Name:     author.Name,
			Avatar:   author.Avatar,
			Level:    1, // 简化处理
			Verified: author.IsEmailVerified(),
			VipLevel: "basic", // 简化处理
		}
	}

	return model
}

// ConvertToUserCommentModel 转换为用户评论模型
func ConvertToUserCommentModel(comment *entity.Comment, resource *entity.Resource, currentUserId int64) *UserCommentModel {
	if comment == nil {
		return nil
	}

	model := &UserCommentModel{
		Id:         comment.Id,
		Content:    comment.Content,
		Rating:     comment.Rating,
		CreatedAt:  comment.CreatedAt.Format("2006-01-02T15:04:05Z"),
		Likes:      comment.Likes,
		ReplyCount: comment.ReplyCount,
		CanEdit:    comment.UserId == currentUserId,
		CanDelete:  comment.UserId == currentUserId,
	}

	if resource != nil {
		model.Resource = &CommentResourceModel{
			Id:        int64(resource.Id),
			Title:     resource.Title,
			Thumbnail: resource.Images,
			Type:      resource.FileType,
		}
	}

	return model
}

// BuildCommentSummaryModel 构建评论汇总模型
func BuildCommentSummaryModel(totalComments int64, averageRating float64, ratingDist map[string]int64, hasUserComment bool, userRating *int) *CommentSummaryModel {
	return &CommentSummaryModel{
		TotalComments:      totalComments,
		AverageRating:      averageRating,
		RatingDistribution: ratingDist,
		HasUserComment:     hasUserComment,
		UserRating:         userRating,
	}
}

// BuildUserCommentStatsModel 构建用户评论统计模型
func BuildUserCommentStatsModel(totalComments int64, averageRating float64, totalLikes, totalReplies int64) *UserCommentStatsModel {
	return &UserCommentStatsModel{
		TotalComments: totalComments,
		AverageRating: averageRating,
		TotalLikes:    totalLikes,
		TotalReplies:  totalReplies,
	}
}

// BuildCommentStatsOverviewModel 构建评论统计概览模型
func BuildCommentStatsOverviewModel(totalComments, totalReplies int64, averageRating float64, totalLikes, totalDislikes, helpfulComments int64) *CommentStatsOverviewModel {
	return &CommentStatsOverviewModel{
		TotalComments:   totalComments,
		TotalReplies:    totalReplies,
		AverageRating:   averageRating,
		TotalLikes:      totalLikes,
		TotalDislikes:   totalDislikes,
		HelpfulComments: helpfulComments,
	}
}

// BuildRatingDistributionModel 构建评分分布模型
func BuildRatingDistributionModel(counts map[string]int64, total int64) map[string]*RatingDistModel {
	result := make(map[string]*RatingDistModel)

	for rating, count := range counts {
		percentage := float64(0)
		if total > 0 {
			percentage = float64(count) / float64(total) * 100
		}

		result[rating] = &RatingDistModel{
			Count:      count,
			Percentage: percentage,
		}
	}

	return result
}
