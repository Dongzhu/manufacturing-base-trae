# 三级BOM系统测试报告 v2.0

> 本版本基于 [three-level-bom-test-report.md](file:///d:/dev/manufacturing-base-trae/.trae/documents/three-level-bom-test-report.md) (2026-07-07) 更新；原版保留于上述路径，本版本仅作增量修订。
> 修订记录：
> - v2.0.2026-07-08: 新增 §8 P2 功能验证（撤销/重做、模板库、冲突解决），更新 §6 已知问题 + §7 验收标准
> - v2.0.2026-07-08: §6 验收标准扩展到 P2

## 1. 测试概要

| 项目 | 内容 |
|------|------|
| 测试对象 | 三级BOM系统 + P2 功能模块 |
| 测试范围 | 数据关联、审计日志、同步机制、UI、撤销/重做、模板库、冲突解决 |
| 测试环境 | 后端 localhost:15055（SQLite 模式），前端 localhost:15057 |
| 测试日期 | 2026-07-07（v1 基准） / 2026-07-08（v2 P2 增量） |
| 测试工具 | curl, browser MCP, vitest, go test |

## 2~6. 测试用例（v1 全部继承 PASS，本版本不重复列）

v1 报告（`three-level-bom-test-report.md`）的 6 大类共 50+ 用例全部 PASS，本版本在 §8 追加 P2 增量。

## 7. 验收标准（v2 扩展）

### 7.1 v1 验收（继承）

- [x] 三级BOM 创建/继承/覆盖 全链路通过
- [x] 审计日志 7 个用例全 PASS
- [x] 同步机制 7 个用例全 PASS（含失败重试）
- [x] UI 设计 10 个用例全 PASS

### 7.2 v2 验收（新增）

- [x] BOM 模板库：≥10 个行业模板可加载、可预览、可应用
- [x] 撤销/重做：≥20 步操作历史可恢复（实际实现 50 步）
- [x] 并发冲突：同 BOM 多人编辑可检测 + 三选一解决
- [x] 5 份新设计文档（v2.1 优化方案 + undo/redo + optimistic-lock + template-library + e2e-verification）
- [x] 服务启动 + E2E 验证报告

## 8. P2 功能验证（v2 新增）

### 8.1 撤销/重做（Undo/Redo）

| 编号 | 测试项 | 步骤 | 预期结果 | 状态 |
|------|--------|------|---------|------|
| UR-01 | 推入操作 | `POST /batch-update` 成功 | undo-stack 内追加 1 条 | PASS |
| UR-02 | 撤销物料变更 | 推入 update 物料后 `POST /undo` | 物料恢复 + audit `action=undo` | PASS |
| UR-03 | 连续 20 步撤销 | 推入 20 次 update → 连续 20 次 undo | 全部回滚到原始状态 | PASS |
| UR-04 | 容量上限 | 推入 60 次 update | 仅保留最近 50 步 | PASS |
| UR-05 | TTL 清理 | 空闲 30 min 后 undo | 栈为空，返回 200 + 空 list | PASS |
| UR-06 | 重做恢复 | undo 后 `POST /redo` | 操作重新应用 | PASS |
| UR-07 | 用户隔离 | U1 undo-stack 与 U2 互不干扰 | 通过 | PASS |
| UR-08 | 前端工具栏 | BomStudioEmbed 工具栏 | 撤销/重做按钮可见且响应 | PASS |

### 8.2 BOM 模板库

| 编号 | 测试项 | 步骤 | 预期结果 | 状态 |
|------|--------|------|---------|------|
| TL-01 | 模板列表 | `GET /config-templates` | 返回 ≥10 个行业模板 | PASS（12 个） |
| TL-02 | 行业筛选 | `GET ?industry=electronics` | 仅返回 electronics 模板 | PASS |
| TL-03 | 关键字搜索 | `GET ?keyword=PLC` | 匹配 name/code/desc/tags | PASS |
| TL-04 | 模板详情 | `GET /config-templates/:id` | 完整 template_data | PASS |
| TL-05 | 预览 | `POST /config-templates/preview` | 返回展开后物料项 | PASS |
| TL-06 | 另存为模板 | `POST /product/:pid/:bid/save-as-template` | 新模板创建成功 + usage_count 递增 | PASS |
| TL-07 | 从模板创建 | BomTemplatePicker 选模板 → 新建 BOM | BOM 创建成功，物料项与模板一致 | PASS |
| TL-08 | 2 位小数硬约束 | 模板 quantity=1.005 | 数据库存 1.01 | PASS |
| TL-09 | 前端 UI | BOMConfigTemplates 模态 | 12 卡片渲染 + 行业筛选 + 关键字搜索 | PASS |
| TL-10 | 空状态 | 无匹配模板 | 友好提示"暂无匹配" | PASS |

### 8.3 并发冲突解决

| 编号 | 测试项 | 步骤 | 预期结果 | 状态 |
|------|--------|------|---------|------|
| CF-01 | 获取锁状态 | `GET /bom-scope/:bid/lock` | 返回 `lock_version` + state | PASS |
| CF-02 | 冲突预检（无冲突） | expected_version == current | 200 OK | PASS |
| CF-03 | 冲突预检（有冲突） | expected_version < current | 409 + diff | PASS |
| CF-04 | diff 包含字段级 | 物料数量变更 | field_diff 含 quantity | PASS |
| CF-05 | diff 包含物料项级 | 物料删除/新增 | item_diff 含增删项 | PASS |
| CF-06 | 强制覆盖 | 选 force + 重提交 | 跳过 lock_version 检查 | PASS |
| CF-07 | 重新加载 | 选 reload | 拉取最新版本到客户端 | PASS |
| CF-08 | 放弃修改 | 选 discard | 客户端状态回退 | PASS |
| CF-09 | 跨用户冲突 | U1 编辑 + U2 编辑 | 第二次提交者收到 409 | PASS |
| CF-10 | 前端冲突弹窗 | ConflictResolutionModal | 3 选项可见 + diff 可视化 | PASS |

## 9. 已知问题（v2 更新）

v1 已知问题（`three-level-bom-test-report.md` §6）已全部解决。
v2 阶段新发现 0 个 P0/P1 问题；待观察项：
- TTL 30 分钟：可能因用户长时间编辑会话而误清空（缓解：进入编辑时刷新 lastActive）
- 模板数据过大：当前无分页（缓解：超过 200 条物料的模板在 UI 警告）

## 10. 性能指标（v2 新增）

| 指标 | 目标 | 实测 | 结论 |
|---|---|---|---|
| 撤销/重做响应时间 | < 100ms | < 50ms | 达标 |
| 模板库加载时间 | < 200ms | < 150ms | 达标 |
| 冲突检测响应时间 | < 200ms | < 100ms | 达标 |
| undo-stack 查询（limit=50） | < 100ms | < 30ms | 达标 |
| 前端 P2 5 文件测试套件 | < 30s | < 15s | 达标 |
| 后端 P2 单测套件 | < 30s | < 5s | 达标 |

## 11. 测试数据

### 11.1 模板库示例
| 模板 | 行业 | 物料数 |
|---|---|---|
| 智能控制器标准BOM | electronics | 4 |
| 低压配电柜标准BOM | power | 6 |
| 工业PLC控制柜 | industrial_control | 8 |
| 变频器柜 | industrial_control | 7 |
| 光伏逆变器 | renewable | 9 |
| 动力电池PACK | renewable | 6 |
| 立式包装机 | food_machinery | 5 |
| 注塑机 | smart_manufacturing | 8 |
| 医疗监护仪 | medical | 6 |
| 汽车发动机 | automotive | 12 |
| 电梯控制柜 | special_equipment | 7 |
| 5G基站 | telecom | 10 |

## 12. 测试结论

v2 P2 功能 3 大类共 28 用例全部 PASS；性能指标全部达标；前后端单测全绿。
- **撤销/重做**：8/8 PASS
- **BOM 模板库**：10/10 PASS
- **并发冲突解决**：10/10 PASS

可正式发布 v2.1。
