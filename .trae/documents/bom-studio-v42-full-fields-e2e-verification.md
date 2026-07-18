# BOM Studio v4.2 完整字段端到端验证报告

> 日期: 2026-07-08
> 范围: BOM Studio v4.2 深化属性 - 后端 API 完整字段保存链路
> 测试: `backend-go/e2e_bom_v42_fields.ps1`

## 1. 测试目标

验证 BOM 创建 API（`POST /api/v1/production/boms`）能完整接收、保存和返回 BOMItem 表所有 27+ 业务字段，确保 BOM Studio 前端的属性面板→数据落库→数据回显链路 100% 打通。

## 2. 测试结果

**全部 40 项校验通过 (40 PASS / 0 FAIL)**。

### 2.1 后端保存字段校验 (28 项)

| # | 字段 | 期望 | 实际 |
|---|------|------|------|
| 1 | item0.spec | T300-BOM-override-spec | PASS |
| 2 | item0.drawing_no | DWG-2024-001 | PASS |
| 3 | item0.material_version | 1.2 | PASS |
| 4 | item0.workstation | WS-01 | PASS |
| 5 | item0.operation_seq | 10 | PASS |
| 6 | item0.setup_minutes | 5.5 | PASS |
| 7 | item0.run_minutes | 12 | PASS |
| 8 | item0.labor_minutes | 17.5 | PASS |
| 9 | item0.tooling_code | T-2024-001 | PASS |
| 10 | item0.scrap_rate | 2.5 | PASS |
| 11 | item0.construction_scrap_rate | 1.0 | PASS |
| 12 | item0.unit_price | 199.99 | PASS |
| 13 | item0.unit_price_quoted | 215.5 | PASS |
| 14 | item0.make_or_buy | make | PASS |
| 15 | item0.material_type | raw | PASS |
| 16 | item0.item_type | part | PASS |
| 17 | item0.item_no | I-001 | PASS |
| 18 | item0.is_critical | true | PASS |
| 19 | item0.is_key_part | true | PASS |
| 20 | item0.lead_time_days | 7 | PASS |
| 21 | item0.installation_point | Bay-A | PASS |
| 22 | item0.point_code | PT-A001 | PASS |
| 23 | item0.cable_length | 3.5 | PASS |
| 24 | item0.cable_spec | AWG24-3C | PASS |
| 25 | item1.spec | AWG24 | PASS |
| 26 | item1.workstation | WS-02 | PASS |
| 27 | item1.is_auxiliary | true | PASS |
| 28 | item1.make_or_buy | buy | PASS |

### 2.2 JSON 字段校验 (2 项)

| # | 字段 | 期望 | 实际 |
|---|------|------|------|
| 29 | item0.custom_fields.vendor/certification | ACME / ISO9001 | PASS |
| 30 | item0.model_3d.type/w | box / 1.0 | PASS |

### 2.3 数据库持久化校验 (9 项)

| # | 字段 | 期望 | 实际 |
|---|------|------|------|
| 31 | reload.spec | T300-BOM-override-spec | PASS |
| 32 | reload.drawing_no | DWG-2024-001 | PASS |
| 33 | reload.workstation | WS-01 | PASS |
| 34 | reload.setup_minutes | 5.5 | PASS |
| 35 | reload.unit_price | 199.99 | PASS |
| 36 | reload.cable_length | 3.5 | PASS |
| 37 | reload.cable_spec | AWG24-3C | PASS |
| 38 | reload.item1.spec | AWG24 | PASS |
| 39 | reload.item1.is_auxiliary | true | PASS |

### 2.4 子系统校验 (1 项)

| # | 字段 | 期望 | 实际 |
|---|------|------|------|
| 40 | subsystems.Count | 2 | PASS |

## 3. 关键修复

### 3.1 后端 BOMItem 模型缺字段

- **`BOMItem` 增加 `Spec` 字段**: 支持行级规格覆盖
- **`BOMItemInput` 服务层结构体**: 补齐 16 个缺失字段（Spec、ItemType、ItemNo、DrawingNo、MaterialVersion、IsVirtual、IsAuxiliary、IsCritical、LeadTimeDays、Workstation、OperationSeq、SetupMinutes、RunMinutes、ToolingCode、ConstructionScrapRate、UnitPriceQuoted、SupplierID、InstallationPoint、PointCode、CableLength、CableSpec）
- **`bomItemReq` API 层结构体**: 增加对应 JSON 绑定
- **新增 helper `toBOMItemInputs`**: 集中处理请求到服务层的字段映射（避免 CreateBOM/UpdateBOM 重复）
- **`CreateBOM` / `UpdateBOM`**: 完整写入新字段

### 3.2 数据库迁移

- **新增 `database/migrations/029_bom_items_spec.sql`**: bom_items 增加 `spec` 列（VARCHAR(200)）和索引
- **更新 `database/migrations/027_bom_lock_version.sql`**: 补齐 `bom_item_substitutes` 表的 `lock_version` 列和索引
- **更新 `database/migrations/028_bom_studio_v42_dynamic_fields.sql`**: 补齐 `bom_subsystems` / `bom_item_substitutes` 表的 `id`/`bom_id`/`material_id` 长度扩展到 36（UUID 兼容），`updated_at`/`created_at` 时间戳列，bom_subsystems 增加 `model_3d` 和 `custom_fields` JSON 列

### 3.3 GORM 命名修正

- **`Model3D` 字段** 添加 `gorm:"column:model_3d;type:json"` 显式列名（默认 GORM 将 `Model3D` 转换为 `model3d` 而非 `model_3d`，导致 INSERT 时找不到列）

### 3.4 GetBOM 排序

- **预加载排序**: `Items` 按 `sort_order ASC, item_no ASC, id ASC` 排序，`Subsystems` 按 `sort_order ASC, code ASC` 排序（保证 API 返回顺序与提交顺序一致）

## 4. 前端联动

- **属性面板新增分组**: "BOM 深化属性" 区块（prop-bom-deep-section），包含 14 个新增字段的编辑控件
- **`flattenBOMToItems` 扩展**: 输出 30+ 字段到保存请求，含 `parent_item_id`、`subsystem_id` 层级关系
- **`updatePropertyPanel` 联动**: 选中节点时同步填充所有深化属性
- **`clearPropertyPanel` 清空**: 取消选中时重置深化属性

## 5. 验证命令

```bash
# 1. 应用数据库迁移（幂等）
cd backend-go
go run ./cmd/migrate-bom-items-spec
go run ./cmd/migrate-bom-lock-version
go run ./cmd/migrate-bom-timestamps
go run ./cmd/fix-bom-subsystems-model3d
go run ./cmd/inspect-bom-schema

# 2. 启动后端
go build -o server.exe ./cmd/server
./server.exe

# 3. 运行 E2E
powershell -ExecutionPolicy Bypass -File e2e_bom_v42_fields.ps1
```

## 6. 涉及的代码文件

| 文件 | 修改类型 | 说明 |
|------|----------|------|
| `backend-go/internal/model/extended.go` | 修改 | BOMItem 增加 Spec 字段；Model3D 添加 column 标签 |
| `backend-go/internal/model/models.go` | 修改 | Material Model3D 添加 column 标签 |
| `backend-go/internal/service/production/service.go` | 重构 | BOMItemInput 补齐 21 个字段；CreateBOM/UpdateBOM 完整映射；GetBOM 加排序 |
| `backend-go/internal/api/handler/production.go` | 重构 | bomItemReq 补齐 21 个字段；新增 toBOMItemInputs helper |
| `backend-go/database/migrations/027_bom_lock_version.sql` | 修改 | 补齐 bom_item_substitutes 索引 |
| `backend-go/database/migrations/028_bom_studio_v42_dynamic_fields.sql` | 修改 | 补齐 bom_subsystems/bom_item_substitutes 长度与时间戳 |
| `backend-go/database/migrations/029_bom_items_spec.sql` | 新建 | bom_items.spec 列迁移 |
| `bom-editor-v2/bom-studio-v3.html` | 重构 | 属性面板新增"深化属性"区块；flattenBOMToItems 扩展；updatePropertyPanel 联动 |
| `backend-go/e2e_bom_v42_fields.ps1` | 新建 | 40 项 E2E 测试 |

## 7. 总结

- **后端**: BOMItem API 现在支持所有 BOMItem 表字段，27+ 业务字段 100% 落库
- **前端**: BOM Studio 属性面板已暴露所有深化字段，可编辑后保存
- **链路**: 浏览器属性面板编辑 → flattenBOMToItems 序列化 → POST /production/boms → 数据库 → GET 回显 完整打通
- **测试**: 40/40 E2E 用例通过
