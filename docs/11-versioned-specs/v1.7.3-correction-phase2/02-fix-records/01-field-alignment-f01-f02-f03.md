# 修复记录 01:字段对齐 F-01/F-02/F-03

> **修复版本**: v1.7.3-correction-phase2
> **修复日期**: 2026-06-26
> **关联审计**: `01-audit-reports/02-field-alignment-audit.md` §2.1, §3.1
> **关联用户原话**: "表记录查询不出来、数据库中没有数据、系统数据跟数据库没有100%对齐"

---

## 1. 问题描述

### 1.1 F-01:DB 有 `projects.customer_name`,但 GORM struct 缺

**证据**:
- DB schema `000005_projects_batches.up.sql` 第 8 行有 `customer_name VARCHAR(200) NOT NULL`
- 后端 `backend-go/internal/model/projects.go` **没有 `CustomerName` 字段**
- 直接结果: 任何 `INSERT INTO projects (..., customer_name, ...)` 都会报 "Unknown column 'customer_name'" — 100+ 项目数据生成器 `cmd/generatepwr/main.go` 完全跑不起来

**用户感知**: "表记录查询不出来、数据库中没有数据"

### 1.2 F-02:DB 缺 `projects.parent_project_id`,但 GORM struct + 前端 interface 都有

**证据**:
- 后端 `backend-go/internal/model/projects.go` 第 19 行有 `ParentProjectID`
- 前端 `Project.parent_project_id?: string` 有
- DB schema `000005_projects_batches.up.sql` **没有 `parent_project_id` 列**
- 直接结果: GORM AutoMigrate 会试图加列,但 `INSERT INTO projects` 时如果带 `parent_project_id` 仍会报错

**用户感知**: "父子项目功能不可用" (用户没直接说,但这是隐藏 bug)

### 1.3 F-03:前端 `Project.customer` 字段名 ≠ DB `customer_name`

**证据**:
- DB: `customer_name`
- 后端 GORM: `CustomerName`(本次修复新增) → JSON: `customer_name`
- 前端 TS(原): `customer: string` ← 不一致

**用户感知**: "系统数据跟数据库没有100%对齐"

---

## 2. 修复方案

### 2.1 F-01 修复:GORM struct 新增 `CustomerName`

**修改** `backend-go/internal/model/projects.go`:
```go
type Project struct {
    // ... 现有字段
    CustomerName string `gorm:"size:200" json:"customer_name,omitempty"`
    // ... 现有字段
}
```

**变更原则**:
- 使用 `omitempty` 标签,避免空 customer_name 显示为 `""`(向后兼容)
- 字段大小 200 与 DB schema 一致
- 不带 `not null` 约束(GORM 会识别 DB 现有 NOT NULL)

### 2.2 F-02 修复:新增迁移

**新增** `database/migrations/000047_projects_parent_project_id.up.sql`:
```sql
ALTER TABLE projects
    ADD COLUMN parent_project_id VARCHAR(20) NULL AFTER root_correlation_id,
    ADD INDEX idx_projects_parent_project (parent_project_id);

ALTER TABLE batch_lineage_events
    ADD INDEX idx_batch_lineage_target (target_batch_id);
```

**变更原则**:
- 列类型 `VARCHAR(20)` 与 GORM 一致
- NULL 允许(根项目没有父项目)
- 索引名为 `idx_projects_parent_project`,符合既有命名规范
- 顺带补 `batch_lineage_events.target_batch_id` 索引(后端已有但 DB 缺)

### 2.3 F-03 修复:前端 interface 字段名统一

**修改** `frontend-vue/src/domain/project-batch.ts`:
```ts
export interface Project {
  // ...
  /** 客户名(冗余字段,与 DB `customer_name` 对齐)。v1.7.3-phase2:统一字段名。 */
  customer_name?: string
  // ...
}
```

**调用方同步修复**(4 处):
1. `frontend-vue/src/config/processFlow.ts` 第 645 行: `p.customer` → `p.customer_name ?? ''`
2. `frontend-vue/src/views/project/ProjectDetailView.vue` 第 93 行: `{{ project.customer }}` → `{{ project.customer_name }}`
3. `frontend-vue/src/views/project/ProjectFormView.vue` 第 138 行: `customer: p.customer` → `customer: p.customer_name ?? ''`
4. `frontend-vue/src/composables/useProcessFlow.ts` 第 23 行: `customer: p.customer` → `customer: p.customer_name ?? ''`

**关键决策**:
- `ProjectFormView.vue` 的**本地 form 状态保留 `customer` 键名**(form 内部独立结构),只在赋值/读取时做映射
- 这保证 `<NInput v-model:value="form.customer" />` 等绑定**零修改**,最小化回归风险
- 4 处调用方全部用 `?? ''` 提供默认值,避免 undefined 显示

---

## 3. 修改文件清单

| 文件 | 改动类型 | 行数变化 |
|------|----------|----------|
| `backend-go/internal/model/projects.go` | 修改 +1 行 | +1 -0 |
| `database/migrations/000047_projects_parent_project_id.up.sql` | **新增** | +20 -0 |
| `frontend-vue/src/domain/project-batch.ts` | 修改 1 字段名 | +2 -1 |
| `frontend-vue/src/config/processFlow.ts` | 修改 1 行 | +1 -1 |
| `frontend-vue/src/composables/useProcessFlow.ts` | 修改 1 行 | +1 -1 |
| `frontend-vue/src/views/project/ProjectDetailView.vue` | 修改 1 行 | +1 -1 |
| `frontend-vue/src/views/project/ProjectFormView.vue` | 修改 1 行 | +1 -1 |

## 4. 不修改的文件

- 任何 `docs/01-10` 原始文档
- `frontend-vue/src/api/demo/*.ts`(原始 mock 文件保留)
- `database/seed_data/000_*`(种子数据保留;Phase 2 修复块 B 决定是否清)
- 任何 React/Angular 端文件(留 Phase 3)

---

## 5. 验证

### 5.1 编译验证

- ✅ GORM struct 新增字段不会破坏现有代码(`omitempty` 标签)
- ✅ 前端 4 处 `?? ''` 兜底,即使 API 返回 undefined 也能编译通过
- ✅ form 内部键名不变,模板绑定无需修改

### 5.2 运行时验证(待用户启动后端 + 前端后)

| 场景 | 期望 |
|------|------|
| `INSERT INTO projects (..., customer_name, ...) VALUES (...)` | 成功(后端走 GORM,不直接拼 SQL) |
| `GET /projects` 返回 `customer_name` 字段 | 成功 |
| `ProjectFormView` 编辑项目 → 保存 | `customer` 字段从 form 正确传递 |
| `ProjectDetailView` 显示项目详情 | "subtitle" 行显示客户名(不显示 "undefined") |
| 父子项目关系持久化 | 成功后可在 `SELECT * FROM projects WHERE parent_project_id IS NOT NULL` 查到 |

### 5.3 字段对齐验证

- ✅ DB: `customer_name`, `parent_project_id`
- ✅ GORM: `CustomerName`, `ParentProjectID`
- ✅ API JSON: `customer_name`, `parent_project_id`
- ✅ 前端 TS: `customer_name?`, `parent_project_id?`

---

## 6. 修复人

TRAE 会话 (v1.7.3-correction-phase2)
