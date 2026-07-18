-- 032_user_operation_password.sql
-- 目的：为用户添加二层防篡改操作密码字段（BOM写回/删除/拆解等敏感操作验证）
-- 依赖：users 表已存在
-- 数据：默认空字符串（未设置操作密码）；用户首次设置后写入 bcrypt 哈希
-- 注意：SQLite 模式下 GORM AutoMigrate 通过 struct 字段自动加列；本文件供 MySQL 手动迁移

-- v4.4: 用户表新增 operation_password_hash 列
-- 存储格式：bcrypt 哈希（与 password_hash 一致），空字符串表示未设置
-- 敏感操作（BOM PUT/DELETE/拆解/继承/回滚等）通过 RequireOperationPassword 中间件校验
ALTER TABLE users ADD COLUMN operation_password_hash VARCHAR(255) NOT NULL DEFAULT '' AFTER password_hash;
