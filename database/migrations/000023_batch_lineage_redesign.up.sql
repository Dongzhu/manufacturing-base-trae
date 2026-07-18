-- 批次谱系事件表对齐 Go 模型 BatchLineageEvent
-- 使用存储过程安全添加列（兼容 MariaDB，检查 INFORMATION_SCHEMA.COLUMNS）

DROP PROCEDURE IF EXISTS AddColumnIfNotExists0023;
DELIMITER //
CREATE PROCEDURE AddColumnIfNotExists0023(
    IN p_table VARCHAR(100),
    IN p_column VARCHAR(100),
    IN p_definition VARCHAR(500)
)
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM INFORMATION_SCHEMA.COLUMNS
        WHERE table_schema = DATABASE()
        AND table_name = p_table
        AND column_name = p_column
    ) THEN
        SET @sql = CONCAT('ALTER TABLE `', p_table, '` ADD COLUMN `', p_column, '` ', p_definition);
        PREPARE stmt FROM @sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END IF;
END //
DELIMITER ;

CALL AddColumnIfNotExists0023('batch_lineage_events', 'batch_id', 'VARCHAR(20) NULL');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'parent_batch_id', 'VARCHAR(20) NULL');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'source_ids', 'JSON NULL');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'stage', 'VARCHAR(30) NOT NULL DEFAULT ""');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'operator_id', 'VARCHAR(20) NULL');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'operator_name', 'VARCHAR(100) NULL');
CALL AddColumnIfNotExists0023('batch_lineage_events', 'extra', 'JSON NULL');

DROP PROCEDURE IF EXISTS AddColumnIfNotExists0023;

UPDATE batch_lineage_events SET batch_id = target_batch_id WHERE batch_id IS NULL AND target_batch_id IS NOT NULL;
UPDATE batch_lineage_events SET source_ids = source_batch_ids WHERE source_ids IS NULL AND source_batch_ids IS NOT NULL;
