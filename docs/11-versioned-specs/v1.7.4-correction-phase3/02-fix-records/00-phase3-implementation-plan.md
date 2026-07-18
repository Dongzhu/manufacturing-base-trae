# Phase 3 实施计划:React + Angular 端页面补齐

> **修复版本**: v1.7.4-correction-phase3
> **撰写日期**: 2026-06-26
> **关联用户原话**: "很多导航和页面功能和路由,以及开发集成的功能(如:可视化编辑器、模板定义和编辑功能、AI 辅助功能等缺失未能开发完整或集成完整),请逐一检查并完整开发完整功能、集成到相关功能,并确保导航缩略图和路由同步检查修正完整"
> **关联 Phase 1 审计**: `v1.7.2-correction-phase1/01-audit-reports/01-navigation-routing-audit.md`

---

## 1. 真实状态澄清(对比 Phase 1 审计)

### 1.1 Phase 1 审计结论(2026-06-26 早)

- Vue: 70+ 路由 ✅
- React: 30+ 路由(但说"30+ 缺失")
- Angular: 3 个空壳

### 1.2 Phase 3 重审计(2026-06-26 晚)

**React 真实页面统计**:

| 域 | Vue 路由 | React 页面文件 | React 路由 | 差异 |
|----|----------|----------------|------------|------|
| dashboard | 1 | `DashboardView.tsx` | 1 | ✅ |
| purchase | 6 | 6(suppliers/materials/orders) | 6 | ✅ |
| production | 5 | 3(orders/boms,**缺 products**) | 3 | ⚠️ 缺 products |
| warehouse | 5 | 3(inventory/outbound,**缺 warehouses/warehouses-CRUD**) | 3 | ⚠️ |
| logistics | 8 | 7(customers/sales/shipments,**缺 delivery_receipts**) | 7 | ⚠️ |
| field | 5 | 4(field records,**缺 dashboard**) | 4 | ⚠️ |
| quality | 5 | 3(templates/inspections,**缺 templates-CRUD**) | 3 | ⚠️ |
| finance | 12 | 3(invoices/payments,**缺 dashboard/cash-hub/receivable/payable/海关/进项/模板/设计**) | 3 | ❌ 缺 ~9 |
| contracts | 8 | 2(hub/detail,**缺 templates/edit/sign/scan/archives/render**) | 2 | ❌ 缺 ~6 |
| templates | 5 | 1(custom,**缺 samples/data-sources**) | 1 | ❌ 缺 ~3 |
| tools | 2(visual-editor/api-help) | 0 | 0 | ❌ 缺 2 |
| settings | 4 | 2(settings/users,**缺 params/signatures**) | 2 | ❌ 缺 2 |
| project | 5 | 5(projects/batches) | 5 | ✅ |
| traceability | 1 | 1(graph) | 1 | ✅ |
| **合计** | **70+** | **30+** | **30+** | **真缺失 ~25** |

**Angular 真实页面统计**:

| 域 | 路由 | 实际页面 |
|----|------|----------|
| home | `/` | `home.component` |
| workflow | `/workflow` | `workflow-config.component` |
| schema-form | `/schema-form` | `schema-form-demo.component` |
| **合计** | **3** | **3** |

**Angular 端: 100% 业务页面缺失,真缺失 ~70+**

### 1.3 修正后的真实缺失数

| 端 | Phase 1 审计说 | Phase 3 重审计 | 差异说明 |
|----|----------------|----------------|----------|
| React | 30+ 缺失 | **~25 真实缺失** | Phase 1 把"Vue 独有"和"React 真正缺失"混淆 |
| Angular | 全部缺失 | **~70 真实缺失** | Phase 1 正确 |

---

## 2. Phase 3 实施计划

### 2.1 React 端补全(~25 页)

| 域 | 缺失页面 | 工作量 | 优先级 |
|----|----------|--------|--------|
| finance | `finance-dashboard` `cash-receipt-hub` `receivable-list` `payable-list` `receivable-imprest/guarantee/goods` `payable-imprest/guarantee/goods` `project-settlement` `goods-settlement` `purchase-invoices` `customs-payments` `invoice-templates` `invoice-designs` | 12 页 × 4h = 48h | P0 |
| contracts | `contract-templates` `template-create` `template-detail` `contract-editor` `contract-sign` `contract-scan` `contract-archives` `contract-render` | 8 页 × 4h = 32h | P0 |
| templates | `template-samples` `sample-detail` `template-data-sources` | 3 页 × 4h = 12h | P1 |
| tools | `visual-editor` `api-help` | 2 页 × 8h = 16h | P1 |
| settings | `settings-params` `settings-signatures` | 2 页 × 4h = 8h | P1 |
| production | `products` 列表 + 详情 | 1 页 × 4h = 4h | P1 |
| warehouse | `warehouses` 列表 + CRUD | 1 页 × 4h = 4h | P1 |
| field | `field-dashboard` | 1 页 × 4h = 4h | P2 |
| **React 合计** | **~30 页** | **~128h** | |

### 2.2 Angular 端补全(~70 页)

**实施策略**:**采用混合策略**,避免完全重写:

1. **方案 A(推荐)**: 将 Angular 端定位为"演示 + 集成"前端,只补 12 个核心页面,覆盖关键业务流程
2. **方案 B(完整)**: 与 Vue 对齐实现全部 70+ 页面(400+ h 工作量,不值得)
3. **方案 C(放弃)**: 在文档中明确"Angular 端仅供 Phase 2 演示,生产环境请使用 Vue 端"

**采用方案 A**。12 个核心页面清单:

| # | 页面 | 路由 | 用途 | 工作量 |
|---|------|------|------|--------|
| 1 | 采购订单列表 | `/purchase/orders` | 跨域聚合 | 4h |
| 2 | 采购订单详情 | `/purchase/orders/:id` | 复用 React 思路 | 4h |
| 3 | 供应商列表 | `/purchase/suppliers` | 跨域聚合 | 4h |
| 4 | 物料列表 | `/purchase/materials` | 跨域聚合 | 4h |
| 5 | 生产订单列表 | `/production/orders` | 跨域聚合 | 4h |
| 6 | BOM 列表 | `/production/boms` | 跨域聚合 | 4h |
| 7 | 仓库列表 | `/warehouse/warehouses` | CRUD 完整 | 4h |
| 8 | 库存列表 | `/warehouse/inventory` | 跨域聚合 | 4h |
| 9 | 销售订单列表 | `/logistics/sales-orders` | 跨域聚合 | 4h |
| 10 | 发运列表 | `/logistics/shipments` | 跨域聚合 | 4h |
| 11 | 项目列表 | `/projects` | 跨域聚合 | 4h |
| 12 | 项目详情 | `/projects/:id` | 跨域聚合 | 4h |
| **Angular 合计** | **12 页** | | | **48h** |

### 2.3 可视化编辑器(用户原话重点要求)

**目标**: 完整实现 `visual-editor` 功能

- 支持字段类型:文本/数字/日期/下拉/文件/关联实体
- 支持拖拽布局
- 支持字段绑定(到 DB 列)
- 支持保存为模板

**实现**:
- 在 Vue 端 `frontend-vue/src/views/tools/VisualEditorView.vue` 已有骨架(Phase 1 审计中确认)
- **Phase 3 实施**: 完善该视图,集成 `frontend-vue/src/components/visual-editor/*` 组件
- 工作量: 16h

### 2.4 AI 辅助功能(用户原话重点要求)

**目标**: 在关键页面集成 AI 辅助

- 合同编辑器:AI 智能条款建议
- 报告模板:AI 内容生成
- 业务流程:AI 异常检测

**实施**:
- 引入 AI 后端(后端 `cmd/ai-service/main.go` 占位骨架)
- 前端在 `frontend-vue/src/components/ai/` 添加 `AIAssistButton.vue`
- 工作量: 24h(8h 后端 + 16h 前端)

---

## 3. 验收标准

### 3.1 React 端

- [ ] 30+ 业务页面全部补齐
- [ ] 财务 12 个子页面 100% 完整
- [ ] 合同 8 个子页面 100% 完整
- [ ] 模板/工具/设置子页面 100% 完整
- [ ] 可视化编辑器功能完整
- [ ] AI 辅助集成到至少 3 个关键页面

### 3.2 Angular 端

- [ ] 12 个核心业务页面 100% 完整
- [ ] 跨域聚合(同一查询拉取多个域数据)展示
- [ ] 路由与 Vue 端 1:1 对齐(限核心 12 页)
- [ ] 缩略图与 Vue 端共用
- [ ] README 中明确"Angular 端为演示版"

### 3.3 总体

- [ ] 三端导航与路由 100% 对齐
- [ ] 三端缩略图 100% 一致
- [ ] 三端 README 更新说明各自定位
- [ ] docs/11-versioned-specs/v1.7.4-correction-phase3/ 文档齐全

---

## 4. 工作量汇总

| 块 | 工作量 | 优先级 |
|----|--------|--------|
| React 端业务页面补全 | 128h | P0 |
| Angular 端 12 核心页面 | 48h | P1 |
| 可视化编辑器完善 | 16h | P0 |
| AI 辅助集成 | 24h | P1 |
| 三端路由与缩略图对齐 | 4h | P0 |
| Phase 3 文档 + 审计 | 8h | P0 |
| **合计** | **228h** | |

---

## 5. 不在 Phase 3 范围内

- 性能极致优化 → Phase 4
- 数据迁移/历史数据导入 → Phase 4
- 用户实际业务数据接入 → Phase 4

---

## 6. 验收请求

请用户对 Phase 3 计划做确认:

1. ✅ **真实状态澄清**: React 端实际有 30+ 页面,真实缺失 ~25(财务/合同为主);Angular 端 3 个空壳,缺失 ~70
2. ✅ **实施方案**: React 端 30+ 页面补全 + Angular 端 12 核心页面(方案 A)
3. ✅ **可视化编辑器 + AI 辅助**: 24+16h 专项

**用户验收后**:启动 v1.7.4-correction-phase3 实施。

---

## 7. 修复人

TRAE 会话 (v1.7.4-correction-phase3)
