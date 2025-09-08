-- 应用数据库修复脚本
-- 此脚本修复购物车和资源查询相关的数据库问题

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 1. 为 cart_items 表添加 deleted_at 字段（如果不存在）
SET @column_exists = (SELECT COUNT(*) FROM information_schema.columns 
                      WHERE table_schema = DATABASE() 
                      AND table_name = 'cart_items' 
                      AND column_name = 'deleted_at');

SET @sql = IF(@column_exists = 0, 
    'ALTER TABLE `cart_items` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_cart_items_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "cart_items.deleted_at already exists" as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2. 为 notifications 表添加 deleted_at 字段（如果不存在）
SET @column_exists = (SELECT COUNT(*) FROM information_schema.columns 
                      WHERE table_schema = DATABASE() 
                      AND table_name = 'notifications' 
                      AND column_name = 'deleted_at');

SET @sql = IF(@column_exists = 0, 
    'ALTER TABLE `notifications` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_notifications_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "notifications.deleted_at already exists" as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3. 为 favorites 表添加 deleted_at 字段（如果不存在）
SET @column_exists = (SELECT COUNT(*) FROM information_schema.columns 
                      WHERE table_schema = DATABASE() 
                      AND table_name = 'favorites' 
                      AND column_name = 'deleted_at');

SET @sql = IF(@column_exists = 0, 
    'ALTER TABLE `favorites` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_favorites_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "favorites.deleted_at already exists" as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4. 为 favorite_folders 表添加 deleted_at 字段（如果不存在）
SET @column_exists = (SELECT COUNT(*) FROM information_schema.columns 
                      WHERE table_schema = DATABASE() 
                      AND table_name = 'favorite_folders' 
                      AND column_name = 'deleted_at');

SET @sql = IF(@column_exists = 0, 
    'ALTER TABLE `favorite_folders` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_favorite_folders_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "favorite_folders.deleted_at already exists" as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 5. 为 categories 表添加 deleted_at 字段（如果不存在）
SET @column_exists = (SELECT COUNT(*) FROM information_schema.columns 
                      WHERE table_schema = DATABASE() 
                      AND table_name = 'categories' 
                      AND column_name = 'deleted_at');

SET @sql = IF(@column_exists = 0, 
    'ALTER TABLE `categories` 
     ADD COLUMN `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`,
     ADD INDEX `idx_categories_deleted_at`(`deleted_at`) USING BTREE;', 
    'SELECT "categories.deleted_at already exists" as message;');

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET FOREIGN_KEY_CHECKS = 1;

-- 显示修复结果
SELECT '数据库修复完成！' as message;

-- 显示已添加 deleted_at 字段的表
SELECT 
    TABLE_NAME as '表名',
    COLUMN_NAME as '字段名',
    COLUMN_TYPE as '字段类型',
    IS_NULLABLE as '可为空',
    COLUMN_COMMENT as '注释'
FROM information_schema.COLUMNS 
WHERE TABLE_SCHEMA = DATABASE() 
    AND COLUMN_NAME = 'deleted_at'
    AND TABLE_NAME IN ('cart_items', 'notifications', 'favorites', 'favorite_folders', 'categories')
ORDER BY TABLE_NAME;
