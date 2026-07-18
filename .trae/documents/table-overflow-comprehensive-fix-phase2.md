# 表格溢出全面修复计划

## 摘要

继续完成"所有页面的表格都向右溢出"的全量修复。前期已完成：
- `useScrollX` 组合式函数 + 单测（10/10 通过）
- 全局 CSS 改造（`.table-wrap--auto` / `.table-scroll--auto` + `.page overflow-x: visible`）
- AppShell `.app-content` 横向滚动由 `hidden` 改为 `clip`
- Group A（4 个视图）已迁移到 useScrollX：ContractHubView、CustomerListView、InspectionListView、QualityTemplateListView

本计划继续推进 Group B（硬编码 scroll-x）升级 + Group C（缺失 scroll-x）补齐 + 验证回归，覆盖剩余约 **35+ 个页面**，确保所有 NDataTable 均通过 useScrollX 自动计算 scroll-x。

---

## 当前状态分析

### 已完成（Group A）
| 文件 | 状态 |
| --- | --- |
| `views/contracts/ContractHubView.vue` | ✅ 已用 useScrollX + `table-wrap--auto` |
| `views/logistics/CustomerListView.vue` | ✅ 已用 useScrollX + `table-wrap--auto` |
| `views/quality/InspectionListView.vue` | ✅ 已用 useScrollX + `table-wrap--auto` |
| `views/quality/QualityTemplateListView.vue` | ✅ 已用 useScrollX + `table-wrap--auto` |

### Group B：硬编码 scroll-x（需升级为 useScrollX）
| 文件 | 当前 scroll-x | 备注 |
| --- | --- | --- |
| `views/project/ProjectListView.vue` | `isMobile ? 860 : 940` | 已有 `table-wrap`，需切换为 useScrollX |
| `views/finance/InvoiceListView.vue` | `720` | 升级 |
| `views/DashboardView.vue` | `isMobile ? 580 : 720` | 升级 |
| `views/production/ProductionOrderListView.vue` | `isMobile ? 640 : 760` | 升级 |
| `views/logistics/SalesOrderDetailView.vue` | `isMobile ? 480 : 420`（异常值） | 升级 |
| `views/production/BOMDetailView.vue` | `440` | 升级 |
| `views/purchase/PurchaseOrderDetailView.vue` | 待查 | 升级 |
| `views/project/BatchDetailView.vue` | 待查 | 升级 |
| `views/warehouse/OutboundView.vue` | 待查 | 升级 |
| `views/warehouse/InventoryView.vue` | 待查 | 升级 |
| `views/field/FieldRecordListView.vue` | 待查 | 升级 |
| `views/logistics/DeliveryReceiptListView.vue` | 待查 | 升级 |
| `views/logistics/ShipmentListView.vue` | 待查 | 升级 |
| `views/finance/PaymentListView.vue` | 待查 | 升级 |
| `views/templates/ReportSealListView.vue` | 待查 | 升级 |
| `views/templates/CustomTemplateListView.vue` | 待查 | 升级 |
| `views/settings/UserListView.vue` | 待查 | 升级 |
| `views/settings/RolePermissionView.vue` | 待查 | 升级 |
| `views/finance/ProjectSettlementListView.vue` | 待查 | 升级 |
| `views/finance/InvoiceTemplateListView.vue` | 待查 | 升级 |
| `views/finance/GoodsSettlementListView.vue` | 待查 | 升级 |
| `views/finance/CustomsPaymentListView.vue` | 待查 | 升级 |
| `views/finance/CashReceiptListView.vue` | 待查 | 升级 |
| `views/finance/CashReceiptList.vue` | 待查 | 升级 |
| `views/contracts/ContractArchiveView.vue` | 待查 | 升级 |
| `views/contracts/ContractScanView.vue` | 待查 | 升级 |
| `views/contract/ContractTemplateListView.vue` | 待查 | 升级 |
| `views/purchase/MaterialListView.vue` | 待查 | 升级 |
| `views/production/BOMListView.vue` | 待查 | 升级 |
| `views/finance/InvoiceDesignListView.vue` | 待查 | 升级 |
| `views/production/ProductListView.vue` | 待查 | 升级 |
| `views/purchase/SupplierListView.vue` | 待查 | 升级 |
| `views/finance/PurchaseInvoiceListView.vue` | 待查 | 升级 |
| `views/logistics/SalesOrderListView.vue` | 待查 | 升级 |
| `views/purchase/PurchaseOrderListView.vue` | 待查 | 升级 |
| `views/project/ProjectDetailView.vue` | 待查 | 升级 |
| `views/field/FieldDeliveryDashboardView.vue` | 待查 | 升级 |

> 说明：执行时通过 Grep 二次校验实际 scroll-x 数值与文件状态，未列出的文件若发现使用 scroll-x 也一并处理。

### 关键基础设施（已就绪）
- `composables/useScrollX.ts`（`calcScrollXFromColumns` + `useScrollX`，支持 ComputedRef 响应式列）
- `composables/useScrollX.test.ts`（10 个单元测试覆盖所有边界）
- `styles/page.css`：
  - `.table-wrap--auto` 容器 `overflow-x: auto` + 内部 `n-data-table` 的 `max-width: none`
  - `.page overflow-x: visible`（允许内层容器提供横向滚动）
  - 移动端 < 1023px 的"← 左右滑动查看更多列 →"提示
- `layouts/AppShell.vue` `.app-content` 改为 `overflow-x: clip`，外层 body 保留 `overflow-x: hidden` 兜底

---

## 实施计划

### 阶段 1：Group B 全量升级（硬编码 → useScrollX）

对每个 Group B 文件，**统一执行**以下 3 个变更：

1. **新增 import**
   ```ts
   import { useScrollX } from '@/composables/useScrollX'
   ```

2. **替换 scroll-x 绑定**
   ```ts
   // 旧
   :scroll-x="isMobile ? 860 : 940"
   // 新
   :scroll-x="scrollX"
   ```
   文件末尾（`<script setup>` 末尾，`onMounted` 之后或 columns 定义后）添加：
   ```ts
   const scrollX = useScrollX(columns, { fixedRightPadding: 48, maxWidth: 1800 })
   ```
   > 若列数较少可省略 `maxWidth`，或调小 `maxWidth: 1200`；固定右侧操作列的视图需保留 `fixedRightPadding`。

3. **容器加 `table-wrap--auto`**
   - 若已有 `table-wrap` 容器 → 追加 `table-wrap--auto` 类
   - 若没有外层包 → 在 `<NDataTable>` 外加 `<div class="table-wrap table-wrap--auto">`
   - 若已是 `<NCard class="table-wrap">` → 改为 `class="table-wrap table-wrap--auto"`

**具体文件改动清单**（按目录分组）：

#### production/
- `views/production/ProductListView.vue` — import + scrollX + table-wrap--auto
- `views/production/ProductionOrderListView.vue` — 同上
- `views/production/BOMListView.vue` — 同上
- `views/production/BOMDetailView.vue` — 同上
- `views/production/BomV2View.vue` — 同上（12 个内嵌表格，逐个检查）
- `views/production/ProductionOrderDetailView.vue` — 若有 NDataTable
- `views/production/ProductDetailView.vue` — 若有 NDataTable

#### project/
- `views/project/ProjectListView.vue` — 替换 isMobile ? 860 : 940
- `views/project/BatchDetailView.vue` — 升级
- `views/project/ProjectDetailView.vue` — 升级

#### finance/
- `views/finance/InvoiceListView.vue` — 升级
- `views/finance/PaymentListView.vue` — 升级
- `views/finance/PurchaseInvoiceListView.vue` — 升级
- `views/finance/InvoiceTemplateListView.vue` — 升级
- `views/finance/InvoiceDesignListView.vue` — 升级
- `views/finance/ProjectSettlementListView.vue` — 升级
- `views/finance/GoodsSettlementListView.vue` — 升级
- `views/finance/CustomsPaymentListView.vue` — 升级
- `views/finance/CashReceiptListView.vue` — 升级
- `views/finance/CashReceiptList.vue` — 升级
- `views/finance/CashReceiptHubView.vue` — 若有
- `views/finance/ReceiptHubView.vue` — 若有
- `views/finance/FinanceDashboardView.vue` — 若有

#### purchase/
- `views/purchase/SupplierListView.vue` — 升级
- `views/purchase/MaterialListView.vue` — 升级
- `views/purchase/PurchaseOrderListView.vue` — 升级
- `views/purchase/PurchaseOrderDetailView.vue` — 升级

#### logistics/
- `views/logistics/SalesOrderListView.vue` — 升级
- `views/logistics/SalesOrderDetailView.vue` — 升级（含异常值 420/480）
- `views/logistics/ShipmentListView.vue` — 升级
- `views/logistics/DeliveryReceiptListView.vue` — 升级

#### contracts/
- `views/contracts/ContractArchiveView.vue` — 升级
- `views/contracts/ContractScanView.vue` — 升级
- `views/contract/ContractTemplateListView.vue` — 升级

#### templates/
- `views/templates/CustomTemplateListView.vue` — 升级
- `views/templates/ReportSealListView.vue` — 升级

#### settings/
- `views/settings/UserListView.vue` — 升级
- `views/settings/RolePermissionView.vue` — 升级

#### warehouse/
- `views/warehouse/OutboundView.vue` — 升级
- `views/warehouse/InventoryView.vue` — 升级

#### field/
- `views/field/FieldRecordListView.vue` — 升级
- `views/field/FieldDeliveryDashboardView.vue` — 升级

#### dashboard/
- `views/DashboardView.vue` — 升级（含 isMobile ? 580 : 720）

---

### 阶段 2：测试文件断言同步

**仅当**测试文件中显式断言 `:scroll-x="940"` / `"720"` / `"440"` 等具体数字，且升级后会失败时，才需要更新。检查并更新：
- `views/project/ProjectListView.test.ts`
- `views/finance/InvoiceListView.test.ts`
- `views/DashboardView.test.ts`
- `views/production/ProductionOrderListView.test.ts`
- `views/purchase/SupplierListView.test.ts`
- `views/purchase/MaterialListView.test.ts`
- `views/field/FieldRecordListView.test.ts`
- `views/field/FieldDeliveryDashboardView.test.ts`
- `views/warehouse/OutboundView.test.ts`
- `views/warehouse/InventoryView.test.ts`
- `views/templates/ReportSealListView.test.ts`
- `views/templates/CustomTemplateListView.test.ts`
- `views/templates/TemplateDataSourceManager.test.ts`
- `views/templates/TemplateSampleStudio.test.ts`
- `views/settings/UserListView.test.ts`
- `views/settings/RolePermissionView.test.ts`
- `views/settings/SignatureManageView.test.ts`
- `views/settings/SystemParamsView.test.ts`
- `views/production/ProductListView.test.ts`
- `views/production/BOMListView.test.ts`
- `views/production/BOMDetailView.test.ts`
- `views/finance/*ListView.test.ts`（多个）
- `views/logistics/*ListView.test.ts`、`*DetailView.test.ts`
- `views/contracts/*View.test.ts`
- `views/contract/ContractTemplateListView.test.ts`
- `views/purchase/PurchaseOrderListView.test.ts`、`PurchaseOrderDetailView.test.ts`
- `views/project/ProjectDetailView.test.ts`、`BatchDetailView.test.ts`、`ProjectFormView.test.ts`
- `views/quality/InspectionListView.test.ts`、`QualityTemplateListView.test.ts`

**处理策略**：将硬编码 `expect(...).toContain(':scroll-x="720"')` 改为 `expect(...).toMatch(/:scroll-x="\[\d+, \d+\]"|:scroll-x="scrollX"/)` 或断言 scrollX 存在即可，避免耦合到具体像素。

---

### 阶段 3：验证与回归

执行顺序（每步若失败立即修复，不累积到下一步）：

1. **TypeScript 类型检查**
   ```bash
   cd d:\dev\manufacturing-base-trae\frontend-vue
   npx vue-tsc --noEmit
   ```
   期望：0 error

2. **单元测试**
   ```bash
   npx vitest run
   ```
   期望：useScrollX 10 个 + 其它既有测试 0 failure

3. **构建检查**
   ```bash
   npx vite build
   ```
   期望：构建成功，无 chunk size warning 异常

4. **浏览器回归**（dev server 已运行）
   访问以下页面，验证表格**无横向溢出**且滚动条仅出现在表格内部：
   - `http://localhost:5173/projects`（ProjectListView）
   - `http://localhost:5173/contracts`（ContractHubView）
   - `http://localhost:5173/quality/inspections`（InspectionListView）
   - `http://localhost:5173/quality/templates`（QualityTemplateListView）
   - `http://localhost:5173/logistics/customers`（CustomerListView）
   - `http://localhost:5173/production/products`（ProductListView）
   - `http://localhost:5173/production/orders`（ProductionOrderListView）
   - `http://localhost:5173/production/boms`（BOMListView）
   - `http://localhost:5173/finance/invoices`（InvoiceListView）
   - `http://localhost:5173/dashboard`（DashboardView）
   - `http://localhost:5173/purchase/suppliers`（SupplierListView）
   - `http://localhost:5173/logistics/shipments`（ShipmentListView）
   - `http://localhost:5173/warehouse/inventory`（InventoryView）

   **判定标准**：
   - 表格在 1280px / 1440px / 1920px 三种宽度下均**不撑破外层容器**
   - 列宽合理（窄列 < 80px、中列 100~160px、宽列 200~280px、操作列 160~200px）
   - 移动端（< 1024px）显示"← 左右滑动查看更多列 →"提示
   - 无意外的 `body` 横向滚动条

---

## 假设与决策

### D1: 列宽策略
- **不调整现有列宽**：保留每列已声明的 `width` / `minWidth` 值，仅替换 scroll-x 计算方式
- 原因：用户原文是"全面检查修正"，主要是"溢出"和"布局不合理"。但若发现明显的列宽不合理（如 > 400px 的中文列、< 60px 的状态列），则在该文件内同步修正
- 决策：执行时按需纠正，不主动大改列宽

### D2: maxWidth 默认值
- Group A 已使用 `maxWidth: 1800`（ContractHubView）
- Group B 多数列数 < 10，默认 `maxWidth: 1600` 即可
- 宽表（> 12 列）显式传 `maxWidth: 1800` 或更高

### D3: 固定右侧 padding
- 有 `fixed: 'right'` 操作列的视图：`fixedRightPadding: 48`（与 Group A 保持一致）
- 无固定列的视图：省略，使用默认值 32

### D4: 容器类替换
- 已用 `table-wrap` 的：追加 `table-wrap--auto` 类
- 直接 `<NCard>` 包表格的：保持 `class="table-wrap table-wrap--auto"` 在 NCard 上
- 无任何容器的：外加 `<div class="table-wrap table-wrap--auto">`

### D5: 不触碰 BOM Studio 内部组件
- `views/bom/components/studio/*` 等 BOM Studio 内部组件若用了 NDataTable，但属于画布/关系图/审计日志子组件，且与主列表溢出问题无关
- 仅处理其父视图 `BomStudioView.vue` 中可能含的列表表格
- 其他子组件保持原样，避免破坏 iframe 替代迁移计划

### D6: 详细页（如 BOMDetailView、SalesOrderDetailView）的子表格
- 这些表格列数通常较少（5~8 列），仍应用 useScrollX
- 容器类是 `table-scroll-area` / `table-scroll` 的：追加 `table-scroll--auto`

---

## 验证步骤（与阶段 3 对齐）

1. ✅ `npx vue-tsc --noEmit` 0 error
2. ✅ `npx vitest run` useScrollX 10 个全过，其它测试无新增失败
3. ✅ `npx vite build` 成功
4. ✅ 浏览器访问 13 个核心页面，表格无溢出、列宽合理、移动端有滑动提示
5. ✅ 文档同步：更新 `.trae/documents/table-overflow-comprehensive-fix.md` 标记 Group B/C 完成

---

## 风险与回滚

- **风险 1**：某些视图列定义为响应式（computed），useScrollX 已支持 ComputedRef，正常处理
- **风险 2**：某些视图在 `<script setup>` 外使用 `columns`（如 `defineComponent`），useScrollX 仍可传入 ComputedRef，无影响
- **风险 3**：测试文件若断言具体 scroll-x 数值，更新断言为正则匹配或 scrollX 存在
- **回滚**：所有修改可独立 git revert 单个文件；批次内无 schema/接口变更
