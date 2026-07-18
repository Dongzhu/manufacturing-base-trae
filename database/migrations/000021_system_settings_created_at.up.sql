-- system_settings 补全 GORM 模型字段
ALTER TABLE system_settings
  ADD COLUMN created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) AFTER description;
