# 表格溢出与列宽全面修复方案

## Context（背景）

用户反馈：**所有页面的表格都向右溢出，列宽和布局不合理**。

经过全面排查（浏览器实测 + 全 52 个 `NDataTable` 审计），定位了三层叠加的根因：

1. **外层 overflow 链过于激进，把表格裁掉了**：
   - `d:\dev\manufacturing-base-trae\frontend-vue\src\layouts\AppShell.vue:524` `.app-content { overflow-x: hidden }`
   - `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\page.css:199` `.page { overflow-x: hidden }`
   - `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\page.css:170-175` `.n-card__content { overflow: hidden }`
   - `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\page.css:177-188` `.n-data-table-wrapper { max-width: 100% }`
   - 结果：即使表格内部需要横向滚动，滚动条也被外层吞掉，呈现为「右半边被裁」。

2. **`scroll-x` 值普遍偏小或缺失**：
   - 52 个 `NDataTable` 中，超过 20 个 `scroll-x` 小于列宽之和
   - 多个文件根本没有传 `scroll-x`，列被挤压
   - `fixed: 'right'` 的列（操作列）会再加宽视觉宽度，原 `scroll-x` 没算进去
   - 例：`project/ProjectListView.vue:183` `scroll-x=800`、列总宽 ≈ 870、操作列 170 固定在最右 → 视觉总宽 ≈ 970，整张表超出容器。

3. **没有按列宽自动算 `scroll-x` 的工具**：每个文件手工填值，维护成本高、容易过期。

目标：让 **`.table-wrap` 成为唯一的横向滚动宿主**；提供 `useScrollX` 工具自动算 `scroll-x`；逐个修正偏小的值。

---

## 实施计划

### 第 1 步：全局 CSS 改造（`page.css` + `AppShell.vue`）

#### 1.1 `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\page.css`

- **移除 `.page` 的 `overflow-x: hidden`**（第 196-200 行），保留 `max-width: 100%; min-width: 0`。
- **`.table-wrap` / `.table-scroll` 强化为唯一滚动宿主**：
  ```css
  .table-wrap,
  .table-scroll {
    position: relative;
    display: block;
    isolation: isolate;
    width: 100%;
    max-width: 100%;
    min-width: 0;
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior-x: contain;
  }
  ```
- **放宽 `.n-data-table-wrapper` 的约束**（第 177-188 行），去掉 `max-width: 100%`，让按列宽算出的 `scroll-x` 生效。
- **新增 `.table-wrap--auto` / `.table-scroll--auto` 修饰类**：当用 `useScrollX` 时启用，内部 `n-data-table` 的 `max-width` 置 `none`。
- **`.n-card__content` 在 `.table-wrap` 内部不再裁切**：
  ```css
  .page .n-card.table-wrap :deep(.n-card__content),
  .dashboard .n-card.table-wrap :deep(.n-card__content) {
    overflow: visible;
    min-width: 0;
    max-width: 100%;
  }
  ```
- 在 `body` 上加一道兜底 `body { overflow-x: hidden; }`（写在 `page.css` 顶部 `:root` 后或单独块），防止其它长串字符撑爆。

#### 1.2 `d:\dev\manufacturing-base-trae\frontend-vue\src\layouts\AppShell.vue`

- 第 526 行：`.app-content { overflow-x: hidden }` → `.app-content { overflow-x: clip }`
- 含义：仍约束整页不出横向滚动条，但不再吞掉内部 `.table-wrap` 的滚动事件。
- 若 `browserslist` 包含 Safari < 16，回退到 `overflow-x: hidden` + `contain: layout`。
- 同步检查 `.app-content` 内部 `padding` 与 `box-sizing` 配合，不影响现有响应式。

#### 1.3 不动的部分

- `.page-header`、`.detail-grid`、`.dashboard-*` 的现有规则保持不变。
- 响应式 `@media` 断点不动。
- 其它样式（buttons、bom-theme、responsive）保持原状。

---

### 第 2 步：新增 `useScrollX` 组合式函数

#### 2.1 新文件 `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useScrollX.ts`

- 导出两个 API：
  - `useScrollX(columns, options?)` → `ComputedRef<number>`
  - `calcScrollXFromColumns(columns, options?)` → `number`（纯函数，便于测试 / 复用）
- 输入：`DataTableColumns<unknown>` 数组（或 `ComputedRef`）
- 逻辑：
  - 对每列取 `width` > `minWidth` > 默认（120）
  - `type: 'selection' | 'expand' | 'index'` 走各自默认值（48 / 40 / 60）
  - 检测 `fixed === 'right'`，额外加 `fixedRightPadding`（默认 32）
  - 加 `tablePadding`（默认 16）兜底
  - 用 `minWidth=720` / `maxWidth=1600` 截断
- 选项接口 `ScrollXOptions`：`minWidth, maxWidth, fixedRightPadding, defaultColWidth, tablePadding`

#### 2.2 新文件 `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useScrollX.test.ts`

单元测试覆盖：
- 空列 → 返回 `minWidth`
- `width` / `minWidth` / 无宽三种列混用 → 正确求和
- `fixed: 'right'` 累加 padding
- `maxWidth` 截断
- 计算列（来自 `useBreakpoints`）随视口重算

---

### 第 3 步：逐文件修正 `scroll-x`

按严重度分组更新，每组都遵循「就地改最小必要行」原则。

#### Group A：未达标（`scroll-x` < 列总宽）— 必须改

| 文件 | 现状 | 新值（建议） | 行号 |
|---|---|---|---|
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\project\ProjectListView.vue` | `isMobile ? 940 : 800` | 迁移到 `useScrollX` | L181 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\contracts\ContractHubView.vue` | `isMobile ? 960 : 1080` | 迁移到 `useScrollX` | L289 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\logistics\CustomerListView.vue` | `760` | `1000` 或迁移 | L188 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\quality\InspectionListView.vue` | `680` | `820` | L165 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\quality\QualityTemplateListView.vue` | `680` | `740` | L171 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\templates\ReportSealListView.vue` | `600` | `720` | L128 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\BOMListView.vue` | `560` | `680` | L148 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\warehouse\InventoryView.vue` (inv) | `480` | `560` | L187 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\warehouse\InventoryView.vue` (tx) | `620` | `760` | L213 |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\field\FieldRecordListView.vue` | `isMobile ? 720 : undefined` | 迁移到 `useScrollX` | L136 |

#### Group B：缺失（没传 `scroll-x`）— 必须补

| 文件 | 现状 | 新值 |
|---|---|---|
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\ProductListView.vue` | 缺失 | `640` 或 `useScrollX` |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\field\FieldDeliveryDashboardView.vue` | 缺失 | `760` |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\BomV2View.vue`（12 个表格） | 大多缺失 | 按表格大小分别给最小值，或迁移到 `useScrollX` |

#### Group C：临界值 — 建议升级到 `useScrollX`

| 文件 | 现状 | 建议 |
|---|---|---|
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\DashboardView.vue` | `isMobile ? 580 : 720` | `useScrollX` |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\production\ProductionOrderListView.vue` | `isMobile ? 640 : 760` | `useScrollX` |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\warehouse\OutboundView.vue` | `isMobile ? 720 : undefined` | `useScrollX` |
| `d:\dev\manufacturing-base-trae\frontend-vue\src\views\finance\InvoiceListView.vue` | `isMobile ? 720 : 720`（冗余） | 迁移 `useScrollX` |

#### 迁移模式（Group A / B / C 中标 "迁移" 的文件）

```diff
+ import { useScrollX } from '@/composables/useScrollX'
  const { isMobile } = useBreakpoints()
+ const scrollX = useScrollX(columns, { fixedRightPadding: 32, maxWidth: 1600 })

- :scroll-x="isMobile ? 940 : 800"
+ :scroll-x="scrollX"

- <div class="glass-card table-wrap">
+ <div class="glass-card table-wrap table-wrap--auto">
```

---

### 第 4 步：验证

#### 4.1 类型 & 单测

```bash
cd d:\dev\manufacturing-base-trae\frontend-vue
npx vue-tsc --noEmit -p tsconfig.json
npx vitest run useScrollX
```

#### 4.2 浏览器视觉巡检

打开 `http://localhost:15059` 依次访问以下页面，在 **1280×800 / 1440×900 / 1680×1050 / 1920×1080 / 390×844** 视口下确认：

- `/dashboard`：底部"最近动态"表格
- `/projects`："项目管理"页（操作列固定右）
- `/contracts`："合同管理"页（11 列）
- `/contracts/archive`："合同档案"
- `/production/orders`："生产工单"
- `/production/bom-v2`："三级 BOM 管理"（7 个 tab，每个都查）
- `/production/boms`："BOM 管理"
- `/quality/inspections`："检验列表"
- `/warehouse/inventory` / `/warehouse/outbound`
- `/finance/payments`、`/finance/invoices`、`/finance/cash-receipts`
- `/logistics/customers`、`/logistics/shipments`
- `/purchase/orders`、`/purchase/materials`、`/purchase/suppliers`
- `/field/installations`（`FieldRecordListView`）
- `/templates/report-seals`
- `/settings/users`

每页确认：
1. 表格头部不超出卡片可视宽度
2. 操作列（最右）完整可见，按钮不被裁
3. 1280px 视口下，`.table-wrap` 出现**内部**横向滚动条，整页不出现滚动条
4. 1024px 视口下整页不出现横向滚动条
5. 移动端（390px）显示 `← 左右滑动查看更多列 →` 提示与右边缘渐变遮罩

#### 4.3 验收清单

- [ ] 浏览器中 8 个核心页面的表格右边缘操作列完整可见
- [ ] 1280px 视口下整页 `body.scrollWidth == viewport.width`
- [ ] `.table-wrap` 在窄视口下出现内部滚动条
- [ ] `vue-tsc` 0 错误
- [ ] `useScrollX.test.ts` 全过

---

## 关键修改文件

- `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\page.css`（CSS 规则调整）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\layouts\AppShell.vue`（`.app-content` overflow）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useScrollX.ts`（新增）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useScrollX.test.ts`（新增）
- 14+ view 文件（按上述 Group A/B/C 修改 `scroll-x`）

## 复用的现有工具

- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useBreakpoints.ts`（视口判断）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\composables\useListTable.ts`（已包含的表格逻辑保持不变）
- `d:\dev\manufacturing-base-trae\frontend-vue\src\styles\responsive.css`（响应式断点不动）

## 风险

- `overflow-x: clip` 在 Safari < 16 不支持 → 必要时回退 `hidden` + `contain: layout`（在 `browserslist` 中验证）。
- 移除 `.page` 的 `overflow-x: hidden` 需确保 `body` 兜底（已在 1.1 加 `body { overflow-x: hidden }`）。
- `useScrollX` 对大量 `minWidth`-only 列会偏大 → `maxWidth=1600` 截断。
- 14+ 文件批量改动 → 严格按 Group 顺序执行，每组后立即跑 `vue-tsc` 确认。
