-- 为海关缴款书表添加项目关联字段，支持项目切换过滤
ALTER TABLE customs_payment_certificates
    ADD COLUMN project_id VARCHAR(36) NULL AFTER certified_at,
    ADD COLUMN correlation_id VARCHAR(36) NULL AFTER project_id,
    ADD INDEX idx_customs_payment_project (project_id),
    ADD INDEX idx_customs_payment_correlation (correlation_id);
