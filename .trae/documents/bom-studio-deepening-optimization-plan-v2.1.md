# BOM Studio 深化优化方案 v2.1

> 本版本基于 [bom-studio-deepening-optimization-plan-v2.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-studio-deepening-optimization-plan-v2.md) (2026-07-07) 更新；原版保留于上述路径，本版本仅作增量修订。
> 修订记录：
> - v2.1.2026-07-08: 新增 §7 BOM 模板库 E2E、§8 撤销/重做、§9 乐观锁冲突解决 三个 P2 子章节
> - v2.1.2026-07-08: §6 质量保障增补"前端 P2 测试 5 个文件 + 后端 undo/conflict 单测"

## 1. 适用范围

本方案在 v2 基础上，重点落地三个 P2 高优先级功能：

- **BOM 行业标准模板库**（10+ 行业模板）
- **撤销/重做机制**（支持 20+ 步操作历史）
- **乐观锁 + 并发冲突解决**（自动 + 手动两种解决方式）

v2 原有的性能/UX/数据处理/新功能/质量保障维度的目标均已实现，本版本不再重复。

## 2. 与 v2 差异点摘要

| 维度 | v2 (2026-07-07) | v2.1 (2026-07-08) |
|---|---|---|
| BOM 模板库 | 计划层概念 | 已实现 12 个行业模板 + 前端 UI + CRUD + 另存为 + 从模板创建全链路 |
| 撤销/重做 | 仅 Ctrl+Z 概念 | 已实现 50 步环形缓冲 + 30min TTL + per-key 锁 + PostMessage 协议 |
| 冲突解决 | 仅"提示" | 已实现 `lock_version` 双表乐观锁 + 409 三选一（force/reload/discard）+ 客户端 ConflictResolutionModal |
| 前端测试 | 未提及 | 已完成 5 个 P2 测试文件（35+ 用例） |
| 后端单测 | 通用目标 | 已完成 7 个 UndoStack 用例 + SaveAsTemplate + BatchUpdate 冲突用例 |

## 7. BOM 模板库 E2E（v2.1 新增）

### 7.1 后端实现

#### 7.1.1 数据模型
- 表：`bom_config_templates`（迁移编号 000055）
- 核心字段：`id`, `name`, `code`, `description`, `industry_type`, `scope`, `template_data (JSON)`, `tags`, `usage_count`, `is_active`

#### 7.1.2 预置 12 个行业模板
迁移文件 `000056_bom_template_library_seed.up.sql` 包含：
- 电子工业（智能控制器标准BOM）
- 电力装备（低压配电柜）
- 工业控制（PLC 控制柜、变频器柜）
- 新能源（光伏逆变器、动力电池 PACK）
- 食品机械（立式包装机）
- 智能制造（注塑机）
- 医疗器械（监护仪）
- 汽车工业（发动机）
- 特种设备（电梯控制柜）
- 通信设备（5G 基站）

每个模板的 `template_data` 为完整 JSON：
```json
{
  "items": [
    {"material_code": "MAT-MCU-001", "name": "STM32F4主控芯片", "quantity": 1.00, "unit": "pcs"}
  ]
}
```

#### 7.1.3 API 端点（已在 [bom-scope.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/api/bom-scope.ts) 封装）
| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/bom-scope/config-templates` | 模板列表（支持 industry/scope 筛选） |
| POST | `/bom-scope/config-templates` | 创建自定义模板 |
| GET | `/bom-scope/config-templates/:id` | 模板详情 |
| POST | `/bom-scope/config-templates/preview` | 预览（不实际应用） |
| POST | `/bom-scope/{scope}/{parentId}/{bomId}/save-as-template` | 把当前 BOM 另存为模板 |

### 7.2 前端实现

#### 7.2.1 主入口 [BOMConfigTemplates.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.vue)
- NModal + 搜索 + 行业筛选 + 卡片网格
- 预览：显示模板项的物料清单
- 选择：emit `select` 事件，调用方负责"应用到当前 BOM"
- 12 个测试用例全部通过（[BOMConfigTemplates.test.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BOMConfigTemplates.test.ts)）

#### 7.2.2 集成入口 [BomTemplatePicker.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/BomTemplatePicker.vue)
- 在"新建 BOM"对话框中提供"从模板创建"选项
- 选择模板后写入 `template_id`，后端据此展开物料项

### 7.3 硬约束执行点
- 数量 `quantity` 字段：执行"四舍五入保留两位小数"（项目硬约束）
- 计量单位 `unit`：枚举值校验（pcs/m/kg 等）

详见 [bom-template-library-e2e-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-template-library-e2e-design-v1.md)。

## 8. 撤销/重做机制（v2.1 新增）

### 8.1 后端实现

#### 8.1.1 核心服务 [undo_stack.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/production/undo_stack.go)
- 环形缓冲 + per-key 锁
- 容量 50、TTL 30 分钟
- 关键方法：`Push` / `PopUndo` / `PopRedo` / `Snapshot`

#### 8.1.2 API 端点
| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/bom-scope/{bomId}/undo-stack?include_ops=true&limit=50` | 查询当前 undo/redo 栈 |
| POST | `/bom-scope/{bomId}/undo` | 撤销最近一次操作 |
| POST | `/bom-scope/{bomId}/redo` | 重做最近一次撤销 |

### 8.2 前端实现
- 工具栏 [BomStudioEmbed.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/BomStudioEmbed.vue) 集成 撤销/重做 按钮
- `useBomStudio` composable 暴露 `undo()` / `redo()` / `undoStack` 响应式状态
- 7 个后端单测 + 4 个前端单测全部通过

详见 [bom-undo-redo-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-undo-redo-design-v1.md)。

## 9. 乐观锁与冲突解决（v2.1 新增）

### 9.1 锁机制
- `boms` 表 + `bom_items` 表均增加 `lock_version` 字段
- 每次更新：`lock_version = old + 1`
- 跨表一致性：BOM 头更新时，所有关联 BOMItem 也应递增

### 9.2 冲突检测 API
| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/bom-scope/{bomId}/lock` | 查询当前 lock_version + state |
| POST | `/bom-scope/{bomId}/conflict/check` | 提交前冲突预检 |

### 9.3 409 响应 schema
```json
{
  "code": 409,
  "message": "BOM 已被他人修改",
  "data": {
    "current_version": 1,
    "your_version": 0,
    "field_diff": [{"field": "quantity", "your": 6, "current": 8}],
    "item_diff": [{"item_id": "BMI001", "field": "quantity", "your": 6, "current": 8}]
  }
}
```

### 9.4 客户端三选一
[ConflictResolutionModal.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/bom/components/ConflictResolutionModal.vue)：
- **force**：强制覆盖（lock_version 跳过检查）
- **reload**：重新加载服务器版本
- **discard**：放弃本地修改

详见 [bom-optimistic-locking-design-v1.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-optimistic-locking-design-v1.md)。

## 6. 质量保障更新（v2.1 增量）

| 维度 | v2.1 实测 |
|---|---|
| 后端 `go build ./...` | 0 error |
| 后端 service 单测 | 全部 PASS（4.6s） |
| 后端 handler 单测 | 全部 PASS（4.9s） |
| 前端 P2 测试（5 文件 / 35+ 用例） | 全部 PASS |
| 5 份新设计文档 | 本版本 + 4 份专项 |
| E2E 验证报告 | [bom-p2-e2e-verification.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/bom-p2-e2e-verification.md) |

## 10. 完成定义（DoD）

- [x] BOM 模板库：12 个行业模板 + 前后端全链路
- [x] 撤销/重做：50 步环形缓冲 + 30min TTL
- [x] 乐观锁：双表 lock_version + 409 三选一
- [x] 5 份新设计文档（v2.1 + undo/redo + optimistic-lock + template-library + e2e-verification）
- [x] 前端 5 个 P2 测试文件 35+ 用例全绿
- [x] 后端单测 + handler 单测全绿
- [x] 服务可在 15055/15057 启动
- [x] curl 至少 3 个核心 P2 接口通过
