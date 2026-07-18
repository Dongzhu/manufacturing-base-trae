-- M5 回滚: 合同模板增强 + 合同编辑器 + 电子签署

DROP TABLE IF EXISTS contract_signatures;
DROP TABLE IF EXISTS contract_items;
DROP TABLE IF EXISTS contract_parties;
DROP TABLE IF EXISTS contract_template_vars;

ALTER TABLE contract_templates DROP INDEX idx_ct_status;
ALTER TABLE contract_templates
    DROP COLUMN body_html,
    DROP COLUMN body_ofd,
    DROP COLUMN status;

ALTER TABLE contracts DROP INDEX idx_contracts_template;
ALTER TABLE contracts DROP INDEX idx_contracts_parent;
ALTER TABLE contracts DROP INDEX idx_contracts_archive;
ALTER TABLE contracts
    DROP COLUMN template_id,
    DROP COLUMN template_version,
    DROP COLUMN subject,
    DROP COLUMN body_html,
    DROP COLUMN signing_location,
    DROP COLUMN sign_method,
    DROP COLUMN archive_status,
    DROP COLUMN retention_until,
    DROP COLUMN version,
    DROP COLUMN parent_contract_id;
