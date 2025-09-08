-- 添加缺失的 deleted_at 字段
-- 此脚本用于为需要软删除功能的表添加 deleted_at 字段

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 为 notifications 表添加 deleted_at 字段
ALTER TABLE `notifications` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_notifications_deleted_at`(`deleted_at`) USING BTREE;

-- 为 favorites 表添加 deleted_at 字段
ALTER TABLE `favorites` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_favorites_deleted_at`(`deleted_at`) USING BTREE;

-- 为 favorite_folders 表添加 deleted_at 字段
ALTER TABLE `favorite_folders` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_favorite_folders_deleted_at`(`deleted_at`) USING BTREE;

-- 为 categories 表添加 deleted_at 字段
ALTER TABLE `categories` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_categories_deleted_at`(`deleted_at`) USING BTREE;

-- 为 orders 表添加 deleted_at 字段
ALTER TABLE `orders` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_orders_deleted_at`(`deleted_at`) USING BTREE;

-- 为 downloads 表添加 deleted_at 字段
ALTER TABLE `downloads` 
ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`,
ADD INDEX `idx_downloads_deleted_at`(`deleted_at`) USING BTREE;

-- 检查是否存在 uploaded_files 表（如果存在则添加字段）
-- 注意：这个表可能不存在，所以使用条件语句
SET @table_exists = (SELECT COUNT(*) FROM information_schema.tables 
                     WHERE table_schema = DATABASE() AND table_name = 'uploaded_files');

SET @sql = IF(@table_exists > 0, 
    'ALTER TABLE `uploaded_files` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_uploaded_files_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "uploaded_files table does not exist, skipping..." as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 检查是否存在 user_downloads 表（如果存在则添加字段）
SET @table_exists = (SELECT COUNT(*) FROM information_schema.tables 
                     WHERE table_schema = DATABASE() AND table_name = 'user_downloads');

SET @sql = IF(@table_exists > 0, 
    'ALTER TABLE `user_downloads` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_user_downloads_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "user_downloads table does not exist, skipping..." as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 检查是否存在 user_favorites 表（如果存在则添加字段）
SET @table_exists = (SELECT COUNT(*) FROM information_schema.tables 
                     WHERE table_schema = DATABASE() AND table_name = 'user_favorites');

SET @sql = IF(@table_exists > 0, 
    'ALTER TABLE `user_favorites` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_user_favorites_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "user_favorites table does not exist, skipping..." as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET FOREIGN_KEY_CHECKS = 1;

-- 显示完成信息
SELECT 'deleted_at 字段添加完成！' as message;

-- 显示已修改的表
SELECT 
    TABLE_NAME as '表名',
    COLUMN_NAME as '字段名',
    COLUMN_TYPE as '字段类型',
    IS_NULLABLE as '可为空',
    COLUMN_COMMENT as '注释'
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = DATABASE() 
    AND COLUMN_NAME = 'deleted_at'
    AND TABLE_NAME IN ('notifications', 'favorites', 'favorite_folders', 'categories', 'orders', 'downloads', 'cart_items', 'uploaded_files', 'user_downloads', 'user_favorites')
ORDER BY TABLE_NAME;
