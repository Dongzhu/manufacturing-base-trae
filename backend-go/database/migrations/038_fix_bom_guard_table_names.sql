-- =============================================================================
-- Migration 038: 修复 bom_guard v3.2 表名前缀不匹配 + 补充风险规则
-- =============================================================================
-- 创建时间: 2026-07-14
-- 问题: 迁移 032 创建了 bom_approval_requests/bom_approval_steps/bom_sandbox_sessions,
--        但 v3.2 模型 (bom_guard.go) 期望 bom_guard_* 前缀。
-- 影响: v3.2 的审批和会话服务因表不存在而运行时失败。
-- 修复: 重命名 3 张表,与 model.TableName() 一致。
-- =============================================================================

-- 1) 重命名表: 加 bom_guard_ 前缀,与 v3.2 模型一致
RENAME TABLE IF EXISTS bom_approval_requests TO bom_guard_approval_requests;
RENAME TABLE IF EXISTS bom_approval_steps    TO bom_guard_approval_steps;
RENAME TABLE IF EXISTS bom_sandbox_sessions   TO bom_guard_sandbox_sessions;

-- 2) 补充风险规则: 覆盖迁移 032 未包含的操作类型
INSERT IGNORE INTO bom_guard_risk_rules (id, action, bom_scope, risk_level, required_levels, description) VALUES
 (UUID(),'batch_create','*','mid',2,'批量创建物料项需二级复核'),
 (UUID(),'batch_update','*','mid',2,'批量更新物料项需二级复核'),
 (UUID(),'batch_delete','*','high',3,'批量删除物料项需三级终审'),
 (UUID(),'decompose','*','high',3,'BOM拆解需三级终审'),
 (UUID(),'inherit','*','mid',2,'BOM继承关系变更需二级复核'),
 (UUID(),'assemble','*','mid',2,'BOM组装关系变更需二级复核'),
 (UUID(),'override','*','mid',2,'BOM覆盖管理变更需二级复核'),
 (UUID(),'undo_redo','*','low',1,'BOM撤销/重做操作'),
 (UUID(),'save_template','*','low',1,'BOM另存为模板');

-- 3) 验证: 6 张 v3.2 表均存在 (bom_guard_ 前缀)
-- SELECT table_name FROM information_schema.tables WHERE table_name LIKE 'bom_guard_%';
-- 预期 6 行: bom_guard_pre_snapshots, bom_guard_operation_logs,
--           bom_guard_approval_requests, bom_guard_approval_steps,
--           bom_guard_sandbox_sessions, bom_guard_risk_rules
