# BOM Studio V3 (bom-editor-v2) · 变更日志

## [v4.2 同步] - 2026-07-08 · 动态数据集成

V3 与 V4 同步 v4.2 动态集成改造，所有功能在 V3 中同样可用。

### ✨ 新增功能

#### 顶部下拉扩展
- 在原有产品/BOM 下拉基础上，新增：
  - 作用域下拉（`#scope-select`）
  - 分类下拉（`#category-filter-select`）
  - 子系统下拉（`#subsystem-filter-select`）
  - 工序下拉（`#process-stage-filter-select`）

#### 属性面板完整字段
- 单价、备件率、自制/外购、关键件
- 工序/子工序下拉、位置号
- 3D 缩略图、物料图标、颜色色块
- 备注 textarea

#### 左↔画布双向联动
- `findNodesByMaterialId` - 递归查找
- `highlightCanvasNode` - 临时高亮 3 秒
- `scrollComponentListToMaterial` - 滚动
- `highlightComponentListItem` - 左侧高亮

#### 3D 模型 + 扩展字段
- `render2DCanvas` 节点显示 3D 缩略图
- `update3DScene` 使用 `node.model3d` 渲染
- customFields 键值对在 3D 信息面板显示

#### 右键菜单 + 收藏/最近使用
- 画布节点右键菜单（新增子/替换/复制/关键件/删除）
- 左侧"最近使用" Tab（localStorage 暂存）
- 左侧"收藏" Tab（联动后端 API）

### 📊 验证

- E2E 验证：与 V4 共用 `bom-studio-v4/e2e_v4_dynamic.ps1` 覆盖后端 API
- V3 单元测试：`frontend-vue/src/composables/__tests__/useBomStudio.spec.ts`

### 📚 文档

- 集成计划：`.trae/documents/bom-studio-deep-dynamic-integration-plan-v4.2.md`

---

## [v3.x 历史版本]

v3.x 系列累计提供：动态产品/BOM下拉、拖放添加物料、属性编辑、BOM树搜索、撤销/重做、乐观锁与冲突解决、模板库、3D视图等。详见 `.trae/documents/` 下的 `bom-studio-p2-*.md` 系列报告。
