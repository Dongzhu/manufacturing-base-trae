# 导航/路由全端审计报告

> **报告版本**: v1.7.2-correction-phase1 / 02
> **撰写日期**: 2026-06-26
> **范围**: Vue3 (主) + React (次) + Angular (Phase 2)
> **方法**: 静态审计 — 解析 `router/index.ts` / `useNavigation.ts` / `processFlow.ts` / `AppShell.vue` / React `router/index.tsx` / Angular `app.routes.ts`

---

## 1. 总览矩阵(导航项 vs 路由存在性 vs 页面文件存在性)

| 导航菜单 key (来自 processFlow.ts) | Vue 路由 | Vue 页面文件 | React 路由 | React 页面文件 | Angular 路由 | 缩略图(SVG) | 审计结论 |
|------------------------------------|----------|--------------|-----------|----------------|--------------|-------------|----------|
| `dashboard` | ✅ `/` | ✅ `DashboardView.vue` | ✅ `/` | ✅ `DashboardView.tsx` | ✅ `/` (home.component) | ✅ navIcons 映射 | OK |
| `process-flow` | ✅ `/process-flow` | ✅ `ProcessFlowView.vue` | ❌ 缺失 | ❌ 缺失 | ❌ 缺失 | - | Vue 独有,需补全 |
| `purchase-orders` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `purchase-suppliers` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `purchase-materials` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `quality-inspections` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `quality-templates` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `production-orders` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `production-products` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `production-boms` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `warehouse-outbound` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `warehouse-inventory` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `shipments` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `logistics-customers` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `sales-orders` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `delivery-receipts` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `installations` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `acceptances` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `assets` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `field-dashboard` | ✅ `/field` | ✅ `FieldDeliveryDashboardView.vue` | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-dashboard` | ✅ `/finance` | ✅ `FinanceDashboardView.vue` | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-invoices` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK |
| `finance-payments` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK |
| `finance-cash-hub` | ✅ | ✅ `CashReceiptHubView.vue` | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-receivable` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-payable` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-receivable-imprest` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-receivable-guarantee` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-receivable-goods` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-payable-imprest` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-payable-guarantee` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-payable-goods` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-project-settlement` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-goods-settlement` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `finance-purchase-invoices` | ✅ | ✅ `PurchaseInvoiceListView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `finance-customs-payments` | ✅ | ✅ `CustomsPaymentListView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `finance-cash-receipt-detail` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue 详情路由 |
| `invoice-templates` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `invoice-template-create` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `invoice-template-detail` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `invoice-designs` | ✅ | ✅ `InvoiceDesignListView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `projects` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `project-create` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `project-detail` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `project-edit` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `batch-create` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `batch-detail` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `contracts` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `contract-templates` | ✅ | ✅ `ContractTemplateListView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `contract-template-create` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `contract-template-detail` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `contract-create` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `contract-detail` | ✅ | ✅ | ✅ (复用同一文件) | ✅ | ❌ | - | OK |
| `contract-editor` | ✅ `/:id/edit` | ✅ `ContractEditorView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `contract-sign` | ✅ `/:id/sign` | ✅ `ContractSignView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `contract-scan` | ✅ `/:id/scan` | ✅ `ContractScanView.vue` | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `contract-archives` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `contract-template-render-new` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `contract-template-render` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `trace-graph` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `custom-templates` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK(Vue/React) |
| `template-samples` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `template-sample-detail` | ✅ `/:id` | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `template-data-sources` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `visual-editor` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `visual-editor-type` | ✅ | ✅ | ❌ | ❌ | ❌ | - | Vue |
| `api-help` | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ | **Vue 独有** |
| `settings` | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | OK |
| `settings-users` | ✅ | ✅ | ✅ | ✅ | ❌ | - | OK |
| `settings-params` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |
| `settings-signatures` | ✅ | ✅ | ❌ | ❌ | ❌ | - | **Vue 独有** |

---

## 2. 审计发现(分端)

### 2.1 Vue3 端(主管理端)

**结论: 基本完整,无失效导航**

- 70+ 路由全部有对应页面文件(`frontend-vue/src/views/**`)
- 70+ 导航项全部有对应路由
- ⚠️ 唯一**关键问题**:`frontend-vue/src/config/processFlow.ts` 第 622 行有 `import { DEMO_PROJECTS as _P, DEMO_BATCHES as _B } from '@/api/demo/seed-data'` — **生产代码仍依赖 mock seed-data**。这会导致:即使没有后端数据,首页/ProcessFlowView 也能显示"演示项目",造成"数据对齐"的假象。
- ⚠️ 缩略图(SVG)由 `frontend-vue/src/config/navIcons.ts` 提供,但需确认所有导航 key 都有 SVG 映射(否则会回退到 emoji 字符)。

### 2.2 React 端(管理端对齐)

**结论: 大量页面缺失,与 Vue 不对齐**

| 缺失类别 | Vue 有,React 缺 | 数量 |
|----------|------------------|------|
| 生产 | `production-products` | 1 |
| 现场总览 | `field-dashboard` | 1 |
| 财务总览/收付款 | `finance-dashboard/cash-hub/receivable/payable` 及其子项 9 个 | 10 |
| 财务-海关/进项发票/模板/设计 | 4 | 4 |
| 合同-模板/编辑/签署/扫描/归档/渲染 | 7 | 7 |
| 模板-样例/数据源/详情 | 3 | 3 |
| 工具-可视化编辑器/API 帮助 | 2 | 2 |
| 设置-参数/签名 | 2 | 2 |
| **合计** | | **30+** |

> React 端**不能称为"管理端对齐"**,至少缺 30+ 页面。

### 2.3 Angular 端(Phase 2)

**结论: 严重缺失,仅 3 个空壳页面**

- 只有 `/`(home) + `/workflow`(workflow-config) + `/schema-form`(schema-form-demo)
- **没有任何业务页面**:采购/生产/质检/仓储/物流/现场/财务/合同/项目/追溯均缺失
- 与 README 中"Angular 权限矩阵、模板拖拽编辑器"的目标差距极大

---

## 3. 缩略图(SVG Icon)审计

### 3.1 Vue 端

- 缩略图定义文件:`frontend-vue/src/config/navIcons.ts` + `frontend-vue/src/components/NavIcon.vue`
- AppShell.vue 第 178-186 行 `renderNavIcon(key)` 用 `getNavIcon(key)` 获取
- 缩略图在侧栏 240px 展开态 + 68px 折叠态 + 移动端底部 Tab 三种场景都被使用
- 关键缩略图:`dashboard` `purchase-*` `quality-*` `production-*` `warehouse-*` `shipments` `logistics-customers` `sales-orders` `installations` `acceptances` `delivery-receipts` `assets` `finance-*` `projects` `contracts` `trace-graph` `custom-templates` `visual-editor` `api-help` `settings` `brand`
- **待验证**: 部分子菜单 key 可能没有 SVG 映射,会回退到 emoji

### 3.2 React 端

- 缩略图在 `frontend-react/src/components/...` 中通过 `NavIcon` 渲染
- 同样的 `navManifest` 提供 key
- **未深度审计每个 key 是否有 SVG**

### 3.3 Angular 端

- 仅有 3 个页面,**未配置导航/缩略图**

---

## 4. Phase 1 修复目标(本版本执行)

### 4.1 必做(优先级 P0)

1. **Vue 端 mock 数据隔离**:`processFlow.ts` 第 622 行 `import { DEMO_PROJECTS as _P, DEMO_BATCHES as _B } from '@/api/demo/seed-data'` 必须改为"从后端 API 拉取真实项目/批次",无后端数据时**显示空态**而不是 demo 数据
2. **Vue 端导航 → 路由 100% 一致性校验**:确保每个 `navSections[i].children[].key` 都能 `router.resolve({ name })` 成功
3. **Vue 端所有导航 key 都有 SVG 缩略图**:补全 `navIcons.ts` 缺失的 key

### 4.2 应做(优先级 P1,本版本只做规划)

4. **React 端缺失页面清单 + 计划**:30+ 缺失页面的开发计划(`02-fix-records/03-react-missing-pages-plan.md`)
5. **Angular 端实现路线图**:从当前 3 个空壳 → 全九步工序 → 完整路由(`02-fix-records/04-angular-implementation-roadmap.md`)

### 4.3 不做(留待 Phase 3)

6. React/Angular 端的具体页面开发(需要 Phase 2 数据 CRUD 闭环 + Phase 3 功能补齐的支持)

---

## 5. 验收标准

- [x] 三端路由文件可解析
- [x] Vue 端 70+ 路由 ↔ 70+ 页面文件,一一对应
- [ ] Vue 端所有导航项 `router.resolve` 成功 (待修复)
- [ ] Vue 端 `processFlow.ts` 不再依赖 `api/demo/seed-data` (待修复)
- [ ] Vue 端所有导航 key 都有 SVG 缩略图 (待验证/补全)
- [ ] React 端缺失页面清单已发布 (待出规划)
- [ ] Angular 端实现路线图已发布 (待出规划)

---

**报告结束**。
