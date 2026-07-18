# BOM 模型库 + 3D 编辑器 升级 — 续执行计划（v3）

> **背景**：v2 计划（[bom-model-library-phase1-v2.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-model-library-phase1-v2.md)）已完成 Phase 1 后端主体（DB、GORM、适配器、CRUD Handler、路由），但前端部分（Phase 2-4）未启动，且 Phase 1.8 单元测试也未编写。本计划承接剩余工作。

---

## 一、当前状态盘点（基于代码扫描）

| 阶段 | 模块 | 状态 | 备注 |
|------|------|------|------|
| 1.1 | `000058_model_library_schema.up.sql` | ✅ 完成 | 5 张表已建 |
| 1.2 | `backend-go/internal/model/model_asset.go` | ✅ 完成 | ModelAsset/ModelFile/ModelVersion/ModelTag/BOMItemModel |
| 1.3 | `NewModelAssetID()` in `types.go:73-` | ✅ 完成 | MDL-YYYY-XXXX 格式 |
| 1.4 | `service/model_source/` (adapter/local_adapter/adapter_factory) | ✅ 完成 | 含 LocalAdapter 扫描 storage/model_library/ |
| 1.5 | `model_asset_handler.go` | ✅ 完成 | List/Get/Create/Update/Delete/UploadVersion/Download/Preview/SearchSources/HealthSources |
| 1.6 | `bom_item_model_handler.go` | ✅ 完成 | Get/Bind/Unbind/ListByBOM |
| 1.7 | `router.go` 模型库子组 | ✅ 完成 | `RequireModule("model-library")` + `RequireOperationPassword` |
| **1.8** | **单元测试** | ❌ **未做** | `model_asset_handler_test.go` 缺失 |
| 2.x | **前端 ModelLibraryView + 6 个组件** | ❌ **未做** | 整页缺失 |
| 2.3 | `stores/modelAssets.ts` / `stores/bomItemModel.ts` | ❌ **未做** | 缺失 |
| 2.4 | `api/model-assets.ts` | ❌ **未做** | 缺失 |
| 3.1 | `ModelEditor3DView.vue` 工具栏扩展 | ❌ **未做** | 当前只有 颜色/平移/旋转/缩放 |
| 3.2 | `useModelEditMode` / `useModelHistory` / `useMaterialEditor` | ❌ **未做** | 缺失 |
| 3.3 | `three/ModelEditor3D.ts` / `three/FormatConverters.ts` | ❌ **未做** | 缺失 |
| 4.x | BOM ↔ 模型库 ↔ 3D 双向联动 | ❌ **未做** | 右栏 "模型资产" tab 缺失，buildSceneFromBOM 仍走硬编码 |

**结论**：剩余工作量约 3-3.5 人周（Phase 1.8 半天 + Phase 2 一周 + Phase 3 一周 + Phase 4 一周）。

---

## 二、总体目标

| 验收维度 | 标准 |
|---------|------|
| 模型上传 | 拖拽 GLB/GLTF/OBJ/FBX/STEP/IGES → 200MB 内成功入库，SHA-256 去重 |
| 模型编辑 | 选中网格后能改 metalness/roughness/emissive/opacity/颜色 |
| 模型替换 | 3D 场景内点 "替换" → 选模型库资产 → 热替换且 transform 保留 |
| 联动 BOM | 物料节点 → 模型库资产 → 3D 场景，反向亦然 |
| 二次密码 | 创建/上传/绑定/解绑均触发二次密码 |
| HMR | store 改动不丢状态 |

---

## 三、Phase 1.8：后端单元测试（约 0.5 人天）

### 1.8.1 新建 [model_asset_handler_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/model_asset_handler_test.go)

参考 [health_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/health_test.go) 风格：

- **`TestModelAssetHandler_List_Normal`**
  - 构造 in-memory SQLite + AutoMigrate
  - 预置 3 条 ModelAsset
  - GET `/api/v1/model-assets` → 200 + list 长度=3 + total=3

- **`TestModelAssetHandler_Get_NotFound`**
  - GET `/api/v1/model-assets/{random-uuid}` → 404

- **`TestModelAssetHandler_Create_RequiresPassword`**
  - 不带 `X-Operation-Password` → 401/403
  - 带正确密码 → 200 + asset_no 非空

- **`TestModelAssetHandler_Create_FormatNotAllowed`**
  - 上传 `.exe` → 400 "不支持的格式"

- **`TestModelAssetHandler_Delete_HasBinding_Conflict`**
  - 预置 1 个 binding (is_active=true)
  - DELETE → 409 "有 N 个活跃绑定"

- **`TestModelAssetHandler_Delete_Ok`**
  - 无 binding
  - DELETE → 200 + `{"deleted":true}`

- **`TestModelAssetHandler_Dedup_SHA256`**
  - 同一字节流两次 POST
  - 第二次不创建新 `model_files`，仅 `ref_count + 1`

- **`TestModelAssetHandler_Update_IncrementsLockVersion`**
  - GET 当前 `lock_version=N`
  - PUT → 200 + 再次 GET 时 `lock_version=N+1`

### 1.8.2 关键引用

- `model.NewModelAssetID(ctx, db)` — 必须能在测试中正确生成
- `paramModelID` / `paramModelIDNamed` helper 来自 `handler/common.go`（已存在）
- SQLite 内存模式：`"file::memory:?cache=shared"` + `multiStatements=true`
- AutoMigrate：`db.AutoMigrate(&model.ModelAsset{}, &model.ModelFile{}, &model.ModelVersion{}, &model.ModelTag{}, &model.BOMItemModel{})`

**验收**：`go test ./internal/api/handler/ -run ModelAsset -v` 全绿。

---

## 四、Phase 2：前端模型库管理页（约 1 人周）

### 2.1 路由

**修改** [frontend-vue/src/router/index.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/router/index.ts)：
- 在 `bom-studio` 旁加 `bom-studio/model-library`（或独立顶级菜单 `model-library`）
- `meta: { title: '模型库', requiresAuth: true, icon: 'cube' }`

### 2.2 API 客户端

**新建** [frontend-vue/src/api/model-assets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/model-assets.ts)：
- 风格对齐 [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts)
- 导出 `modelAssetsAPI`：
  - `list(params: {keyword?, category?, industry?, manufacturer?, status?, page?, page_size?})`
  - `get(id)`
  - `create(formData, onUploadProgress?)` — `withOpPwd` 包装
  - `update(id, body, pwd)`
  - `delete(id, pwd)`
  - `uploadVersion(id, formData, pwd)`
  - `fileUrl(id, version?)` → `${API_BASE}/model-assets/${id}/file?v=${version}`
  - `previewUrl(id)`
  - `searchSources({source, query})`
  - `listSources()`
- 写操作（create/update/delete/uploadVersion/bind/unbind）走 `withOpPwd(scopePassword)` helper
- 标准 `{code, data, message}` 响应格式（参照项目记忆："standard format should remain fully returned"）

### 2.3 Pinia Stores

**新建** [frontend-vue/src/stores/modelAssets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/modelAssets.ts)：

```ts
state: {
  list: ModelAsset[]
  total: number
  page, pageSize
  currentAsset: ModelAsset | null
  currentFiles: ModelFile[]
  currentVersions: ModelVersion[]
  filters: { keyword, category, industry, manufacturer, status, source_type }
  loading, error
  sources: SourceInfo[]
}
actions: {
  fetchList(), fetchDetail(id), createAsset(form), updateAsset(id, body),
  deleteAsset(id), uploadVersion(id, form), searchAcrossSources(payload),
  fetchSources(), reset()
}
```

- **必须** `export const useModelAssetsStore = defineStore('modelAssets', () => { ... })` + `acceptHMRUpdate(useModelAssetsStore, import.meta.hot)` 导出（参照 [bomStudio](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomStudio.ts) 范本）

**新建** [frontend-vue/src/stores/bomItemModel.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomItemModel.ts)：

```ts
state: {
  bindingMap: Map<string, BomItemModelBinding>  // key: bom_item_id
  assetMap: Map<string, ModelAsset>             // key: model_asset_id
  loading, error
}
actions: {
  fetchBinding(itemId), bind(itemId, payload), unbind(itemId),
  fetchAllBindings(bomId), updateTransform(itemId, p, r, s),
  clearBindings()
}
```

### 2.4 主页面 [ModelLibraryView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/ModelLibraryView.vue)

布局：
```
┌─ NLayout ────────────────────────────────────────┐
│  Sider(280px)              │  Content             │
│  <ModelAssetFilters>       │  Toolbar             │
│    行业 NSelect            │   [搜索框][+上传]    │
│    类别 NSelect            │  NGrid 卡片(响应式)   │
│    厂家 NSelect            │   <ModelAssetCard>   │
│    状态 NCheckbox          │  NPagination         │
│    [重置][应用]            │                      │
└──────────────────────────────────────────────────┘
```

- 使用 CSS Grid + Flexbox，**禁用 iframe**
- 断点：≥1200px 4列，≥900px 3列，≥600px 2列，<600px 1列
- 上传/详情/替换 全部用 NModal 弹出

### 2.5 6 个子组件

**新建**（统一放 [frontend-vue/src/views/bom/components/studio/components/](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/) 下）：

1. **ModelAssetCard.vue** — 缩略图(192×128) + 资产编号(tag) + 名称 + 厂家 + 版本号 + 操作 [详情][绑定]
   - hover 浮窗显示完整 spec_params（解决"单行截断"问题）
2. **ModelAssetDetail.vue** — NDrawer 右侧 480px
   - NDescriptions (用 NDescriptionsItem) 显示元数据
   - ModelPreview3D 占 320×240
   - NTimeline 版本历史
3. **ModelAssetFilters.vue** — 行业/类别/厂家/状态 + NInput 搜索 + [应用][重置] 按钮
4. **ModelUploadDialog.vue** — NUpload (custom-request) + NForm (name/category/industry/manufacturer/model_no/spec_params/tags) + 提交触发二次密码
5. **ModelReplaceDialog.vue** — NDataTable 显示可用模型资产 + 搜索 + 选中触发 bind
6. **ModelPreview3D.vue** — 复用 `useThreeEngine` 只读单网格

### 2.6 二次密码

- 复用 [ScopePasswordModal.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ScopePasswordModal.vue)
- 业务侧：uploadDialog 提交 → 弹窗 → 回调拿到 pwd → 调 `withOpPwd(pwd)` 写后端

**Phase 2 验收**：
- 浏览器能浏览/筛选/分页模型库
- 拖拽 GLB/GLTF/OBJ/FBX/STEP 成功上传（200MB 内），列表实时刷新
- 详情面板 3D 预览可旋转/缩放/全屏
- 删除触发二次密码弹窗
- HMR 正常（修改 store 不会丢状态）

---

## 五、Phase 3：3D 编辑器深度编辑（约 1 人周）

### 3.1 工具栏扩展

**修改** [ModelEditor3DView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue)：

在现有 toolbar 后追加 4 段：

```
[选择] [顶点] [面] [边]   ← 选择模式 NButtonGroup 互斥
[材质]                    ← 弹 NModal 4 个 NSlider
[替换模型]                ← 弹 ModelReplaceDialog
[↶] [↷] [快照]           ← undo/redo/snapshot
```

- 保持现有 `[平移][旋转][缩放]` 段位置不变
- 新增 `editMode` 状态切换互斥

### 3.2 三个 Composables

**新建** [frontend-vue/src/composables/useModelEditMode.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelEditMode.ts)：

```ts
state: {
  mode: 'object' | 'vertex' | 'face' | 'edge'
  selectedMesh: THREE.Mesh | null
  selectedIndices: Set<number>
}
methods: {
  setMode(m), onPointerClick(event, camera), highlight(), clearSelection()
}
```

- 切换 mode 时重新计算 `Raycaster.intersectObject` 的 second pass
- vertex：命中 `BufferGeometry.attributes.position` 最近点
- face：命中 `BufferGeometry.index` 三角形
- edge：取命中 face 的边，靠近 hitPoint 的两条边

**新建** [frontend-vue/src/composables/useModelHistory.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelHistory.ts)：

```ts
state: {
  past: Snapshot[]   // [{ transforms, colors, materialOverrides, timestamp }]
  future: Snapshot[]
  maxSize = 30
}
methods: {
  push(snapshot), undo(): Snapshot|null, redo(): Snapshot|null, canUndo, canRedo
}
```

- 纯内存栈，不写后端（避免与 PersistedSceneState 重复）
- 30 步够用

**新建** [frontend-vue/src/composables/useMaterialEditor.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useMaterialEditor.ts)：

```ts
state: {
  metalness, roughness, emissive, opacity, color
}
methods: {
  attach(material: THREE.MeshStandardMaterial), apply(state), onChange(cb)
}
```

- 4 个 NSlider 双向绑定，change 时 push 到 useModelHistory
- 只支持 MeshStandardMaterial（已覆盖大部分导入模型）

### 3.3 3D 工具模块

**新建** [frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts)：

- 封装顶点/面/边选择逻辑（消费 useModelEditMode 的 Raycaster 结果）
- `applyMaterial(materialOverrides: MaterialOverrides): void` — 整 mesh 应用
- `replaceModel(newUrl: string, preserveTransform: boolean): Promise<void>`：
  ```ts
  1. 保存 oldGroup.position/rotation/scale
  2. 销毁 oldGroup（dispose geometry/material，遍历子节点）
  3. await FormatConverters.loadGLB(newUrl)
  4. addToScene(newGroup)
  5. 如果 preserveTransform，恢复 transform 并 Box3 normalize
  ```
- 用 `useTransformControls.getAllTransformStates` 复用 transform 状态

**新建** [frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts)：

- `loadGLB(url): Promise<THREE.Group>` — GLTFLoader + DRACOLoader
- `loadOBJ(url): Promise<THREE.Group>` — `three/examples/jsm/loaders/OBJLoader`
- `loadFBX(url): Promise<THREE.Group>` — `three/examples/jsm/loaders/FBXLoader`
- `loadGLTF(url): Promise<THREE.Group>` — GLTFLoader（JSON+bin）
- `loadSTEP/IGES(url): Promise<THREE.Group>` — 调用后端 `POST /api/v1/model-sources/convert?format=glb`（Phase 1 留 TODO 端点，501 时抛错并提示用户用 GLB）

### 3.4 Three.js r169 注意事项（来自项目记忆）

- TransformControls：`tc.getHelper()` 拿 Object3D 根节点 `scene.add()`
- 销毁时手动 `disconnect()` + traverse helper 释放 geometry/material
- 切勿直接 `scene.add(transformControls)`（r169 不再继承 Object3D）

**Phase 3 验收**：
- 切换 vertex/face/edge 模式，鼠标命中后高亮可视化
- 材质滑块实时改变选中网格外观
- Undo/Redo 30 步可回退
- "替换模型"打开 ModelReplaceDialog → 选后热替换，transform 保留
- 持久化到后端正常往返

---

## 六、Phase 4：BOM ↔ 模型库 ↔ 3D 双向联动（约 1 人周）

### 4.1 BOM → 3D（buildSceneFromBOM 改造）

**修改** [ModelEditor3DView.vue:336-342](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue#L336-L342)：

```ts
import { useBomItemModelStore } from '@/stores/bomItemModel'
import { modelAssetsAPI } from '@/api/model-assets'

const bimStore = useBomItemModelStore()

// 在 onMounted + watch(currentBomId) 时：
await bimStore.fetchAllBindings(store.currentBomId)

// buildSceneFromBOM 内：
for (const nodeData of layoutNodes) {
  const binding = bimStore.bindingMap.get(nodeData.node.id)
  let entry: MeshEntry
  if (binding) {
    const url = modelAssetsAPI.fileUrl(binding.model_asset_id) + `?v=${binding.version}`
    entry = createNodeMesh(nodeData.node, { modelUrl: url, dark, showLabel: showLabels.value })
    if (binding.position?.length === 3) entry.group.position.fromArray(binding.position)
    if (binding.rotation?.length === 3) entry.group.rotation.fromArray(binding.rotation)
    if (binding.scale?.length === 3) entry.group.scale.fromArray(binding.scale)
  } else {
    entry = createNodeMesh(nodeData.node, { dark, showLabel: showLabels.value })
  }
  // 原有 layout
}
```

### 4.2 3D → BOM（Right Panel "模型资产" tab）

**修改** [BomStudioRightPanel.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioRightPanel.vue)：

在现有 `<NTabs>` 加 `<NTabPane name="model" tab="模型资产">`：

- 监听 `store.selectedItemId`
- 显示当前 binding：`<ModelAssetCard>` 缩略 + 资产编号 + 厂家 + 版本
- 按钮：
  - `[从模型库选择]` → 打开 ModelReplaceDialog（无 binding 时显示）
  - `[替换]` → 打开 ModelReplaceDialog
  - `[解绑]` → 二次密码弹窗 → 调 `bimStore.unbind(itemId)` → 3D 场景回退到程序化几何
- 未绑定：`<NEmpty>` + [从模型库选择]

### 4.3 模型库 → BOM（ModelAssetCard 按钮）

**修改** [ModelAssetCard.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelAssetCard.vue)：

- 添加 "应用到当前 BOM 节点" 按钮
- 仅当 `bomStudio.selectedItemId` 存在时显示
- 调 `bimStore.bind(selectedItemId, { model_asset_id: asset.id, version: asset.current_version })`
- 成功后 emit `bound` 事件，父级 toast

### 4.4 联动触发时机

| 触发 | 动作 |
|------|------|
| `bomStudio.currentBomId` 变化 | `bimStore.fetchAllBindings(bomId)` |
| 选中 3D 节点 | `bomStudio.selectedItemId` 更新 → 右栏自动切到 model tab |
| 用户改 transform | `bimStore.updateTransform(itemId, t, r, s)` 防抖 1.2s |
| 解绑 | 3D 场景回退到 `BomMeshFactory` 程序化几何（保留 `buildSceneFromBOM` else 分支） |

**Phase 4 验收**：
- BOM 节点点"从模型库选择"→ 立即在 3D 场景热替换
- 3D 改 transform → 重新加载 → transform 保持
- 解绑后回退到程序化几何，不报红
- 二次密码弹窗在 bind/unbind/updateTransform 时正确触发

---

## 七、关键文件清单

### 新建（后端）
- [model_asset_handler_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/model_asset_handler_test.go) — Phase 1.8

### 新建（前端）
- [api/model-assets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/model-assets.ts) — Phase 2.4
- [stores/modelAssets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/modelAssets.ts) — Phase 2.3
- [stores/bomItemModel.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomItemModel.ts) — Phase 2.3 / 4.2
- [ModelLibraryView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/ModelLibraryView.vue) — Phase 2.4
- [components/ModelAssetCard.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelAssetCard.vue) — Phase 2.5
- [components/ModelAssetDetail.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelAssetDetail.vue) — Phase 2.5
- [components/ModelAssetFilters.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelAssetFilters.vue) — Phase 2.5
- [components/ModelUploadDialog.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelUploadDialog.vue) — Phase 2.5
- [components/ModelReplaceDialog.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelReplaceDialog.vue) — Phase 2.5
- [components/ModelPreview3D.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelPreview3D.vue) — Phase 2.5
- [composables/useModelEditMode.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelEditMode.ts) — Phase 3.2
- [composables/useModelHistory.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelHistory.ts) — Phase 3.2
- [composables/useMaterialEditor.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useMaterialEditor.ts) — Phase 3.2
- [three/ModelEditor3D.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts) — Phase 3.3
- [three/FormatConverters.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts) — Phase 3.3

### 修改（前端）
- [router/index.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/router/index.ts) — Phase 2.1
- [ModelEditor3DView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue) — Phase 3.1 / 4.1
- [BomStudioRightPanel.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioRightPanel.vue) — Phase 4.2
- [BomStudioShell.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioShell.vue) — （如需）追加 ModelLibraryView 懒加载

---

## 八、复用与约束

**复用**：
- `docsvc.Upload` + `storage.Backend`（已完成）
- `c.FormFile + c.PostForm` + `c.DataFromReader`（已完成）
- `middleware.RequireOperationPassword`（已完成）
- `defineAsyncComponent` + 视图数组（BomStudioShell.vue:28-72 范本）
- `useThreeEngine.screenToWorld`（useThreeEngine.ts:45-486 已暴露）
- `useTransformControls.selectAndAttach/setMode/getAllTransformStates`
- `BomMeshFactory.modelUrl`（BomMeshFactory.ts:1874-1910 已有 GLB 归一化）
- `PersistedSceneState`（ModelEditor3DView.vue:441-451 持久化通道）
- `bomScopeAPI.save3DEditorState`（已存在）
- `ScopePasswordModal`（已存在，二次密码弹窗）

**约束**（来自项目记忆）：
- 不使用 iframe → CSS Grid + Flexbox 响应式
- BOM 数据必须从数据库读，不写硬编码
- 数字保留两位小数
- `acceptHMRUpdate` 必加
- Three.js r169：`tc.getHelper()` 替代 `tc` 直接 add
- Naive UI 用 `<NDescriptionsItem>` 不用 `<NDescriptions.Item>`
- 写操作触发二次密码：模型资产 CRUD、BOM 物料绑定/解绑、上传
- 写操作后端响应走标准 `{code, data, message}`，前端**不**解包 data
- Vite HMR 不更新 Pinia store 复杂方法时需重启 Vite 或强制刷新

---

## 九、风险与缓解

| 风险 | 缓解 |
|------|------|
| 大 GLB 拖慢浏览器 | 200MB 上限 + 浏览器缓存（`?v=${version}` 强制失效） |
| TransformControls 多选行为异常 | Phase 3 仅单选，多选放 Phase 5 |
| LocalAdapter 扫描大目录慢 | 启动建 meta.json 索引，增量更新 |
| 二次密码误伤正常浏览 | 默认只对写操作启用，GET 全程免密码 |
| GLB 与 BOM 节点坐标系不一致 | 已有 `BomMeshFactory.ts:1896-1903` 归一化逻辑，binding 流程复用 |
| HMR 后 useThreeEngine 重复创建 | 严格 dispose() 模式（useThreeEngine.ts:91） |
| STEP 文件 50-200MB 解析卡顿 | Phase 4 后端异步转换（OCCT 子进程），前端不解析；TODO 留端点 |
| Naive UI 描述列表崩溃 | 用 `<NDescriptionsItem>` 显式 import |
| 短前缀 ID 越界 | NewModelAssetID 已用 MDL-YYYY-XXXX 20字符内 |
| 联动时 modelUrl 旧缓存 | fileUrl 加 `?v=${version}` query 强制失效 |

---

## 十、阶段执行顺序与里程碑

| 阶段 | 工作量 | 验收 | 依赖 |
|------|--------|------|------|
| **1.8** | 0.5 人天 | go test 全绿 | 已完成 Phase 1.1-1.7 |
| **2.1-2.2** | 0.5 人天 | 路由 + API 客户端 | 1.8 |
| **2.3-2.5** | 1.0 人天 | 页面 + 6 组件 + store | 2.1-2.2 |
| **2 联调** | 0.5 人天 | 上传/下载/筛选跑通 | 2.5 |
| **3.1-3.2** | 1.0 人天 | 工具栏 + 3 个 composable | 2 联调 |
| **3.3** | 0.5 人天 | ModelEditor3D + FormatConverters | 3.1-3.2 |
| **3 联调** | 0.5 人天 | 顶点/面/边选择 + 材质 + undo/redo | 3.3 |
| **4.1-4.4** | 1.0 人天 | 三方向联动 | 3 联调 |

**总计约 5.5 人天 ≈ 1.2 人周**（如一人做）；两人并行可压缩到 0.7 人周。

---

## 十一、Assumptions & Decisions

1. **测试框架**：复用现有 Go testing + Gin test mode，不引入 testify。SQLite in-memory + AutoMigrate，UUID 用 `model.NewUUID()`。
2. **3D 格式优先级**：GLB > GLTF > OBJ > FBX；STEP/IGES Phase 4 留 TODO 端点，Phase 4 末提供基本端点（直接返 501 + 错误信息）。
3. **文件去重**：按 `checksum_sha256 + format` 去重；多 asset 引用同一物理文件时仅 `model_files` 一份记录。
4. **大文件**：单文件硬上限 200MB，Phase 4 不做分片。
5. **预览图**：用户上传时手动选 PNG，Phase 2 不自动生成。
6. **状态机**：`model_assets.status` ∈ {draft, active, deprecated, archived}，参照 `custom_templates` 范本。
7. **电力行业元数据**：`spec_params` JSON 包含额定电压/电流/容量/IP 等级等关键参数，便于筛选和联动。
8. **3D 编辑深度**：选中几何对象后，材质修改作用于整个 `MeshStandardMaterial`；顶点级编辑只支持"显示选中 + 整体平移"（不做单顶点拉扯，避免复杂度爆炸）。
9. **联动不写 3D 场景到 BOM**：transform 持久化到 `bom_item_models`，不修改 BOM 行结构。
10. **历史快照**：`useModelHistory` 暂存内存，不写后端（30 步够用，避免与 `PersistedSceneState` 重复）。
11. **响应格式**：后端返回 `{code, data, message}`，前端 axios 拦截器不解包 data（参照项目记忆）。
12. **二次密码弹窗复用**：直接用现有 `ScopePasswordModal`，不新建。

---

## 十二、端到端验证脚本（每个 Phase 后跑一遍）

1. **后端单元测试**：`cd backend-go && go test ./internal/api/handler/ -run ModelAsset -v`
2. **后端启动**：`cd backend-go && go run cmd/server/main.go` → 看到 `[GIN-debug] Listening and serving HTTP on :8080`
3. **数据库迁移**：`migrate -path database/migrations -database "$DB_URL" up` → 检查 5 张表存在
4. **健康检查**：`curl http://localhost:8080/healthz`
5. **上传测试**：
   ```bash
   curl -X POST http://localhost:8080/api/v1/model-assets \
     -H "Authorization: Bearer $TOKEN" \
     -H "X-Operation-Password: $PWD" \
     -F "file=@test.glb" \
     -F "name=测试变压器" \
     -F "category=transformer" \
     -F "industry=power" \
     -F "manufacturer=特变电工"
   ```
6. **前端启动**：`cd frontend-vue && npm run dev` → 浏览器打开 `http://localhost:5173/bom-studio/model-library`
7. **联动测试**：
   - 上传一个电力行业 GLB
   - 在 `/bom-studio/tree` 选一个物料节点
   - 右栏切到"模型资产" tab → 点"从模型库选择" → 选刚才上传的 → 3D 视图切到 model-editor，模型已替换
   - 移动/旋转/缩放 → 刷新页面 → transform 保持

### 性能基准
- 列表接口 1000 条数据，p95 < 200ms
- GLB 加载（10MB）p95 < 1.5s
- 3D 场景 100 个节点，60FPS 持续

---

## 十三、开始执行

执行顺序：Phase 1.8 → Phase 2.1 → Phase 2.2 → Phase 2.3-2.5 → Phase 2 联调 → Phase 3 → Phase 4。

每完成一个 Phase：
- 更新本计划文件标注 [DONE]
- 跑对应的验收脚本
- 提交一个独立 git commit
