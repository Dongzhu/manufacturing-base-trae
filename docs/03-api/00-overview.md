# 00 API 通用约定

## 1. 基础信息

- **Base URL**: `/api/v1`
- **协议**: HTTPS (生产) / HTTP (本地)
- **数据格式**: `application/json; charset=utf-8`
- **字符集**: UTF-8

## 2. 鉴权

```
Authorization: Bearer <access_token>
```

- 登录获取: `POST /api/v1/auth/login`
- 刷新: `POST /api/v1/auth/refresh`
- 注销: `POST /api/v1/auth/logout`

无 token 访问受保护接口: `401 Unauthorized`。

## 3. 通用响应

### 3.1 成功

```json
{ "data": <T> }
```

### 3.2 列表 (分页)

```json
{
  "data": [...],
  "total": 123,
  "page": 1,
  "page_size": 20
}
```

### 3.3 错误

```json
{
  "code": 40400,
  "message": "模板不存在",
  "trace_id": "abc-123"
}
```

## 4. 错误码

| code | 含义 |
|------|------|
| 0 | 成功 |
| 40000 | 参数错误 |
| 40100 | 未认证 |
| 40300 | 无权限 |
| 40400 | 资源不存在 |
| 40900 | 状态冲突 |
| 42200 | 业务校验失败 |
| 42900 | 限流 |
| 50000 | 服务异常 |
| 50010 | 数据库错误 |
| 50020 | 外部服务错误 |
| 50100 | 模板渲染失败 |

## 5. 分页

| 参数 | 类型 | 默认 |
|------|------|------|
| `page` | int | 1 |
| `page_size` | int | 20 (最大 200) |

## 6. 排序

- `sort_by=field&sort_order=asc|desc`
- 多个字段: `sort_by=field1,field2&sort_order=asc,desc`

## 7. 过滤

- 通用: `?key=value&key2=value2`
- 范围: `?created_at_from=2026-01-01&created_at_to=2026-12-31`
- 模糊: `?search=keyword` (后端 INSTR / LIKE)

## 8. 限流

- 默认: 200 req/min/user
- 模板渲染: 5 req/min/user
- 报告生成: 10 req/min/user

响应: `429 Too Many Requests`,含 `Retry-After`。

## 9. 幂等

- 写操作建议携带 `Idempotency-Key` 头,24h 内同 key 同结果

## 10. 追踪

- 请求/响应头: `X-Trace-Id` (UUID v4)
- 服务端透传,日志含 trace_id

## 11. 版本

- 当前: `v1`
- 兼容期: 老版本保留 6 个月
- 破坏性变更走 `/api/v2`

## 12. 时间格式

- ISO 8601: `2026-06-21T10:30:00Z`
- 全部 UTC (数据库存 UTC,前端按用户时区显示)
