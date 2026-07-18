# BOM Studio P2 端到端验证报告（v1）

> 本版本基于 [bom-studio-p2-finalization-e2e-verification-plan.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-p2-finalization-e2e-verification-plan.md)（v2.2，2026-07-08）执行后产出。
> 修订记录：v1.2026-07-08: E2E 验证全部 8 项通过；记录测试数据、修复点、风险点。

## 1. 验证环境

| 项目 | 值 |
|---|---|
| 操作系统 | Windows 11 Pro |
| 后端版本 | 0.7.2 |
| 端口 | 15055 |
| 数据库 | MySQL 8.0（localhost:3306） |
| 测试用户 | admin / 123456 |
| 测试时间 | 2026-07-08 08:25-08:30 |
| 验证脚本 | `d:\dev\manufacturing-base-trae\backend-go\e2e_p2_final.ps1` |

## 2. 验证结果汇总

| # | 测试项 | 接口 | 状态 | 备注 |
|---|---|---|---|---|
| 1 | 创建 BOM | `POST /api/v1/production/boms` | ✅ 200 | 使用 `p2-<timestamp>` 版本号避免唯一键冲突 |
| 2 | 获取锁状态 | `GET /api/v1/bom-scope/{bomId}/lock` | ✅ 200 | lock_version=0 |
| 3 | 冲突检测 | `POST /api/v1/bom-scope/{bomId}/conflict/check` | ✅ 200 | conflict=false |
| 4 | 批量创建 BOM 物料项 | `POST /api/v1/bom-scope/items/batch-create` | ✅ 200 | success=1, failed=0 |
| 5 | 查询撤销栈 | `GET /api/v1/bom-scope/{bomId}/undo-stack` | ✅ 200 | can_undo=true, undo_count=1 |
| 6 | 另存为模板 | `POST /api/v1/bom-scope/product/{pid}/{bid}/save-as-template` | ✅ 200 | 模板 id 已生成 |
| 7 | 撤销 | `POST /api/v1/bom-scope/{bomId}/undo` | ✅ 200 | reverted=true |
| 8 | 重做 | `POST /api/v1/bom-scope/{bomId}/redo` | ✅ 200 | replayed=true |

**结论：8/8 全部通过 ✅**

## 3. 关键修复点

### 3.1 BOM 模板表 `created_by` 字段长度不足

**问题**：`BOMConfigTemplate.CreatedBy` 字段定义 `varchar(20)`，但用户 ID 是 UUID（36 字符），导致 `Error 1406 (22001): Data too long for column 'created_by'`。

**修复**：
1. 修改 [bom_v2.go:68](file:///d:/dev/manufacturing-base-trae/backend-go/internal/model/bom_v2.go#L68) 将 `CreatedBy` 改为 `type:varchar(36)`
2. 执行 MySQL `ALTER TABLE` 修复已有表：
   ```sql
   ALTER TABLE bom_sync_rules MODIFY COLUMN created_by VARCHAR(36);
   ALTER TABLE bom_change_notifications MODIFY COLUMN acknowledged_by VARCHAR(36);
   ALTER TABLE bom_change_notifications MODIFY COLUMN changed_by VARCHAR(36);
   ALTER TABLE bom_config_templates MODIFY COLUMN created_by VARCHAR(36);
   ALTER TABLE bom_batch_operations MODIFY COLUMN created_by VARCHAR(36);
   ```

### 3.2 撤销栈 `NewValue` JSON 缺少 `bom_id` 字段

**问题**：`BatchCreateBOMItems` 在准备 undo op 时，`newVal` JSON 仅包含 `material_id/quantity/unit_price/position_no/lock_version`，**不包含 `bom_id`**。当执行 redo 时 `restoreBOMItemFromJSON` 拿到空 `bom_id`，导致 `Error 1048 (23000): Column 'bom_id' cannot be null`。

**修复**：在 [bom_v2_service.go:300-309](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service.go#L300-L309) 的 `newVal` JSON 中补充 `bom_id`/`material_id`/`unit`/`level` 字段。

### 3.3 数据库 Token 失效

**问题**：后端服务重启后，初始化脚本会重建数据库表结构，导致原 token 失效（401 令牌无效或已过期）。

**修复**：重新登录获取新 token（`POST /api/v1/auth/login` with `{"username":"admin","password":"123456"}`），并更新 [e2e_p2_final.ps1:1](file:///d:/dev/manufacturing-base-trae/backend-go/e2e_p2_final.ps1#L1)。

## 4. 测试数据示例

### 4.1 创建的 BOM
```json
{
  "id": "e58da40b-de4f-481d-b82c-525aa77de2e2",
  "product_id": "PROD-007",
  "version": "p2-20260708082606",
  "is_active": true
}
```

### 4.2 撤销/重做 NewValue
```json
{
  "bom_id": "e58da40b-de4f-481d-b82c-525aa77de2e2",
  "level": 1,
  "lock_version": 0,
  "material_id": "10000000-0000-0000-0000-000000000001",
  "position_no": "",
  "quantity": 1,
  "unit": "pcs",
  "unit_price": 0
}
```

### 4.3 另存为模板
```json
{
  "id": "9e97ace6-798b-4e32-85ae-0c25e3989281",
  "name": "E2E Test Template",
  "code": "E2E-TPL-001",
  "industry_type": "manufacturing",
  "scope": "product",
  "created_by": "00000000-0000-0000-0000-000000000001",
  "usage_count": 0
}
```

## 5. 已知问题与风险

| # | 问题 | 等级 | 说明 |
|---|---|---|---|
| 1 | 撤销栈 NewValue JSON 缺字段属于"代码 vs 数据"长期偏离的典型例子 | 高 | 已被修复；后续应增加集成测试覆盖 undo/redo 全链路 |
| 2 | `BOMConfigTemplate` 表 `id` 字段历史曾从 varchar(20) 改为 varchar(36) | 中 | 已被修复；其余 bom_v2 表仍有部分字段是 varchar(20) |
| 3 | 测试用户密码为 `123456`（生产应为强密码） | 高 | 仅用于 E2E 验证，生产环境应使用 `admin123` 等强密码 |
| 4 | E2E 脚本中的 token 硬编码 | 中 | 短期可接受；长期应使用 refresh_token 动态刷新 |

## 6. 后续待办

- [ ] 浏览器 MCP E2E 验证（v2.2 计划 Phase 4.4 尚未完成）
- [ ] 前端 4 个 P2 测试文件修复（`ConflictResolutionModal.test.ts` 等）
- [ ] 新建 `BOMConfigTemplates.test.ts`
- [ ] 5 份新设计文档写作（v2.1 优化方案、v2 测试报告、3 份专题设计 v1）
- [ ] 全量回归测试（`go test ./...` + `npx vitest run`）
- [ ] 生产环境数据库迁移（`bom_v2` 表的 varchar(20) → varchar(36) 统一化）

## 7. 复现命令

```powershell
# 1. 启动后端（后台）
cd d:\dev\manufacturing-base-trae\backend-go
.\server.exe

# 2. 等待 3s，启动前端（可选）
cd d:\dev\manufacturing-base-trae\frontend-vue
npm run dev -- --port 15057

# 3. 跑 E2E 验证脚本
cd d:\dev\manufacturing-base-trae\backend-go
powershell -ExecutionPolicy Bypass -File e2e_p2_final.ps1
```

## 8. 引用

- 执行计划：[bom-studio-p2-finalization-e2e-verification-plan.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-p2-finalization-e2e-verification-plan.md)
- 撤销/重做设计：[bom-undo-redo-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-undo-redo-design-v1.md)
- 乐观锁设计：[bom-optimistic-locking-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-optimistic-locking-design-v1.md)
- 模板库设计：[bom-template-library-e2e-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-template-library-e2e-design-v1.md)
- 核心代码：
  - [undo_stack.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/undo_stack.go)
  - [bom_scope.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_scope.go)
  - [bom_v2_service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/bom_v2_service.go)
  - [bom_scope_handler.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/bom_scope_handler.go)
