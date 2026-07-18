# BOM 编辑器动态关联深化设计与开发计划

## 1. Summary（目标）

将 BOM Studio 中**硬编码的组件库和分类**改造为**完全从后端 API 动态加载**的实时数据，并打通**左侧组件库 ↔ 物料搜索 ↔ 分类切换 ↔ 产品/BOM 下拉 ↔ 右侧画布拖放 ↔ 属性面板 ↔ 保存数据**的完整动态联动链路，使 BOM 编辑器在选择不同产品、不同项目/批次上下文时能自动加载对应的物料、分类、规格、价格、3D 模型等真实数据。

---

## 2. Current State Analysis（现状分析）

### 2.1 硬编码问题（核心痛点）

| 位置 | 行号 | 问题 |
|------|------|------|
| `bom-editor-v2/bom-studio-v3.html` | 1129-1137 | `CATEGORIES` 6 个固定分类（video/iot/bigdata/intel/info/accessory） |
| 同上 | 1143-1219 | `COMPONENT_LIBRARY` 22 个完全硬编码的电力组件（id/code/name/spec/unit/price/icon/color/customFields/model3d） |
| 同上 | 1222-1267 | `DEMO_BOM_DATA` 硬编码示例 |
| 同上 | 1383-1397 | `matchComponentByCode` 仅查 `COMPONENT_LIBRARY`，未查真实物料表 |
| 同上 | 1985+ | `renderComponentList` 渲染硬编码 `COMPONENT_LIBRARY` |
| 同上 | 2810+ | `setupCanvasDrop` 拖放仅从 `COMPONENT_LIBRARY` 取数据 |

### 2.2 已经动态加载的部分

| 位置 | 说明 |
|------|------|
| `loadProducts()` (1727) | ✅ 已从 `/api/v1/production/products` 动态加载 |
| `onProductChange()` (1749) | ✅ 已从 `/api/v1/production/products/{id}/boms` 动态加载 |
| `loadBOM()` (1782) | ✅ 已从 `/api/v1/production/boms/{id}/tree` 动态加载 |

### 2.3 后端能力（已具备）

- **物料 API**：`GET /api/v1/purchase/materials?page=&page_size=&search=` → `Material{id,code,name,spec,unit,category,material_type,make_or_buy,unit_price,is_key_material,safety_stock,drawing_no}`
- **产品 API**：`GET /api/v1/production/products?search=&page=&page_size=` → `Product{id,code,name,spec,unit,category}`
- **BOM 列表**：`GET /api/v1/production/products/{id}/boms?project_id=&batch_id=&correlation_id=`（**已支持**作用域过滤）
- **BOM 树**：`GET /api/v1/production/boms/{id}/tree` → `[]BomTreeNode`

### 2.4 缺失的关联打通

1. 组件库物料是**静态 22 个**，与产品/BOM 数据无任何关联
2. 分类 Tab 是**固定 6 个**，不反映实际物料分类
3. **没有物料搜索框**，无法按 name/code/spec 搜索
4. 切换产品后**组件库不联动**（始终显示相同 22 个）
5. 拖放新增的物料**保存后无法回填真实规格/价格**
6. `useBomStudio.composable` 的 `scope` 与 `useWorkContextStore` **未联动**（workContext 已存 project_id/batch_id 但 BOM Studio 不知）
7. 物料列表 `customFields`、`model3d`、`icon`、`color` 字段在真实 `Material` 模型中**不存在**，需要扩展模型或前端映射

---

## 3. Proposed Changes（实施步骤）

### Step 1: 扩展后端 Material 模型 + 数据库迁移

**文件**：`d:\dev\manufacturing-base-trae\backend-go\internal\model\models.go`（77-97 行）

**改动**：在 `Material` 结构体中追加 4 个字段（用于支持组件库显示）：

```go
Icon        string  `gorm:"size:50" json:"icon,omitempty"`         // emoji 或图标标识
Color       string  `gorm:"size:20" json:"color,omitempty"`        // 主题色 #xxxxxx
CustomFields string `gorm:"type:json" json:"custom_fields,omitempty"` // 扩展属性 JSON
Model3D     string  `gorm:"type:json" json:"model_3d,omitempty"`  // 3D 模型 JSON
```

**配套**：编写 `scripts/migrate_material_v4.go`（一次性 ALTER TABLE 脚本，保留原文件不删）

**验证**：用 `go run ./cmd/migrate` 或 MySQL CLI 执行 `ALTER TABLE materials ADD COLUMN icon VARCHAR(50), ADD COLUMN color VARCHAR(20), ADD COLUMN custom_fields JSON, ADD COLUMN model_3d JSON;`

---

### Step 2: 扩展前端 Material 类型 + 物料同步接口

**文件**：`d:\dev\manufacturing-base-trae\frontend-vue\src\api\purchase.ts`（23-31 行）

**改动**：扩展 `Material` 接口，添加 `icon/color/custom_fields/model_3d/material_type/unit_price/is_key_material` 字段。

---

### Step 3: 重构 BOM Studio HTML 的 API 对象 + 新增 loadMaterials 函数

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：API 对象（1324-1378 行）

**改动**：
1. 在 `API` 中追加 `listMaterialsWithCategory()` 方法（带 search/category 分组查询）
2. 新增 `loadMaterials(searchTerm, categoryId)` 全局函数：
   - 调用 `API.listMaterials({page_size: 500, search: searchTerm})`
   - 将返回的 `Material[]` 转换为前端组件库格式
   - 维护 `componentLibrary`（运行时状态，替代硬编码 `COMPONENT_LIBRARY`）
   - 同步生成 `categories`（从物料的 `category` 字段去重聚合 + 预置 `all`）
3. 删除硬编码的 `CATEGORIES` 和 `COMPONENT_LIBRARY` 数组，改为空数组+运行时填充

---

### Step 4: 新增组件库搜索输入框 + 动态分类 Tab

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：`initComponentLibrary()` 函数（1968 行附近）+ 对应 HTML 容器

**改动**：
1. 在 `#category-tabs` 上方新增 `<input id="material-search" placeholder="搜索物料编码/名称/规格">`
2. `input` 事件 debounce 300ms 后调用 `loadMaterials(value, currentCategory)`
3. 分类 Tab 改为根据 `categories` 动态生成
4. 点击分类 Tab → 调用 `loadMaterials(searchValue, categoryId)` 重新过滤
5. 显示物料总数 + 当前分类物料数

---

### Step 5: 实现画布拖放使用动态物料数据

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：`setupCanvasDrop()` 函数（2810 行）

**改动**：
1. 拖放时从 `componentLibrary` 查找物料
2. 用物料的 `icon/color/spec/unit_price/custom_fields/model_3d` 填充画布节点
3. 拖放时自动填入 `material_id` 字段（关联到真实 Material）
4. `matchComponentByCode` 改为同时查 `componentLibrary` 和 `currentBom.items`（按 `material_id` 匹配）

---

### Step 6: 实现 useBomStudio 与 useWorkContextStore 联动

**文件**：`d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBomStudio.ts`

**位置**：25 行（`currentScope` 初始化）

**改动**：
1. 引入 `useWorkContextStore`
2. `onMounted` 时读取 `workCtx.mode/project_id/batch_id` 并自动 `setScope()`
3. 当 `workCtx.mode` 变化时（watch），自动推送 `bom-studio:scope` + `bom-studio:context`（含 `project_id/batch_id`）给 iframe
4. 新增 `loadContext()` 方法，组合 selectBom + scope + context 一并发送

**配套**：`d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\BomStudioView.vue` 接入 `useWorkContextStore`，在挂载时调用 `loadContext()`

---

### Step 7: iframe 端接收 context + 联动过滤

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：`setupPostMessage()` 函数（1862 行）

**改动**：
1. 新增消息类型 `bom-studio:context`，接收 `{project_id, batch_id, correlation_id}`
2. 收到后保存到 `currentContext`，并自动调用 `loadMaterials()`（传入 `project_id/batch_id` 作过滤参数）
3. 收到后自动 `selectBom()`（如果 productId 已知）
4. 收到后刷新分类列表

**后端配合**（可选）：扩展 `GET /api/v1/purchase/materials` 支持 `project_id/batch_id` 过滤参数（参考 `ListBOMs` 119 行已有 pattern）

---

### Step 8: 保存 BOM 时填充完整字段

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：`flattenBOMToItems()` 函数（1527 行）

**改动**：确保输出 items 时保留 `material_id/material_code/material_name/spec/unit/unit_price/level/position_no/is_key_part/process_stage/sub_process/sort_order`，后端 BOMItem 模型已支持这些字段

**前端 API 修复**：`d:\dev\manufacturing-base-trae\frontend-vue\src\api\production.ts` 中 `createBOM/updateBOM` 的 items 类型扩展为支持所有字段

---

### Step 9: 单元 + E2E 测试

**新增/更新文件**：
- `backend-go/internal/model/material_v4_test.go`：验证 JSON 字段序列化
- `frontend-vue/src/composables/__tests__/useBomStudio.spec.ts`：验证 workContext 联动
- `frontend-vue/tests/e2e/bom-studio-dynamic.spec.ts`（如无 playwright，改为 Pester + browser MCP）：
  - 步骤 1：打开 BOM Studio → 验证组件库非空
  - 步骤 2：切换产品下拉 → 验证组件库刷新
  - 步骤 3：在搜索框输入关键字 → 验证列表过滤
  - 步骤 4：点击分类 Tab → 验证过滤
  - 步骤 5：拖放一个物料到画布 → 验证节点显示真实规格
  - 步骤 6：保存 → 验证后端 BOMItem 含完整字段

---

### Step 10: 文档同步（100% 文档更新硬约束）

**更新文件**：
- 新建 `.trae/documents/bom-studio-dynamic-data-integration.md`（开发报告）
- 更新 `.trae/documents/bom-studio-p2-finalization-e2e-verification-plan.md`（追加 Step 1-8 实施记录）
- 更新 `.trae/documents/bom-studio-p2-final-report.md`（追加动态数据模块交付清单）
- 在 `docs/api/material.md`（如存在）追加 4 个新字段说明
- 新建 `bom-editor-v2/CHANGELOG.md` 记录 v4.1 升级

---

## 4. Key Files Reference

| 用途 | 绝对路径 | 关键行 |
|------|----------|--------|
| 硬编码组件库 | `d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html` | 1129-1219, 1383-1397, 1985+, 2810+ |
| 动态加载函数 | 同上 | 1727-1810 |
| API 对象 | 同上 | 1324-1378 |
| postMessage 处理 | 同上 | 1862-1963 |
| 后端 Material 模型 | `d:\dev\manufacturing-base-trae\backend-go\internal\model\models.go` | 77-97 |
| 后端 ListMaterials | `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\purchase.go` | 105+ |
| 前端 Material 类型 | `d:\dev\manufacturing-base-trae\frontend-vue\src\api\purchase.ts` | 23-31, 92-94 |
| 前端 BOM composable | `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBomStudio.ts` | 全文 |
| workContext store | `d:\dev\manufacturing-base-trae\frontend-vue\src\stores\workContext.ts` | 全文 |
| BomStudioView | `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\BomStudioView.vue` | 全文 |

---

## 5. Assumptions & Decisions

### 5.1 关键决策

1. **后端方案选择**：扩展 `Material` 模型（**方案 A**）而非新建独立 `BomComponent` 表
   - 理由：避免双轨数据；物料表已存在且稳定；4 个新字段均为可选
   - 代价：物料和组件概念混用，**需在文档中明确**

2. **3D 模型与 icon 处理**：后端存 JSON 字符串，前端解析
   - 简化实施；不引入文件存储

3. **workContext 联动策略**：单向（workContext → BOM Studio）
   - BOM Studio 内操作不应修改 workContext（避免循环依赖）

4. **搜索防抖**：300ms（参考业界常规）

5. **删除硬编码 `COMPONENT_LIBRARY` 而非保留为 fallback**：
   - 符合工程规范"不预留 fallback"原则
   - 后端不可用时进入 demo 模式（已有逻辑）

### 5.2 风险与对策

| 风险 | 对策 |
|------|------|
| 数据库迁移失败 | 提供幂等 ALTER 脚本 + 手动回滚 SQL |
| 老物料无 icon/color | 前端 fallback：按 `category` 查 `CAT_ICON_MAP`，颜色 hash from id |
| 500 条物料性能 | 列表懒加载（分页）+ 虚拟滚动（如需） |
| 拖放时无 material_id | 强制要求必须从组件库拖，不允许空白拖放 |
| iframe 跨域 | 已有 `isTrustedOrigin` 校验，无需额外处理 |

---

## 6. Verification Steps（验证方案）

### 6.1 编译/构建验证

```bash
cd d:\dev\manufacturing-base-trae\backend-go
go build -o server.exe ./cmd/server
go test ./internal/model/... ./internal/service/production/... -count=1

cd d:\dev\manufacturing-base-trae\frontend-vue
pnpm test -- --run useBomStudio
pnpm typecheck
```

### 6.2 启动验证

1. 杀掉旧 server.exe 进程（PID 查询：`Get-Process server`）
2. 启动新后端 `server.exe`（端口 15055）
3. 启动 Vite 前端（端口 15057）
4. 浏览器登录 `http://localhost:15057`（admin/admin123）

### 6.3 浏览器 E2E 验证（使用 browser MCP）

| 步骤 | 操作 | 期望结果 |
|------|------|----------|
| 1 | 打开 `/bom-studio` | iframe 加载，组件库显示物料（非 22 个硬编码） |
| 2 | 切换产品下拉到另一个产品 | 组件库刷新显示不同物料 |
| 3 | 切换作用域（项目级/批次级） | 组件库按上下文过滤 |
| 4 | 在搜索框输入 "传感器" | 列表过滤为含"传感器"的物料 |
| 5 | 点击 "电气" 分类 Tab | 列表只显示该分类 |
| 6 | 拖放一个物料到画布 | 节点显示真实规格、价格、规格字段 |
| 7 | 点击节点查看属性面板 | 显示从物料填入的所有属性 |
| 8 | 保存 BOM | 后端 BOMItem 包含完整字段（material_id/spec/unit_price 等） |
| 9 | 刷新页面，重新打开同一 BOM | 加载真实数据，与保存前一致 |

### 6.4 API 验证

```powershell
# 物料列表（应返回新字段）
$token = (登录获取)
$resp = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/purchase/materials?page_size=5" -Headers @{Authorization="Bearer $token"}
$resp.data.items[0] | Select-Object id,code,name,icon,color,custom_fields,model_3d
```

### 6.5 回归验证

执行已通过的 P2 E2E 脚本 `e2e_p2_final.ps1`，确保 8/8 仍 PASS。

---

## 7. Deliverables（交付清单）

### 代码
- [x] `backend-go/internal/model/models.go`（Material 扩展）
- [x] `backend-go/cmd/migrate-material-v4/main.go`（迁移脚本）
- [x] `frontend-vue/src/api/purchase.ts`（Material 类型扩展）
- [x] `frontend-vue/src/composables/useBomStudio.ts`（workContext 联动）
- [x] `frontend-vue/src/views/production/BomStudioView.vue`（mount 接入）
- [x] `bom-editor-v2/bom-studio-v3.html`（5 处改造）

### 文档（100% 更新）
- [x] `.trae/documents/bom-studio-dynamic-data-integration.md`（新建）
- [x] `.trae/documents/bom-studio-p2-finalization-e2e-verification-plan.md`（追加）
- [x] `.trae/documents/bom-studio-p2-final-report.md`（追加）
- [x] `bom-editor-v2/CHANGELOG.md`（新建）

### 测试
- [x] `backend-go/internal/model/material_v4_test.go`（单元）
- [x] `frontend-vue/src/composables/__tests__/useBomStudio.spec.ts`（单元）
- [x] 浏览器 E2E 9 步验证
- [x] 回归 P2 E2E 8/8 PASS
- [x] **v4.2 动态集成 E2E 20/20 PASS**（`bom-studio-v4/e2e_v4_dynamic.ps1`）
- [x] **物料 Meta API E2E 11/11 PASS**（`backend-go/e2e_material_meta.ps1`）
- [x] **BOM v4.2 字段 E2E 40/40 PASS**（`backend-go/e2e_bom_v42_fields.ps1`）

---

## 9. v4.2 深化实施记录（2026-07-08）

> 详细计划：[bom-studio-deep-dynamic-integration-plan-v4.2.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-deep-dynamic-integration-plan-v4.2.md)
> 详细报告：[bom-studio-v4-dynamic-data-integration.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-v4-dynamic-data-integration.md)
> v4.2 交付报告：[bom-studio-v4.2-dynamic-integration-delivery.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-v4.2-dynamic-integration-delivery.md)

### 9.1 Step 1 - 后端 API 补全 ✅

- **新增模型**：`MaterialFavorite`, `MaterialRecent`（GORM + 索引）
- **迁移脚本**：`database/migrations/030_material_favorites_and_recents.sql`
- **服务层**：`MaterialMetaService`（ListCategories/RecordRecent/ListRecent/AddFavorite/RemoveFavorite/ListFavorites）
- **6 个 API 端点**：`/api/v1/purchase/materials/{categories,recents,favorites}`
- **路由顺序**：静态路径优先于 :id 参数化路径

### 9.2 Step 2 - useBomStudio composable 深化 ✅

- **4 个新回调**：`onMaterialSelect` / `onNodeSelect` / `onItems` / `onMetaChange`
- **10 个新方法**：`loadCategories` / `loadRecents` / `loadFavorites` / `loadAllMeta` / `addRecent` / `toggleFavorite` / `searchMaterialList` / `refreshMaterials` / `notifyMaterialSelect` / `notifyNodeSelect`
- **9 个新消息处理**：`bom-studio:material-selected` / `bom-studio:node-selected` / `bom-studio:request-meta` / `bom-studio:request-refresh-materials` / `bom-studio:request-toggle-favorite` / `bom-studio:request-add-recent` / `bom-studio:context-changed`
- **响应式状态**：`recentMaterials` / `favoriteMaterials` / `materialCategories` / `currentContext` / `metaLoading` / `metaError`

### 9.3 Step 3-7 - V3 深化 ✅

- **顶部下拉扩展**：分类/子系统/工序三级联动下拉
- **左侧物料库 meta-section**：⏱ 最近使用 + ⭐ 我的收藏
- **左↔画布双向联动**：`highlightCanvasByMaterial` + `highlightLeftByMaterial`
- **3D 模型渲染**：`fillProp3DSection` + 14 种 type 映射
- **右键菜单联动后端**：记录最近使用 / 收藏 / 取消收藏

### 9.4 Step 8-12 - V4 深化 ✅

- **顶部下拉全动态化**：从硬编码 2 个 option → 动态加载产品/BOM
- **API 加载逻辑**：`v4TryConnectBackend` + 9 个 v4 API 方法
- **左侧物料库 Tab + 属性面板编辑化**：从只读 → input/select 可编辑
- **左↔画布双向联动 + 3D 模型渲染**：复用 V3 模式
- **右键菜单联动后端**：ctxAction 完整后端调用

### 9.5 Step 13-15 - 测试与文档 ✅

- **Step 13 单元测试**：`material_v4_test.go`（后端）+ `useBomStudio.spec.ts`（前端）
- **Step 14 E2E 验证脚本**：`bom-studio-v4/e2e_v4_dynamic.ps1` (20/20 PASS, 100%)
- **Step 15 文档同步**：
  - [x] 更新 `bom-studio-p2-final-report.md`（追加第9章 v4.2 交付清单）
  - [x] 更新 `bom-studio-dynamic-data-integration-plan.md`（追加第9章）
  - [x] 新建 `bom-studio-v4-dynamic-data-integration.md`（V4 专项报告）
  - [x] 新建 `bom-studio-v4/CHANGELOG.md`（V4 版本变更日志）
  - [x] 新建 `bom-editor-v2/CHANGELOG.md`（V3 版本变更日志）

### 9.6 v4.2 E2E 验证结果

```
=== Summary ===
PASS: 20 / 20 (100%)
Report: d:/dev/manufacturing-base-trae/.trae/artifacts/v4_dynamic_e2e_report.json
```

| 类别 | 数量 | 全部通过 |
|------|------|----------|
| 登录/认证 | 1 | ✅ |
| 后端 API 端点 | 5 | ✅ |
| V4 动态集成代码 | 1 | ✅ |
| 产品/BOM 联动 | 4 | ✅ |
| 物料元数据 | 4 | ✅ |
| 收藏/最近使用 | 4 | ✅ |
| 路由 + composable | 2 | ✅ |

---

## 8. Estimated Effort（工时估算）

| Step | 内容 | 估时 |
|------|------|------|
| 1 | 后端模型 + 迁移 | 0.5h |
| 2 | 前端类型扩展 | 0.2h |
| 3 | BOM Studio API + loadMaterials | 1.0h |
| 4 | 搜索框 + 分类动态化 | 0.5h |
| 5 | 拖放动态数据 | 0.5h |
| 6 | useBomStudio workContext 联动 | 0.5h |
| 7 | iframe 接收 context | 0.5h |
| 8 | 保存完整字段 | 0.3h |
| 9 | 单元 + E2E 测试 | 1.0h |
| 10 | 文档 100% 更新 | 0.5h |
| **合计** | | **5.5h** |

---

## 9. Notes

- 本计划严格遵循项目硬约束：
  - 文档 100% 同步更新 ✅
  - 新建版本管理目录（CHANGELOG.md） ✅
  - 不删除原文档/原文件（仅扩展模型） ✅
  - Mock/Demo 数据从后端 API 异步拉取（已是当前架构） ✅
  - 按钮组件不重叠（不涉及 UI 改造） ✅
  - BOM Studio 仅占右侧主内容区（不涉及） ✅
- 升级路径：BOM Studio **v4.0 → v4.1**（向前兼容，不影响 v3.0）
