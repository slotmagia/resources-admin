package sysin

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

// 评论列表查询输入
type CommentsListInp struct {
	ResourceId int64  `json:"resource_id" v:"required|min:1#资源ID不能为空|资源ID无效" dc:"资源ID"`
	Page       int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit      int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	SortBy     string `json:"sort_by" v:"in:latest,oldest,rating,helpful#排序方式无效" dc:"排序方式"`
	ParentId   *int64 `json:"parent_id" dc:"父评论ID"`
	Rating     *int   `json:"rating" v:"between:1,5#评分范围1-5" dc:"评分筛选"`
}

func (in *CommentsListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	if in.SortBy == "" {
		in.SortBy = "latest"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 添加评论输入
type AddCommentInp struct {
	ResourceId int64  `json:"resource_id" v:"required|min:1#资源ID不能为空|资源ID无效" dc:"资源ID"`
	Content    string `json:"content" v:"required|length:1,1000#评论内容不能为空|评论内容长度在1-1000字符之间" dc:"评论内容"`
	Rating     *int   `json:"rating" v:"between:1,5#评分范围1-5" dc:"评分"`
	ParentId   *int64 `json:"parent_id" dc:"父评论ID"`
}

func (in *AddCommentInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 更新评论输入
type UpdateCommentInp struct {
	CommentId int64  `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"评论ID"`
	Content   string `json:"content" v:"required|length:1,1000#评论内容不能为空|评论内容长度在1-1000字符之间" dc:"新的评论内容"`
	Rating    *int   `json:"rating" v:"between:1,5#评分范围1-5" dc:"新的评分"`
}

func (in *UpdateCommentInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 删除评论输入
type DeleteCommentInp struct {
	CommentId int64 `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"评论ID"`
}

func (in *DeleteCommentInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 点赞评论输入
type LikeCommentInp struct {
	CommentId int64  `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"评论ID"`
	Action    string `json:"action" v:"required|in:like,unlike,dislike,undislike#操作类型不能为空|操作类型无效" dc:"操作类型"`
}

func (in *LikeCommentInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 获取评论回复输入
type GetRepliesInp struct {
	CommentId int64  `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"父评论ID"`
	Page      int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit     int    `json:"limit" v:"between:1,50#每页数量在1-50之间" dc:"每页数量"`
	SortBy    string `json:"sort_by" v:"in:latest,oldest,helpful#排序方式无效" dc:"排序方式"`
}

func (in *GetRepliesInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 10
	}
	if in.SortBy == "" {
		in.SortBy = "latest"
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 举报评论输入
type ReportCommentInp struct {
	CommentId   int64  `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"评论ID"`
	Reason      string `json:"reason" v:"required|in:spam,inappropriate,harassment,copyright,other#举报原因不能为空|举报原因无效" dc:"举报原因"`
	Description string `json:"description" v:"max:500#描述长度不能超过500字符" dc:"详细描述"`
}

func (in *ReportCommentInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 用户评论历史查询输入
type MyCommentsListInp struct {
	Page         int    `json:"page" v:"min:1#页码最小为1" dc:"页码"`
	Limit        int    `json:"limit" v:"between:1,100#每页数量在1-100之间" dc:"每页数量"`
	ResourceType string `json:"resource_type" dc:"资源类型筛选"`
	Rating       *int   `json:"rating" v:"between:1,5#评分范围1-5" dc:"评分筛选"`
}

func (in *MyCommentsListInp) Filter(ctx g.Ctx) error {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Limit <= 0 {
		in.Limit = 20
	}
	return g.Validator().Data(in).Run(gctx.New())
}

// 标记评论为有用输入
type MarkHelpfulInp struct {
	CommentId int64 `json:"comment_id" v:"required|min:1#评论ID不能为空|评论ID无效" dc:"评论ID"`
	Helpful   bool  `json:"helpful" dc:"是否有用"`
}

func (in *MarkHelpfulInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 评论统计查询输入
type CommentStatsInp struct {
	ResourceId int64 `json:"resource_id" v:"required|min:1#资源ID不能为空|资源ID无效" dc:"资源ID"`
}

func (in *CommentStatsInp) Filter(ctx g.Ctx) error {
	return g.Validator().Data(in).Run(gctx.New())
}

// 批量操作评论输入
type BatchCommentsInp struct {
	Action     string  `json:"action" v:"required|in:delete,hide,approve#操作类型不能为空|操作类型无效" dc:"操作类型"`
	CommentIds []int64 `json:"comment_ids" v:"required|length:1,100#评论ID列表不能为空|评论数量在1-100之间" dc:"评论ID列表"`
	Reason     string  `json:"reason" v:"max:200#原因长度不能超过200字符" dc:"操作原因"`
}

func (in *BatchCommentsInp) Filter(ctx g.Ctx) error {
	if len(in.CommentIds) == 0 {
		return gerror.New("评论ID列表不能为空")
	}
	return g.Validator().Data(in).Run(gctx.New())
}
