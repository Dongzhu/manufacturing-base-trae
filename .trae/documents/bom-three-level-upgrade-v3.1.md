# BOM 三级分层管理系统 v3.1 升级方案

## Context

用户提出对 BOM（物料清单）系统执行全面设计升级与性能优化，构建项目级 / 批次级 / 产品级三级分层管理架构，实现精细化编辑、结构化重构与智能化优化。

经现状核查，后端 Go 的三级 BOM 数据模型、scope 服务、V2 服务、深设计模型、数据库迁移（000039–000052 + 025）均已就位；前端 `BomV2View.vue` 已包含 6 个分区（列表 / 批量 / 校验 / 同步 / 通知 / 组态），路由 `/production/bom-v2` 已注册，`api/bomV2.ts` 已存在并被使用。

主要缺口：
- **后端**：batch_update/batch_delete 缺乐观锁与持久化；版本对比/回滚服务未实现；替代件服务、优化算法、组态模板应用、继承/组装/覆盖 HTTP 处理器均不完整
- **前端**：BomV2View 缺 4 个分区（版本控制 / 替代件 / 优化 / 关系），缺 Excel 导入导出、影响分析弹窗、虚拟滚动
- **性能**：缺 50 并发压测、缓存层、Keyset 分页
- **文档**：v3.0 → v3.1 升级文档尚未建立

本方案在保持现有 V3/V4 独立 HTML 编辑器与最小入侵原则下，按 6 阶段推进，最终交付完整可用的三级 BOM 系统并满足性能指标。

---

## Phase 1 — 后端硬化（P0，影响最大，约 4d）

**目标**：补齐 V2 后端缺口，DB 持久化完整，支持 1000+ 批量。

### 1.1 完整 batch_update / batch_delete 持久化
- 文件：`backend-go/internal/service/production/bom_v2_service.go`
- 在 `BatchUpdateBOMItems` 中加入 `Where("id=? AND version=?", item.ID, item.Version).Updates(...)` 乐观锁；缺 `updated_at` 字段
- 同步写 `BOMChangeNotification`（change_log）
- 复用：`model.BOMItem` 已有 Version 字段、`model.BOMChangeNotification` 已存在
- 验证：`go test ./internal/service/production -run TestBatchUpdate -v`

### 1.2 版本对比 / 回滚服务
- 新建：`backend-go/internal/service/production/bom_version_service.go`
- 方法：`CompareVersions(ctx, bomID, vA, vB) (*VersionDiff, error)`、`RollbackTo(ctx, bomID, targetVersion, userID) error)`、`ListVersions(ctx, bomID) ([]Version, error)`、`CreateSnapshot(ctx, bomID, userID) error`
- 每次 save BOM 自动调用 `CreateSnapshot` 写 `model.BOMVersion.Snapshot` (JSON 序列化整树)
- 新建处理器：`backend-go/internal/api/handler/bom_version_handler.go` → 路由 `GET /api/v1/bom-scope/versions/:bom_id`、`POST /bom-scope/versions/diff`、`POST /bom-scope/versions/rollback`
- 新建迁移：`database/migrations/000053_bom_version_snapshots.up.sql`（在 `bom_versions` 表加 `change_summary JSON`、`diff_stats` 字段）
- 验证：手工保存 2 次版本后 curl diff

### 1.3 替代件服务
- 新建：`backend-go/internal/service/production/bom_substitute_service.go`
- 复用 `model.BOMItemSubstitute`（已在 `bom_relations.go`/`bom_deep.go`）
- 方法：`AddSubstitute(ctx, bomItemID, materialID, priority, ratio)`、`RemoveSubstitute`、`SuggestAlternative(ctx, materialID, qty) ([]Suggestion)` — 基于库存（`Inventory.Quantity`）+ 单价启发式
- 处理器 + 路由：`GET /bom-scope/items/:id/substitutes`、`POST /bom-scope/items/:id/substitutes`、`DELETE /bom-scope/substitutes/:id`

### 1.4 优化算法
- 在 `bom_v2_service.go` 新增 `OptimizeBOM(ctx, bomID) ([]OptimizationSuggestion, error)`
- 规则：重复物料合并 / 数量异常（>1000 或 <0.001） / 关键件单价=0 / 替代件推荐 / 库存不足
- 输出按 severity 排序，结构：`{ id, type, severity, message, current_value, suggested_value, impact_score }`
- 复用：`ValidateBOM` 的检测结果作为基础

### 1.5 组态模板应用
- `bom_scope.go` 新增 `ApplyConfigTemplate(ctx, templateID, baseBOMID, params map[string]any) (*BOM, error)`
- 按 `BOMConfigRule.RuleType` 顺序执行（condition / formula / reference / calculation）
- 写入 BOMItem 后自动回传 `BOMChangeNotification`
- 路由：`POST /bom-scope/templates/:id/apply`

### 1.6 继承/组装/覆盖 HTTP 处理器
- `bom_scope.go` 已有 service 方法但缺 HTTP 层
- 新建：`backend-go/internal/api/handler/bom_relation_handler.go`
- 路由：`POST /bom-scope/relations/inheritance`、`POST /bom-scope/relations/assembly`、`POST /bom-scope/relations/override`、`GET /bom-scope/relations/:bom_id`

**验证**：
```bash
cd backend-go && go build ./... && go test ./internal/service/production/... -v
# 启动后手动验证
curl -X POST http://localhost:15055/api/v1/bom-scope/versions/rollback -H "Authorization: Bearer $TOKEN" -d '{"bom_id":"...","target_version":"v2"}'
```

---

## Phase 2 — 前端 API & 路由（P0，约 0.5d）

### 2.1 扩展 `frontend-vue/src/api/bomV2.ts`
- 新增方法：
  ```ts
  listBOMVersions(bomId), compareBOMVersions(bomId, vA, vB),
  rollbackBOMVersion(bomId, targetVersion, reason),
  listSubstitutes(itemId), addSubstitute(itemId, data), removeSubstitute(id),
  createInheritance(data), createAssembly(data), createOverride(data),
  applyConfigTemplate(templateId, baseBomId, params),
  optimizeBOM(bomId), impactAnalysis(bomId, changes),
  importBOMExcel(file), exportBOMExcel(bomId)
  ```
- `importBOMExcel` 用 `FormData`，`Content-Type: multipart/form-data`
- `exportBOMExcel` 用 `Blob` + `URL.createObjectURL`

### 2.2 导航入口
- `frontend-vue/src/layouts/AppShell.vue` 菜单配置加 `{ key: 'bom-v2', title: '三级BOM管理', icon: 'tree', to: '/production/bom-v2' }`
- 现有路由 `production-bom-v2`（router/index.ts:48）已可用

**验证**：浏览器访问 `http://localhost:15057/production/bom-v2`，菜单点击无 404

---

## Phase 3 — 前端 UI 补全（P1，约 3d）

### 3.1 BomV2View 新增 4 个分区
- 文件：`frontend-vue/src/views/production/BomV2View.vue`（当前 803 行）
- `menuOptions` 追加 4 项（保持已有 6 项不变）：
  ```ts
  { label: '版本控制', key: 'version', icon: renderIcon('HistoryOutlined') },
  { label: '替代件', key: 'substitute', icon: renderIcon('SwapOutlined') },
  { label: '优化建议', key: 'optimize', icon: renderIcon('BulbOutlined') },
  { label: 'BOM关系', key: 'relations', icon: renderIcon('ApartmentOutlined') }
  ```
- 每个分区独立 `<section v-if="activeMenu === '...'">`，复用现有 `.section`、`.section-toolbar`、`.batch-toolbar` 样式

### 3.2 版本控制分区
- 选择 BOM → `listBOMVersions` → 时间线列表
- 双版本对比：双选 `NSelect` → `compareBOMVersions` → 三栏 diff 视图（仅物料 / 已修改 / 已删除）
- 回滚：`NPopconfirm` → `rollbackBOMVersion` → 成功后刷新

### 3.3 替代件分区
- 选 BOM → 加载 items → `NDataTable` 行内可展开子表展示替代件
- 新增替代件表单：物料ID / 单价折扣 / 优先级 / 可用库存（NSelect 选物料）
- 删除用 `NPopconfirm`

### 3.4 优化分区
- `optimizeBOM` 返回 `OptimizationSuggestion[]` → 卡片网格
- 按 severity 着色：high 红色 NTag / medium 黄色 / low 蓝色
- "应用建议"按钮：批量调用 update 写回 DB（带二次确认弹窗）

### 3.5 BOM关系分区（继承/组装/覆盖）
- `NTabs`：3 个 TabPane
- 继承 Tab：父 BOM NSelect + 子 BOM NSelect + 继承类型 NInput + override 规则 JSON 编辑器
- 组装 Tab：组装 BOM + 组件 BOM + 数量 + 排序
- 覆盖 Tab：子 BOM + 父项 + 覆盖类型 + 新物料/数量/单价

### 3.6 工具栏加导入/导出
- 顶部加 `<NButton @click="showImport = true">导入 Excel</NButton>` 与导出按钮
- 导入：`<NUpload :custom-request="uploadBOMFile">` → `importBOMExcel` → 成功后 `loadAllBOMs()`
- 导出：`window.open('/api/v1/bom-scope/export?bom_id=' + id + '&token=' + token)`

**验证**：手动点击 6+4 = 10 个分区无 console.error；Vitest 跑 `BomV2View.test.ts`

---

## Phase 4 — 性能优化（P1，约 2d）

### 4.1 数据库索引
- 新建：`database/migrations/000054_bom_perf_indexes.up.sql`
  ```sql
  CREATE INDEX idx_boms_scope_active ON boms(bom_scope, is_active, created_at DESC);
  CREATE INDEX idx_bom_items_bom_material ON bom_items(bom_id, material_id);
  CREATE INDEX idx_bom_notifications_status ON bom_change_notifications(bom_id, status, created_at DESC);
  CREATE INDEX idx_bom_sync_rules_pair ON bom_sync_rules(source_bom_id, target_bom_id);
  ```

### 4.2 查询优化
- `BOMScopeService.ListByScope` 用 `Preload("Items", func(db) db.Limit(500))` 防 N+1
- 大列表用 keyset 分页：`WHERE created_at < ? AND id < ?` 代替 OFFSET

### 4.3 缓存层
- 复用现有 `internal/cache` 包（如不存在则新建 `bom_cache.go`）
- keys：`BOMVersionList(bomID)` / `BOMSubstitute(itemID)` / `BOMOptimization(bomID)`，TTL 5min，写时失效

### 4.4 前端虚拟滚动
- BomV2View 批量分区 1000+ 行时用 `<n-virtual-list>` 替换 `NDataTable`
- 仅在 `batchItems.length > 200` 时启用虚拟化

### 4.5 50 并发压测
- 新建：`backend-go/scripts/loadtest/bom_loadtest.go`
- 用 Go `vegeta` 或脚本跑 `GET /api/v1/bom-scope/list?scope=product` 50 并发 P95 < 2s
- 输出 JSON 报告

**验证**：浏览器 DevTools Performance 录制首屏 < 2s；后端 `go test -bench=^BenchmarkBOM -benchmem`

---

## Phase 5 — 测试（P2，约 2d）

### 5.1 后端单测
- 新建：`backend-go/internal/service/production/bom_v2_service_test.go`
- 覆盖：batch_create 1000 条 < 3s / batch_update 乐观锁冲突 / ValidateBOM 各类 issue / SyncBOM 冲突解决三策略 / OptimizeBOM 至少 4 类建议
- 目标：覆盖率 ≥ 80%

### 5.2 前端组件测试
- 新建/扩展：`frontend-vue/src/views/production/BomV2View.test.ts`
- 覆盖：10 个分区切换 / 批量 1000 行渲染 < 1s / 版本对比 diff 渲染 / 模拟 API 错误

### 5.3 E2E 集成
- 新建：`frontend-vue/e2e/bom-v2.spec.ts`（Playwright）
- 流程：新建项目BOM → 关联批次BOM → 关联产品BOM → 配置同步规则 → 触发同步 → 通知中心出现新通知 → 批量更新物料 → 运行优化 → 验证替代件列表

**验证**：
```bash
cd backend-go && go test ./... -cover
cd frontend-vue && pnpm test && pnpm e2e
```

---

## Phase 6 — 文档（P2，约 1d）

### 6.1 新建文档版本
- 目录：`docs/11-versioned-specs/v3.1-bom-three-level-upgrade/`
- 保留 v3.0 不动（项目硬约束：原始文档不删不改）
- 文件结构：
  - `00-overview.md` — 三级BOM 架构图（Mermaid）、目标、范围
  - `01-api-reference.md` — 全部 V2 endpoint（路径、参数、返回、错误码）
  - `02-data-model.md` — 新表/字段 ER 图
  - `03-frontend-guide.md` — 10 个分区操作流程与截图占位
  - `04-test-report.md` — Phase 5 单测/E2E 报告
  - `05-performance-report.md` — Phase 4 压测数据
  - `06-changelog.md` — v3.0 → v3.1 变更清单
  - `99-rollback-plan.md` — 回滚方案
- 更新 `docs/11-versioned-specs/README.md` 索引指向 v3.1

### 6.2 README 与现有文档
- 不修改 `docs/01-architecture/`、`docs/09-deliverables/`、`docs/10-optimization/`（保留原版）

**验证**：docs 目录结构 + Markdown 链接检查

---

## 优先级总览

| 阶段 | 优先级 | 工期 | 影响 |
|---|---|---|---|
| 1 后端硬化 | P0 | 4d | 阻塞前端所有新增功能 |
| 2 前端 API + 路由 | P0 | 0.5d | 入口必备 |
| 3 前端 UI 补全 | P1 | 3d | 用户可见 |
| 4 性能优化 | P1 | 2d | 50 并发 + 99.9% 一致性达标 |
| 5 测试 | P2 | 2d | 质量门 |
| 6 文档 | P2 | 1d | 合规与版本管理 |

**总工期**：约 12.5 工作日

---

## 关键修改文件清单

**后端新建**（约 6 文件）：
- `backend-go/internal/service/production/bom_version_service.go`
- `backend-go/internal/service/production/bom_substitute_service.go`
- `backend-go/internal/api/handler/bom_version_handler.go`
- `backend-go/internal/api/handler/bom_relation_handler.go`
- `database/migrations/000053_bom_version_snapshots.up.sql`
- `database/migrations/000054_bom_perf_indexes.up.sql`

**后端修改**（约 3 文件）：
- `backend-go/internal/service/production/bom_v2_service.go`（补 batch_update 乐观锁、optimize 算法）
- `backend-go/internal/service/production/bom_scope.go`（补 ApplyConfigTemplate）
- `backend-go/internal/api/handler/bom_v2_handler.go`（补版本/替代件/优化路由）

**前端新建**（约 2 文件）：
- `frontend-vue/src/api/bomV2.ts`（扩展方法）
- `frontend-vue/e2e/bom-v2.spec.ts`

**前端修改**（约 3 文件）：
- `frontend-vue/src/views/production/BomV2View.vue`（新增 4 分区 + 导入/导出 + 虚拟滚动）
- `frontend-vue/src/layouts/AppShell.vue`（菜单加三级BOM入口）
- `frontend-vue/src/views/production/BomV2View.test.ts`（扩展测试）

**文档新建**（约 9 文件）：
- `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/{00-99}*.md`（8 文件）
- `docs/11-versioned-specs/README.md`（追加索引）

**复用现有**：
- `model.BOMItem` / `model.BOMVersion` / `model.BOMChangeNotification` / `model.BOMConfigTemplate` / `model.BOMConfigRule` / `model.BOMInheritance` / `model.BOMAssembly` / `model.BOMOverride` / `model.BOMItemSubstitute`
- `bom_scope.go` 已有 `CreateBOMInheritance` / `CreateBOMAssembly` / `CreateBOMOverride` service 方法（仅缺 HTTP 层）
- `BomV2View.vue` 现有 6 分区样式（`.section` / `.section-toolbar` / `.batch-toolbar`）
- 路由 `production-bom-v2`（router/index.ts:48）已注册
- `api/bomV2.ts` 已存在并被 BomV2View 引用

---

## 端到端验证

1. **启动服务**：
   ```bash
   cd backend-go && go run cmd/server/main.go   # :15055
   cd frontend-vue && pnpm dev                   # :15057
   ```
2. **登录** admin/admin123
3. **访问** `http://localhost:15057/production/bom-v2`
4. **逐个验证 10 个分区**：列表 / 批量 / 校验 / 同步 / 通知 / 组态 / 版本 / 替代件 / 优化 / 关系
5. **导入 Excel** → 创建 1000 行 → 虚拟滚动流畅
6. **触发同步** → 通知中心出现记录
7. **运行优化** → 4+ 条建议出现 → 应用 1 条 → DB 更新
8. **后端压测** 50 并发 → P95 < 2s
9. **运行测试** `go test ./... -cover` + `pnpm test` + `pnpm e2e`
10. **核对文档** v3.1 目录 8 个文件齐全 + README 索引更新

---

## 风险与缓解

| 风险 | 缓解 |
|---|---|
| 乐观锁导致批量冲突激增 | 引入重试机制 + 报告 `BatchOpResult.failed_count` |
| 快照表爆炸 | TTL 90 天自动清理 + 仅在 is_active 切换时强制快照 |
| 1000 行渲染卡顿 | 虚拟滚动 + 分批 fetch |
| Excel 格式差异 | 严格 schema 校验 + 错误行号返回 |
| V3/V4 iframe 独立 HTML 与新版本冲突 | 保持 iframe 不动，Vue 主页面是新版本 |
