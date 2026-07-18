# 模型库（Model Library）+ 3D 编辑器升级 实施方案

## Context

BOM Studio 当前的 3D 部件全部用 Three.js 几何体**硬编码**生成（按 name/code 关键词匹配分类 → switch case 绘制 box/sphere/cylinder 组合，见 `BomMeshFactory.ts:167-235, 280-1585`），完全无法表达电力行业真实部件（变压器、开关柜、GIS、汇控柜等）的形态、材质、装配关系。

**问题**：
1. 部件库/组件库完全缺失，无法上传真实工业模型
2. 3D 编辑器只能编辑程序化几何占位符（box/sphere/cylinder），无法编辑导入模型
3. BOM 物料与 3D 模型无关联关系，靠关键词猜测分类，专业行业无法落地
4. 3D 编辑器只有"颜色"修改，缺材质属性（metalness/roughness/emissive）、顶点/面/边级编辑、撤销重做

**目标**：建立"模型库"作为可管理资产池，BOM 物料可绑定/替换/编辑其中的模型，3D 编辑器支持多格式导入 + 专业级编辑，第三方平台（TraceParts/3DContentCentral）以适配器方式可插拔接入。

**预期成果**：用户可上传电力行业标准格式的 GLB/STEP 模型，绑定到 BOM 物料，3D 场景自动加载；编辑器内可切换顶点/面/边选择模式、调整材质参数、撤销重做、与模型库联动替换。

---

## 总体架构

```
┌──────────── 前端 Vue 3 ────────────┐
│  BomStudioShell ─ viewMode 切换    │
│    ├─ ModelLibraryView（新页面）    │
│    ├─ ModelEditor3DView（扩展）      │
│    └─ BomStudioRightPanel（属性+绑定）│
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

**核心设计原则**：
- 不重写不破坏：`BomMeshFactory.modelUrl`（`BomMeshFactory.ts:1874`）已支持 GLB/GLTF 加载，新代码只补充 OBJ/FBX/STEP 转换器
- 复用既有抽象：`storage.Backend` 接口、`RequireOperationPassword` 中间件（`security.go`）、`acceptHMRUpdate` 模式、`defineAsyncComponent` 视图加载（`BomStudioShell.vue:28-72`）、`docsvc.Upload`（`files.go:54`）
- 适配器模式：`SourceAdapter` 接口 + `LocalAdapter` 默认实现，第三方平台按需实现
- 二次防篡改密码仅在"删除资产/解绑联动/上传"等破坏性操作上启用

---

## Phase 1：基础设施（数据库 + 后端 + 适配层）

### 1.1 数据库迁移

新建 `database/migrations/000058_model_library_schema.up.sql`（5 张表）：

| 表 | 用途 | 关键字段 |
|----|------|----------|
| `model_assets` | 主表 | id, asset_no (MDL-2026-XXXX), name, category, industry, manufacturer, model_no, spec_params (JSON: 额定电压/电流/容量/IP等级), source_type, current_version, status, tags |
| `model_files` | 物理文件（多版本） | asset_id, version, format, storage_path, file_size, **checksum_sha256**（去重依据） |
| `model_versions` | 版本元数据 | asset_id, version, change_note, file_id |
| `model_tags` | 标签字典 | name, category |
| `bom_item_models` | BOM 关联 | bom_item_id, model_asset_id, version, position/rotation/scale (JSON), material_overrides (JSON), is_active |

索引：`category+industry`、`manufacturer`、`status`、`checksum_sha256`、`(bom_item_id, is_active) UNIQUE`。

### 1.2 GORM 模型

新建 `backend-go/internal/model/model_asset.go`（参照 `bom_v2.go` 风格），包含 `ModelAsset`、`ModelFile`、`ModelVersion`、`ModelTag`、`BOMItemModel` 五个 struct，全部带 `TableName()` 方法。

### 1.3 业务 ID 生成器

在 `backend-go/internal/model/ids.go` 追加 `NewModelAssetID() string`，格式 `MDL-YYYY-XXXX`（参考 `NewUUID` 等已存在生成器）。

### 1.4 适配层接口

新建 `backend-go/internal/service/model_source/`：

- `adapter.go` — 定义 `SourceAdapter` interface（`Name/Search/Import/GetMetadata/HealthCheck`）
- `local_adapter.go` — 默认实现，扫描 `storage/model_library/` 目录，读取 sidecar JSON 元数据
- `adapter_factory.go` — `Register/Get/ListNames` 工厂

### 1.5 CRUD Handler

新建 `backend-go/internal/api/handler/model_asset_handler.go`，完全照搬 `files.go:24-101` 模式（`c.FormFile` + `c.PostForm` + `c.DataFromReader`）：

| 方法 | 路由 | 鉴权 |
|------|------|------|
| List | GET `/model-assets` | 普通 |
| Get | GET `/model-assets/:id` | 普通 |
| Create | POST `/model-assets` (multipart) | **二次密码** |
| Update | PUT `/model-assets/:id` | **二次密码** |
| Delete | DELETE `/model-assets/:id` | **二次密码** |
| UploadVersion | POST `/model-assets/:id/versions` | **二次密码** |
| DownloadFile | GET `/model-assets/:id/file` | 普通 |
| Preview | GET `/model-assets/:id/preview` | 普通 |
| SearchSources | POST `/model-sources/search` | 普通 |

### 1.6 BOM 联动 Handler

新建 `backend-go/internal/api/handler/bom_item_model_handler.go`：
- `GET /api/v1/bom-items/:itemId/model` — 获取绑定
- `PUT /api/v1/bom-items/:itemId/model` — 绑定（**二次密码**）
- `DELETE /api/v1/bom-items/:itemId/model` — 解绑（**二次密码**）

### 1.7 路由注册

在 `backend-go/internal/api/router/router.go:297` 后（files 路由旁）追加，参照 `tmpl := authed.Group("/templates")` + `tmpl.Use(middleware.RequireModule(...))` 模式（`router.go:302-321`）。

### 1.8 关键决策（推荐）

1. **STEP/IGES 转换**：**后端异步转换**（用 OCCT 子进程或 occt-go 绑定），不放在前端（OCCT.js 体积 25-40MB，电力 STEP 50-200MB 解析卡顿）。Phase 1 留 TODO，POST `/convert?format=glb` 端点先返回 501 + "请上传 GLB/GLTF"
2. **文件去重**：按 `checksum_sha256 + format` 去重；多个 asset 可引用同一物理文件
3. **大文件**：单文件硬上限 200MB（在 handler 内 `http.MaxBytesReader`），Phase 1 不做分片
4. **预览图**：用户上传时手动选 PNG，Phase 1 不自动生成

**Phase 1 验收**：
- `curl` 测试：上传 GLB → 列表显示 → 下载 → 删除（带密码）→ 列表消失
- 重复上传同 SHA256 文件不重复存储
- 单元测试 `model_asset_handler_test.go` 覆盖 List/Get/Create/Delete
- 数据库迁移可双向回滚

---

## Phase 2：前端模型库管理页面

### 2.1 路由

修改 `frontend-vue/src/router/index.ts:47` 旁添加：
```ts
{
  path: 'bom-studio/model-library',
  name: 'ModelLibrary',
  component: () => import('@/views/bom/components/studio/ModelLibraryView.vue'),
  meta: { title: '模型库', requiresAuth: true }
}
```

### 2.2 页面文件结构

```
frontend-vue/src/views/bom/components/studio/
├── ModelLibraryView.vue                # 主页面（筛选+列表+分页）
└── components/
    ├── ModelAssetCard.vue              # 卡片：缩略图+名称+规格+版本
    ├── ModelAssetDetail.vue            # 详情：元数据+3D预览+版本历史
    ├── ModelAssetFilters.vue           # 筛选侧栏（行业/类别/厂家/标签）
    ├── ModelUploadDialog.vue           # 上传对话框（拖拽+元数据表单）
    ├── ModelReplaceDialog.vue          # 替换选择器
    └── ModelPreview3D.vue              # 轻量预览（复用 useThreeEngine）
```

### 2.3 Pinia Store

新建 `frontend-vue/src/stores/modelAssets.ts`（参照 `bomStudio.ts:1`），含 `acceptHMRUpdate`：
- state: list, total, currentAsset, filters, pagination, loading, error, sources
- actions: fetchList, fetchDetail, createAsset, updateAsset, deleteAsset, uploadVersion, searchAcrossSources, fetchFileBlobUrl

### 2.4 API Client

新建 `frontend-vue/src/api/model-assets.ts`，与 `bom-scope.ts` 风格一致（`request.get/post/put/delete`），`fileUrl(id)` 返回 `${API_BASE}/model-assets/${id}/file`。

### 2.5 主页面草图

```vue
<template>
  <NLayout has-sider style="height:100%">
    <NLayoutSider :width="260" bordered>
      <ModelAssetFilters v-model="store.filters" @change="store.fetchList" />
    </NLayoutSider>
    <NLayoutContent>
      <div class="ml-toolbar">
        <NInput v-model:value="store.filters.keyword" @keyup.enter="store.fetchList" />
        <NButton type="primary" @click="uploadDialogVisible = true">上传模型</NButton>
      </div>
      <NGrid cols="1 640:2 960:3 1280:4" responsive="screen" x-gap="12" y-gap="12">
        <NGi v-for="asset in store.list" :key="asset.id">
          <ModelAssetCard :asset="asset" @click="selectAsset(asset)" @replace="replaceAsset(asset)" />
        </NGi>
      </NGrid>
      <NPagination v-model:page="store.pagination.page" :item-count="store.total" />
    </NLayoutContent>
  </NLayout>
  <ModelAssetDetail v-model:show="detailVisible" :asset="store.currentAsset" />
  <ModelUploadDialog v-model:show="uploadDialogVisible" @success="store.fetchList" />
</template>
```

**Phase 2 验收**：
- 能浏览/筛选/分页模型库
- 拖拽上传 GLB/GLTF/OBJ（前端校验格式 + 大小）
- 详情面板有 3D 预览
- 删除触发操作密码弹窗（复用 `RequireOperationPassword`）
- HMR 正常（`acceptHMRUpdate`）

---

## Phase 3：3D 编辑器深度编辑

### 3.1 工具栏扩展

`ModelEditor3DView.vue` 顶部新增区段（保留现有 `view-header` / `view-toolbar`）：

```
[选择] [顶点] [面] [边] | [平移] [旋转] [缩放] | [材质] [颜色] [替换模型] | [快照] [↶] [↷]
```

### 3.2 新增 Composables

新建 `frontend-vue/src/composables/`：

- `useModelEditMode.ts` — `mode: 'object'|'vertex'|'face'|'edge'` + `selectedIndices: Set<number>`
- `useModelHistory.ts` — undo/redo 栈（`maxSize=30`），存 `transforms + colors + materialOverrides`
- `useMaterialEditor.ts` — 包装 `MeshStandardMaterial` 的 `metalness/roughness/emissive/opacity` 滑块

### 3.3 新增 3D 工具

新建 `frontend-vue/src/views/bom/components/studio/three/`：

- `ModelEditor3D.ts` — 封装：顶点/面/边选择（`Raycaster` 命中 `BufferGeometry.attributes.position`），材质应用，模型热替换
- `FormatConverters.ts` — `loadGLB/loadOBJ/loadFBX` 用 `three/examples/jsm/loaders/`；STEP/IGES 走后端 `convert` 端点取 GLB URL

### 3.4 复用要点

- `useThreeEngine`（`useThreeEngine.ts:45-486`）已暴露 `screenToWorld` 返回 Raycaster 结果，直接复用
- `useTransformControls`（`useTransformControls.ts`）已暴露 `selectAndAttach / setMode / getAllTransformStates`，undo/redo 复用这两个 API
- `PersistedSceneState`（`ModelEditor3DView.vue:441-451`）保留向后兼容；新增 `editMode`、`materials`、`vertexModifications` 字段
- 模型热替换后**必须**调用 `scheduleSaveToBackend(300)` 走原有持久化通道

**Phase 3 验收**：
- 切换顶点/面/边选择模式可视
- 材质滑块实时影响选中网格
- Undo/Redo 工作（基于 `useModelHistory`）
- 在 3D 场景内点"替换模型" → 打开 `ModelReplaceDialog` → 选后热替换，transform 保留

---

## Phase 4：BOM ↔ 模型库 ↔ 3D 双向联动

### 4.1 数据库

复用 Phase 1 的 `bom_item_models` 表。

### 4.2 前端 Pinia Store

新建 `frontend-vue/src/stores/bomItemModel.ts`：
- state: `bindingMap: Map<string, BomItemModelBinding>`
- actions: `fetchBinding/bind/unbind`

### 4.3 三方向联动

**BOM → 3D**：修改 `BomMeshFactory.ts:1874` 处 `createNodeMesh` 调用逻辑（仅修改 `ModelEditor3DView.vue:336-342` 的 `buildSceneFromBOM`）：
```ts
// 伪代码
for (const item of bomItems) {
  const binding = bomItemModelStore.bindingMap.get(item.id)
  if (binding) {
    const modelUrl = modelAssetsApi.fileUrl(binding.model_asset_id) + `?v=${binding.version}`
    entry = createNodeMesh(node, { modelUrl })
    // 恢复 transform
    if (binding.position) entry.group.position.fromArray(binding.position)
    if (binding.rotation) entry.group.rotation.fromArray(binding.rotation)
    if (binding.scale)    entry.group.scale.fromArray(binding.scale)
  }
}
```

**3D → BOM**：在 `BomStudioRightPanel.vue`（属性面板）新增 `<NTabPane name="model" tab="模型资产">`：
- 显示当前绑定的资产（缩略图+编号+厂家+版本）
- 按钮：[替换] [解绑]
- 未绑定时：`<NEmpty>` + 按钮 [从模型库选择]

**模型库 → BOM**：在 `ModelAssetCard.vue` 上加 "应用到当前 BOM 节点" 按钮（从 `bomStudio.selectedItemId` 读取上下文），调用 `bomItemModelStore.bind()`。

### 4.4 联动触发时机

| 触发 | 动作 |
|------|------|
| `bomStudio.currentBomId` 变化 | `bomItemModelStore.fetchAllBindings(bomId)` |
| 选中 3D 节点 | `bomStudio.selectedItemId` 更新 → 右侧属性面板自动显示 |
| 用户改 transform | `bomItemModelStore.updateTransform(itemId, t, r, s)` 防抖 1.2s |
| 解绑 | 3D 场景回退到 `BomMeshFactory` 程序化几何（保留已有 `buildSceneFromBOM` 路径） |

**Phase 4 验收**：
- BOM 节点"从模型库选择"→ 立即在 3D 场景热替换
- 3D 改 transform → 重新加载 3D → transform 保持
- 解绑后回退到程序化几何，不报红
- 二次密码弹窗在 bind/unbind 时正确触发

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
- `backend-go/internal/api/router/router.go`（在 `:297` 后追加）
- `backend-go/internal/model/ids.go`（追加 `NewModelAssetID`）

### 新建（前端）
- `frontend-vue/src/stores/modelAssets.ts`
- `frontend-vue/src/stores/bomItemModel.ts`
- `frontend-vue/src/api/model-assets.ts`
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
- `frontend-vue/src/router/index.ts`（追加 `model-library` 路由）
- `frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue`（工具栏 + 替换按钮 + 编辑模式）
- `frontend-vue/src/views/bom/components/studio/BomStudioRightPanel.vue`（新增"模型资产"区段）
- `frontend-vue/src/views/bom/components/studio/views/ModelEditor3DView.vue:336-342`（buildSceneFromBOM 优先用 binding）

---

## 复用与约束

**复用**：
- `docsvc.Service.Upload`（`files.go:54`）— 文件存储走 storage 抽象
- `c.FormFile + c.PostForm`（`files.go:30-42`）— multipart 解析
- `c.DataFromReader`（`files.go:100`）— 文件下载
- `middleware.RequireOperationPassword`（`security.go`）— 二次防篡改
- `defineAsyncComponent` + 视图数组（`BomStudioShell.vue:28-72, 117`）— 新增 model-library 视图模式
- `useThreeEngine`（`useThreeEngine.ts:45`）— 已暴露 `screenToWorld` 等
- `useTransformControls`（`useTransformControls.ts`）— 已暴露 `selectAndAttach/setMode/getAllTransformStates`
- `BomMeshFactory.modelUrl`（`BomMeshFactory.ts:1874`）— 已有 GLB 加载逻辑
- `PersistedSceneState`（`ModelEditor3DView.vue:441`）— 场景持久化通道
- `bomScopeAPI.save3DEditorState`（`ModelEditor3DView.vue:563`）— 写后端
- `storage.Service` — MinIO/本地后端

**约束**（来自项目记忆）：
- 不使用 iframe，全部 CSS Grid + Flexbox 响应式
- BOM 数据必须从数据库读
- 数字保留两位小数（电力行业精度）
- `acceptHMRUpdate` 必加
- Three.js r169：`tc.getHelper()` 替代 `tc` 直接 add
- Naive UI 用 `<NDescriptionsItem>` 不用 `<NDescriptions.Item>`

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

---

## 验证

### 端到端测试（每个 Phase 后跑一遍）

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
   - 右侧面板切到"模型资产" tab → 点"从模型库选择" → 选刚才上传的 → 3D 视图切到 model-editor，模型已替换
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
