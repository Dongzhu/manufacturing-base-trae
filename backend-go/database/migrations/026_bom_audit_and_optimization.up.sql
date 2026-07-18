-- 1. 审计日志表
CREATE TABLE IF NOT EXISTS bom_audit_logs (
  id            VARCHAR(20) PRIMARY KEY,
  entity_type   VARCHAR(50) NOT NULL,
  entity_id     VARCHAR(20) NOT NULL,
  action        VARCHAR(20) NOT NULL,
  field_name    VARCHAR(100),
  old_value     TEXT,
  new_value     TEXT,
  changed_by    VARCHAR(36),
  changed_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  change_reason VARCHAR(255),
  bom_scope     VARCHAR(20),
  project_id    VARCHAR(20),
  batch_id      VARCHAR(20),
  INDEX idx_entity (entity_type, entity_id),
  INDEX idx_changed_at (changed_at),
  INDEX idx_changed_by (changed_by),
  INDEX idx_bom_scope (bom_scope),
  INDEX idx_project_id (project_id),
  INDEX idx_batch_id (batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2. 多维度复合索引
CREATE INDEX idx_boms_scope_project ON boms(bom_scope, project_id);
CREATE INDEX idx_boms_scope_batch ON boms(bom_scope, batch_id);
CREATE INDEX idx_boms_scope_product ON boms(bom_scope, product_id);
CREATE INDEX idx_boms_correlation ON boms(correlation_id);
CREATE INDEX idx_boms_project_batch ON boms(project_id, batch_id);

-- 3. 同步规则增加重试字段
ALTER TABLE bom_sync_rules
  ADD COLUMN sync_retry_count INT DEFAULT 0,
  ADD COLUMN sync_last_error TEXT,
  ADD COLUMN sync_next_retry_at DATETIME;