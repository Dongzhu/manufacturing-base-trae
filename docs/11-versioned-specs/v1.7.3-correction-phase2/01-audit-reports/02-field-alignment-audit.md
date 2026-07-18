# Phase 2 字段对齐深度审计报告

> **报告版本**: v1.7.3-correction-phase2 / 02
> **撰写日期**: 2026-06-26
> **范围**: 数据库字段 ↔ 后端 struct ↔ 前端 TypeScript interface
> **方法**: 抽样审计 — 选取 4 张关键业务表做三方对比

---

## 1. 审计方法

对每张表,逐字段比对:
- **DB**: 来自 `database/migrations/00xxxx_*.up.sql` 的 `CREATE TABLE`
- **GORM**: 来自 `backend-go/internal/model/*.go` 的 Go struct(含 `gorm:"..."` 标签)
- **API**: 来自 `backend-go/internal/service/*` 序列化到 JSON 的字段
- **TS**: 来自 `frontend-vue/src/domain/*.ts` 或 `frontend-vue/src/api/*.ts` 的 TypeScript interface

---

## 2. 抽样审计结果

### 2.1 `projects` 表

**DB 字段** (从 `000005_projects_batches.up.sql`):
| 字段 | 类型 | 备注 |
|------|------|------|
| `id` | varchar(20) | PK |
| `code` | varchar(50) | 唯一 |
| `name` | varchar(200) | 必填 |
| `customer_id` | varchar(20) | 客户关联 |
| `customer_name` | varchar(200) | **冗余字段,供列表展示** |
| `flow_line_id` | varchar(50) | 流程线 |
| `status` | varchar(20) | 状态 |
| `current_stage` | varchar(50) | 当前工序 |
| `root_correlation_id` | varchar(36) | 追溯 |
| `remark` | text | |
| `created_at` | datetime | |
| `updated_at` | datetime | |

**GORM struct** (在 `project_handler.go`):
| 字段 | JSON 标签 | GORM 标签 |
|------|-----------|-----------|
| `ID` | id | `varchar(20);primaryKey` |
| `Code` | code | `size:50;uniqueIndex;not null` |
| `Name` | name | `size:200;not null` |
| `CustomerID` | customer_id | `varchar(20)` |
| `CustomerName` | **未定义** | ❌ **GORM 缺这个字段!** |
| `FlowLineID` | flow_line_id | `varchar(50)` |
| `Status` | status | `size:20` |
| `CurrentStage` | current_stage | `size:50` |
| `RootCorrelationID` | root_correlation_id | `varchar(36)` |
| `Remark` | remark | |
| `CreatedAt` | created_at | |
| `UpdatedAt` | updated_at | |
| `ParentProjectID` | parent_project_id | (前端有,后端有,DB 无) |

**TS interface** (在 `frontend-vue/src/domain/project-batch.ts`):
| 字段 | 备注 |
|------|------|
| `id` | |
| `code` | |
| `name` | |
| `customer` | ⚠️ **使用 `customer` 而非 `customer_name`** |
| `customer_id?` | |
| `flow_line_id` | |
| `status` | |
| `current_stage` | |
| `root_correlation_id` | |
| `parent_project_id?` | |
| `remark?` | |
| `created_at?` | |
| `updated_at?` | |

### 2.2 关键不一致点(PROJECTS 表)

| 问题 | 现象 | 影响 |
|------|------|------|
| **DB 有 `customer_name`,GORM 缺** | GORM struct 没有该字段,SQL INSERT 直接报"Unknown column 'customer_name'" | **致命 — 100+ 项目数据生成器跑不起来** |
| **DB 有 `customer_name`,前端用 `customer`** | 后端 service 需要 `SELECT customer_name AS customer` | **接口命名不一致** |
| **DB 无 `parent_project_id`,前后端都有** | 父子项目关系无法持久化 | **功能缺陷** |
| **DB `current_stage` 长度 50,后端 `flow_line_id` 长度 50** | 长度匹配,OK | OK |

### 2.3 `goods_batches` 表 ✅ 良好

| 字段 | DB | GORM | TS | 一致性 |
|------|----|----|----|------|
| `id` | ✅ | ✅ | ✅ | ✅ |
| `lot_no` | ✅ | ✅ | ✅ | ✅ |
| `project_id` | ✅ | ✅ | ✅ | ✅ |
| `material_id` | ✅ | ✅ | ✅ | ✅ |
| `material_name` | ✅ | ✅ | ✅ | ✅ |
| `quantity` | ✅ | ✅ | ✅ | ✅ |
| `unit` | ✅ | ✅ | ✅ | ✅ |
| `flow_line_id` | ✅ | ✅ | ✅ | ✅ |
| `lifecycle` | ✅ | ✅ | ✅ | ✅ |
| `current_stage` | ✅ | ✅ | ✅ | ✅ |
| `correlation_id` | ✅ | ✅ | ✅ | ✅ |
| `parent_batch_id` | ✅ | ✅ | ✅ | ✅ |
| `merged_from` | ✅ | ✅ | ✅ | ✅ |
| `remark` | ✅ | ✅ | ✅ | ✅ |
| `created_at` | ✅ | ✅ | ✅ | ✅ |
| `updated_at` | ✅ | ✅ | ✅ | ✅ |

✅ **goods_batches 是字段对齐的"金标准"**,可作为其他表修复的参考。

### 2.4 `shipments` 表 — 轻微冗余

| 字段 | DB | GORM | TS | 一致性 |
|------|----|----|----|------|
| `id` | ✅ | ✅ | ✅ | ✅ |
| `shipment_no` | ✅ | ✅ | ✅ | ✅ |
| `sales_order_id` | ✅ | ✅ | ✅ | ✅ |
| `correlation_id` | ✅ | ✅ | ✅ | ✅ |
| `project_id` | ✅ | ✅ | ✅ | ✅ |
| `batch_id` | ✅ | ✅ | ✅ | ✅ |
| `carrier` | ✅ | ✅ | ✅ | ✅ |
| `tracking_no` | ✅ | ✅ | ✅ | ✅ |
| `status` | ✅ | ✅ | ✅ | ✅ |
| `shipping_date` | ✅ | ✅ | ✅ | ✅ |
| `estimated_arrival` | ✅ | ✅ | ✅ | ✅ |
| `actual_arrival` | ✅ | ✅ | ✅ | ✅ |
| `delivery_proof_url` | ✅ | ✅ | ✅ | ✅ |
| `created_at` | ✅ | ✅ | ✅ | ✅ |
| `updated_at` | ✅ | ✅ | ✅ | ✅ |

⚠️ `cmd/generatepwr/main.go` 的 `data_loader.go:317` 使用 `customer_name AS customername` 是个**无害的冗余**(DB 本身没有此字段,SQL 不会有错,只是 query 返回空字符串)。

---

## 3. 字段不一致清单(全项目)

### 3.1 致命级别(必须修)

| 编号 | 表 | 字段 | 问题 |
|------|----|------|------|
| F-01 | `projects` | `customer_name` | DB 有,GORM 缺。导致 100+ 项目数据生成器无法跑 |
| F-02 | `projects` | `parent_project_id` | DB 无,前后端有。父子项目关系无法持久化 |
| F-03 | `projects` | 前端用 `customer`,后端应给 `customer_name` | 字段命名不一致,需 service 层映射 |
| F-04 | `invoices` | (待 Phase 2 全面审计) | |
| F-05 | `cash_receipts` | (待 Phase 2 全面审计) | |

### 3.2 警告级别

| 编号 | 表 | 字段 | 问题 |
|------|----|------|------|
| W-01 | 28+ 张 v1.6+ 新表 | 字段对齐 | 未做全表审计 |

---

## 4. 修复方案

### 4.1 修复 F-01:`projects` 表 GORM 缺 `customer_name`

**修改** `backend-go/internal/model/project_handler.go`:
```go
type Project struct {
    ID               ID     `gorm:"type:varchar(20);primaryKey" json:"id"`
    // ... 现有字段
    CustomerName     string `gorm:"size:200" json:"customer_name"`  // 新增
    // ...
}
```

### 4.2 修复 F-02:`projects` 表加 `parent_project_id` 字段

**新增迁移** `database/migrations/000047_projects_parent_project_id.up.sql`:
```sql
ALTER TABLE projects ADD COLUMN parent_project_id varchar(20) NULL AFTER root_correlation_id;
ALTER TABLE projects ADD INDEX idx_parent_project (parent_project_id);
```

**修改** GORM struct:
```go
ParentProjectID *ID `gorm:"type:varchar(20);index" json:"parent_project_id,omitempty"`
```

### 4.3 修复 F-03:前端 `customer` ↔ 后端 `customer_name` 命名一致

**方案 A(推荐)**: 修改前端 `domain/project-batch.ts`,把 `customer` 改为 `customer_name`
**方案 B**: 在后端 service 层 `SELECT customer_name AS customer`

**采用方案 A**(影响面更可控)。

### 4.4 F-04~F-05 + W-01:全面审计(留给 Phase 2 修复块 C)

工作流: 写一个 Go 程序或 Python 脚本,扫描所有 `database/migrations/*.up.sql` 的 CREATE TABLE 字段,匹配 `backend-go/internal/model/*.go` 的 struct 字段,匹配 `frontend-vue/src/domain/*.ts` 的 interface 字段,输出"缺失/多余/类型不一致"报告。

---

## 5. 验收标准

- [x] 4 张关键表抽样完成
- [x] 致命不一致点已识别
- [ ] F-01~F-03 修复完成
- [ ] 全 99 表字段对齐报告生成
- [ ] 字段命名 100% 一致(API 返回字段名 == 前端 interface 字段名)

---

**报告结束**。
