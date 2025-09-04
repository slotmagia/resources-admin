/*
 Navicat Premium Data Transfer

 Source Server         : localhost_3306
 Source Server Type    : MySQL
 Source Server Version : 50726
 Source Host           : localhost:3306
 Source Schema         : ziyuanba

 Target Server Type    : MySQL
 Target Server Version : 50726
 File Encoding         : 65001

 Date: 03/09/2025 17:35:48
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for analytics_ab_test_participants
-- ----------------------------
DROP TABLE IF EXISTS `analytics_ab_test_participants`;
CREATE TABLE `analytics_ab_test_participants`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `test_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '测试ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `variant` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分配的变体',
  `converted` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否转化',
  `conversion_value` decimal(10, 2) NULL DEFAULT NULL COMMENT '转化价值',
  `assigned_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '分配时间',
  `converted_at` timestamp(0) NULL DEFAULT NULL COMMENT '转化时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_ab_participants`(`test_id`, `user_id`, `session_id`) USING BTREE,
  INDEX `fk_ab_participants_user_id`(`user_id`) USING BTREE,
  INDEX `idx_ab_participants_variant`(`variant`) USING BTREE,
  INDEX `idx_ab_participants_converted`(`converted`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = 'A/B测试参与记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_ab_tests
-- ----------------------------
DROP TABLE IF EXISTS `analytics_ab_tests`;
CREATE TABLE `analytics_ab_tests`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '测试ID',
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '测试名称',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '测试描述',
  `hypothesis` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '测试假设',
  `variants` json NOT NULL COMMENT '变体配置',
  `traffic_allocation` json NOT NULL COMMENT '流量分配',
  `success_metrics` json NOT NULL COMMENT '成功指标',
  `status` enum('draft','running','paused','completed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'draft' COMMENT '测试状态',
  `confidence_level` decimal(5, 2) NOT NULL DEFAULT 95.00 COMMENT '置信度',
  `min_sample_size` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '最小样本量',
  `start_date` date NULL DEFAULT NULL COMMENT '开始日期',
  `end_date` date NULL DEFAULT NULL COMMENT '结束日期',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '创建人ID',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_ab_tests_created_by`(`created_by`) USING BTREE,
  INDEX `idx_ab_tests_status`(`status`) USING BTREE,
  INDEX `idx_ab_tests_start_date`(`start_date`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = 'A/B测试表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_daily_stats
-- ----------------------------
DROP TABLE IF EXISTS `analytics_daily_stats`;
CREATE TABLE `analytics_daily_stats`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `date` date NOT NULL COMMENT '统计日期',
  `metric_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '指标名称',
  `metric_value` decimal(15, 2) NOT NULL COMMENT '指标值',
  `dimensions` json NULL COMMENT '维度信息',
  `dimensions_hash` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci GENERATED ALWAYS AS (sha2(cast(`dimensions` as char charset utf8mb4),256)) STORED COMMENT '维度信息哈希' NULL,
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_daily_stats`(`date`, `metric_name`, `dimensions_hash`) USING BTREE,
  INDEX `idx_daily_stats_date`(`date`) USING BTREE,
  INDEX `idx_daily_stats_metric`(`metric_name`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '每日统计聚合表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_events
-- ----------------------------
DROP TABLE IF EXISTS `analytics_events`;
CREATE TABLE `analytics_events`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `event_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '事件ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `event_type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '事件类型',
  `event_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '事件名称',
  `properties` json NULL COMMENT '事件属性',
  `page_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '页面URL',
  `page_title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '页面标题',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `device_type` enum('desktop','mobile','tablet','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '设备类型',
  `browser` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '浏览器',
  `os` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '操作系统',
  `country` varchar(2) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '国家代码',
  `region` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '地区',
  `city` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '城市',
  `utm_source` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM来源',
  `utm_medium` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM媒介',
  `utm_campaign` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM活动',
  `utm_content` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM内容',
  `utm_term` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM关键词',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '事件时间',
  PRIMARY KEY (`id`, `created_at`) USING BTREE,
  UNIQUE INDEX `uk_analytics_events_id`(`event_id`, `created_at`) USING BTREE,
  INDEX `idx_analytics_events_user_id`(`user_id`) USING BTREE,
  INDEX `idx_analytics_events_session`(`session_id`) USING BTREE,
  INDEX `idx_analytics_events_type`(`event_type`) USING BTREE,
  INDEX `idx_analytics_events_name`(`event_name`) USING BTREE,
  INDEX `idx_analytics_events_device`(`device_type`) USING BTREE,
  INDEX `idx_analytics_events_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分析事件表' ROW_FORMAT = Dynamic PARTITION BY RANGE (UNIX_TIMESTAMP(created_at))
PARTITIONS 13
(PARTITION `p202401` VALUES LESS THAN (1706716800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202402` VALUES LESS THAN (1709222400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202403` VALUES LESS THAN (1711900800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202404` VALUES LESS THAN (1714492800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202405` VALUES LESS THAN (1717171200) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202406` VALUES LESS THAN (1719763200) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202407` VALUES LESS THAN (1722441600) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202408` VALUES LESS THAN (1725120000) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202409` VALUES LESS THAN (1727712000) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202410` VALUES LESS THAN (1730390400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202411` VALUES LESS THAN (1732982400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202412` VALUES LESS THAN (1735660800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p_future` VALUES LESS THAN (MAXVALUE) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 )
;

-- ----------------------------
-- Table structure for analytics_funnels
-- ----------------------------
DROP TABLE IF EXISTS `analytics_funnels`;
CREATE TABLE `analytics_funnels`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `funnel_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '漏斗名称',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话ID',
  `step_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '步骤名称',
  `step_order` tinyint(3) UNSIGNED NOT NULL COMMENT '步骤顺序',
  `completed` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否完成该步骤',
  `completion_time` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '完成时间（秒）',
  `properties` json NULL COMMENT '步骤属性',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '完成时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_funnels_user_id`(`user_id`) USING BTREE,
  INDEX `fk_funnels_session_id`(`session_id`) USING BTREE,
  INDEX `idx_funnels_name`(`funnel_name`) USING BTREE,
  INDEX `idx_funnels_step`(`step_name`) USING BTREE,
  INDEX `idx_funnels_order`(`step_order`) USING BTREE,
  INDEX `idx_funnels_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '转化漏斗表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_page_views
-- ----------------------------
DROP TABLE IF EXISTS `analytics_page_views`;
CREATE TABLE `analytics_page_views`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `page_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '页面URL',
  `page_title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '页面标题',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话ID',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `view_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '浏览时长（秒）',
  `scroll_depth` tinyint(3) UNSIGNED NULL DEFAULT NULL COMMENT '滚动深度（百分比）',
  `exit_page` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否退出页',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '浏览时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_page_views_user_id`(`user_id`) USING BTREE,
  INDEX `fk_page_views_session_id`(`session_id`) USING BTREE,
  INDEX `idx_page_views_url`(`page_url`(255)) USING BTREE,
  INDEX `idx_page_views_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '页面浏览统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_realtime
-- ----------------------------
DROP TABLE IF EXISTS `analytics_realtime`;
CREATE TABLE `analytics_realtime`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `metric_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '指标名称',
  `metric_value` decimal(15, 2) NOT NULL COMMENT '指标值',
  `dimensions` json NULL COMMENT '维度信息',
  `timestamp` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '时间戳',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_realtime_metric`(`metric_name`) USING BTREE,
  INDEX `idx_realtime_timestamp`(`timestamp`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '实时统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_reports
-- ----------------------------
DROP TABLE IF EXISTS `analytics_reports`;
CREATE TABLE `analytics_reports`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '报表ID',
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '报表名称',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '报表描述',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '创建人ID',
  `report_type` enum('standard','custom','scheduled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'custom' COMMENT '报表类型',
  `metrics` json NOT NULL COMMENT '指标配置',
  `dimensions` json NULL COMMENT '维度配置',
  `filters` json NULL COMMENT '筛选条件',
  `date_range` json NULL COMMENT '日期范围',
  `visualization` json NULL COMMENT '可视化配置',
  `schedule` json NULL COMMENT '调度配置',
  `is_public` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否公开',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `last_generated_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后生成时间',
  `file_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '报表文件URL',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_reports_created_by`(`created_by`) USING BTREE,
  INDEX `idx_reports_type`(`report_type`) USING BTREE,
  INDEX `idx_reports_public`(`is_public`) USING BTREE,
  INDEX `idx_reports_active`(`is_active`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '自定义报表表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_searches
-- ----------------------------
DROP TABLE IF EXISTS `analytics_searches`;
CREATE TABLE `analytics_searches`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `query` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '搜索查询',
  `normalized_query` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '标准化查询',
  `result_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '结果数量',
  `clicked_result` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否点击结果',
  `clicked_position` tinyint(3) UNSIGNED NULL DEFAULT NULL COMMENT '点击位置',
  `clicked_resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '点击的资源ID',
  `filters_used` json NULL COMMENT '使用的筛选器',
  `sort_order` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '排序方式',
  `search_time` decimal(6, 3) NULL DEFAULT NULL COMMENT '搜索耗时（秒）',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '搜索时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_searches_user_id`(`user_id`) USING BTREE,
  INDEX `fk_searches_session_id`(`session_id`) USING BTREE,
  INDEX `fk_searches_resource_id`(`clicked_resource_id`) USING BTREE,
  INDEX `idx_searches_query`(`query`(255)) USING BTREE,
  INDEX `idx_searches_result_count`(`result_count`) USING BTREE,
  INDEX `idx_searches_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '搜索统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for analytics_sessions
-- ----------------------------
DROP TABLE IF EXISTS `analytics_sessions`;
CREATE TABLE `analytics_sessions`  (
  `id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `device_type` enum('desktop','mobile','tablet','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '设备类型',
  `browser` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '浏览器',
  `os` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '操作系统',
  `country` varchar(2) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '国家代码',
  `region` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '地区',
  `city` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '城市',
  `landing_page` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '落地页',
  `exit_page` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '退出页',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `utm_source` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM来源',
  `utm_medium` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM媒介',
  `utm_campaign` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'UTM活动',
  `page_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '页面浏览数',
  `events_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '事件数量',
  `duration` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话时长（秒）',
  `is_bounce` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否跳出',
  `converted` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否转化',
  `conversion_value` decimal(10, 2) NULL DEFAULT NULL COMMENT '转化价值',
  `started_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '开始时间',
  `ended_at` timestamp(0) NULL DEFAULT NULL COMMENT '结束时间',
  `last_activity_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '最后活动时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_analytics_sessions_user_id`(`user_id`) USING BTREE,
  INDEX `idx_analytics_sessions_device`(`device_type`) USING BTREE,
  INDEX `idx_analytics_sessions_bounce`(`is_bounce`) USING BTREE,
  INDEX `idx_analytics_sessions_converted`(`converted`) USING BTREE,
  INDEX `idx_analytics_sessions_started_at`(`started_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户会话表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for api_rate_limits
-- ----------------------------
DROP TABLE IF EXISTS `api_rate_limits`;
CREATE TABLE `api_rate_limits`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `identifier` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '限流标识（IP/用户ID/API Key）',
  `endpoint` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'API端点',
  `method` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'HTTP方法',
  `requests_count` int(10) UNSIGNED NOT NULL DEFAULT 1 COMMENT '请求次数',
  `window_start` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '时间窗口开始',
  `window_end` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '时间窗口结束',
  `limit_exceeded` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否超出限制',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_rate_limits`(`identifier`, `endpoint`, `method`, `window_start`) USING BTREE,
  INDEX `idx_rate_limits_identifier`(`identifier`) USING BTREE,
  INDEX `idx_rate_limits_endpoint`(`endpoint`) USING BTREE,
  INDEX `idx_rate_limits_window_end`(`window_end`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = 'API限流表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for batch_download_items
-- ----------------------------
DROP TABLE IF EXISTS `batch_download_items`;
CREATE TABLE `batch_download_items`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `batch_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '批量下载ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `download_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '下载任务ID',
  `status` enum('pending','downloading','completed','failed','skipped') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '状态',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_batch_items_batch_id`(`batch_id`) USING BTREE,
  INDEX `fk_batch_items_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_batch_items_download_id`(`download_id`) USING BTREE,
  INDEX `idx_batch_items_status`(`status`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '批量下载项目表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for batch_downloads
-- ----------------------------
DROP TABLE IF EXISTS `batch_downloads`;
CREATE TABLE `batch_downloads`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '批量下载ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '批量下载名称',
  `total_files` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总文件数',
  `completed_files` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '完成文件数',
  `failed_files` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '失败文件数',
  `total_size` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总大小（字节）',
  `downloaded_size` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已下载大小（字节）',
  `status` enum('pending','downloading','paused','completed','failed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '状态',
  `progress` decimal(5, 2) NOT NULL COMMENT '进度（百分比）',
  `create_archive` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否创建压缩包',
  `archive_format` enum('zip','tar','7z') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '压缩格式',
  `archive_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '压缩包路径',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_batch_downloads_user_id`(`user_id`) USING BTREE,
  INDEX `idx_batch_downloads_status`(`status`) USING BTREE,
  INDEX `idx_batch_downloads_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '批量下载表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_abandonment_analysis
-- ----------------------------
DROP TABLE IF EXISTS `cart_abandonment_analysis`;
CREATE TABLE `cart_abandonment_analysis`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `items_count` int(10) UNSIGNED NOT NULL COMMENT '商品数量',
  `total_value` decimal(10, 2) NOT NULL COMMENT '总价值',
  `abandonment_stage` enum('browse','add_to_cart','checkout_start','payment_info','payment_failed') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '弃购阶段',
  `time_in_cart` int(10) UNSIGNED NOT NULL COMMENT '在购物车停留时间（秒）',
  `page_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '页面浏览次数',
  `device_type` enum('desktop','mobile','tablet','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '设备类型',
  `traffic_source` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '流量来源',
  `exit_page` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '退出页面',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `location_info` json NULL COMMENT '地理位置信息',
  `abandoned_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '弃购时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_abandonment_user_id`(`user_id`) USING BTREE,
  INDEX `idx_abandonment_session_id`(`session_id`) USING BTREE,
  INDEX `idx_abandonment_stage`(`abandonment_stage`) USING BTREE,
  INDEX `idx_abandonment_value`(`total_value`) USING BTREE,
  INDEX `idx_abandonment_time`(`abandoned_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车弃购分析表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_items
-- ----------------------------
DROP TABLE IF EXISTS `cart_items`;
CREATE TABLE `cart_items`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `quantity` int(10) UNSIGNED NOT NULL DEFAULT 1 COMMENT '数量',
  `unit_price` decimal(8, 2) NOT NULL COMMENT '单价',
  `total_price` decimal(10, 2) NOT NULL COMMENT '总价',
  `added_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '添加时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_cart_items`(`user_id`, `resource_id`) USING BTREE,
  INDEX `fk_cart_items_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_cart_items_added_at`(`added_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车商品表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_operation_logs
-- ----------------------------
DROP TABLE IF EXISTS `cart_operation_logs`;
CREATE TABLE `cart_operation_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `operation` enum('add','remove','update_quantity','clear','merge') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '操作类型',
  `old_quantity` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '原数量',
  `new_quantity` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '新数量',
  `price_at_time` decimal(8, 2) NULL DEFAULT NULL COMMENT '操作时价格',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '操作时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_cart_logs_user_id`(`user_id`) USING BTREE,
  INDEX `fk_cart_logs_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_cart_logs_session_id`(`session_id`) USING BTREE,
  INDEX `idx_cart_logs_operation`(`operation`) USING BTREE,
  INDEX `idx_cart_logs_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车操作日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_recommendations
-- ----------------------------
DROP TABLE IF EXISTS `cart_recommendations`;
CREATE TABLE `cart_recommendations`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `recommended_resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐资源ID',
  `recommendation_type` enum('frequently_bought_together','similar_items','complementary','upsell') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐类型',
  `source_resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '源资源ID',
  `score` decimal(5, 4) NOT NULL COMMENT '推荐分数',
  `reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '推荐理由',
  `position` tinyint(3) UNSIGNED NOT NULL COMMENT '推荐位置',
  `clicked` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否被点击',
  `added_to_cart` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否添加到购物车',
  `purchased` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否购买',
  `clicked_at` timestamp(0) NULL DEFAULT NULL COMMENT '点击时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '推荐时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_cart_recommendations_user_id`(`user_id`) USING BTREE,
  INDEX `fk_cart_recommendations_resource_id`(`recommended_resource_id`) USING BTREE,
  INDEX `fk_cart_recommendations_source_id`(`source_resource_id`) USING BTREE,
  INDEX `idx_cart_recommendations_type`(`recommendation_type`) USING BTREE,
  INDEX `idx_cart_recommendations_score`(`score`) USING BTREE,
  INDEX `idx_cart_recommendations_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车推荐表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_sessions
-- ----------------------------
DROP TABLE IF EXISTS `cart_sessions`;
CREATE TABLE `cart_sessions`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `quantity` int(10) UNSIGNED NOT NULL DEFAULT 1 COMMENT '数量',
  `unit_price` decimal(8, 2) NOT NULL COMMENT '单价',
  `total_price` decimal(10, 2) NOT NULL COMMENT '总价',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `added_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '添加时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_cart_sessions`(`session_id`, `resource_id`) USING BTREE,
  INDEX `fk_cart_sessions_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_cart_sessions_session_id`(`session_id`) USING BTREE,
  INDEX `idx_cart_sessions_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车会话表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for cart_stats
-- ----------------------------
DROP TABLE IF EXISTS `cart_stats`;
CREATE TABLE `cart_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `item_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '商品数量',
  `total_value` decimal(10, 2) NOT NULL COMMENT '总价值',
  `last_updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '最后更新时间',
  `first_item_added_at` timestamp(0) NULL DEFAULT NULL COMMENT '首次添加商品时间',
  `abandonment_reminders_sent` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已发送的弃购提醒次数',
  `last_reminder_sent_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后提醒发送时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_cart_stats_item_count`(`item_count`) USING BTREE,
  INDEX `idx_cart_stats_total_value`(`total_value`) USING BTREE,
  INDEX `idx_cart_stats_last_updated`(`last_updated_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '购物车统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for categories
-- ----------------------------
DROP TABLE IF EXISTS `categories`;
CREATE TABLE `categories`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类名称',
  `slug` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类标识符',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '分类描述',
  `icon` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分类图标URL',
  `banner` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分类横幅URL',
  `color` varchar(7) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分类颜色（十六进制）',
  `level` tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '分类层级',
  `parent_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '父分类ID',
  `path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类路径（用/分隔）',
  `sort_order` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序顺序',
  `resource_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '资源数量',
  `is_featured` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否精选分类',
  `status` enum('active','inactive','hidden') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active' COMMENT '分类状态',
  `seo_title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO标题',
  `seo_description` varchar(300) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO描述',
  `seo_keywords` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO关键词',
  `metadata` json NULL COMMENT '扩展元数据',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_categories_slug`(`slug`) USING BTREE,
  INDEX `fk_categories_parent_id`(`parent_id`) USING BTREE,
  INDEX `idx_categories_level`(`level`) USING BTREE,
  INDEX `idx_categories_status`(`status`) USING BTREE,
  INDEX `idx_categories_featured`(`is_featured`) USING BTREE,
  INDEX `idx_categories_sort_order`(`sort_order`) USING BTREE,
  INDEX `idx_categories_resource_count`(`resource_count`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for category_follows
-- ----------------------------
DROP TABLE IF EXISTS `category_follows`;
CREATE TABLE `category_follows`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `notification_enabled` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用通知',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '关注时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_category_follows`(`user_id`, `category_id`) USING BTREE,
  INDEX `fk_category_follows_category_id`(`category_id`) USING BTREE,
  INDEX `idx_category_follows_notification`(`notification_enabled`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类关注表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for category_relationships
-- ----------------------------
DROP TABLE IF EXISTS `category_relationships`;
CREATE TABLE `category_relationships`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `related_category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '相关分类ID',
  `relationship_type` enum('similar','complementary','alternative','parent_child') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '关系类型',
  `similarity_score` decimal(5, 4) NOT NULL COMMENT '相似度分数',
  `weight` tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '权重',
  `auto_generated` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否自动生成',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_category_relationships`(`category_id`, `related_category_id`, `relationship_type`) USING BTREE,
  INDEX `fk_category_relationships_related`(`related_category_id`) USING BTREE,
  INDEX `idx_category_relationships_type`(`relationship_type`) USING BTREE,
  INDEX `idx_category_relationships_score`(`similarity_score`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类推荐关系表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for category_stats
-- ----------------------------
DROP TABLE IF EXISTS `category_stats`;
CREATE TABLE `category_stats`  (
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `total_resources` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总资源数',
  `free_resources` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '免费资源数',
  `paid_resources` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '付费资源数',
  `average_price` decimal(8, 2) NOT NULL COMMENT '平均价格',
  `total_downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总下载次数',
  `total_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总浏览次数',
  `total_revenue` decimal(12, 2) NOT NULL COMMENT '总收入',
  `average_rating` decimal(3, 2) NOT NULL COMMENT '平均评分',
  `growth_rate` decimal(5, 2) NOT NULL COMMENT '增长率',
  `trending_score` decimal(8, 2) NOT NULL COMMENT '热度分数',
  `last_resource_added_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后添加资源时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`category_id`) USING BTREE,
  INDEX `idx_category_stats_resources`(`total_resources`) USING BTREE,
  INDEX `idx_category_stats_downloads`(`total_downloads`) USING BTREE,
  INDEX `idx_category_stats_revenue`(`total_revenue`) USING BTREE,
  INDEX `idx_category_stats_trending`(`trending_score`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for category_trends
-- ----------------------------
DROP TABLE IF EXISTS `category_trends`;
CREATE TABLE `category_trends`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `date` date NOT NULL COMMENT '统计日期',
  `views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '浏览次数',
  `unique_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '独立浏览次数',
  `downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `orders` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '订单数量',
  `revenue` decimal(10, 2) NOT NULL COMMENT '收入',
  `new_resources` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '新增资源数',
  `search_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '搜索次数',
  `conversion_rate` decimal(5, 2) NOT NULL COMMENT '转化率',
  `bounce_rate` decimal(5, 2) NOT NULL COMMENT '跳出率',
  `average_session_duration` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '平均会话时长',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_category_trends`(`category_id`, `date`) USING BTREE,
  INDEX `idx_category_trends_date`(`date`) USING BTREE,
  INDEX `idx_category_trends_views`(`views`) USING BTREE,
  INDEX `idx_category_trends_revenue`(`revenue`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类热门趋势表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for category_views
-- ----------------------------
DROP TABLE IF EXISTS `category_views`;
CREATE TABLE `category_views`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID（游客为NULL）',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `view_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '浏览时长（秒）',
  `page_depth` tinyint(3) UNSIGNED NULL DEFAULT 1 COMMENT '浏览深度',
  `resources_viewed` int(10) UNSIGNED NULL DEFAULT 0 COMMENT '浏览的资源数量',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '浏览时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_category_views_category_id`(`category_id`) USING BTREE,
  INDEX `fk_category_views_user_id`(`user_id`) USING BTREE,
  INDEX `idx_category_views_session`(`session_id`) USING BTREE,
  INDEX `idx_category_views_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分类浏览历史表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_helpful
-- ----------------------------
DROP TABLE IF EXISTS `comment_helpful`;
CREATE TABLE `comment_helpful`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `comment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `helpful` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否有用',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '标记时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_comment_helpful`(`comment_id`, `user_id`) USING BTREE,
  INDEX `fk_comment_helpful_user_id`(`user_id`) USING BTREE,
  INDEX `idx_comment_helpful_value`(`helpful`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论有用标记表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_likes
-- ----------------------------
DROP TABLE IF EXISTS `comment_likes`;
CREATE TABLE `comment_likes`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `comment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `type` enum('like','dislike') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '类型：点赞/踩',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_comment_likes`(`comment_id`, `user_id`) USING BTREE,
  INDEX `fk_comment_likes_user_id`(`user_id`) USING BTREE,
  INDEX `idx_comment_likes_type`(`type`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论点赞表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_moderation_logs
-- ----------------------------
DROP TABLE IF EXISTS `comment_moderation_logs`;
CREATE TABLE `comment_moderation_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `comment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `moderator_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '审核员ID',
  `action` enum('approve','hide','delete','feature','unfeature','edit') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '审核动作',
  `reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '审核原因',
  `old_status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '原状态',
  `new_status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '新状态',
  `notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '审核备注',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '审核时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_moderation_logs_comment_id`(`comment_id`) USING BTREE,
  INDEX `fk_moderation_logs_moderator_id`(`moderator_id`) USING BTREE,
  INDEX `idx_moderation_logs_action`(`action`) USING BTREE,
  INDEX `idx_moderation_logs_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论审核日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_quality_scores
-- ----------------------------
DROP TABLE IF EXISTS `comment_quality_scores`;
CREATE TABLE `comment_quality_scores`  (
  `comment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `length_score` decimal(3, 2) NOT NULL COMMENT '长度分数',
  `sentiment_score` decimal(3, 2) NOT NULL COMMENT '情感分数',
  `relevance_score` decimal(3, 2) NOT NULL COMMENT '相关性分数',
  `helpfulness_score` decimal(3, 2) NOT NULL COMMENT '有用性分数',
  `spam_score` decimal(3, 2) NOT NULL COMMENT '垃圾评论分数',
  `overall_score` decimal(3, 2) NOT NULL COMMENT '综合分数',
  `algorithm_version` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '算法版本',
  `calculated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '计算时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`comment_id`) USING BTREE,
  INDEX `idx_quality_scores_overall`(`overall_score`) USING BTREE,
  INDEX `idx_quality_scores_spam`(`spam_score`) USING BTREE,
  INDEX `idx_quality_scores_helpfulness`(`helpfulness_score`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论质量评分表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_reports
-- ----------------------------
DROP TABLE IF EXISTS `comment_reports`;
CREATE TABLE `comment_reports`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `comment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `reporter_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '举报人ID',
  `reason` enum('spam','inappropriate','harassment','copyright','fake','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '举报原因',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '详细描述',
  `status` enum('pending','investigating','resolved','rejected') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '处理状态',
  `admin_notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '管理员备注',
  `processed_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '处理人ID',
  `processed_at` timestamp(0) NULL DEFAULT NULL COMMENT '处理时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '举报时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_comment_reports_comment_id`(`comment_id`) USING BTREE,
  INDEX `fk_comment_reports_reporter_id`(`reporter_id`) USING BTREE,
  INDEX `fk_comment_reports_processed_by`(`processed_by`) USING BTREE,
  INDEX `idx_comment_reports_status`(`status`) USING BTREE,
  INDEX `idx_comment_reports_reason`(`reason`) USING BTREE,
  INDEX `idx_comment_reports_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论举报表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comment_stats
-- ----------------------------
DROP TABLE IF EXISTS `comment_stats`;
CREATE TABLE `comment_stats`  (
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `total_comments` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总评论数',
  `total_replies` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总回复数',
  `average_rating` decimal(3, 2) NOT NULL COMMENT '平均评分',
  `total_likes` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总点赞数',
  `total_dislikes` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总踩数',
  `helpful_comments` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '有用评论数',
  `rating_distribution` json NULL COMMENT '评分分布',
  `sentiment_score` decimal(5, 2) NULL DEFAULT NULL COMMENT '情感分数',
  `last_comment_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后评论时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`resource_id`) USING BTREE,
  INDEX `idx_comment_stats_total`(`total_comments`) USING BTREE,
  INDEX `idx_comment_stats_rating`(`average_rating`) USING BTREE,
  INDEX `idx_comment_stats_last_comment`(`last_comment_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for comments
-- ----------------------------
DROP TABLE IF EXISTS `comments`;
CREATE TABLE `comments`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `parent_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '父评论ID',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论内容',
  `rating` tinyint(3) UNSIGNED NULL DEFAULT NULL COMMENT '评分（1-5星）',
  `likes` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '点赞数',
  `dislikes` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '踩数',
  `reply_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '回复数量',
  `helpful_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '有用标记数',
  `status` enum('active','hidden','deleted','pending_review') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active' COMMENT '评论状态',
  `is_verified_purchase` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已验证购买',
  `is_featured` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否精选评论',
  `is_edited` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已编辑',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `metadata` json NULL COMMENT '扩展元数据',
  `moderated_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '审核人ID',
  `moderated_at` timestamp(0) NULL DEFAULT NULL COMMENT '审核时间',
  `moderation_reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '审核原因',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_comments_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_comments_user_id`(`user_id`) USING BTREE,
  INDEX `fk_comments_parent_id`(`parent_id`) USING BTREE,
  INDEX `fk_comments_moderated_by`(`moderated_by`) USING BTREE,
  INDEX `idx_comments_status`(`status`) USING BTREE,
  INDEX `idx_comments_rating`(`rating`) USING BTREE,
  INDEX `idx_comments_likes`(`likes`) USING BTREE,
  INDEX `idx_comments_featured`(`is_featured`) USING BTREE,
  INDEX `idx_comments_created_at`(`created_at`) USING BTREE,
  INDEX `idx_comments_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '评论表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for coupon_usages
-- ----------------------------
DROP TABLE IF EXISTS `coupon_usages`;
CREATE TABLE `coupon_usages`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `coupon_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '优惠券ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `discount_amount` decimal(8, 2) NOT NULL COMMENT '折扣金额',
  `used_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '使用时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_coupon_usages_coupon_id`(`coupon_id`) USING BTREE,
  INDEX `fk_coupon_usages_user_id`(`user_id`) USING BTREE,
  INDEX `fk_coupon_usages_order_id`(`order_id`) USING BTREE,
  INDEX `idx_coupon_usages_used_at`(`used_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '优惠券使用记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for coupons
-- ----------------------------
DROP TABLE IF EXISTS `coupons`;
CREATE TABLE `coupons`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '优惠券ID',
  `code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '优惠券代码',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '优惠券名称',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '优惠券描述',
  `type` enum('percentage','fixed','free_shipping') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '优惠券类型',
  `value` decimal(8, 2) NOT NULL COMMENT '优惠值',
  `min_amount` decimal(8, 2) NULL DEFAULT NULL COMMENT '最低消费金额',
  `max_discount` decimal(8, 2) NULL DEFAULT NULL COMMENT '最大折扣金额',
  `usage_limit` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '使用次数限制',
  `usage_limit_per_user` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '每用户使用次数限制',
  `used_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已使用次数',
  `applicable_categories` json NULL COMMENT '适用分类',
  `applicable_resources` json NULL COMMENT '适用资源',
  `user_restrictions` json NULL COMMENT '用户限制',
  `status` enum('active','inactive','expired') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active' COMMENT '优惠券状态',
  `starts_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '开始时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '创建人ID',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_coupons_code`(`code`) USING BTREE,
  INDEX `fk_coupons_created_by`(`created_by`) USING BTREE,
  INDEX `idx_coupons_type`(`type`) USING BTREE,
  INDEX `idx_coupons_status`(`status`) USING BTREE,
  INDEX `idx_coupons_starts_at`(`starts_at`) USING BTREE,
  INDEX `idx_coupons_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '优惠券表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for download_chunks
-- ----------------------------
DROP TABLE IF EXISTS `download_chunks`;
CREATE TABLE `download_chunks`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `download_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '下载ID',
  `chunk_index` int(10) UNSIGNED NOT NULL COMMENT '分块索引',
  `start_byte` bigint(20) UNSIGNED NOT NULL COMMENT '开始字节',
  `end_byte` bigint(20) UNSIGNED NOT NULL COMMENT '结束字节',
  `chunk_size` int(10) UNSIGNED NOT NULL COMMENT '分块大小',
  `downloaded_size` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已下载大小',
  `status` enum('pending','downloading','completed','failed') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '分块状态',
  `checksum` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '校验和',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_download_chunks`(`download_id`, `chunk_index`) USING BTREE,
  INDEX `idx_download_chunks_status`(`status`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '下载分块表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for download_history
-- ----------------------------
DROP TABLE IF EXISTS `download_history`;
CREATE TABLE `download_history`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `download_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '下载任务ID',
  `file_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件名',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小',
  `download_method` enum('direct','torrent','cloud') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'direct' COMMENT '下载方式',
  `download_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '下载耗时（秒）',
  `average_speed` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '平均速度（字节/秒）',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `device_info` json NULL COMMENT '设备信息',
  `location_info` json NULL COMMENT '地理位置信息',
  `completed_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '完成时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_download_history_user_id`(`user_id`) USING BTREE,
  INDEX `fk_download_history_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_download_history_download_id`(`download_id`) USING BTREE,
  INDEX `idx_download_history_method`(`download_method`) USING BTREE,
  INDEX `idx_download_history_completed_at`(`completed_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '下载历史表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for download_limits
-- ----------------------------
DROP TABLE IF EXISTS `download_limits`;
CREATE TABLE `download_limits`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID（NULL表示全局限制）',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '资源ID（NULL表示用户级限制）',
  `limit_type` enum('daily','monthly','total','concurrent') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '限制类型',
  `limit_value` int(10) UNSIGNED NOT NULL COMMENT '限制值',
  `used_value` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已使用值',
  `reset_period` enum('daily','weekly','monthly','never') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'daily' COMMENT '重置周期',
  `last_reset_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后重置时间',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_download_limits_user_id`(`user_id`) USING BTREE,
  INDEX `fk_download_limits_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_download_limits_type`(`limit_type`) USING BTREE,
  INDEX `idx_download_limits_active`(`is_active`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '下载限制表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for download_stats
-- ----------------------------
DROP TABLE IF EXISTS `download_stats`;
CREATE TABLE `download_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `total_downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总下载数',
  `completed_downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '完成下载数',
  `failed_downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '失败下载数',
  `total_size` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总下载大小（字节）',
  `average_speed` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '平均下载速度（字节/秒）',
  `total_time` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总下载时间（秒）',
  `last_download_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后下载时间',
  `most_downloaded_category` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '最常下载的分类',
  `most_downloaded_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '最常下载的类型',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_download_stats_total`(`total_downloads`) USING BTREE,
  INDEX `idx_download_stats_size`(`total_size`) USING BTREE,
  INDEX `idx_download_stats_last_download`(`last_download_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '下载统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for downloads
-- ----------------------------
DROP TABLE IF EXISTS `downloads`;
CREATE TABLE `downloads`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '下载ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '订单ID',
  `file_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '文件ID',
  `file_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件名',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小（字节）',
  `downloaded_size` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已下载大小（字节）',
  `status` enum('pending','downloading','paused','completed','failed','cancelled','expired') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '下载状态',
  `progress` decimal(5, 2) NOT NULL COMMENT '下载进度（百分比）',
  `speed` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '下载速度（字节/秒）',
  `remaining_time` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '剩余时间（秒）',
  `quality` enum('low','medium','high','original') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'original' COMMENT '下载质量',
  `download_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '下载链接',
  `download_token` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '下载令牌',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `download_limit` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '下载次数限制',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `max_retries` tinyint(3) UNSIGNED NOT NULL DEFAULT 3 COMMENT '最大重试次数',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `paused_at` timestamp(0) NULL DEFAULT NULL COMMENT '暂停时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_downloads_user_id`(`user_id`) USING BTREE,
  INDEX `fk_downloads_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_downloads_order_id`(`order_id`) USING BTREE,
  INDEX `fk_downloads_file_id`(`file_id`) USING BTREE,
  INDEX `idx_downloads_status`(`status`) USING BTREE,
  INDEX `idx_downloads_progress`(`progress`) USING BTREE,
  INDEX `idx_downloads_created_at`(`created_at`) USING BTREE,
  INDEX `idx_downloads_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '下载任务表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for email_verifications
-- ----------------------------
DROP TABLE IF EXISTS `email_verifications`;
CREATE TABLE `email_verifications`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '邮箱地址',
  `token` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '验证令牌',
  `verified` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已验证',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `verified_at` timestamp(0) NULL DEFAULT NULL COMMENT '验证时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_email_verification_user_id`(`user_id`) USING BTREE,
  INDEX `idx_email_verification_token`(`token`) USING BTREE,
  INDEX `idx_email_verification_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '邮箱验证表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_folder_access_logs
-- ----------------------------
DROP TABLE IF EXISTS `favorite_folder_access_logs`;
CREATE TABLE `favorite_folder_access_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `folder_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏夹ID',
  `share_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分享ID',
  `visitor_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '访问者ID',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `action` enum('view','download','share') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '访问动作',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '资源ID（下载时）',
  `access_time` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '访问时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_folder_access_folder_id`(`folder_id`) USING BTREE,
  INDEX `fk_folder_access_share_id`(`share_id`) USING BTREE,
  INDEX `fk_folder_access_visitor_id`(`visitor_id`) USING BTREE,
  INDEX `fk_folder_access_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_folder_access_action`(`action`) USING BTREE,
  INDEX `idx_folder_access_time`(`access_time`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏夹访问日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_folder_shares
-- ----------------------------
DROP TABLE IF EXISTS `favorite_folder_shares`;
CREATE TABLE `favorite_folder_shares`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分享ID',
  `folder_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏夹ID',
  `share_token` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分享令牌',
  `share_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分享链接',
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '访问密码',
  `view_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '浏览次数',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `allows_download` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否允许下载',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_folder_shares_token`(`share_token`) USING BTREE,
  INDEX `fk_folder_shares_folder_id`(`folder_id`) USING BTREE,
  INDEX `idx_folder_shares_active`(`is_active`) USING BTREE,
  INDEX `idx_folder_shares_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏夹分享表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_folders
-- ----------------------------
DROP TABLE IF EXISTS `favorite_folders`;
CREATE TABLE `favorite_folders`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏夹ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏夹名称',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '收藏夹描述',
  `color` varchar(7) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT '#6B7280' COMMENT '收藏夹颜色',
  `is_default` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否默认收藏夹',
  `is_public` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否公开',
  `sort_order` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序顺序',
  `resource_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '资源数量',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_favorite_folders_user_id`(`user_id`) USING BTREE,
  INDEX `idx_favorite_folders_default`(`is_default`) USING BTREE,
  INDEX `idx_favorite_folders_public`(`is_public`) USING BTREE,
  INDEX `idx_favorite_folders_sort`(`sort_order`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏夹分组表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_import_export_logs
-- ----------------------------
DROP TABLE IF EXISTS `favorite_import_export_logs`;
CREATE TABLE `favorite_import_export_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `operation` enum('import','export') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '操作类型',
  `format` enum('json','csv','xml') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件格式',
  `file_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '文件路径',
  `total_items` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总项目数',
  `processed_items` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已处理项目数',
  `success_items` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '成功项目数',
  `failed_items` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '失败项目数',
  `status` enum('pending','processing','completed','failed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '状态',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_import_export_user_id`(`user_id`) USING BTREE,
  INDEX `idx_import_export_operation`(`operation`) USING BTREE,
  INDEX `idx_import_export_status`(`status`) USING BTREE,
  INDEX `idx_import_export_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏导入导出记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_recommendations
-- ----------------------------
DROP TABLE IF EXISTS `favorite_recommendations`;
CREATE TABLE `favorite_recommendations`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `recommended_resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐资源ID',
  `recommendation_type` enum('similar_favorites','category_trending','author_new','price_drop') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐类型',
  `source_favorite_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '源收藏ID',
  `score` decimal(5, 4) NOT NULL COMMENT '推荐分数',
  `reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '推荐理由',
  `clicked` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否被点击',
  `favorited` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否被收藏',
  `purchased` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否被购买',
  `clicked_at` timestamp(0) NULL DEFAULT NULL COMMENT '点击时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '推荐时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_fav_recommendations_user_id`(`user_id`) USING BTREE,
  INDEX `fk_fav_recommendations_resource_id`(`recommended_resource_id`) USING BTREE,
  INDEX `fk_fav_recommendations_source_id`(`source_favorite_id`) USING BTREE,
  INDEX `idx_fav_recommendations_type`(`recommendation_type`) USING BTREE,
  INDEX `idx_fav_recommendations_score`(`score`) USING BTREE,
  INDEX `idx_fav_recommendations_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏推荐表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorite_stats
-- ----------------------------
DROP TABLE IF EXISTS `favorite_stats`;
CREATE TABLE `favorite_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `total_favorites` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总收藏数',
  `total_folders` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '收藏夹数量',
  `total_value` decimal(12, 2) NOT NULL COMMENT '收藏资源总价值',
  `average_price` decimal(8, 2) NOT NULL COMMENT '平均价格',
  `most_favorited_category` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '最常收藏的分类',
  `most_favorited_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '最常收藏的类型',
  `last_favorited_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后收藏时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_favorite_stats_total`(`total_favorites`) USING BTREE,
  INDEX `idx_favorite_stats_value`(`total_value`) USING BTREE,
  INDEX `idx_favorite_stats_last_favorited`(`last_favorited_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for favorites
-- ----------------------------
DROP TABLE IF EXISTS `favorites`;
CREATE TABLE `favorites`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `folder_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '收藏夹ID',
  `notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '收藏备注',
  `tags` json NULL COMMENT '个人标签',
  `is_private` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否私有收藏',
  `sort_order` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序顺序',
  `favorited_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '收藏时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_favorites`(`user_id`, `resource_id`) USING BTREE,
  INDEX `fk_favorites_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_favorites_folder_id`(`folder_id`) USING BTREE,
  INDEX `idx_favorites_private`(`is_private`) USING BTREE,
  INDEX `idx_favorites_favorited_at`(`favorited_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '收藏表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for file_access_logs
-- ----------------------------
DROP TABLE IF EXISTS `file_access_logs`;
CREATE TABLE `file_access_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `file_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '访问用户ID',
  `action` enum('view','download','preview','thumbnail') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '访问动作',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `response_size` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '响应大小（字节）',
  `response_time` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '响应时间（毫秒）',
  `status_code` int(10) UNSIGNED NULL DEFAULT NULL COMMENT 'HTTP状态码',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '访问时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_file_access_file_id`(`file_id`) USING BTREE,
  INDEX `fk_file_access_user_id`(`user_id`) USING BTREE,
  INDEX `idx_file_access_action`(`action`) USING BTREE,
  INDEX `idx_file_access_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '文件访问日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for file_processing_tasks
-- ----------------------------
DROP TABLE IF EXISTS `file_processing_tasks`;
CREATE TABLE `file_processing_tasks`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务ID',
  `file_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件ID',
  `task_type` enum('thumbnail','preview','compress','convert','scan','extract') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务类型',
  `status` enum('pending','processing','completed','failed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '任务状态',
  `priority` tinyint(3) UNSIGNED NOT NULL DEFAULT 5 COMMENT '优先级（1-10）',
  `input_params` json NULL COMMENT '输入参数',
  `output_data` json NULL COMMENT '输出数据',
  `progress` decimal(5, 2) NOT NULL COMMENT '处理进度（百分比）',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `max_retries` tinyint(3) UNSIGNED NOT NULL DEFAULT 3 COMMENT '最大重试次数',
  `worker_id` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '处理器ID',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_processing_tasks_file_id`(`file_id`) USING BTREE,
  INDEX `idx_processing_tasks_type`(`task_type`) USING BTREE,
  INDEX `idx_processing_tasks_status`(`status`) USING BTREE,
  INDEX `idx_processing_tasks_priority`(`priority`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '文件处理任务表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for file_stats
-- ----------------------------
DROP TABLE IF EXISTS `file_stats`;
CREATE TABLE `file_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `total_files` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总文件数',
  `total_size` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总文件大小（字节）',
  `uploaded_today` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '今日上传数',
  `uploaded_this_month` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '本月上传数',
  `storage_quota` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '存储配额（字节）',
  `used_storage` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已使用存储（字节）',
  `bandwidth_quota` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '带宽配额（字节/月）',
  `used_bandwidth` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已使用带宽（字节）',
  `last_upload_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后上传时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_file_stats_total_size`(`total_size`) USING BTREE,
  INDEX `idx_file_stats_last_upload`(`last_upload_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '文件统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for file_storage_configs
-- ----------------------------
DROP TABLE IF EXISTS `file_storage_configs`;
CREATE TABLE `file_storage_configs`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '配置ID',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '配置名称',
  `provider` enum('local','s3','oss','cos','qiniu','upyun') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '存储提供商',
  `config` json NOT NULL COMMENT '配置参数',
  `is_default` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否默认配置',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `max_file_size` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '最大文件大小（字节）',
  `allowed_types` json NULL COMMENT '允许的文件类型',
  `bandwidth_limit` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '带宽限制（字节/秒）',
  `storage_quota` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '存储配额（字节）',
  `used_storage` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已使用存储（字节）',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_storage_configs_provider`(`provider`) USING BTREE,
  INDEX `idx_storage_configs_default`(`is_default`) USING BTREE,
  INDEX `idx_storage_configs_active`(`is_active`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '文件存储配置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for files
-- ----------------------------
DROP TABLE IF EXISTS `files`;
CREATE TABLE `files`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件ID',
  `upload_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '上传任务ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传用户ID',
  `file_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件名',
  `original_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '原始文件名',
  `file_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件路径',
  `file_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件访问URL',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小（字节）',
  `file_type` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件类型',
  `mime_type` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'MIME类型',
  `file_hash` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件哈希值',
  `thumbnail_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '缩略图URL',
  `preview_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '预览URL',
  `purpose` enum('avatar','resource_content','thumbnail','attachment','temp') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件用途',
  `status` enum('uploading','processing','completed','failed','deleted') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'uploading' COMMENT '文件状态',
  `storage_provider` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'local' COMMENT '存储提供商',
  `storage_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '存储路径',
  `metadata` json NULL COMMENT '文件元数据',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `last_accessed_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后访问时间',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_files_hash`(`file_hash`) USING BTREE,
  INDEX `fk_files_upload_id`(`upload_id`) USING BTREE,
  INDEX `fk_files_user_id`(`user_id`) USING BTREE,
  INDEX `idx_files_type`(`file_type`) USING BTREE,
  INDEX `idx_files_purpose`(`purpose`) USING BTREE,
  INDEX `idx_files_status`(`status`) USING BTREE,
  INDEX `idx_files_created_at`(`created_at`) USING BTREE,
  INDEX `idx_files_expires_at`(`expires_at`) USING BTREE,
  INDEX `idx_files_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '文件表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for invoices
-- ----------------------------
DROP TABLE IF EXISTS `invoices`;
CREATE TABLE `invoices`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '发票ID',
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `invoice_number` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '发票号码',
  `invoice_type` enum('receipt','vat_invoice','special_invoice') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'receipt' COMMENT '发票类型',
  `status` enum('pending','issued','sent','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '发票状态',
  `amount` decimal(10, 2) NOT NULL COMMENT '发票金额',
  `tax_amount` decimal(8, 2) NOT NULL COMMENT '税额',
  `currency` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `billing_info` json NOT NULL COMMENT '开票信息',
  `items` json NOT NULL COMMENT '发票项目',
  `file_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '发票文件URL',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `issued_at` timestamp(0) NULL DEFAULT NULL COMMENT '开具时间',
  `sent_at` timestamp(0) NULL DEFAULT NULL COMMENT '发送时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_invoices_number`(`invoice_number`) USING BTREE,
  INDEX `fk_invoices_order_id`(`order_id`) USING BTREE,
  INDEX `idx_invoices_status`(`status`) USING BTREE,
  INDEX `idx_invoices_type`(`invoice_type`) USING BTREE,
  INDEX `idx_invoices_amount`(`amount`) USING BTREE,
  INDEX `idx_invoices_issued_at`(`issued_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '发票表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notification_delivery_logs
-- ----------------------------
DROP TABLE IF EXISTS `notification_delivery_logs`;
CREATE TABLE `notification_delivery_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `notification_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知ID',
  `channel` enum('in_app','email','sms','push') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '发送渠道',
  `recipient` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '接收者（邮箱/手机号/推送端点等）',
  `status` enum('pending','sent','delivered','failed','bounced','rejected') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '发送状态',
  `provider` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '服务提供商',
  `provider_message_id` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '提供商消息ID',
  `error_code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '错误代码',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `sent_at` timestamp(0) NULL DEFAULT NULL COMMENT '发送时间',
  `delivered_at` timestamp(0) NULL DEFAULT NULL COMMENT '送达时间',
  `opened_at` timestamp(0) NULL DEFAULT NULL COMMENT '打开时间',
  `clicked_at` timestamp(0) NULL DEFAULT NULL COMMENT '点击时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_delivery_logs_notification_id`(`notification_id`) USING BTREE,
  INDEX `idx_delivery_logs_channel`(`channel`) USING BTREE,
  INDEX `idx_delivery_logs_status`(`status`) USING BTREE,
  INDEX `idx_delivery_logs_sent_at`(`sent_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知发送记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notification_queue
-- ----------------------------
DROP TABLE IF EXISTS `notification_queue`;
CREATE TABLE `notification_queue`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `notification_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知ID',
  `channel` enum('in_app','email','sms','push') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '发送渠道',
  `priority` enum('low','medium','high','urgent') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'medium' COMMENT '优先级',
  `scheduled_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '计划发送时间',
  `attempts` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '尝试次数',
  `max_attempts` tinyint(3) UNSIGNED NOT NULL DEFAULT 3 COMMENT '最大尝试次数',
  `status` enum('pending','processing','sent','failed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '状态',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `processed_at` timestamp(0) NULL DEFAULT NULL COMMENT '处理时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_queue_notification_id`(`notification_id`) USING BTREE,
  INDEX `idx_queue_channel`(`channel`) USING BTREE,
  INDEX `idx_queue_priority`(`priority`) USING BTREE,
  INDEX `idx_queue_status`(`status`) USING BTREE,
  INDEX `idx_queue_scheduled_at`(`scheduled_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知队列表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notification_settings
-- ----------------------------
DROP TABLE IF EXISTS `notification_settings`;
CREATE TABLE `notification_settings`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `email_enabled` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用邮件通知',
  `email_frequency` enum('immediate','daily','weekly','never') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'immediate' COMMENT '邮件通知频率',
  `push_enabled` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用推送通知',
  `sms_enabled` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用短信通知',
  `in_app_enabled` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用应用内通知',
  `type_settings` json NULL COMMENT '分类型通知设置',
  `quiet_hours_start` time(0) NULL DEFAULT NULL COMMENT '免打扰开始时间',
  `quiet_hours_end` time(0) NULL DEFAULT NULL COMMENT '免打扰结束时间',
  `timezone` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'Asia/Shanghai' COMMENT '时区',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_notification_settings_email`(`email_enabled`) USING BTREE,
  INDEX `idx_notification_settings_push`(`push_enabled`) USING BTREE,
  INDEX `idx_notification_settings_sms`(`sms_enabled`) USING BTREE,
  INDEX `idx_notification_settings_in_app`(`in_app_enabled`) USING BTREE,
  INDEX `idx_notification_settings_created_at`(`created_at`) USING BTREE,
  INDEX `idx_notification_settings_updated_at`(`updated_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知设置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notification_stats
-- ----------------------------
DROP TABLE IF EXISTS `notification_stats`;
CREATE TABLE `notification_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `total_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '总通知数',
  `unread_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '未读通知数',
  `read_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已读通知数',
  `clicked_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已点击通知数',
  `email_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '邮件通知数',
  `push_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '推送通知数',
  `sms_notifications` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '短信通知数',
  `last_notification_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后通知时间',
  `last_read_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后阅读时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_notification_stats_unread`(`unread_notifications`) USING BTREE,
  INDEX `idx_notification_stats_last_notification`(`last_notification_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notification_templates
-- ----------------------------
DROP TABLE IF EXISTS `notification_templates`;
CREATE TABLE `notification_templates`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '模板ID',
  `type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知类型',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '模板名称',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '模板描述',
  `channel` enum('in_app','email','sms','push') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知渠道',
  `language` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'zh-CN' COMMENT '语言',
  `subject_template` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '主题模板',
  `content_template` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '内容模板',
  `variables` json NULL COMMENT '模板变量',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `version` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1.0' COMMENT '版本号',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '创建人ID',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_notification_templates`(`type`, `channel`, `language`) USING BTREE,
  INDEX `fk_templates_created_by`(`created_by`) USING BTREE,
  INDEX `idx_templates_type`(`type`) USING BTREE,
  INDEX `idx_templates_channel`(`channel`) USING BTREE,
  INDEX `idx_templates_active`(`is_active`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知模板表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for notifications
-- ----------------------------
DROP TABLE IF EXISTS `notifications`;
CREATE TABLE `notifications`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知类型',
  `title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知标题',
  `message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '通知内容',
  `data` json NULL COMMENT '通知数据',
  `priority` enum('low','medium','high','urgent') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'medium' COMMENT '优先级',
  `channel` enum('in_app','email','sms','push') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'in_app' COMMENT '通知渠道',
  `read` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已读',
  `read_at` timestamp(0) NULL DEFAULT NULL COMMENT '阅读时间',
  `clicked` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已点击',
  `clicked_at` timestamp(0) NULL DEFAULT NULL COMMENT '点击时间',
  `actions` json NULL COMMENT '操作按钮',
  `metadata` json NULL COMMENT '元数据',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_notifications_user_id`(`user_id`) USING BTREE,
  INDEX `idx_notifications_type`(`type`) USING BTREE,
  INDEX `idx_notifications_priority`(`priority`) USING BTREE,
  INDEX `idx_notifications_channel`(`channel`) USING BTREE,
  INDEX `idx_notifications_read`(`read`) USING BTREE,
  INDEX `idx_notifications_created_at`(`created_at`) USING BTREE,
  INDEX `idx_notifications_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通知表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for order_items
-- ----------------------------
DROP TABLE IF EXISTS `order_items`;
CREATE TABLE `order_items`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `resource_title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源标题',
  `resource_thumbnail` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '资源缩略图',
  `unit_price` decimal(8, 2) NOT NULL COMMENT '单价',
  `original_price` decimal(8, 2) NULL DEFAULT NULL COMMENT '原价',
  `quantity` int(10) UNSIGNED NOT NULL DEFAULT 1 COMMENT '数量',
  `total_price` decimal(10, 2) NOT NULL COMMENT '总价',
  `discount_amount` decimal(8, 2) NOT NULL COMMENT '折扣金额',
  `resource_snapshot` json NULL COMMENT '资源快照',
  `download_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '下载链接',
  `download_expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '下载链接过期时间',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `download_limit` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '下载次数限制',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_order_items_order_id`(`order_id`) USING BTREE,
  INDEX `fk_order_items_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_order_items_total_price`(`total_price`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '订单商品表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for orders
-- ----------------------------
DROP TABLE IF EXISTS `orders`;
CREATE TABLE `orders`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `order_number` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单号',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `status` enum('pending','paid','failed','cancelled','refunded','expired') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '订单状态',
  `payment_status` enum('pending','processing','completed','failed','cancelled','refunded') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '支付状态',
  `payment_method` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付方式',
  `payment_provider` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '支付提供商',
  `currency` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `subtotal` decimal(10, 2) NOT NULL COMMENT '小计金额',
  `discount_amount` decimal(10, 2) NOT NULL COMMENT '折扣金额',
  `tax_amount` decimal(10, 2) NOT NULL COMMENT '税费',
  `total_amount` decimal(10, 2) NOT NULL COMMENT '总金额',
  `paid_amount` decimal(10, 2) NOT NULL COMMENT '已支付金额',
  `refund_amount` decimal(10, 2) NOT NULL COMMENT '退款金额',
  `coupon_code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '优惠券代码',
  `coupon_discount` decimal(10, 2) NOT NULL COMMENT '优惠券折扣',
  `billing_address` json NULL COMMENT '账单地址',
  `payment_data` json NULL COMMENT '支付数据',
  `transaction_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '交易ID',
  `payment_intent_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '支付意图ID',
  `notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '订单备注',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `paid_at` timestamp(0) NULL DEFAULT NULL COMMENT '支付时间',
  `cancelled_at` timestamp(0) NULL DEFAULT NULL COMMENT '取消时间',
  `refunded_at` timestamp(0) NULL DEFAULT NULL COMMENT '退款时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_orders_number`(`order_number`) USING BTREE,
  INDEX `fk_orders_user_id`(`user_id`) USING BTREE,
  INDEX `idx_orders_status`(`status`) USING BTREE,
  INDEX `idx_orders_payment_status`(`payment_status`) USING BTREE,
  INDEX `idx_orders_payment_method`(`payment_method`) USING BTREE,
  INDEX `idx_orders_total_amount`(`total_amount`) USING BTREE,
  INDEX `idx_orders_created_at`(`created_at`) USING BTREE,
  INDEX `idx_orders_paid_at`(`paid_at`) USING BTREE,
  INDEX `idx_orders_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '订单表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for password_resets
-- ----------------------------
DROP TABLE IF EXISTS `password_resets`;
CREATE TABLE `password_resets`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '邮箱地址',
  `token` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '重置令牌',
  `used` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已使用',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `used_at` timestamp(0) NULL DEFAULT NULL COMMENT '使用时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_password_resets_email`(`email`) USING BTREE,
  INDEX `idx_password_resets_token`(`token`) USING BTREE,
  INDEX `idx_password_resets_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '密码重置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for payments
-- ----------------------------
DROP TABLE IF EXISTS `payments`;
CREATE TABLE `payments`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付ID',
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `payment_method` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付方式',
  `payment_provider` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付提供商',
  `provider_transaction_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '第三方交易ID',
  `payment_intent_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '支付意图ID',
  `amount` decimal(10, 2) NOT NULL COMMENT '支付金额',
  `currency` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `fee` decimal(8, 2) NOT NULL COMMENT '手续费',
  `status` enum('pending','processing','completed','failed','cancelled','refunded') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '支付状态',
  `failure_reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '失败原因',
  `gateway_response` json NULL COMMENT '网关响应',
  `metadata` json NULL COMMENT '元数据',
  `processed_at` timestamp(0) NULL DEFAULT NULL COMMENT '处理时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_payments_order_id`(`order_id`) USING BTREE,
  INDEX `idx_payments_status`(`status`) USING BTREE,
  INDEX `idx_payments_method`(`payment_method`) USING BTREE,
  INDEX `idx_payments_provider`(`payment_provider`) USING BTREE,
  INDEX `idx_payments_amount`(`amount`) USING BTREE,
  INDEX `idx_payments_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '支付记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for push_subscriptions
-- ----------------------------
DROP TABLE IF EXISTS `push_subscriptions`;
CREATE TABLE `push_subscriptions`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `endpoint` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推送端点',
  `p256dh_key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'P256DH密钥',
  `auth_key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '认证密钥',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `device_type` enum('desktop','mobile','tablet','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '设备类型',
  `browser` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '浏览器',
  `os` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '操作系统',
  `is_active` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否激活',
  `last_used_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后使用时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_push_subscriptions_endpoint`(`endpoint`) USING BTREE,
  INDEX `fk_push_subscriptions_user_id`(`user_id`) USING BTREE,
  INDEX `idx_push_subscriptions_active`(`is_active`) USING BTREE,
  INDEX `idx_push_subscriptions_last_used`(`last_used_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '推送订阅表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for refunds
-- ----------------------------
DROP TABLE IF EXISTS `refunds`;
CREATE TABLE `refunds`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '退款ID',
  `order_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '订单ID',
  `payment_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '支付ID',
  `refund_number` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '退款单号',
  `amount` decimal(10, 2) NOT NULL COMMENT '退款金额',
  `currency` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `reason` enum('user_request','quality_issue','duplicate_payment','fraud','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '退款原因',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '退款说明',
  `status` enum('pending','processing','completed','failed','rejected') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '退款状态',
  `refund_method` enum('original','balance','manual') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'original' COMMENT '退款方式',
  `provider_refund_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '第三方退款ID',
  `admin_notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '管理员备注',
  `processed_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '处理人ID',
  `processed_at` timestamp(0) NULL DEFAULT NULL COMMENT '处理时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '申请时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_refunds_number`(`refund_number`) USING BTREE,
  INDEX `fk_refunds_order_id`(`order_id`) USING BTREE,
  INDEX `fk_refunds_payment_id`(`payment_id`) USING BTREE,
  INDEX `fk_refunds_processed_by`(`processed_by`) USING BTREE,
  INDEX `idx_refunds_status`(`status`) USING BTREE,
  INDEX `idx_refunds_reason`(`reason`) USING BTREE,
  INDEX `idx_refunds_amount`(`amount`) USING BTREE,
  INDEX `idx_refunds_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '退款记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_files
-- ----------------------------
DROP TABLE IF EXISTS `resource_files`;
CREATE TABLE `resource_files`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `file_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件名',
  `original_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '原始文件名',
  `file_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件路径',
  `file_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件URL',
  `file_type` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件类型',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小（字节）',
  `mime_type` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'MIME类型',
  `file_hash` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '文件哈希值',
  `quality` enum('low','medium','high','original') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'original' COMMENT '文件质量',
  `is_primary` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否主文件',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `status` enum('uploading','processing','ready','error') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'uploading' COMMENT '文件状态',
  `metadata` json NULL COMMENT '文件元数据',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_resource_files_resource_id`(`resource_id`) USING BTREE,
  INDEX `idx_resource_files_type`(`file_type`) USING BTREE,
  INDEX `idx_resource_files_status`(`status`) USING BTREE,
  INDEX `idx_resource_files_primary`(`is_primary`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源文件表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_recommendations
-- ----------------------------
DROP TABLE IF EXISTS `resource_recommendations`;
CREATE TABLE `resource_recommendations`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐资源ID',
  `recommendation_type` enum('similar','collaborative','trending','personalized') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '推荐类型',
  `score` decimal(5, 4) NOT NULL COMMENT '推荐分数',
  `reason` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '推荐理由',
  `source_resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '源资源ID（基于相似推荐时）',
  `algorithm_version` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '算法版本',
  `clicked` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否被点击',
  `clicked_at` timestamp(0) NULL DEFAULT NULL COMMENT '点击时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '推荐时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_recommendations_user_id`(`user_id`) USING BTREE,
  INDEX `fk_recommendations_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_recommendations_source_resource_id`(`source_resource_id`) USING BTREE,
  INDEX `idx_recommendations_type`(`recommendation_type`) USING BTREE,
  INDEX `idx_recommendations_score`(`score`) USING BTREE,
  INDEX `idx_recommendations_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源推荐表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_reports
-- ----------------------------
DROP TABLE IF EXISTS `resource_reports`;
CREATE TABLE `resource_reports`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `reporter_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '举报人ID',
  `reason` enum('copyright','inappropriate','spam','misleading','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '举报原因',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '详细描述',
  `evidence` json NULL COMMENT '证据文件',
  `status` enum('pending','investigating','resolved','rejected') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '处理状态',
  `admin_notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '管理员备注',
  `processed_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '处理人ID',
  `processed_at` timestamp(0) NULL DEFAULT NULL COMMENT '处理时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '举报时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_resource_reports_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_resource_reports_reporter_id`(`reporter_id`) USING BTREE,
  INDEX `fk_resource_reports_processed_by`(`processed_by`) USING BTREE,
  INDEX `idx_resource_reports_status`(`status`) USING BTREE,
  INDEX `idx_resource_reports_reason`(`reason`) USING BTREE,
  INDEX `idx_resource_reports_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源举报表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_stats
-- ----------------------------
DROP TABLE IF EXISTS `resource_stats`;
CREATE TABLE `resource_stats`  (
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `downloads` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '浏览次数',
  `unique_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '独立浏览次数',
  `rating` decimal(3, 2) NOT NULL COMMENT '平均评分',
  `review_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '评论数量',
  `favorite_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '收藏数量',
  `share_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '分享次数',
  `revenue` decimal(10, 2) NOT NULL COMMENT '总收入',
  `conversion_rate` decimal(5, 2) NOT NULL COMMENT '转化率',
  `bounce_rate` decimal(5, 2) NOT NULL COMMENT '跳出率',
  `average_view_duration` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '平均浏览时长（秒）',
  `last_downloaded_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后下载时间',
  `last_viewed_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后浏览时间',
  `trending_score` decimal(8, 2) NOT NULL COMMENT '热度分数',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`resource_id`) USING BTREE,
  INDEX `idx_resource_stats_downloads`(`downloads`) USING BTREE,
  INDEX `idx_resource_stats_views`(`views`) USING BTREE,
  INDEX `idx_resource_stats_rating`(`rating`) USING BTREE,
  INDEX `idx_resource_stats_trending`(`trending_score`) USING BTREE,
  INDEX `idx_resource_stats_revenue`(`revenue`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_tags
-- ----------------------------
DROP TABLE IF EXISTS `resource_tags`;
CREATE TABLE `resource_tags`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `tag_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '标签名称',
  `tag_weight` tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '标签权重',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_resource_tags`(`resource_id`, `tag_name`) USING BTREE,
  INDEX `idx_resource_tags_name`(`tag_name`) USING BTREE,
  INDEX `idx_resource_tags_weight`(`tag_weight`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源标签表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resource_views
-- ----------------------------
DROP TABLE IF EXISTS `resource_views`;
CREATE TABLE `resource_views`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `resource_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID（游客为NULL）',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `referrer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源页面',
  `view_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '浏览时长（秒）',
  `device_type` enum('desktop','mobile','tablet','other') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '设备类型',
  `browser` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '浏览器',
  `os` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '操作系统',
  `location_info` json NULL COMMENT '地理位置信息',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '浏览时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_resource_views_resource_id`(`resource_id`) USING BTREE,
  INDEX `fk_resource_views_user_id`(`user_id`) USING BTREE,
  INDEX `idx_resource_views_session`(`session_id`) USING BTREE,
  INDEX `idx_resource_views_ip`(`ip_address`) USING BTREE,
  INDEX `idx_resource_views_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源浏览历史表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for resources
-- ----------------------------
DROP TABLE IF EXISTS `resources`;
CREATE TABLE `resources`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源ID',
  `title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源标题',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源描述',
  `content` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '详细内容',
  `type` enum('video','software','document','article','file') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '资源类型',
  `category_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '分类ID',
  `thumbnail` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '缩略图URL',
  `gallery` json NULL COMMENT '图片画廊',
  `price` decimal(8, 2) NOT NULL COMMENT '价格',
  `original_price` decimal(8, 2) NULL DEFAULT NULL COMMENT '原价',
  `currency` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `file_size` bigint(20) UNSIGNED NULL DEFAULT NULL COMMENT '文件大小（字节）',
  `download_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '下载链接',
  `preview_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '预览链接',
  `author_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '作者ID',
  `specifications` json NULL COMMENT '规格参数',
  `requirements` json NULL COMMENT '使用要求',
  `tags` json NULL COMMENT '标签列表',
  `featured` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否精选',
  `status` enum('draft','pending','published','rejected','archived') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'draft' COMMENT '状态',
  `visibility` enum('public','private','members_only') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'public' COMMENT '可见性',
  `download_limit` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '下载次数限制',
  `license_type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '许可证类型',
  `version` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT '1.0' COMMENT '版本号',
  `language` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'zh-CN' COMMENT '语言',
  `seo_title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO标题',
  `seo_description` varchar(300) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO描述',
  `seo_keywords` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'SEO关键词',
  `published_at` timestamp(0) NULL DEFAULT NULL COMMENT '发布时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_resources_category_id`(`category_id`) USING BTREE,
  INDEX `fk_resources_author_id`(`author_id`) USING BTREE,
  INDEX `idx_resources_type`(`type`) USING BTREE,
  INDEX `idx_resources_status`(`status`) USING BTREE,
  INDEX `idx_resources_featured`(`featured`) USING BTREE,
  INDEX `idx_resources_price`(`price`) USING BTREE,
  INDEX `idx_resources_published_at`(`published_at`) USING BTREE,
  INDEX `idx_resources_created_at`(`created_at`) USING BTREE,
  INDEX `idx_resources_deleted_at`(`deleted_at`) USING BTREE,
  FULLTEXT INDEX `ft_resources_search`(`title`, `description`, `seo_keywords`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '资源表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_backups
-- ----------------------------
DROP TABLE IF EXISTS `system_backups`;
CREATE TABLE `system_backups`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备份ID',
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备份名称',
  `type` enum('full','incremental','differential') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备份类型',
  `scope` enum('database','files','full_system') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备份范围',
  `file_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备份文件路径',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小（字节）',
  `compression` enum('none','gzip','zip','7z') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'gzip' COMMENT '压缩方式',
  `encryption` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否加密',
  `checksum` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '校验和',
  `status` enum('pending','running','completed','failed','expired') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '备份状态',
  `progress` decimal(5, 2) NOT NULL COMMENT '备份进度（百分比）',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `retention_days` int(10) UNSIGNED NOT NULL DEFAULT 30 COMMENT '保留天数',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '创建人ID',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_backups_created_by`(`created_by`) USING BTREE,
  INDEX `idx_backups_type`(`type`) USING BTREE,
  INDEX `idx_backups_status`(`status`) USING BTREE,
  INDEX `idx_backups_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统备份表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_cache
-- ----------------------------
DROP TABLE IF EXISTS `system_cache`;
CREATE TABLE `system_cache`  (
  `key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '缓存键',
  `value` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '缓存值',
  `tags` json NULL COMMENT '缓存标签',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`key`) USING BTREE,
  INDEX `idx_cache_expires_at`(`expires_at`) USING BTREE,
  INDEX `idx_cache_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统缓存表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_configs
-- ----------------------------
DROP TABLE IF EXISTS `system_configs`;
CREATE TABLE `system_configs`  (
  `id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '配置键',
  `value` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '配置值',
  `description` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '配置描述',
  `type` enum('string','integer','float','boolean','json','array') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'string' COMMENT '值类型',
  `category` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'general' COMMENT '配置分类',
  `is_public` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否公开（前端可访问）',
  `is_encrypted` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否加密存储',
  `validation_rule` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '验证规则',
  `default_value` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '默认值',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_system_configs_category`(`category`) USING BTREE,
  INDEX `idx_system_configs_public`(`is_public`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统配置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_logs
-- ----------------------------
DROP TABLE IF EXISTS `system_logs`;
CREATE TABLE `system_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `level` enum('emergency','alert','critical','error','warning','notice','info','debug') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '日志级别',
  `channel` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'application' COMMENT '日志通道',
  `message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '日志消息',
  `context` json NULL COMMENT '上下文信息',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `request_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '请求ID',
  `session_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '会话ID',
  `url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '请求URL',
  `method` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'HTTP方法',
  `response_time` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '响应时间（毫秒）',
  `memory_usage` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '内存使用（字节）',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`, `created_at`) USING BTREE,
  INDEX `idx_system_logs_user_id`(`user_id`) USING BTREE,
  INDEX `idx_system_logs_level`(`level`) USING BTREE,
  INDEX `idx_system_logs_channel`(`channel`) USING BTREE,
  INDEX `idx_system_logs_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统日志表' ROW_FORMAT = Dynamic PARTITION BY RANGE (UNIX_TIMESTAMP(created_at))
PARTITIONS 13
(PARTITION `p202401` VALUES LESS THAN (1706716800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202402` VALUES LESS THAN (1709222400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202403` VALUES LESS THAN (1711900800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202404` VALUES LESS THAN (1714492800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202405` VALUES LESS THAN (1717171200) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202406` VALUES LESS THAN (1719763200) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202407` VALUES LESS THAN (1722441600) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202408` VALUES LESS THAN (1725120000) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202409` VALUES LESS THAN (1727712000) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202410` VALUES LESS THAN (1730390400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202411` VALUES LESS THAN (1732982400) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p202412` VALUES LESS THAN (1735660800) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 ,
PARTITION `p_future` VALUES LESS THAN (MAXVALUE) ENGINE = InnoDB MAX_ROWS = 0 MIN_ROWS = 0 )
;

-- ----------------------------
-- Table structure for system_maintenances
-- ----------------------------
DROP TABLE IF EXISTS `system_maintenances`;
CREATE TABLE `system_maintenances`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '维护ID',
  `title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '维护标题',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '维护描述',
  `type` enum('scheduled','emergency','security','upgrade') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '维护类型',
  `status` enum('planned','in_progress','completed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'planned' COMMENT '维护状态',
  `impact_level` enum('low','medium','high','critical') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'medium' COMMENT '影响级别',
  `affected_services` json NULL COMMENT '受影响的服务',
  `maintenance_window` json NOT NULL COMMENT '维护时间窗口',
  `estimated_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '预计持续时间（分钟）',
  `actual_duration` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '实际持续时间（分钟）',
  `notification_sent` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已发送通知',
  `rollback_plan` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '回滚计划',
  `completion_notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '完成备注',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '创建人ID',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_maintenances_created_by`(`created_by`) USING BTREE,
  INDEX `idx_maintenances_type`(`type`) USING BTREE,
  INDEX `idx_maintenances_status`(`status`) USING BTREE,
  INDEX `idx_maintenances_impact`(`impact_level`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统维护表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_monitors
-- ----------------------------
DROP TABLE IF EXISTS `system_monitors`;
CREATE TABLE `system_monitors`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `metric_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '监控指标名称',
  `metric_value` decimal(15, 4) NOT NULL COMMENT '指标值',
  `metric_unit` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '指标单位',
  `threshold_warning` decimal(15, 4) NULL DEFAULT NULL COMMENT '警告阈值',
  `threshold_critical` decimal(15, 4) NULL DEFAULT NULL COMMENT '严重阈值',
  `status` enum('normal','warning','critical') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'normal' COMMENT '状态',
  `server_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '服务器名称',
  `component` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '组件名称',
  `tags` json NULL COMMENT '标签',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '监控时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_monitors_metric`(`metric_name`) USING BTREE,
  INDEX `idx_monitors_status`(`status`) USING BTREE,
  INDEX `idx_monitors_server`(`server_name`) USING BTREE,
  INDEX `idx_monitors_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统监控表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_queues
-- ----------------------------
DROP TABLE IF EXISTS `system_queues`;
CREATE TABLE `system_queues`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `queue_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '队列名称',
  `job_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务ID',
  `job_class` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务类',
  `payload` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务载荷',
  `priority` tinyint(3) UNSIGNED NOT NULL DEFAULT 5 COMMENT '优先级',
  `attempts` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '尝试次数',
  `max_attempts` tinyint(3) UNSIGNED NOT NULL DEFAULT 3 COMMENT '最大尝试次数',
  `delay` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '延迟时间（秒）',
  `timeout` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '超时时间（秒）',
  `status` enum('pending','processing','completed','failed','cancelled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '状态',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `processed_by` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '处理器',
  `available_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '可用时间',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_queues_job_id`(`job_id`) USING BTREE,
  INDEX `idx_queues_name`(`queue_name`) USING BTREE,
  INDEX `idx_queues_status`(`status`) USING BTREE,
  INDEX `idx_queues_priority`(`priority`) USING BTREE,
  INDEX `idx_queues_available_at`(`available_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统队列表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for system_tasks
-- ----------------------------
DROP TABLE IF EXISTS `system_tasks`;
CREATE TABLE `system_tasks`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务ID',
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务名称',
  `type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务类型',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '任务描述',
  `command` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '执行命令',
  `parameters` json NULL COMMENT '任务参数',
  `schedule` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '调度表达式（Cron）',
  `status` enum('pending','running','completed','failed','cancelled','disabled') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '任务状态',
  `priority` tinyint(3) UNSIGNED NOT NULL DEFAULT 5 COMMENT '优先级（1-10）',
  `max_runtime` int(10) UNSIGNED NULL DEFAULT NULL COMMENT '最大运行时间（秒）',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `max_retries` tinyint(3) UNSIGNED NOT NULL DEFAULT 3 COMMENT '最大重试次数',
  `output` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '执行输出',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `progress` decimal(5, 2) NOT NULL COMMENT '执行进度（百分比）',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `next_run_at` timestamp(0) NULL DEFAULT NULL COMMENT '下次运行时间',
  `created_by` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '创建人ID',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_system_tasks_created_by`(`created_by`) USING BTREE,
  INDEX `idx_system_tasks_type`(`type`) USING BTREE,
  INDEX `idx_system_tasks_status`(`status`) USING BTREE,
  INDEX `idx_system_tasks_priority`(`priority`) USING BTREE,
  INDEX `idx_system_tasks_next_run`(`next_run_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统任务表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for upload_chunks
-- ----------------------------
DROP TABLE IF EXISTS `upload_chunks`;
CREATE TABLE `upload_chunks`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `upload_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传任务ID',
  `chunk_index` int(10) UNSIGNED NOT NULL COMMENT '分块索引',
  `chunk_size` int(10) UNSIGNED NOT NULL COMMENT '分块大小',
  `chunk_hash` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分块哈希值',
  `status` enum('pending','uploading','completed','failed') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending' COMMENT '分块状态',
  `file_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '分块文件路径',
  `retry_count` tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '重试次数',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `uploaded_at` timestamp(0) NULL DEFAULT NULL COMMENT '上传时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_upload_chunks`(`upload_id`, `chunk_index`) USING BTREE,
  INDEX `idx_upload_chunks_status`(`status`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '上传分块表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for uploads
-- ----------------------------
DROP TABLE IF EXISTS `uploads`;
CREATE TABLE `uploads`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传任务ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `upload_token` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传令牌',
  `file_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件名',
  `file_size` bigint(20) UNSIGNED NOT NULL COMMENT '文件大小（字节）',
  `file_type` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文件类型',
  `file_hash` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '文件哈希值',
  `chunk_size` int(10) UNSIGNED NOT NULL DEFAULT 1048576 COMMENT '分块大小（字节）',
  `total_chunks` int(10) UNSIGNED NOT NULL COMMENT '总分块数',
  `uploaded_chunks` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已上传分块数',
  `status` enum('initialized','uploading','merging','completed','failed','cancelled','expired') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'initialized' COMMENT '上传状态',
  `progress` decimal(5, 2) NOT NULL COMMENT '上传进度（百分比）',
  `purpose` enum('avatar','resource_content','thumbnail','attachment','temp') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传目的',
  `metadata` json NULL COMMENT '上传元数据',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '错误信息',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `started_at` timestamp(0) NULL DEFAULT NULL COMMENT '开始时间',
  `completed_at` timestamp(0) NULL DEFAULT NULL COMMENT '完成时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_uploads_token`(`upload_token`) USING BTREE,
  INDEX `fk_uploads_user_id`(`user_id`) USING BTREE,
  INDEX `idx_uploads_status`(`status`) USING BTREE,
  INDEX `idx_uploads_purpose`(`purpose`) USING BTREE,
  INDEX `idx_uploads_expires_at`(`expires_at`) USING BTREE,
  INDEX `idx_uploads_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '上传任务表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for user_login_logs
-- ----------------------------
DROP TABLE IF EXISTS `user_login_logs`;
CREATE TABLE `user_login_logs`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '用户ID（登录成功时有值）',
  `email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '登录邮箱',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `login_method` enum('password','oauth','sms') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'password' COMMENT '登录方式',
  `oauth_provider` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'OAuth提供商',
  `status` enum('success','failed','blocked') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '登录状态',
  `failure_reason` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '失败原因',
  `location_info` json NULL COMMENT '地理位置信息',
  `device_info` json NULL COMMENT '设备信息',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '登录时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_login_log_user_id`(`user_id`) USING BTREE,
  INDEX `idx_login_log_email`(`email`) USING BTREE,
  INDEX `idx_login_log_ip`(`ip_address`) USING BTREE,
  INDEX `idx_login_log_status`(`status`) USING BTREE,
  INDEX `idx_login_log_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户登录日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for user_oauth_providers
-- ----------------------------
DROP TABLE IF EXISTS `user_oauth_providers`;
CREATE TABLE `user_oauth_providers`  (
  `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `provider` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '第三方平台：google,github,wechat等',
  `provider_user_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '第三方平台用户ID',
  `provider_email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '第三方平台邮箱',
  `provider_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '第三方平台用户名',
  `provider_avatar` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '第三方平台头像',
  `access_token` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '访问令牌',
  `refresh_token` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '刷新令牌',
  `expires_at` timestamp(0) NULL DEFAULT NULL COMMENT '令牌过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '绑定时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_oauth_provider_user`(`provider`, `provider_user_id`) USING BTREE,
  INDEX `fk_oauth_user_id`(`user_id`) USING BTREE,
  INDEX `idx_oauth_provider`(`provider`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户OAuth绑定表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for user_security_settings
-- ----------------------------
DROP TABLE IF EXISTS `user_security_settings`;
CREATE TABLE `user_security_settings`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `two_factor_enabled` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用双因素认证',
  `two_factor_secret` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '双因素认证密钥',
  `backup_codes` json NULL COMMENT '备用验证码',
  `login_notifications` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用登录通知',
  `suspicious_activity_alerts` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否启用可疑活动提醒',
  `session_timeout` int(10) UNSIGNED NOT NULL DEFAULT 3600 COMMENT '会话超时时间（秒）',
  `password_changed_at` timestamp(0) NULL DEFAULT NULL COMMENT '密码最后修改时间',
  `security_questions` json NULL COMMENT '安全问题',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户安全设置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for user_sessions
-- ----------------------------
DROP TABLE IF EXISTS `user_sessions`;
CREATE TABLE `user_sessions`  (
  `id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话ID',
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `token_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '令牌哈希',
  `refresh_token_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '刷新令牌哈希',
  `device_info` json NULL COMMENT '设备信息',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT 'IP地址',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '用户代理',
  `last_activity` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '最后活动时间',
  `expires_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '过期时间',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `fk_session_user_id`(`user_id`) USING BTREE,
  INDEX `idx_session_token_hash`(`token_hash`) USING BTREE,
  INDEX `idx_session_expires_at`(`expires_at`) USING BTREE,
  INDEX `idx_session_last_activity`(`last_activity`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户会话表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for user_stats
-- ----------------------------
DROP TABLE IF EXISTS `user_stats`;
CREATE TABLE `user_stats`  (
  `user_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `purchased_resources` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '已购买资源数',
  `download_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '下载次数',
  `favorite_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '收藏数量',
  `total_spent` decimal(10, 2) NOT NULL COMMENT '总消费金额',
  `comment_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '评论数量',
  `avg_rating_given` decimal(3, 2) NULL DEFAULT NULL COMMENT '平均给出评分',
  `profile_views` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '个人资料浏览次数',
  `last_purchase_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后购买时间',
  `last_download_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后下载时间',
  `member_days` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会员天数',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  INDEX `idx_user_stats_purchased`(`purchased_resources`) USING BTREE,
  INDEX `idx_user_stats_spent`(`total_spent`) USING BTREE,
  INDEX `idx_user_stats_last_purchase`(`last_purchase_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户统计表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users`  (
  `id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户ID',
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户名',
  `email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '邮箱地址',
  `email_verified` tinyint(1) NOT NULL DEFAULT 0 COMMENT '邮箱是否已验证',
  `email_verified_at` timestamp(0) NULL DEFAULT NULL COMMENT '邮箱验证时间',
  `password_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '密码哈希',
  `avatar` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '头像URL',
  `bio` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '个人简介',
  `website` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '个人网站',
  `company` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '公司',
  `location` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '所在地',
  `vip_level` enum('none','basic','premium') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'none' COMMENT 'VIP等级',
  `vip_expiry` timestamp(0) NULL DEFAULT NULL COMMENT 'VIP到期时间',
  `verified` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否认证用户',
  `status` enum('active','inactive','suspended','deleted') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active' COMMENT '用户状态',
  `last_login_at` timestamp(0) NULL DEFAULT NULL COMMENT '最后登录时间',
  `last_login_ip` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '最后登录IP',
  `login_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '登录次数',
  `created_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` timestamp(0) NOT NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` timestamp(0) NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_users_email`(`email`) USING BTREE,
  INDEX `idx_users_vip_level`(`vip_level`) USING BTREE,
  INDEX `idx_users_status`(`status`) USING BTREE,
  INDEX `idx_users_created_at`(`created_at`) USING BTREE,
  INDEX `idx_users_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户表' ROW_FORMAT = Dynamic;

SET FOREIGN_KEY_CHECKS = 1;
