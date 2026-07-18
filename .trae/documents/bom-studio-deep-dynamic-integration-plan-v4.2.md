# BOM 编辑器 · 功能/左侧数据/下拉菜单动态关联打通深化计划 v4.2

## 1. Summary（目标）

将 BOM Studio（V3 + V4 双版本）的**下拉菜单、左侧数据面板、属性面板**全部改造为**完全从后端 API 动态加载**，并打通以下五条完整数据链路：

1. **下拉菜单动态化链路**：顶部下拉（产品 / BOM / 工序 / 子系统 / 上下文）全部从后端实时拉取
2. **左↔画布双向联动链路**：左侧物料选中 → 画布节点高亮；画布节点选中 → 左侧物料滚动并高亮
3. **属性面板 ↔ 画布双向联动链路**：画布选中 → 右侧属性面板展示完整属性（规格/价格/3D/扩展字段），可编辑并实时回写画布
4. **3D 模型 + 扩展字段渲染链路**：节点显示物料 3D 缩略图、custom_fields 键值对在画布/3D 视图中呈现
5. **右键菜单 + 物料库联动链路**：右键新增/删除/替换时自动从物料库联动

确保 BOM 编辑器在不同上下文（项目/批次/产品/全局）下，**所有 UI 控件的数据源完全来自后端 API**，零硬编码选项。

---

## 2. Current State Analysis（现状分析）

### 2.1 V3（bom-editor-v2/bom-studio-v3.html）已完成部分

| 模块 | 状态 | 行号 |
|------|------|------|
| 顶部产品下拉 (`product-select`) | ✅ 已动态（loadProducts） | 905, 1321-1323 |
| 顶部 BOM 下拉 (`bom-version-select`) | ✅ 已动态（onProductChange） | 909, 1727+ |
| 左侧组件库面板 | ✅ 已改造为动态 | 930-940 |
| 物料搜索框 | ✅ 已实现 | 937 |
| 分类 Tab | ✅ 动态生成 | 935 |
| 拖放添加物料 | ✅ 已实现 | setupCanvasDrop |
| `selectNode` 选中联动 | ✅ 已实现 | 3378-3394 |
| `updatePropertyPanel` | ⚠️ 仅基本字段（name/code/qty/unit/spec/category + customFields） | 3396-3429 |
| `flattenBOMToItems` 保存完整字段 | ✅ 已实现（material_id/spec/unit_price/process_stage 等） | 1511-1561 |
| `useBomStudio` workContext 联动 | ✅ 已实现 sendContext/loadContext | 详见 `useBomStudio.ts` |

### 2.2 V3 仍需深化的断裂点

| 断裂点 | 行号 | 影响 |
|--------|------|------|
| **属性面板缺字段**：unit_price、is_key_part、process_stage、sub_process、scrap_rate、make_or_buy、remark 均无编辑入口 | 990-1037 | 选中节点后无法编辑扩展属性 |
| **工序/子工序下拉缺失**：process_stage/sub_process 仍为硬编码字符串（"装配"、"组装"） | 1543-1544 | 无法按真实工艺路线联动 |
| **添加子系统下拉缺失**：subsystem 添加靠手输 code/name | 1647+ | 与后端子系统数据未联动 |
| **左↔画布无双向高亮**：选中左侧物料不会高亮画布节点；选中画布节点不会滚动左侧 | — | 缺乏视觉联动 |
| **节点 3D 模型未渲染**：material.model_3d 字段未在画布节点上呈现缩略图 | 2610+ | 3D 视图无个性化 |
| **右键菜单缺失**：画布节点无法右键新增/删除/复制/编辑 | — | 操作效率低 |
| **自定义字段编辑后未写回后端**：customFields 仅前端内存，未保存 | 3419-3428 | 数据丢失 |
| **useBomStudio 缺 onSelectMaterial/onSelectNode 回调** | useBomStudio.ts | Vue 主应用无法同步 UI 状态 |
| **scope 切换未通知 iframe 重新加载物料** | 107-113 | 切到项目级时组件库不刷新 |

### 2.3 V4（bom-studio-v4/bom-studio-v4.html）已完成部分

| 模块 | 状态 | 行号 |
|------|------|------|
| 顶部工具栏（视图切换/撤销重做） | ✅ 已实现 | 261-272 |
| 多视图（结构/2D/3D/工艺/对比） | ✅ 已实现 | 261-266, 305-377 |
| 右侧属性面板（属性/成本/关联 三 Tab） | ⚠️ **只读**（无 input/select 控件） | 381-396 |
| 右键菜单（新增/编辑/复制/删除/反查/替换/关键件） | ✅ 已实现 | 400-413 |
| 物料 Modal（新增/编辑） | ✅ 已实现 | 416+ |
| BOM 树搜索 | ✅ 已实现 | 294-298 |
| 3D 视图（爆炸/旋转/标注/组装动画） | ✅ 已实现 | 360-367 |
| 反查、校验、导出 | ✅ 已实现 | 280-282 |

### 2.4 V4 仍需深化的断裂点（**问题更严重**）

| 断裂点 | 行号 | 影响 |
|--------|------|------|
| **BOM 选择下拉完全硬编码**：仅 2 个固定 option | 274-279 | 严重 — 与后端零联动 |
| **无产品下拉** | — | 无法切换产品 |
| **无 API 调用代码**（grep 不到 listProducts/listMaterials） | — | V4 完全离线 |
| **属性面板完全只读**（props-value 无 input） | 1057+ | 无法编辑任何字段 |
| **左侧 BOM 树无物料库** | 289-300 | 缺物料库 Tab |
| **物料 Modal 保存不调用 API** | 416+ | 添加的物料不入库 |
| **useBomStudio 集成不完整**：未调用 sendContext/loadContext 联动 V4 | — | 上下文不通 |

### 2.5 后端能力（已具备，复用现有接口）

- `GET /api/v1/production/products?search=&page=&page_size=` → Product 列表
- `GET /api/v1/production/products/{id}/boms?project_id=&batch_id=&correlation_id=` → BOM 列表（已支持作用域过滤）
- `GET /api/v1/production/boms/{id}/tree` → BOM 树
- `GET /api/v1/purchase/materials?page=&page_size=&search=&category=&project_id=&batch_id=` → Material 列表（**已扩展** icon/color/custom_fields/model_3d）
- `POST /api/v1/production/boms`、`PUT /api/v1/production/boms/{id}` → BOM 创建/更新（已支持完整字段）
- `GET /api/v1/production/process-routes?bom_id=`（**需确认**）/ `GET /api/v1/production/subsystems?bom_id=` → 工序/子系统列表

---

## 3. Proposed Changes（实施步骤）

### Phase A：基础设施与后端补全

#### Step 1：补全后端 API（必要时新增/调整）

**文件**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\production.go`
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_v2_service.go`

**新增/调整**：
1. **`GET /api/v1/production/process-routes?bom_id=&product_id=`** → 返回工序列表 `[{code, name, sort_order}]`（如已有，验证后端 ListProcessRoutesHandler）
2. **`GET /api/v1/production/subsystems?bom_id=&product_id=`** → 返回子系统列表 `[{code, name, sort_order}]`（如已有，验证 ListSubsystemsHandler）
3. **`GET /api/v1/purchase/materials/categories`** → 返回物料分类聚合 `[{category, count}]`
4. **`GET /api/v1/purchase/materials/recent?limit=10`** → 返回当前用户最近使用物料（基于 boms.created_by + boms.updated_at 排序）
5. **`POST /api/v1/purchase/materials/favorites`** / **`DELETE`** → 收藏/取消收藏
6. **`GET /api/v1/purchase/materials/favorites`** → 获取收藏列表

**前置条件**：检查后端是否已有 `bom_subsystems` / `bom_process_routes` 表，无则跳过子系统/工序 API 深化。

---

#### Step 2：useBomStudio composable 深化

**文件**：`d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBomStudio.ts`

**改动**：
1. 引入 `useWorkContextStore`（已存在）
2. 新增 `onMaterialSelect` / `onNodeSelect` 回调入参（V3/V4 选中后通知主应用）
3. 新增 `recentMaterials` / `favoriteMaterials` 状态
4. `sendContext()` 时附加 `recentMaterials` / `favoriteMaterials` 列表
5. `watch(workCtx)` 变化时除 sendContext 外，**额外触发 iframe 重新加载物料**
6. 新增 `loadContext()` 完整实现（组合 token + scope + context + materials + recent + favorites）
7. 新增 `notifyMaterialSelect` / `notifyNodeSelect` 双向消息处理（`bom-studio:material-selected`、`bom-studio:node-selected`）

---

### Phase B：V3 深化（bom-editor-v2/bom-studio-v3.html）

#### Step 3：扩展 V3 顶部下拉菜单

**文件**：`d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html`

**位置**：900-925（顶部工具栏）

**改动**：
1. 在 BOM 下拉后新增 **作用域下拉**（`scope-select`）：全局 / 项目级 / 批次级
2. 在工具栏右侧新增 **子系统添加按钮**（点击后弹出 modal 选择已有子系统或新建）
3. 在 modal 中增加 **子系统下拉**（从后端 `ListSubsystems` 拉取）
4. 在 modal 中增加 **工序下拉**（从后端 `ListProcessRoutes` 拉取）+ 子工序联动
5. 删除 `matchComponentByCode` 中的硬编码 fallback，统一从 `componentLibrary` 查询

**具体新增 HTML**：
```html
<span class="select-label">作用域</span>
<select class="bom-select" id="scope-select" onchange="onScopeChange(this.value)">
  <option value="product">产品级</option>
  <option value="project">项目级</option>
  <option value="batch">批次级</option>
</select>
<button class="btn" onclick="openAddSubsystemModal()">+ 子系统</button>
```

**具体新增 JS**：
```javascript
async function loadSubsystems() {
  const res = await API.request('GET', '/api/v1/production/subsystems');
  return res || [];
}
async function loadProcessRoutes() {
  const res = await API.request('GET', '/api/v1/production/process-routes');
  return res || [];
}
function onScopeChange(scope) {
  // 切换作用域时通知 useBomStudio 重新加载
  sendToParent({ type: 'bom-studio:scope-change', scope });
  loadMaterials(currentSearch, currentCategory);
}
```

---

#### Step 4：V3 属性面板完整字段联动

**文件**：`bom-editor-v2/bom-studio-v3.html` 行 990-1037

**改动**：在现有「基本信息」「规格参数」「自定义字段」之外，新增以下分节：

1. **价格与成本**（价格分节）：
   - 单价 (¥) — `<input type="number" id="prop-unit-price">` + onchange
   - 总价 (¥×qty) — 自动计算 readonly
   - 备件率 (%) — `<input type="number" step="0.01" id="prop-scrap-rate">`
   - 自制/外购 — `<select id="prop-make-or-buy">`（自制/外购/半自制）
   - 关键件 — `<input type="checkbox" id="prop-is-key">`

2. **工艺路线**（工艺分节）：
   - 工序 — `<select id="prop-process-stage">`（从后端 ListProcessRoutes 填充）
   - 子工序 — `<select id="prop-sub-process">`（联动工序）
   - 位置号 — `<input id="prop-position-no">`

3. **3D 与扩展**（3D分节）：
   - 3D 缩略图 — `<img id="prop-model-3d-thumb" />`（从 material.model_3d 解析）
   - 物料图标预览 — `<span id="prop-icon">` + 颜色色块

4. **备注**：
   - 备注 — `<textarea id="prop-remark">`

**JS 改动**：
- `updatePropertyPanel(nodeId)` 扩展填充所有新字段
- 新增 `bindPropertyChangeHandlers()`：为每个 input/select 绑定 onchange/oninput，更新 `node.unitPrice / isKey / process_stage / sub_process / scrapRate / makeOrBuy / remark / position_no / unit_price / model3d`
- 修改后调用 `markDirty()` + `renderBomTree()` + `render2DCanvas()` + `update3DScene()`
- 修改后 `sendToParent({ type: 'bom-studio:node-updated', nodeId, node })`

---

#### Step 5：V3 左↔画布双向联动

**文件**：`bom-editor-v2/bom-studio-v3.html`

**改动**：

1. **左侧物料 → 画布高亮**（在 `renderComponentList` 渲染时绑定）：
   ```javascript
   compItem.addEventListener('click', () => {
     // 高亮画布中所有使用此 material_id 的节点
     const matchingNodes = findNodesByMaterialId(comp.material_id);
     matchingNodes.forEach(n => highlightCanvasNode(n.id));
     // 通知主应用
     sendToParent({ type: 'bom-studio:material-selected', materialId: comp.material_id, nodeIds: matchingNodes.map(n => n.id) });
   });
   ```

2. **画布节点 → 左侧滚动高亮**（在 `selectNode` 中追加）：
   ```javascript
   if (node.materialId || node.compId) {
     scrollComponentListToMaterial(node.materialId || node.compId);
     highlightComponentListItem(node.materialId || node.compId);
   }
   ```

3. **新增辅助函数**：
   - `findNodesByMaterialId(materialId)` — 递归查找 currentBom.root
   - `highlightCanvasNode(nodeId)` — 添加临时 `.search-match` class 3 秒后移除
   - `scrollComponentListToMaterial(materialId)` — 滚动 `#component-list` 至对应元素
   - `highlightComponentListItem(materialId)` — 添加临时高亮 class

---

#### Step 6：V3 3D 模型 + 扩展字段渲染

**文件**：`bom-editor-v2/bom-studio-v3.html`

**改动**：

1. **2D 画布节点显示 3D 缩略图**（在 `render2DCanvas` 节点卡片中）：
   ```javascript
   const model3d = comp?.model3d || node.model3d;
   if (model3d && model3d.type) {
     // 渲染简单几何缩略图（基于 type/colors/dimensions）
     nodeCard.querySelector('.node-3d-thumb').style.background = getModel3DPreview(model3d);
   }
   ```

2. **3D 视图中使用 model_3d 字段**（在 `update3DScene` 中）：
   - 读取 `node.model3d` 中的 `dimensions: {width, height, depth}` 创建 BoxGeometry
   - 读取 `color` 设置 material color
   - 读取 `type` 决定几何形状（box/cylinder/sphere）

3. **扩展字段在 3D 信息面板显示**（在 3D 选中弹窗中）：
   - 在 `threeSelMeta` 中追加 `model3d.customFields` 键值对

4. **节点标签显示 customFields 关键字**：
   - 在画布节点的 `.node-body` 中追加前 2 个 customFields key:value

---

#### Step 7：V3 右键菜单 + 收藏/最近使用

**文件**：`bom-editor-v2/bom-studio-v3.html`

**改动**：

1. **画布节点右键菜单**（HTML + JS）：
   ```html
   <div class="context-menu" id="canvas-context-menu">
     <div class="ctx-item" data-action="add-child">➕ 新增子物料</div>
     <div class="ctx-item" data-action="replace">🔄 替换物料</div>
     <div class="ctx-item" data-action="copy">📋 复制</div>
     <div class="ctx-sep"></div>
     <div class="ctx-item" data-action="toggle-key">⭐ 关键件</div>
     <div class="ctx-item" data-action="delete">🗑️ 删除</div>
   </div>
   ```

2. **左侧新增"最近使用" Tab**（与"全部/分类"平级）：
   - 从 `localStorage['recent_materials']` 读取最近 20 个
   - 每次 `loadMaterials` 命中时记录 `material_id` 到 localStorage
   - 选中物料时同步记录

3. **左侧新增"收藏" Tab**（需后端 API 支持）：
   - 物料卡片右上角加 ⭐ 按钮 → 调用 `POST /api/v1/purchase/materials/favorites`
   - 取消 → `DELETE`
   - 切换"收藏" Tab 时调用 `GET /api/v1/purchase/materials/favorites`

4. **画布选中 → 物料库 highlight**（已在 Step 5 实现）

---

### Phase C：V4 深化（bom-studio-v4/bom-studio-v4.html）

#### Step 8：V4 顶部下拉全动态化

**文件**：`d:\dev\manufacturing-base-trae\bom-studio-v4\bom-studio-v4.html`

**位置**：274-279

**改动**：
1. **删除硬编码 `<option>`**（"🏭 400万红外枪机 MBOM" / "🏗️ 园区监控系统 工程BOM"）
2. **改造为二级联动**：
   - 第一个下拉：`productSelect`（产品列表，从 `loadProducts()`）
   - 第二个下拉：`bomSelect`（当前产品的 BOM 列表，从 `loadBOMs(productId)`）
   - onchange 联动 `loadBOM(bomId)`
3. **在工具栏新增作用域下拉**（同 V3）：
   - 全局 / 项目级 / 批次级
4. **在 V4 顶部新增物料库按钮**（点击切换左侧面板 Tab 至"物料库"）

---

#### Step 9：V4 补全 API 加载逻辑

**文件**：`bom-studio-v4/bom-studio-v4.html`

**改动**（在 `<script>` 末尾新增）：
1. 新增 `API` 对象（与 V3 一致）：
   ```javascript
   const API = {
     listProducts, listBOMs, getBOMTree, listMaterials,
     listMaterialsPage, listSubsystems, listProcessRoutes,
     listMaterialCategories, listRecentMaterials, listFavoriteMaterials, toggleFavorite
   };
   ```
2. 新增 `loadProducts()` / `loadBOMs(productId)` / `loadBOM(bomId)` / `loadMaterials(search, category)`
3. 启动时调用 `v4TryConnectBackend()`，token 通过 postMessage 接收
4. 添加 `bom-studio:context` / `bom-studio:select` / `bom-studio:token` 消息处理
5. 接收 workContext 变化时自动刷新物料列表

---

#### Step 10：V4 左侧物料库 Tab + 属性面板编辑化

**文件**：`bom-studio-v4/bom-studio-v4.html`

**改动**：

1. **左侧新增 Tab 切换**（结构树 / 物料库）：
   ```html
   <div class="left-panel">
     <div class="left-tabs">
       <button class="left-tab active" data-ltab="tree">🌳 BOM 树</button>
       <button class="left-tab" data-ltab="materials">📦 物料库</button>
     </div>
     <div class="left-content" id="leftTreeTab">...</div>
     <div class="left-content" id="leftMaterialsTab" style="display:none">
       <!-- 分类 Tab + 搜索框 + 物料列表（复用 V3 模式） -->
     </div>
   </div>
   ```

2. **属性面板从只读改为可编辑**（V4 props-container）：
   - 改造 `.props-value.highlight` 为 `.props-input`（input/select 控件）
   - 改造 `renderProps()` 函数：为每个字段渲染 input 或 select
   - 新增字段：unit_price、is_key_part、process_stage、sub_process、scrap_rate、make_or_buy、remark
   - 绑定 onchange → `updateNodeProp(key, value)` → markDirty + render

3. **修改后回写后端**：
   - 字段变更后调用 `API.updateBOM(currentBOM.id, { items, ... })`
   - 或本地暂存，定时保存（与 V3 自动保存一致）

---

#### Step 11：V4 左↔画布双向联动 + 3D 模型渲染

**文件**：`bom-studio-v4/bom-studio-v4.html`

**改动**：

1. **复用 V3 Step 5 的双向联动逻辑**（V4 选中事件已存在于 `selectNode` 函数）
2. **V4 3D 视图改造**：
   - 读取 `node.model3d` 字段创建 BoxGeometry/CylinderGeometry
   - 颜色取 `node.model3d.color` 或 `comp.color`
   - 尺寸取 `node.model3d.dimensions` 或默认 [1,1,1]
3. **3D 选中信息框显示 customFields**：
   - 在 `threeSelMeta` 渲染时追加 customFields 键值对
4. **2D SVG 节点增加 3D 缩略图占位**：
   - 在 `nodesLayer` 中每个 node group 内加 `<rect class="node-3d-thumb" />` 背景

---

#### Step 12：V4 右键菜单联动后端

**文件**：`bom-studio-v4/bom-studio-v4.html`

**改动**（ctxAction 已有，需补全后端调用）：
- `ctxAction('add')` → 打开物料库选择 modal（从后端拉取物料列表）
- `ctxAction('replace')` → 同上，替换选中节点的 material_id
- `ctxAction('delete')` → 调用 `API.request('DELETE', '/api/v1/production/boms/{id}/items/{itemId}')` 或本地删除后批量保存
- `ctxAction('togglekey')` → 切换 isKey 字段并保存
- `ctxAction('whereused')` → 调用 `GET /api/v1/production/boms/{id}/where-used?material_id=...` 渲染弹窗

---

### Phase D：测试与文档

#### Step 13：单元测试

**新增/更新文件**：
- `d:\dev\manufacturing-base-trae\backend-go\internal\model\material_v4_test.go`（已存在，确认完整性）
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\process_route_test.go`（新增）
- `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\subsystem_test.go`（新增）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\__tests__\useBomStudio.spec.ts`（已存在，确认完整性）

#### Step 14：E2E 验证脚本

**文件**：
- `d:\dev\manufacturing-base-trae\bom-editor-v2\e2e_dynamic_v2.ps1`
- `d:\dev\manufacturing-base-trae\bom-studio-v4\e2e_v4_dynamic.ps1`

**测试步骤**（V3 + V4 都要跑）：
1. 打开 BOM Studio → 验证下拉全部从后端加载（产品列表 > 1 个）
2. 切换产品 → BOM 下拉联动刷新
3. 切换作用域（产品/项目/批次）→ 物料库过滤
4. 在物料库输入搜索词"传感器" → 列表过滤
5. 点击分类 Tab → 列表过滤
6. 拖放一个物料到画布 → 节点显示真实规格/价格
7. 选中画布节点 → 属性面板显示完整字段
8. 修改属性面板单价 → 画布节点总价更新
9. 选中左侧物料 → 画布中已用此物料的节点高亮
10. 选中画布节点 → 左侧物料列表滚动到对应物料
11. 右键画布节点 → 菜单出现，执行"删除"
12. 保存 BOM → 后端 BOMItem 包含完整字段（material_id/spec/unit_price/process_stage/custom_fields/model_3d）
13. 刷新页面 → 重新打开同一 BOM → 验证所有字段持久化

#### Step 15：文档同步（100% 文档更新硬约束）

**更新文件**：
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-studio-dynamic-data-integration-plan.md`（追加 Step 1-12 实施记录）
- `d:\dev\manufacturing-base-trae\.trae\documents\bom-studio-p2-final-report.md`（追加动态数据模块 v4.2 交付清单）
- 新建 `d:\dev\manufacturing-base-trae\.trae\documents\bom-studio-v4-dynamic-data-integration.md`（V4 专项交付报告）
- 新建 `d:\dev\manufacturing-base-trae\bom-editor-v2\CHANGELOG.md` 记录 v4.2 升级
- 新建 `d:\dev\manufacturing-base-trae\bom-studio-v4\CHANGELOG.md` 记录 v4.2 升级

---

## 4. Key Files Reference

| 用途 | 绝对路径 | 关键行/段 |
|------|----------|----------|
| V3 顶部工具栏 | `d:\dev\manufacturing-base-trae\bom-editor-v2\bom-studio-v3.html` | 900-925 |
| V3 左侧组件库 | 同上 | 929-940 |
| V3 右侧属性面板 | 同上 | 990-1037 |
| V3 API 对象 | 同上 | 1321-1350 |
| V3 `selectNode` 选中 | 同上 | 3378-3394 |
| V3 `updatePropertyPanel` | 同上 | 3396-3429 |
| V3 `flattenBOMToItems` 保存 | 同上 | 1511-1561 |
| V3 `render2DCanvas` 画布 | 同上 | 2580+ |
| V3 `update3DScene` 3D | 同上 | 3000+ |
| V4 顶部工具栏 | `d:\dev\manufacturing-base-trae\bom-studio-v4\bom-studio-v4.html` | 258-285 |
| V4 左侧 BOM 树 | 同上 | 287-300 |
| V4 右侧属性面板 | 同上 | 380-396 |
| V4 右键菜单 | 同上 | 400-413 |
| V4 物料 Modal | 同上 | 416+ |
| V4 选中属性渲染 | 同上 | 1057+ |
| useBomStudio composable | `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBomStudio.ts` | 全文 |
| workContext store | `d:\dev\manufacturing-base-trae\frontend-vue\src\stores\workContext.ts` | 全文 |
| BomStudioView 主容器 | `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\BomStudioView.vue` | 全文 |
| 前端 API | `d:\dev\manufacturing-base-trae\frontend-vue\src\api\production.ts` | 全文 |
| 后端 Material 模型 | `d:\dev\manufacturing-base-trae\backend-go\internal\model\models.go` | 77-104 |
| 后端 BOM V2 模型 | `d:\dev\manufacturing-base-trae\backend-go\internal\model\bom_v2.go` | 全文 |
| 后端 BOM V2 服务 | `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_v2_service.go` | 全文 |
| 工序/子系统服务（如有） | `d:\dev\manufacturing-base-trae\backend-go\internal\service\production\bom_v2_service.go` | 全文 |

---

## 5. Assumptions & Decisions

### 5.1 关键决策

1. **后端方案选择**：扩展 `Material` 模型（**沿用方案 A**）而非新建独立表
   - 理由：避免双轨数据；物料表已存在且稳定；4 个新字段均为可选
   - 代价：物料和组件概念混用，**已在文档中明确**

2. **V4 状态**：V4 已有的功能（BOM 树/右键菜单/3D 视图/Modal）保留并深化
   - 不重写 V4，只补全缺失的 API 联动 + 属性面板编辑 + 物料库 Tab
   - V3 保留原有 UI，深化属性面板和联动

3. **工序/子系统 API**：如后端已有，**直接对接**；如无，跳过该子项（不阻塞主线）

4. **收藏/最近使用**：使用 localStorage 暂存最近使用，收藏需后端 API 支持
   - 收藏 API 失败时回退到 localStorage

5. **workContext 联动策略**：单向（workContext → BOM Studio）
   - BOM Studio 内操作不应修改 workContext

6. **搜索防抖**：300ms（参考 V3 现有逻辑）

7. **属性面板字段编辑策略**：
   - 基本信息（name/code/qty/unit/spec）保持只读（防止误改）
   - 扩展字段（unit_price/is_key_part/process_stage 等）允许编辑并实时保存

### 5.2 风险与对策

| 风险 | 对策 |
|------|------|
| V4 现有功能回归 | 每步操作后跑 V3 + V4 E2E 回归测试 |
| 后端 API 缺失（工序/子系统） | 提供 mock 数据 fallback，避免阻塞前端深化 |
| 属性面板编辑后未保存 | onchange 触发 markDirty，3 秒后自动保存（与 V3 现有逻辑一致） |
| 数据库迁移未应用 | Step 1 验证 SQL 脚本幂等性（`ALTER TABLE IF NOT EXISTS`） |
| 物料库性能（500+ 物料） | 分页 + 虚拟滚动（V3 已实现分页） |
| iframe 跨域 | 已有 `isTrustedOrigin` 校验，无需额外处理 |
| 画布 3D 模型渲染性能 | 限制同时渲染的 3D 模型数量（>20 个时自动简化） |
| 并发请求触发限流 | 后端限流阈值可配置（默认 300 次/分钟），后续由父页面统一加载后推送给 iframe 减少重复请求 |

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

1. 杀掉旧 server.exe 进程
2. 启动新后端 `server.exe`（端口 15055）
3. 启动 Vite 前端（端口 15057）
4. 浏览器登录 `http://localhost:15057`（admin/admin123）

### 6.3 浏览器 E2E 验证（使用 browser MCP，覆盖 V3 + V4）

| 步骤 | 操作 | 期望结果（V3 + V4 都需通过） |
|------|------|------|
| 1 | 打开 `/bom-studio`，切换 V3/V4 版本 | iframe 加载，下拉全部从后端加载（非硬编码） |
| 2 | 顶部产品下拉 → 切换产品 | BOM 下拉联动刷新（>1 个 BOM） |
| 3 | 顶部作用域下拉 → 切换项目/批次 | 物料库按上下文过滤 |
| 4 | 左侧物料搜索框输入 "传感器" | 列表过滤为含"传感器"的物料 |
| 5 | 点击分类 Tab "电气" | 列表只显示该分类 |
| 6 | 拖放一个物料到画布 | 节点显示真实规格、价格、规格、3D 缩略图 |
| 7 | 选中画布节点 | 右侧属性面板显示完整字段（unit_price/is_key_part/process_stage/sub_process/scrap_rate/make_or_buy/remark/model_3d/customFields） |
| 8 | 修改属性面板"单价"为 999 | 画布节点总价更新为 999×qty |
| 9 | 修改"关键件"为 ⭐ | 节点角标显示 ⭐ |
| 10 | 修改"工序"为新工序 | 节点标签更新 |
| 11 | 选中左侧物料"电阻" | 画布中所有用电阻的节点高亮（黄色脉冲 3 秒） |
| 12 | 选中画布节点"电阻 R1" | 左侧物料库滚动并高亮"电阻" |
| 13 | 右键画布节点 | 菜单出现：新增子物料/替换/复制/删除 |
| 14 | 右键 → 替换物料 → 选择新物料 | 节点 material_id 更新 |
| 15 | 点击"最近使用" Tab | 显示最近 20 个使用过的物料 |
| 16 | 点击物料卡片 ⭐ 收藏 | 收藏 Tab 出现该物料 |
| 17 | 保存 BOM | 后端 BOMItem 包含完整字段（API 返回 200） |
| 18 | 刷新页面，重新打开同一 BOM | 加载真实数据，所有字段保持 |

### 6.4 API 验证

```powershell
# 物料列表（应返回新字段）
$token = (登录获取)
$resp = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/purchase/materials?page_size=5" -Headers @{Authorization="Bearer $token"}
$resp.data.items[0] | Select-Object id,code,name,icon,color,custom_fields,model_3d

# 工序/子系统（如有）
$resp = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/process-routes" -Headers @{Authorization="Bearer $token"}

# BOM 树（应包含 model_3d/customFields）
$resp = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/boms/$bomId/tree" -Headers @{Authorization="Bearer $token"}
```

### 6.5 回归验证

执行已通过的 P2 E2E 脚本 `e2e_p2_final.ps1`，确保 8/8 仍 PASS。

### 6.6 速率限制与并发请求验证

BOM Studio 初始化时会并发拉取分类、最近使用、收藏、物料列表、产品列表、工序路线等数据，原全局限流 `120 次/分钟` 在 iframe + 父页面双重加载场景下触发 `429` 错误，导致物料库加载失败。

**修复方案**：
1. 后端限流阈值改为可配置，默认值提升至 `300 次/分钟`（`RATE_LIMIT_MAX=300`，`RATE_LIMIT_WINDOW=1m`）。
2. 在 `backend-go/internal/config/config.go` 新增 `RateLimitMax` / `RateLimitWindow` 字段。
3. 在 `backend-go/internal/api/router/router.go` 使用配置值注册中间件，替代硬编码 `RateLimit(120, time.Minute)`。

**验证命令**：
```powershell
# 登录后连续发起 150 次请求，应全部 200
token = (登录获取 access_token)
1..150 | ForEach-Object {
  Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/products?page=1&page_size=10" `
    -Headers @{Authorization="Bearer $token"}
}
```

**浏览器验证**：
1. 刷新 `/production/bom-studio` 页面。
2. 选择项目 `PRJ-CHAIN-01`。
3. 确认控制台无 `HTTP 429` 报错，物料库成功加载（`categories: 13`，`materials loaded: 19`）。

**后续优化**：
- 当前 iframe 与父页面会各自独立请求相同接口（如分类、最近使用、收藏），造成重复请求。后续应通过 `postMessage` 由父页面统一加载后推送给 iframe，进一步降低后端压力。

---

## 7. Deliverables（交付清单）

### 代码
- [ ] `backend-go/internal/api/handler/production.go`（新增工序/子系统 handler）
- [ ] `backend-go/internal/service/production/bom_v2_service.go`（新增 ListProcessRoutes/ListSubsystems）
- [ ] `backend-go/internal/model/material_v4_test.go`（已存在，确认完整性）
- [ ] `frontend-vue/src/composables/useBomStudio.ts`（深化 onMaterialSelect/onNodeSelect + recent/favorite）
- [ ] `bom-editor-v2/bom-studio-v3.html`（V3 全量深化）
- [ ] `bom-studio-v4/bom-studio-v4.html`（V4 API 联动 + 属性面板编辑化）

### 文档
- [ ] 更新 `.trae/documents/bom-studio-dynamic-data-integration-plan.md`（追加实施记录）
- [ ] 更新 `.trae/documents/bom-studio-p2-final-report.md`（v4.2 交付清单）
- [ ] 新建 `.trae/documents/bom-studio-v4-dynamic-data-integration.md`（V4 专项）
- [ ] 新建 `bom-editor-v2/CHANGELOG.md`（v4.2 升级）
- [ ] 新建 `bom-studio-v4/CHANGELOG.md`（v4.2 升级）

### 测试
- [ ] `backend-go/internal/service/production/process_route_test.go`（新增）
- [ ] `backend-go/internal/service/production/subsystem_test.go`（新增）
- [ ] `bom-editor-v2/e2e_dynamic_v2.ps1`（V3 E2E 18 步）
- [ ] `bom-studio-v4/e2e_v4_dynamic.ps1`（V4 E2E 18 步）
- [ ] `frontend-vue/src/composables/__tests__/useBomStudio.spec.ts`（已存在，确认完整性）

---

## 8. Execution Order（执行顺序）

1. **Phase A**（基础设施）：Step 1-2 → 后端 API + useBomStudio 深化
2. **Phase B**（V3 深化）：Step 3 → Step 4 → Step 5 → Step 6 → Step 7
3. **Phase C**（V4 深化）：Step 8 → Step 9 → Step 10 → Step 11 → Step 12
4. **Phase D**（测试与文档）：Step 13 → Step 14 → Step 15

每个 Phase 完成后跑一次回归测试，确保已通过功能未回归。
