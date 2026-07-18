# Phase 1 修复前快照

> **快照日期**: 2026-06-26
> **快照范围**: 计划被本版本(v1.7.2-correction-phase1)修改的文件

## 1. 已快照的文件清单

| 文件 | 原始内容摘要 | 计划改动 |
|------|--------------|----------|
| `frontend-vue/src/config/processFlow.ts` | 含 `import { DEMO_PROJECTS as _P, DEMO_BATCHES as _B } from '@/api/demo/seed-data'` (第 622 行) | 解耦 mock 依赖,改为占位空实现 |

## 2. 未快照(不修改)的文件

- `frontend-vue/src/router/index.ts` — 路由表完整,无需修改
- `frontend-vue/src/composables/useNavigation.ts` — 导航合并逻辑正常
- `frontend-vue/src/layouts/AppShell.vue` — 侧栏布局正常
- `frontend-vue/src/config/navIcons.ts` — 缩略图基本完整,Phase 1 仅做验证
- `frontend-vue/src/api/demo/seed-data.ts` — **保留不动**(原始 mock 文件不删)
- 任何 `docs/` 01-10 目录的原始文档 — **保留不动**

## 3. 快照原则

- **不删除任何文件**;
- **不修改 docs/01-10 原始文档**;
- 只对生产代码路径(`frontend-vue/src/config/processFlow.ts`)做**最小化修正**;
- 修正后保留原文件所有 import / export,只调整 mock 注入点。

---

**快照结束**。
