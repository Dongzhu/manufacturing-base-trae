-- Migration 000047 DOWN
-- Note: parent_project_id was originally added in 000008, so we don't drop it here
-- Only drop indexes added by this migration

ALTER TABLE projects DROP INDEX IF EXISTS idx_projects_parent_project;
ALTER TABLE batch_lineage_events DROP INDEX IF EXISTS idx_batch_lineage_target;
ALTER TABLE batch_lineage_events DROP INDEX IF EXISTS idx_batch_lineage_batch;
