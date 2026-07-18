# BOM Studio P2 完成与端到端验证 实施计划

## Context

在 `bom-studio-p2-features-implementation-plan.md` 已规划的 P2 三大功能（撤销/重做、BOM 模板库、并发冲突解决）基础上，本计划聚焦于：
1. 修复后端编译错误（`errors` 包未导入）；
2. 注册新路由（乐观锁、冲突检测、撤销/重做、另存为模板）；
3. 补充撤销/重做的 BOM 头 / 子系统 / 替代料支持；
4. 完成前端 Composable / Embed / TemplatePicker / ConflictResolutionModal 改造；
5. 编写后端 4 个 + 前端 7 个测试用例（按项目硬约束 80% 行覆盖）；
6. 按"100% 更新文档"硬约束，新建/更新 5 份设计文档 + 1 份 v2 测试报告；
7. 启动服务并端到端验证 5 类新接口。

**前置完成度**（基于现状探索）：
- 数据库迁移 `027_bom_lock_version.sql` 已存在；
- 模型 `BOM` / `BOMItem` / `BOMSubsystem` / `BOMItemSubstitute` 已含 `LockVersion` 字段；
- `UndoStackService`、`GetLock`、`CheckConflict`、`UndoBOMEdit`、`RedoBOMEdit`、`SaveAsTemplate` 等服务层方法已实现；
- Handler 层 `GetBOMLock` / `CheckBOMConflict` / `GetUndoStack` / `UndoBOMEdit` / `RedoBOMEdit` / `SaveProjectBOMAsTemplate` 等已写；
- 路由尚未注册（`bom_scope_handler.go:1026, 1053` `errors` 包未导入，无法编译）。

## 实施步骤

### Step 1: 修复后端编译错误 + 注册新路由

**1.1 修复 `errors` 包未导入**
- 文件：`d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\bom_scope_handler.go`
- 改动：import 块新增 `"errors"` 包
- 验证：`go build ./...` 通过

**1.2 注册 P2 路由**（`internal/api/router/router.go`，在 `bomScope` group 内，紧跟现有 `/items/batch-delete` 之后）
```go
// v2.1 P2: 乐观锁 + 冲突检测
bomScope.GET("/:bomId/lock", production.GetBOMLock)
bomScope.POST("/:bomId/conflict/check", production.CheckBOMConflict)
// v2.1 P2: 撤销/重做
bomScope.GET("/:bomId/undo-stack", production.GetUndoStack)
bomScope.POST("/:bomId/undo", production.UndoBOMEdit)
bomScope.POST("/:bomId/redo", production.RedoBOMEdit)
// v2.1 P2: 另存为模板（按 scope 分发）
bomScope.POST("/project/:projectId/:bomId/save-as-template", production.SaveProjectBOMAsTemplate)
bomScope.POST("/batch/:batchId/:bomId/save-as-template", production.SaveBatchBOMAsTemplate)
bomScope.POST("/product/:productId/:bomId/save-as-template", production.SaveProductBOMAsTemplate)
```

### Step 2: 补充撤销/重做的实体类型支持

**2.1 扩展 `applyUndoOpDB`**（`bom_scope.go:1054-1100`）
- 在 `switch op.EntityType` 中新增 `case UndoEntityBOM:`：根据 direction+action 解析 OldValue/NewValue JSON，更新 BOM 头（remark / version / status），`lock_version+1`
- 新增 `case UndoEntityBOMSub:`：BOMSubsystem 的增/删/改
- 新增 `case UndoEntityBOMSubst:`：BOMItemSubstitute 的增/删/改
- 每个分支调用 `s.audit.RecordAudit(EntityType=..., Action=direction)` 留痕

### Step 3: 前端 Composable 增强（useBomStudio.ts）

| 字段/方法 | 类型 | 说明 |
|---|---|---|
| `undo()` | 方法 | `sendToFrame({type:'bom-studio:undo'})` |
| `redo()` | 方法 | `sendToFrame({type:'bom-studio:redo'})` |
| `getLock()` | 方法 | `sendToFrame({type:'bom-studio:request-lock'})` |
| `requestItems()` | 方法 | `sendToFrame({type:'bom-studio:request-items'})` |
| `lockVersion` | `ref<number>` | 当前 BOM 服务端版本 |
| `lockState` | `ref<'synced'\|'stale'\|'unknown'>` | 本地与服务端对比结果 |
| `conflictPayload` | `ref<any>` | 409 冲突载荷 |
| `pollLockVersion(intervalMs=30000)` | 方法 | 定时调 `getLock()` |
| `onConflictDetected(cb)` | 方法 | 监听 `bom-studio:conflict` |
| 消息类型扩展 | `handleMessage` switch 内新增 `bom-studio:lock` / `bom-studio:conflict` / `bom-studio:undo-result` / `bom-studio:items` 4 个 case | 更新本地状态 |
| 快捷键 | `keydown` 监听器：`Ctrl+Z` → `undo()`，`Ctrl+Y` / `Ctrl+Shift+Z` → `redo()` | 仅 `mode !== 'view'` 时启用 |

### Step 4: 前端 BomStudioEmbed.vue 改造

工具栏新增（位置：现有"刷新"按钮之后、"导出/导入"之前）：
- **撤销按钮** `n-button`：图标 `arrow-undo`，绑定 `@click="handleUndo"`，禁用条件 `undoStack.length === 0 || saving`
- **重做按钮** `n-button`：图标 `arrow-redo`，绑定 `@click="handleRedo"`，禁用条件 `redoStack.length === 0 || saving`
- **锁版本标签** `n-tag`：`type` 根据 `lockState` 映射（synced→success, stale→warning, unknown→default），内容 `🔒 v${lockVersion}`
- **另存为模板按钮** `n-button`：图标 `bookmark-outline`，点击弹 NModal 收集 name/code/description/tags → `bomScopeAPI.saveAsTemplate(...)`

新增 `ConflictResolutionModal` 引用与显隐状态；拦截 `bom-studio:conflict` 消息弹窗。

### Step 5: ConflictResolutionModal.vue 新建

Props：`visible: boolean; conflict: ConflictPayload; onResolve: (choice: 'force'|'reload'|'discard') => void`

布局：Naive UI `NModal preset="dialog"`，内含：
- 顶部 NAlert 显示当前版本 vs 你的版本
- 中部 NDataTable 展示 `conflict.fields` / `conflict.items` 差异
- 底部 NRadioGroup 三选一：强制覆盖 / 重新加载 / 放弃修改
- footer：取消 / 应用选择 按钮

### Step 6: BomTemplatePicker.vue 改造

- 引入 `bomScopeAPI` + `onMounted` 异步拉取 `listConfigTemplates()`
- 模板列表数据替换硬编码数组，保留 `blank` / `auto` 兜底
- 选中后 `emit('select', templateId)`，由调用方决定传 `auto` / `blank` / `tpl_<id>`
- 新增"加载失败" NEmpty 兜底

### Step 7: bom-scope.ts API 补全

新增方法：
```ts
saveAsTemplate: (scope: 'project'|'batch'|'product', parentId: string, bomId: string, data: any) => 
  request.post(`/bom-scope/${scope}/${parentId}/${bomId}/save-as-template`, data),
getBOMLock: (bomId: string) => request.get(`/bom-scope/${bomId}/lock`),
checkBOMConflict: (bomId: string, payload: { expected_version: number; expected_items?: any[] }) => 
  request.post(`/bom-scope/${bomId}/conflict/check`, payload),
getUndoStack: (bomId: string, params?: { include_ops?: boolean; limit?: number }) => 
  request.get(`/bom-scope/${bomId}/undo-stack`, { params }),
undoBOMEdit: (bomId: string) => request.post(`/bom-scope/${bomId}/undo`, {}),
redoBOMEdit: (bomId: string) => request.post(`/bom-scope/${bomId}/redo`, {}),
```

### Step 8: 后端测试（`go test`，行覆盖 ≥ 80%）

| 文件 | 用例 |
|---|---|
| `internal/service/production/bom_scope_undo_test.go`（新） | `TestUndoStack_PushPop` / `TestUndoStack_TTLExpiry`（用 `time.NewTimer` 缩短到 100ms）/ `TestUndoStack_Capacity50` / `TestUndoStack_RedoAfterUndo` / `TestUndoStack_ConcurrentSafe`（goroutine 并发 Push 100 次） |
| `internal/service/production/bom_scope_lock_test.go`（新） | `TestGetLock_Initial` / `TestCheckConflict_StaleVersion` / `TestCheckConflict_CurrentVersion` / `TestBatchUpdate_VersionIncrement` / `TestBatchUpdate_StaleVersionFails` / `TestBatchUpdate_PartialStaleFail` |
| `internal/service/production/bom_scope_save_template_test.go`（新） | `TestSaveAsTemplate_RoundTrip`（建 BOM+items → 存模板 → 应用于新 BOM → 断言 item 数与字段 2 位小数一致） |
| `internal/api/handler/bom_scope_handler_test.go`（新） | 三个 handler（`UndoBOMEdit` / `GetBOMLock` / `CheckBOMConflict`）的 HTTP 集成测试（`httptest.NewRecorder`） |

### Step 9: 前端测试（Vitest，阈值 80/77/68/70）

| 文件 | 用例 |
|---|---|
| `src/composables/useBomStudio.test.ts`（补） | `selectBom sends correct postMessage` / `handleMessage routes 8 types`（含新增 undo/redo/conflict/lock/items）/ `autoSave debounces 3s`（`vi.useFakeTimers`） |
| `src/composables/useBomStudio.undo.test.ts`（新） | `Ctrl+Z 触发 undo` / `Ctrl+Y 触发 redo` / `undoStack 长度变化时事件触发` |
| `src/views/bom/components/BomStudioEmbed.test.ts`（新） | 工具栏渲染含 save/undo/redo/lock-tag / 点击 undo 调 api / lock tag 颜色反映 state |
| `src/views/bom/components/BomStudioEmbed.conflict.test.ts`（新） | 409 响应打开 `ConflictResolutionModal` / "强制覆盖"重试带 `force=true` |
| `src/views/bom/components/ConflictResolutionModal.test.ts`（新） | 三 radio 选项切换 / 确认按钮 emit `resolve` |
| `src/components/BomTemplatePicker.test.ts`（新） | 从 API 加载模板列表 / 选中后 emit `select` |
| `src/views/bom/components/BOMConfigTemplates.test.ts`（新） | 填补既有空缺：创建/编辑/删除/应用各 1 用例 |

### Step 10: 文档更新（保留原件 + 新版）

| 文件 | 操作 | 版本 |
|---|---|---|
| `.trae/documents/bom-studio-deepening-optimization-plan-v2.md` | **保留** | v2 |
| `.trae/documents/bom-studio-deepening-optimization-plan-v2.1.md` | 新建：新增 §7 模板库 E2E、§8 撤销/重做、§9 乐观锁；引用 v2 为基础 | v2.1 |
| `.trae/documents/three-level-bom-test-report.md` | **保留** | v1 |
| `.trae/documents/three-level-bom-test-report-v2.md` | 新建：新增 §8 P2 功能验证（3 子节）+ 更新 §6 已知问题（undo TTL=30min 等）+ 更新 §7 验收标准 | v2 |
| `.trae/documents/bom-undo-redo-design-v1.md` | 新建：内存环形缓冲设计、TTL、并发、与 audit 集成 | v1 |
| `.trae/documents/bom-optimistic-locking-design-v1.md` | 新建：lock_version 语义、conflict diff 格式、客户端重试策略 | v1 |
| `.trae/documents/bom-template-library-e2e-design-v1.md` | 新建：模板 CRUD + 另存为 + 从模板创建的全链路 | v1 |

所有新文档首部加 "本版本基于 v2 / v1 (2026-07-07) 更新，原件保留"。

## 关键文件清单

**后端新增 / 修改**：
- 修改：`internal/api/handler/bom_scope_handler.go`（import errors）
- 修改：`internal/api/router/router.go`（注册 9 个新路由）
- 修改：`internal/service/production/bom_scope.go`（扩展 applyUndoOpDB）
- 测试：4 个新 `_test.go`

**前端新增 / 修改**：
- 新建：`src/views/bom/components/ConflictResolutionModal.vue`
- 修改：`src/composables/useBomStudio.ts`、`src/views/bom/components/BomStudioEmbed.vue`、`src/components/BomTemplatePicker.vue`、`src/api/bom-scope.ts`
- 测试：7 个新 / 补 `.test.ts`

**文档**：3 个新设计文档 + 1 个 v2.1 优化方案 + 1 个 v2 测试报告

## 复用的现有工具

- 审计：`BOMAuditService.RecordAudit` / `RestoreFromAudit` / `DiffFields`（`internal/service/production/bom_audit_service.go`）
- 响应：`response.OK` / `response.Error` / `ErrorWithData`（`internal/api/response/response.go`）
- 分页：`parsePagination`（`internal/api/handler/ids.go:46`）
- ID 解析：`paramModelIDNamed`（`internal/api/handler/ids.go:15`）
- 模型模板：`BOMConfigTemplate`（`internal/model/bom_v2.go:54-71`）
- 前端 UI：`BOMConfigTemplates.vue` / `BomTemplatePicker.vue` 模板 CRUD 模式
- postMessage 协议：`bom-studio:*`（`useBomStudio.ts:49-86`）
- 测试工具：`mountWithPlugins` from `@/test-utils`、`newTestService(t)` from `integration_test.go`、`testutil.NewTestDB(t)`

## 验证策略

### 编译与单元测试
1. `cd backend-go && go build ./...` — 必须通过
2. `cd backend-go && go test ./internal/service/production/... ./internal/api/handler/... -count=1 -v` — 全部 PASS
3. `cd frontend-vue && npm run typecheck` — 0 error
4. `cd frontend-vue && npm run test:unit -- --coverage` — 80/77/68/70 阈值达标

### 启动服务
5. 启动后端：`cd backend-go && go run ./cmd/server -port 15055`（后台）
6. 启动前端：`cd frontend-vue && npm run dev -- --port 15057`（后台）

### 端到端（curl + 浏览器）
7. 登录获取 token → `POST /api/v1/auth/login`
8. **模板库**：`POST /api/v1/bom-scope/project/<pid>/<bid>/save-as-template -d '{"name":"T1","code":"T1"}'` → 200；`GET /api/v1/bom-scope/config-templates` 含 T1；前端"从模板创建"按钮可用
9. **乐观锁**：A 读 v=0、B 读 v=0、B 调 batch update 成功（v=1）、A 再调 → **409** + diff；前端"强制覆盖"重试成功
10. **撤销/重做**：连续 2 次 batch update → undo 栈长度 2；`POST /undo` → 项回到初始值，audit 出现 `Action=undo`；`POST /redo` → 重新应用；前端 Ctrl+Z / Ctrl+Y 快捷键工作
11. 浏览器：访问 `localhost:15057/bom` → 任选 BOM → Studio tab → 工具栏出现"另存为模板/撤销/重做/🔒 v0"按钮 → 触发 409 → ConflictResolutionModal 弹出
12. 截图保存到 `.trae/documents/screenshots/p2-*.png` 作为视觉证据

## 风险与缓解

| 风险 | 等级 | 缓解 |
|---|---|---|
| 撤销栈重启丢失 | 中 | TTL 30 min 上限；标注为 session-scoped；v3.2 可平滑升级 DB 版 |
| BOM Studio iframe XSS（模板名含 `<script>`） | 低 | Naive UI 默认转义；E2E 用例 #8 验证；middleware 已加 `SecurityHeaders` |
| 批量更新单条过期导致整批失败 | 高 | 单条 `expected_lock_version` per item；部分成功仍返回 success/fail 计数；前端展示部分失败明细 |
| 测试阈值回归 | 中 | 7 个新测试文件，针对新增代码 85%+ 行覆盖 |
| 内存撤销栈内存膨胀 | 低 | 50 项上限 + 30 min TTL + 每 key 锁；单 BOM 长会话最多 50×4KB=200KB |
| 后端启动时 migration 027 缺执行 | 中 | 启动 AutoMigrate 列表已含 `BOM` 等模型，`lock_version` 字段经 struct tag 自动加列；`027_bom_lock_version.sql` 仅供 MySQL 手动迁移留档 |

## 下一步

退出 Plan 模式后按 Step 1 → Step 10 顺序实施；每完成一个 Step 在 TaskList 中标记进度；最后跑验证清单 12 项。
