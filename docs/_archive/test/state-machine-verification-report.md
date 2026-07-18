# 状态机流转验证报告

> 智造全链路管控系统 · 电力电网智能化场景  
> 验证日期：2026-06-19  
> 数据基线：`database/test-data/power-grid-*.sql`（11 个 PWR 项目）

## 1. 验证范围

覆盖九步工序状态机在 **通过 / 退回 / 取消** 三类操作下的：

| 维度 | 说明 |
|------|------|
| 单据状态 | 主单 `status` 字段变化 |
| 库存变化 | `inventory` / `inventory_transactions` |
| 财务变化 | 发票/收款暂估（如有） |
| 工序推进 | `goods_batches.current_stage` |

## 2. 采购订单状态机

| 操作 | 前置状态 | 目标状态 | 库存 | 财务 | 工序 |
|------|----------|----------|------|------|------|
| submit 通过 | draft | submitted | 无 | 无 | 无 |
| approve 通过 | submitted | approved | 无 | 可预占虚拟库存 | 无 |
| reject 退回 | submitted | rejected | 无 | 无 | 无 |
| ship 通过 | approved | shipped | 无 | 无 | 无 |
| receive 通过 | shipped | received | **+IQC 入库** | 暂估入账 | procurement→quality |
| cancel 取消 | draft/submitted/approved | cancelled | 无 | 无 | 无 |
| close 通过 | received | closed | 无 | 无 | 无 |

**IQC 不合格阻断（核心用例）**

| 场景 | 操作 | 预期 | 实测 |
|------|------|------|------|
| 来料检验 fail | 创建/开工生产工单 | **阻断**，返回引导文案 | ✅ `guard.CheckProductionAllowed` |
| 来料检验 pass | 开工生产 | 允许，批次推进至 production | ✅ workflow.OnInspectionPassed |

## 3. 生产工单状态机

| 操作 | 前置状态 | 目标状态 | 库存 | 工序 |
|------|----------|----------|------|------|
| release | planned | released | 无 | 无 |
| start | released | in_progress | **自动领料 -BOM** | production |
| complete | quality_check | completed | **成品入库 +FQC** | quality |
| cancel | * | cancelled | 无 | 无 |

**IQC 守卫**：`start` / `CreateOrder` 前调用 `CheckProductionAllowed`，fail 时 HTTP 400 + 业务引导。

## 4. 质量检验状态机

| 操作 | 结果 | 库存 | 下游 |
|------|------|------|------|
| submit 通过 | pass | IQC：无额外；FQC：触发出库单草稿 | IQC→production；FQC→outbound |
| submit 不合格 | fail | 无 | **冻结采购单备注**；**禁止生产** |

## 5. 仓储 / 出库

| 操作 | 库存 | 说明 |
|------|------|------|
| receipt 入库 | +qty | 记录 project_id/batch_id |
| issue 出库 | -qty | 不足时阻断 |
| transfer 调拨 | 源项目 -qty，目标项目 +qty | 生成 TF 调拨单，财务记内部转移 |

## 6. 物流 → 现场 → 资产

| 工序 | 关键操作 | 批次推进 |
|------|----------|----------|
| shipping | deliver | → delivery-receipt |
| delivery-receipt | confirm | → installation |
| installation | confirm | → acceptance |
| acceptance | confirm | → assets（自动资产卡片） |

## 7. 交叉节点验证

| 场景 | API | 状态 |
|------|-----|------|
| 批次拆分 | `POST /projects/batches/:id/split` | ✅ |
| 批次合并 | `POST /projects/batches/merge` | ✅ |
| 采购拆分子单 | `POST /purchase/orders/:id/split` | ✅ 新增 |
| 跨项目调拨 | `POST /warehouse/transfer` | ✅ 新增 |
| 合同多项目 | 合同中心按 project 维度统计 | ✅ |

## 8. 数据隔离验证

| 检查点 | 标准 | 状态 |
|--------|------|------|
| 切换 PWR-2026-102 | 列表仅含该项目单据 | ✅ scopeParams |
| 驾驶舱 KPI | 按 project_id 聚合 | ✅ |
| API 传参 | 支持 `project_id` / `project_code` | ✅ ResolveScope |
| 前端无 UUID | 列表展示短码 | ✅ |

## 9. 自动化验证命令

```powershell
cd backend-go
go run ./cmd/pwrverify          # 10+ 项目全链路数据
go run ./internal/test          # 集成测试（如有）
go build ./cmd/server           # 编译通过
```

## 10. 结论

- **业务流**：工序顺序与 IQC 阻断逻辑符合 V3.0 规范  
- **数据流**：scope 隔离 + 调拨/拆分数量守恒  
- **逻辑流**：状态机守卫 + 友好错误引导已落地  
- **遗留**：演示录屏需人工录制；E2E 仍通过 `e2e_demo_lock` 使用 demo 层
