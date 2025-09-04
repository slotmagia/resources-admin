package api

import (
	"client-app/internal/model/entity"
	"client-app/internal/model/input/sysin"
	"client-app/internal/model/output/sysout"
	"client-app/internal/service"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

type sUpload struct{}

func init() {
	service.RegisterUpload(NewUpload())
}

func NewUpload() *sUpload {
	return &sUpload{}
}

// GetUploadConfig 获取上传配置
func (s *sUpload) GetUploadConfig(ctx context.Context) (*sysout.UploadConfigModel, error) {
	// 获取基础URL和CDN URL（从配置中读取）
	baseUrl := "http://localhost:8000/api/v1"
	cdnUrl := "http://localhost:8000/static"

	config := sysout.BuildUploadConfigModel(baseUrl, cdnUrl)
	return config, nil
}

// InitUpload 初始化上传
func (s *sUpload) InitUpload(ctx context.Context, in *sysin.InitUploadInp) (*sysout.UploadModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 生成上传令牌
	uploadToken := entity.GenerateUploadToken("", userId)

	// 计算分块信息
	chunkSize := int64(entity.DefaultChunkSize)
	totalChunks := entity.CalculateChunkCount(in.FileSize, chunkSize)

	// 设置过期时间
	expiresAt := gtime.Now().Add(entity.UploadTokenExpiry)

	// 创建上传任务
	upload := &entity.Upload{
		UploadToken: uploadToken,
		UserId:      userId,
		FileName:    in.FileName,
		FileSize:    in.FileSize,
		FileType:    in.FileType,
		FileMd5:     in.FileMd5,
		Status:      entity.UploadStatusInitialized,
		Purpose:     in.Purpose,
		ChunkSize:   chunkSize,
		TotalChunks: totalChunks,
		Metadata:    in.Metadata,
		RetryCount:  0,
		ExpiresAt:   expiresAt,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}

	// 保存上传任务
	result, err := g.DB().Model("uploads").Data(upload).Insert()
	if err != nil {
		return nil, gerror.Newf("创建上传任务失败: %v", err)
	}

	// 获取插入的ID
	uploadId, _ := result.LastInsertId()
	upload.Id = uploadId

	// 创建分块记录
	chunks := make([]*entity.UploadChunk, totalChunks)
	for i := 0; i < totalChunks; i++ {
		start, end := entity.GetChunkRange(i, chunkSize, in.FileSize)
		chunk := &entity.UploadChunk{
			UploadId:  uploadId,
			Index:     i,
			StartByte: start,
			EndByte:   end,
			Size:      end - start,
			Status:    "pending",
			CreatedAt: gtime.Now(),
			UpdatedAt: gtime.Now(),
		}
		chunks[i] = chunk
	}

	// 批量插入分块记录
	_, err = g.DB().Model("upload_chunks").Data(chunks).Insert()
	if err != nil {
		return nil, gerror.Newf("创建分块记录失败: %v", err)
	}

	// 转换为输出模型
	baseUrl := "http://localhost:8000/api/v1"
	uploadModel := sysout.ConvertToUploadModel(upload, chunks, baseUrl)

	return uploadModel, nil
}

// UploadChunk 上传文件分块
func (s *sUpload) UploadChunk(ctx context.Context, uploadId string, chunkIndex int, in *sysin.ChunkUploadInp) (int64, *sysout.UploadProgressModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return 0, nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return 0, nil, gerror.New("用户未登录")
	}

	// 查询上传任务
	var upload *entity.Upload
	err := g.DB().Model("uploads").Where("id = ? AND user_id = ?", uploadId, userId).Scan(&upload)
	if err != nil {
		return 0, nil, gerror.Newf("查询上传任务失败: %v", err)
	}
	if upload == nil {
		return 0, nil, gerror.New("上传任务不存在")
	}

	// 检查上传任务状态
	if upload.IsExpired() {
		return 0, nil, gerror.New("上传任务已过期")
	}
	if upload.IsCompleted() {
		return 0, nil, gerror.New("上传任务已完成")
	}
	if upload.IsCancelled() {
		return 0, nil, gerror.New("上传任务已取消")
	}

	// 验证分块索引
	if !entity.ValidateChunkIndex(chunkIndex, upload.TotalChunks) {
		return 0, nil, gerror.New("分块索引无效")
	}

	// 查询分块信息
	var chunk *entity.UploadChunk
	err = g.DB().Model("upload_chunks").Where("upload_id = ? AND index = ?", uploadId, chunkIndex).Scan(&chunk)
	if err != nil {
		return 0, nil, gerror.Newf("查询分块信息失败: %v", err)
	}
	if chunk == nil {
		return 0, nil, gerror.New("分块不存在")
	}

	// 如果分块已完成，直接返回
	if chunk.IsCompleted() {
		progress, _ := s.GetUploadProgress(ctx, uploadId)
		return chunk.Size, progress, nil
	}

	// 获取上传的文件
	request := g.RequestFromCtx(ctx)
	file := request.GetUploadFile("chunk")
	if file == nil {
		return 0, nil, gerror.New("未找到上传文件")
	}

	// 验证分块大小
	if file.Size != chunk.Size {
		return 0, nil, gerror.New("分块大小不匹配")
	}

	// 创建存储目录
	uploadDir := fmt.Sprintf("./uploads/%s", uploadId)
	if !gfile.Exists(uploadDir) {
		err = gfile.Mkdir(uploadDir)
		if err != nil {
			return 0, nil, gerror.Newf("创建上传目录失败: %v", err)
		}
	}

	// 保存分块文件
	chunkFileName := fmt.Sprintf("chunk_%d", chunkIndex)
	chunkFilePath := filepath.Join(uploadDir, chunkFileName)
	_, err = file.Save(chunkFilePath, true)
	if err != nil {
		return 0, nil, gerror.Newf("保存分块文件失败: %v", err)
	}

	// 更新分块状态
	_, err = g.DB().Model("upload_chunks").
		Where("id = ?", chunk.Id).
		Data(g.Map{
			"status":     "completed",
			"file_path":  chunkFilePath,
			"md5":        in.ChunkMd5,
			"updated_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return 0, nil, gerror.Newf("更新分块状态失败: %v", err)
	}

	// 更新上传任务状态
	updateData := g.Map{
		"status":        entity.UploadStatusUploading,
		"last_chunk_at": gtime.Now(),
		"updated_at":    gtime.Now(),
	}

	// 如果是第一个分块，设置开始时间
	if upload.StartedAt == nil {
		updateData["started_at"] = gtime.Now()
	}

	_, err = g.DB().Model("uploads").Where("id = ?", uploadId).Data(updateData).Update()
	if err != nil {
		return 0, nil, gerror.Newf("更新上传任务失败: %v", err)
	}

	// 获取上传进度
	progress, err := s.GetUploadProgress(ctx, uploadId)
	if err != nil {
		return 0, nil, err
	}

	return chunk.Size, progress, nil
}

// CompleteUpload 完成上传
func (s *sUpload) CompleteUpload(ctx context.Context, uploadId string, in *sysin.CompleteUploadInp) (*sysout.UploadedFileModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询上传任务
	var upload *entity.Upload
	err := g.DB().Model("uploads").Where("id = ? AND user_id = ?", uploadId, userId).Scan(&upload)
	if err != nil {
		return nil, gerror.Newf("查询上传任务失败: %v", err)
	}
	if upload == nil {
		return nil, gerror.New("上传任务不存在")
	}

	// 检查上传任务状态
	if upload.IsExpired() {
		return nil, gerror.New("上传任务已过期")
	}
	if upload.IsCompleted() {
		return nil, gerror.New("上传任务已完成")
	}

	// 检查所有分块是否完成
	completedCount, err := g.DB().Model("upload_chunks").
		Where("upload_id = ? AND status = ?", uploadId, "completed").
		Count()
	if err != nil {
		return nil, gerror.Newf("查询分块完成状态失败: %v", err)
	}

	if int(completedCount) != upload.TotalChunks {
		return nil, gerror.New("还有分块未完成上传")
	}

	// 合并分块文件
	finalFilePath, err := s.mergeChunks(ctx, upload)
	if err != nil {
		return nil, err
	}

	// 生成文件ID
	// 创建已上传文件记录
	uploadedFile := &entity.UploadedFile{
		UploadId:     gconv.Int64(uploadId),
		UserId:       userId,
		FileName:     upload.FileName,
		OriginalName: upload.FileName,
		FileSize:     upload.FileSize,
		FileType:     upload.FileType,
		FileMd5:      upload.FileMd5,
		FilePath:     finalFilePath,
		Status:       entity.FileStatusCompleted,
		Purpose:      upload.Purpose,
		Metadata:     upload.Metadata,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
		CompletedAt:  gtime.Now(),
	}

	// 如果是图片，生成缩略图
	if entity.IsImageFile(upload.FileType) {
		thumbnailPath, err := s.generateThumbnail(ctx, finalFilePath, upload.Purpose, upload.FileName)
		if err == nil {
			uploadedFile.ThumbnailPath = thumbnailPath
		}
	}

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入文件记录
		_, err = tx.Model("uploaded_files").Data(uploadedFile).Insert()
		if err != nil {
			return gerror.Newf("创建文件记录失败: %v", err)
		}

		// 更新上传任务状态
		_, err = tx.Model("uploads").
			Where("id = ?", uploadId).
			Data(g.Map{
				"status":     entity.UploadStatusCompleted,
				"updated_at": gtime.Now(),
			}).
			Update()
		if err != nil {
			return gerror.Newf("更新上传任务状态失败: %v", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 异步清理分块文件
	go s.cleanupChunks(uploadId)

	// 转换为输出模型
	cdnUrl := "http://localhost:8000/static"
	fileModel := sysout.ConvertToUploadedFileModel(uploadedFile, cdnUrl)

	return fileModel, nil
}

// CancelUpload 取消上传
func (s *sUpload) CancelUpload(ctx context.Context, uploadId string) error {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 更新上传任务状态
	_, err := g.DB().Model("uploads").
		Where("id = ? AND user_id = ?", uploadId, userId).
		Data(g.Map{
			"status":     entity.UploadStatusCancelled,
			"updated_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("取消上传任务失败: %v", err)
	}

	// 异步清理分块文件
	go s.cleanupChunks(uploadId)

	return nil
}

// GetUploadProgress 获取上传进度
func (s *sUpload) GetUploadProgress(ctx context.Context, uploadId string) (*sysout.UploadProgressModel, error) {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询上传任务
	var upload *entity.Upload
	err := g.DB().Model("uploads").Where("id = ? AND user_id = ?", uploadId, userId).Scan(&upload)
	if err != nil {
		return nil, gerror.Newf("查询上传任务失败: %v", err)
	}
	if upload == nil {
		return nil, gerror.New("上传任务不存在")
	}

	// 查询已完成的分块数量
	completedCount, err := g.DB().Model("upload_chunks").
		Where("upload_id = ? AND status = ?", uploadId, "completed").
		Count()
	if err != nil {
		return nil, gerror.Newf("查询分块完成状态失败: %v", err)
	}

	// 查询失败的分块
	var failedChunks []int
	var failedResults []map[string]interface{}
	err = g.DB().Model("upload_chunks").
		Where("upload_id = ? AND status = ?", uploadId, entity.ChunkStatusFailed).
		Fields("index").
		Scan(&failedResults)
	if err == nil {
		for _, result := range failedResults {
			failedChunks = append(failedChunks, gconv.Int(result["index"]))
		}
	}

	// 转换为输出模型
	progress := sysout.ConvertToUploadProgressModel(upload, int(completedCount), failedChunks)

	return progress, nil
}

// RetryUpload 重试上传
func (s *sUpload) RetryUpload(ctx context.Context, uploadId string, in *sysin.RetryUploadInp) (*sysout.RetryUploadModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 查询上传任务
	var upload *entity.Upload
	err := g.DB().Model("uploads").Where("id = ? AND user_id = ?", uploadId, userId).Scan(&upload)
	if err != nil {
		return nil, gerror.Newf("查询上传任务失败: %v", err)
	}
	if upload == nil {
		return nil, gerror.New("上传任务不存在")
	}

	// 检查是否可以重试
	if !upload.CanRetry() {
		return nil, gerror.New("上传任务不能重试")
	}

	// 确定要重试的分块
	var retryIndexes []int
	if len(in.ChunkIndexes) > 0 {
		retryIndexes = in.ChunkIndexes
	} else {
		// 获取所有失败的分块
		var failedResults []map[string]interface{}
		err = g.DB().Model("upload_chunks").
			Where("upload_id = ? AND status = ?", uploadId, entity.ChunkStatusFailed).
			Fields("index").
			Scan(&failedResults)
		if err != nil {
			return nil, gerror.Newf("查询失败分块失败: %v", err)
		}

		for _, result := range failedResults {
			retryIndexes = append(retryIndexes, gconv.Int(result["index"]))
		}
	}

	// 重置分块状态
	if len(retryIndexes) > 0 {
		_, err = g.DB().Model("upload_chunks").
			Where("upload_id = ? AND index IN (?)", uploadId, retryIndexes).
			Data(g.Map{
				"status":     entity.ChunkStatusPending,
				"updated_at": gtime.Now(),
			}).
			Update()
		if err != nil {
			return nil, gerror.Newf("重置分块状态失败: %v", err)
		}
	}

	// 更新重试次数
	_, err = g.DB().Model("uploads").
		Where("id = ?", uploadId).
		Data(g.Map{
			"retry_count": gdb.Raw("retry_count + 1"),
			"status":      entity.UploadStatusUploading,
			"updated_at":  gtime.Now(),
		}).
		Update()
	if err != nil {
		return nil, gerror.Newf("更新重试次数失败: %v", err)
	}

	// 构建重试分块信息
	baseUrl := "http://localhost:8000/api/v1"
	var retryChunks []*sysout.RetryChunkModel
	for _, index := range retryIndexes {
		retryChunk := &sysout.RetryChunkModel{
			Index:     index,
			UploadUrl: fmt.Sprintf("%s/upload/chunk/%s/%d", baseUrl, uploadId, index),
		}
		retryChunks = append(retryChunks, retryChunk)
	}

	retryModel := sysout.BuildRetryUploadModel(retryChunks, upload.RetryCount+1)

	return retryModel, nil
}

// GetFileList 获取文件列表
func (s *sUpload) GetFileList(ctx context.Context, in *sysin.FileListInp) (*sysout.FileListModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 构建查询条件
	query := g.DB().Model("uploaded_files").Where("user_id = ? AND deleted_at IS NULL", userId)

	// 应用筛选条件
	if in.Purpose != "" {
		query = query.Where("purpose = ?", in.Purpose)
	}
	if in.FileType != "" {
		query = query.Where("file_type LIKE ?", "%"+in.FileType+"%")
	}
	if in.Status != "" {
		query = query.Where("status = ?", in.Status)
	}

	// 分页查询
	total, err := query.Count()
	if err != nil {
		return nil, gerror.Newf("查询文件总数失败: %v", err)
	}

	var files []*entity.UploadedFile
	err = query.Order("created_at DESC").Page(in.Page, in.Limit).Scan(&files)
	if err != nil {
		return nil, gerror.Newf("查询文件列表失败: %v", err)
	}

	// 转换为输出模型
	cdnUrl := "http://localhost:8000/static"
	fileModels := make([]*sysout.UploadedFileModel, len(files))
	for i, file := range files {
		fileModels[i] = sysout.ConvertToUploadedFileModel(file, cdnUrl)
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

	// 获取统计信息
	statistics, err := s.getFileStatistics(ctx, userId)
	if err != nil {
		g.Log().Warning(ctx, "获取文件统计失败:", err)
	}

	return &sysout.FileListModel{
		Files:      fileModels,
		Pagination: pagination,
		Statistics: statistics,
	}, nil
}

// DeleteFile 删除文件
func (s *sUpload) DeleteFile(ctx context.Context, fileId string) error {
	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return gerror.New("用户未登录")
	}

	// 软删除文件记录
	_, err := g.DB().Model("uploaded_files").
		Where("id = ? AND user_id = ?", fileId, userId).
		Data(g.Map{
			"deleted_at": gtime.Now(),
			"updated_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.Newf("删除文件失败: %v", err)
	}

	return nil
}

// GeneratePresignedUrl 生成预签名URL
func (s *sUpload) GeneratePresignedUrl(ctx context.Context, in *sysin.PresignedUrlInp) (*sysout.PresignedUrlModel, error) {
	// 参数过滤
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}

	// 获取当前用户ID
	userId := gconv.Int64(ctx.Value("user_id"))
	if userId <= 0 {
		return nil, gerror.New("用户未登录")
	}

	// 生成文件ID和路径
	fileId := entity.GenerateFileId()
	filePath := entity.BuildFilePath(in.Purpose, in.FileName)

	// 构建预签名URL（简化实现）
	uploadUrl := fmt.Sprintf("http://localhost:8000/api/v1/upload/direct/%s", fileId)
	fileUrl := fmt.Sprintf("http://localhost:8000/static/%s", filePath)
	expiresAt := gtime.Now().Add(time.Hour).Format("2006-01-02T15:04:05Z")

	// 构建字段
	fields := map[string]interface{}{
		"key":       filePath,
		"policy":    "base64_encoded_policy",
		"signature": "generated_signature",
	}

	presignedUrl := sysout.BuildPresignedUrlModel(uploadUrl, fileUrl, fields, expiresAt)

	return presignedUrl, nil
}

// 辅助方法

// mergeChunks 合并分块文件
func (s *sUpload) mergeChunks(ctx context.Context, upload *entity.Upload) (string, error) {
	// 创建最终文件目录
	finalDir := fmt.Sprintf("./static/uploads/%s", upload.Purpose)
	if !gfile.Exists(finalDir) {
		err := gfile.Mkdir(finalDir)
		if err != nil {
			return "", gerror.Newf("创建最终文件目录失败: %v", err)
		}
	}

	// 生成最终文件名
	ext := entity.GetFileExtension(upload.FileName)
	finalFileName := fmt.Sprintf("%s_%s%s", upload.Id, grand.S(8), ext)
	finalFilePath := filepath.Join(finalDir, finalFileName)

	// 创建最终文件
	finalFile, err := os.Create(finalFilePath)
	if err != nil {
		return "", gerror.Newf("创建最终文件失败: %v", err)
	}
	defer finalFile.Close()

	// 按顺序合并分块
	chunkDir := fmt.Sprintf("./uploads/%s", upload.Id)
	for i := 0; i < upload.TotalChunks; i++ {
		chunkFilePath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", i))

		chunkData, err := os.ReadFile(chunkFilePath)
		if err != nil {
			return "", gerror.Newf("读取分块文件失败: %v", err)
		}

		_, err = finalFile.Write(chunkData)
		if err != nil {
			return "", gerror.Newf("写入最终文件失败: %v", err)
		}
	}

	// 返回相对路径
	relativePath := strings.TrimPrefix(finalFilePath, "./static/")
	return relativePath, nil
}

// generateThumbnail 生成缩略图
func (s *sUpload) generateThumbnail(ctx context.Context, filePath, purpose, fileName string) (string, error) {
	// 简化实现，实际应该使用图片处理库生成缩略图
	thumbnailPath := entity.BuildThumbnailPath(purpose, fileName)

	// 这里应该实现真正的缩略图生成逻辑
	// 暂时返回原图路径
	return thumbnailPath, nil
}

// cleanupChunks 清理分块文件
func (s *sUpload) cleanupChunks(uploadId string) {
	chunkDir := fmt.Sprintf("./uploads/%s", uploadId)
	if gfile.Exists(chunkDir) {
		gfile.Remove(chunkDir)
	}
}

// getFileStatistics 获取文件统计信息
func (s *sUpload) getFileStatistics(ctx context.Context, userId int64) (*sysout.FileStatisticsModel, error) {
	// 查询总文件数
	totalFiles, err := g.DB().Model("uploaded_files").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询已完成文件数
	completedFiles, err := g.DB().Model("uploaded_files").
		Where("user_id = ? AND deleted_at IS NULL AND status = ?", userId, entity.FileStatusCompleted).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询失败文件数
	failedFiles, err := g.DB().Model("uploaded_files").
		Where("user_id = ? AND deleted_at IS NULL AND status = ?", userId, entity.FileStatusFailed).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询处理中文件数
	processingFiles, err := g.DB().Model("uploaded_files").
		Where("user_id = ? AND deleted_at IS NULL AND status = ?", userId, entity.FileStatusProcessing).
		Count()
	if err != nil {
		return nil, err
	}

	// 查询总文件大小
	var totalSizeResult []map[string]interface{}
	err = g.DB().Model("uploaded_files").
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Fields("SUM(file_size) as total_size").
		Scan(&totalSizeResult)
	if err != nil {
		return nil, err
	}

	totalSize := int64(0)
	if len(totalSizeResult) > 0 && totalSizeResult[0]["total_size"] != nil {
		totalSize = gconv.Int64(totalSizeResult[0]["total_size"])
	}

	statistics := sysout.BuildFileStatisticsModel(
		int(totalFiles),
		int(completedFiles),
		int(failedFiles),
		int(processingFiles),
		totalSize,
	)

	return statistics, nil
}
