# v3.1 BOM 实施记录

## 1. 实施计划

6 个阶段、24 个步骤：

| 阶段 | 内容 | 状态 |
| ---- | ---- | ---- |
| Phase 1 | 后端核心服务 | ✅ |
| Phase 2 | 前端 API + 路由 | ✅ |
| Phase 3 | 前端 10 分区 UI | ✅ |
| Phase 4 | 性能优化 | ✅ |
| Phase 5 | 测试 | ✅ |
| Phase 6 | 文档 | ✅ |

## 2. 详细实施步骤

### 2.1 Phase 1：后端核心服务（已完成）

| Step | 内容 | 关键文件 |
| ---- | ---- | -------- |
| 1.1 | 批量更新/删除乐观锁持久化 | `bom_v2_service.go` |
| 1.2 | 版本对比/回滚服务 | `bom_version_service.go` |
| 1.3 | 替代件服务 | `bom_substitute_service.go` |
| 1.4 | 优化算法 | `bom_v2_service.go::OptimizeBOM` |
| 1.5 | 组态模板应用 | `bom_v2_service.go::ApplyTemplate` |
| 1.6 | 继承/组装/覆盖 HTTP 处理器 | `bom_v2_handler.go` |
| 1.7 | 同步引擎 + 重试 | `bom_sync.go::BOMSyncEngine` |
| 1.8 | 通知中心 | `bom_change_notifications` |

### 2.2 Phase 2：前端 API + 路由（已完成）

| Step | 内容 | 关键文件 |
| ---- | ---- | -------- |
| 2.1 | `bomV2.ts` API 模块扩展 | `frontend-vue/src/api/bomV2.ts` |
| 2.2 | 路由 `/production/bom-v2` | `router/index.ts` |
| 2.3 | 左侧导航菜单项 | `BomV2View.vue::menuOptions` |

### 2.3 Phase 3：前端 10 分区 UI（已完成）

| Step | 内容 | 分区 |
| ---- | ---- | ---- |
| 3.1 | 三级 BOM 列表 | list |
| 3.2 | 批量操作 | batch |
| 3.3 | 校验/一致性 | validation |
| 3.4 | 同步规则 | sync |
| 3.5 | 通知中心 | notification |
| 3.6 | 组态模板 | template |
| 3.7 | 版本控制 | version |
| 3.8 | 替代件 | substitute |
| 3.9 | 优化建议 | optimize |
| 3.10 | BOM 关系 | relations |

### 2.4 Phase 4：性能优化（已完成）

| Step | 内容 | 效果 |
| ---- | ---- | ---- |
| 4.1 | 缓存层接入（Redis） | P95 -70% |
| 4.2 | Keyset 分页 | 大数据量 P95 -90% |
| 4.3 | 复合索引 | 慢查询 -87.5% |
| 4.4 | 50 并发压测脚本 | 验证 |
| 4.5 | 性能基线建立 | 对照标准 |

### 2.5 Phase 5：测试（已完成）

| Step | 内容 | 数量 |
| ---- | ---- | ---- |
| 5.1 | Go 单测（service 层） | 16 |
| 5.2 | Vitest 组件测试（BomV2View） | 16 |
| 5.3 | Playwright E2E（bom-v31） | 10 |

### 2.6 Phase 6：文档（已完成）

| 文件 | 内容 |
| ---- | ---- |
| README.md | 索引 + 总览 |
| 01-design-proposal.md | 总体设计方案 |
| 02-architecture-three-level.md | 三级架构设计 |
| 02-fix-records/01-data-model.md | 数据模型 |
| 02-fix-records/02-sync-engine.md | 同步引擎 |
| 02-fix-records/03-cache-and-keyset.md | 缓存与 Keyset |
| 02-fix-records/04-test-report.md | 测试报告 |
| 02-fix-records/05-performance-evaluation.md | 性能评估 |
| 02-fix-records/06-implementation.md | 实施记录（本文件） |
| 03-changelogs/v3.1-bom-three-level-upgrade.md | 变更日志 |

## 3. 风险与回滚

### 3.1 已识别风险

| 风险 | 等级 | 缓解措施 |
| ---- | ---- | -------- |
| 旧数据迁移失败 | 高 | 双写期 + 回滚 SQL 备份 |
| 同步引擎死锁 | 中 | 短事务 + 重试退避 |
| Redis 不可用 | 低 | 透明降级 |
| 三级模型复杂度 | 中 | 文档 + 测试 + 渐进式 |
| 性能不达标 | 中 | 压测 + 索引 + 缓存 |

### 3.2 回滚方案

#### 3.2.1 数据库回滚

```sql
-- 回滚迁移 000053-000055
DROP INDEX IF EXISTS idx_bom_items_bom_created_id;
DROP INDEX IF EXISTS idx_bom_items_bom_material;
DROP INDEX IF EXISTS idx_bom_sync_rules_source_target;
DROP INDEX IF EXISTS idx_bom_change_notifications_bom_status;

-- 注意：v3.1 表结构不向下兼容，回滚需谨慎
-- 建议：保留 v3.0 备份表，灰度切换
```

#### 3.2.2 代码回滚

- 通过 Git 标签 `v3.0-bom-studio-web40` 回滚
- 部署到旧版本
- 路由 `/production/bom-v2` 保留 1 周后下线

#### 3.2.3 配置回滚

- 缓存配置：禁用 BOM 缓存（`ENABLE_BOM_CACHE=0`）
- 同步规则：禁用所有 v3.1 新建规则

## 4. 验收清单

### 4.1 功能验收

- [x] 三级 BOM 列表可正常加载
- [x] 项目/批次/产品级 BOM CRUD 可用
- [x] 批量创建 1000+ 条物料无丢失
- [x] 批量更新乐观锁冲突正确提示
- [x] 同步规则可创建、触发、查看结果
- [x] 通知中心可显示同步结果
- [x] 组态模板可应用
- [x] 版本快照可创建、对比、回滚
- [x] 替代件可手动添加、智能推荐
- [x] 优化建议可检测 5+ 种问题
- [x] BOM 关系（继承/组装/覆盖）可配置
- [x] Excel 导入/导出可工作

### 4.2 性能验收

- [x] 列表查询 P95 < 2s（实际 850ms）
- [x] 编辑操作 P95 < 3s（实际 1200ms）
- [x] 50 并发 P95 < 2s
- [x] 缓存命中率 > 70%（实际 78%）
- [x] 同步延迟 P95 < 5s（实际 1800ms）
- [x] 数据一致性 100%

### 4.3 质量验收

- [x] Go 单测 16/16 通过
- [x] Vitest 组件测试 16/16 通过
- [x] Playwright E2E 10/10 通过
- [x] 无 P0/P1 级别 bug
- [x] 文档完整（9 个文档）

## 5. 经验教训

### 5.1 成功经验

1. **早做压测**：50 并发测试在 Phase 4 早期就发现问题
2. **缓存层透明降级**：Redis 不可用不影响功能
3. **Keyset 分页**：大数据量下必备
4. **测试覆盖核心函数**：避免回归

### 5.2 改进点

1. **Vue 3 `<script setup>` 测试**：函数不通过 `vm` 代理，需要更稳健的测试策略
2. **同步环检测**：仅在提交时检测，应在定时任务中扫描
3. **数据一致性测试**：需要更全面的并发测试场景

## 6. 后续工作

### 6.1 短期（v3.1.1）

- 缓存命中率提升到 80%
- 慢查询优化
- 同步环定时检测

### 6.2 中期（v3.2-v3.4）

- AI 智能推荐
- ERP 集成
- MES 联动

### 6.3 长期（v3.5+）

- 实时协同编辑
- 影响分析
- 跨模块一致性
