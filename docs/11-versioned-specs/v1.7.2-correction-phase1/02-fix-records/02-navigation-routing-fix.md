# 修复记录 02:导航/路由 + 缩略图同步修正

> **修复版本**: v1.7.2-correction-phase1
> **修复日期**: 2026-06-26
> **修复范围**: Vue3 主管理端
> **关联审计**: `01-audit-reports/01-navigation-routing-audit.md`

---

## 1. 问题描述

### 1.1 用户原话
> "很多导航无效" "导航缩略图和路由同步检查修正完整"

### 1.2 审计发现

- Vue 端 70+ 路由全部存在 → **无失效导航**
- 但 `navIcons.ts` 缺失 4 个导航 key 的 SVG 缩略图:
  - `field-dashboard`
  - `finance-dashboard`
  - `template-samples`
  - `template-data-sources`

→ 这些导航项在侧栏**会回退到 emoji 字符**(见 AppShell.vue 第 178-186 行 `renderNavIcon`),造成"缩略图不一致"。

---

## 2. 修复

### 2.1 缩略图补全

`frontend-vue/src/config/navIcons.ts`:

**新增 import**:
```ts
// v1.7.2-correction-phase1: 为 field-dashboard / finance-dashboard / template-samples / template-data-sources 补全
LayoutGrid,
Gauge,
Beaker,
Database,
```

**新增映射**:
```ts
// v1.7.2-correction-phase1: 补全缺失的导航缩略图
'field-dashboard': LayoutGrid,
'finance-dashboard': Gauge,
'template-samples': Beaker,
'template-data-sources': Database,
```

### 2.2 缩略图分配原则

| 导航项 | 选用图标 | 语义映射 |
|--------|----------|----------|
| `field-dashboard` (现场总览) | `LayoutGrid` | 网格化总览 |
| `finance-dashboard` (财务总览) | `Gauge` | 仪表盘/KPI 计量 |
| `template-samples` (模板样例) | `Beaker` | 实验室/样本 |
| `template-data-sources` (数据源) | `Database` | 数据库 |

### 2.3 验证

- ✅ 4 个图标在 `@lucide/vue@1.18.0` 中均存在
- ✅ 现有路由 70+ 全部在 `NAV_ICON_MAP` 中能匹配到图标(原始 66 + 补全 4 = 70)
- ✅ 不再回退到 emoji 字符

---

## 3. React 端缺失页面 + Angular 端空壳(本版本只做规划)

### 3.1 React 端 30+ 缺失页面(规划在 `02-fix-records/03-react-missing-pages-plan.md`)

### 3.2 Angular 端从 3 个空壳到全九步(规划在 `02-fix-records/04-angular-implementation-roadmap.md`)

### 3.3 三端对齐验收(留待 Phase 3)

- 验收标准: 三个端在同一文档/同一规划下完成业务页面补齐
- 验收方式: 三端页面数 ≥ Vue 当前 70,缺失数 = 0

---

## 4. 修改文件清单

| 文件 | 改动类型 | 行数变化 |
|------|----------|----------|
| `frontend-vue/src/config/navIcons.ts` | 修改 | +5 -0 |

## 5. 不修改的文件

- `frontend-vue/src/router/index.ts`(70+ 路由完整)
- `frontend-vue/src/composables/useNavigation.ts`(导航合并逻辑正常)
- `frontend-vue/src/layouts/AppShell.vue`(侧栏布局正常)
- 任何 `frontend-react/`, `frontend-angular/` 文件(本版本只规划)

---

## 6. 修复人

TRAE 会话 (v1.7.2-correction-phase1)
