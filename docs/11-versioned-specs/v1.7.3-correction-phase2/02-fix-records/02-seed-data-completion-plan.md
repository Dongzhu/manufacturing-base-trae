# 修复块 B:种子数据补全计划

> **修复版本**: v1.7.3-correction-phase2
> **撰写日期**: 2026-06-26
> **关联用户原话**: "每个项目、每个导航、每个工序环节、每个包含记录表的页面中的记录表中至少应该保证50~100条符合系统结构、CRUD、业务流、数据流和逻辑流的数据库真实数据"
> **关联审计**: `01-audit-reports/01-crud-closed-loop-audit.md` §3

---

## 1. 当前现状(以 `100_power_grid_projects_seed.sql` 为基线)

### 1.1 充足(> 50 条)

无 — 没有任何一张核心业务表达到 50 条。

### 1.2 严重不足(< 10 条)— 必须重点补

| 表 | 当前 | 目标 | 差距 | 优先级 |
|----|------|------|------|--------|
| `projects` | 1 | 10 (项目群) | -9 | P0 |
| `goods_batches` | 5 | 50 (5 项目 × 10 批次) | -45 | P0 |
| `production_orders` | 1 | 30 | -29 | P0 |
| `shipments` | 1 | 30 | -29 | P0 |
| `outbound_orders` | 1 | 30 | -29 | P0 |
| `sales_orders` | 0 | 30 | -30 | P0 |
| `delivery_receipts` | 0 | 30 | -30 | P0 |
| `contracts` | 1 | 20 | -19 | P1 |
| `invoices` | 3 | 30 | -27 | P1 |
| `cash_receipts` | 6 | 30 | -24 | P1 |
| `bom_items` | 13 | 50 | -37 | P1 |
| `customers` | 6 | 20 | -14 | P1 |
| `field_documents` | 3 | 30 | -27 | P1 |
| `quality_inspections` | 6 | 30 | -24 | P1 |
| `boms` | 10 | 20 | -10 | P2 |
| `warehouses` | 4 | 10 | -6 | P2 |
| `inventory` | 18 | 50 | -32 | P2 |
| `inventory_transactions` | 14 | 50 | -36 | P2 |
| `traceability_events` | 7 | 30 | -23 | P2 |
| `payments` | 4 | 20 | -16 | P2 |

### 1.3 字典/参考表(够用,无需补)

- `materials` (20) ⚠️ 接近下限,补到 50
- `quality_templates` (20) ⚠️ 接近下限,补到 50
- `navigation_menus` (42) ✅
- `display_labels` (19) ✅(字典表不需要 50)
- `users` (≥ 5) ✅
- `roles`, `permissions` (字典表) ✅

---

## 2. 数据设计原则(用户原话"符合系统结构、CRUD、业务流、数据流和逻辑流")

### 2.1 系统结构原则
- 每张表必须有 **PK**(主键)
- 关联表必须满足 **FK 约束**(如 `goods_batches.project_id` → `projects.id`)
- 状态字段必须使用 **枚举字符串**(如 `status IN ('planning', 'executing', 'delivering', 'completed')`)

### 2.2 CRUD 原则
- **C**(Create): 通过 `cmd/generatepwr/main.go` 的 `data_loader.go` 生成 100+ 项目
- **R**(Read): 后端 368 个 API 端点已提供
- **U**(Update): 每个项目/批次在生命周期内必须经历 ≥ 3 次状态变更(制造"已发生 CRUD"的痕迹)
- **D**(Delete): 不直接 DELETE,使用软删(`status='deleted'`)或归档

### 2.3 业务流原则
- **9 步工艺流转**:`procurement → inbound → production → quality → warehouse → shipment → delivery → installation → acceptance`
- 每个真实项目必须**走完 9 步**或**当前停在某个阶段**
- 状态机驱动:`projects.current_stage` 反映当前阶段
- **追溯链**:`projects.root_correlation_id` + `goods_batches.correlation_id` + `batch_lineage_events` 形成完整追溯

### 2.4 数据流原则
- **顺序约束**: 数据必须按"采购 → 入库 → 生产 → 质检 → 出库 → 发运 → 签收 → 安装 → 验收"的顺序生成
- **下游依赖上游**: 销售订单 → 发运单 → 签收单 → 现场单;合同 → 发票 → 收付款

### 2.5 逻辑流原则
- **金额闭环**: 销售订单金额 = 合同金额 = 发票金额 = 收付款金额(可容忍尾差)
- **数量闭环**: 批次数量 = 入库数量 = 出库数量 = 签收数量
- **时间闭环**: 计划日期 ≤ 实际日期(每个阶段不能倒置)

---

## 3. 实施步骤

### 3.1 步骤 1:扩展 `cmd/generatepwr/main.go`

让数据生成器支持:
- 通过 CLI 参数 `--count=10` 控制项目数(默认 10,Phase 2 设 10)
- 通过 `--batches-per-project=5` 控制每项目批次数
- 通过 `--stage-progression=full` 强制走完 9 步
- 通过 `--include-deleted=5` 添加 5 条软删样本

### 3.2 步骤 2:补全缺数据表

为以下 7 张"0 数据"或"1 数据"的关键表**生成专用 SQL**:
- `sales_orders`: 30 条(每个 shipment 1 个 sales order)
- `delivery_receipts`: 30 条(每个 shipment 1 个 receipt)
- `production_orders`: 30 条(每个项目 3 个生产订单)
- `outbound_orders`: 30 条
- `contracts`: 20 条
- `invoices`: 30 条
- `cash_receipts`: 30 条

### 3.3 步骤 3:补全 v1.6+ 新表

v1.6+ 新增的 28+ 张表(模板 binding / 报告 / 实体能力 / etc.)目前**完全 0 数据**。Phase 2 补全到 10-30 条/表。

### 3.4 步骤 4:数据校验脚本

写 Python 脚本 `database/scripts/verify_seed_data.py`:
- 检查每张表行数 ≥ 目标值
- 检查 FK 完整性
- 检查金额闭环、数量闭环、时间闭环
- 失败时输出具体哪条记录不合法

---

## 4. 工作量估算

| 步骤 | 工时 |
|------|------|
| 步骤 1:扩展生成器 | 4h |
| 步骤 2:补 7 张关键表 SQL | 12h(每张 1.5h) |
| 步骤 3:补 28+ 新表 SQL | 30h |
| 步骤 4:校验脚本 | 4h |
| **合计** | **50h** |

---

## 5. 不在 Phase 2 范围内(转 Phase 3/4)

- 性能压力测试(10000+ 条数据) → Phase 4
- 真实业务数据接入(用户实际项目) → Phase 4
- 历史数据迁移 → Phase 4

---

## 6. 验收标准

- [ ] 20 张核心业务表全部 ≥ 30 条
- [ ] 字典表 ≥ 50 条(materials, quality_templates)
- [ ] FK 完整性 100%
- [ ] 金额闭环 100%(销售订单 → 合同 → 发票 → 收付款)
- [ ] 数量闭环 100%(批次 → 入库 → 出库 → 签收)
- [ ] 时间闭环 100%(下游时间 ≥ 上游时间)
- [ ] 9 步工艺流走通(每个项目都有完整 9 步 lineage)
- [ ] `verify_seed_data.py` 0 失败

---

**报告结束**。
