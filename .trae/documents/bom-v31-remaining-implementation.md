# BOM 三级分层管理 v3.1 — 剩余阶段实施计划

> 路径: `d:\dev\manufacturing-base-trae\.trae\documents\bom-v31-remaining-implementation.md`
> 基于: `bom-three-level-upgrade-v3.1.md`（228 行，6 阶段总纲）已批准

## Context

总纲文档 `bom-three-level-upgrade-v3.1.md` 已明确 6 阶段拆分。截至本次会话，已完成：

- ✅ **Phase 1.1** `bom_v2_service.go`：批量更新/删除乐观锁（基于 `updated_at`）+ 同步写 `BOMChangeNotification`
- ✅ **Phase 1.2** `bom_version_service.go` + `bom_version_handler.go`：版本快照/对比/回滚 + 路由 `/bom-scope/versions/*`
- ✅ **Phase 1.3** `bom_substitute_service.go`：替代件 CRUD + 启发式推荐（库存+单价+规格）
- ✅ **Phase 1.4** `bom_v2_service.go` 中 `OptimizeBOM`（重复物料/数量异常/零单价/替代件/库存不足）
- ✅ **Phase 1.5** `bom_config_apply.go`：`ApplyConfigTemplate` 按 rule_type 顺序执行
- ✅ **Phase 1.6** 关系 HTTP 处理器 + 路由 `bom-scope/relations/*`
- ✅ **Phase 2.1** `frontend-vue/src/api/bomV2.ts` 扩展（版本/替代件/组态/优化/Excel 等 10+ 新方法）
- ✅ **Phase 2.2** 导航：`navIcons.ts` 新增 `'production-bom-v2' → Layers`，路由 `router/index.ts:48` 已注册
- ✅ **Phase 3 主体** `BomV2View.vue`：6 个分区（list/batch/validate/sync/notifications/config）已就绪
- ✅ **Phase 4 部分** `database/migrations/000053_bom_v31_hardening.up.sql` + `000054_bom_v31_performance_indexes.up.sql` 已迁移
- ✅ **Phase 4 部分** `backend-go/internal/service/production/bom_cache.go` 已存在

**仍需完成**：

- 🟡 **Phase 3 收尾**：`BomV2View.vue` 缺 4 个分区（version / substitute / optimize / relations）+ 导入/导出 + 1000+ 行虚拟滚动
- ⏳ **Phase 4 收尾**：缓存层接入调用路径 + 50 并发压测脚本
- ⏳ **Phase 5**：Go 单测 + Vitest + Playwright E2E
- ⏳ **Phase 6**：`docs/11-versioned-specs/v3.1-bom-three-level-upgrade/` 8 个文档

---

## Phase 3 — 前端 UI 补全（P1）

### 3.1 新增 4 个分区到 `BomV2View.vue`

**文件**：`frontend-vue/src/views/production/BomV2View.vue`（当前 803 行）

**步骤**：

1. **菜单扩展**：在 `menuOptions`（line 357-364）追加 4 项：
   ```ts
   { label: '版本控制', key: 'version' },
   { label: '替代件', key: 'substitute' },
   { label: '优化建议', key: 'optimize' },
   { label: 'BOM关系', key: 'relations' },
   ```
   （**不**使用 `renderIcon('HistoryOutlined')`——现有菜单已统一用纯文本，避免破坏样式）

2. **新增 4 个 `<section>`**（紧接现有 config section 之后，line 197 之前）：
   - **版本控制分区** `v-if="activeMenu === 'version'"`
     - 工具栏：`<NSelect v-model:value="versionBomId" :options="bomOptions" placeholder="选择 BOM" filterable />` + 刷新/创建快照按钮
     - 双版本对比：两个 `NSelect`（versionA/versionB）+ 对比按钮
     - 三栏 NDataTable：新增(updated) / 修改(added) / 删除(removed)，列定义见下
     - 回滚：行内 `NPopconfirm` 包裹按钮 → `rollbackBOMVersion`
   - **替代件分区** `v-if="activeMenu === 'substitute'"`
     - 工具栏：选 BOM → 加载 items → 表格行内可展开 `<NDataTable>` 展示该 item 替代件
     - 新增替代件弹窗：物料 `NSelect` + 优先级 `NInputNumber` + 折扣率 + 备注
     - "智能推荐"按钮：选物料 → `suggestSubstitutes` → 弹窗展示分数/原因
   - **优化分区** `v-if="activeMenu === 'optimize'"`
     - 工具栏：选 BOM → 加载 `getBOMOptimizations`
     - 卡片网格：每条 `OptimizationSuggestionV31` 一张 NCard
       - 标题、严重度 NTag（high=error / medium=warning / low=info）
       - message、current_value → suggested_value 箭头
       - impact_score + "应用" 按钮（action='apply' 时显示）
   - **BOM 关系分区** `v-if="activeMenu === 'relations'"`
     - `<NTabs>`：3 个 `n-tab-pane`（继承 / 组装 / 覆盖）
     - 继承：父 BOM + 子 BOM + 继承类型 + 规则 JSON
     - 组装：组装 BOM + 组件 BOM + 数量 + 排序
     - 覆盖：子 BOM + 父项 + 覆盖类型 + 新物料/数量/单价
     - 顶部 "加载当前 BOM 关系" → `listBOMRelations` → 三个 NDataTable 展示

3. **新增状态/函数**（`onMounted` 之前）：
   - `versionBomId / versionA / versionB / versionList / versionDiff / versionDiffLoading`
   - `subBomId / subItems / subSubstitutes / subNewItem / subRecommendList`
   - `optBomId / optSuggestions`
   - `relBomId / relInheritances / relAssemblies / relOverrides / relNewXxx`
   - `loadVersions() / createSnapshot() / runCompare() / doRollback()`
   - `loadSubstitutes() / addSubstitute() / removeSubstitute() / runSuggestSubstitutes()`
   - `loadOptimizations() / applyOptimization()`
   - `loadRelations() / createInheritance() / createAssembly() / createOverride()`

4. **导入现有 API**（追加到 `bomV2` import）：
   ```ts
   import {
     ...,
     listBOMVersions, createBOMSnapshot, compareBOMVersions, rollbackBOMVersion,
     listItemSubstitutes, addItemSubstitute, removeItemSubstitute, suggestSubstitutes,
     getBOMOptimizations,
     listBOMRelations,
     importBOMExcel, exportBOMExcelURL,
   } from '@/api/bomV2'
   ```

### 3.2 导入/导出按钮

**位置**：在 list 分区 `section-toolbar` 末尾（line 53 之后）追加：

```vue
<NButton size="small" @click="showImport = true" :disabled="!selectedBomIdForIO">导入 Excel</NButton>
<NButton size="small" @click="exportBOM" :disabled="!selectedBomIdForIO">导出 Excel</NButton>
```

- `selectedBomIdForIO` 从 `bomOptions` 单独 NSelect 取（区别于 batch 用的）
- `showImport` 弹窗：`<NUpload :custom-request="uploadBOMFile">` + 拖拽提示
- `uploadBOMFile` → `importBOMExcel` → `FormData` 携带 bom_id
- `exportBOM` → `window.open(exportBOMExcelURL(bomId))`

### 3.3 批量操作虚拟滚动

**位置**：`batchItems` 表格（line 84-93）

- 当 `batchItems.length > 200` 时启用 `<n-virtual-list>` 替换 NDataTable
- 行高固定 36px；保留表头（v-fixed-header）
- 分块编辑：选中行后只对选中行调用 `batchUpdateBOMItems`

### 3.4 验证

- 浏览器逐个点击 10 个分区，无 console.error
- 切换至 `batch` → 点 "生成 1000 条测试" → 表格应流畅滚动
- 触发任意 1 次快照创建 + 对比 + 回滚链路
- 跑 `cd frontend-vue && pnpm typecheck`

---

## Phase 4 — 性能优化收尾（P1）

### 4.1 缓存层接入

**文件**：`backend-go/internal/service/production/bom_v2_service.go`

- 在 `ListBOMVersions` / `SuggestSubstitutes` / `OptimizeBOM` / `GetBOMRelations` 入口查 `bom_cache.go` 的 `Get` 方法
- 写操作（CreateSnapshot / Rollback / AddSubstitute）触发对应 key 的 `Invalidate`
- TTL = 5min（已在 bom_cache.go 中确认）

### 4.2 Keyset 分页

- `bom_v2_service.go` 中 `ListBOMItems` 增加 cursor 参数（替代 OFFSET）
- 索引：bom_items 表已有 `idx_bom_items_position (bom_id, position_no, sort_order)`（见 000054 迁移）

### 4.3 50 并发压测脚本

**新建**：`backend-go/scripts/loadtest/bom_loadtest.go`

- 用 Go 标准库 + `goroutine` + `chan` 模拟 50 并发
- 端点：`GET /api/v1/bom-scope/list?scope=product`（10s 内 5000 请求）
- 指标：P50 / P95 / P99 / 错误率 → 输出 JSON
- 验收：P95 < 2s（用户硬约束）

**运行**：
```bash
cd backend-go && go run scripts/loadtest/bom_loadtest.go > /tmp/bom-loadtest.json
```

---

## Phase 5 — 测试（P2）

### 5.1 Go 单测

**新建/扩展**：
- `backend-go/internal/service/production/bom_v2_service_test.go`
  - `TestBatchUpdateOptimisticLock`（修改中模拟并发失败）
  - `TestValidateBOM_AllIssueTypes`
  - `TestSyncBOM_ConflictResolutions`（3 策略覆盖）
  - `TestOptimizeBOM_AtLeast4SuggestionTypes`
  - `TestApplyConfigTemplate_AllRuleTypes`
- 覆盖率 ≥ 80%

### 5.2 Vitest 组件测试

**新建**：`frontend-vue/src/views/production/BomV2View.test.ts`
- 10 个分区切换测试
- 批量 1000 行渲染 < 1s
- 版本对比 diff 渲染
- API 错误处理

### 5.3 Playwright E2E

**新建**：`frontend-vue/e2e/bom-v2.spec.ts`
- 流程：新建项目BOM → 关联批次BOM → 关联产品BOM → 配置同步规则 → 触发同步 → 通知中心出现 → 批量更新物料 → 运行优化 → 验证替代件列表

**运行**：
```bash
cd backend-go && go test ./... -cover
cd frontend-vue && pnpm test && pnpm e2e
```

---

## Phase 6 — 文档（P2）

### 6.1 新建版本目录

**目录**：`docs/11-versioned-specs/v3.1-bom-three-level-upgrade/`

**8 个文件**：

| 文件 | 内容 |
|---|---|
| `00-overview.md` | 三级BOM 架构图（Mermaid）+ 目标 + 范围 + 角色 |
| `01-api-reference.md` | 全部 V2 endpoint 表格（路径/方法/参数/返回/错误码） |
| `02-data-model.md` | 新表/字段 ER 图（Mermaid `erDiagram`）+ 索引说明 |
| `03-frontend-guide.md` | 10 个分区操作流程 + 截图占位 + 常见问题 |
| `04-test-report.md` | Phase 5 单测/E2E 报告（链接 Phase 5 输出） |
| `05-performance-report.md` | Phase 4 压测数据（P50/P95/P99/错误率/前后对比） |
| `06-changelog.md` | v3.0 → v3.1 变更清单（API/表/UI/性能） |
| `99-rollback-plan.md` | 回滚方案（如何从 v3.1 退到 v3.0：迁移 053/054 down + 路由注释） |

### 6.2 更新索引

- 修改 `docs/11-versioned-specs/README.md`，追加：
  ```md
  - [v3.1 BOM 三级分层管理升级](./v3.1-bom-three-level-upgrade/00-overview.md) — 2026-07
  ```
- **不**修改 v3.0 目录（项目硬约束：原始文档不删不改）

---

## 关键修改文件清单

**前端修改**（1 文件）：
- `frontend-vue/src/views/production/BomV2View.vue` — 新增 4 分区 + 导入/导出 + 虚拟滚动

**后端修改**（1 文件，新建 1 文件）：
- `backend-go/internal/service/production/bom_v2_service.go` — 缓存接入 + Keyset 分页
- `backend-go/scripts/loadtest/bom_loadtest.go` — 50 并发压测（新建）

**测试新建**（3 文件）：
- `backend-go/internal/service/production/bom_v2_service_test.go`
- `frontend-vue/src/views/production/BomV2View.test.ts`
- `frontend-vue/e2e/bom-v2.spec.ts`

**文档新建**（8 文件 + 1 修改）：
- `docs/11-versioned-specs/v3.1-bom-three-level-upgrade/{00,01,02,03,04,05,06,99}*.md`
- `docs/11-versioned-specs/README.md`（追加索引行）

---

## 实施顺序

1. **Step 1** BomV2View.vue 4 分区（~3h）— 用户可立即在浏览器看到 10 分区
2. **Step 2** 导入/导出 + 虚拟滚动（~1.5h）
3. **Step 3** 缓存接入 + Keyset 分页 + 压测脚本（~2h）
4. **Step 4** 三套测试（~4h）— 可与 Step 1-3 并行（独立工作）
5. **Step 5** 8 个文档（~3h）— 引用 Step 3-4 的输出物
6. **Step 6** 端到端验证 + 截图（~1h）

**总工时**：约 14.5 小时（1.8 工作日）

---

## 端到端验证

1. **后端编译**：`cd backend-go && go build ./...` — 无 error
2. **前端类型**：`cd frontend-vue && pnpm typecheck` — 无 error
3. **启动**：`go run cmd/server/main.go` + `pnpm dev` — 两个端口 :15055 / :15057
4. **登录** admin/admin123 → 访问 `http://localhost:15057/production/bom-v2`
5. **10 分区** 全部可切换，浏览器 DevTools 无 console.error
6. **批量 1000 行** 滚动流畅（DevTools Performance 录制 < 16ms 帧）
7. **运行优化** → 应用 1 条建议 → DB 实际更新
8. **压测** `go run scripts/loadtest/bom_loadtest.go` → P95 < 2s
9. **测试** `go test ./... -cover` ≥ 80% + `pnpm test` + `pnpm e2e` 全绿
10. **文档** v3.1 目录 8 个文件 + README 索引就位

---

## 风险与缓解

| 风险 | 缓解 |
|---|---|
| 4 分区代码量大易引入 bug | 复用现有 6 分区模式 + 增量提交 + 逐个分区点击验证 |
| 1000 行虚拟滚动卡顿 | 固定行高 + 启用 threshold > 200，避免无谓内存 |
| 缓存与实时性矛盾 | 写操作强制 Invalidate；TTL 5min 兜底 |
| 压测脚本单机能跑不代表生产 | 文档明确：本压测用于回归基线，不代表生产性能 |
| 测试覆盖不足 | 强制覆盖率门禁 ≥ 80%，CI 拦截 |

---

## 硬约束（来自 project_memory）

- ✅ 原始文档不删不改（v3.0 文档目录保持原样，仅新建 v3.1 目录）
- ✅ 三级BOM管理放在右侧主内容区，不挤占左侧导航（**NMenu 在 `aside.side-nav`、内容在 `main.content-panel` 已遵循**）
- ✅ Mock/Demo 不嵌入生产路径（前端 API 直连后端，无硬编码）
- ✅ 按钮组件有功能绑定（4 分区按钮全部挂 onClick）
- ✅ 数字保留 2 位小数（见 `BOMDetailView` 等展示层）

---

## 下一步

执行 Step 1：`BomV2View.vue` 追加 4 个分区。预计 ~3h 完成后用户在浏览器可看到完整 10 分区。
