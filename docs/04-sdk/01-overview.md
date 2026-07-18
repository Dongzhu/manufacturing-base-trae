# 01 SDK 总览

## 1. 通用约定

| 项 | 约定 |
|----|------|
| Base URL | `/api/v1` (相对域名) |
| 数据格式 | `application/json; charset=utf-8` |
| 字符集 | UTF-8 |
| 时间 | ISO 8601 (UTC) |
| 鉴权 | `Authorization: Bearer <token>` |
| 追踪 | `X-Trace-Id` 头 (UUID v4) |
| 错误响应 | `{code, message, trace_id}` |
| 分页 | `page, page_size` (默认 1, 20) |
| 排序 | `sort_by, sort_order` |
| 幂等 | `Idempotency-Key` 头 |

## 2. HTTP 方法

| Method | 用途 | 幂等 |
|--------|------|------|
| GET | 查询 | 是 |
| POST | 创建/动作 | 否 (建议带 Idempotency-Key) |
| PUT | 全量更新 | 是 |
| PATCH | 部分更新 | 是 |
| DELETE | 删除 | 是 |

## 3. 错误处理范式

### 前端 (Vue)

```ts
import { useMessage } from 'naive-ui'

const message = useMessage()
try {
  const r = await createTemplate(payload)
  message.success('已创建')
} catch (e: any) {
  const code = e?.response?.data?.code
  const msg = e?.response?.data?.message ?? '未知错误'
  if (code === 40100) router.push('/login')
  else if (code === 40300) message.error('权限不足')
  else if (code === 42200) message.warning(msg)
  else message.error(msg + ' (' + e?.response?.data?.trace_id + ')')
}
```

### 后端 (Go)

```go
if err != nil {
    slog.Error("create template", "error", err, "trace_id", trace.FromCtx(c))
    apperr.WriteJSON(c, err)
    return
}
```

## 4. 重试与超时

- 默认超时: 30s (前端), 10s (后端调用 Python)
- 重试: 网络错误 1 次, 业务错误不重试
- 报告渲染: 60s (Python)
