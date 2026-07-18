-- 项目层级与交叉关联

ALTER TABLE projects
  ADD COLUMN parent_project_id CHAR(36) NULL AFTER root_correlation_id,
  ADD INDEX idx_projects_parent (parent_project_id),
  ADD CONSTRAINT fk_project_parent FOREIGN KEY (parent_project_id) REFERENCES projects(id);

CREATE TABLE project_relations (
  id CHAR(36) PRIMARY KEY,
  source_project_id CHAR(36) NOT NULL,
  target_project_id CHAR(36) NOT NULL,
  relation_type VARCHAR(30) NOT NULL DEFAULT 'related',
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_project_relation (source_project_id, target_project_id, relation_type),
  INDEX idx_rel_source (source_project_id),
  INDEX idx_rel_target (target_project_id),
  CONSTRAINT fk_rel_source FOREIGN KEY (source_project_id) REFERENCES projects(id),
  CONSTRAINT fk_rel_target FOREIGN KEY (target_project_id) REFERENCES projects(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
