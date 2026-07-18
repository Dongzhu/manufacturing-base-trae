# 22 API 规则、编码与更新效果

这份文档补上上一版没说清楚的东西：接口怎么命名、单据号怎么编码、错误码怎么用、Swagger 更新后用户能看到什么变化，以及哪些内容不能再拿旧演示数据当示例。

## 本次更新具体变了什么

| 变化 | 用户能看到什么 |
|------|----------------|
| Go 后端新增 Swagger 文档服务 | 浏览器打开 `/docs` 就能看到 API 文档入口 |
| 新增自研 Swagger 通道 | `/docs/swagger` 可以搜索接口、查看参数、在线试调 |
| 新增官方 Swagger UI 兜底 | `/docs/swagger-official` 可在自研页面异常时继续查看文档 |
| OpenAPI 契约修复 | 删除重复 `CustomTemplateInput`,文档服务不再因 YAML 重复键报错 |
| 新增新手文档 | `21-api-docs-readable-guide.md` 解释第一次怎么接 API |
| 重写 SDK 示例 | `07-api-doc-sdk-examples.md` 改成登录、查列表、查详情、创建、处理错误的真实调用顺序 |
| 前端新增帮助入口 | 系统侧栏“系统”分组下有“API 帮助中心” |

## 示例数据规则

文档示例只允许出现三类值:

| 类型 | 写法 | 说明 |
|------|------|------|
| 占位符 | `<access_token>`、`<project_id>`、`<supplier_id>` | 读者需要替换成自己环境里的值 |
| 格式示例 | `PO-2026-000001` | 只说明编码格式,不表示数据库里一定有这条数据 |
| 请求结构示例 | `{ "page": 1, "page_size": 20 }` | 用来说明字段怎么写 |

不再把这些当成默认可用数据:

- `admin/admin123`
- `PO-2026-0001`
- `p-1`
- `s-1`
- “首批试制”
- `demo`、`mock`、旧演示项目里的固定 ID

如果确实需要演示数据,必须明确写“仅演示环境使用”。生产、联调、外部系统接入文档里不写旧演示数据。

## 接口命名规则

接口路径采用资源名,不要把动作乱塞到路径里。

| 场景 | 推荐 | 不推荐 |
|------|------|--------|
| 查询列表 | `GET /purchase/orders` | `GET /getPurchaseOrders` |
| 查询详情 | `GET /purchase/orders/{id}` | `GET /purchase/order/detail` |
| 创建 | `POST /purchase/orders` | `POST /purchase/orders/create` |
| 修改 | `PUT /purchase/orders/{id}` | `POST /purchase/orders/update` |
| 删除 | `DELETE /purchase/orders/{id}` | `POST /purchase/orders/delete` |
| 状态动作 | `POST /purchase/orders/{id}/submit` | `GET /purchase/orders/{id}/submit` |

状态动作可以出现在路径最后一段,例如 `submit`、`approve`、`reject`、`cancel`、`confirm`。这类接口必须在文档里说明当前状态要求。

## operationId 规则

`operationId` 给代码生成和 SDK 使用,必须稳定、唯一、可读。

| 接口 | operationId |
|------|-------------|
| `GET /purchase/orders` | `listPurchaseOrders` |
| `GET /purchase/orders/{id}` | `getPurchaseOrder` |
| `POST /purchase/orders` | `createPurchaseOrder` |
| `PUT /purchase/orders/{id}` | `updatePurchaseOrder` |
| `POST /purchase/orders/{id}/submit` | `submitPurchaseOrder` |

不要使用:

- `getList`
- `create`
- `doAction`
- `purchaseOrder1`
- `api001`

## 单据号编码规则

面向用户展示的单据号要稳定、可读,不能直接展示数据库 UUID。

| 业务对象 | 推荐格式 | 示例 |
|----------|----------|------|
| 项目 | `PRJ-YYYY-NNNNNN` | `PRJ-2026-000001` |
| 批次 | `LOT-YYYY-NNNNNN` | `LOT-2026-000001` |
| 采购订单 | `PO-YYYY-NNNNNN` | `PO-2026-000001` |
| 生产工单 | `MO-YYYY-NNNNNN` | `MO-2026-000001` |
| 质检单 | `QC-YYYY-NNNNNN` | `QC-2026-000001` |
| 出库单 | `OUT-YYYY-NNNNNN` | `OUT-2026-000001` |
| 发货单 | `SHP-YYYY-NNNNNN` | `SHP-2026-000001` |
| 合同 | `CTR-YYYY-NNNNNN` | `CTR-2026-000001` |
| 发票 | `INV-YYYY-NNNNNN` | `INV-2026-000001` |

文档中如果只是说明格式,写“示例: `PO-2026-000001`”。不要让读者误以为这条单据一定存在。

## ID 使用规则

| 字段 | 用途 | 示例 |
|------|------|------|
| `id` | 数据库主键,接口路径和关联使用 | UUID |
| `order_no` / `doc_no` | 展示给用户看的单据号 | `PO-2026-000001` |
| `correlation_id` | 串起全链路追溯 | UUID |
| `trace_id` | 排查一次请求的日志 | UUID |

调用接口时,路径里的 `{id}` 通常是 UUID,不是单据号。搜索框里可以输入单据号。

## 错误码规则

| 范围 | 含义 |
|------|------|
| `400xx` | 请求格式错,例如 JSON 写错、参数类型不对 |
| `401xx` | 登录问题,例如没 token、token 过期 |
| `403xx` | 权限问题,例如没有模块权限或工作范围不匹配 |
| `404xx` | 资源不存在 |
| `409xx` | 状态冲突,例如单据已审批却还想修改 |
| `422xx` | 业务校验失败,例如数量不能小于 0 |
| `429xx` | 请求太频繁 |
| `500xx` | 服务端异常 |

返回错误时必须带 `trace_id`:

```json
{
  "code": 42200,
  "message": "业务校验失败",
  "trace_id": "<trace_id>",
  "details": {
    "quantity": "必须大于 0"
  }
}
```

`message` 给用户看,`trace_id` 给后端查日志,`details` 给前端定位字段。

## 分页和查询规则

列表接口统一使用这些参数:

| 参数 | 默认 | 说明 |
|------|------|------|
| `page` | `1` | 第几页 |
| `page_size` | `20` | 每页条数,最大建议 200 |
| `search` | 空 | 关键字搜索 |
| `sort_by` | 视接口而定 | 排序字段 |
| `sort_order` | `desc` | `asc` 或 `desc` |

返回结构:

```json
{
  "data": [],
  "total": 0,
  "page": 1,
  "page_size": 20
}
```

不要让同一系统里一部分接口用 `pageSize`,另一部分用 `page_size`。当前 API 文档统一采用下划线。

## 状态动作规则

只读操作用 `GET`,会改变状态的操作用 `POST`。

| 动作 | 方法 | 示例 |
|------|------|------|
| 提交 | `POST` | `/purchase/orders/{id}/submit` |
| 审批通过 | `POST` | `/purchase/orders/{id}/approve` |
| 驳回 | `POST` | `/purchase/orders/{id}/reject` |
| 取消 | `POST` | `/purchase/orders/{id}/cancel` |
| 确认 | `POST` | `/warehouse/outbound/{id}/confirm` |

这类接口必须写清楚:

- 当前允许哪些状态调用
- 调用后变成什么状态
- 谁有权限调用
- 失败时返回哪个错误码

## Swagger 页面应该体现什么

打开 `/docs` 应该能看到:

- 文档门户说明先看哪里
- 自研 Swagger 入口
- 官方 Swagger 兜底入口
- OpenAPI YAML 入口
- 健康检查入口
- 当前 paths、operations、schemas 数量

打开 `/docs/health` 应该能看到:

- `ok: true`
- `path_count`
- `operation_count`
- `schema_count`
- `official_assets: true`
- `self_channel`
- `official_fallback`

打开 `/docs/swagger` 应该能看到:

- 顶部“自研 Swagger 通道”
- Swagger UI 搜索框
- API 分组
- `Try it out`
- `operationId`

打开 `/docs/swagger-official` 应该能看到:

- 官方 Swagger UI 页面
- 顶部“官方 Swagger UI 兜底通道”
- 同样读取 `/openapi.yaml`

## 文档更新时要同步哪里

改接口时不要只改 Go handler。至少同步这些地方:

| 改动 | 必改文件 |
|------|----------|
| 新增接口 | `contracts/openapi.yaml` |
| 改请求字段 | `contracts/openapi.yaml`、对应 SDK 文档 |
| 改错误码 | `docs/03-api/00-overview.md`、相关接口说明 |
| 改单据号规则 | 本文档、开发规范、相关业务 API 文档 |
| 改 Swagger 服务 | `20-swagger-go-official-fallback.md` |
| 改 SDK 示例 | `docs/04-sdk/07-api-doc-sdk-examples.md` |

## 这次不再使用旧演示数据

旧演示数据可以保留给 E2E、录屏和无后端展示,但 API 文档和 SDK 文档里不把它当成接入样例。

以后文档示例采用:

```text
<access_token>
<project_id>
<supplier_id>
PO-YYYY-NNNNNN
```

读者看到尖括号就知道要替换成自己的真实值。读者看到 `YYYY` 和 `NNNNNN` 就知道这是编码格式,不是固定数据。

