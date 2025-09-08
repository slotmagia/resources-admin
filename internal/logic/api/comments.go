package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sComments struct{}

func init() {
	service.RegisterComments(NewComments())
}

func NewComments() *sComments {
	return &sComments{}
}

// GetComments 获取评论列表
func (s *sComments) GetComments(ctx context.Context, in *sysin.CommentsListInp) ([]*sysout.CommentModel, *sysout.PaginationModel, *sysout.CommentSummaryModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 获取当前用户ID（可能为空，未登录用户也可以查看评论）
	userId := gconv.Int64(ctx.Value("user_id"))

	// 构建查询条件
	query := g.DB().Model("comments c").
		LeftJoin("users u", "c.user_id = u.id").
		Where("c.resource_id = ? AND c.deleted_at IS NULL AND c.status = ?", in.ResourceId, entity.CommentStatusActive)

	// 父评论筛选
	if in.ParentId != nil {
		query = query.Where("c.parent_id = ?", *in.ParentId)
	} else {
		// 默认只获取主评论
		query = query.Where("c.parent_id IS NULL OR c.parent_id = 0")
	}

	// 评分筛选
	if in.Rating != nil {
		query = query.Where("c.rating = ?", *in.Rating)
	}

	// 排序
	switch in.SortBy {
	case "oldest":
		query = query.Order("c.created_at ASC")
	case "rating":
		query = query.Order("c.rating DESC, c.created_at DESC")
	case "helpful":
		query = query.Order("c.helpful_count DESC, c.likes DESC, c.created_at DESC")
	default: // latest
		query = query.Order("c.created_at DESC")
	}

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询评论总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.Fields("c.*, u.username, u.avatar, u.email_verified").
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询评论列表失败: %v", err)
	}

	// 转换为输出模型
	comments := make([]*sysout.CommentModel, 0, len(results))
	commentIds := make([]int64, 0, len(results))

	for _, result := range results {
		comment := s.mapResultToComment(result)
		user := s.mapResultToUser(result)
		model := sysout.ConvertToCommentModel(comment, user, userId)

		// 获取回复（如果是主评论）
		if comment.IsMainComment() {
			replies, _ := s.getCommentReplies(ctx, comment.Id, 3, userId) // 获取前3个回复
			model.Replies = replies
		}

		comments = append(comments, model)
		commentIds = append(commentIds, comment.Id)
	}

	// 批量获取用户的点赞状态
	if userId > 0 && len(commentIds) > 0 {
		s.fillUserLikeStatus(ctx, comments, commentIds, userId)
		s.fillUserHelpfulStatus(ctx, comments, commentIds, userId)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	// 构建汇总信息
	summary, err := s.buildCommentSummary(ctx, in.ResourceId, userId)
	if err != nil {
		g.Log().Warning(ctx, "构建评论汇总失败:", err)
	}

	return comments, pagination, summary, nil
}

// AddComment 添加评论
func (s *sComments) AddComment(ctx context.Context, in *sysin.AddCommentInp) (*sysout.CommentModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 检查资源是否存在
	var resource *entity.Resource
	err := g.DB().Model("resources").Where("id = ? AND deleted_at IS NULL", in.ResourceId).Scan(&resource)
	if err != nil {
		return nil, gerror.Newf("查询资源失败: %v", err)
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
	}

	// 检查用户是否有权限评论（这里简化处理，实际应该检查购买状态等）
	// TODO: 检查用户购买状态、会员权限等

	// 如果是回复，检查父评论
	var parentComment *entity.Comment
	if in.ParentId != nil && *in.ParentId > 0 {
		err := g.DB().Model("comments").
			Where("id = ? AND resource_id = ? AND deleted_at IS NULL AND status = ?",
				*in.ParentId, in.ResourceId, entity.CommentStatusActive).
			Scan(&parentComment)
		if err != nil || parentComment == nil {
			return nil, gerror.New("父评论不存在")
		}

		// 检查是否可以回复
		if !parentComment.CanReply() {
			return nil, gerror.New("该评论不能回复")
		}

		// 回复不能有评分
		if in.Rating != nil {
			return nil, gerror.New("回复评论不能包含评分")
		}
	} else {
		// 主评论必须有评分
		if in.Rating == nil {
			return nil, gerror.New("主评论必须包含评分")
		}

		// 检查用户是否已经评论过该资源
		count, err := g.DB().Model("comments").
			Where("resource_id = ? AND user_id = ? AND parent_id IS NULL AND deleted_at IS NULL",
				in.ResourceId, userId).
			Count()
		if err != nil {
			return nil, gerror.Newf("检查评论状态失败: %v", err)
		}
		if count > 0 {
			return nil, gerror.New("您已经评论过该资源")
		}
	}

	// 创建评论记录
	comment := &entity.Comment{
		ResourceId:   in.ResourceId,
		UserId:       userId,
		ParentId:     in.ParentId,
		Content:      in.Content,
		Rating:       in.Rating,
		Likes:        0,
		Dislikes:     0,
		HelpfulCount: 0,
		ReplyCount:   0,
		Status:       entity.CommentStatusActive,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
	}

	var commentModel *sysout.CommentModel
	var user *entity.User

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入评论
		result, err := tx.Model("comments").Data(comment).Insert()
		if err != nil {
			return gerror.Newf("创建评论失败: %v", err)
		}

		commentId, _ := result.LastInsertId()
		comment.Id = commentId

		// 如果是回复，更新父评论的回复数
		if parentComment != nil {
			_, err = tx.Model("comments").
				Where("id = ?", parentComment.Id).
				Data(g.Map{"reply_count": gdb.Raw("reply_count + 1")}).
				Update()
			if err != nil {
				return gerror.Newf("更新父评论回复数失败: %v", err)
			}
		}

		// 获取用户信息
		err = tx.Model("users").Where("id = ?", userId).Scan(&user)
		if err != nil {
			return gerror.Newf("查询用户信息失败: %v", err)
		}

		commentModel = sysout.ConvertToCommentModel(comment, user, userId)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return commentModel, nil
}

// UpdateComment 更新评论
func (s *sComments) UpdateComment(ctx context.Context, in *sysin.UpdateCommentInp) (*sysout.CommentModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询评论记录
	var comment *entity.Comment
	err := g.DB().Model("comments").
		Where("id = ? AND deleted_at IS NULL", in.CommentId).
		Scan(&comment)
	if err != nil {
		return nil, gerror.Newf("查询评论失败: %v", err)
	}
	if comment == nil {
		return nil, gerror.New("评论不存在")
	}

	// 检查权限
	if !comment.CanEdit(userId) {
		return nil, gerror.New("无法编辑该评论")
	}

	// 构建更新数据
	updateData := g.Map{
		"content":    in.Content,
		"updated_at": gtime.Now(),
	}

	// 只有主评论可以更新评分
	if comment.IsMainComment() && in.Rating != nil {
		updateData["rating"] = *in.Rating
		comment.Rating = in.Rating
	}

	// 更新评论
	_, err = g.DB().Model("comments").Where("id = ?", in.CommentId).Data(updateData).Update()
	if err != nil {
		return nil, gerror.Newf("更新评论失败: %v", err)
	}

	// 更新内存中的评论对象
	comment.Content = in.Content
	comment.UpdatedAt = gtime.Now()

	// 获取用户信息
	var user *entity.User
	g.DB().Model("users").Where("id = ?", comment.UserId).Scan(&user)

	return sysout.ConvertToCommentModel(comment, user, userId), nil
}

// DeleteComment 删除评论
func (s *sComments) DeleteComment(ctx context.Context, in *sysin.DeleteCommentInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 查询评论记录
	var comment *entity.Comment
	err := g.DB().Model("comments").
		Where("id = ? AND deleted_at IS NULL", in.CommentId).
		Scan(&comment)
	if err != nil {
		return gerror.Newf("查询评论失败: %v", err)
	}
	if comment == nil {
		return gerror.New("评论不存在")
	}

	// 检查权限
	if !comment.CanDelete(userId) {
		return gerror.New("无法删除该评论")
	}

	// 开始事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 软删除评论
		_, err := tx.Model("comments").
			Where("id = ?", in.CommentId).
			Data(g.Map{"deleted_at": gtime.Now(), "status": entity.CommentStatusDeleted}).
			Update()
		if err != nil {
			return gerror.Newf("删除评论失败: %v", err)
		}

		// 如果是回复，更新父评论的回复数
		if comment.IsReply() {
			_, err = tx.Model("comments").
				Where("id = ?", *comment.ParentId).
				Data(g.Map{"reply_count": gdb.Raw("reply_count - 1")}).
				Update()
			if err != nil {
				return gerror.Newf("更新父评论回复数失败: %v", err)
			}
		}

		// 删除相关的点赞记录
		_, err = tx.Model("comment_likes").Where("comment_id = ?", in.CommentId).Delete()
		if err != nil {
			return gerror.Newf("删除点赞记录失败: %v", err)
		}

		// 删除相关的有用标记记录
		_, err = tx.Model("comment_helpful").Where("comment_id = ?", in.CommentId).Delete()
		if err != nil {
			return gerror.Newf("删除有用标记记录失败: %v", err)
		}

		return nil
	})

	return err
}

// LikeComment 点赞评论
func (s *sComments) LikeComment(ctx context.Context, in *sysin.LikeCommentInp) (int64, int64, bool, bool, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, 0, false, false, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, 0, false, false, gerror.New("用户未登录")
	}

	// 查询评论记录
	var comment *entity.Comment
	err := g.DB().Model("comments").
		Where("id = ? AND deleted_at IS NULL AND status = ?", in.CommentId, entity.CommentStatusActive).
		Scan(&comment)
	if err != nil {
		return 0, 0, false, false, gerror.Newf("查询评论失败: %v", err)
	}
	if comment == nil {
		return 0, 0, false, false, gerror.New("评论不存在")
	}

	// 不能给自己的评论点赞
	if comment.UserId == userId {
		return 0, 0, false, false, gerror.New("不能给自己的评论点赞")
	}

	// 查询现有的点赞状态
	var existingLike *entity.CommentLike
	g.DB().Model("comment_likes").
		Where("comment_id = ? AND user_id = ?", in.CommentId, userId).
		Scan(&existingLike)

	var likes, dislikes int64
	var liked, disliked bool

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		switch in.Action {
		case "like":
			if existingLike != nil {
				if existingLike.Type == entity.LikeTypeLike {
					return gerror.New("已经点赞过了")
				}
				// 从踩改为赞
				_, err = tx.Model("comment_likes").
					Where("id = ?", existingLike.Id).
					Data(g.Map{"type": entity.LikeTypeLike}).
					Update()
				if err != nil {
					return err
				}
				// 更新评论统计
				_, err = tx.Model("comments").
					Where("id = ?", in.CommentId).
					Data(g.Map{
						"likes":    gdb.Raw("likes + 1"),
						"dislikes": gdb.Raw("dislikes - 1"),
					}).
					Update()
			} else {
				// 新增点赞
				_, err = tx.Model("comment_likes").Data(&entity.CommentLike{
					CommentId: in.CommentId,
					UserId:    userId,
					Type:      entity.LikeTypeLike,
					CreatedAt: gtime.Now(),
				}).Insert()
				if err != nil {
					return err
				}
				// 更新评论统计
				_, err = tx.Model("comments").
					Where("id = ?", in.CommentId).
					Data(g.Map{"likes": gdb.Raw("likes + 1")}).
					Update()
			}
			liked = true
			disliked = false

		case "unlike":
			if existingLike == nil || existingLike.Type != entity.LikeTypeLike {
				return gerror.New("还没有点赞")
			}
			// 删除点赞
			_, err = tx.Model("comment_likes").Where("id = ?", existingLike.Id).Delete()
			if err != nil {
				return err
			}
			// 更新评论统计
			_, err = tx.Model("comments").
				Where("id = ?", in.CommentId).
				Data(g.Map{"likes": gdb.Raw("likes - 1")}).
				Update()
			liked = false
			disliked = false

		case "dislike":
			if existingLike != nil {
				if existingLike.Type == entity.LikeTypeDislike {
					return gerror.New("已经踩过了")
				}
				// 从赞改为踩
				_, err = tx.Model("comment_likes").
					Where("id = ?", existingLike.Id).
					Data(g.Map{"type": entity.LikeTypeDislike}).
					Update()
				if err != nil {
					return err
				}
				// 更新评论统计
				_, err = tx.Model("comments").
					Where("id = ?", in.CommentId).
					Data(g.Map{
						"likes":    gdb.Raw("likes - 1"),
						"dislikes": gdb.Raw("dislikes + 1"),
					}).
					Update()
			} else {
				// 新增踩
				_, err = tx.Model("comment_likes").Data(&entity.CommentLike{
					CommentId: in.CommentId,
					UserId:    userId,
					Type:      entity.LikeTypeDislike,
					CreatedAt: gtime.Now(),
				}).Insert()
				if err != nil {
					return err
				}
				// 更新评论统计
				_, err = tx.Model("comments").
					Where("id = ?", in.CommentId).
					Data(g.Map{"dislikes": gdb.Raw("dislikes + 1")}).
					Update()
			}
			liked = false
			disliked = true

		case "undislike":
			if existingLike == nil || existingLike.Type != entity.LikeTypeDislike {
				return gerror.New("还没有踩")
			}
			// 删除踩
			_, err = tx.Model("comment_likes").Where("id = ?", existingLike.Id).Delete()
			if err != nil {
				return err
			}
			// 更新评论统计
			_, err = tx.Model("comments").
				Where("id = ?", in.CommentId).
				Data(g.Map{"dislikes": gdb.Raw("dislikes - 1")}).
				Update()
			liked = false
			disliked = false
		}

		// 获取更新后的统计数据
		var result map[string]interface{}
		err = tx.Model("comments").
			Fields("likes, dislikes").
			Where("id = ?", in.CommentId).
			Scan(&result)
		if err != nil {
			return err
		}

		likes = gconv.Int64(result["likes"])
		dislikes = gconv.Int64(result["dislikes"])
		return nil
	})

	if err != nil {
		return 0, 0, false, false, err
	}

	return likes, dislikes, liked, disliked, nil
}

// 辅助方法

// mapResultToComment 将查询结果映射为评论实体
func (s *sComments) mapResultToComment(result map[string]interface{}) *entity.Comment {
	var parentId *int64
	if result["parent_id"] != nil {
		pid := gconv.Int64(result["parent_id"])
		if pid > 0 {
			parentId = &pid
		}
	}

	var rating *int
	if result["rating"] != nil {
		r := gconv.Int(result["rating"])
		if r > 0 {
			rating = &r
		}
	}

	return &entity.Comment{
		Id:           gconv.Int64(result["id"]),
		ResourceId:   gconv.Int64(result["resource_id"]),
		UserId:       gconv.Int64(result["user_id"]),
		ParentId:     parentId,
		Content:      gconv.String(result["content"]),
		Rating:       rating,
		Likes:        gconv.Int64(result["likes"]),
		Dislikes:     gconv.Int64(result["dislikes"]),
		HelpfulCount: gconv.Int64(result["helpful_count"]),
		ReplyCount:   gconv.Int64(result["reply_count"]),
		Status:       gconv.String(result["status"]),
		CreatedAt:    gconv.GTime(result["created_at"]),
		UpdatedAt:    gconv.GTime(result["updated_at"]),
	}
}

// mapResultToUser 将查询结果映射为用户实体
func (s *sComments) mapResultToUser(result map[string]interface{}) *entity.User {
	var emailVerifiedAt *gtime.Time
	if gconv.Int(result["email_verified"]) == 1 {
		emailVerifiedAt = gtime.Now() // 简化处理，实际应该存储真实的验证时间
	}

	return &entity.User{
		Id:              gconv.Int64(result["user_id"]),
		Name:            gconv.String(result["username"]),
		Avatar:          gconv.String(result["avatar"]),
		EmailVerifiedAt: emailVerifiedAt,
	}
}

// getCommentReplies 获取评论回复
func (s *sComments) getCommentReplies(ctx context.Context, commentId int64, limit int, userId int64) ([]*sysout.CommentModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("comments c").
		LeftJoin("users u", "c.user_id = u.id").
		Where("c.parent_id = ? AND c.deleted_at IS NULL AND c.status = ?", commentId, entity.CommentStatusActive).
		Fields("c.*, u.username, u.avatar, u.email_verified").
		Order("c.created_at ASC").
		Limit(limit).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	replies := make([]*sysout.CommentModel, 0, len(results))
	for _, result := range results {
		comment := s.mapResultToComment(result)
		user := s.mapResultToUser(result)
		model := sysout.ConvertToCommentModel(comment, user, userId)
		replies = append(replies, model)
	}

	return replies, nil
}

// fillUserLikeStatus 填充用户点赞状态
func (s *sComments) fillUserLikeStatus(ctx context.Context, comments []*sysout.CommentModel, commentIds []int64, userId int64) {
	var likes []map[string]interface{}
	g.DB().Model("comment_likes").
		Fields("comment_id, type").
		Where("user_id = ?", userId).
		WhereIn("comment_id", commentIds).
		Scan(&likes)

	likeMap := make(map[int64]string)
	for _, like := range likes {
		commentId := gconv.Int64(like["comment_id"])
		likeType := gconv.String(like["type"])
		likeMap[commentId] = likeType
	}

	for _, comment := range comments {
		if likeType, exists := likeMap[comment.Id]; exists {
			comment.Liked = likeType == entity.LikeTypeLike
			comment.Disliked = likeType == entity.LikeTypeDislike
		}
	}
}

// fillUserHelpfulStatus 填充用户有用标记状态
func (s *sComments) fillUserHelpfulStatus(ctx context.Context, comments []*sysout.CommentModel, commentIds []int64, userId int64) {
	var helpfulList []map[string]interface{}
	g.DB().Model("comment_helpful").
		Fields("comment_id").
		Where("user_id = ?", userId).
		WhereIn("comment_id", commentIds).
		Scan(&helpfulList)

	helpfulMap := make(map[int64]bool)
	for _, helpful := range helpfulList {
		commentId := gconv.Int64(helpful["comment_id"])
		helpfulMap[commentId] = true
	}

	for _, comment := range comments {
		comment.Helpful = helpfulMap[comment.Id]
	}
}

// buildCommentSummary 构建评论汇总
func (s *sComments) buildCommentSummary(ctx context.Context, resourceId int64, userId int64) (*sysout.CommentSummaryModel, error) {
	// 统计总评论数和平均评分
	var result map[string]interface{}
	err := g.DB().Model("comments").
		Where("resource_id = ? AND deleted_at IS NULL AND status = ? AND parent_id IS NULL",
			resourceId, entity.CommentStatusActive).
		Fields("COUNT(*) as total_comments, AVG(rating) as average_rating").
		Scan(&result)
	if err != nil {
		return nil, err
	}

	totalComments := gconv.Int64(result["total_comments"])
	averageRating := gconv.Float64(result["average_rating"])

	// 统计评分分布
	var ratingResults []map[string]interface{}
	g.DB().Model("comments").
		Where("resource_id = ? AND deleted_at IS NULL AND status = ? AND parent_id IS NULL AND rating IS NOT NULL",
			resourceId, entity.CommentStatusActive).
		Fields("rating, COUNT(*) as count").
		Group("rating").
		Scan(&ratingResults)

	ratingDist := make(map[string]int64)
	for _, ratingResult := range ratingResults {
		rating := gconv.String(ratingResult["rating"])
		count := gconv.Int64(ratingResult["count"])
		ratingDist[rating] = count
	}

	// 检查用户是否已评论
	var hasUserComment bool
	var userRating *int
	if userId > 0 {
		var userComment *entity.Comment
		err = g.DB().Model("comments").
			Where("resource_id = ? AND user_id = ? AND deleted_at IS NULL AND parent_id IS NULL",
				resourceId, userId).
			Scan(&userComment)
		if err == nil && userComment != nil {
			hasUserComment = true
			userRating = userComment.Rating
		}
	}

	return sysout.BuildCommentSummaryModel(totalComments, averageRating, ratingDist, hasUserComment, userRating), nil
}

// GetReplies 获取评论回复
func (s *sComments) GetReplies(ctx context.Context, in *sysin.GetRepliesInp) (*sysout.CommentModel, []*sysout.CommentModel, *sysout.PaginationModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))

	// 查询父评论
	var parentResult map[string]interface{}
	err := g.DB().Model("comments c").
		LeftJoin("users u", "c.user_id = u.id").
		Where("c.id = ? AND c.deleted_at IS NULL AND c.status = ?", in.CommentId, entity.CommentStatusActive).
		Fields("c.*, u.username, u.avatar, u.email_verified").
		Scan(&parentResult)
	if err != nil || len(parentResult) == 0 {
		return nil, nil, nil, gerror.New("父评论不存在")
	}

	parentComment := s.mapResultToComment(parentResult)
	parentUser := s.mapResultToUser(parentResult)
	parentModel := sysout.ConvertToCommentModel(parentComment, parentUser, userId)

	// 查询回复列表
	query := g.DB().Model("comments c").
		LeftJoin("users u", "c.user_id = u.id").
		Where("c.parent_id = ? AND c.deleted_at IS NULL AND c.status = ?", in.CommentId, entity.CommentStatusActive)

	// 排序
	switch in.SortBy {
	case "oldest":
		query = query.Order("c.created_at ASC")
	case "helpful":
		query = query.Order("c.helpful_count DESC, c.likes DESC, c.created_at ASC")
	default: // latest
		query = query.Order("c.created_at DESC")
	}

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询回复总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.Fields("c.*, u.username, u.avatar, u.email_verified").
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询回复列表失败: %v", err)
	}

	// 转换为输出模型
	replies := make([]*sysout.CommentModel, 0, len(results))
	replyIds := make([]int64, 0, len(results))

	for _, result := range results {
		comment := s.mapResultToComment(result)
		user := s.mapResultToUser(result)
		model := sysout.ConvertToCommentModel(comment, user, userId)
		replies = append(replies, model)
		replyIds = append(replyIds, comment.Id)
	}

	// 批量获取用户的点赞状态
	if userId > 0 && len(replyIds) > 0 {
		s.fillUserLikeStatus(ctx, replies, replyIds, userId)
		s.fillUserHelpfulStatus(ctx, replies, replyIds, userId)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	return parentModel, replies, pagination, nil
}

// ReportComment 举报评论
func (s *sComments) ReportComment(ctx context.Context, in *sysin.ReportCommentInp) error {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 检查评论是否存在
	var comment *entity.Comment
	err := g.DB().Model("comments").
		Where("id = ? AND deleted_at IS NULL", in.CommentId).
		Scan(&comment)
	if err != nil {
		return gerror.Newf("查询评论失败: %v", err)
	}
	if comment == nil {
		return gerror.New("评论不存在")
	}

	// 不能举报自己的评论
	if comment.UserId == userId {
		return gerror.New("不能举报自己的评论")
	}

	// 检查是否已经举报过
	count, err := g.DB().Model("comment_reports").
		Where("comment_id = ? AND user_id = ?", in.CommentId, userId).
		Count()
	if err != nil {
		return gerror.Newf("检查举报状态失败: %v", err)
	}
	if count > 0 {
		return gerror.New("您已经举报过该评论")
	}

	// 创建举报记录
	report := &entity.CommentReport{
		CommentId:   in.CommentId,
		UserId:      userId,
		Reason:      in.Reason,
		Description: in.Description,
		Status:      entity.ReportStatusPending,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}

	_, err = g.DB().Model("comment_reports").Data(report).Insert()
	if err != nil {
		return gerror.Newf("创建举报记录失败: %v", err)
	}

	return nil
}

// GetMyComments 获取用户评论历史
func (s *sComments) GetMyComments(ctx context.Context, in *sysin.MyCommentsListInp) ([]*sysout.UserCommentModel, *sysout.PaginationModel, *sysout.UserCommentStatsModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, nil, nil, gerror.New("用户未登录")
	}

	// 构建查询条件
	query := g.DB().Model("comments c").
		LeftJoin("resources r", "c.resource_id = r.id").
		Where("c.user_id = ? AND c.deleted_at IS NULL", userId)

	// 资源类型筛选
	if in.ResourceType != "" {
		query = query.Where("r.file_type = ?", in.ResourceType)
	}

	// 评分筛选
	if in.Rating != nil {
		query = query.Where("c.rating = ?", *in.Rating)
	}

	// 排序
	query = query.Order("c.created_at DESC")

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询评论总数失败: %v", err)
	}

	offset := (in.Page - 1) * in.Limit
	var results []map[string]interface{}
	err = query.Fields("c.*, r.title as resource_title, r.images as resource_thumbnail, r.file_type as resource_type").
		Offset(offset).
		Limit(in.Limit).
		Scan(&results)
	if err != nil {
		return nil, nil, nil, gerror.Newf("查询评论列表失败: %v", err)
	}

	// 转换为输出模型
	comments := make([]*sysout.UserCommentModel, 0, len(results))
	for _, result := range results {
		comment := s.mapResultToComment(result)
		resource := &entity.Resource{
			Id:        comment.ResourceId,
			Title:     gconv.String(result["resource_title"]),
			Thumbnail: gconv.String(result["resource_thumbnail"]),
			Type:      gconv.String(result["resource_type"]),
		}
		model := sysout.ConvertToUserCommentModel(comment, resource, userId)
		comments = append(comments, model)
	}

	// 构建分页信息
	totalPages := (int(total) + in.Limit - 1) / in.Limit
	pagination := &sysout.PaginationModel{
		Page:       in.Page,
		PageSize:   in.Limit,
		Total:      int(total),
		TotalPages: totalPages,
		HasMore:    in.Page < totalPages,
	}

	// 构建统计信息
	statistics, err := s.getUserCommentStats(ctx, userId)
	if err != nil {
		g.Log().Warning(ctx, "获取用户评论统计失败:", err)
	}

	return comments, pagination, statistics, nil
}

// MarkHelpful 标记评论为有用
func (s *sComments) MarkHelpful(ctx context.Context, in *sysin.MarkHelpfulInp) (int64, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, gerror.New("用户未登录")
	}

	// 检查评论是否存在
	var comment *entity.Comment
	err := g.DB().Model("comments").
		Where("id = ? AND deleted_at IS NULL AND status = ?", in.CommentId, entity.CommentStatusActive).
		Scan(&comment)
	if err != nil {
		return 0, gerror.Newf("查询评论失败: %v", err)
	}
	if comment == nil {
		return 0, gerror.New("评论不存在")
	}

	// 不能标记自己的评论
	if comment.UserId == userId {
		return 0, gerror.New("不能标记自己的评论")
	}

	// 查询现有的标记状态
	var existingHelpful *entity.CommentHelpful
	g.DB().Model("comment_helpful").
		Where("comment_id = ? AND user_id = ?", in.CommentId, userId).
		Scan(&existingHelpful)

	var helpfulCount int64

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.Helpful {
			// 标记为有用
			if existingHelpful != nil {
				return gerror.New("已经标记为有用")
			}

			// 新增有用标记
			_, err = tx.Model("comment_helpful").Data(&entity.CommentHelpful{
				CommentId: in.CommentId,
				UserId:    userId,
				CreatedAt: gtime.Now(),
			}).Insert()
			if err != nil {
				return err
			}

			// 更新评论统计
			_, err = tx.Model("comments").
				Where("id = ?", in.CommentId).
				Data(g.Map{"helpful_count": gdb.Raw("helpful_count + 1")}).
				Update()
		} else {
			// 取消标记
			if existingHelpful == nil {
				return gerror.New("还没有标记为有用")
			}

			// 删除有用标记
			_, err = tx.Model("comment_helpful").Where("id = ?", existingHelpful.Id).Delete()
			if err != nil {
				return err
			}

			// 更新评论统计
			_, err = tx.Model("comments").
				Where("id = ?", in.CommentId).
				Data(g.Map{"helpful_count": gdb.Raw("helpful_count - 1")}).
				Update()
		}

		// 获取更新后的统计数据
		var result map[string]interface{}
		err = tx.Model("comments").
			Fields("helpful_count").
			Where("id = ?", in.CommentId).
			Scan(&result)
		if err != nil {
			return err
		}

		helpfulCount = gconv.Int64(result["helpful_count"])
		return nil
	})

	if err != nil {
		return 0, err
	}

	return helpfulCount, nil
}

// GetCommentStats 获取评论统计
func (s *sComments) GetCommentStats(ctx context.Context, in *sysin.CommentStatsInp) (*sysout.CommentStatsOverviewModel, map[string]*sysout.RatingDistModel, []*sysout.CommentActivityModel, []*sysout.TopCommentModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取概览统计
	overview, err := s.getCommentStatsOverview(ctx, in.ResourceId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取评分分布
	ratingDistribution, err := s.getRatingDistribution(ctx, in.ResourceId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取最近活动
	recentActivity, err := s.getCommentRecentActivity(ctx, in.ResourceId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	// 获取热门评论
	topComments, err := s.getTopComments(ctx, in.ResourceId)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return overview, ratingDistribution, recentActivity, topComments, nil
}

// BatchComments 批量操作评论
func (s *sComments) BatchComments(ctx context.Context, in *sysin.BatchCommentsInp) (int, int, int, []*sysout.BatchResultModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, 0, 0, nil, err
	}

	// 获取当前用户ID（管理员功能，这里简化处理）
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, 0, 0, nil, gerror.New("用户未登录")
	}

	// TODO: 检查管理员权限

	var results []*sysout.BatchResultModel
	successful := 0
	failed := 0

	for _, commentId := range in.CommentIds {
		result := &sysout.BatchResultModel{
			ResourceId: commentId, // 这里复用ResourceId字段存储CommentId
			Status:     "failed",
		}

		var err error
		switch in.Action {
		case "delete":
			err = s.DeleteComment(ctx, &sysin.DeleteCommentInp{CommentId: commentId})
		case "hide":
			_, err = g.DB().Model("comments").
				Where("id = ?", commentId).
				Data(g.Map{"status": entity.CommentStatusHidden}).
				Update()
		case "approve":
			_, err = g.DB().Model("comments").
				Where("id = ?", commentId).
				Data(g.Map{"status": entity.CommentStatusActive}).
				Update()
		}

		if err != nil {
			result.Message = err.Error()
			failed++
		} else {
			result.Status = "success"
			successful++
		}

		results = append(results, result)
	}

	processed := successful + failed
	return processed, successful, failed, results, nil
}

// 辅助方法

// getUserCommentStats 获取用户评论统计
func (s *sComments) getUserCommentStats(ctx context.Context, userId int64) (*sysout.UserCommentStatsModel, error) {
	var result map[string]interface{}
	err := g.DB().Model("comments").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Fields(`
			COUNT(*) as total_comments,
			AVG(CASE WHEN rating IS NOT NULL THEN rating END) as average_rating,
			SUM(likes) as total_likes,
			SUM(reply_count) as total_replies
		`).
		Scan(&result)
	if err != nil {
		return nil, err
	}

	return sysout.BuildUserCommentStatsModel(
		gconv.Int64(result["total_comments"]),
		gconv.Float64(result["average_rating"]),
		gconv.Int64(result["total_likes"]),
		gconv.Int64(result["total_replies"]),
	), nil
}

// getCommentStatsOverview 获取评论统计概览
func (s *sComments) getCommentStatsOverview(ctx context.Context, resourceId int64) (*sysout.CommentStatsOverviewModel, error) {
	var result map[string]interface{}
	err := g.DB().Model("comments").
		Where("resource_id = ? AND deleted_at IS NULL AND status = ?", resourceId, entity.CommentStatusActive).
		Fields(`
			COUNT(CASE WHEN parent_id IS NULL THEN 1 END) as total_comments,
			COUNT(CASE WHEN parent_id IS NOT NULL THEN 1 END) as total_replies,
			AVG(CASE WHEN rating IS NOT NULL THEN rating END) as average_rating,
			SUM(likes) as total_likes,
			SUM(dislikes) as total_dislikes,
			SUM(helpful_count) as helpful_comments
		`).
		Scan(&result)
	if err != nil {
		return nil, err
	}

	return sysout.BuildCommentStatsOverviewModel(
		gconv.Int64(result["total_comments"]),
		gconv.Int64(result["total_replies"]),
		gconv.Float64(result["average_rating"]),
		gconv.Int64(result["total_likes"]),
		gconv.Int64(result["total_dislikes"]),
		gconv.Int64(result["helpful_comments"]),
	), nil
}

// getRatingDistribution 获取评分分布
func (s *sComments) getRatingDistribution(ctx context.Context, resourceId int64) (map[string]*sysout.RatingDistModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("comments").
		Where("resource_id = ? AND deleted_at IS NULL AND status = ? AND rating IS NOT NULL",
			resourceId, entity.CommentStatusActive).
		Fields("rating, COUNT(*) as count").
		Group("rating").
		Scan(&results)
	if err != nil {
		return nil, err
	}

	// 计算总数
	var total int64
	counts := make(map[string]int64)
	for _, result := range results {
		rating := gconv.String(result["rating"])
		count := gconv.Int64(result["count"])
		counts[rating] = count
		total += count
	}

	return sysout.BuildRatingDistributionModel(counts, total), nil
}

// getCommentRecentActivity 获取最近评论活动
func (s *sComments) getCommentRecentActivity(ctx context.Context, resourceId int64) ([]*sysout.CommentActivityModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("comments").
		Where("resource_id = ? AND deleted_at IS NULL AND status = ? AND created_at >= ?",
			resourceId, entity.CommentStatusActive, gtime.Now().AddDate(0, 0, -30)).
		Fields("DATE(created_at) as date, COUNT(*) as comments, AVG(CASE WHEN rating IS NOT NULL THEN rating END) as average_rating").
		Group("DATE(created_at)").
		Order("date DESC").
		Limit(30).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	activities := make([]*sysout.CommentActivityModel, 0, len(results))
	for _, result := range results {
		activity := &sysout.CommentActivityModel{
			Date:          gconv.String(result["date"]),
			Comments:      gconv.Int64(result["comments"]),
			AverageRating: gconv.Float64(result["average_rating"]),
		}
		activities = append(activities, activity)
	}

	return activities, nil
}

// getTopComments 获取热门评论
func (s *sComments) getTopComments(ctx context.Context, resourceId int64) ([]*sysout.TopCommentModel, error) {
	var results []map[string]interface{}
	err := g.DB().Model("comments c").
		LeftJoin("users u", "c.user_id = u.id").
		Where("c.resource_id = ? AND c.deleted_at IS NULL AND c.status = ? AND c.parent_id IS NULL",
			resourceId, entity.CommentStatusActive).
		Fields("c.id, c.content, u.username as author, c.likes, c.helpful_count > 0 as helpful").
		Order("c.likes DESC, c.helpful_count DESC").
		Limit(5).
		Scan(&results)
	if err != nil {
		return nil, err
	}

	topComments := make([]*sysout.TopCommentModel, 0, len(results))
	for _, result := range results {
		// 截取评论内容
		content := gconv.String(result["content"])
		if len([]rune(content)) > 50 {
			content = string([]rune(content)[:50]) + "..."
		}

		topComment := &sysout.TopCommentModel{
			Id:      gconv.Int64(result["id"]),
			Content: content,
			Author:  gconv.String(result["author"]),
			Likes:   gconv.Int64(result["likes"]),
			Helpful: gconv.Bool(result["helpful"]),
		}
		topComments = append(topComments, topComment)
	}

	return topComments, nil
}
