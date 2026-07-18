-- 回滚合同管理模块扩展迁移
DROP INDEX IF EXISTS idx_contract_related_documents_contract;
DROP INDEX IF EXISTS idx_contract_approval_steps_flow;
DROP INDEX IF EXISTS idx_contract_approval_flows_contract;
DROP INDEX IF EXISTS idx_contract_clause_library_category;
DROP INDEX IF EXISTS idx_contract_originals_contract;
DROP INDEX IF EXISTS idx_contract_change_tracks_contract;
DROP INDEX IF EXISTS idx_contract_versions_contract;
DROP INDEX IF EXISTS idx_contract_templates_type;

DROP TABLE IF EXISTS contract_related_documents;
DROP TABLE IF EXISTS contract_approval_steps;
DROP TABLE IF EXISTS contract_approval_flows;
DROP TABLE IF EXISTS contract_clause_library;
DROP TABLE IF EXISTS contract_originals;
DROP TABLE IF EXISTS contract_change_tracks;
DROP TABLE IF EXISTS contract_versions;
DROP TABLE IF EXISTS contract_templates;