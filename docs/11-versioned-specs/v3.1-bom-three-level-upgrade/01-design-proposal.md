# v3.1 BOM 总体设计方案

## 1. 背景与目标

### 1.1 业务背景

制造业 BOM（Bill of Materials，物料清单）是生产、采购、成本核算的根基数据。
当前系统采用单层平铺模型，所有 BOM 都在同一张表，难以应对以下场景：

- **多项目并行**：同一产品在不同项目中可能需要不同物料组合
- **批次变更**：生产批次中临时调整物料（如替代料、缺料调整）
- **产品标准化**：基础产品级 BOM 应保持稳定，作为引用源
- **追溯与变更**：无法清晰追溯"为什么这条记录存在 / 何时被改过"

### 1.2 设计目标

| 维度 | 目标 |
| ---- | ---- |
| 架构 | 三级分层（项目 / 批次 / 产品） |
| 功能 | 批量 CRUD + 结构重构 + 智能优化 |
| 性能 | P95 查询 < 2s，编辑 < 3s |
| 一致性 | 三级同步延迟 ≤ 5s，一致性 ≥ 99.9% |
| 扩展性 | 未来与 ERP / MES 集成 |

## 2. 范围与不在范围

### 2.1 在范围内（v3.1）

- 三级 BOM 数据模型与 API
- 批量操作（创建/更新/删除）含乐观锁
- 多层校验（基础/结构/业务/跨层级）
- 同步引擎（规则 + 冲突解决 + 重试）
- 缓存层（Redis，TTL 5min）
- Keyset 分页（替代 OFFSET）
- 组态配置系统
- 50 并发压测与性能评估
- 完整测试（Go + Vitest + Playwright）

### 2.2 不在范围（后续版本）

- AI 智能推荐（v3.2）
- ERP 接口（v3.3）
- MES 工单联动（v3.4）
- 实时协同编辑（v3.5+）

## 3. 关键决策

### 3.1 数据模型：三级平铺 + 关联表

**选择理由**：
- 项目/批次/产品级 BOM 在物理表上统一（共享 `bom_items` 等）
- 通过 `bom_level` 字段（`project` / `batch` / `product`）区分
- 关联关系（继承/组装/覆盖）通过 `bom_inheritances` / `bom_assemblies` / `bom_overrides` 三张关系表表达
- 优点：扩展性强，单表查询简单；缺点：需要清晰的索引策略

**索引策略**：
- `idx_bom_items_bom_created_id (bom_id, created_at DESC, id DESC)` —— Keyset 分页
- `idx_bom_items_bom_material (bom_id, material_id)` —— 替代件推荐
- `idx_bom_sync_rules_source_target (source_bom_id, target_bom_id)` —— 同步规则查询

### 3.2 同步策略：声明式规则 + 重试

- 用户预先定义 `bom_sync_rules` 规则（来源/目标 BOM + 策略）
- 触发时（手动 / 定时 / 关联写入）由 `BOMSyncEngine.SyncBOMWithRetry` 执行
- 策略选项：`source_wins`（源覆盖）、`target_wins`（保留目标）、`manual`（差异 > 1% 时更新）
- 重试：失败 3 次后写入通知中心，等待人工介入

### 3.3 缓存层：Redis 接入 + 失效广播

- 缓存 key 命名：`bom:{type}:{id}`（如 `bom:versions:b1`）
- TTL 5 分钟（`BOMCacheTTLLong`）
- 失效：写入路径调用 `InvalidateBOMExtended(bomID, materialID)` 删除关联 key
- 无降级：Redis 不可用时直接走 DB（`s.cache == nil` 时跳过）

### 3.4 分页：Keyset 替代 OFFSET

- 传统 OFFSET 在大数据量下性能急剧下降（`OFFSET 100000` 仍需扫描 100000 行）
- Keyset 基于 `(created_at, id)` 元组游标，`O(log N)` 复杂度
- 索引支撑：`idx_bom_items_bom_created_id (bom_id, created_at DESC, id DESC)`
- 限制：仅支持"下一页"模式，不支持随机页码

## 4. 风险评估

| 风险 | 等级 | 缓解措施 |
| ---- | ---- | ---- |
| 旧数据迁移失败 | 高 | 双写期 + 灰度切换 + 回滚 SQL 备份 |
| 同步引擎死锁 | 中 | 短事务 + 重试退避 + 死锁检测 |
| Redis 不可用 | 低 | 缓存层透明降级（直接走 DB） |
| 三级模型复杂度高 | 中 | 文档 + 测试覆盖 + 渐进式上线 |
| 性能不达标 | 中 | 压测 + 索引 + 缓存组合拳 |

## 5. 验收标准

- [x] 三级 BOM 列表可正常加载
- [x] 批量操作（1000+ 条）无丢失
- [x] 同步规则可创建、触发、查看结果
- [x] 通知中心可显示变更事件
- [x] 版本控制：创建快照、对比、回滚
- [x] 替代件：手动添加、智能推荐
- [x] 优化建议：5+ 种类型检测
- [x] BOM 关系：继承/组装/覆盖三种类型
- [x] 50 并发 P95 < 2s
- [x] 缓存命中率 > 70%
- [x] Go 单测 16/16 通过
- [x] Vitest 组件测试 16/16 通过
- [x] Playwright E2E 10/10 通过

## 6. 团队分工

| 角色 | 负责 |
| ---- | ---- |
| 后端 | API 设计 + 服务实现 + 数据库迁移 + Go 单测 |
| 前端 | Vue 组件 + 路由 + 状态管理 + Vitest |
| 测试 | Playwright E2E + 压测脚本 + 性能评估 |
| 文档 | 设计方案 + 实施记录 + 验收清单 |
