package service

import (
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"context"
)

type IComments interface {
	// 评论基础功能
	GetComments(ctx context.Context, in *sysin.CommentsListInp) (comments []*sysout.CommentModel, pagination *sysout.PaginationModel, summary *sysout.CommentSummaryModel, err error)
	AddComment(ctx context.Context, in *sysin.AddCommentInp) (comment *sysout.CommentModel, err error)
	UpdateComment(ctx context.Context, in *sysin.UpdateCommentInp) (comment *sysout.CommentModel, err error)
	DeleteComment(ctx context.Context, in *sysin.DeleteCommentInp) (err error)

	// 评论互动
	LikeComment(ctx context.Context, in *sysin.LikeCommentInp) (likes int64, dislikes int64, liked bool, disliked bool, err error)
	MarkHelpful(ctx context.Context, in *sysin.MarkHelpfulInp) (helpfulCount int64, err error)

	// 评论回复
	GetReplies(ctx context.Context, in *sysin.GetRepliesInp) (parentComment *sysout.CommentModel, replies []*sysout.CommentModel, pagination *sysout.PaginationModel, err error)

	// 评论管理
	ReportComment(ctx context.Context, in *sysin.ReportCommentInp) (err error)
	GetMyComments(ctx context.Context, in *sysin.MyCommentsListInp) (comments []*sysout.UserCommentModel, pagination *sysout.PaginationModel, statistics *sysout.UserCommentStatsModel, err error)

	// 评论统计
	GetCommentStats(ctx context.Context, in *sysin.CommentStatsInp) (overview *sysout.CommentStatsOverviewModel, ratingDistribution map[string]*sysout.RatingDistModel, recentActivity []*sysout.CommentActivityModel, topComments []*sysout.TopCommentModel, err error)

	// 批量操作
	BatchComments(ctx context.Context, in *sysin.BatchCommentsInp) (processed int, successful int, failed int, results []*sysout.BatchResultModel, err error)
}

var serviceComments IComments

func Comments() IComments {
	return serviceComments
}

func RegisterComments(i IComments) {
	serviceComments = i
}
