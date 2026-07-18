# BOM 三级联动 + 安全写回管线 — 收尾清理与完成计划（v3）

> **承接**：`bom-linkage-g6-safety-resume-plan.md`（v2，已批准并执行至步骤7）。本计划基于本次 Phase 1 实际代码探索重新校准，聚焦解决 v2 执行中暴露的 TypeScript 阻塞 + iframe 死代码 + 安全 UI 缺失三大遗留问题。
>
> **硬约束**（沿用）：禁止 iframe；响应式 CSS Grid + Flexbox + Media Queries；小数四舍五入保留两位；BOM Studio 仅占右侧主内容区；原始文档保留不删除；货币用 `toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })`。

---

## 一、实际验证的当前状态（Phase 1 探索结果）

### 已完成 ✅
| 项 | 证据 |
|----|------|
| 后端 15 条安全路由已注册 | `router.go` L156 实例化 `bomSafetyHandler` + L639-655 注册路由 |
| G6 v5.1.1 已安装 | `package.json` L21 `"@antv/g6": "^5.1.1"` |
| `bomV2.ts` listProductBOMs 断层已修复 | 调 `/bom-scope/product/${productId}` |
| `bom-scope.ts` decompose + 可视化端点已修复 | L133-147 decomposeToBatch/Product + L151-153 getCanvasGraph/getExplodedParts |
| `bom-safety.ts` API 客户端已创建 | 导出 `bomSafetyApi`（小写 i），14 方法匹配后端 `bom_safety_handler.go` |
| `bomStudio.ts` store 已扩展 | sandbox/approval 状态 + enterSandbox/commitSandbox/discardSandbox/rollbackOperation 等 actions |
| `RelationGraphView.vue` 已用 G6 重写 | dagre TB 布局，读 `store.projectBOMTree.roots`，节点点击 → store.selectBOM |
| `DecomposeView.vue` 已用 G6 重写 | dagre LR 布局，读 `bomScopeAPI.getCanvasGraph(bomId)`，成本用 formatCurrency |
| `BomStudioShell.vue` viewMode 切换已就绪 | L92 relation / L94 decompose / L98 else iframe |

### 阻塞项 ❌（本次计划核心解决）

#### 问题1：TypeScript 类型检查错误（死代码引用不存在的 API）

**根因**：v2 计划步骤4 创建 `bom-safety.ts` 时覆盖了一个预先存在的同名文件，但旧文件的消费者（4 个文件）未被同步更新。经 Grep 验证，这 4 个消费者**全部是死代码**（从未被任何模板引用、函数从未被调用）：

| 文件 | 错误引用 | 是否被使用 |
|------|---------|-----------|
| `stores/bomSafety.ts` | 导入 `ApprovalRequest`/`StagingReport`/`RiskRule` 类型（不存在） | ❌ 仅被下面3个死代码引用 |
| `composables/useBomStudio.ts` L19 | 导入 `bomSafetyAPI`（大写 I，应为 `bomSafetyApi`） | ❌ 仅 `saveBOMWithSafety` 用，该函数从未被调用 |
| `composables/useBomStudio.ts` L173-254 `saveBOMWithSafety` | 调 `openSession`/`applyEdit`/`validateSession`/`createBackup`/`pushStaging`/`approvalRequest`（后端从未实现这些方法） | ❌ 仅导出，无调用方 |
| `views/bom/components/ApprovalChainDialog.vue` | 导入 `bomSafetyAPI`/`ApprovalRequest`，调 `approvalStatus`/`approvalStep`/`commit`（不存在） | ❌ Grep 确认无模板引用 |
| `views/bom/components/SandboxPreviewDialog.vue` | 导入 `bomSafetyAPI`/`StagingReport`，调 `stagingReport`/`approvalRequest`/`rollback`（不存在） | ❌ Grep 确认无模板引用 |

**决策**：删除死代码，而非修复其 API 调用。理由：
1. 后端 `bom_safety_handler.go` 实现的是简化设计（sandbox session + scope password + backup + approval queue），从未实现旧设计（8层防护链 staging schema）
2. 这 4 个文件从未工作过，修复无意义
3. v2 计划步骤9 本就计划新建安全 UI 组件，新组件直接用正确的 `bomSafetyApi`

#### 问题2：iframe 死代码残留

`bom-studio-v4.html` 不存在（v2 已确认），但 iframe 相关代码仍残留在 3 个文件中：

| 文件 | 残留代码 |
|------|---------|
| `BomStudioShell.vue` | L10-24 iframe props + L37 iframe-load emit + L57-59 onIframeRef + L98-109 iframe 元素 |
| `BomStudioView.vue` | L25-43 BomStudioShell iframe props/events + L168-174 useBomStudio iframe 解构 + L330-346 onWindowMessage + L464-466 setFrameRef + L470 setupMessageListener + L473 setTheme + L490 cleanup |
| `composables/useBomStudio.ts` | L56 frameRef + L61 iframeKey + L90-110 studioPath/iframeSrc + L113-118 sendToFrame + L120-143 selectBom/setScope/setTheme/setToken/requestSave（仅 sendToFrame）+ L256-305 多个 sendToFrame 方法 + L603-637 onIframeLoad + L640-773 handleMessage + L775-781 setupMessageListener/cleanup |

#### 问题3：关系图视图重复

BomStudioView 有两个关系图入口：
- `relation-graph` 模式 → `BomRelationshipGraph.vue`（SVG 自绘，调 `bomVisualAPI`，旧组件）
- `relation` 模式 → `BomStudioShell` → `RelationGraphView.vue`（G6，读 store，新组件）

功能重叠，应统一到 G6 版本。

#### 问题4：安全 UI 组件未创建

v2 计划步骤9 的 3 个组件（ScopePasswordModal/SandboxIndicator/ApprovalQueue）尚未创建，BOM 编辑无法走安全写回管线。

---

## 二、实施步骤

### 阶段 A：清理死代码（消除 TS 阻塞）

#### 步骤 1：删除死代码文件

**删除**（3 个文件）：
- `frontend-vue/src/stores/bomSafety.ts`
- `frontend-vue/src/views/bom/components/ApprovalChainDialog.vue`
- `frontend-vue/src/views/bom/components/SandboxPreviewDialog.vue`

> 验证：Grep `useBomSafetyStore|ApprovalChainDialog|SandboxPreviewDialog` 确认无其他引用。

#### 步骤 2：清理 useBomStudio.ts 死代码

**文件**：`frontend-vue/src/composables/useBomStudio.ts`

**删除**：
- L6 `import { useBomSafetyStore } from '@/stores/bomSafety'`
- L19 `import { bomSafetyAPI } from '@/api/bom-safety'`
- L146-147 `const draftStore = ... / const safetyStore = ...`
- L149-254 `SafetySaveResult` 接口 + `saveBOMWithSafety` 函数（整个块）
- L877 导出列表中的 `saveBOMWithSafety`

**保留**（项目树/拆解/物料/锁状态等真实功能）：
- L7-17 物料 API 导入
- L18 `import { bomScopeAPI } from '@/api/bom-scope'`
- L83-87 项目树状态
- L454-586 项目树/拆解方法（loadProjectOptions/switchProject/refreshProjectTree/decomposeProjectToBatch/decomposeBatchToProduct/initProjectContext）
- L364-452 物料分类/最近/收藏/搜索方法

**验证**：`npx vue-tsc --noEmit` 不再报 `bomSafetyAPI`/`ApprovalRequest`/`StagingReport`/`RiskRule` 相关错误。

---

### 阶段 B：移除 iframe 死代码

#### 步骤 3：清理 useBomStudio.ts 的 iframe 通信代码

**文件**：`frontend-vue/src/composables/useBomStudio.ts`

**删除**（iframe 专用，bom-studio-v4.html 不存在，全部死代码）：
- L59 `frameRef` ref
- L64 `iframeKey` ref
- L90-98 `studioPath` / `envPath` / `studioBasePath`（仅 iframeSrc 用）
- L100-110 `iframeSrc` computed
- L113-118 `sendToFrame` 函数
- L120-126 `selectBom`（仅 sendToFrame）→ **改为空操作或删除**
- L128-131 `setScope`（仅 sendToFrame）→ **改为仅更新 store**
- L133-135 `setTheme`（仅 sendToFrame）→ **删除**
- L137-139 `setToken`（仅 sendToFrame）→ **删除**
- L141-143 `requestSave`（仅 sendToFrame）→ **删除**
- L256-262 `refreshStudio`/`loadData`（仅 sendToFrame）→ **删除**
- L264-270 `switchVersion`（iframeKey++）→ **删除**
- L272-284 `switchScope` → **简化为仅 `bomStore.setScope(s)` + 同步 currentScope**
- L287-305 `undo`/`redo`/`getLock`/`requestItems`/`resolveConflict`（仅 sendToFrame）→ **删除**
- L312-328 `sendContext`（仅 sendToFrame）→ **删除**
- L330-343 `loadContext` → **简化为仅 `loadAllMeta()`**
- L359-361 `refreshMaterials`（仅 sendToFrame）→ **删除**
- L364-417 `loadCategories`/`loadRecents`/`loadFavorites` 中的 `sendToFrame` 调用行 → **删除该行，保留 API 调用**
- L487-495 `switchProject` 中的 `sendToFrame` 调用 → **删除**
- L537/L565 `decomposeProjectToBatch`/`decomposeBatchToProduct` 中的 `selectBom(...)` 调用 → **删除（store.selectBOM 已在 L534/L561 调用）**
- L603-637 `onIframeLoad` → **删除**
- L640-773 `handleMessage` → **删除**
- L775-781 `setupMessageListener`/`cleanup` → **删除**
- L783-793 自动保存防抖 watch（调 sendToFrame）→ **删除**
- L817-835 onMounted 中的 `sendContext()` 和 `sendToFrame({type:'bom-studio:context-changed'})` → **删除**
- L837-843 onBeforeUnmount 中的 `cleanup()` → **删除**
- L845-920 返回对象中的 iframe 相关项：`frameRef`/`iframeKey`/`studioPath`/`iframeSrc`/`sendToFrame`/`selectBom`/`setScope`/`setTheme`/`setToken`/`requestSave`/`refreshStudio`/`loadData`/`sendContext`/`switchVersion`/`undo`/`redo`/`getLock`/`requestItems`/`resolveConflict`/`clearConflict`/`pollLockVersion`/`stopPollLockVersion`/`onIframeLoad`/`refreshMaterials`/`setupMessageListener`/`cleanup`

**保留返回**：`loading`/`dirty`/`currentScope`/`currentVersion`/`lockVersion`/`localLockVersion`/`lockState`/`undoCount`/`redoCount`/`conflictPayload`/`recentMaterials`/`favoriteMaterials`/`materialCategories`/`currentContext`/`metaLoading`/`metaError`/`loadContext`/`switchScope`/`notifyMaterialSelect`/`notifyNodeSelect`/`loadCategories`/`loadRecents`/`loadFavorites`/`loadAllMeta`/`addRecent`/`toggleFavorite`/`searchMaterialList`/`projectOptions`/`projectBOMTree`/`projectBOMTreeLoading`/`projectBOMTreeError`/`currentProjectId`/`loadProjectOptions`/`switchProject`/`refreshProjectTree`/`decomposeProjectToBatch`/`decomposeBatchToProduct`/`initProjectContext`

#### 步骤 4：清理 BomStudioShell.vue 的 iframe

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioShell.vue`

**删除**：
- L13-17 props 中的 `iframeSrc`/`iframeKey`/`frameRefSetter`
- L18-24 withDefaults 中的 `iframeSrc:''`/`iframeKey:0`/`frameRefSetter:()=>{}`
- L37 emit 中的 `'iframe-load': []`
- L57-59 `onIframeRef` 函数
- L99-109 模板中的 `<iframe>` 元素

**替换** L98-109 的 `v-else` iframe 分支为：
```vue
<div v-else class="canvas-placeholder">
  <NEmpty description="该视图模式暂未实现，请切换到关系图或拆解图" />
</div>
```

**新增 import**：`import { NEmpty } from 'naive-ui'`

**删除 CSS**：L162-167 `.studio-iframe` 样式

#### 步骤 5：清理 BomStudioView.vue 的 iframe + 重复视图

**文件**：`frontend-vue/src/views/production/BomStudioView.vue`

**删除模板**：
- L9-15 `BomRelationshipGraph` 分支（`relation-graph` 模式，与 Shell 的 RelationGraphView 重复）
- L18-22 `BomExplodedView3D` 分支（保留，3D 拆解图是独立功能）→ **实际保留此分支**
- L25-43 BomStudioShell 上的 `:iframe-src`/`:iframe-key`/`:frame-ref-setter`/`@iframe-load`
- L52-65 跨项目提醒弹窗（依赖 iframe `bom-studio:bom-loaded` 消息，iframe 删除后失效）
- L330-346 `onWindowMessage` 函数 + L472 `window.addEventListener('message', onWindowMessage)` + L492 `removeEventListener`

**删除 import**：
- L131 `import BomRelationshipGraph from '@/views/bom/components/BomRelationshipGraph.vue'`
- L128 `import type { GraphNode } from '@/api/bom-visual'`（仅 BomRelationshipGraph 用）
- （保留 L132 `BomExplodedView3D`、L133 `EmptyStateWithSeed`、L130 `BomStudioShell`、L129 `OperationPasswordDialog`）

**删除 useBomStudio 解构**（L168-174）中的：
- `frameRef`/`iframeKey`/`iframeSrc`/`setTheme`/`selectBom`/`setScope`/`switchScope`/`onIframeLoad`/`setupMessageListener`/`cleanup`/`requestSave`/`undo`/`redo`
- **保留**：`loading`/`dirty`/`currentProjectId`/`switchProject`/`decomposeProjectToBatch`/`decomposeBatchToProduct`/`initProjectContext`

**删除函数**：
- L248-256 `onGraphNodeSelect`（BomRelationshipGraph 已删除）
- L264-272 `onShellSelectBom`（仅调 setScope/selectBom，已删除）→ **简化为仅 `store.selectBOM` 已由 Shell 处理，此函数可删**
- L278-280 `onShellSave`（requestSave 已删除）
- L282-299 `onShellValidate` → **保留（调 bomScopeAPI.validateBOM）**
- L301-307 `onShellUndo`/`onShellRedo`（undo/redo 已删除）
- L320-328 `fixCrossProject`（跨项目提醒已删除）
- L464-466 `setFrameRef` 函数

**删除 onMounted 中**：
- L470 `setupMessageListener()`
- L472 `window.addEventListener('message', onWindowMessage)`
- L473-474 themeObserver（setTheme 已删除）
- L219/L482 `selectBom(...)` 调用（已删除，store.selectBOM 已在 L218/L481 处理）

**删除 onBeforeUnmount 中**：
- L490 `cleanup()`
- L489 themeObserver 断开
- L492 `removeEventListener('message', onWindowMessage)`

**简化 watch**（L495-500）：删除 `selectBom(bid, pid)` 调用，仅保留项目切换逻辑。

**删除 BomStudioShell 事件绑定**：`@iframe-load="onIframeLoad"`（L42）

#### 步骤 6：更新 BomStudioToolbar.vue

**文件**：`frontend-vue/src/views/bom/components/studio/BomStudioToolbar.vue`

**修改 viewOptions**（L40-50）：
- 删除 `{ label: '🔗 关系图(iframe)', value: 'relation' }` 的 `(iframe)` 后缀 → 改为 `'🔗 关系图'`
- 删除 `{ label: '⚙️ 拆解图(iframe)', value: 'decompose' }` 的 `(iframe)` 后缀 → 改为 `'⚙️ 拆解图'`
- 删除 `{ label: '🎯 关系图·Vue', value: 'relation-graph' }`（与 relation 重复，BomRelationshipGraph 已删）

---

### 阶段 C：安全 UI 组件（新建）

#### 步骤 7：新建 ScopePasswordModal.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue`

**功能**：
- NModal 弹窗，绑定 `store.scopePasswordModal.visible`
- 根据 `store.scopePasswordModal.action` 显示标题（commit/rollback/approve/set_password）
- 首次写操作前调 `bomSafetyApi.getScopePasswordStatus(scope, refId)`，未设置 → 引导设置密码
- 表单：scope（只读）、refId（只读）、密码（NInput type=password）、确认密码（仅 set_password 模式）
- 提交：
  - set_password 模式 → `bomSafetyApi.setScopePassword(scope, refId, pwd, opPwd)`
  - 其他模式 → `bomSafetyApi.verifyScopePassword(scope, refId, pwd)` 校验通过后触发原操作
- 校验：两次密码一致 + 至少 4 位
- 成功后 `store.closeScopePasswordModal()`，emit `verified(password)` 给调用方

**API 调用**：`import { bomSafetyApi } from '@/api/bom-safety'`

#### 步骤 8：新建 SandboxIndicator.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue`

**功能**：
- NTag 徽章显示沙箱状态：idle=默认灰 / editing=橙 / committing=蓝 / discarded=灰 / committed=绿
- 操作按钮组：
  - idle → 「进入编辑」按钮 → `store.enterSandbox(store.currentBomId, store.scope)`（需 currentBomId）
  - editing → 「提交」按钮 → `store.requestScopePassword('commit')` + 「丢弃」按钮（NPopconfirm）→ `store.discardSandbox()`
  - committing → 禁用按钮 + loading
  - committed/discarded → 「重新编辑」按钮 → 重置为 idle
- 显示当前 sessionId 前 8 位（tooltip）

**集成**：在 `BomStudioToolbar.vue` 的 `toolbar-spacer` 前插入 `<SandboxIndicator />`

#### 步骤 9：新建 ApprovalQueue.vue

**文件（新建）**：`frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue`

**功能**：
- NTab 面板，显示待审批列表
- `onMounted` 调 `bomSafetyApi.listApprovals({ status: 'pending', page: 1, page_size: 50 })`
- 列表项：BOM 编号 + 操作类型 + 申请人 + 提交时间
- 操作按钮：
  - 「批准」→ 弹 NInput 输入评论 → `store.requestScopePassword('approve')` → ScopePasswordModal 验证后 → `bomSafetyApi.approveRequest(id, comment, scopePwd)`
  - 「拒绝」→ 弹 NInput 输入原因（必填）→ `bomSafetyApi.rejectRequest(id, reason)`
- 刷新按钮：重新加载列表
- 空状态：NEmpty "暂无待审批请求"

**集成**：在 `BomStudioLeftPanel.vue` 底部新增 NTab "审批队列"，内容为 `<ApprovalQueue />`

#### 步骤 10：集成安全 UI

**文件①**：`BomStudioToolbar.vue`
- import SandboxIndicator
- 在 `toolbar-spacer`（L128）前插入 `<SandboxIndicator />`

**文件②**：`BomStudioLeftPanel.vue`
- import ApprovalQueue + NTabs/NTabPane
- 在 `bom-left-panel` 底部新增：
```vue
<NTabs type="line" size="small" style="flex-shrink:0">
  <NTabPane name="tree" tab="BOM 树"> <!-- 现有 ul.bom-tree --> </NTabPane>
  <NTabPane name="approvals" tab="审批队列">
    <ApprovalQueue />
  </NTabPane>
</NTabs>
```

**文件③**：`BomStudioView.vue`
- import ScopePasswordModal
- 在模板末尾（OperationPasswordDialog 后）插入 `<ScopePasswordModal @verified="onScopePasswordVerified" />`
- `onScopePasswordVerified` 根据 `store.scopePasswordModal.action` 分发：
  - commit → `store.commitSandbox(pwd)`
  - rollback → `store.rollbackOperation(store.lastOperationId, pwd)`
  - approve → 由 ApprovalQueue 处理
  - set_password → 仅关闭弹窗

---

### 阶段 D：端到端验证

#### 步骤 11：编译与类型检查

1. **后端编译**：`cd backend-go; go build ./...` → 无错误
2. **前端类型检查**：`cd frontend-vue; npx vue-tsc --noEmit` → 无错误
3. **前端构建**：`cd frontend-vue; npm run build` → 无错误

#### 步骤 12：功能验证（浏览器实测）

启动前后端开发服务器，在浏览器中验证：

1. **数据联动**：
   - 选择项目 → 关系图（G6 dagre TB）显示项目→批次→产品三级 BOM，节点可点击切换
   - 点击 BOM 节点 → 拆解图（G6 dagre LR）加载物料项树，节点显示成本
   - 拆解操作 → 弹窗输入操作密码 → 创建子 BOM + 继承关系 → 关系图自动刷新
2. **安全写回管线**：
   - 进入编辑 → 沙箱会话创建（SandboxIndicator 显示 editing）
   - 修改物料项 → 提交 → ScopePasswordModal 验证作用域密码 → 主库更新
   - 丢弃编辑 → 沙箱会话销毁，主库无变更
   - 审批队列 → 批准/拒绝操作正常
3. **无 iframe 残留**：
   - Grep `BomStudioView.vue|useBomStudio.ts|BomStudioShell.vue` 无 `iframe`/`postMessage`/`sendToFrame`
   - 浏览器 Network 面板无 `bom-studio-v4.html` 请求
4. **响应式**：桌面(≥1280) / 笔记本(1024-1279) / 平板(768-1023) / 手机(<768) 四档布局正常

---

## 三、文件变更清单

### 删除文件（3 个）
| 文件 | 原因 |
|------|------|
| `frontend-vue/src/stores/bomSafety.ts` | 死代码，引用不存在的类型 |
| `frontend-vue/src/views/bom/components/ApprovalChainDialog.vue` | 死代码，引用不存在的 API |
| `frontend-vue/src/views/bom/components/SandboxPreviewDialog.vue` | 死代码，引用不存在的 API |

### 新建文件（3 个）
| 文件 | 阶段 |
|------|------|
| `frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue` | C 步骤7 |
| `frontend-vue/src/views/bom/components/studio/components/SandboxIndicator.vue` | C 步骤8 |
| `frontend-vue/src/views/bom/components/studio/components/ApprovalQueue.vue` | C 步骤9 |

### 修改文件（5 个）
| 文件 | 阶段 | 修改内容 |
|------|------|---------|
| `frontend-vue/src/composables/useBomStudio.ts` | A+B | 删除 saveBOMWithSafety + 删除全部 iframe/postMessage 代码 |
| `frontend-vue/src/views/bom/components/studio/BomStudioShell.vue` | B | 删除 iframe props/emit/元素，替换为 NEmpty 占位 |
| `frontend-vue/src/views/production/BomStudioView.vue` | B+C | 删除 iframe 绑定 + BomRelationshipGraph 重复视图 + 集成 ScopePasswordModal |
| `frontend-vue/src/views/bom/components/studio/BomStudioToolbar.vue` | B+C | 清理视图选项 + 集成 SandboxIndicator |
| `frontend-vue/src/views/bom/components/studio/BomStudioLeftPanel.vue` | C | 新增审批队列 tab |

---

## 四、执行顺序与依赖

```
步骤1 (删死代码) ─→ 步骤2 (清useBomStudio死代码) ─→ TS阻塞消除
                                                        │
步骤3 (清useBomStudio iframe) ──→ 步骤4 (清Shell iframe) ──→ 步骤5 (清View iframe+重复视图) ──→ 步骤6 (清Toolbar)
                                                                                                    │
                                                                                                    ├─→ 步骤7 (ScopePasswordModal)
                                                                                                    ├─→ 步骤8 (SandboxIndicator)
                                                                                                    └─→ 步骤9 (ApprovalQueue)
                                                                                                              │
                                                                                                              └─→ 步骤10 (集成)
                                                                                                                        │
                                                                                                                        └─→ 步骤11 (编译验证) ─→ 步骤12 (浏览器验证)
```

**关键依赖**：
- 步骤1-2 必须先完成（消除 TS 错误，否则后续编译失败）
- 步骤3-6 可连续执行（iframe 清理，相互独立）
- 步骤7-9 可并行（三个新组件独立）
- 步骤10 依赖步骤7-9（集成已创建的组件）
- 步骤11-12 依赖全部完成

---

## 五、假设与决策

| # | 决策 | 理由 |
|---|------|------|
| 1 | 删除 bomSafety.ts store + ApprovalChainDialog + SandboxPreviewDialog | Grep 确认全部死代码，引用后端从未实现的 8 层防护链 API |
| 2 | 删除 useBomStudio.ts 的 saveBOMWithSafety 函数 | 仅导出从未被调用，引用不存在的 API |
| 3 | 删除 useBomStudio.ts 全部 iframe/postMessage 代码 | bom-studio-v4.html 不存在，全部死代码；store 已接管项目树/拆解状态 |
| 4 | 删除 BomStudioView 的 BomRelationshipGraph 分支 | 与 Shell 的 RelationGraphView（G6）功能重复，统一到 G6 版本 |
| 5 | 保留 BomExplodedView3D 分支 | 3D 拆解图是独立功能，非关系图重复 |
| 6 | 保留 EmptyStateWithSeed | 空库引导播种，非生产路径硬编码 demo 数据 |
| 7 | switchScope 简化为仅更新 store | iframe 删除后无需 sendToFrame，store.selectBOM 已处理选中态 |
| 8 | 新建 ScopePasswordModal 用 bomSafetyApi（小写 i） | 匹配后端实际实现，非旧设计的 8 层链 |
| 9 | SandboxIndicator 放 Toolbar 的 spacer 前 | 紧邻操作按钮，编辑状态显眼 |
| 10 | ApprovalQueue 放 LeftPanel 的 NTab | 不占额外空间，与 BOM 树切换查看 |

---

## 六、风险与回滚

- **useBomStudio 大幅删减可能遗漏调用方**：步骤3 删除大量函数，若 BomStudioView 仍引用已删函数会编译失败。缓解：步骤5 同步清理 BomStudioView 的解构和调用，步骤11 类型检查兜底。
- **BomRelationshipGraph 删除后 viewMode='relation-graph' 无组件**：步骤6 同步删除 Toolbar 的 `relation-graph` 选项。若用户 localStorage 缓存了该 viewMode，store 默认值为 `canvas2d`，fallback 到 NEmpty 占位。
- **安全 UI 组件 API 调用失败**：步骤12 浏览器实测时若 sandbox/approval API 报错，检查后端路由是否注册（router.go L639-655 已确认）+ 数据库表是否存在（bom_sandbox_sessions/bom_scope_passwords/bom_operation_backups/bom_approval_requests）。
- **G6 v5 API 差异**：RelationGraphView/DecomposeView 已在 v2 完成 G6 集成，本次不改动；若运行时报错，检查 G6 版本是否为 5.1.1。

---

## 七、完成标准

1. `go build ./...` 通过
2. `npx vue-tsc --noEmit` 无错误（含本次工作相关的所有错误消除）
3. `npm run build` 通过
4. Grep `iframe|postMessage|sendToFrame` 在 BomStudioView/useBomStudio/BomStudioShell 中无残留
5. Grep `useBomSafetyStore|ApprovalChainDialog|SandboxPreviewDialog|bomSafetyAPI|saveBOMWithSafety` 无残留
6. 浏览器实测：关系图/拆解图 G6 渲染正常，节点可交互
7. 浏览器实测：安全写回管线（进入编辑→提交→密码验证→主库更新）端到端通过
8. 四档响应式布局正常
