package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Comment 评论实体
type Comment struct {
	Id           int64       `json:"id"            orm:"id,primary"      description:"评论ID"`
	ResourceId   int64       `json:"resource_id"   orm:"resource_id"     description:"资源ID"`
	UserId       int64       `json:"user_id"       orm:"user_id"         description:"用户ID"`
	ParentId     *int64      `json:"parent_id"     orm:"parent_id"       description:"父评论ID"`
	Content      string      `json:"content"       orm:"content"         description:"评论内容"`
	Rating       *int        `json:"rating"        orm:"rating"          description:"评分"`
	Likes        int64       `json:"likes"         orm:"likes"           description:"点赞数"`
	Dislikes     int64       `json:"dislikes"      orm:"dislikes"        description:"踩数"`
	HelpfulCount int64       `json:"helpful_count" orm:"helpful_count"   description:"有用标记数"`
	ReplyCount   int64       `json:"reply_count"   orm:"reply_count"     description:"回复数"`
	Status       string      `json:"status"        orm:"status"          description:"状态"`
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"      description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"      description:"更新时间"`
	DeletedAt    *gtime.Time `json:"deleted_at"    orm:"deleted_at"      description:"删除时间"`
}

// CommentLike 评论点赞实体
type CommentLike struct {
	Id        int64       `json:"id"         orm:"id,primary"   description:"点赞ID"`
	CommentId int64       `json:"comment_id" orm:"comment_id"   description:"评论ID"`
	UserId    int64       `json:"user_id"    orm:"user_id"      description:"用户ID"`
	Type      string      `json:"type"       orm:"type"         description:"类型：like/dislike"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"   description:"创建时间"`
}

// CommentHelpful 评论有用标记实体
type CommentHelpful struct {
	Id        int64       `json:"id"         orm:"id,primary"   description:"标记ID"`
	CommentId int64       `json:"comment_id" orm:"comment_id"   description:"评论ID"`
	UserId    int64       `json:"user_id"    orm:"user_id"      description:"用户ID"`
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at"   description:"创建时间"`
}

// CommentReport 评论举报实体
type CommentReport struct {
	Id          int64       `json:"id"          orm:"id,primary"    description:"举报ID"`
	CommentId   int64       `json:"comment_id"  orm:"comment_id"    description:"评论ID"`
	UserId      int64       `json:"user_id"     orm:"user_id"       description:"举报用户ID"`
	Reason      string      `json:"reason"      orm:"reason"        description:"举报原因"`
	Description string      `json:"description" orm:"description"   description:"详细描述"`
	Status      string      `json:"status"      orm:"status"        description:"处理状态"`
	CreatedAt   *gtime.Time `json:"created_at"  orm:"created_at"    description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updated_at"  orm:"updated_at"    description:"更新时间"`
}

// CommentWithUser 带用户信息的评论
type CommentWithUser struct {
	Comment
	User *User `json:"user" description:"用户信息"`
}

// CommentStats 评论统计
type CommentStats struct {
	ResourceId         int64            `json:"resource_id"`
	TotalComments      int64            `json:"total_comments"`
	TotalReplies       int64            `json:"total_replies"`
	AverageRating      float64          `json:"average_rating"`
	TotalLikes         int64            `json:"total_likes"`
	TotalDislikes      int64            `json:"total_dislikes"`
	HelpfulComments    int64            `json:"helpful_comments"`
	RatingDistribution map[string]int64 `json:"rating_distribution"`
}

// 评论状态常量
const (
	CommentStatusActive  = "active"  // 正常
	CommentStatusHidden  = "hidden"  // 隐藏
	CommentStatusDeleted = "deleted" // 已删除
)

// 点赞类型常量
const (
	LikeTypeLike    = "like"    // 点赞
	LikeTypeDislike = "dislike" // 踩
)

// 举报原因常量
const (
	ReportReasonSpam          = "spam"          // 垃圾信息
	ReportReasonInappropriate = "inappropriate" // 不当内容
	ReportReasonHarassment    = "harassment"    // 骚扰
	ReportReasonCopyright     = "copyright"     // 版权问题
	ReportReasonOther         = "other"         // 其他
)

// 举报状态常量
const (
	ReportStatusPending  = "pending"  // 待处理
	ReportStatusApproved = "approved" // 已通过
	ReportStatusRejected = "rejected" // 已拒绝
)

// 评论限制常量
const (
	MaxCommentLength     = 1000 // 评论最大长度
	MinCommentLength     = 1    // 评论最小长度
	MaxReplyDepth        = 2    // 最大回复深度
	CommentEditTimeLimit = 300  // 评论编辑时间限制（秒）
)

// TableName 返回评论表名
func (c *Comment) TableName() string {
	return "comments"
}

// TableName 返回评论点赞表名
func (cl *CommentLike) TableName() string {
	return "comment_likes"
}

// TableName 返回评论有用标记表名
func (ch *CommentHelpful) TableName() string {
	return "comment_helpful"
}

// TableName 返回评论举报表名
func (cr *CommentReport) TableName() string {
	return "comment_reports"
}

// IsActive 判断评论是否正常
func (c *Comment) IsActive() bool {
	return c.Status == CommentStatusActive
}

// IsHidden 判断评论是否隐藏
func (c *Comment) IsHidden() bool {
	return c.Status == CommentStatusHidden
}

// IsDeleted 判断评论是否删除
func (c *Comment) IsDeleted() bool {
	return c.Status == CommentStatusDeleted
}

// IsReply 判断是否为回复
func (c *Comment) IsReply() bool {
	return c.ParentId != nil && *c.ParentId > 0
}

// IsMainComment 判断是否为主评论
func (c *Comment) IsMainComment() bool {
	return c.ParentId == nil || *c.ParentId == 0
}

// HasRating 判断是否有评分
func (c *Comment) HasRating() bool {
	return c.Rating != nil && *c.Rating >= 1 && *c.Rating <= 5
}

// CanEdit 判断是否可以编辑
func (c *Comment) CanEdit(userId int64) bool {
	if c.UserId != userId {
		return false
	}
	if c.IsDeleted() || c.IsHidden() {
		return false
	}
	// 检查编辑时间限制
	if c.CreatedAt != nil {
		elapsed := gtime.Now().Sub(c.CreatedAt).Seconds()
		return elapsed <= CommentEditTimeLimit
	}
	return false
}

// CanDelete 判断是否可以删除
func (c *Comment) CanDelete(userId int64) bool {
	return c.UserId == userId && !c.IsDeleted()
}

// CanReply 判断是否可以回复
func (c *Comment) CanReply() bool {
	if !c.IsActive() {
		return false
	}
	// 如果已经是回复，不能再回复（限制回复深度）
	return !c.IsReply()
}

// IncrementLikes 增加点赞数
func (c *Comment) IncrementLikes() {
	c.Likes++
}

// DecrementLikes 减少点赞数
func (c *Comment) DecrementLikes() {
	if c.Likes > 0 {
		c.Likes--
	}
}

// IncrementDislikes 增加踩数
func (c *Comment) IncrementDislikes() {
	c.Dislikes++
}

// DecrementDislikes 减少踩数
func (c *Comment) DecrementDislikes() {
	if c.Dislikes > 0 {
		c.Dislikes--
	}
}

// IncrementHelpfulCount 增加有用标记数
func (c *Comment) IncrementHelpfulCount() {
	c.HelpfulCount++
}

// DecrementHelpfulCount 减少有用标记数
func (c *Comment) DecrementHelpfulCount() {
	if c.HelpfulCount > 0 {
		c.HelpfulCount--
	}
}

// IncrementReplyCount 增加回复数
func (c *Comment) IncrementReplyCount() {
	c.ReplyCount++
}

// DecrementReplyCount 减少回复数
func (c *Comment) DecrementReplyCount() {
	if c.ReplyCount > 0 {
		c.ReplyCount--
	}
}

// ValidateRating 验证评分
func ValidateRating(rating *int) bool {
	if rating == nil {
		return true // 允许空评分
	}
	return *rating >= 1 && *rating <= 5
}

// ValidateContent 验证评论内容
func ValidateContent(content string) bool {
	length := len([]rune(content))
	return length >= MinCommentLength && length <= MaxCommentLength
}

// ValidateReportReason 验证举报原因
func ValidateReportReason(reason string) bool {
	validReasons := []string{
		ReportReasonSpam,
		ReportReasonInappropriate,
		ReportReasonHarassment,
		ReportReasonCopyright,
		ReportReasonOther,
	}

	for _, validReason := range validReasons {
		if reason == validReason {
			return true
		}
	}
	return false
}

// GetReasonName 获取举报原因名称
func GetReasonName(reason string) string {
	switch reason {
	case ReportReasonSpam:
		return "垃圾信息"
	case ReportReasonInappropriate:
		return "不当内容"
	case ReportReasonHarassment:
		return "骚扰"
	case ReportReasonCopyright:
		return "版权问题"
	case ReportReasonOther:
		return "其他"
	default:
		return "未知"
	}
}

// GetStatusName 获取状态名称
func GetCommentStatusName(status string) string {
	switch status {
	case CommentStatusActive:
		return "正常"
	case CommentStatusHidden:
		return "隐藏"
	case CommentStatusDeleted:
		return "已删除"
	default:
		return "未知"
	}
}
