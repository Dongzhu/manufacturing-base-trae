-- 文档存储、数据导入导出、模板字段映射

CREATE TABLE document_files (
  id CHAR(36) PRIMARY KEY,
  file_no VARCHAR(50) NOT NULL UNIQUE,
  original_name VARCHAR(255) NOT NULL,
  storage_path VARCHAR(500) NOT NULL,
  mime_type VARCHAR(100) NOT NULL,
  file_size BIGINT NOT NULL DEFAULT 0,
  checksum VARCHAR(64) NULL,
  entity_type VARCHAR(50) NOT NULL,
  entity_id CHAR(36) NOT NULL,
  file_category VARCHAR(30) NOT NULL DEFAULT 'attachment',
  is_backup TINYINT(1) DEFAULT 1,
  uploaded_by CHAR(36) NULL,
  metadata JSON NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_doc_entity (entity_type, entity_id),
  INDEX idx_doc_category (file_category),
  CONSTRAINT fk_doc_user FOREIGN KEY (uploaded_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE data_operations (
  id CHAR(36) PRIMARY KEY,
  operation_no VARCHAR(50) NOT NULL UNIQUE,
  operation_type VARCHAR(20) NOT NULL,
  entity_type VARCHAR(50) NOT NULL,
  file_name VARCHAR(255) NULL,
  total_rows INT DEFAULT 0,
  success_rows INT DEFAULT 0,
  failed_rows INT DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  error_log JSON NULL,
  result_file_id CHAR(36) NULL,
  created_by CHAR(36) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  completed_at DATETIME(3) NULL,
  INDEX idx_data_ops_entity (entity_type, operation_type),
  INDEX idx_data_ops_status (status),
  CONSTRAINT fk_data_ops_user FOREIGN KEY (created_by) REFERENCES users(id),
  CONSTRAINT fk_data_ops_file FOREIGN KEY (result_file_id) REFERENCES document_files(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE template_field_mappings (
  id CHAR(36) PRIMARY KEY,
  entity_type VARCHAR(50) NOT NULL,
  source_field VARCHAR(100) NOT NULL,
  target_field VARCHAR(100) NOT NULL,
  transform_rule VARCHAR(50) NULL,
  is_required TINYINT(1) DEFAULT 0,
  sort_order INT DEFAULT 0,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_mapping (entity_type, source_field),
  INDEX idx_mapping_entity (entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
