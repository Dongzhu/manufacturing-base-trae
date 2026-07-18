# BOM 三级联动 + G6 画布 + 安全写回管线 — 收尾完成计划（v4）

> **承接**：v3 计划（`bom-linkage-safety-cleanup-completion-plan.md`）已执行至步骤3（useBomStudio.ts 重写完成）。本计划基于 v3 执行后的实际代码状态重新校准，解决新发现的阻塞问题并完成全部收尾工作。
>
> **v3 已完成**：步骤1（3 个死代码文件已删除）、步骤2-3（useBomStudio.ts 从 807 行重写为 355 行，移除全部 iframe/postMessage/saveBOMWithSafety 代码）
>
> **硬约束**（沿用）：禁止 iframe；响应式 CSS Grid + Flexbox + Media Queries；小数四舍五入保留两位；BOM Studio 仅占右侧主内容区；原始文档保留不删除；货币用 `toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })`

---

## 一、实际验证的当前状态

### 已完成 ✅
| 项 | 证据 |
|----|------|
| 3 个死代码文件已删除 | Grep 确认 `useBomSafetyStore|ApprovalChainDialog|SandboxPreviewDialog|saveBOMWithSafety` 无匹配 |
| useBomStudio.ts 已重写 | 807→355 行，移除全部 iframe/postMessage 代码，仅保留物料/项目树/拆解方法 |
| 后端 15 条安全路由已注册 | `router.go` L639-655 sandbox/scope-passwords/backups/approvals |
| 后端可视化 API 已就绪 | `router.go` L560-563 relationship-graph/canvas-graph/exploded-parts/seed-demo-data |
| G6 v5.1.1 已安装 | package.json 确认 |
| RelationGraphView.vue 已完成 | G6 dagre TB，读 store.projectBOMTree.roots，节点点击→store.selectBOM |
| DecomposeView.vue 已完成 | G6 dagre LR，读 bomScopeAPI.getCanvasGraph(bomId)，成本用 formatCurrency |
| bom-safety.ts API 客户端 | 导出 bomSafetyApi（小写 i），14 方法匹配后端 bom_safety_handler.go |
| bomStudio.ts store 已扩展 | sandbox/approval 状态 + enterSandbox/commitSandbox/discardSandbox/rollbackOperation 等 actions |
| OperationPasswordDialog 已存在 | `@/components/OperationPasswordDialog.vue`，verify/setup 模式，调 auth API |

### 新发现的阻塞项 ❌（v3 计划未覆盖）

#### 问题1：BomStudioView.vue 编译失败（12+ 个不存在的导出被解构）

useBomStudio.ts 重写后删除了大量导出，但 BomStudioView.vue（L168-174）仍解构这些已删除的项：
```
frameRef, iframeKey, iframeSrc, setTheme, selectBom, setScope, switchScope,
onIframeLoad, setupMessageListener, cleanup, requestSave, undo, redo
```
这些全部不存在于新的 useBomStudio.ts 返回值中。

#### 问题2：BomStudioEmbed.vue 编译失败（15+ 个不存在的导出被解构）

BomStudioEmbed.vue（L204-209）同样解构大量已删除项：
```
frameRef, iframeSrc, iframeKey, selectBom, requestSave, undo, redo,
resolveConflict, clearConflict, onIframeLoad, setupMessageListener, cleanup,
setScope, refreshStudio, sendToFrame
```
此组件被 `views/bom/index.vue` 的 "BOM Studio" 标签页使用（L74），是嵌入式 BOM 编辑器。

#### 问题3：BomStudioShell.vue 仍有 iframe 元素

L99-109 的 `<iframe>` 元素 + L13-17 props + L37 emit + L57-59 onIframeRef + L162-167 CSS。

#### 问题4：BomStudioToolbar.vue 视图选项有过时标签

L43-44 的 `(iframe)` 后缀 + L46 的 `relation-graph` 重复选项。

#### 问题5：4 个测试文件损坏

useBomStudio.test.ts / BomStudioView.test.ts / BomStudioEmbed.test.ts / BomStudioEmbed.conflict.test.ts 全部引用已删除的导出。

#### 问题6：3 个安全 UI 组件未创建

ScopePasswordModal / SandboxIndicator / ApprovalQueue 尚未创建，安全写回管线无前端入口。

---

## 二、实施步骤

### 阶段 A：修复 BomStudioView.vue（最关键 — 当前编译失败）

**文件**：`frontend-vue/src/views/production/BomStudioView.vue`

**A1. 删除模板中的 iframe 重复视图**：
- 删除 L9-15 `BomRelationshipGraph` 分支（`relation-graph` 模式，与 Shell 的 RelationGraphView 重复）
- 删除 L25-43 BomStudioShell 上的 `:iframe-src`/`:iframe-key`/`:frame-ref-setter`/`@iframe-load`
- 删除 L52-65 跨项目提醒弹窗（依赖 iframe `bom-studio:bom-loaded` 消息）
- 保留 L4-7 EmptyStateWithSeed（空库引导播种，非 mock 数据）
- 保留 L17-22 BomExplodedView3D 分支（3D 拆解图是独立功能）

**A2. 删除 import**：
- 删除 L128 `import type { GraphNode } from '@/api/bom-visual'`（仅 BomRelationshipGraph 用）
- 删除 L131 `import BomRelationshipGraph from '@/views/bom/components/BomRelationshipGraph.vue'`
- 保留 L129 OperationPasswordDialog、L130 BomStudioShell、L132 BomExplodedView3D、L133 EmptyStateWithSeed

**A3. 修复 useBomStudio 解构**（L168-174）：
- 删除：`frameRef`/`iframeKey`/`iframeSrc`/`setTheme`/`selectBom`/`setScope`/`switchScope`/`onIframeLoad`/`setupMessageListener`/`cleanup`/`requestSave`/`undo`/`redo`
- 保留：`loading`/`dirty`/`currentProjectId`/`switchProject`/`decomposeProjectToBatch`/`decomposeBatchToProduct`/`initProjectContext`

**A4. 删除 iframe 相关函数**：
- 删除 L248-256 `onGraphNodeSelect`（BomRelationshipGraph 已删除）
- 删除 L263-272 `onShellSelectBom`（调 setScope/selectBom，已删除）
- 删除 L278-280 `onShellSave`（调 requestSave，已删除）
- 删除 L301-307 `onShellUndo`/`onShellRedo`（调 undo/redo，已删除）
- 删除 L320-328 `fixCrossProject`（跨项目提醒已删除）
- 删除 L330-346 `onWindowMessage`（iframe 消息监听）
- 删除 L464-466 `setFrameRef`
- 保留 L282-299 `onShellValidate`（调 bomScopeAPI.validateBOM，独立功能）

**A5. 修复 onMounted**（L468-485）：
- 删除 L470 `setupMessageListener()`
- 删除 L472 `window.addEventListener('message', onWindowMessage)`
- 删除 L473-474 themeObserver（setTheme 已删除）
- 删除 L219/L482 `selectBom(...)` 调用（store.selectBOM 已在 L218/L481 处理）
- 保留 L476 `await initProjectContext(route.query.projectId as string)`

**A6. 修复 onBeforeUnmount**（L487-493）：
- 删除 L489 themeObserver 断开
- 删除 L490 `cleanup()`
- 删除 L492 `removeEventListener('message', onWindowMessage)`
- 保留 L488 `restoreLayout()`、L491 beforeunload 移除

**A7. 简化 watch**（L495-500）：
- 删除 `selectBom(bid, pid)` 调用
- 保留项目切换逻辑

**A8. 集成 ScopePasswordModal**（阶段 E 完成后）：
- import ScopePasswordModal
- 在 OperationPasswordDialog 后插入 `<ScopePasswordModal @verified="onScopePasswordVerified" />`
- 新增 `onScopePasswordVerified(pwd)` 函数，根据 `store.scopePasswordModal.action` 分发到 commitSandbox/rollbackOperation

---

### 阶段 B：修复 BomStudioShell.vue

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`

**B1. 删除 iframe props**（L10-24）：
- 删除 `iframeSrc`/`iframeKey`/`frameRefSetter` props 及其 withDefaults 默认值
- 保留 `mode`/`showProjectSelector` props

**B2. 删除 iframe emit**（L37）：
- 删除 `'iframe-load': []`

**B3. 删除 onIframeRef 函数**（L57-59）

**B4. 替换 iframe 元素**（L98-109）：
```vue
<div v-else class="canvas-placeholder">
  <NEmpty description="该视图模式暂未实现，请切换到关系图或拆解图" />
</div>
```

**B5. 新增 import**：`import { NEmpty } from 'naive-ui'`

**B6. 删除 CSS**（L162-167 `.studio-iframe` 样式）
- 新增 `.canvas-placeholder` 样式：flex 居中、100% 宽高

---

### 阶段 C：修复 BomStudioEmbed.vue（嵌入式编辑器 iframe 替换为 G6）

**文件**：`frontend-vue/src/views/bom/components/BomStudioEmbed.vue`

**用户决策**：替换为 G6 视图（保留导出/导入/模板工具栏 + 添加"全屏编辑"入口）

**C1. 删除 iframe 模板**（L75-77）：
- 删除 `<iframe ref="frameRef" :src="iframeSrc" ...>` 元素
- 替换为 DecomposeView 组件：`<DecomposeView v-if="props.bomId" @decompose="onDecompose" />`
- 新增 import：`import DecomposeView from './studio/views/DecomposeView.vue'`

**C2. 修复 useBomStudio 解构**（L204-209）：
- 删除全部已不存在的导出（frameRef/iframeSrc/iframeKey/selectBom/requestSave/undo/redo/resolveConflict/clearConflict/onIframeLoad/setupMessageListener/cleanup/setScope/refreshStudio/sendToFrame）
- 仅保留：`loading`/`dirty`/`lockVersion`/`lockState`/`undoCount`/`redoCount`/`conflictPayload`/`switchScope`
- 删除 options 中的所有 iframe 回调（onDirty/onSaved/onError/onMaterialSelect/onNodeSelect/onItems/onSubsystemCreated/onNodeUpdated 可保留接口定义但函数体不再调 sendToFrame）

**C3. 删除 iframe 相关函数**：
- 删除 L250-257 `scrollToNodeInFrame`（调 sendToFrame）
- 删除 L302-307 `handleSave`（调 requestSave）→ 改为通过沙箱 API 提交
- 删除 L310-320 `handleUndo`/`handleRedo`（调 undo/redo）→ 改为通过 bomScopeAPI.undoBOMEdit/redoBOMEdit
- 删除 L329-333 `handleRefresh`（调 refreshStudio）→ 改为通过 store.refreshProjectTree
- 删除 L335-339 `handleRetry`（iframeKey++）
- 删除 L341-343 `onIframeError`
- 删除 L433-444 `handleResolveConflict`（调 resolveConflict/clearConflict）
- 保留 L345-403 `handleExport`/`handleImport`（使用 bomScopeAPI，独立于 iframe）
- 保留 L406-430 `handleSaveAsTemplate`（使用 bomScopeAPI）

**C4. 修复 watch**（L446-470）：
- 删除 L464-466 `watch(() => props.bomId, (bid) => { selectBom(bid, ...) })`
- 删除 L468-470 `watch(() => props.scope, (s) => { setScope(s) })` → 改为 `switchScope(s)`
- 保留 L446-462 loading watch（超时检测）

**C5. 修复 onMounted/onBeforeUnmount**（L472-483）：
- 删除 L473 `setupMessageListener()`
- 删除 L475-477 `selectBom(props.bomId, ...)` setTimeout
- 删除 L481 `cleanup()`
- 保留 L482 `clearTimeout(loadTimeout)`

**C6. 修复工具栏按钮**：
- "保存"按钮 → 触发沙箱提交流程：`store.enterSandbox(props.bomId, props.scope)` → 编辑 → `store.requestScopePassword('commit')`
- "撤销"/"重做"按钮 → 调 `bomScopeAPI.undoBOMEdit(props.bomId, opPwd)` / `redoBOMEdit`
- "定位节点"按钮 → 删除（无 iframe 可定位）
- 保留 "全屏编辑"/"导出"/"导入"/"另存为模板" 按钮

**C7. 删除 CSS**（L511-517 `.studio-embed-frame` 样式）

---

### 阶段 D：更新 BomStudioToolbar.vue

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioToolbar.vue`

**D1. 修改 viewOptions**（L40-50）：
- `{ label: '🔗 关系图(iframe)', value: 'relation' }` → `{ label: '🔗 关系图', value: 'relation', icon: '🔗' }`
- `{ label: '⚙️ 拆解图(iframe)', value: 'decompose' }` → `{ label: '⚙️ 拆解图', value: 'decompose', icon: '⚙️' }`
- 删除 `{ label: '🎯 关系图·Vue', value: 'relation-graph' }`（与 relation 重复）

**D2. 集成 SandboxIndicator**（阶段 E 完成后）：
- import SandboxIndicator
- 在 `toolbar-spacer`（L128）前插入 `<SandboxIndicator />`

---

### 阶段 E：新建 3 个安全 UI 组件

#### E1. ScopePasswordModal.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue`

**功能**：
- NModal 弹窗，绑定 `store.scopePasswordModal.visible`
- 根据 `store.scopePasswordModal.action` 显示标题：
  - `commit` → "提交沙箱 — 作用域密码验证"
  - `rollback` → "回滚操作 — 作用域密码验证"
  - `approve` → "审批操作 — 作用域密码验证"
  - `set_password` → "设置作用域密码"
- 表单：scope（只读 NTag）、refId（只读）、密码（NInput type=password）、确认密码（仅 set_password 模式）
- 提交逻辑：
  - `set_password` 模式 → 调 `bomSafetyApi.setScopePassword(scope, refId, pwd, opPwd)`（需先验证用户操作密码）
  - 其他模式 → 调 `bomSafetyApi.verifyScopePassword(scope, refId, pwd)` 校验通过后 emit `verified(pwd)`
- 校验：两次密码一致 + 至少 4 位
- 成功后 `store.closeScopePasswordModal()` + emit `verified(password)`
- 首次使用前调 `bomSafetyApi.getScopePasswordStatus(scope, refId)`，未设置 → 引导设置密码

**API**：`import { bomSafetyApi } from '@/api/bom-safety'`
**Store**：`import { useBomStudioStore } from '@/stores/bomStudio'`

#### E2. SandboxIndicator.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue`

**功能**：
- NTag 徽章 + 操作按钮组，显示沙箱状态：
  - `idle` → 灰色 NTag "未编辑" + NButton "进入编辑"（需 currentBomId）
  - `editing` → 橙色 NTag "编辑中" + NButton "提交" + NPopconfirm "丢弃"
  - `committing` → 蓝色 NTag "提交中…" + 禁用按钮 + loading
  - `committed` → 绿色 NTag "已提交" + NButton "重新编辑"
  - `discarded` → 灰色 NTag "已丢弃" + NButton "重新编辑"
- "进入编辑" → `store.enterSandbox(store.currentBomId, store.scope)`
- "提交" → `store.requestScopePassword('commit')` → 由 ScopePasswordModal 验证 → `store.commitSandbox(pwd)`
- "丢弃" → `store.discardSandbox()`
- "重新编辑" → 重置 `store.sandboxStatus = 'idle'`
- Tooltip 显示 sessionId 前 8 位（editing/committing 状态）

**Store**：`import { useBomStudioStore } from '@/stores/bomStudio'`

#### E3. ApprovalQueue.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue`

**功能**：
- 审批队列列表面板
- `onMounted` 调 `bomSafetyApi.listApprovals({ status: 'pending', page: 1, page_size: 50 })`
- 列表项：BOM 编号 + 操作类型 NTag + 申请人 + 提交时间
- 操作按钮：
  - "批准" → 弹 NInput 输入评论 → `store.requestScopePassword('approve')` → ScopePasswordModal 验证 → `bomSafetyApi.approveRequest(id, comment, scopePwd)`
  - "拒绝" → 弹 NInput 输入原因（必填）→ `bomSafetyApi.rejectRequest(id, reason)`
- 刷新按钮：重新加载列表
- 空状态：NEmpty "暂无待审批请求"
- 自动刷新：每 30 秒重新加载列表

**API**：`import { bomSafetyApi } from '@/api/bom-safety'`
**Store**：`import { useBomStudioStore } from '@/stores/bomStudio'`

---

### 阶段 F：集成安全 UI

**F1. BomStudioToolbar.vue**：
- import SandboxIndicator
- 在 `toolbar-spacer` 前插入 `<SandboxIndicator />`

**F2. BomStudioLeftPanel.vue**：
- import ApprovalQueue + NTabs/NTabPane
- 用 NTabs 包裹现有 BOM 树 + 新增审批队列 tab：
```vue
<NTabs type="line" size="small" style="flex: 1 1 auto; overflow: hidden">
  <NTabPane name="tree" tab="BOM 树">
    <!-- 现有 ul.bom-tree 内容 -->
  </NTabPane>
  <NTabPane name="approvals" tab="审批队列">
    <ApprovalQueue />
  </NTabPane>
</NTabs>
```

**F3. BomStudioView.vue**：
- import ScopePasswordModal
- 在 OperationPasswordDialog 后插入 `<ScopePasswordModal @verified="onScopePasswordVerified" />`
- 新增函数：
```ts
async function onScopePasswordVerified(pwd: string) {
  const action = bomStore.scopePasswordModal.action
  bomStore.closeScopePasswordModal()
  try {
    if (action === 'commit') {
      await bomStore.commitSandbox(pwd)
      message.success('沙箱已提交，主库已更新')
    } else if (action === 'rollback' && bomStore.lastOperationId) {
      await bomStore.rollbackOperation(bomStore.lastOperationId, pwd)
      message.success('操作已回滚')
    }
  } catch (e: any) {
    message.error(e?.response?.data?.message || e?.message || '操作失败')
  }
}
```

---

### 阶段 G：修复测试文件

**G1. useBomStudio.test.ts**：
- 删除所有引用已删除导出的测试用例（frameRef/iframeKey/iframeSrc/sendToFrame/selectBom/setScope/setTheme/setToken/requestSave/refreshStudio/loadData/switchVersion/undo/redo/getLock/requestItems/resolveConflict/sendContext/onIframeLoad/handleMessage/setupMessageListener/cleanup）
- 保留/新增测试：switchScope/loadCategories/loadRecents/loadFavorites/addRecent/toggleFavorite/searchMaterialList/loadProjectOptions/switchProject/refreshProjectTree/decomposeProjectToBatch/decomposeBatchToProduct/initProjectContext

**G2. BomStudioView.test.ts**：
- 删除 iframe/postMessage 相关测试
- 新增测试：项目选择→BOM树加载、BOM节点选择→视图切换、拆解操作→密码验证→新BOM创建

**G3. BomStudioEmbed.test.ts**：
- 删除 iframe 相关测试
- 新增测试：DecomposeView 渲染、导出/导入/模板功能、全屏编辑跳转

**G4. BomStudioEmbed.conflict.test.ts**：
- 删除冲突解决测试（resolveConflict/clearConflict 已删除）或改为通过 bomScopeAPI 直接测试

---

### 阶段 H：编译与端到端验证

**H1. 编译验证**：
1. 后端：`cd backend-go; go build ./...`
2. 前端类型检查：`cd frontend-vue; npx vue-tsc --noEmit`
3. 前端构建：`cd frontend-vue; npm run build`

**H2. 残留检查**：
- Grep `iframe|postMessage|sendToFrame` 在 BomStudioView/useBomStudio/BomStudioShell/BomStudioEmbed 中无残留
- Grep `bomSafetyAPI|saveBOMWithSafety|useBomSafetyStore` 无残留

**H3. 功能验证（浏览器实测）**：
1. **数据联动**：
   - 选择项目 → 关系图（G6 dagre TB）显示项目→批次→产品三级 BOM
   - 点击 BOM 节点 → 拆解图（G6 dagre LR）加载物料项树
   - 拆解操作 → 弹窗输入操作密码 → 创建子 BOM → 关系图自动刷新
2. **安全写回管线**：
   - 进入编辑 → SandboxIndicator 显示 editing
   - 提交 → ScopePasswordModal 验证作用域密码 → 主库更新
   - 丢弃编辑 → 沙箱会话销毁
   - 审批队列 → 批准/拒绝操作
3. **嵌入式编辑器**：
   - views/bom/index.vue "BOM Studio" 标签 → DecomposeView 渲染 BOM 画布
   - 导出/导入/模板功能正常
   - "全屏编辑" 跳转到 BomStudioView
4. **响应式**：桌面(≥1280) / 笔记本(1024-1279) / 平板(768-1023) / 手机(<768) 四档布局正常

---

## 三、文件变更清单

### 新建文件（4 个）
| 文件 | 阶段 |
|------|------|
| `frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue` | E1 |
| `frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue` | E2 |
| `frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue` | E3 |
| `frontend-vue/src/views/bom/components/studio/components/` 目录（如不存在） | E |

### 修改文件（8 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `frontend-vue/src/views/production/BomStudioView.vue` | A+F3 | 删除 iframe 解构/函数/监听 + 删除 BomRelationshipGraph 分支 + 集成 ScopePasswordModal |
| `frontend-vue/src/views/bom/components/studio/BomStudioShell.vue` | B | 删除 iframe props/emit/元素，替换为 NEmpty 占位 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.vue` | C | 删除 iframe + 替换为 DecomposeView + 保留工具栏 + 修复解构 |
| `frontend-vue/src/views/bom/components/studio/BomStudioToolbar.vue` | D+F1 | 清理视图选项 + 集成 SandboxIndicator |
| `frontend-vue/src/views/bom/components/studio/BomStudioLeftPanel.vue` | F2 | 新增 NTabs + 审批队列 tab |
| `frontend-vue/src/composables/useBomStudio.test.ts` | G1 | 删除 iframe 测试 + 新增真实功能测试 |
| `frontend-vue/src/views/production/BomStudioView.test.ts` | G2 | 删除 iframe 测试 + 新增 G6 视图测试 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.test.ts` | G3 | 删除 iframe 测试 + 新增 DecomposeView 测试 |
| `frontend-vue/src/views/bom/components/BomStudioEmbed.conflict.test.ts` | G4 | 删除/改造冲突测试 |

---

## 四、执行顺序与依赖

```
A (修复 BomStudioView) ──→ B (修复 Shell) ──→ D (更新 Toolbar 视图选项)
                                                      │
C (修复 BomStudioEmbed) ──────────────────────────────┤
                                                      │
E1 (ScopePasswordModal) ─┐                            │
E2 (SandboxIndicator) ───┼──→ F (集成) ──→ H (验证)   │
E3 (ApprovalQueue) ──────┘                            │
                                                      │
G1-G4 (修复测试) ──────────────────────────────────────┘
```

**关键依赖**：
- A+B+C 可并行（三个独立文件的 iframe 清理）
- D 依赖 B（Toolbar 在 Shell 中使用）
- E1-E3 可并行（三个新组件独立）
- F 依赖 E（集成已创建的组件）
- G 依赖 A+C（测试需要知道最终的 API 形态）
- H 依赖全部完成

---

## 五、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | BomStudioView 删除 BomRelationshipGraph 分支 | 与 Shell 的 RelationGraphView（G6）功能重复，统一到 G6 版本 |
| 2 | BomStudioView 删除跨项目提醒弹窗 | 依赖 iframe `bom-studio:bom-loaded` 消息，iframe 删除后失效 |
| 3 | BomStudioEmbed 替换 iframe 为 DecomposeView（用户批准） | 保留导出/导入/模板工具栏 + G6 可视化 + 全屏编辑入口 |
| 4 | BomStudioEmbed 保存/撤销/重做改用 bomScopeAPI + sandbox API | 原通过 iframe postMessage，现直接调后端 API |
| 5 | 保留 EmptyStateWithSeed | 空库引导播种工具，非生产路径 mock 数据；后端有 seed-demo-data 端点 |
| 6 | 保留 bom-visual.ts 的 seedDemoData API | 空库播种功能，非硬编码 mock 数据 |
| 7 | ScopePasswordModal 独立于 OperationPasswordDialog | 前者验证作用域密码（X-Scope-Password），后者验证用户操作密码（X-Operation-Password），两层独立 |
| 8 | SandboxIndicator 放 Toolbar 的 spacer 前 | 紧邻操作按钮，编辑状态显眼 |
| 9 | ApprovalQueue 放 LeftPanel 的 NTab | 不占额外空间，与 BOM 树切换查看 |
| 10 | 同步修复 4 个测试文件（用户批准） | 确保 CI 通过和回归保护 |

---

## 六、风险与回滚

- **BomStudioView 大幅删减可能遗漏调用方**：A 阶段删除大量函数，若遗漏引用会编译失败。缓解：H1 类型检查兜底。
- **BomStudioEmbed 保存逻辑变更**：原通过 iframe 保存，现改用 sandbox API。若 sandbox API 后端有问题，保存将失败。缓解：C6 保留 bomScopeAPI.undoBOMEdit/redoBOMEdit 作为后备。
- **DecomposeView 在 BomStudioEmbed 中可能缺少 props 传递**：DecomposeView 读 `store.currentBomId`，BomStudioEmbed 需确保 store.currentBomId 被正确设置。缓解：C2 中通过 `bomStore.selectBOM(props.bomId, props.scope)` 设置。
- **G6 v5 API 差异**：RelationGraphView/DecomposeView 已在之前完成 G6 集成，本次不改动。若运行时报错，检查 G6 版本是否为 5.1.1。
- **安全 UI 组件 API 调用失败**：H3 浏览器实测时若 sandbox/approval API 报错，检查后端路由是否注册（router.go L639-655 已确认）+ 数据库表是否存在。

---

## 七、完成标准

1. `go build ./...` 通过
2. `npx vue-tsc --noEmit` 无与本次工作相关的错误
3. `npm run build` 通过
4. Grep `iframe|postMessage|sendToFrame` 在 BomStudioView/useBomStudio/BomStudioShell/BomStudioEmbed 中无残留
5. Grep `bomSafetyAPI|saveBOMWithSafety|useBomSafetyStore` 无残留
6. 所有 4 个测试文件修复并通过
7. 浏览器实测：关系图/拆解图 G6 渲染正常，节点可交互
8. 浏览器实测：安全写回管线（进入编辑→提交→密码验证→主库更新）端到端通过
9. 浏览器实测：嵌入式编辑器 DecomposeView 渲染 + 导出/导入/模板功能正常
10. 四档响应式布局正常
