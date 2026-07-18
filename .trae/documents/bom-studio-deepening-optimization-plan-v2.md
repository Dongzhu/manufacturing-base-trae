# BOM Studio 深化优化方案 v2.0

## 1. 用户体验优化（UX）

### 1.1 全局 Loading 状态
- `BomStudioView`/`BomStudioEmbed`：添加 timeout 提示和重试按钮
- `BomHierarchyTree`：添加节点级加载占位
- `ConsistencyPanel`：完成态反馈（带时间戳）
- `bom/index.vue`：tab 切换过渡、骨架屏

### 1.2 操作反馈
- 保存/删除/复制/导入操作添加 toast 通知
- 失败时显示可重试错误提示
- 关键操作添加确认弹窗

### 1.3 键盘快捷键
- `Ctrl+S` 保存当前BOM
- `Esc` 关闭弹窗
- `Tab` 在标签页间切换
- `Ctrl+K` 全局搜索

## 2. 性能优化

### 2.1 后端分页
- `ListProjectBOMs/BatchBOMs/ProductBOMs` 添加 `page/size` 参数
- 数据库索引：`boms(bom_scope, deleted_at, created_at)` 复合索引
- `bom_items(bom_id, item_no)` 索引

### 2.2 N+1 查询治理
- `ListChildBOMs`、`ExpandBOM` 使用 JOIN + 批量加载
- `BOMRelations` 关系图预加载

### 2.3 前端缓存
- BOM 列表使用 `shallowRef` + TTL
- 重复请求合并（in-flight dedup）
- 路由级代码分割

## 3. 界面交互优化

### 3.1 一致性设计
- 统一错误/成功 toast
- 统一加载动画
- 统一按钮状态（loading/disabled/active）

### 3.2 布局优化
- 层级树侧边栏支持拖拽宽度
- 数据表支持列宽持久化
- 响应式断点

## 4. 数据处理增强

### 4.1 批量操作
- 批量编辑物料（多选 + 批量更新数量/单价）
- 批量删除（二次确认）
- 批量复制BOM

### 4.2 导入导出
- 支持 Excel 格式导入（使用 `xlsx` 库）
- 支持导出 BOM 到 Excel/CSV/JSON
- 导入时字段映射 + 数据校验

### 4.3 数据校验
- 服务端 Zod/validator 风格校验
- 前端表单即时校验
- 物料编码去重校验

## 5. 新功能扩展

### 5.1 全局搜索（高优先级）
- `Ctrl+K` 唤起搜索框
- 跨BOM、物料、项目的统一搜索
- 搜索结果高亮显示

### 5.2 撤销/重做（Undo/Redo）
- 维护操作历史栈（最多 50 步）
- `Ctrl+Z` 撤销 / `Ctrl+Y` 重做
- 历史记录可视化

### 5.3 冲突解决
- 检测同一BOM并发编辑
- 提示用户并提供"强制覆盖"或"查看差异"选项

### 5.4 BOM模板库
- 预置常用BOM模板
- 用户可保存为自定义模板
- 从模板一键创建BOM

## 6. 质量保障

### 6.1 单元测试
- 后端：使用 Go testing + testify，覆盖率 ≥80%
- 前端：使用 Vitest + Vue Test Utils，关键 composable 覆盖

### 6.2 集成测试
- 关键 API 端到端测试
- 数据库事务测试

### 6.3 代码审查
- 实施 checklist：可读性/性能/安全/可测试性
- PR 模板化

---

## 实施优先级

| 优先级 | 任务 | 预估影响 |
|-------|------|---------|
| P0 | 全局 Loading 状态 + 操作反馈 | UX 即时提升 |
| P0 | 后端分页（ListBOMs 系列） | 性能风险最高 |
| P1 | 全局搜索 `Ctrl+K` | 效率提升 |
| P1 | 批量操作（多选） | 大幅减少重复操作 |
| P1 | 导入导出 Excel | 用户强烈需求 |
| P2 | 撤销/重做 | 编辑安全感 |
| P2 | BOM 模板库 | 初始化加速 |
| P2 | 并发冲突解决 | 数据安全 |
| P3 | 单元测试覆盖 | 长期质量 |