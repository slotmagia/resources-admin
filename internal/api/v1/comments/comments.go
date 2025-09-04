package comments

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取评论列表请求
type GetCommentsReq struct {
	g.Meta `path:"/comments" method:"get" summary:"获取评论列表" tags:"评论系统"`
	sysin.CommentsListInp
}

type GetCommentsRes struct {
	ResourceId int64                       `json:"resource_id"`
	Comments   []*sysout.CommentModel      `json:"comments"`
	Pagination *sysout.PaginationModel     `json:"pagination"`
	Summary    *sysout.CommentSummaryModel `json:"summary"`
}

// 添加评论请求
type AddCommentReq struct {
	g.Meta `path:"/comments" method:"post" summary:"添加评论" tags:"评论系统"`
	sysin.AddCommentInp
}

type AddCommentRes struct {
	Comment *sysout.CommentModel `json:"comment"`
}

// 更新评论请求
type UpdateCommentReq struct {
	g.Meta `path:"/comments/{commentId}" method:"put" summary:"更新评论" tags:"评论系统"`
	sysin.UpdateCommentInp
}

type UpdateCommentRes struct {
	Comment *sysout.CommentModel `json:"comment"`
}

// 删除评论请求
type DeleteCommentReq struct {
	g.Meta `path:"/comments/{commentId}" method:"delete" summary:"删除评论" tags:"评论系统"`
	sysin.DeleteCommentInp
}

type DeleteCommentRes struct {
	Message string `json:"message"`
}

// 点赞评论请求
type LikeCommentReq struct {
	g.Meta `path:"/comments/{commentId}/like" method:"post" summary:"点赞评论" tags:"评论系统"`
	sysin.LikeCommentInp
}

type LikeCommentRes struct {
	CommentId int64  `json:"comment_id"`
	Action    string `json:"action"`
	Likes     int64  `json:"likes"`
	Dislikes  int64  `json:"dislikes"`
	Liked     bool   `json:"liked"`
	Disliked  bool   `json:"disliked"`
}

// 获取评论回复请求
type GetRepliesReq struct {
	g.Meta `path:"/comments/{commentId}/replies" method:"get" summary:"获取评论回复" tags:"评论系统"`
	sysin.GetRepliesInp
}

type GetRepliesRes struct {
	ParentComment *sysout.CommentModel    `json:"parent_comment"`
	Replies       []*sysout.CommentModel  `json:"replies"`
	Pagination    *sysout.PaginationModel `json:"pagination"`
}

// 举报评论请求
type ReportCommentReq struct {
	g.Meta `path:"/comments/{commentId}/report" method:"post" summary:"举报评论" tags:"评论系统"`
	sysin.ReportCommentInp
}

type ReportCommentRes struct {
	Message string `json:"message"`
}

// 获取用户评论历史请求
type GetMyCommentsReq struct {
	g.Meta `path:"/comments/my-comments" method:"get" summary:"获取用户评论历史" tags:"评论系统"`
	sysin.MyCommentsListInp
}

type GetMyCommentsRes struct {
	Comments   []*sysout.UserCommentModel    `json:"comments"`
	Pagination *sysout.PaginationModel       `json:"pagination"`
	Statistics *sysout.UserCommentStatsModel `json:"statistics"`
}

// 标记评论为有用请求
type MarkHelpfulReq struct {
	g.Meta `path:"/comments/{commentId}/helpful" method:"post" summary:"标记评论为有用" tags:"评论系统"`
	sysin.MarkHelpfulInp
}

type MarkHelpfulRes struct {
	CommentId    int64 `json:"comment_id"`
	Helpful      bool  `json:"helpful"`
	HelpfulCount int64 `json:"helpful_count"`
}

// 获取评论统计请求
type GetCommentStatsReq struct {
	g.Meta `path:"/comments/stats" method:"get" summary:"获取评论统计" tags:"评论系统"`
	sysin.CommentStatsInp
}

type GetCommentStatsRes struct {
	ResourceId         int64                              `json:"resource_id"`
	Overview           *sysout.CommentStatsOverviewModel  `json:"overview"`
	RatingDistribution map[string]*sysout.RatingDistModel `json:"rating_distribution"`
	RecentActivity     []*sysout.CommentActivityModel     `json:"recent_activity"`
	TopComments        []*sysout.TopCommentModel          `json:"top_comments"`
}

// 批量操作评论请求
type BatchCommentsReq struct {
	g.Meta `path:"/comments/batch" method:"post" summary:"批量操作评论" tags:"评论系统"`
	sysin.BatchCommentsInp
}

type BatchCommentsRes struct {
	Processed  int                        `json:"processed"`
	Successful int                        `json:"successful"`
	Failed     int                        `json:"failed"`
	Results    []*sysout.BatchResultModel `json:"results"`
}
