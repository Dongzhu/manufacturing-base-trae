# 智造系统 Angular 前端

Angular 17 + Material 3 — 复杂审批流程配置与 JSON Schema 动态表单引擎。

## 功能

| 路由 | 说明 |
|------|------|
| `/` | 首页导航 |
| `/workflow` | 审批节点编排 + JSON 导出 |
| `/schema-form` | IQC 检验 Schema → Reactive Form |

## 快速开始

```bash
cd frontend-angular
npm install
npm start
# http://localhost:4200
```

API 代理：`/api` → `http://localhost:8088`（需 Go 后端在线）

## 与管理端关系

- **Vue 管理端**（`:3000`）：日常业务操作
- **React 大屏**（`:3001`）：KPI 驾驶舱
- **Angular 流程中心**（`:4200`）：审批/表单配置工具
