# BOM Studio V4 · 变更日志

所有版本变更记录。

## [v4.2] - 2026-07-08 · 动态数据集成

### 🎯 核心改进

将 V4 全部 UI 控件（顶部下拉 / 左侧物料库 / 属性面板 / 3D / 右键菜单）改造为**完全从后端 API 动态加载**，打通 5 条数据链路。

### ✨ 新增功能

#### 顶部下拉动态化
- 产品下拉（`#productSelect`）：从 `/production/products` 加载
- BOM 下拉（`#bomSelect`）：选中产品后从 `/production/products/{id}/boms` 联动加载
- 作用域下拉（`#scopeSelect`）：产品/项目/批次三级
- 分类下拉（`#category-filter-select`）：从物料分类聚合填充
- 子系统下拉（`#subsystem-filter-select`）：从 BOM 树动态提取
- 工序下拉（`#process-stage-filter-select`）：从 BOM 节点收集

#### 左侧物料库 Tab
- 新增"📦 物料库"Tab（与"🌳 BOM 树"平级）
- 物料搜索框：实时过滤名称/编码
- 分类标签：动态从 `materialCategories` 生成
- ⏱ 最近使用 section：20 条以内（来自 `material_recents` 表）
- ⭐ 我的收藏 section：用户级（来自 `material_favorites` 表）

#### 左↔画布双向联动
- 正向：点击左侧物料 → 画布中匹配 `materialId` 的节点高亮
- 反向：点击画布节点 → 左侧物料滚动并高亮
- 画布节点 `data-materialId` 同步联动

#### 3D 模型渲染
- `fillProp3DSection` 渲染 `model3d` 几何体
- 14 种 type 映射：box/sphere/cylinder/gear/shaft/bolt...
- 颜色 + 尺寸 + 渐变背景

#### 右键菜单联动后端
- 记录为最近使用 → `POST /purchase/materials/recents`
- 收藏 / 取消收藏 → `POST/DELETE /purchase/materials/favorites`

### 🔧 后端联动

- 物料分类 API：`GET /api/v1/purchase/materials/categories`
- 最近使用 API：`GET/POST /api/v1/purchase/materials/recents`
- 收藏 API：`GET/POST/DELETE /api/v1/purchase/materials/favorites`
- 数据模型：`MaterialFavorite`, `MaterialRecent`
- 迁移脚本：`backend-go/database/migrations/030_material_favorites_and_recents.sql`

### 📊 验证

- E2E 脚本：`bom-studio-v4/e2e_v4_dynamic.ps1`
- E2E 通过率：**20/20 PASS (100%)**
- 报告：`d:/dev/manufacturing-base-trae/.trae/artifacts/v4_dynamic_e2e_report.json`

### 🐛 Bug 修复

- BOM 树数据映射：使用后端 `code` 字段作为 `materialId` 解决联动失效
- BOM 树响应格式：支持数组 `[rootNode, ...]` 和对象两种格式
- API 路径拼接：使用相对路径 + `API_BASE` 跨环境兼容

### 📚 文档

- 专项报告：`.trae/documents/bom-studio-v4-dynamic-data-integration.md`
- 集成计划：`.trae/documents/bom-studio-deep-dynamic-integration-plan-v4.2.md`
- 交付报告：`.trae/documents/bom-studio-v4.2-dynamic-integration-delivery.md`

---

## [v4.1] - 2026-07-08 · 完整字段保存

- BOMItem 模型增加 `Spec` 字段
- BOMItemInput 补齐 21 个业务字段
- `flattenBOMToItems` 输出 30+ 字段
- E2E 验证：`backend-go/e2e_bom_v42_fields.ps1` (40 PASS)

---

## [v4.0] - 2026-07-02 · 多视图重构

- 5 种视图：结构树 / 2D 画布 / 3D 组装 / 工艺 / 对比
- 右侧属性面板（属性/成本/关联 三 Tab）
- 右键菜单（新增/编辑/复制/删除/反查/替换/关键件）
- 物料 Modal（新增/编辑）
- 3D 视图（爆炸/旋转/标注/组装动画）
- 反查、校验、导出
