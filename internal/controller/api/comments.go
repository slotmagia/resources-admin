package api

import (
	comments "client-app/internal/api/v1/comments"
	"client-app/internal/service"
	"context"
)

// 评论系统控制器
type cComments struct{}

func Comments() *cComments {
	return &cComments{}
}

// GetComments 获取评论列表
func (c *cComments) GetComments(ctx context.Context, req *comments.GetCommentsReq) (res *comments.GetCommentsRes, err error) {
	commentList, pagination, summary, err := service.Comments().GetComments(ctx, &req.CommentsListInp)
	if err != nil {
		return nil, err
	}

	return &comments.GetCommentsRes{
		ResourceId: req.ResourceId,
		Comments:   commentList,
		Pagination: pagination,
		Summary:    summary,
	}, nil
}

// AddComment 添加评论
func (c *cComments) AddComment(ctx context.Context, req *comments.AddCommentReq) (res *comments.AddCommentRes, err error) {
	comment, err := service.Comments().AddComment(ctx, &req.AddCommentInp)
	if err != nil {
		return nil, err
	}

	return &comments.AddCommentRes{
		Comment: comment,
	}, nil
}

// UpdateComment 更新评论
func (c *cComments) UpdateComment(ctx context.Context, req *comments.UpdateCommentReq) (res *comments.UpdateCommentRes, err error) {
	comment, err := service.Comments().UpdateComment(ctx, &req.UpdateCommentInp)
	if err != nil {
		return nil, err
	}

	return &comments.UpdateCommentRes{
		Comment: comment,
	}, nil
}

// DeleteComment 删除评论
func (c *cComments) DeleteComment(ctx context.Context, req *comments.DeleteCommentReq) (res *comments.DeleteCommentRes, err error) {
	err = service.Comments().DeleteComment(ctx, &req.DeleteCommentInp)
	if err != nil {
		return nil, err
	}

	return &comments.DeleteCommentRes{
		Message: "评论已删除",
	}, nil
}

// LikeComment 点赞评论
func (c *cComments) LikeComment(ctx context.Context, req *comments.LikeCommentReq) (res *comments.LikeCommentRes, err error) {
	likes, dislikes, liked, disliked, err := service.Comments().LikeComment(ctx, &req.LikeCommentInp)
	if err != nil {
		return nil, err
	}

	return &comments.LikeCommentRes{
		CommentId: req.CommentId,
		Action:    req.Action,
		Likes:     likes,
		Dislikes:  dislikes,
		Liked:     liked,
		Disliked:  disliked,
	}, nil
}

// GetReplies 获取评论回复
func (c *cComments) GetReplies(ctx context.Context, req *comments.GetRepliesReq) (res *comments.GetRepliesRes, err error) {
	parentComment, replies, pagination, err := service.Comments().GetReplies(ctx, &req.GetRepliesInp)
	if err != nil {
		return nil, err
	}

	return &comments.GetRepliesRes{
		ParentComment: parentComment,
		Replies:       replies,
		Pagination:    pagination,
	}, nil
}

// ReportComment 举报评论
func (c *cComments) ReportComment(ctx context.Context, req *comments.ReportCommentReq) (res *comments.ReportCommentRes, err error) {
	err = service.Comments().ReportComment(ctx, &req.ReportCommentInp)
	if err != nil {
		return nil, err
	}

	return &comments.ReportCommentRes{
		Message: "举报已提交，我们会在24小时内处理",
	}, nil
}

// GetMyComments 获取用户评论历史
func (c *cComments) GetMyComments(ctx context.Context, req *comments.GetMyCommentsReq) (res *comments.GetMyCommentsRes, err error) {
	commentList, pagination, statistics, err := service.Comments().GetMyComments(ctx, &req.MyCommentsListInp)
	if err != nil {
		return nil, err
	}

	return &comments.GetMyCommentsRes{
		Comments:   commentList,
		Pagination: pagination,
		Statistics: statistics,
	}, nil
}

// MarkHelpful 标记评论为有用
func (c *cComments) MarkHelpful(ctx context.Context, req *comments.MarkHelpfulReq) (res *comments.MarkHelpfulRes, err error) {
	helpfulCount, err := service.Comments().MarkHelpful(ctx, &req.MarkHelpfulInp)
	if err != nil {
		return nil, err
	}

	return &comments.MarkHelpfulRes{
		CommentId:    req.CommentId,
		Helpful:      req.Helpful,
		HelpfulCount: helpfulCount,
	}, nil
}

// GetCommentStats 获取评论统计
func (c *cComments) GetCommentStats(ctx context.Context, req *comments.GetCommentStatsReq) (res *comments.GetCommentStatsRes, err error) {
	overview, ratingDistribution, recentActivity, topComments, err := service.Comments().GetCommentStats(ctx, &req.CommentStatsInp)
	if err != nil {
		return nil, err
	}

	return &comments.GetCommentStatsRes{
		ResourceId:         req.ResourceId,
		Overview:           overview,
		RatingDistribution: ratingDistribution,
		RecentActivity:     recentActivity,
		TopComments:        topComments,
	}, nil
}

// BatchComments 批量操作评论
func (c *cComments) BatchComments(ctx context.Context, req *comments.BatchCommentsReq) (res *comments.BatchCommentsRes, err error) {
	processed, successful, failed, results, err := service.Comments().BatchComments(ctx, &req.BatchCommentsInp)
	if err != nil {
		return nil, err
	}

	return &comments.BatchCommentsRes{
		Processed:  processed,
		Successful: successful,
		Failed:     failed,
		Results:    results,
	}, nil
}
