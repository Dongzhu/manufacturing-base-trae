-- 数据库约束优化：添加缺失的外键约束和索引

-- ========== purchase_orders ==========
ALTER TABLE purchase_orders
  ADD CONSTRAINT fk_po_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_po_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== production_orders ==========
ALTER TABLE production_orders
  ADD CONSTRAINT fk_prod_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_prod_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== quality_inspections ==========
ALTER TABLE quality_inspections
  ADD CONSTRAINT fk_qi_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_qi_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== shipments ==========
ALTER TABLE shipments
  ADD CONSTRAINT fk_ship_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_ship_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== invoices ==========
ALTER TABLE invoices
  ADD CONSTRAINT fk_inv_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_inv_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== contracts ==========
ALTER TABLE contracts
  ADD CONSTRAINT fk_contract_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_contract_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== field_documents ==========
ALTER TABLE field_documents
  ADD CONSTRAINT fk_field_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_field_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id);

-- ========== outbound_orders ==========
ALTER TABLE outbound_orders
  ADD CONSTRAINT fk_ob_project FOREIGN KEY (project_id) REFERENCES projects(id),
  ADD CONSTRAINT fk_ob_batch FOREIGN KEY (batch_id) REFERENCES goods_batches(id),
  ADD CONSTRAINT fk_ob_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id);

-- ========== 索引优化 ==========
-- 使用存储过程安全添加索引（兼容 MariaDB，检查 INFORMATION_SCHEMA.STATISTICS）

DROP PROCEDURE IF EXISTS AddIndexIfNotExists0014;
DELIMITER //
CREATE PROCEDURE AddIndexIfNotExists0014(
    IN p_table VARCHAR(100),
    IN p_index VARCHAR(100),
    IN p_columns VARCHAR(500),
    IN p_unique TINYINT
)
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS
        WHERE table_schema = DATABASE()
        AND table_name = p_table
        AND index_name = p_index
    ) THEN
        IF p_unique = 1 THEN
            SET @sql = CONCAT('CREATE UNIQUE INDEX `', p_index, '` ON `', p_table, '` (', p_columns, ')');
        ELSE
            SET @sql = CONCAT('CREATE INDEX `', p_index, '` ON `', p_table, '` (', p_columns, ')');
        END IF;
        PREPARE stmt FROM @sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END IF;
END //
DELIMITER ;

-- 外键索引优化
CALL AddIndexIfNotExists0014('purchase_orders', 'idx_po_project', 'project_id', 0);
CALL AddIndexIfNotExists0014('production_orders', 'idx_prod_project', 'project_id', 0);
CALL AddIndexIfNotExists0014('quality_inspections', 'idx_qi_project', 'project_id', 0);
CALL AddIndexIfNotExists0014('shipments', 'idx_ship_project', 'project_id', 0);
CALL AddIndexIfNotExists0014('invoices', 'idx_inv_project', 'project_id', 0);
CALL AddIndexIfNotExists0014('contracts', 'idx_contract_project', 'project_id', 0);

-- 复合索引优化
CALL AddIndexIfNotExists0014('purchase_orders', 'idx_po_supplier_status', 'supplier_id, status', 0);
CALL AddIndexIfNotExists0014('production_orders', 'idx_prod_status_date', 'status, start_date', 0);
CALL AddIndexIfNotExists0014('invoices', 'idx_inv_status_date', 'status, issue_date', 0);
CALL AddIndexIfNotExists0014('goods_batches', 'idx_batch_project_stage', 'project_id, current_stage', 0);
CALL AddIndexIfNotExists0014('shipments', 'idx_ship_status_date', 'status, shipping_date', 0);

DROP PROCEDURE IF EXISTS AddIndexIfNotExists0014;

-- ========== 冗余字段清理 ==========
-- 使用存储过程安全删除列（检查 INFORMATION_SCHEMA.COLUMNS）
DROP PROCEDURE IF EXISTS DropColumnIfExists0014;
DELIMITER //
CREATE PROCEDURE DropColumnIfExists0014(
    IN p_table VARCHAR(100),
    IN p_column VARCHAR(100)
)
BEGIN
    IF EXISTS (
        SELECT 1 FROM INFORMATION_SCHEMA.COLUMNS
        WHERE table_schema = DATABASE()
        AND table_name = p_table
        AND column_name = p_column
    ) THEN
        SET @sql = CONCAT('ALTER TABLE `', p_table, '` DROP COLUMN `', p_column, '`');
        PREPARE stmt FROM @sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END IF;
END //
DELIMITER ;

CALL DropColumnIfExists0014('projects', 'customer_name');
CALL DropColumnIfExists0014('goods_batches', 'material_name');
CALL DropColumnIfExists0014('contracts', 'party_name');
CALL DropColumnIfExists0014('contracts', 'material_name');

DROP PROCEDURE IF EXISTS DropColumnIfExists0014;
