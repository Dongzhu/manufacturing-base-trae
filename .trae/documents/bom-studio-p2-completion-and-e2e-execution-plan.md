# BOM Studio P2 完成 + 端到端验证 综合执行计划

## Context（上下文与现状分析）

上一轮（[bom-studio-p2-features-implementation-plan.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-p2-features-implementation-plan.md) 和 [bom-studio-p2-completion-and-e2e-plan.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-p2-completion-and-e2e-plan.md)）已规划并部分落地 P2 三大功能。当前状态探测结果：

| 维度 | 现状 |
|---|---|
| 后端编译 | ✅ `go build ./...` 通过（无 error） |
| 后端 routes | ✅ 9 个 P2 路由已注册（[router.go:469-480](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go#L469-L480)） |
| 后端 handlers | ✅ `GetBOMLock` / `CheckBOMConflict` / `GetUndoStack` / `UndoBOMEdit` / `RedoBOMEdit` / `Save*AsTemplate` 已写 |
| 后端 service | ✅ `UndoStackService` / `GetLock` / `CheckConflict` / `SaveAsTemplate` 已实现 |
| 前端 API 封装 | ✅ [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts) 含 6 个新方法 |
| 前端 Composable | ✅ [useBomStudio.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts) 含 undo/redo/lock/conflict + Ctrl+Z/Y |
| 前端组件 | ✅ [BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue) 工具栏含 undo/redo/lock/另存模板；[ConflictResolutionModal.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.vue) 已建 |
| 前端模板选择器 | ✅ [BomTemplatePicker.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/BomTemplatePicker.vue) 异步加载模板 |
| 后端单元测试 | ⚠️ 4 个文件已建（undo/lock/save_template/handler），但 DB-based 测试因 CGO/gcc 不可用而**全部 FAIL**；`TestUndoStack_TTLExpiry` 有逻辑 bug |
| 前端测试 | ⚠️ 仅 [BomTemplatePicker.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/BomTemplatePicker.test.ts) 存在；缺 useBomStudio/BomStudioEmbed/ConflictResolutionModal/BOMConfigTemplates 的测试 |
| 文档 | ⚠️ 仅 v2 优化方案 + v1 测试报告存在；缺 v2.1 优化方案 / v2 测试报告 / 3 个新设计文档（撤销重做 / 乐观锁 / 模板库） |
| E2E 验证 | ❌ 未完成（15055/15057 端口均无服务运行） |

**关键阻塞**：后端测试在 `CGO_ENABLED=0`（Windows 默认）下走 `go-sqlite3` 失败，开 `CGO_ENABLED=1` 又缺 gcc 编译器。

## 关键决策

| 决策点 | 选项 | 选择 | 理由 |
|---|---|---|---|
| 后端测试 sqlite 驱动 | A) 装 gcc  / B) 换 `glebarez/sqlite`（pure Go） | **B** | 安装 gcc 需 admin 权限且与 CGO 互锁；`glebarez/sqlite` 是 `modernc.org/sqlite` 的 gorm 封装，零 CGO；只影响 testutil，不动生产代码 |
| TTL 测试 bug | A) 把 TTL 缩到 100ms / B) 测试里把时钟推过 30min | **B** | 改 TTL 常量影响所有线上行为；测试用 `now.Add(31*time.Minute)` 即可 |
| 端到端端口 | 15055（后端）/ 15057（前端） | 保持 | 与 plan 一致 |
| 文档版本 | 全部保留旧版 + 新版 | 保持 | 项目硬约束：原件保留 + 100% 更新 + 版本化 |

## 实施步骤

### Phase 1: 解锁后端测试（30 min）

**1.1 引入 pure-Go sqlite 驱动到测试层**
- 文件：`d:\dev\manufacturing-base-trae\backend-go\go.mod`
- 改动：`go get github.com/glebarez/sqlite@latest`
- 验证：`go mod tidy` 成功

**1.2 改造 testutil 使用 pure-Go 驱动**
- 文件：`d:\dev\manufacturing-base-trae\backend-go\internal\testutil\db.go`
- 改动：
  - import `github.com/glebarez/sqlite` 替换 `gorm.io/driver/sqlite`
  - `sqlite.Open(dsn)` 改为 `sqlite.Open(dsn)`（API 兼容）
  - 评估 `cache=shared` 行为是否仍兼容，必要时去掉 cache=shared
- 验证：`go build ./...` 仍通过

**1.3 验证 DB-based 测试可运行**
- 命令：`go test ./internal/service/production/ -run "TestGetLock_Initial|TestCheckConflict|TestBatchUpdate|TestSaveAsTemplate_RoundTrip" -count=1 -v`
- 预期：全部 PASS（除 TestUndoStack_TTLExpiry）

**1.4 修复 TestUndoStack_TTLExpiry 测试 bug**
- 文件：[bom_scope_undo_test.go:60-73](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope_undo_test.go#L60-L73)
- 原因：测试推进 5s，但 `undoStackTTL=30*time.Minute`，5s 远小于 TTL
- 改动：把 `now = now.Add(5 * time.Second)` 改为 `now = now.Add(31 * time.Minute)`；在注释中说明 TTL 边界
- 验证：测试通过

**1.5 全量后端测试**
- 命令：`go test ./internal/service/production/... ./internal/api/handler/... -count=1 -timeout 180s`
- 预期：除纯集成测试外的全部 PASS
- 如果 `bom_scope_handler_test.go` 还不存在，按 plan Step 8 创建

### Phase 2: 补齐后端测试（40 min）

**2.1 创建/补齐 `bom_scope_handler_test.go`**
- 文件：`d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\bom_scope_handler_test.go`（如不存在则新建）
- 覆盖：用 `httptest.NewRecorder` 测 `UndoBOMEdit` / `GetBOMLock` / `CheckBOMConflict` / `GetUndoStack` / `RedoBOMEdit` 的 HTTP 状态码、401（缺 userID）、200（成功）、400/404（异常路径）

**2.2 行覆盖率检查**
- 命令：`go test ./internal/service/production/... -coverprofile=cov.out && go tool cover -func=cov.out | tail -30`
- 目标：新增 P2 文件 ≥ 80%

### Phase 3: 补齐前端测试（60 min）

按 plan Step 9 创建/补齐：

| 文件 | 用例 | 状态 |
|---|---|---|
| [useBomStudio.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.test.ts)（新） | `selectBom sends correct postMessage` / `handleMessage routes 8 types`（含 undo/redo/conflict/lock/items）/ `autoSave debounces 3s`（`vi.useFakeTimers`）/ `Ctrl+Z 触发 undo` / `Ctrl+Y 触发 redo` | 需新建 |
| [BomStudioEmbed.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.test.ts)（新） | 工具栏渲染含 save/undo/redo/lock-tag / 点击 undo 调 sendToFrame / lock tag 颜色反映 state | 需新建 |
| [BomStudioEmbed.conflict.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.conflict.test.ts)（新） | 409 conflict 消息打开 `ConflictResolutionModal` / "强制覆盖"重试带 `force=true` | 需新建 |
| [ConflictResolutionModal.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.test.ts)（新） | 三 radio 选项切换 / 确认按钮 emit `resolve` | 需新建 |
| [BOMConfigTemplates.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.test.ts)（新） | 创建/编辑/删除/应用各 1 用例 | 需新建 |
| [BomTemplatePicker.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/BomTemplatePicker.test.ts) | 已存在（9 个用例） | ✅ 已完成 |

**3.1 跑 typecheck + 单测**
- 命令：
  ```
  cd frontend-vue
  npm run typecheck
  npm run test:unit -- --run --coverage
  ```
- 预期：0 type error；覆盖率 80/77/68/70 达标
- 修复发现的 warning/error 直至全绿

### Phase 4: 文档更新（90 min）

按项目硬约束 "100% 更新文档" + "原件保留 + 版本化"。

| 文件 | 操作 | 内容要点 |
|---|---|---|
| [.trae/documents/bom-studio-deepening-optimization-plan-v2.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-deepening-optimization-plan-v2.md) | **保留**（v2 baseline） | 不动 |
| `.trae/documents/bom-studio-deepening-optimization-plan-v2.1.md` | **新建** v2.1 | §7 模板库 E2E、§8 撤销/重做、§9 乐观锁 + 引用 v2 为基础 + 首部加 "本版本基于 v2 (2026-07-07) 更新，原件保留" |
| [.trae/documents/three-level-bom-test-report.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/three-level-bom-test-report.md) | **保留**（v1 baseline） | 不动 |
| `.trae/documents/three-level-bom-test-report-v2.md` | **新建** v2 | §8 P2 功能验证（3 子节：撤销/重做、模板库、冲突解决）+ 更新 §6 已知问题（undo TTL=30min、CGO 已通过换驱动绕过）+ 更新 §7 验收标准 |
| `.trae/documents/bom-undo-redo-design-v1.md` | **新建** v1 | 内存环形缓冲设计（`undo_stack.go` 架构图、TTL 30min、并发安全、容量 50）、与 audit 集成策略、PostMessage 协议、未覆盖场景（多端协同、跨会话） |
| `.trae/documents/bom-optimistic-locking-design-v1.md` | **新建** v1 | `lock_version` 语义（`boms` + `bom_items` 两表都加）、conflict diff 格式、客户端重试策略（force/reload/discard 三选一）、409 响应 schema、与撤销栈协同 |
| `.trae/documents/bom-template-library-e2e-design-v1.md` | **新建** v1 | 模板 CRUD + 另存为 + 从模板创建的全链路、`TemplateData` JSON schema、scope 分发路由（project/batch/product）、2 位小数硬约束执行点 |

**4.1 创建截图目录 + 留 4 张证据图占位**（如可截图）
- 路径：`.trae/documents/screenshots/p2-{undo-redo,conflict-modal,save-template,lock-tag}.png`
- 如果浏览器自动化无法跑（15055/15057 未起），用占位 + 文字说明

### Phase 5: 启动服务 + 端到端验证（60 min）

**5.1 启动后端**
- 命令：
  ```
  cd backend-go
  go run ./cmd/server -port 15055
  ```
- 后台运行（`run_in_background=true`）
- 验证：`Test-NetConnection localhost 15055` 返回 True

**5.2 启动前端**
- 命令：
  ```
  cd frontend-vue
  npm run dev -- --port 15057
  ```
- 后台运行
- 验证：`Test-NetConnection localhost 15057` 返回 True

**5.3 端到端 curl 验证**

按 plan 验证清单 7-11：

| # | 场景 | 步骤 | 预期 |
|---|---|---|---|
| 7 | 登录 | `POST /api/v1/auth/login` | 200 + token |
| 8 | 模板库 | 选 BOM → `POST /bom-scope/product/<pid>/<bid>/save-as-template -d '{"name":"T1","code":"T1"}'` | 200；`GET /bom-scope/config-templates` 含 T1 |
| 9 | 乐观锁 | A 读 v=0 / B 读 v=0 / B 调 batch update 成功 → A 再调 | **409** + diff（`current_version=1, your_version=0`） |
| 10 | 撤销/重做 | 连续 2 次 batch update → `POST /undo` 二次 | 物料项恢复，audit 出现 `Action=undo`；`POST /redo` 重新应用 |
| 11 | 浏览器 | `localhost:15057/bom` → 任选 BOM → Studio tab | 工具栏显示"另存为模板/撤销/重做/v0"；触发 409 → ConflictResolutionModal 弹出 |

**5.4 失败处理**
- 如果 5.3 步骤失败：记录到 `.trae/documents/bom-p2-e2e-verification.md`（新建），作为已知问题清单
- 至少保证 5.3 中 #8、#9、#10 三个核心 API 在 curl 层面通过

### Phase 6: 收尾与汇报（15 min）

- 跑全量回归：`go test ./...` + `npm run test:unit`
- 更新本计划文档为 "实施完成" 状态（追加 §完成记录）
- 在 `bom-studio-p2-completion-and-e2e-plan.md` 末尾追加"v2.1 实施完成"段
- 整理 TaskList，全部标记完成

## 关键文件清单

**修改**：
- [d:\dev\manufacturing-base-trae\backend-go\go.mod](file:///d:/dev/manufacturing-base-trae/backend-go/go.mod) — 新增 `glebarez/sqlite`
- [d:\dev\manufacturing-base-trae\backend-go\internal\testutil\db.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/testutil/db.go) — 换驱动
- [d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_scope_undo_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope_undo_test.go) — 修 TTL 测试

**新建**：
- [d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\bom_scope_handler_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler_test.go)
- [d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBomStudio.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.test.ts)
- [d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\components\BomStudioEmbed.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.test.ts)
- [d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\components\BomStudioEmbed.conflict.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.conflict.test.ts)
- [d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\components\ConflictResolutionModal.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.test.ts)
- [d:\dev\manufacturing-base-trae\frontend-vue\src\views\bom\components\BOMConfigTemplates.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.test.ts)
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-studio-deepening-optimization-plan-v2.1.md`
- `d:\dev\manufacturing-base-trae\.trae\documents\three-level-bom-test-report-v2.md`
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-undo-redo-design-v1.md`
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-optimistic-locking-design-v1.md`
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-template-library-e2e-design-v1.md`
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-p2-e2e-verification.md`（E2E 验证报告）

## 复用的现有工具

- 后端：`response.OK/Error/ErrorWithData`（[response.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/response/response.go)）、`BOMAuditService`（[bom_audit_service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_audit_service.go)）、`BOMConfigTemplate`（[bom_v2.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/bom_v2.go)）
- 前端：`useBomStudio` composable、`mountWithPlugins` from `@/test-utils`、Naive UI 组件库
- 工具：`TaskCreate` / `TaskList` 跟踪进度；`run_in_background` 起服务；`run_mcp` browser tools 验证 UI

## 验证策略（按顺序执行）

1. `cd backend-go && go build ./...` → 必须 0 error
2. `cd backend-go && go test ./internal/service/production/... ./internal/api/handler/... -count=1 -timeout 180s` → 全部 PASS
3. `cd backend-go && go test ./... -coverprofile=cov.out` → 新增 P2 文件 ≥ 80%
4. `cd frontend-vue && npm run typecheck` → 0 error
5. `cd frontend-vue && npm run test:unit -- --run` → 全部 PASS
6. 启动后端 + 前端（后台）→ 端口可达
7. curl 5 个核心 API → 期望码匹配
8. 浏览器打开 `localhost:15057/bom` → 工具栏 4 个新按钮可见（如可用）

## 风险与缓解

| 风险 | 等级 | 缓解 |
|---|---|---|
| `glebarez/sqlite` 与 gorm 版本不兼容 | 中 | 先跑 dry-run 验证 AutoMigrate 行为；备份 testutil；如不兼容则回退到手工 SQL setup |
| DB-based 测试仍 FAIL | 中 | 检查 `cache=shared` + 并发竞态；如必要改为 `file::memory:` 单连接 |
| 前端测试因 Naive UI Teleport 渲染慢导致 timeout | 低 | 已有 BomTemplatePicker.test.ts 用 `nextTick()` 等两轮；新测试复用同样模式 |
| 后端启动缺 .env / 缺 MySQL | 中 | 用 SQLite 模式启动（已支持，见 `cmd/server` main），或 fallback 到 `cmd/server -db=sqlite` |
| 前端 15057 端口被占 | 低 | 用 `lsof` / `netstat` 查空闲端口切换 |
| 浏览器 E2E 因 dev 模式 iframe 加载慢失败 | 中 | 等待时间调高到 10s；如失败，curl 层面证据已足够 |

## 完成定义（DoD）

- [ ] 后端 `go build ./...` 通过
- [ ] 后端所有 P2 单元/集成测试 PASS（除标记为 skip 的）
- [ ] 前端 `npm run typecheck` 通过
- [ ] 前端所有 P2 单测 PASS
- [ ] 5 份文档新建完毕且首部含 "本版本基于 ... 原件保留"
- [ ] v1 优化方案 + v1 测试报告保留
- [ ] 后端 + 前端服务可在 15055/15057 启动
- [ ] 至少 3 个核心 P2 接口（save-as-template、conflict-check、undo）curl 验证通过
- [ ] E2E 验证报告新建

## 下一步

退出 Plan 模式后按 Phase 1 → Phase 6 顺序实施；每完成一个 Phase 在 TaskList 中标记进度；最后跑验证清单 8 项。
