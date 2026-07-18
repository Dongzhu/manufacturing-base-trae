# BOM 模型库 + 3D 编辑器升级 — 实施计划（v2）

## Context

BOM Studio 当前的 3D 部件**全部由 `BomMeshFactory.ts:167-235, 280-1585` 用 `switch case` 硬编码**出 box/sphere/cylinder 组合占位符（按 `name/code` 关键词猜测分类）。电力行业真实部件（变压器、GIS、汇控柜、开关柜等）的形态/材质/装配关系完全无法表达。

**核心问题**：
1. 部件库/组件库缺失 — 业务侧无法上传真实工业模型
2. 3D 编辑器只能编辑程序化几何，导入模型没有编辑通道
3. BOM 物料与 3D 模型**无关联关系**（靠关键词猜测分类）
4. 3D 编辑器只有"颜色"修改，缺材质属性（metalness/roughness/emissive）、顶点/面/边级编辑、撤销重做
5. 行业级 STEP/IGES/CAD 格式无解析路径

**目标**：建立"模型库"作为可管理资产池；BOM 物料可绑定/替换/编辑模型；3D 编辑器支持 GLB/GLTF/OBJ/FBX 多格式导入 + 顶点/面/边/材质级编辑 + 撤销重做；第三方平台（TraceParts/3DContentCentral）以适配器方式可插拔接入。

**用户已确认关键决策**：
- 数据来源 = 适配层 + 本地默认实现
- 3D 格式 = GLB/GLTF + OBJ/FBX + STEP/IGES/CAD
- 编辑深度 = 中度专业（顶点/面/边选择 + 材质 + 变换快照）
- 联动 = BOM↔模型库↔3D **双向**

---

## 当前状态分析

| 模块 | 现状 | 缺口 |
|------|------|------|
| 数据库 | 最新迁移 `000057`（乐观锁），无 model_assets 任何表 | 5 张新表 |
| 后端 model | `bom_v2.go`/`documents.go` 有 GORM 风格范本；`types.go` 提供 `NewID/NewUUID` | 无 `model_asset.go` |
| 后端 handler | `files.go:24-101` 是文件上传模板；`production.go` 接管 BOM；`tmplsvc`/`RequireModule` 模式成熟 | 无 model_asset_handler |
| 后端 service | `storage.Backend`（`backend.go`）已抽象本地/MinIO；`docsvc.Upload`（`service.go:37-72`）走 storage | 无 model_source 适配层 |
| 路由 | `sensitive` 子组（`router.go:586-587`）已用 `RequireOperationPassword`；`tmpl` 子组（`:302-321`）已用 `RequireModule` | 无 model-assets 子组 |
| 前端 3D | `BomMeshFactory.ts:1874` `modelUrl` 已支持 GLB 加载（`preloadModel` + `Box3` 归一化） | 无 OBJ/FBX 加载器、无顶点选择 |
| 前端 3D View | `ModelEditor3DView.vue` 有 `buildSceneFromBOM`（`:336-342`）、`useTransformControls`、`useWebXR` | 无选择模式/材质/undo-redo |
| 前端 API | `bom-scope.ts` 风格成熟（`request.get/post/put/delete` + `withOpPwd`） | 无 `model-assets.ts` |
| 前端 store | `bomStudio` 已有 `acceptHMRUpdate` 范本 | 无 `modelAssets`/`bomItemModel` |
| 前端 view | `BomStudioShell.vue:28-72` 用 `defineAsyncComponent` 懒加载视图 | 无 `ModelLibraryView` |
| 前端右栏 | `BomStudioRightPanel.vue` 已有 `<NTabPane>` 标签结构 | 无"模型资产"标签 |

**可复用点**（不重写）：
- `docsvc.Upload`（`service.go:37-72`）+ `storage.Backend`
- `c.FormFile + c.PostForm`（`files.go:30-42`）
- `c.DataFromReader`（`files.go:100`）
- `middleware.RequireOperationPassword`（`router.go:587`）
- `BomMeshFactory.modelUrl` 路径（`BomMeshFactory.ts:1874-1910`）
- `useThreeEngine.screenToWorld` / `useTransformControls.getAllTransformStates`
- `PersistedSceneState`（`ModelEditor3DView.vue:441`）+ `scheduleSaveToBackend`
- `defineAsyncComponent` 视图懒加载 + `acceptHMRUpdate` store 范本

---

## 总体架构

```
┌──────────── 前端 Vue 3 ────────────┐
│  BomStudioShell ─ viewMode 切换    │
│    ├─ ModelLibraryView（新页面）    │
│    ├─ ModelEditor3DView（扩展）      │
│    └─ BomStudioRightPanel（+model tab）│
│                                     │
│  Pinia: bomStudio + workContext     │
│         + modelAssets（新）          │
│         + bomItemModel（新）         │
│                                     │
│  three.js r169                      │
│    + GLTFLoader / OBJLoader / FBX   │
│    + TransformControls (tc.getHelper)│
│    + ModelEditor3D.ts（新）         │
└────────────────────────────────────┘
                  │ HTTP
┌──────────── Go 后端 ───────────────┐
│  /api/v1/model-assets  CRUD        │
│  /api/v1/bom-items/:id/model 绑定   │
│  /api/v1/model-sources/search 适配器│
│                                     │
│  handler: model_asset_handler       │
│           bom_item_model_handler    │
│  service: model_source.SourceAdapter│
│           ├─ LocalAdapter（默认）    │
│           └─ TraceParts/3DCC（可插拔）│
│  复用: storage.Service,             │
│       middleware.RequireOperationPassword│
└────────────────────────────────────┘
                  │ GORM
┌──────────── 数据库 ────────────────┐
│  model_assets    (主表+元数据)      │
│  model_files     (多版本+去重)      │
│  model_versions  (版本快照)         │
│  model_tags      (标签字典)         │
│  bom_item_models (BOM 关联表)       │
└────────────────────────────────────┘
```

---

## Phase 1：基础设施（数据库 + 后端 + 适配层）

### 1.1 数据库迁移（Phase 1.1）

**新建** [database/migrations/000058_model_library_schema.up.sql](file:///d:/dev/manufacturing-base-trae/database/migrations/000058_model_library_schema.up.sql)：
- 5 张表：`model_assets`、`model_files`、`model_versions`、`model_tags`、`bom_item_models`
- 关键字段：
  - `model_assets`: `id VARCHAR(36) PK`, `asset_no VARCHAR(30) UNIQUE`（MDL-YYYY-XXXX）, `name`, `category`, `industry`, `manufacturer`, `model_no`, `spec_params JSON`（电力参数：额定电压/电流/容量/IP 等级）, `source_type`, `current_version`, `status`, `tags JSON`, `lock_version INT DEFAULT 0`
  - `model_files`: `id`, `asset_id FK`, `version`, `format`（glb/gltf/obj/fbx/step/iges/stp/igs/cad）, `storage_path`, `file_size`, `checksum_sha256 CHAR(64)`（去重键）
  - `model_versions`: `id`, `asset_id FK`, `version`, `change_note`, `file_id`, `created_by`, `created_at`
  - `model_tags`: `id`, `name VARCHAR(50) UNIQUE`, `category`, `description`
  - `bom_item_models`: `id`, `bom_item_id VARCHAR(20) FK`, `model_asset_id`, `version`, `position JSON`（[x,y,z]）, `rotation JSON`, `scale JSON`, `material_overrides JSON`, `is_active BOOLEAN DEFAULT TRUE`, UNIQUE `(bom_item_id, is_active)`
- 索引：`category+industry`、`manufacturer`、`status`、`checksum_sha256`、`is_active`

**新建** [database/migrations/000058_model_library_schema.down.sql](file:///d:/dev/manufacturing-base-trae/database/migrations/000058_model_library_schema.down.sql) — 按逆序 DROP 5 表。

### 1.2 GORM 模型（Phase 1.2）

**新建** [backend-go/internal/model/model_asset.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/model_asset.go)：
- 5 个 struct：`ModelAsset`、`ModelFile`、`ModelVersion`、`ModelTag`、`BOMItemModel`
- 全部带 `TableName()` 方法（参照 [bom_v2.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/bom_v2.go#L1-L50) 风格）
- 关系：`ModelAsset.HasMany ModelFiles/ModelVersions`、`BOMItemModel.BelongsTo ModelAsset`
- 字段 `lock_version INT gorm:"default:0"` 与 `000057` 迁移保持一致

### 1.3 业务 ID 生成器（Phase 1.3）

**修改** [backend-go/internal/model/types.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/types.go)：
- 追加 `func NewModelAssetID() ID` 返回 `MDL-YYYY-XXXX` 格式（20 字符内，避免短前缀越界）
- 实现思路：`time.Now().Format("2006") + "-" + 4 位序列号`；序列号由数据库计数表（参照 `docno` 包模式）

### 1.4 适配层（Phase 1.4）

**新建** [backend-go/internal/service/model_source/](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/model_source/) 目录：
- `adapter.go` — 定义 `SourceAdapter` interface：
  ```go
  type SourceAdapter interface {
      Name() string
      Search(ctx context.Context, q SearchQuery) ([]SearchResult, error)
      Import(ctx context.Context, ref SearchResult) (*ImportedModel, error)
      GetMetadata(ctx context.Context, sourceID string) (*ModelMetadata, error)
      HealthCheck(ctx context.Context) error
  }
  ```
- `local_adapter.go` — 默认实现：扫描 `storage/model_library/` 目录，读取 `meta.json` sidecar
- `adapter_factory.go` — `Register/Get/ListNames` 工厂，启动时把 `local` 注册为默认

### 1.5 CRUD Handler（Phase 1.5）

**新建** [backend-go/internal/api/handler/model_asset_handler.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/model_asset_handler.go)，完全照搬 [files.go:24-101](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/files.go#L24-L101) 模式：

| 方法 | 路由 | 鉴权 |
|------|------|------|
| `List` | `GET /api/v1/model-assets` | 普通 |
| `Get` | `GET /api/v1/model-assets/:id` | 普通 |
| `Create` | `POST /api/v1/model-assets` (multipart) | **二次密码** |
| `Update` | `PUT /api/v1/model-assets/:id` | **二次密码** |
| `Delete` | `DELETE /api/v1/model-assets/:id` | **二次密码** |
| `UploadVersion` | `POST /api/v1/model-assets/:id/versions` | **二次密码** |
| `DownloadFile` | `GET /api/v1/model-assets/:id/file` | 普通 |
| `Preview` | `GET /api/v1/model-assets/:id/preview` | 普通 |
| `SearchSources` | `POST /api/v1/model-sources/search` | 普通 |
| `ListSources` | `GET /api/v1/model-sources` | 普通 |

**关键点**：
- `multipart` 解析：`c.FormFile("file")` + `c.PostForm("name")` + `c.PostForm("category")`...
- 文件大小硬限 **200MB**（`http.MaxBytesReader`）
- 允许格式白名单：`.glb .gltf .obj .fbx .step .stp .iges .igs`
- 计算 SHA-256 用于去重（`crypto/sha256`）
- 写库走 `tx.Begin()` 事务，先 `model_files` 再 `model_assets`（参照 [documents/service.go:37-72](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/document/service.go#L37-L72)）

### 1.6 BOM 联动 Handler（Phase 1.6）

**新建** [backend-go/internal/api/handler/bom_item_model_handler.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_item_model_handler.go)：
- `GET /api/v1/bom-items/:itemId/model` — 获取当前 binding
- `PUT /api/v1/bom-items/:itemId/model` — 绑定（**二次密码**）：body 含 `model_asset_id`、`version`、`position`、`rotation`、`scale`、`material_overrides`
- `DELETE /api/v1/bom-items/:itemId/model` — 解绑（**二次密码**）

### 1.7 路由注册（Phase 1.7）

**修改** [backend-go/internal/api/router/router.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go)：

在 `r.POST("/files/upload"...)`（`:297` 附近）后追加：
```go
// 模型库
mdl := authed.Group("/model-assets")
mdl.Use(middleware.RequireModule(authSvc, "model-library"))
{
    mdl.GET("", modelAssetH.List)
    mdl.GET("/:id", modelAssetH.Get)
    mdl.GET("/:id/file", modelAssetH.DownloadFile)
    mdl.GET("/:id/preview", modelAssetH.Preview)

    // 写操作进 sensitive 子组
    mdlAuth := authed.Group("/model-assets")
    mdlAuth.Use(middleware.RequireOperationPassword(authSvc, deps.DB))
    {
        mdlAuth.POST("", modelAssetH.Create)
        mdlAuth.PUT("/:id", modelAssetH.Update)
        mdlAuth.DELETE("/:id", modelAssetH.Delete)
        mdlAuth.POST("/:id/versions", modelAssetH.UploadVersion)
    }
}
// 适配器搜索（普通）
authed.POST("/model-sources/search", modelAssetH.SearchSources)
authed.GET("/model-sources", modelAssetH.ListSources)
// BOM 物料绑定
bim := authed.Group("/bom-items/:itemId/model")
bim.GET("", bomItemModelH.Get)
bim.Use(middleware.RequireOperationPassword(authSvc, deps.DB))
bim.PUT("", bomItemModelH.Bind)
bim.DELETE("", bomItemModelH.Unbind)
```

### 1.8 单元测试（Phase 1.8）

**新建** [backend-go/internal/api/handler/model_asset_handler_test.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/model_asset_handler_test.go)：
- 覆盖 `List/Get/Create/Delete`
- 用 `testfixtures` 或 sqlmock 模拟 DB
- 验证：上传同 SHA256 文件不重复存储、二次密码缺失时返回 401、删除返回 200

**Phase 1 验收**：
- `go test ./internal/api/handler/ -run ModelAsset` 通过
- `curl POST /api/v1/model-assets -F file=@test.glb` 返回 200 + asset_no
- 数据库迁移可双向回滚
- 重复上传同 SHA256 → 第二次仅创建新 version 引用，不存盘

---

## Phase 2：前端模型库管理页面

### 2.1 路由

**修改** [frontend-vue/src/router/index.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/router/index.ts)：
- 添加 `bom-studio/model-library` 路由（参照现有 `bom-studio` 路由结构）
- `meta: { title: '模型库', requiresAuth: true }`

### 2.2 页面结构

**新建** [ModelLibraryView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/ModelLibraryView.vue) — 主页面：
- `NLayout + NLayoutSider(260px) + NLayoutContent`
- 侧栏：`<ModelAssetFilters>`（行业/类别/厂家/标签）
- 主区：工具栏（搜索框 + 上传按钮）+ `<NGrid>` 卡片网格 + `<NPagination>`
- 卡片用 `<ModelAssetCard>`（缩略图+名称+规格+版本号）
- 弹窗：`<ModelAssetDetail>`（元数据 + `<ModelPreview3D>` + 版本历史）、`<ModelUploadDialog>`（拖拽 + 元数据表单）、`<ModelReplaceDialog>`

**新建** 6 个 components（[components/](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/)）：
- `ModelAssetCard.vue` — 缩略图 + 资产编号 + 名称 + 厂家 + 版本
- `ModelAssetDetail.vue` — NDescriptions 显示元数据 + ModelPreview3D + 版本时间线
- `ModelAssetFilters.vue` — NSelect 行业/类别/厂家 + NCheckbox 标签
- `ModelUploadDialog.vue` — NUpload（custom-request）+ 表单 + 二次密码弹窗
- `ModelReplaceDialog.vue` — 模型选择器（按 BomItem 上下文筛选）
- `ModelPreview3D.vue` — 复用 `useThreeEngine`，只读，单网格

### 2.3 Pinia Store

**新建** [frontend-vue/src/stores/modelAssets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/modelAssets.ts)：
- state: `list, total, currentAsset, filters, pagination, loading, error, sources`
- actions: `fetchList, fetchDetail, createAsset, updateAsset, deleteAsset, uploadVersion, searchAcrossSources, fetchFileBlobUrl`
- 必须包含 `acceptHMRUpdate(store)` 导出（参照 `bomStudio`）

**新建** [frontend-vue/src/stores/bomItemModel.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomItemModel.ts)：
- state: `bindingMap: Map<string, BomItemModelBinding>`
- actions: `fetchBinding(itemId), bind(itemId, payload), unbind(itemId), fetchAllBindings(bomId)`

### 2.4 API Client

**新建** [frontend-vue/src/api/model-assets.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/model-assets.ts)：
- 风格对齐 [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts)
- `export const modelAssetsAPI` 暴露 `list/get/create/update/delete/uploadVersion/searchSources/fileUrl(id)`
- 写操作带 `withOpPwd(scopePassword)` helper
- `fileUrl(id)` 返回 `${API_BASE}/model-assets/${id}/file`

**Phase 2 验收**：
- 浏览器能浏览/筛选/分页模型库
- 拖拽 GLB/GLTF/OBJ 上传成功，列表实时刷新
- 详情面板 3D 预览可旋转/缩放
- 删除触发二次密码弹窗
- HMR 正常（修改 store 不会丢状态）

---

## Phase 3：3D 编辑器深度编辑

### 3.1 工具栏扩展

**修改** [ModelEditor3DView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue)：
- 在现有 `view-toolbar` 后追加 3 个新工具区段：
  - **选择模式**：`[选择] [顶点] [面] [边]`（互斥 NButtonGroup）
  - **材质编辑**：`[材质]` 弹窗（`NModal` + `NSlider` × 4：metalness/roughness/emissive/opacity）
  - **替换模型**：`[替换模型]` 打开 `ModelReplaceDialog`
  - **历史**：`[↶] [↷]` undo/redo + `[快照]`
- 保持现有 `[平移] [旋转] [缩放]` 段位置不变

### 3.2 新增 Composables

**新建** [frontend-vue/src/composables/useModelEditMode.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelEditMode.ts)：
- 状态：`mode: 'object'|'vertex'|'face'|'edge'`, `selectedIndices: Set<number>`, `selectedMesh: THREE.Mesh|null`
- 切换 mode 时重新计算 `Raycaster.intersectObject` 的 second pass

**新建** [frontend-vue/src/composables/useModelHistory.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useModelHistory.ts)：
- 栈结构：`{ transforms, colors, materialOverrides, timestamp }`
- `push(snapshot), undo(): Snapshot|null, redo(): Snapshot|null, canUndo, canRedo`
- maxSize=30

**新建** [frontend-vue/src/composables/useMaterialEditor.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useMaterialEditor.ts)：
- 包装 `MeshStandardMaterial` 的 `metalness/roughness/emissive/opacity` 滑块双向绑定
- emit `change` → 触发 useModelHistory.push

### 3.3 新增 3D 工具模块

**新建** [frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts)：
- 封装顶点/面/边选择（`Raycaster` 命中 `BufferGeometry.attributes.position`）
- `applyMaterial(materialOverrides): void`
- `replaceModel(newUrl, preserveTransform: boolean): Promise<void>` — 销毁旧网格，加载新网格，复用 `useTransformControls.getAllTransformStates`

**新建** [frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts)：
- `loadGLB(url): Promise<THREE.Group>`
- `loadOBJ(url): Promise<THREE.Group>`（用 `three/examples/jsm/loaders/OBJLoader`）
- `loadFBX(url): Promise<THREE.Group>`（用 `three/examples/jsm/loaders/FBXLoader`）
- STEP/IGES：调用后端 `POST /api/v1/model-sources/convert?format=glb`（Phase 1 留 TODO，501 时前端走 GLB-only fallback）

### 3.4 复用要点

- `useThreeEngine.screenToWorld`（`useThreeEngine.ts:45-486`）已暴露 Raycaster 结果 → 直接传入选择逻辑
- `useTransformControls` 已有 `selectAndAttach / setMode / getAllTransformStates` → undo/redo 复用
- `PersistedSceneState`（`ModelEditor3DView.vue:441-451`）保留向后兼容；新增 `editMode, materials, vertexModifications` 字段
- 模型替换后调用 `scheduleSaveToBackend(300)` 走原有持久化通道

**Phase 3 验收**：
- 切换顶点/面/边选择模式，鼠标命中后高亮可视化
- 材质滑块实时改变选中网格外观
- Undo/Redo 30 步可回退
- "替换模型"打开 `ModelReplaceDialog` → 选后热替换，transform 保留
- 持久化到后端正常往返

---

## Phase 4：BOM ↔ 模型库 ↔ 3D 双向联动

### 4.1 数据库

复用 Phase 1 的 `bom_item_models` 表。

### 4.2 前端 Pinia Store

**新建** [frontend-vue/src/stores/bomItemModel.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/bomItemModel.ts)（Phase 2 已建）：
- `fetchAllBindings(bomId)` 批量拉取
- `bindingMap.get(itemId)` O(1) 查询

### 4.3 三方向联动

**BOM → 3D**（修改 [ModelEditor3DView.vue:336-342](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue#L336-L342)）：
```ts
for (const nodeData of layoutNodes) {
  const binding = bomItemModelStore.bindingMap.get(nodeData.node.id)
  let entry: MeshEntry
  if (binding) {
    const modelUrl = modelAssetsAPI.fileUrl(binding.model_asset_id) + `?v=${binding.version}`
    entry = createNodeMesh(nodeData.node, { modelUrl, dark, showLabel: showLabels.value })
    // 恢复 binding 中的 transform
    if (binding.position) entry.group.position.fromArray(binding.position)
    if (binding.rotation) entry.group.rotation.fromArray(binding.rotation)
    if (binding.scale) entry.group.scale.fromArray(binding.scale)
  } else {
    entry = createNodeMesh(nodeData.node, { dark, showLabel: showLabels.value })
  }
  // ... 原有 layout
}
```

**3D → BOM**（修改 [BomStudioRightPanel.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioRightPanel.vue)）：
- 在现有 `<NTabs>` 加 `<NTabPane name="model" tab="模型资产">`（参照已有 `props/cost/relation/rec/export` 模式）
- 显示当前选中物料的 binding：`<ModelAssetCard>` 缩略 + 资产编号 + 厂家 + 版本
- 按钮：[替换]（开 `ModelReplaceDialog`） + [解绑]（开二次密码弹窗）
- 未绑定：`<NEmpty>` + [从模型库选择] 按钮

**模型库 → BOM**（修改 [ModelAssetCard.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/components/ModelAssetCard.vue)）：
- 添加 "应用到当前 BOM 节点" 按钮（仅在 `bomStudio.selectedItemId` 存在时显示）
- 调 `bomItemModelStore.bind(selectedItemId, { model_asset_id: asset.id, version: asset.current_version })`
- 成功后 emit `bound` 事件，父级 toast

### 4.4 联动触发时机

| 触发 | 动作 |
|------|------|
| `bomStudio.currentBomId` 变化 | `bomItemModelStore.fetchAllBindings(bomId)` |
| 选中 3D 节点 | `bomStudio.selectedItemId` 更新 → 右栏自动切到"模型资产" tab |
| 用户改 transform | `bomItemModelStore.updateTransform(itemId, t, r, s)` 防抖 1.2s |
| 解绑 | 3D 场景回退到 `BomMeshFactory` 程序化几何（保留 `buildSceneFromBOM` else 分支） |

**Phase 4 验收**：
- BOM 节点点"从模型库选择"→ 立即在 3D 场景热替换
- 3D 改 transform → 重新加载 → transform 保持
- 解绑后回退到程序化几何，不报红
- 二次密码弹窗在 bind/unbind/updateTransform 时正确触发

---

## 关键文件清单

### 新建（后端）
- `database/migrations/000058_model_library_schema.up.sql` + `.down.sql`
- `backend-go/internal/model/model_asset.go`
- `backend-go/internal/service/model_source/adapter.go`
- `backend-go/internal/service/model_source/local_adapter.go`
- `backend-go/internal/service/model_source/adapter_factory.go`
- `backend-go/internal/api/handler/model_asset_handler.go`
- `backend-go/internal/api/handler/bom_item_model_handler.go`
- `backend-go/internal/api/handler/model_asset_handler_test.go`

### 修改（后端）
- [backend-go/internal/model/types.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/types.go) — 追加 `NewModelAssetID()`
- [backend-go/internal/api/router/router.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/router/router.go) — 追加 model-assets 子组 + bom-items/:itemId/model 子组

### 新建（前端）
- `frontend-vue/src/api/model-assets.ts`
- `frontend-vue/src/stores/modelAssets.ts`
- `frontend-vue/src/stores/bomItemModel.ts`
- `frontend-vue/src/views/bom/components/studio/ModelLibraryView.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelAssetCard.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelAssetDetail.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelAssetFilters.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelUploadDialog.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelReplaceDialog.vue`
- `frontend-vue/src/views/bom/components/studio/components/ModelPreview3D.vue`
- `frontend-vue/src/composables/useModelEditMode.ts`
- `frontend-vue/src/composables/useModelHistory.ts`
- `frontend-vue/src/composables/useMaterialEditor.ts`
- `frontend-vue/src/views/bom/components/studio/three/ModelEditor3D.ts`
- `frontend-vue/src/views/bom/components/studio/three/FormatConverters.ts`

### 修改（前端）
- `frontend-vue/src/router/index.ts` — 追加 `model-library` 路由
- [ModelEditor3DView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue) — 工具栏 + 替换按钮 + buildSceneFromBOM 优先用 binding + editMode 状态
- [BomStudioRightPanel.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioRightPanel.vue) — 新增"模型资产" tab
- [BomStudioShell.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/studio/BomStudioShell.vue) — （如需）追加 `ModelLibraryView` 懒加载

---

## 复用与约束

**复用**（不重写）：
- `docsvc.Upload`（`service.go:37-72`） — 走 storage 抽象
- `c.FormFile + c.PostForm`（`files.go:30-42`） — multipart 解析
- `c.DataFromReader`（`files.go:100`） — 文件下载
- `middleware.RequireOperationPassword`（`router.go:587`） — 二次防篡改
- `defineAsyncComponent` + 视图数组（`BomStudioShell.vue:28-72`） — 视图懒加载
- `useThreeEngine`（`useThreeEngine.ts:45`） — `screenToWorld` 等
- `useTransformControls` — `selectAndAttach/setMode/getAllTransformStates`
- `BomMeshFactory.modelUrl`（`BomMeshFactory.ts:1874`） — GLB 加载 + Box3 归一化
- `PersistedSceneState`（`ModelEditor3DView.vue:441`） — 场景持久化通道
- `bomScopeAPI.save3DEditorState` — 写后端
- `storage.Service` — MinIO/本地后端
- `authSvc + RequireModule` — 模块权限

**约束**（来自项目记忆，必须遵守）：
- 不使用 iframe → 全部 CSS Grid + Flexbox 响应式
- BOM 数据必须从数据库读，不写硬编码
- 数字保留两位小数（电力行业精度）
- `acceptHMRUpdate` 必加
- Three.js r169：`tc.getHelper()` 替代 `tc` 直接 add
- Naive UI 用 `<NDescriptionsItem>` 不用 `<NDescriptions.Item>`
- 写操作触发二次密码：模型资产 CRUD、BOM 物料绑定/解绑、上传
- BOM 数据联动：模型库修改 → 立即同步到 3D 视图

---

## 风险与缓解

| 风险 | 缓解 |
|------|------|
| 大 GLB 拖慢浏览器 | 200MB 上限 + CDN + 浏览器缓存（`?v=${version}` 强制失效） |
| TransformControls 多选行为异常 | Phase 3 仅单选，多选放 Phase 5 |
| LocalAdapter 扫描大目录慢 | 启动建 meta.json 索引，增量更新 |
| 二次密码误伤正常浏览 | 默认只对写操作启用，GET 全程免密码 |
| GLB 与 BOM 节点坐标系不一致 | 已有 `BomMeshFactory.ts:1896-1903` 归一化逻辑，binding 流程复用 |
| HMR 后 useThreeEngine 重复创建 | 严格 `dispose()` 模式（已有 `useThreeEngine.ts:91`） |
| STEP 文件 50-200MB 解析卡顿 | Phase 1 后端异步转换（OCCT 子进程），前端不解析；TODO 留端点 |
| Naive UI 描述列表崩溃 | 用 `<NDescriptionsItem>` 显式 import |

---

## 验证

### 端到端（每个 Phase 后跑一遍）

1. **后端启动**：`cd backend-go && go run cmd/server/main.go`，看到 `[GIN-debug] Listening and serving HTTP on :8080`
2. **数据库迁移**：`migrate -path database/migrations -database "$DB_URL" up`，检查 5 张表存在
3. **健康检查**：`curl http://localhost:8080/healthz`
4. **上传测试**：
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
5. **前端启动**：`cd frontend-vue && npm run dev`，浏览器打开 `http://localhost:5173/bom-studio/model-library`
6. **联动测试**：
   - 上传一个电力行业 GLB
   - 在 `/bom-studio/tree` 选一个物料节点
   - 右栏切到"模型资产" tab → 点"从模型库选择" → 选刚才上传的 → 3D 视图切到 model-editor，模型已替换
   - 移动/旋转/缩放 → 刷新页面 → transform 保持

### 自动化测试

- `backend-go/internal/api/handler/model_asset_handler_test.go` — CRUD + 文件上传
- `frontend-vue/src/views/bom/components/studio/three/__tests__/ModelEditor3D.test.ts` — 顶点选择、undo/redo
- E2E：`tests/e2e/model_library.spec.ts`（Playwright）— 上传→绑定→3D 替换

### 性能基准

- 列表接口 1000 条数据，p95 < 200ms
- GLB 加载（10MB）p95 < 1.5s
- 3D 场景 100 个节点，60FPS 持续

---

## 阶段里程碑

| Phase | 工作量 | 验收 |
|-------|--------|------|
| 1 | ~1.5 人周 | 上传/下载/列表 OK，单元测试通过 |
| 2 | ~1 人周 | 页面可浏览/筛选/上传/预览，HMR OK |
| 3 | ~1 人周 | 顶点/面/边选择，材质编辑，undo/redo |
| 4 | ~0.5 人周 | 三方向联动跑通，刷新后状态保持 |

总计约 4 人周，按 Phase 顺序执行。

---

## Assumptions & Decisions

1. **STEP/IGES 转换**：Phase 1 留 TODO 端点（POST `/convert?format=glb`），后端用 OCCT 子进程异步转换；Phase 1 前端调用返 501 时直接报错，提示用户"请上传 GLB/GLTF/OBJ/FBX"。Phase 5 再补全 OCCT 集成。
2. **文件去重**：按 `checksum_sha256 + format` 去重；多 asset 引用同一物理文件时仅 `model_files` 一份记录。
3. **大文件**：单文件硬上限 200MB，Phase 1 不做分片。
4. **预览图**：用户上传时手动选 PNG，Phase 1 不自动生成。
5. **状态机**：`model_assets.status` ∈ {draft, active, deprecated, archived}，参照 `custom_templates` 范本。
6. **电力行业元数据**：`spec_params` JSON 包含额定电压/电流/容量/IP 等级等关键参数，便于筛选和联动。
7. **3D 编辑深度**：选中几何对象后，材质修改作用于整个 `MeshStandardMaterial`；顶点级编辑只支持"显示选中 + 整体平移"（不做单顶点拉扯，避免复杂度爆炸）。
8. **联动不写 3D 场景到 BOM**：transform 持久化到 `bom_item_models`，不修改 BOM 行结构。
9. **第三方平台适配器**：Phase 1 只实现 LocalAdapter + 工厂；TraceParts/3DCC 留 stub 接口，调用返"未实现"。
10. **历史快照**：`useModelHistory` 暂存内存，不写后端（30 步够用，避免与 `PersistedSceneState` 重复）。
