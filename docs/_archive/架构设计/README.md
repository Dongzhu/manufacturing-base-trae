# 智造全链路管控系统 — 架构设计文档

> 版本：v1.2.1 · 更新：2026-06-17  
> 本文档集描述**当前已实现**的单栈形态（Go + Vue3 + MySQL），与 `docs/architecture.md` 中的远期多后端规划区分。  
> **预览说明**：Mermaid 图使用标准 `flowchart` / `erDiagram` / `stateDiagram` / `sequenceDiagram` / `gantt` / `pie` 语法。请安装推荐扩展 **Markdown Preview Mermaid Support**（`bierner.markdown-mermaid`），并用 `Ctrl+Shift+V` 打开 Markdown 预览；工作区已启用 `markdown.mermaid.enabled`。编写规范见 [01-系统架构总设计 §2.0.2](./01-系统架构总设计.md#202-mermaid-图表编写规范)。

## 文档索引

| 文档 | 说明 | 核心图示 |
|------|------|----------|
| [01-系统架构总设计](./01-系统架构总设计.md) | 技术栈、分层、模块边界、部署拓扑 | 系统架构图、部署拓扑图、模块边界图、请求时序图 |
| [02-领域模型与数据流](./02-领域模型与数据流.md) | 项目/批次/工序/追溯主键与跨模块数据流 | 领域 ER 图、追溯主键传播图、九步数据流图、WorkContext 流 |
| [03-工序流程与业务逻辑](./03-工序流程与业务逻辑.md) | 九步工序、三条流程线、Workflow 编排 | 工序泳道图、状态机图、Workflow 时序图、用例图、业务流向图 |
| [04-数据库设计](./04-数据库设计.md) | 表结构、迁移、配置化表、ER 关系 | 分域 ER 图、Scope 字段关系图、迁移依赖图、持久化流向图 |
| [05-优化规划与路线图](./05-优化规划与路线图.md) | 已完成项、技术债、优先级路线图 | 演进路线图、双源配置关系图、里程碑甘特 |
| [06-电力场景测试数据规范](./06-电力场景测试数据规范.md) | 10 项目 + 3 条完整链路的数据规范与验证 | 三条样本链路图、数据注入流向图、验证清单流程图 |

## 图示总览（快速导航）

```mermaid
flowchart TB
  subgraph docs[架构设计文档集]
    D01["01 系统架构"]
    D02["02 领域与数据流"]
    D03["03 工序与业务"]
    D04["04 数据库"]
    D05["05 路线图"]
    D06["06 电力测试数据"]
  end

  D01 -- "部署/分层/模块" --> ARCH[系统架构图]
  D02 -- "实体/追溯" --> ER[领域 ER 图]
  D02 -- "correlation_id" --> TRACE[追溯传播图]
  D03 -- "九步工序" --> FLOW[业务流向图]
  D03 -- "Workflow" --> SEQ[编排时序图]
  D03 -- "角色场景" --> UC[用例图]
  D04 -- "表关系" --> DB_ER[数据库 ER 图]
  D04 -- "迁移" --> MIG[迁移依赖图]
  D06 -- "PWR-101/104/107" --> CHAIN[完整链路样本图]
```

## 关联文档

- 逻辑流详解：[../logic-flow.md](../logic-flow.md)（接口级逻辑，1255 行）
- 业务流程：[../business-flow.md](../business-flow.md)（业务规则与场景，725 行）
- 开发指南：[../development.md](../development.md)
- 电力测试报告：[../test/power-grid-test-report.md](../test/power-grid-test-report.md)
- OpenAPI 契约：[../../contracts/openapi.yaml](../../contracts/openapi.yaml)

## 当前实现 vs 远期规划

| 维度 | **当前实现** | 远期规划（见 architecture.md） |
|------|-------------|-------------------------------|
| 后端 | Go 1.24 单体 Gin | Java/C++/Python 多后端 |
| 数据库 | MySQL 8 | PostgreSQL + TimescaleDB |
| 主前端 | Vue3 + Naive UI | + React 大屏 + Angular 表单 |
| 消息 | 同步 Workflow + trace 表 | Kafka 事件总线 |
| 配置 | DB 表 + API（部分前端仍硬编码） | 全配置驱动 UI |
