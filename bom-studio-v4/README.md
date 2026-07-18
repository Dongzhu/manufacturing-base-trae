# BOM Studio V4 (legacy 归档)

⚠️ **本目录已归档**，仅供 BomStudioEmbed.vue（嵌入式编辑器）作为兜底使用。

## 归档背景（2026-07-10）

[BomStudioView.vue](../../frontend-vue/src/views/production/BomStudioView.vue)（全屏项目级管理）已完成组件化迁移：
- BomStudioShell + BomStudioToolbar + BomStudioLeftPanel + BomStudioRightPanel
- 6 个 Vue 视图：TreeView / Canvas2DView / RelationGraphView / DecomposeView / ProcessRouteView / DiffView
- BomExplodedView3D（Three.js 真实 3D + SVG 降级）
- 全数据流闭环：Pinia store + 后端 API，无 iframe 通信

详细计划：[.trae/documents/bom-studio-component-migration-plan.md](../../.trae/documents/bom-studio-component-migration-plan.md)
实施报告：[docs/01-architecture/07-bom-data-safety-architecture.md](../../docs/01-architecture/07-bom-data-safety-architecture.md)

## 现状

- `bom-studio-v4.html` → 已归档至 `legacy/bom-studio-v4.html.archived`
- `BomStudioEmbed.vue`（嵌入式编辑器）仍使用 iframe 作为兜底，**短期保留**
- 未来计划：BomStudioEmbed 也迁移到 BomStudioShell（与全屏共用一套组件）

## 归档文件

- `legacy/bom-studio-v4.html.archived` — 原 V4 HTML（196KB 原始 JS + three.js）
- `e2e_process_route_panel.test.html` — V4 工艺路线面板 e2e 测试（保留作为历史）
- `e2e_subsystem_modal.test.html` — V4 子系统弹窗 e2e 测试（保留作为历史）
- `e2e_v4_dynamic.ps1` — V4 动态数据 e2e 脚本（保留作为历史）
- `CHANGELOG.md` — V4 历史变更记录

## Vite Middleware

`vite.config.ts` 的 `serveBomStudio` 插件仍服务于三个目录：
- `/bom-editor/` → bom-editor/（V1，已废弃）
- `/bom-editor-v2/` → bom-editor-v2/（V3，已废弃）
- `/bom-studio-v4/` → bom-studio-v4/legacy/（V4，归档兜底）

保留中间件是为了 BomStudioEmbed 仍可工作。如要彻底删除：
1. 迁移 BomStudioEmbed 到 BomStudioShell
2. 删除本目录 + `bom-editor/` + `bom-editor-v2/`
3. 移除 `serveBomStudio` 插件
