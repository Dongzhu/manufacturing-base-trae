# 文档归档说明

> 本目录仅保留历史文档,新文档请放在 `docs/` 的对应子目录。

## 目录结构

```
docs/_archive/
├── root-legacy/             ← 原 docs/ 根目录散落文件 (v1.6 文档重构前)
│   ├── architecture.md
│   ├── business-flow.md
│   ├── development.md
│   ├── design_master_plan.md
│   ├── design_plan{1,2,3}.md
│   ├── logic-flow.md
│   └── 财务合同模块设计规范.md
│
├── v2.0/                    ← v2.0 时代的完整文档集 (10 篇)
│   └── v2.0-01 ~ 10 + 交付验收报告
│
├── 架构设计/                 ← 旧"架构设计"目录 (已被 01-architecture/ 取代)
│   ├── 01-系统架构总设计.md
│   ├── 02-领域模型与数据流.md
│   ├── 03-工序流程与业务逻辑.md
│   ├── 04-数据库设计.md
│   ├── 05-优化规划与路线图.md
│   └── 06-电力场景测试数据规范.md
│
├── 优化/                     ← 旧"优化"目录
│   └── AI提示词_*.md, 交付验收报告.md, 优化02.md, 系统功能验证*.md
│
└── test/                     ← 旧"test"目录
    ├── power-grid-test-report.md
    └── state-machine-verification-report.md
```

## 何时引用归档

- 仅当新版文档缺失对应内容时
- 用于追溯设计决策历史
- 重大重构对比

## 何时清理

每 6 个月评估一次,如归档内容已被新版完全覆盖,经评审后可删除。
