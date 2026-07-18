# 01 测试计划

## 1. 测试金字塔

```
        E2E (Playwright)         慢,少
       Integ (Gin + sqlmock)     中
      Unit (Go testing / Vitest)  快,多
```

## 2. 覆盖率目标

| 层级 | 目标 |
|------|------|
| Service (Go) | ≥ 70% |
| Handler (Go) | ≥ 50% |
| Composable (Vue) | ≥ 60% |
| 核心组件 (Vue) | ≥ 50% |
| E2E 主流程 | 100% |

## 3. 测试类型

### 3.1 单元 (Unit)

- Service 层: 业务逻辑、状态机转换
- Composable: 状态管理
- 工具函数: date / format / calc

### 3.2 集成 (Integ)

- Handler + DB (testcontainers / sqlite-memory)
- Handler + 外部 service (mock)
- 完整 API 流程

### 3.3 E2E (Playwright)

- 登录/登出
- 创建 PO → 审批 → 入库 → PPO → 完工
- 质量检验 → 报告生成 (binding)
- 模板创建 → binding 配置 → 详情生成报告
- 追溯图查询

### 3.4 性能 (k6 / wrk)

- 报告渲染 P99 < 1s
- 列表 API P99 < 300ms
- 详情 API P99 < 200ms

### 3.5 安全 (sqlmap / OWASP ZAP)

- SQL 注入
- XSS
- CSRF
- 越权

## 4. 测试环境

- `test`: 共享测试环境
- `staging`: 准生产
- `e2e-iso`: 每次 PR 独立环境 (docker compose)

## 5. 测试准入准出

### 5.1 准入

- 代码 review 通过
- 单测全绿
- 集成测试通过
- 无新增严重 lint 警告

### 5.2 准出

- 所有单测/集成/E2E 通过
- 覆盖率达标
- 性能基线未退化
- 安全扫描无新增高危


## 6. v1.7 模板样例工作台 测试用例

### 6.1 单元 (sample_test.go, 12 个)

| 用例 | 覆盖 |
|------|------|
| `TestSampleToFloat` | 7 个类型分支 (float64/int/int64/string/无效/nil/bool) |
| `TestSampleToFloatSafe` | 正常 + 无效输入 |
| `TestSampleDefaultStr` | 空 / 非空 |
| `TestNormalizeValue` | []byte / time.Time / int |
| `TestExtractPath` | 简单 / 嵌套 / 空 / 缺失路径 |
| `TestApplyTransform` | toUpper / toLower / toString / toFixed / toNumber / 未知 / 空 |
| `TestSplitArgs` | 数字 / 字符串 / 标识符混合 |
| `TestEvaluateFormula` | 优先级 / 括号 / 减法链 / 模板变量 / 空 / 缺失 |
| `TestRenderHTMLContent` | HTML escape / CSS 注入 |
| `TestExprParserNegativesAndDivByZero` | 一元负号 / 除零钳制 |
| `TestSmallHelpers` | or / defaultInt / ptrStr / toMap / toJSONMap |
| `TestValidSourceType` | 5 种合法 + 4 种非法 |

### 6.2 单元 (template-samples.test.ts, 11 个)

| 用例 | 覆盖 |
|------|------|
| FIELD_TYPES | 8 种类型完整 + value 唯一 |
| DATA_SOURCE_TYPES | 5 种类型完整 + 描述完整 |
| 样例状态机 | draft→active/archived + 终态约束 + 禁止回退 |

### 6.3 集成 (待 v1.8 补)

- POST /template-samples 全链路 (写库 + 写 revision)
- POST /template-samples/{id}/resolve 数据源 + 公式混合
- POST /template-samples/{id}/revisions/{n}/rollback 重建数据正确性

### 6.4 E2E (待 v1.8 补)

- Studio 新建样例 → 编辑字段 → 绑定数据源 → 预览 → 发布 → 回滚
