# BOM 数据联动 + 8 层安全防护链 + 独立测试库 实施计划

## Context（背景）

当前 BOM Studio 在两个并行安全机制间存在断层：

- **bom-scope API**（生产路径）：所有写操作走 `RequireOperationPassword` 中间件（仅校验二层密码一次）
- **bom-guard API**（v4.4 设计目标）：8 层防护链（沙箱 → 校验 → 备份 → 权限 → 多级审批 → staging → commit → 回滚）

**核心问题**：
1. 前端 `bom-safety.ts` 调用的 `/bom-guard/operations/...` 路径与后端 `bom_guard_handler.go` 实际注册的 API 在参数/路径上**不匹配**
2. `useBomStudio.ts:saveBOMWithSafety` 已实现完整 8 层流程，但 **从未被任何 UI 按钮调用**——保存按钮还是直接走 iframe `requestSave()` postMessage
3. `staging_service.go` 引用了一个**不存在的 `bom_staging` 库** schema，没有实际隔离
4. `ApprovalChainDialog`/`SandboxPreviewDialog` 已创建但未挂入保存流程
5. `bom-studio-v4.html` 中硬编码 `BOM_DATA` 是否已完全删除需验证
6. 关系图/拆解图后端 `BuildProjectGraph`/`BuildBOMGraph`/`BuildExplodedParts` 已实现并暴露 API，但 `BuildProjectGraph` 没有把子系统挂上 (palette 缺) 且没有画 project 容器节点

**用户决定**：
- 实施范围：**完整安全链路**（打通 8 层防护 + 关系图/拆解图 + 移除 demo 数据）
- 测试库方案：**MySQL 独立 schema**（`bom_staging` schema，与主库 `manufacturing_base` 共享 MySQL 实例）

## 现状（基于探索）

| 模块 | 状态 | 文件位置 |
|---|---|---|
| 后端可视化 API（关系图/拆解图/seed） | ✅ 已实现 | `backend-go/internal/api/handler/bom_visual_handler.go`、`bom_seed_handler.go` |
| 后端 bom-guard 8 层防护链 | ✅ 已注册 | `backend-go/internal/api/handler/bom_guard_handler.go`、`router.go:633-668` |
| 后端 staging_service | ⚠️ 实现但**无独立 schema** | `backend-go/internal/service/bomguard/staging_service.go` |
| 后端安全管线表 | ✅ migration 033 | `database/migrations/033_bom_safety_pipeline.sql` |
| 前端 bom-visual API 客户端 | ✅ | `frontend-vue/src/api/bom-visual.ts` |
| 前端 bom-safety API 客户端 | ✅ | `frontend-vue/src/api/bom-safety.ts`（**与后端签名不匹配**） |
| 前端 BomRelationshipGraph（独立画布） | ✅ | `frontend-vue/src/views/bom/components/BomRelationshipGraph.vue` |
| 前端 BomExplodedView3D（独立画布） | ✅ | `frontend-vue/src/views/bom/components/BomExplodedView3D.vue` |
| 前端 EmptyStateWithSeed | ✅ | `frontend-vue/src/views/bom/components/EmptyStateWithSeed.vue` |
| 前端 useBomStudio.saveBOMWithSafety | ✅ 已实现 | `frontend-vue/src/composables/useBomStudio.ts:173-254` |
| 前端 ApprovalChainDialog | ✅ | `frontend-vue/src/views/bom/components/ApprovalChainDialog.vue` |
| 前端 SandboxPreviewDialog | ✅ | `frontend-vue/src/views/bom/components/SandboxPreviewDialog.vue` |
| 前端 store `bomSafety` / `bomDraft` | ✅ | `frontend-vue/src/stores/bomSafety.ts`、`bomDraft.ts` |
| 旧组件 BomGuardToolbar/SessionDialog/StagingReportDialog | ⚠️ 旧版未挂入 | `frontend-vue/src/views/bom/components/BomGuard*` |
| BomStudioView 集成 | ⚠️ 仍用 iframe + postMessage | `frontend-vue/src/views/production/BomStudioView.vue` |
| 硬编码 BOM_DATA | ⚠️ 需确认 | `bom-studio-v4/bom-studio-v4.html` |

## 目标

打通项目→批次→产品三级 BOM 数据的实时联动；关系图/拆解图在 Vue 端独立画布中用真实 DB 数据渲染；所有 BOM 写操作走 8 层防护链（沙箱→校验→备份→权限→多级审批→staging→commit→回滚）；移除所有 demo/mock/硬编码数据；建立独立 `bom_staging` schema 作为测试库。

## 实施阶段

### 阶段 A：后端 API 对齐（前后端签名统一）

**目标**：让 `frontend-vue/src/api/bom-safety.ts` 的所有方法与 `bom_guard_handler.go` 真实注册的端点**完全匹配**。

**修改文件**：
- `frontend-vue/src/api/bom-safety.ts`

**具体改动**：
1. `openSession` payload 对齐后端 `bomguard.OpenInput`：`bom_id` 必填,新增 `bom_scope` 必填（`'project'|'batch'|'product'`），`operations`/`base_version` 不在 OpenSession 而在 ApplyEdit 阶段提交
2. `applyEdit` 不再带 X-Operation-Password 头（后端不读此头，密码校验在 `commit` 和 `approvalStep` 阶段）
3. `approvalRequest` payload 调整：`{action, request_reason, level_passwords}`，移除 `sessionId` 直接用 URL param
4. `approvalStep` payload 调整：`{level, password, comment, approve}`，移除 `action` 字段
5. `commit` payload 调整：`{request_id}`，移除 X-Operation-Password
6. `pushStaging` 改为接受 `{actor_id?, ip?}` 空 body
7. `rollback` payload 调整：`{reason}`（已对齐）
8. 新增 `permissionCheck(sessionId, action)` 方法
9. `OpenSessionInput` 删除 `draft` 字段；`SessionInfo.status` 联合值对齐后端 `BOMGuardSessionStatus`：`'open'|'validating'|'validated'|'backing_up'|'backed_up'|'applying'|'staged'|'awaiting_approval'|'committing'|'committed'|'rolled_back'|'closed'`

**验证**：
- `npm run typecheck` 无错
- 后端 `go build ./...` 通过
- 手动跑 `curl -X POST /bom-guard/operations/session/open` 用新 payload 200 OK

### 阶段 B：建立独立测试库 schema（bom_staging）

**目标**：在 MySQL 中创建 `bom_staging` schema，与主库 `manufacturing_base` 共享实例，所有 staging/沙箱写操作写入此 schema，commit 后再迁回主库。

**新增文件**：
- `backend-go/database/migrations/034_create_bom_staging_schema.sql`
- `backend-go/internal/config/staging.go`（双 DB 连接配置）
- `backend-go/internal/service/bomguard/staging_service_v2.go`（使用独立 schema 替代 fake sandbox）

**修改文件**：
- `backend-go/cmd/api/main.go`（初始化 staging DB 连接并注入）
- `backend-go/internal/service/bomguard/staging_service.go`（重写为使用真实独立 DB）

**具体改动**：
1. **migration 034**：
   - `CREATE DATABASE IF NOT EXISTS bom_staging DEFAULT CHARACTER SET utf8mb4`
   - 在 `bom_staging` 库中复制所有 BOM 相关表（`boms`、`bom_items`、`bom_subsystems`、`bom_inheritances`、`bom_assemblies`、`bom_overrides` 等）结构
   - 复制 `bom_guard_*` 表结构（sessions、edits、snapshots、approvals、audit_logs）
   - 不复制业务表（projects、batches、products）——这些主库权威
2. **staging.go config**：
   - `StagingDSN` 字段，env 变量 `BOM_STAGING_DSN`
   - 默认与主库同实例：`mysql://user:pass@host:3306/bom_staging?...`
3. **staging_service_v2.go**：
   - `ApplyToSandbox`：在 staging DB 中开事务 → 重放 session.edits（按 entity_type 分发到对应 staging 表）→ 提交
   - `GetStagingReport`：在 staging DB 中查 `bom_guard_staging_reports` 或动态校验（与主库对比，统计 affected_rows）
   - **真正隔离**：staging 写不影响主库
4. **main.go**：
   - `stagingDB, _ := gorm.Open(mysql.Open(cfg.StagingDSN))`
   - 注入到 `BOMGuardHandler.staging`
5. **router.go**：
   - 确认 `bom-guard` group 的 `bg.POST("/operations/session/:id/staging", ...)` 已注册（已注册）

**验证**：
- `mysql -e "SHOW DATABASES"` 看到 `bom_staging`
- `mysql bom_staging -e "SHOW TABLES"` 看到全部 BOM 相关表
- 单元测试：模拟 session 写一组 edits → staging 库能查到数据 → 主库未变
- E2E：调用 `PushStaging` → `bom_staging.boms` 有数据 → `manufacturing_base.boms` 未变

### 阶段 C：把 8 层防护链接入 BomStudioView 实际保存流程

**目标**：用户点击保存按钮 → 弹出 OperationPasswordDialog → 走 `saveBOMWithSafety` 完整流程 → SandboxPreviewDialog → ApprovalChainDialog → commit。

**修改文件**：
- `frontend-vue/src/views/production/BomStudioView.vue`（主战场）
- `frontend-vue/src/composables/useBomStudio.ts`（saveBOMWithSafety 调整：去掉 opPwd 头，但 commit 时仍需）
- `frontend-vue/src/components/OperationPasswordDialog.vue`（已存在，需验证）

**具体改动（按用户操作流）**：
1. **BOM 编辑完成后点保存**：
   - `onShellSave` 不再 `requestSave()` 调 iframe，改为：
     - 收集 iframe 上报的 `dirty operations`（通过 `bom-studio:dirty-ops` postMessage 让 iframe 推当前未保存的 ops）
     - 调 `useBomStudio().saveBOMWithSafety(bomId, ops, password)` 二层密码对话框收集密码
2. **保存流程完整步骤**：
   ```
   [用户点保存]
     → OperationPasswordDialog 收集二层密码
     → saveBOMWithSafety(bomId, ops, password)
         ├── 1. bomSafetyAPI.openSession({bom_id, bom_scope}) 拿 session_id
         ├── 2. 对每个 op: bomSafetyAPI.applyEdit(session_id, op) ← 写入测试库
         ├── 3. bomSafetyAPI.validateSession(session_id) 校验
         ├── 4. bomSafetyAPI.createBackup(session_id) 操作前快照
         ├── 5. bomSafetyAPI.pushStaging(session_id) 推 staging
         ├── 6. 弹出 SandboxPreviewDialog 显示校验报告
         │     ├── 用户点"确认提交审核" → 继续
         │     └── 用户点"放弃" → rollback
         ├── 7. bomSafetyAPI.approvalRequest(session_id, {action, level_passwords})
         ├── 8. 弹出 ApprovalChainDialog 多级审批
         │     ├── 每级弹密码输入 + approve/reject
         │     └── 全部 approved → 继续
         └── 9. bomSafetyAPI.commit(session_id, {request_id}) 写入主库
   ```
3. **新增 iframe ↔ 父通信**：`bom-studio-v4.html` 在用户编辑时实时通过 `parent.postMessage({type:'bom-studio:dirty-ops', ops:[...]}, '*')` 推送脏数据
4. **BomStudioView.vue 新增状态**：
   ```ts
   const dirtyOps = ref<Array<{kind:string,payload:any}>>([])
   const sandboxPreviewShow = ref(false)
   const sandboxPreviewSessionId = ref<string|null>(null)
   const approvalChainShow = ref(false)
   const approvalChainRequestId = ref<string|null>(null)
   const approvalChainSessionId = ref<string|null>(null)
   ```
5. **onShellSave 新实现**：
   ```ts
   async function onShellSave() {
     if (dirtyOps.value.length === 0) {
       message.info('无未保存的修改')
       return
     }
     const pwd = await requireOperationPassword('保存 BOM 修改')
     if (!pwd) return
     const result = await saveBOMWithSafety(
       bomStore.currentBomId!,
       dirtyOps.value,
       pwd,
       {
         onSandboxReady: async (sid) => {
           sandboxPreviewSessionId.value = sid
           sandboxPreviewShow.value = true
         },
         onApprovalReady: async (reqId, sid) => {
           approvalChainRequestId.value = reqId
           approvalChainSessionId.value = sid
           approvalChainShow.value = true
         },
       }
     )
     if (result.success) {
       message.success('保存成功')
       dirtyOps.value = []
       bomStore.setDirty(false)
       // 刷新项目树
       if (bomStore.currentProjectId) {
         await bomStore.switchProject(bomStore.currentProjectId)
       }
     } else {
       message.error('保存失败：' + result.reason)
     }
   }
   ```
6. **挂入模板**：
   ```vue
   <template>
     ...
     <SandboxPreviewDialog
       v-model:show="sandboxPreviewShow"
       :session-id="sandboxPreviewSessionId"
       @confirm="() => { /* continue to approval */ }"
       @cancel="async () => { await rollbackSandbox() }"
     />
     <ApprovalChainDialog
       v-model:show="approvalChainShow"
       :request-id="approvalChainRequestId"
       :session-id="approvalChainSessionId"
       @completed="() => { /* commit */ }"
     />
   </template>
   ```
7. **iframe 改造**（`bom-studio-v4.html`）：
   - 删除残留的硬编码 `BOM_DATA` 引用（grep 确认 `BOM_DATA` 不存在）
   - 监听 `bom-studio:request-dirty-ops` → 回发 `bom-studio:dirty-ops`
   - 编辑时（添加/删除/修改节点）实时 postMessage 上报 ops

**验证**：
- 选项目 → 选 BOM → 编辑 → 保存
- 二层密码错误 → 拒绝
- 二层密码正确 → 弹 SandboxPreview → 显示受影响表 + 校验结果
- 点"确认提交审核" → 弹 ApprovalChainDialog
- 完成 2 级审批（部门 + 审计）→ 自动 commit
- 树刷新 → item_count 更新
- 失败时 → rollback 按钮可恢复

### 阶段 D：关系图/拆解图数据补全 + 移除 demo 数据

**目标**：关系图加上子系统层级、项目容器节点；拆解图丰富部件元数据；彻底移除 bom-studio-v4.html 的硬编码数据。

**修改文件**：
- `backend-go/internal/service/bom_visual/canvas_graph.go`
- `backend-go/internal/service/bom_visual/exploded_parts.go`
- `bom-studio-v4/bom-studio-v4.html`（确认无硬编码）

**具体改动**：
1. **BuildProjectGraph 补全**：
   - 加 project 容器节点（level="project_container"，灰色背景，显示项目编号+名称+总 BOM 数）
   - 加 subsystem 子图：每个产品级 BOM 的子系统作为子节点（橙色），下挂关键物料项
   - 加 BOM 关系边：`reference`（override）、`assembly`（assemble）、`inherit`（inheritance）
2. **BuildBOMGraph 补全**：
   - 子系统节点下挂关键件标识（红色边框）
   - 加"反查"边：物料被其他 BOM 引用的关系
3. **BuildExplodedParts 补全**：
   - 部件 metadata 增加 `bom_no`、所属子系统名称、采购/自制标记
   - 部件 `geometry.color` 依据 item_type 配色（part=蓝/component=绿/semi=橙/package=紫）
4. **bom-studio-v4.html 验证**：
   - grep -n "BOM_DATA" 应为 0 结果
   - grep -n "createCameraModel\|createParkModel" 应为 0 结果
   - 确认 `load3DFromAPI` 用 postMessage 而非本地函数

**验证**：
- 后端 `go build ./...` 通过
- 调用 `/bom-scope/projects/:projectId/relationship-graph` 返回 nodes 含 project_container + 子系统层
- 前端 BomRelationshipGraph 渲染多层级（项目+批次+产品+子系统+物料）
- BomExplodedView3D 部件颜色按 item_type 区分

### 阶段 E：端到端验证 + 文档更新

**目标**：E2E 走通完整流程，更新所有相关文档。

**修改文件**：
- `.trae/documents/bom-studio-component-migration-plan.md`（追加阶段 A-E 完成情况）
- 新建 `.trae/documents/bom-data-safety-pipeline-design.md`（8 层防护链 + staging schema 完整设计文档）

**具体改动**：
1. **E2E 验证清单**：
   - [ ] 空库 → EmptyStateWithSeed → 一键导入示例数据 → 3 项目 / 6 批次 / 18 产品 / 144 物料
   - [ ] 选项目 → BOM 树加载 → 选项目级 BOM → 画布显示物料
   - [ ] 切作用域 project/batch/product → 画布正确更新
   - [ ] 关系图视图 → 显示三级层次 + 子系统
   - [ ] 拆解图视图 → Three.js 渲染部件 + 拆解幅度控制
   - [ ] 编辑 → 保存 → 二层密码 → SandboxPreview → 审批 2 级 → commit
   - [ ] 失败时 → 弹错误 → rollback 按钮
   - [ ] 编辑 → 数据库无变化 → staging 库已变更 → commit 后主库变更
   - [ ] 旧硬编码数据不存在（grep 0 命中）
   - [ ] iframe BOM_DATA 不存在（grep 0 命中）
2. **更新 project_memory.md**：
   - 新增"8 层防护链"约定
   - 新增"独立 staging schema"约定
   - 更新"BOM 写操作安全流程"条目

## 文件清单（按修改/新增分类）

### 新增 (3)
1. `backend-go/database/migrations/034_create_bom_staging_schema.sql`
2. `backend-go/internal/config/staging.go`
3. `backend-go/internal/service/bomguard/staging_service_v2.go`

### 修改 (10)
1. `frontend-vue/src/api/bom-safety.ts`（API 签名对齐）
2. `frontend-vue/src/composables/useBomStudio.ts`（saveBOMWithSafety 调整）
3. `frontend-vue/src/views/production/BomStudioView.vue`（接入 8 层流程）
4. `backend-go/cmd/api/main.go`（staging DB 注入）
5. `backend-go/internal/service/bomguard/staging_service.go`（重写）
6. `backend-go/internal/service/bom_visual/canvas_graph.go`（补全）
7. `backend-go/internal/service/bom_visual/exploded_parts.go`（补全）
8. `bom-studio-v4/bom-studio-v4.html`（验证无硬编码，加 dirty-ops 上报）
9. `.trae/documents/bom-studio-component-migration-plan.md`（追加阶段 A-E）
10. `c:\Users\Pheobus\.trae-cn\memory\projects\-d-dev-manufacturing-base-trae\project_memory.md`（追加约定）

## 关键假设与决策

1. **staging schema 名称定为 `bom_staging`**：与 `manufacturing_base` 同实例同用户，简化运维
2. **staging schema 同步表结构**：通过 SQL 复制主库 BOM 相关表结构，不复制业务表
3. **多级审批固定为 2 级**（部门 + 审计）：保持简单，后续可扩展
4. **二层密码复用 `RequireOperationPassword` 中间件**：与 `bom-scope` 路径共用同一密码方案
5. **保留 bom-scope 路径的敏感操作中间件**：bom-guard 是新增的 8 层链，老路径不删除
6. **iframe 渐进式移除**：阶段 C 后 iframe 只承载编辑器（结构树 + 物料库），关系图/拆解图/保存流全在 Vue 端
7. **dirty ops 通过 postMessage 从 iframe 收集**：保留 iframe 作为编辑画布，数据回流到 Vue 端走 8 层链

## 风险与缓解

| 风险 | 缓解 |
|---|---|
| `bom-safety.ts` API 路径与后端不匹配 | 阶段 A 严格对齐，typecheck + 单元测试覆盖 |
| staging 库 schema 不同步主库 | migration 034 显式建表 + E2E 验证 |
| iframe 仍残留硬编码数据 | grep 验证 + L2457 等位置具体检查 |
| 8 层链太长导致保存慢 | staging 库本地实例，秒级响应 |
| 审批被恶意绕过 | 所有 commit 必须有 `request_id` + 全部 approved |
| rollback 后 iframe 状态错乱 | rollback 后调 `bomStore.refreshProjectTree()` 重建 |
| 旧 BomGuard* 组件残留 | 阶段 C 末清理：删除 BomGuardToolbar/SessionDialog/StagingReportDialog 等旧版 |

## 端到端验证清单（实施后必跑）

- [ ] 1. 空库状态 → 看到 EmptyStateWithSeed
- [ ] 2. 一键导入示例数据 → 后端 log 看到 3 项目 / 6 批次 / 18 BOM
- [ ] 3. 选项目 → BOM 树加载完整
- [ ] 4. 选项目级 BOM → 画布显示该 BOM 的物料
- [ ] 5. 切作用域 batch → 列表显示所有批次
- [ ] 6. 切作用域 product → 列表显示所有产品
- [ ] 7. 关系图视图 → 看到 project_container + 批次 + 产品 + 子系统
- [ ] 8. 3D 拆解图 → 部件按 item_type 配色，拖拽旋转正常
- [ ] 9. 编辑物料（改数量）→ 保存 → 二层密码错误拒绝
- [ ] 10. 二层密码正确 → SandboxPreview 显示 1 张表受影响 + 校验通过
- [ ] 11. 提交审核 → ApprovalChain 2 级完成 → 自动 commit
- [ ] 12. 数据库查 `manufacturing_base.bom_items` 数量已更新
- [ ] 13. 故意改坏数据 → 校验失败 → 看到错误明细 → 放弃 → rollback 恢复
- [ ] 14. 任何时刻 `bom_staging.boms` 不影响主库
- [ ] 15. grep `BOM_DATA` 在 bom-studio-v4.html 0 命中
- [ ] 16. 跨项目数据检测弹窗 → 修正到当前项目
- [ ] 17. 拆解 BOM → 新 BOM 自动选中 + 画布更新 + 树刷新
- [ ] 18. 移动端 375px 宽度 → 抽屉式布局正常
