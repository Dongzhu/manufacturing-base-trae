# BOM 数据联动 + G6 画布 + 安全写回管线 — 完成计划 v5

> 本计划基于实际代码探索重新校准，承接已批准的 v4 计划（v4 文档已丢失）。
> Phase A（BomStudioView.vue 重写）已完成，本计划覆盖 Phase B–H。

## 摘要

继续打通项目数据与三级 BOM（项目级→批次级→产品级）数据联动，在画布中用 AntV G6 生成动态关系图与拆解图，移除全部 iframe 死代码与 Demo/Mock 数据，并建立"沙箱编辑 → 二层密码校验 → 审核回滚"的安全写回管线，确保 BOM 数据全部从数据库读写，敏感操作须校验后方可写回主库。

## 当前状态分析（已通过实际文件读取验证）

### 已完成（无需改动）
- `frontend-vue/src/composables/useBomStudio.ts`（354 行，已清除全部 iframe/postMessage 代码，导出 37 个符号）
- `frontend-vue/src/stores/bomStudio.ts`（含 sandbox/approval/scopePassword 状态 + actions）
- `frontend-vue/src/api/bom-safety.ts`（14 个方法，匹配后端 router L639-655）
- `frontend-vue/src/api/bom-scope.ts`（含 undoBOMEdit/redoBOMEdit/decomposeToBatch/decomposeToProduct/getCanvasGraph）
- `frontend-vue/src/views/bom/components/studio/views/RelationGraphView.vue`（G6 dagre TB）
- `frontend-vue/src/views/bom/components/studio/views/DecomposeView.vue`（G6 dagre LR）
- `frontend-vue/src/components/OperationPasswordDialog.vue`（用户级操作密码弹窗）
- `frontend-vue/src/views/bom/components/BomExplodedView3D.vue` + `EmptyStateWithSeed.vue`（存在）
- `backend-go/internal/api/router/router.go` L156/L639-655（bomSafetyHandler 实例化 + 17 个安全端点全部注册）
- `frontend-vue/src/views/production/BomStudioView.vue`（Phase A 已完成，482 行，已移除全部 iframe 代码）

### 待修复（编译失败 / 死代码 / 断层）

| 文件 | 问题 |
|------|------|
| `BomStudioShell.vue` | 仍有 iframe props(`iframeSrc`/`iframeKey`/`frameRefSetter`)、emit(`iframe-load`)、`onIframeRef` 函数、iframe 元素(L98-109)、`.studio-iframe` CSS |
| `BomStudioEmbed.vue` | **编译失败**：① iframe 元素(L75-77) ② 解构 15+ 个不存在的 useBomStudio 导出(`frameRef`/`iframeSrc`/`iframeKey`/`selectBom`/`requestSave`/`undo`/`redo`/`resolveConflict`/`clearConflict`/`onIframeLoad`/`setupMessageListener`/`cleanup`/`setScope`/`refreshStudio`/`sendToFrame`) ③ 导入不存在的 `./ConflictResolutionModal.vue`(L137) ④ 使用 ConflictResolutionModal 的模板(L119-125) ⑤ `.studio-embed-frame` CSS |
| `BomStudioToolbar.vue` | viewOptions 含 `(iframe)` 后缀 + 重复 `relation-graph` 选项；缺 SandboxIndicator 集成点 |
| `BomStudioLeftPanel.vue` | 纯 BOM 树列表，无 tab 结构，缺审批队列 tab |
| `components/studio/components/` | **目录不存在**，需创建 3 个安全 UI 组件 |
| `useBomStudio.test.ts` | 21 个测试全引用已删除的 iframe/postMessage 导出(`selectBom`/`undo`/`redo`/`getLock`/`setupMessageListener`/`resolveConflict`/`clearConflict`/`autoSave`/`frameRef`) |
| `BomStudioView.test.ts` | 测试 `.version-switcher`/iframe/`bom-studio:saved` 消息等已删除功能 |
| `BomStudioEmbed.test.ts` | 引用已删除导出 |
| `BomStudioEmbed.conflict.test.ts` | 引用已删除 `resolveConflict`/`clearConflict` |
| `BomStudioView.vue` | 导入 `ScopePasswordModal` 的路径尚不存在，Phase E 完成前无法编译 |

## 实施步骤

### Phase B — 修复 BomStudioShell.vue（移除 iframe 残留）

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`

1. **删除 iframe props**（当前 L13-17 + L21-23）：移除 `iframeSrc`、`iframeKey`、`frameRefSetter` 三个 prop 及其 withDefaults 默认值
2. **删除 iframe emit**（当前 L37）：移除 `'iframe-load': []`
3. **删除 `onIframeRef` 函数**（当前 L57-59）
4. **替换 iframe 元素**（当前 L98-109）：替换为占位提示
   ```vue
   <div v-else class="canvas-placeholder">
     <NEmpty description="该视图模式暂未实现，请切换到关系图或拆解图" size="small" />
   </div>
   ```
5. **新增 import**：`import { NEmpty } from 'naive-ui'`
6. **删除 `.studio-iframe` CSS**（当前 L162-167），新增 `.canvas-placeholder` 样式（flex 居中，100% 高宽）

### Phase C — 修复 BomStudioEmbed.vue（iframe→G6 + 修复编译）

**文件**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

整体策略：移除 iframe 画布，改用 `DecomposeView`（G6）作为画布区；保留导出/导入/另存为模板工具栏；修复全部破损解构与导入。

1. **删除破损导入**：`import ConflictResolutionModal from './ConflictResolutionModal.vue'`（文件不存在）
2. **新增导入**：`import DecomposeView from './studio/views/DecomposeView.vue'`、`import { useBomStudioStore } from '@/stores/bomStudio'`
3. **替换 iframe 元素**（L75-77）为：
   ```vue
   <DecomposeView v-if="props.bomId" @decompose="onDecompose" />
   <NEmpty v-else description="请选择 BOM" />
   ```
4. **删除 ConflictResolutionModal 模板块**（L118-125）
5. **修复 useBomStudio 解构**（L204-247）：仅保留存在的导出。删除 `frameRef`/`iframeSrc`/`iframeKey`/`selectBom`/`requestSave`/`undo`/`redo`/`resolveConflict`/`clearConflict`/`onIframeLoad`/`setupMessageListener`/`cleanup`/`setScope`/`refreshStudio`/`sendToFrame`。保留 `loading`/`dirty`/`lockVersion`/`lockState`/`undoCount`/`redoCount`/`conflictPayload`。删除全部已失效的 onMounted/onItems/onNodeSelect 等 iframe 回调选项（composable 不再触发它们）。
6. **删除 `scrollToNodeInFrame`**（L250-257，调 sendToFrame）
7. **重写 `handleSave`**：改用沙箱提交流。若 `bomStore.sandboxSessionId` 存在则 `bomStore.requestScopePassword('commit')`；否则提示先进入编辑模式。
8. **重写 `handleUndo`/`handleRedo`**：改用 `bomScopeAPI.undoBOMEdit(props.bomId, opPwd)` / `redoBOMEdit`，通过 `OperationPasswordDialog` 获取操作密码（复用 BomStudioView 的 `requireOperationPassword` 模式，或简化为内联弹窗）。
9. **重写 `handleRefresh`**：改用 `bomStore.refreshProjectTree()`
10. **删除 `handleRetry`**（L335-339，用 iframeKey）、`onIframeError`（L341-343）
11. **重写 `handleResolveConflict`**：移除 `resolveConflict(choice)`/`clearConflict()` 调用，仅保留 message 提示 + `bomStore.refreshProjectTree()`
12. **删除 onMounted 中** `setupMessageListener()` + `selectBom(props.bomId, props.productId)`
13. **删除 onBeforeUnmount 中** `cleanup()`
14. **删除 watch** `props.bomId`（调 selectBom）、`props.scope`（调 setScope）
15. **保留** `handleExport`/`handleImport`/`handleSaveAsTemplate`（独立于 iframe，使用 bomScopeAPI）
16. **删除 `.studio-embed-frame` CSS**（L511-517）
17. **新增 `onDecompose`** 透传 emit（占位，embed 模式下拆解交由全屏 Studio）

### Phase D — 更新 BomStudioToolbar.vue（清理视图选项）

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioToolbar.vue`

1. **清理 `viewOptions`**（当前 L40-50）：
   - `🔗 关系图(iframe)` → `🔗 关系图`（value 保持 `relation`）
   - `⚙️ 拆解图(iframe)` → `⚙️ 拆解图`（value 保持 `decompose`）
   - 删除重复的 `🎯 关系图·Vue`（value `relation-graph`）—— 与 `relation` 重复
2. 在 `toolbar-spacer` div 处（L128）预留 SandboxIndicator 插槽（Phase F 注入）

### Phase E — 新建 3 个安全 UI 组件

**目录**：`frontend-vue/src/views/bom/components/studio/components/`（需新建）

#### E1. ScopePasswordModal.vue
- 读取 `useBomStudioStore().scopePasswordModal`（visible/scope/refId/action）
- `watch(visible)` 打开时重置输入
- 调 `bomSafetyApi.verifyScopePassword(scope, refId, password)` 验证
- 验证成功 → `emit('verified', password)` + `store.closeScopePasswordModal()`
- 3 次错误锁定提示
- 复用 `OperationPasswordDialog` 的 UI 风格（NModal + NForm + NInput password）
- action 文案映射：commit→"提交沙箱"、rollback→"回滚操作"、approve→"审批通过"、set_password→"设置作用域密码"

#### E2. SandboxIndicator.vue
- 读取 `useBomStudioStore().sandboxStatus` / `sandboxSessionId`
- 状态色标：idle(灰)/editing(橙)/committing(蓝)/committed(绿)/discarded(灰)
- 按钮：
  - idle → "进入编辑"（调 `bomStore.enterSandbox(currentBomId, scope)`）
  - editing → "提交"（调 `bomStore.requestScopePassword('commit')`）+ "放弃"（调 `bomStore.discardSandbox()`）
  - committing → 禁用 + loading
  - committed/discarded → "再次编辑"
- NTag + NButton size=tiny 组合，紧凑布局

#### E3. ApprovalQueue.vue
- onMounted 调 `bomStore.loadPendingApprovals()`
- 调 `bomSafetyApi.listApprovals({status:'pending', page:1, page_size:50})` 拉取列表
- 每项显示：操作类型/scope/提交人/提交时间/风险等级
- "批准"按钮 → 调 `bomStore.requestScopePassword('approve')`，ScopePasswordModal 验证后调 `bomSafetyApi.approveRequest(id, comment, scopePwd)`
- "驳回"按钮 → NInput 输入理由 → `bomSafetyApi.rejectRequest(id, reason)`
- NEmpty 空状态

### Phase F — 集成安全 UI

#### F1. BomStudioToolbar.vue 注入 SandboxIndicator
- 在 `toolbar-spacer` div 前插入 `<SandboxIndicator />`
- 新增 `import SandboxIndicator from './components/SandboxIndicator.vue'`

#### F2. BomStudioLeftPanel.vue 注入 ApprovalQueue
- 用 `NTabs`/`NTabPane` 包裹现有 BOM 树
- 新增 "审批队列" tab，内含 `<ApprovalQueue />`
- 新增 `import ApprovalQueue from './components/ApprovalQueue.vue'`、`import { NTabs, NTabPane } from 'naive-ui'`

#### F3. ScopePasswordModal 已在 Phase A 集成于 BomStudioView.vue
- 确认 `@verified="onScopePasswordVerified"` 回调正确分发 commit/rollback（已实现，无需改动）

### Phase G — 修复 4 个测试文件

#### G1. useBomStudio.test.ts
- 删除全部 iframe/postMessage 测试（L16-53 createStudioHost、L64-247 共 16 个测试）
- 保留并扩展 v4.4 项目树测试（L249-290，6 个测试）
- 新增：`switchScope` 同步 store、`decomposeProjectToBatch`/`decomposeBatchToProduct` 调用 bomScopeAPI（mock）、`initProjectContext` 从 localStorage 恢复
- mock `@/api/bom-scope` 的 `listProjectOptions`/`getProjectBOMsTree`/`createBatchBOM`/`createProductBOM`
- mock `@/api/purchase` 的物料接口
- 移除 iframe DOM 挂载，改用纯 composable 调用

#### G2. BomStudioView.test.ts
- 删除 `.version-switcher`/iframe/`bom-studio:saved`/`bom-studio:dirty`/`bom-studio:navigate`/message listener 测试（全部已不存在）
- 新增测试：
  - 渲染 BomStudioShell（`findComponent(BomStudioShell)` 存在）
  - 空状态渲染 EmptyStateWithSeed（当 projectBOMTree 为 null）
  - loading 遮罩显示
  - 拆解对话框 openDecomposeModal/confirmDecompose（mock decomposeProjectToBatch）
  - ScopePasswordModal 集成（onScopePasswordVerified 分发 commit）
- mock `@/composables/useBomStudio` 返回必要导出
- mock `@/stores/bomStudio` 的 store actions

#### G3. BomStudioEmbed.test.ts
- 重写为 G6 视图测试：
  - 渲染 DecomposeView（`findComponent(DecomposeView)` 存在）
  - 工具栏按钮存在（保存/撤销/重做/导出/导入/另存为模板/全屏编辑）
  - mode='view' 时只读标记显示
  - handleExport/handleImport/handleSaveAsTemplate 调用 bomScopeAPI（mock）
- mock `@/composables/useBomStudio` 仅返回存在的导出
- mock `@/stores/bomStudio`

#### G4. BomStudioEmbed.conflict.test.ts
- 重写为基于 store 的冲突处理测试：
  - `bomStore.refreshProjectTree` 被调用
  - 不再测试 `resolveConflict`/`clearConflict`（已删除）
  - 测试 lockState='stale' 时 UI 提示
- mock store 的 conflictPayload/lockState

### Phase H — 编译与端到端验证

1. **类型检查**：`npx vue-tsc --noEmit`（在 `frontend-vue` 目录），目标 0 错误
2. **单测**：`npx vitest run`（在 `frontend-vue` 目录），目标 BomStudio 相关测试全过
3. **构建**：`npm run build`，目标成功
4. **人工验证清单**（如条件允许启动 dev server）：
   - 项目级 BOM 树加载（switchProject → getProjectBOMsTree）
   - 关系图视图渲染（G6 dagre TB）
   - 拆解图视图渲染（G6 dagre LR）
   - 拆解对话框（项目级→批次级、批次级→产品级）
   - 沙箱进入→编辑→提交（二层密码弹窗）
   - 撤销/重做（操作密码弹窗 + bomScopeAPI）
   - 审批队列 tab 显示待审批列表

## 假设与决策

1. **iframe 彻底移除**：bom-studio-v4.html 不存在，所有 iframe 代码均为死代码，全部删除
2. **BomStudioEmbed 保留工具栏**：导出/导入/另存为模板功能独立于 iframe，保留；画布区改用 DecomposeView(G6)
3. **ConflictResolutionModal 删除**：文件不存在，相关冲突处理改为 store 驱动 + refreshProjectTree
4. **二层密码双轨制**：
   - 用户级操作密码（X-Operation-Password 头）：撤销/重做/拆解/另存为模板 → OperationPasswordDialog
   - 作用域级密码（X-Scope-Password 头）：沙箱提交/回滚/审批 → ScopePasswordModal
5. **测试同步修复**：不删除测试文件，重写为匹配新架构
6. **响应式布局**：Shell 已用 CSS Grid + Flexbox + Media Queries，符合硬约束（禁 iframe）
7. **数据全部走后端 API**：无硬编码 Demo/Mock 数据；EmptyStateWithSeed 的 seedDemoData 为后端一键导入接口（非前端硬编码），保留

## 验证步骤

| 步骤 | 命令 / 操作 | 预期结果 |
|------|------------|---------|
| 1 | `cd frontend-vue && npx vue-tsc --noEmit` | 0 错误 |
| 2 | `cd frontend-vue && npx vitest run src/composables/useBomStudio.test.ts` | 全过 |
| 3 | `cd frontend-vue && npx vitest run src/views/production/BomStudioView.test.ts` | 全过 |
| 4 | `cd frontend-vue && npx vitest run src/views/bom/components/BomStudioEmbed.test.ts` | 全过 |
| 5 | `cd frontend-vue && npx vitest run src/views/bom/components/BomStudioEmbed.conflict.test.ts` | 全过 |
| 6 | `cd frontend-vue && npm run build` | 成功 |
| 7 | 浏览器：打开 BOM Studio 全屏页 → 选项目 → 关系图/拆解图渲染 | G6 图正常 |
| 8 | 浏览器：拆解对话框 → 输入信息 → 操作密码弹窗 → 成功 | 新 BOM 出现在树中 |
| 9 | 浏览器：沙箱进入→编辑→提交→作用域密码弹窗 | 主库更新 |

## 风险与缓解

- **风险**：vue-tsc 可能报出先前遗留的类型错误（BOMDiff/BOMRelations 等文件的 `unknown` 响应类型）
  - **缓解**：仅修复本次改动引入的错误，遗留错误记录但不阻塞
- **风险**：G6 v5 API 在测试环境（jsdom）可能无法渲染
  - **缓解**：测试中 mock G6 的 Graph 构造，仅验证组件挂载与数据流
- **风险**：BomStudioEmbed 重写后 `views/bom/index.vue` L74 的使用方式可能不兼容
  - **缓解**：保留 props(`bomId`/`scope`/`mode`/`editable`)与 emits(`dirty`/`saved`/`error`)签名不变
