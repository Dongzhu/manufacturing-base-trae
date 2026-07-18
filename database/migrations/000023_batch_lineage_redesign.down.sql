-- Migration 000023 DOWN
-- Revert batch_lineage_events column additions

ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS batch_id;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS parent_batch_id;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS source_ids;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS stage;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS operator_id;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS operator_name;
ALTER TABLE batch_lineage_events DROP COLUMN IF EXISTS extra;
