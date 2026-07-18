# 05 集成架构

## 1. 内部集成

### 1.1 跨服务调用

Go 主服务 → Python 报告服务 (HTTP, JSON)

```
Go BindingRender.Generate
  ↓
[if 需 PDF/DOCX/XLSX]
  POST {PYTHON_RENDER_URL}/api/render
  {
    template_id, html, format, options
  }
  ↓
[Python WeasyPrint/python-docx/openpyxl]
  ↓
返回 { file_id, file_size }
  ↓
[Go] 落 business_object_reports.file_id
```

### 1.2 事件总线 (可选, 规划中)

当启用 Kafka:

```
[业务状态变更]
  ↓
[Go service] 发 Topic: mfg.events.{domain}
  ↓
[消费者] 投影到 ES / BI / 通知服务
```

## 2. 外部集成

### 2.1 ERP 集成

- 方式: 定时同步 (dataio 任务) + 实时 Webhook
- 接口: ERP 提供的 OpenAPI 或数据库视图
- 字段映射: 见 `02-development/03-data-model.md` 集成章节
- 错误处理: 重试 3 次 → 死信 → 告警

### 2.2 MES 集成

- 工单/报工/工序数据: 单向推 MES
- 实时节拍: WebSocket (Node 服务, 可选)

### 2.3 WMS 集成

- 入库/出库指令: 推 WMS
- 库存回写: WMS → 本系统 (定时)

## 3. 数据导入导出

- 模块: `dataio`
- 格式: Excel (.xlsx) / CSV
- 入口: `/dataio/import/{entity}` 与 `/dataio/export/{entity}`
- 模板下载: 自动从 `custom_templates` 找 `template_type=xlsx` 的模板
