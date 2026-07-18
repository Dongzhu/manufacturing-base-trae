# 21 给第一次接 API 的人看的说明

这份文档只回答一个问题：一个新同事或外部系统要调用智造系统 API，应该从哪里开始，怎么确认自己调对了，出错时该看什么。

## 先看这几个入口

| 入口 | 什么时候用 |
|------|------------|
| `/docs` | 不知道从哪开始时先打开它，里面有自研文档入口、Swagger 入口和健康检查 |
| `/docs/swagger` | 想查某个接口有哪些参数、能不能在线试调时用它 |
| `/docs/swagger-official` | 自研页面异常或展示不完整时，用官方 Swagger UI 兜底 |
| `/openapi.yaml` | 给代码生成器、SDK 生成器、自动化测试使用 |
| `/docs/health` | 怀疑文档服务没起来、OpenAPI 文件有问题时看它 |

本地独立启动文档服务:

```powershell
cd backend-go
go run ./cmd/swagger-server
```

浏览器打开:

```text
http://localhost:8090/docs
```

如果你看到文档门户页面，说明文档服务已经正常。

## 一个接口怎么读

打开 `/docs/swagger` 后，按这个顺序看，不要一上来就翻 Schema:

1. 先看左侧分组，例如 `Auth`、`Purchase`、`Quality`。
2. 找接口标题，例如 `POST /auth/login`、`GET /purchase/orders`。
3. 看 `Parameters`，这里是地址参数和查询参数。
4. 看 `Request body`，这里是要传的 JSON。
5. 看 `Responses`，这里是接口会返回什么。
6. 点 `Try it out`，填入参数后试调。

接口路径前面的动词含义很固定:

| 方法 | 含义 | 例子 |
|------|------|------|
| `GET` | 查询 | 查询采购订单列表 |
| `POST` | 新增或触发动作 | 创建采购订单、提交审批 |
| `PUT` | 修改整条记录 | 更新采购订单草稿 |
| `DELETE` | 删除 | 删除草稿单据 |

## 第一次调用按这个顺序

先登录拿 token:

```bash
curl -X POST "http://localhost:8088/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"<你的账号>\",\"password\":\"<你的密码>\"}"
```

返回里会有 `access_token`。后面的请求都带上:

```bash
curl "http://localhost:8088/api/v1/purchase/orders?page=1&page_size=20" \
  -H "Authorization: Bearer <access_token>"
```

如果这一步能返回列表，说明三件事都通了:

- 服务地址没错
- token 有效
- 当前账号有采购模块权限

## 常见查询怎么写

列表查询通常长这样:

```text
GET /api/v1/purchase/orders?page=1&page_size=20&search=PO-YYYY-NNNNNN
```

常见参数:

| 参数 | 意思 | 示例 |
|------|------|------|
| `page` | 第几页 | `1` |
| `page_size` | 每页多少条 | `20` |
| `search` | 关键字搜索 | `PO-YYYY-NNNNNN` |
| `state` | 状态过滤 | `draft`、`approved` |
| `project_id` | 按项目过滤 | UUID |
| `date_from` / `date_to` | 日期范围 | `2026-01-01` |

列表返回一般包含:

```json
{
  "data": [],
  "total": 0,
  "page": 1,
  "page_size": 20
}
```

看到 `total` 就知道总数，看到 `data` 就是当前页数据。

## 创建接口怎么写

创建采购订单的请求大致是:

```bash
curl -X POST "http://localhost:8088/api/v1/purchase/orders" \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d "{
    \"project_id\": \"<project_id>\",
    \"supplier_id\": \"<supplier_id>\",
    \"expected_date\": \"2026-07-01\",
    \"remarks\": \"<业务备注>\"
  }"
```

如果不知道哪些字段必填，打开 `/docs/swagger`，找到 `POST /purchase/orders`，看 `Request body` 的 schema 和 examples。

## 出错时先看这三个字段

错误返回通常长这样:

```json
{
  "code": 42200,
  "message": "业务校验失败",
  "trace_id": "f3c8f1d2-1d9a-4e1a-b22e-4d19dbe5e9ef",
  "details": {
    "items[0].qty": "必须大于 0"
  }
}
```

先看:

| 字段 | 怎么理解 |
|------|----------|
| `code` | 系统错误码，比 HTTP 状态更具体 |
| `message` | 给人看的错误说明 |
| `trace_id` | 给后端排查日志用 |
| `details` | 哪个字段错了 |

常见错误码:

| 错误码 | 通常原因 | 你该怎么处理 |
|--------|----------|--------------|
| `40100` | 没登录或 token 过期 | 重新登录 |
| `40300` | 没权限 | 换账号或找管理员开权限 |
| `40400` | ID 不存在 | 检查路径里的 ID |
| `40900` | 状态不允许 | 刷新详情，看当前状态 |
| `42200` | 参数或业务规则不通过 | 看 `details` |
| `42900` | 调太频繁 | 等一会再试 |
| `50000` | 服务异常 | 带 `trace_id` 找后端 |

## Swagger 页面怎么看不晕

不要一次展开全部接口。建议这样用:

- 想登录，搜 `login`
- 想查采购订单，搜 `purchase orders`
- 想看模板，搜 `template`
- 想看追溯，搜 `traceability`

Swagger 页面右上角有搜索框，输入接口名、路径片段或 tag 都可以。

## 给前端同事

前端不要把 baseURL 写死在页面里，统一走 `src/api/request.ts`。业务 API 文件放在 `src/api/` 下面，例如:

```ts
import request from '@/api/request'

export function listPurchaseOrders(params: {
  page?: number
  page_size?: number
  search?: string
}) {
  return request.get('/purchase/orders', { params })
}
```

页面只关心业务:

```ts
const rows = await listPurchaseOrders({ page: 1, page_size: 20 })
```

## 给后端同事

后端新增接口时，代码和 OpenAPI 要一起改。至少补齐:

- `summary`: 一句话说明接口干什么
- `operationId`: 唯一方法名
- `parameters`: 查询参数和路径参数
- `requestBody`: 请求 JSON
- `responses`: 成功和常见失败
- `examples`: 一个能直接复制的例子

不要只写“创建成功”“查询成功”。调用方最需要知道的是字段怎么填、什么状态下不能调、出错时怎么处理。

## 给外部系统

外部系统通常只需要四类接口:

| 场景 | 先看哪些接口 |
|------|--------------|
| 同步主数据 | 物料、供应商、客户、项目 |
| 创建业务单据 | 采购订单、销售订单、生产工单 |
| 查询进度 | 追溯图、时间线、状态字段 |
| 导入导出 | `DataIO` 分组 |

如果只是做系统对接，不需要先理解所有业务模块。先跑通登录和一个列表查询，再接具体业务。

## 判断自己接对没有

满足这些条件，就算第一阶段接通:

- `/docs/health` 返回 `ok: true`
- 登录接口返回 `access_token`
- 带 token 能查到一个列表
- 创建接口返回新记录 ID
- 出错时能拿到 `code` 和 `trace_id`

下一步再看 SDK 示例:

```text
docs/04-sdk/07-api-doc-sdk-examples.md
```
