-- MySQL 容器首次启动时自动执行
-- 数据库与账号由 MYSQL_DATABASE / MYSQL_USER 环境变量自动创建
-- 表结构与种子数据将在后端阶段通过 GORM AutoMigrate 管理

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;
SET FOREIGN_KEY_CHECKS = 1;
