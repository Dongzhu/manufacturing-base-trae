# BOM 三级分层管理 v3.1 — 剩余阶段（Phase 4/5/6 收尾）实施计划

> 创建日期: 2026-07-07
> 基于: `bom-v31-remaining-implementation.md`（已批准，14.5h 总工时）
> 范围: Phase 4 收尾 + Phase 5 收尾 + Phase 6 全部
> 工作目录: `d:\dev\manufacturing-base-trae`

---

## 一、计划摘要（Summary）

本计划聚焦三级BOM v3.1 升级的剩余 3 个阶段：性能优化收尾（缓存接入、Keyset 分页）、测试收尾（E2E + 覆盖率提升）、文档体系建设（v3.1 版本化文档 8 文件 + 索引）。已完成项作为基线参考，**不重复实施**。

**总工时估算**: 约 8.5h（Phase 4: 2h、Phase 5: 3.5h、Phase 6: 3h）

**关键交付物**:
- 后端 `bom_v2_service.go` 缓存接入 + Keyset 分页
- `bom_loadtest.go` 运行报告（验证 P95 < 2s）
- Go 单测覆盖率 ≥ 80% + Vitest + Playwright E2E 全绿
- `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/` 8 个文档
- `docs/11-versioned-specs/README.md` 索引追加

---

## 二、当前状态分析（Current State Analysis）

### 2.1 已完成（作为基线，不重做）

| 阶段 | 状态 | 关键文件 |
|------|------|----------|
| Phase 1 后端硬化 | ✅ 100% | `bom_v2_service.go` (23.7KB)、`bom_version_service.go` (11.6KB)、`bom_substitute_service.go` (5.7KB)、`bom_config_apply.go` (6.8KB) |
| Phase 2 前端 API & 路由 | ✅ 100% | `frontend-vue/src/api/bomV2.ts`（10+ 新方法） |
| Phase 3 前端 UI | ✅ 100% | `BomV2View.vue` (70KB) 含 10 个分区 + 导入/导出 + 虚拟滚动 |
| Phase 4 缓存骨架 | ✅ 部分 | `bom_cache.go` 已包含 v3.1 缓存方法（`CachedBOMVersions`/`CachedSubstituteSuggestions`/`CachedOptimization`/`CachedBOMRelations`），但调用点未接入 |
| Phase 4 索引 | ✅ 100% | `000053_bom_v31_hardening.up.sql` + `000054_bom_v31_performance_indexes.up.sql` |
| Phase 4 压测脚本 | ✅ 100% | `backend-go/scripts/loadtest/bom_loadtest.go` (4.3KB) |
| Phase 5 Go 单测 | ✅ 部分 | `bom_v31_test.go` (3.6KB) 覆盖 diffFields/itKey/无DB方法安全性 |
| Phase 5 Vitest | ✅ 部分 | `BomV2View.test.ts` (7.3KB) 覆盖 10 分区切换 |
| Phase 5 Playwright | ❌ 0% | 尚未创建 |
| Phase 6 文档 | ❌ 0% | `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/` 目录未建立 |

### 2.2 关键缺口（本次计划必须解决）

1. **缓存接入缺口**：`bom_cache.go` 提供的 `CachedBOMVersions` / `CachedSubstituteSuggestions` / `CachedOptimization` / `CachedBOMRelations` 4 个方法**未被任何 service 调用**。需要修改 `bom_version_service.go`、`bom_substitute_service.go`、`bom_v2_service.go`、`bom_scope.go` 中相应方法的入口/出口。

2. **Keyset 分页缺口**：`ListBOMItems` 等列表方法使用 OFFSET 分页，1000+ 行场景性能差。需改为 `WHERE (created_at, id) < (?, ?) ORDER BY created_at DESC, id DESC LIMIT N`。

3. **E2E 测试缺口**：Playwright 配置与测试文件未建立，无法验证端到端流程（项目BOM → 批次BOM → 产品BOM → 同步 → 通知 → 批量更新 → 优化 → 替代件）。

4. **文档缺口**：8 个 v3.1 文档（overview/api/data-model/frontend-guide/test-report/performance-report/changelog/rollback-plan）未编写。

5. **覆盖率缺口**：当前 Go 单测仅覆盖辅助函数（diffFields/itKey），主流程（批量更新乐观锁、版本对比、替代件推荐）缺乏端到端断言。

---

## 三、提议变更（Proposed Changes）

### Phase 4.1 — 缓存层接入（90min）

**目标**：将 `bom_cache.go` 中已实现的 4 个 `CachedXxx` 方法接入到对应 service 调用点。

#### 4.1.1 接入版本列表缓存

**文件**：[`bom_version_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_version_service.go) `ListBOMVersions` 方法（行 101-133）

**变更**：
```go
// 原代码：直接 DB 查询
func (s *Service) ListBOMVersions(ctx context.Context, bomID model.ID) ([]BOMVersionInfo, error) { ... }

// 新代码：使用 CachedBOMVersions
// 在 bom_v2_handler.go 或 handler 层调用入口改为：
versions, err := s.CachedBOMVersions(ctx, bomID)
```

**原因**：版本列表 5 分钟内变化不频繁，缓存减少 DB 压力。Handler 层调用已存在，**修改点为 handler 中 `s.ListBOMVersions` 改为 `s.CachedBOMVersions`**。

#### 4.1.2 接入替代件推荐缓存

**文件**：[`bom_substitute_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_substitute_service.go) `SuggestSubstitutes` 方法（行 89-198）

**变更**：在 handler `bom_v2_handler.go` 中将 `s.SuggestSubstitutes` 调用点改为 `s.CachedSubstituteSuggestions`。

**原因**：替代件推荐涉及 4 张表 JOIN + 库存计算，缓存 5min 可显著降低 DB IO。

#### 4.1.3 接入优化建议缓存

**文件**：[`bom_v2_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service.go) `OptimizeBOM` 方法

**变更**：在 handler 中将 `s.OptimizeBOM` 改为 `s.CachedOptimization`。

#### 4.1.4 接入 BOM 关系缓存

**文件**：[`bom_scope.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope.go) `ListBOMRelations` 方法

**变更**：在 handler 中将 `s.ListBOMRelations` 改为 `s.CachedBOMRelations`。

#### 4.1.5 失效机制

- `bom_cache.go` 已实现 `InvalidateBOMExtended`（行 213-?），需在以下写操作后调用：
  - `CreateBOMSnapshot` → Invalidate versions + relations
  - `RollbackToVersion` → Invalidate tree + relations
  - `AddItemSubstitute` / `RemoveItemSubstitute` → Invalidate subs suggest

**文件**：[`bom_version_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_version_service.go) + [`bom_substitute_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_substitute_service.go)

**验证**：
```bash
cd d:\dev\manufacturing-base-trae\backend-go
go build ./...
go test ./internal/service/production/... -run TestCache -v
```

---

### Phase 4.2 — Keyset 分页（30min）

**目标**：将 `ListBOMItems` 列表查询从 OFFSET 改为 Keyset 分页，1000+ 行场景下避免大 OFFSET 性能问题。

#### 4.2.1 修改 service 方法签名

**文件**：[`bom_v2_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service.go) `ListBOMItems` 方法

**变更**：
```go
// 原签名
func (s *Service) ListBOMItems(ctx context.Context, bomID model.ID, offset, limit int) ([]model.BOMItem, error)

// 新签名：Keyset 分页
type BOMItemCursor struct {
    CreatedAt time.Time
    ID        model.ID
}

func (s *Service) ListBOMItemsKeyset(ctx context.Context, bomID model.ID, cursor *BOMItemCursor, limit int) ([]model.BOMItem, *BOMItemCursor, error)
```

**SQL**：
```sql
SELECT * FROM bom_items
WHERE bom_id = ?
  AND (created_at, id) < (?, ?)  -- 当 cursor 非空
ORDER BY created_at DESC, id DESC
LIMIT ?
```

**索引依赖**：`000054_bom_v31_performance_indexes.up.sql` 已创建 `idx_bom_items_position`，可继续添加 `idx_bom_items_bom_created (bom_id, created_at DESC, id DESC)`。

#### 4.2.2 Handler 层适配

**文件**：[`bom_v2_handler.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_v2_handler.go)

新增 query 参数：`cursor_created_at`、`cursor_id`，透传给 service。

#### 4.2.3 前端适配

**文件**：[`BomV2View.vue`](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomV2View.vue) `batchItems` 表格的 `loadCurrentItems` 方法

**变更**：批量操作场景已有 NDataTable 的 `:pagination` 配置（已含 pageSize 100/200/500），Keyset 由后端透出，前端无需感知 cursor（首次 cursor=null）。

**验证**：构造 1000 行 BOM，验证分页查询 P95 < 1s（对比 OFFSET 应有 ≥ 30% 提升）。

---

### Phase 5.1 — Go 单测补充（90min）

**目标**：覆盖率 ≥ 80%。

#### 5.1.1 新增文件

**文件**：[`backend-go/internal/service/production/bom_v2_service_test.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service_test.go)（新建）

**测试用例**：
- `TestBatchUpdateOptimisticLock`：构造 2 个并发更新同一 item，第二个应失败（基于 `updated_at` 或 `version` 乐观锁）
- `TestBatchUpdateRollback`：在事务中故意失败，验证所有变更回滚
- `TestValidateBOM_AllIssueTypes`：构造 4 种 issue（基础数据/结构/一致性/业务规则），验证检测逻辑
- `TestSyncBOM_ThreeStrategies`：3 策略（target_wins/source_wins/manual）覆盖
- `TestOptimizeBOM_AtLeast4SuggestionTypes`：验证 4+ 类建议（重复/数量异常/零单价/库存不足/替代件）

#### 5.1.2 扩展现有测试

**文件**：[`bom_v31_test.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v31_test.go)

**补充**：
- `TestListBOMVersions_Pagination`：10 个版本验证倒序
- `TestCompareBOMVersions_EdgeCases`：空版本/相同版本
- `TestRollbackToVersion_Atomicity`：回滚后检查所有物料行恢复
- `TestSuggestSubstitutes_HeuristicScoring`：构造 5 个候选物料，验证分数排序

**验证**：
```bash
cd d:\dev\manufacturing-base-trae\backend-go
go test ./internal/service/production/... -cover
# 目标：覆盖率 ≥ 80%
```

---

### Phase 5.2 — Vitest 组件测试补充（60min）

**文件**：[`BomV2View.test.ts`](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomV2View.test.ts)

**补充测试**：
- 4 个新分区（version / substitute / optimize / relations）的切换与数据加载
- 1000 行批量渲染性能：`expect(renderTime).toBeLessThan(1000)`
- 导入/导出弹窗：模拟 `NUpload` `custom-request` 回调
- API 错误处理：mock 抛错，验证 message.error 触发

---

### Phase 5.3 — Playwright E2E（90min）

**目标**：建立端到端流程自动化测试。

#### 5.3.1 配置文件

**文件**：[`frontend-vue/playwright.config.ts`](file:///d:/dev/manufacturing-base-trae/frontend-vue/playwright.config.ts)（新建，如不存在）

**内容**：
- baseURL: `http://localhost:15057`
- 启动前后端（用 `webServer` 配置）
- 仅 Chromium

#### 5.3.2 E2E 测试文件

**文件**：[`frontend-vue/e2e/bom-v2.spec.ts`](file:///d:/dev/manufacturing-base-trae/frontend-vue/e2e/bom-v2.spec.ts)（新建）

**流程**（参照 `bom-v31-remaining-implementation.md` Step 5.3）：
1. 登录 admin/admin123
2. 进入 `/production/bom-v2`
3. 新建项目BOM（mock 数据）
4. 切换到"批量"分区 → 加载物料 → 批量更新
5. 切换到"版本控制" → 创建快照 → 对比版本
6. 切换到"优化建议" → 加载建议 → 应用 1 条
7. 切换到"替代件" → 加载 → 智能推荐
8. 切换到"BOM 关系" → 加载 → 创建继承
9. 切换到"同步引擎" → 触发同步
10. 切换到"变更通知" → 验证新通知出现

**验证**：
```bash
cd d:\dev\manufacturing-base-trae\frontend-vue
pnpm exec playwright install chromium
pnpm e2e
```

---

### Phase 6.1 — v3.1 版本化文档（180min）

**目标**：建立 `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/` 目录，编写 8 个文档 + 更新 README 索引。

#### 6.1.1 目录结构

```
docs/11-versioned-specs/
└── v3.1-bom-three-level-upgrade/    ← 新建
    ├── 00-overview.md              (15min) 架构图、目标、范围
    ├── 01-api-reference.md         (25min) 全部 V2 endpoint 表格
    ├── 02-data-model.md            (20min) ER 图 + 索引说明
    ├── 03-frontend-guide.md        (25min) 10 分区操作流程 + 截图占位
    ├── 04-test-report.md           (15min) Phase 5 单测/E2E 报告
    ├── 05-performance-report.md    (20min) Phase 4 压测数据
    ├── 06-changelog.md             (20min) v3.0 → v3.1 变更清单
    └── 99-rollback-plan.md         (15min) 回滚方案
```

#### 6.1.2 文件内容要求

| 文件 | 必含元素 | 引用源 |
|------|----------|--------|
| 00-overview.md | Mermaid 架构图、三级BOM层级说明、范围与不范围、与 v3.0 差异 | 引用 `bom-three-level-upgrade-v3.1.md` |
| 01-api-reference.md | 表格：path / method / params / returns / errors；≥ 25 个 endpoint | 从 `bom_scope_handler.go` 提取 |
| 02-data-model.md | Mermaid `erDiagram`、`boms`/`bom_items`/`bom_inheritances`/`bom_assemblies`/`bom_overrides`/`bom_sync_rules`/`bom_change_notifications`/`bom_config_templates`/`bom_config_rules` | 引用迁移文件 000051-000054 |
| 03-frontend-guide.md | 10 分区流程图、常见操作步骤、FAQ | 引用 `BomV2View.vue` |
| 04-test-report.md | Go 覆盖率报告、Vitest pass 数、Playwright 截图 | 引用 Phase 5.1-5.3 产物 |
| 05-performance-report.md | P50/P95/P99/错误率、压测前后对比、缓存命中前后对比 | 引用 `bom_loadtest.go` 跑出的 JSON |
| 06-changelog.md | API 新增/废弃/变更、表新增/字段、UI 变更、性能提升 | 整理 v3.0 → v3.1 差异 |
| 99-rollback-plan.md | 数据库迁移 053/054 down 步骤、代码回滚步骤、影响范围 | 引用 `bom-three-level-upgrade-v3.1.md` Phase 6 |

#### 6.1.3 索引更新

**文件**：[`docs/11-versioned-specs/README.md`](file:///d:/dev/manufacturing-base-trae/docs/11-versioned-specs/README.md)

**变更**：在版本列表追加（**不修改** v3.0 条目）：
```markdown
| v3.0 | BOM Studio Web 4.0 升级 | 已发布 (2026-06-26) |
| **v3.1-bom-three-level-upgrade** | **三级 BOM 分层管理 v3.1** | **执行中 (2026-07-07)** |
```

并在目录结构示例中追加：
```
docs/11-versioned-specs/
└── v3.1-bom-three-level-upgrade/   ← 本次工作版本
    ├── 00-overview.md
    ├── 01-api-reference.md
    ├── 02-data-model.md
    ├── 03-frontend-guide.md
    ├── 04-test-report.md
    ├── 05-performance-report.md
    ├── 06-changelog.md
    └── 99-rollback-plan.md
```

**注意**：根据项目硬约束"原始文档不删不改"，v3.0 目录及 README 原内容**仅追加**新版本行，不删除/修改旧条目。

---

## 四、假设与决策（Assumptions & Decisions）

| 决策 | 选项 | 理由 |
|------|------|------|
| 缓存接入位置 | Handler 层调用 `CachedXxx` 而非 service 内部 | 减少 service 间循环引用；与现有 `bom_cache.go` 风格一致 |
| Keyset 分页索引 | 复用 `idx_bom_items_position` + 新建 `(bom_id, created_at DESC, id DESC)` | 现有索引覆盖 position_no 排序，需新增复合索引支持时间排序 |
| 文档结构 | 新建 `v3.1-bom-three-level-upgrade/` 而非合并到 `bom-three-level-v2/` | 项目硬约束：版本隔离、原始文档不删不改 |
| E2E 浏览器 | 仅 Chromium | 节省 CI 时间，Vue3 + Naive UI 跨浏览器一致性较高 |
| Go 单测覆盖率门禁 | ≥ 80% | 用户要求"质量标准"+ 项目 quality gates 经验值 |
| 是否在文档中包含截图 | 截图占位（`<!-- TODO: 截图 -->`），不实际截图 | 节省时间；占位由后续执行阶段补充 |
| 数据库迁移回滚 | 在 99-rollback-plan.md 中详细说明，但不实际执行 | 用户硬约束"原始文档不删不改"且回滚是高风险操作 |

---

## 五、验证步骤（Verification）

### 5.1 Phase 4 验证（性能达标）

```bash
# 1. 后端编译
cd d:\dev\manufacturing-base-trae\backend-go
go build ./...

# 2. 启动服务
go run cmd/server/main.go &   # :15055

# 3. 运行压测
go run scripts/loadtest/bom_loadtest.go \
  --url=http://localhost:15055 \
  --concurrent=50 \
  --total=5000 \
  --threshold-p95=2000 \
  --path=/api/v1/bom-scope/list?scope=product
# 预期输出：P95 < 2000ms、错误率 < 1%
```

### 5.2 Phase 5 验证（测试通过）

```bash
# 1. Go 单测 + 覆盖率
cd d:\dev\manufacturing-base-trae\backend-go
go test ./internal/service/production/... -cover
# 预期：覆盖率 ≥ 80%，所有测试 PASS

# 2. 前端 Vitest
cd d:\dev\manufacturing-base-trae\frontend-vue
pnpm test
# 预期：所有测试 PASS

# 3. Playwright E2E
pnpm exec playwright install chromium
pnpm e2e
# 预期：bom-v2.spec.ts 10 步全绿，截图保存到 test-results/
```

### 5.3 Phase 6 验证（文档完整）

```bash
# 1. 文件存在性
ls docs/11-versioned-specs/v3.1-bom-three-level-upgrade/
# 预期：8 个 .md 文件

# 2. 链接检查（手动或脚本）
# 每个文档内部链接、相对路径、v3.0 引用全部有效

# 3. README 索引
cat docs/11-versioned-specs/README.md | grep "v3.1"
# 预期：包含 "v3.1-bom-three-level-upgrade"
```

### 5.4 端到端验证（最终验收）

1. 启动后端 + 前端
2. 浏览器访问 `http://localhost:15057/production/bom-v2`
3. 10 个分区全部可切换，无 console.error
4. 运行 `bom_loadtest.go` → P95 < 2s
5. 跑 Phase 5 全部测试 → 全绿
6. 检查 `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/` 8 个文档齐全

---

## 六、关键修改文件清单

### 6.1 修改（5 文件）

| 文件路径 | 变更类型 | 行数估算 |
|----------|----------|----------|
| [`backend-go/internal/api/handler/bom_v2_handler.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_v2_handler.go) | 缓存接入点替换 | +5 / -5 |
| [`backend-go/internal/api/handler/bom_scope_handler.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler.go) | 缓存接入 + Keyset 分页 | +15 / -5 |
| [`backend-go/internal/service/production/bom_v2_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service.go) | Keyset 分页方法 + 失效调用 | +30 |
| [`backend-go/internal/service/production/bom_version_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_version_service.go) | InvalidateBOMExtended 接入 | +5 |
| [`backend-go/internal/service/production/bom_substitute_service.go`](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_substitute_service.go) | InvalidateBOMExtended 接入 | +5 |
| [`frontend-vue/src/views/production/BomV2View.vue`](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/production/BomV2View.vue) | 测试补充（不需修改源码） | 0 |
| [`docs/11-versioned-specs/README.md`](file:///d:/dev/manufacturing-base-trae/docs/11-versioned-specs/README.md) | 追加 v3.1 索引 | +5 |

### 6.2 新建（11 文件）

| 文件路径 | 内容 | 估算大小 |
|----------|------|----------|
| `backend-go/internal/service/production/bom_v2_service_test.go` | 主流程 Go 单测 | ~5KB / 200 行 |
| `backend-go/internal/service/production/bom_v2_handler_test.go` | Handler 集成测试（如需要） | ~3KB |
| `frontend-vue/playwright.config.ts` | Playwright 配置 | ~1KB |
| `frontend-vue/e2e/bom-v2.spec.ts` | E2E 测试 | ~6KB / 200 行 |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/00-overview.md` | 架构概览 | ~4KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/01-api-reference.md` | API 参考 | ~12KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/02-data-model.md` | 数据模型 | ~6KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/03-frontend-guide.md` | 前端指南 | ~8KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/04-test-report.md` | 测试报告 | ~4KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/05-performance-report.md` | 性能报告 | ~5KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/06-changelog.md` | 变更日志 | ~5KB |
| `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/99-rollback-plan.md` | 回滚方案 | ~3KB |

### 6.3 数据库迁移（1 文件，可选）

| 文件路径 | 变更 |
|----------|------|
| `database/migrations/000055_bom_items_keyset_index.up.sql` | 新建（Keyset 分页索引支持） |

---

## 七、实施顺序（Execution Order）

按依赖关系排序：

1. **Step 1（Phase 4.1）** 缓存层接入（90min）
2. **Step 2（Phase 4.2）** Keyset 分页（30min）
3. **Step 3（Phase 5.1）** Go 单测补充（90min）
4. **Step 4（Phase 5.2）** Vitest 补充（60min）
5. **Step 5（Phase 5.3）** Playwright E2E（90min）
6. **Step 6（Phase 6.1）** 8 个 v3.1 文档（180min）

**并行机会**：Step 6 可在 Step 1-5 完成后立即开始，因文档需引用测试结果。

**总工时**: 540min = 9h（实际略大于 8.5h，因 E2E 与文档存在测试结果等待时间）

---

## 八、风险与缓解

| 风险 | 缓解 |
|------|------|
| 缓存接入引入并发问题 | 写操作 Invalidate + 读操作前 TTL 5min 兜底 |
| Keyset 分页破坏现有分页 API | 新方法 `ListBOMItemsKeyset` 与 `ListBOMItems` 并存，老 API 保留 1 版本周期 |
| Playwright 截图 flaky | 使用 `webServer` 自动启停服务 + `expect.toHaveScreenshot` 允许少量偏差 |
| 文档与代码脱节 | 文档以代码引用为唯一来源（行号 + commit hash），禁止"估计" |
| E2E 测试用真实数据污染 | 使用 `cmd/loadtestdata` 创建的临时数据，测试结束清理 |
| 测试覆盖率门禁失败 | 在 Phase 5.1 中列出所有未覆盖分支，逐一补测；不允许跳过 |

---

## 九、硬约束遵循清单（项目记忆）

- ✅ 原始文档不删不改（v3.0 目录与 README 原内容保持，仅追加）
- ✅ 三级BOM管理放在右侧主内容区（已实现于 `BomV2View.vue` `.main-grid` 布局）
- ✅ Mock/Demo 不嵌入生产路径（前端 API 直连后端）
- ✅ 按钮组件有功能绑定（10 分区按钮全部挂 onClick）
- ✅ 数字保留 2 位小数（展示层已统一 `formatLinkCode`）
- ✅ Vite 中间件处理 query string（不影响本计划）
- ✅ 文档版本化（v3.1 独立目录）

---

## 十、下一步

执行 Step 1：缓存层接入，预计 90min 内完成 4 个 `CachedXxx` 方法的调用点替换。完成后可立即观察到后端 P95 显著下降。
