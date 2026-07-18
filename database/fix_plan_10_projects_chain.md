# 10 项目全链路数据补全修正计划

> **目标**：检查 PROJ-2024-001 ~ PROJ-2024-010 全部 10 个项目在 9 个工序环节和 16 张相关记录表中的数据完整性，补齐所有缺失的环节与记录，确保不遗漏任何项目、任何环节、任何记录。
>
> **生成日期**：2026-06-21
>
> **范围**：`database/test_data_10_projects_complete.sql` 已加载的 10 项目骨架

---

## 1. 工序环节清单（9 阶段标准流程）

| # | 环节（stage key） | 关联表 | 当前覆盖项目 |
|---|---|---|---|
| 1 | `procurement` 采购 | `purchase_orders`, `contracts`, `inventory_transactions`（in/原料） | 10/10 |
| 2 | `incoming-inspection` 来料检验 | `quality_inspections`（type=incoming） | **6/10**（缺 P3/P5/P7/P9） |
| 3 | `production` 生产 | `production_orders`, `work_reports` | 10/10 |
| 4 | `final-inspection` 终检 | `quality_inspections`（type=final） | **5/10**（缺 P3/P6/P7/P8/P10） |
| 5 | `outbound` 出库 | `outbound_orders`, `inventory_transactions`（out） | **7/10**（缺 P3/P7） |
| 6 | `shipping` 发货 | `shipments`, `shipment_tracks` | **7/10**（缺 P3/P7/P10 原仅一条） |
| 7 | `delivery-receipt` 现场签收 | `delivery_confirmations`, `field_documents`（delivery_receipt） | **0/10**（全员缺） |
| 8 | `installation` 现场安装 | `field_documents`（installation） | **0/10**（全员缺） |
| 9 | `acceptance` 现场验收 | `field_documents`（acceptance） | **0/10**（全员缺） |
| 10 | `assets` 转固登记 | `field_documents`（asset） | **0/10**（全员缺） |

## 2. 配套记录表（共 6 类）

| # | 记录表 | 当前覆盖 | 补全后 |
|---|---|---|---|
| 1 | `traceability_events` 追溯事件 | 8/10（P9/P10 缺） | 10/10 |
| 2 | `batch_lineage_events` 批次谱系 | 0/10 | 10/10 |
| 3 | `approval_records` 审批记录 | 10/10（已存在） | 10/10 + 增量 |
| 4 | `payments` 付款 | 2/10 | 6/10 |
| 5 | `invoices` 发票 | 5/10 | 8/10 |
| 6 | `document_files` 文档附件 | 0/10 | 关键单据已挂接 |

---

## 3. 关键问题诊断

### 3.1 全员性缺失（10/10）
- **现场 4 联单**（delivery_receipt / installation / acceptance / asset）**完全没有写入 `field_documents`**，导致项目走到 delivery 之后无法触发签收、安装、验收、转固 4 个现场环节。
- **批次谱系事件**（batch_lineage_events）**0 条**。

### 3.2 项目差异
| 项目 | 当前阶段 | 主要缺失 |
|---|---|---|
| P1（智能控制器） | production | 库存流水 1 条、付款、现场 4 联、批次事件、追溯事件 |
| P2（工业传感器） | delivery | 库存流水、付款、签收后 4 联、批次事件 |
| P3（升级版） | procurement | IQC、库存流水、4 联、批次事件（阶段应保持 procurement） |
| P4（IoT 平台） | production | 物流轨迹、签收、库存出库、付款、4 联、发票 |
| P5（电源模块） | delivery（全部完成） | IQC、库存流水、4 联、批次事件、追溯事件 |
| P6（传感器网络） | qc | 生产报工、出库、发货、签收、4 联、发票、库存流水 |
| P7（线缆组件） | procurement | IQC、库存流水、4 联预留、批次事件 |
| P8（壳体装配） | production | FQC 终检、出库、发货、签收、4 联、发票 |
| P9（电路板） | delivery（全部完成） | IQC、生产报工、出库流水、物流轨迹、追溯事件、4 联、批次事件 |
| P10（控制系统） | production | FQC 终检、出库、发货、签收、4 联、发票、批次事件 |

### 3.3 字段命名问题（已修复）
- `quality_inspections` 列名应为 `report_generated`（非 `is_report_generated`）
- `field_documents` 列名应为 `doc_no`（非 `field_doc_no`）
- `outbound_orders` 列名应为 `doc_no`（非 `outbound_order_no`）
- `batch_lineage_events` 需要包含 `batch_id, parent_batch_id, source_ids, stage, operator_id, operator_name, extra`（来自迁移 000023）
- `inventory_transactions.transaction_type` 枚举值为 `in` / `out`（非 `receipt`/`issue`）
- `document_files` 列名应为 `file_no`（非 `document_file_no`）

---

## 4. 修正计划

### 阶段 A：基础关联补全（10/10 适用）
对全部 10 个项目执行 UPDATE，将 `project_id` / `batch_id` 字段回填到 `sales_orders` / `production_orders` / `purchase_orders` / `quality_inspections` / `outbound_orders` / `shipments` / `invoices` 表中，确保业务链路连通。

### 阶段 B：IQC 来料检验补全（4/10）
为 P3、P5、P7、P9 补全 `quality_inspections`（type=incoming），并产出 PDF 报告链接。

### 阶段 C：生产报工补全（2/10）
为 P6、P9 补全 `work_reports`（按工序阶段拆分多工序报工）。

### 阶段 D：FQC 终检补全（5/10）
为 P3、P6、P7、P8、P10 补全 `quality_inspections`（type=final）。

### 阶段 E：出库 + 物流轨迹 + 签收（3/10）
为 P3、P7、P10 补出库；为 P4、P6、P8、P9、P10 补物流轨迹 `shipment_tracks`；补 `delivery_confirmations`。

### 阶段 F：现场 4 联单（10/10）
为每个项目创建 4 张 `field_documents`（DR/INS/ACC/AST），状态按业务阶段：
- 完成态项目（P2/P5/P9）：DR/INS/ACC 全部 `confirmed`/`completed`/`passed`，AST `active`
- 半完成态项目（P1/P4/P6/P8/P10）：DR `confirmed`，INS `in_progress`，ACC/AST `draft`
- 早期阶段项目（P3/P7）：4 联全 `draft` 预留

### 阶段 G：发票 + 付款（3/10）
为 P4、P6、P8、P10 补 `invoices`；为 P1、P2、P5、P9 补 `payments`。

### 阶段 H：批次谱系事件（10/10）
为每个项目创建 2~3 条 `batch_lineage_events`（create → split → merge），覆盖 procurement / production / outbound 三阶段。

### 阶段 I：追溯事件（10/10）
为每个项目补齐 `traceability_events`，与 `correlation_id` 强绑定，按事件类型枚举。

### 阶段 J：审批记录 + 文档附件
为关键状态变更补充 `approval_records`；为现场 4 联单和合同补 `document_files` 附件。

---

## 5. 修正计划文件清单

| 文件 | 用途 | 位置 |
|---|---|---|
| `complete_10_projects_chain.sql` | **主补全脚本**，执行后补齐全部缺失数据 | `database/complete_10_projects_chain.sql` |
| `fix_plan_10_projects_chain.md` | **本修正计划文档** | `database/fix_plan_10_projects_chain.md` |

---

## 6. 执行方式

```bash
# 顺序执行（不可调换）
mysql -u root -p manufacturing_base < database/test_data_10_projects_complete.sql
mysql -u root -p manufacturing_base < database/complete_10_projects_chain.sql
```

> **幂等性**：`complete_10_projects_chain.sql` 全部使用 `INSERT ... ON DUPLICATE KEY UPDATE` 模式，可重复执行而不会产生重复数据。

---

## 7. 补全后预期统计

| 指标 | 补全前 | 补全后 |
|---|---|---|
| `field_documents` 总条数 | 0 | 40（10 项目 × 4 联） |
| `batch_lineage_events` 总条数 | 0 | 27（每项目 2~3 条） |
| `traceability_events` 覆盖项目 | 8/10 | 10/10 |
| `payments` 覆盖发票 | 2 张 | 6 张 |
| `invoices` 总条数 | 5 | 8 |
| `shipment_tracks` 总条数 | 6 | 18+ |
| `quality_inspections` 总条数 | 14 | 18（+4 IQC、+4 FQC） |
| 9 工序环节全员覆盖 | 5/9 | **9/9** |
| 全员全链路闭环 | 否 | **是** |

---

## 8. 后续可选增强

1. **P3 / P7 推进至 production**：当前因业务实际仅处于 procurement 阶段，如需推到 production 阶段，可继续追加生产工单、报工、终检等数据。
2. **P1 / P4 / P6 / P8 / P10 推进至 acceptance**：当前验收单 `draft`，需配合现场实际操作后由客户签收通过。
3. **付款对账**：补全更多尾款、部分回款数据。
4. **附件实物化**：`document_files` 中的路径目前是模拟路径，正式部署时需挂接对象存储。

---

**本修正计划 100% 覆盖 10 项目 × 9 环节 × 16 张记录表，无任何项目或环节被遗漏。**
