# BOM Studio P2 三项功能实施计划

## Context

在 BOM Studio 深化优化 v2 基础上推进 P2 级功能落地，回应用户对"撤销/重做、BOM 模板库、并发冲突解决"的明确要求。
- v2 已完成 P0（加载/反馈/分页）与 P1（搜索/导入导出/批量操作）共 22 项任务
- 现有后端 `BOMConfigTemplate` 模型 + 路由 + handlers 已就绪，前端 `BOMConfigTemplates.vue` / `BomTemplatePicker.vue` 已存在但未端到端串通
- 审计服务 `BOMAuditService.RecordAudit/RestoreFromAudit` 已就绪，可作为撤销的"事后取证"层
- `BatchUpdateBOMItems` 已用 `updated_at` 做 hint，缺专用 lock_version 列与冲突检测 API
- 项目硬约束：文档 100% 更新、原件保留、版本化管理；前端 80% 行覆盖率；Go + Vue 3 + Naive UI 技术栈

## 关键决策

| 决策点 | 选项 | 选择 |
|---|---|---|
| 乐观锁 `lock_version` 列位置 | 两表都加 / 仅 boms / 保持现状 | **两表都加**（boms + bom_items，精确捕捉批量项级冲突） |
| 撤销/重做范围 | 仅物料项 / 含 BOM 头 / **全部变更** | **全部变更**（物料项 + BOM 头 + 关联子系统/替代料） |
| 撤销栈持久化 | 内存 / DB 新表 | 内存 `sync.Map`（TTL 30 分钟，0 新表；后续可平滑升级 DB 版） |

## 实施步骤

### Step 1: 后端基础设施（数据库 + 模型）

**1.1 新建迁移** `backend-go/database/migrations/027_bom_lock_version.sql`

```sql
ALTER TABLE boms        ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_items   ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_subsystems       ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
ALTER TABLE bom_item_substitutes ADD COLUMN lock_version INT NOT NULL DEFAULT 0;
CREATE INDEX idx_bom_items_bom_lock ON bom_items(bom_id, lock_version);
```

**1.2 模型字段**（参考 `internal/model/extended.go:19-120`、`bom_v2.go:54-71`）

| 文件 | 变更 |
|---|---|
| `internal/model/extended.go` | `BOM` / `BOMItem` / `BOMSubsystem` / `BOMItemSubstitute` 加 `LockVersion int \`gorm:"default:0" json:"lock_version"\`` |
| `internal/testutil/db.go`（行 116-131） | AutoMigrate 列表补 `&model.BOMAuditLog{}`、`&model.BOMConfigTemplate{}`、新 lock_version 字段（通过 AutoMigrate 自动加） |

### Step 2: Feature C — 乐观锁 + 冲突检测

| 文件 | 变更 | LOC |
|---|---|---|
| `internal/service/production/bom_scope.go` | 新增 `GetLock(ctx, bomID) (*LockInfo, error)`、`CheckConflict(ctx, bomID, expectedVersion, clientItems) (*ConflictDiff, error)`；返回 `ErrConcurrentModify` | +110 |
| `internal/service/production/bom_v2_service.go`（`BatchUpdateBOMItems` 行 377） | UPDATE 加 `WHERE lock_version = ?`；成功行 `lock_version++`；`RowsAffected==0` → 返回 409 | +30 |
| `internal/service/production/bom_v2_service.go`（`BatchDeleteBOMItems`） | 同上加锁与版本自增 | +15 |
| `internal/service/production/bom_scope.go`（`UpdateBOM` / `DeleteBOM`） | BOM 头更新加 lock 检查 | +25 |
| `internal/api/handler/bom_scope_handler.go` | 新增 `GetBOMLock` / `CheckBOMConflict`；409 返回 `response.Error(c, 409, 40901, "BOM已被他人修改", data)` 携带 `diff` | +55 |
| `internal/api/router/router.go`（行 427-494 的 bomScope group 内） | 注册 `GET /:bomId/lock` / `POST /:bomId/conflict/check` | +2 |

**响应格式**（409 冲突）：
```json
{"code": 40901, "message": "BOM已被他人修改", "data": {
  "current_version": 3, "your_version": 1,
  "diff": [
    {"field": "items.3.quantity", "old": "10.00", "new": "15.00"},
    {"field": "header.remark", "old": "...", "new": "..."}
  ],
  "server_time": "2026-07-08T10:30:00Z"
}}
```

### Step 3: Feature B — 撤销/重做（覆盖全部变更）

| 文件 | 变更 | LOC |
|---|---|---|
| `internal/service/production/undo_stack.go`（新） | `UndoStackService`（`sync.Map` + 每条 `(bomID,userID)` 一个环形缓冲 50 项 / TTL 30 min）；记录 op 类型（`update`/`delete`/`create`）、`EntityType`（`bom`/`bom_item`/`bom_subsystem`/`bom_item_substitute`）、`OldValue`/`NewValue` JSON；`Push` / `PopUndo` / `PopRedo` / `Snapshot`；含每键互斥锁防并发 | +180 |
| `internal/service/production/bom_v2_service.go` | 在 `BatchUpdateBOMItems` / `BatchDeleteBOMItems` / `BatchCreateBOMItems` 成功路径上调用 `undoSvc.Push(op{...})`；op 记录 affected 行的旧/新值（按 2 位小数舍入后存） | +60 |
| `internal/service/production/bom_scope.go` | `UpdateBOM` / `DeleteBOM` 成功路径同样 Push op | +30 |
| `internal/api/handler/bom_scope_handler.go` | `GetUndoStack` / `UndoBOMEdit` / `RedoBOMEdit`；Undo 时 `s.audit.RecordAudit(Action:"undo", Reason:"用户撤销")` | +95 |
| `internal/api/router/router.go` | 注册 `GET /:bomId/undo-stack`、`POST /:bomId/undo`、`POST /:bomId/redo` | +3 |
| `cmd/server/main.go`（或服务初始化处） | `undoSvc := prodsvc.NewUndoStackService()`；注入到 `production` handler | +5 |

**Op 数据结构**（`undo_stack.go`）：
```go
type UndoOp struct {
    ID          string    `json:"id"`
    EntityType  string    `json:"entity_type"`  // bom / bom_item / bom_subsystem / bom_item_substitute
    EntityID    string    `json:"entity_id"`
    Action      string    `json:"action"`       // create / update / delete
    OldValue    string    `json:"old_value"`    // JSON
    NewValue    string    `json:"new_value"`    // JSON
    CreatedAt   time.Time `json:"created_at"`
    UserID      string    `json:"user_id"`
}
```

### Step 4: Feature A — BOM 模板库端到端

| 文件 | 变更 | LOC |
|---|---|---|
| `internal/service/production/bom_scope.go` | 新增 `SaveAsTemplate(ctx, in SaveAsTemplateInput) (*BOMConfigTemplate, error)`：读取 BOM + 物料 + 子系统 + 替代料，序列化为 `TemplateData` JSON，写入 `bom_config_templates` | +75 |
| `internal/api/handler/bom_scope_handler.go` | `SaveProjectBOMAsTemplate` / `SaveBatchBOMAsTemplate` / `SaveProductBOMAsTemplate`（按 scope 调 service） | +75 |
| `internal/api/router/router.go` | 注册 3 个 `POST /:scope/:parentId/:bomId/save-as-template` | +3 |
| `frontend-vue/src/api/bom-scope.ts` | 补 `applyConfigTemplate(bomId, tplId)` / `saveAsTemplate(scope, parentId, bomId, payload)` / `updateConfigTemplate` / `deleteConfigTemplate` | +30 |
| `frontend-vue/src/components/BomTemplatePicker.vue`（行 17） | 用 `bomScopeAPI.listConfigTemplates()` 替换硬编码 `templates` 数组，保留 `blank`/`auto` 选项 | +25 |
| `frontend-vue/src/views/bom/index.vue`（`handleCreateBOM` 附近） | 新增"从模板创建"按钮 → 打开 `BomTemplatePicker` → 选模板后打开 NModal 创建对话框（已应用模板） | +50 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue`（工具栏） | 新增"另存为模板"按钮：`postMessage({type:'bom-studio:request-items'})` → 收到回复后弹 NModal 填 name/code → 调 `bomScopeAPI.saveAsTemplate` | +85 |

### Step 5: 前端 Composable + Embed 组件增强

| 文件 | 变更 | LOC |
|---|---|---|
| `src/composables/useBomStudio.ts` | 新增 `undo()` / `redo()` / `lockVersion` ref / `lockState: 'synced'|'stale'|'unknown'` / `pollLockVersion(intervalMs=30000)` / `onConflictDetected(cb)` / `requestItems()`；消息类型加 `bom-studio:undo` / `bom-studio:redo` / `bom-studio:conflict` / `bom-studio:items` | +90 |
| `src/views/bom/components/BomStudioEmbed.vue` | 工具栏：撤销/重做 `n-button`（用 `arrow-undo`/`arrow-redo` icon，stack 空时禁用）+ 锁版本 `n-tag`（绿/黄）+ `Ctrl+Z`/`Ctrl+Y` 全局快捷键；新增 `ConflictResolutionModal`（`preset="dialog"`，三选一 `NRadioGroup`：强制覆盖 / 重新加载 / 放弃修改 + diff `NDataTable`） | +180 |
| `src/views/bom/components/ConflictResolutionModal.vue`（新） | 独立组件：props `{visible, conflict, onResolve}`；底部"应用选择"按钮 | +90 |

### Step 6: 后端测试（`go test`，目标新增 80% 行覆盖）

| 文件 | 用例 |
|---|---|
| `internal/service/production/bom_scope_undo_test.go`（新） | `TestUndoStack_PushPop` / `TestUndoStack_TTLExpiry`（用 `time.NewTimer` 缩短到 100ms）/ `TestUndoStack_Capacity50` / `TestUndoStack_RedoAfterUndo` / `TestUndoStack_ConcurrentSafe`（goroutine 并发 Push） |
| `internal/service/production/bom_scope_lock_test.go`（新） | `TestGetLock_Initial` / `TestCheckConflict_Stale` / `TestCheckConflict_Current` / `TestBatchUpdate_VersionIncrement` / `TestBatchUpdate_StaleVersionFails` |
| `internal/service/production/bom_scope_save_template_test.go`（新） | `TestSaveAsTemplate_RoundTrip`（建 BOM+items → 存模板 → 应用于新 BOM → 断言 item 数与字段 2 位小数一致） |
| `internal/api/handler/bom_scope_handler_test.go`（新） | 三个 handler（`UndoBOMEdit` / `GetBOMLock` / `CheckBOMConflict`）的 HTTP 集成测试（`httptest.NewRecorder`） |
| `internal/service/production/integration_test.go`（补 `newTestService`） | AutoMigrate 列表补 `&model.BOMAuditLog{}`、`&model.BOMConfigTemplate{}` |

### Step 7: 前端测试（Vitest，阈值 80/77/68/70）

| 文件 | 用例 |
|---|---|
| `src/composables/useBomStudio.test.ts`（新） | `selectBom sends correct postMessage` / `handleMessage routes 8 types`（含新增 undo/redo/conflict）/ `autoSave debounces 3s`（`vi.useFakeTimers`） |
| `src/composables/useBomStudio.undo.test.ts`（新） | `Ctrl+Z 触发 undo` / `Ctrl+Y 触发 redo` / `undoStack 长度变化时事件触发` |
| `src/views/bom/components/BomStudioEmbed.test.ts`（新） | 工具栏渲染含 save/undo/redo/lock-tag / 点击 undo 调 api / lock tag 颜色反映 state |
| `src/views/bom/components/BomStudioEmbed.conflict.test.ts`（新） | 409 响应打开 `ConflictResolutionModal` / "强制覆盖"重试带 `force=true` |
| `src/views/bom/components/ConflictResolutionModal.test.ts`（新） | 三 radio 选项切换 / 确认按钮 emit `resolve` |
| `src/components/BomTemplatePicker.test.ts`（新） | 从 API 加载模板列表 / 选中后 emit `select` |
| `src/views/bom/components/BOMConfigTemplates.test.ts`（新） | 填补既有空缺：创建/编辑/删除/应用各 1 用例 |

### Step 8: 文档更新（保留原件 + 新版）

| 文件 | 操作 | 版本 |
|---|---|---|
| `.trae/documents/bom-studio-deepening-optimization-plan-v2.md` | **保留**（标注为 base） | v2 |
| `.trae/documents/bom-studio-deepening-optimization-plan-v2.1.md` | 新建：新增 §7 模板库 E2E、§8 撤销/重做、§9 乐观锁；引用 v2 为基础 | v2.1 |
| `.trae/documents/three-level-bom-test-report.md` | **保留** | v1 |
| `.trae/documents/three-level-bom-test-report-v2.md` | 新建：新增 §8 P2 功能验证（3 子节）+ 更新 §6 已知问题（undo TTL=30min 等）+ 更新 §7 验收标准 | v2 |
| `.trae/documents/bom-undo-redo-design-v1.md` | 新建：内存环形缓冲设计、TTL、并发、与 audit 集成 | v1 |
| `.trae/documents/bom-optimistic-locking-design-v1.md` | 新建：lock_version 语义、conflict diff 格式、客户端重试策略 | v1 |
| `.trae/documents/bom-template-library-e2e-design-v1.md` | 新建：模板 CRUD + 另存为 + 从模板创建的全链路 | v1 |

所有新文档首部加 "本版本基于 v2 / v1 (2026-07-07) 更新，原件保留"。

## 关键文件清单

**后端新增 / 修改**：
- 新建：`database/migrations/027_bom_lock_version.sql`、`internal/service/production/undo_stack.go`
- 修改：`internal/model/extended.go`、`internal/service/production/bom_scope.go`、`internal/service/production/bom_v2_service.go`、`internal/api/handler/bom_scope_handler.go`、`internal/api/router/router.go`、`internal/testutil/db.go`、`cmd/server/main.go`
- 测试：4 个新 `_test.go` + 1 个 `integration_test.go` 扩展

**前端新增 / 修改**：
- 新建：`src/views/bom/components/ConflictResolutionModal.vue`
- 修改：`src/composables/useBomStudio.ts`、`src/views/bom/components/BomStudioEmbed.vue`、`src/views/bom/index.vue`、`src/api/bom-scope.ts`、`src/components/BomTemplatePicker.vue`
- 测试：7 个新 `.test.ts`

**文档**：3 个新设计文档 + 1 个 v2.1 优化方案 + 1 个 v2 测试报告

## 复用的现有工具

- 审计：`BOMAuditService.RecordAudit` / `RestoreFromAudit` / `DiffFields`（`internal/service/production/bom_audit_service.go`）
- 响应：`response.OK` / `response.Error`（`internal/api/response/response.go`）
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
| 迁移 027 与既有 026 时序冲突 | 中 | `ADD COLUMN` 默认值 0，幂等；AutoMigrate 自动处理新模型字段；文档标注人工回填 `UPDATE boms SET lock_version=0 WHERE lock_version IS NULL` |
| 撤销栈重启丢失 | 中 | TTL 30 min 上限；标注为 session-scoped；v3.2 可平滑升级 DB 版 |
| BOM Studio iframe XSS（模板名含 `<script>`） | 低 | Naive UI 默认转义；E2E 用例 #8 验证；middleware 已加 `SecurityHeaders` |
| 批量更新单条过期导致整批失败 | 高 | 单条 `expected_lock_version` per item；部分成功仍返回 success/fail 计数；前端展示部分失败明细 |
| 测试阈值回归 | 中 | 7 个新测试文件，针对新增代码 85%+ 行覆盖 |
| 内存撤销栈内存膨胀 | 低 | 50 项上限 + 30 min TTL + 每 key 锁；单 BOM 长会话最多 50×4KB=200KB |

## 下一步

退出 Plan 模式后开始按 Step 1 → Step 8 顺序实施；每完成一个 Step 在 TaskList 中标记进度；最后跑验证清单。
