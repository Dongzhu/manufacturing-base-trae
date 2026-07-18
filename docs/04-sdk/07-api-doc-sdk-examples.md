# 07 API 调用示例

这份文档给会写代码的人看。目标很简单：复制一段代码，能登录、能查数据、能看懂错误。

如果你还不知道 API 文档入口在哪里，先看:

```text
docs/03-api/21-api-docs-readable-guide.md
```

## 调用前要知道的三件事

| 你要知道什么 | 示例 |
|--------------|------|
| 服务地址 | `http://localhost:8088/api/v1` |
| 登录接口 | `POST /auth/login` |
| 文档入口 | `http://localhost:8090/docs` |

业务接口基本都要登录。先拿 `access_token`，后续请求都带:

```text
Authorization: Bearer <access_token>
```

## 用 curl 跑通第一条链路

登录:

```bash
curl -X POST "http://localhost:8088/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"<你的账号>\",\"password\":\"<你的密码>\"}"
```

查采购订单:

```bash
curl "http://localhost:8088/api/v1/purchase/orders?page=1&page_size=20" \
  -H "Authorization: Bearer <access_token>"
```

如果能查到列表，说明地址、账号、权限都基本没问题。

## 前端 TypeScript 写法

项目里已经有统一请求封装，业务代码不要直接写 `fetch`。推荐每个业务域一个文件，例如 `src/api/purchase.ts`。

```ts
import request from '@/api/request'

export interface PurchaseOrder {
  id: string
  order_no: string
  state: string
  project_id?: string
  supplier_id?: string
  created_at?: string
}

export interface PageResult<T> {
  data: T[]
  total: number
  page: number
  page_size: number
}

export function listPurchaseOrders(params: {
  page?: number
  page_size?: number
  search?: string
  state?: string
}) {
  return request.get<PageResult<PurchaseOrder>>('/purchase/orders', { params })
}

export function getPurchaseOrder(id: string) {
  return request.get<PurchaseOrder>(`/purchase/orders/${id}`)
}
```

页面里这样用:

```ts
const result = await listPurchaseOrders({
  page: 1,
  page_size: 20,
  search: 'PO-YYYY-NNNNNN',
})

rows.value = result.data
total.value = result.total
```

## JavaScript fetch 写法

外部 H5 或简单页面可以用这个最小封装:

```js
async function apiFetch(path, options = {}) {
  const token = localStorage.getItem('access_token')
  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
      ...(options.headers || {})
    }
  })

  const body = await response.json().catch(() => ({}))

  if (!response.ok) {
    const error = new Error(body.message || `请求失败: ${response.status}`)
    error.code = body.code
    error.trace_id = body.trace_id
    error.details = body.details
    throw error
  }

  return body
}

const orders = await apiFetch('/purchase/orders?page=1&page_size=20')
```

创建采购订单:

```js
const created = await apiFetch('/purchase/orders', {
  method: 'POST',
  body: JSON.stringify({
    project_id: '项目 ID',
    supplier_id: '供应商 ID',
    expected_date: '2026-07-01',
    remarks: '<业务备注>'
  })
})
```

## Go 写法

适合后端服务之间调用。先写一个小客户端:

```go
package mfgsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func (c *Client) Do(ctx context.Context, method, path string, body any, out any) error {
	var reqBody *bytes.Reader
	if body == nil {
		reqBody = bytes.NewReader(nil)
	} else {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reqBody)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			TraceID string `json:"trace_id"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		return fmt.Errorf("API 调用失败: HTTP %d, code=%d, message=%s, trace_id=%s",
			resp.StatusCode, apiErr.Code, apiErr.Message, apiErr.TraceID)
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
```

调用采购订单列表:

```go
client := &mfgsdk.Client{
	BaseURL: "http://localhost:8088/api/v1",
	Token:   "<access_token>",
}

var result map[string]any
err := client.Do(
	context.Background(),
	http.MethodGet,
	"/purchase/orders?page=1&page_size=20",
	nil,
	&result,
)
```

## Python 写法

适合脚本、数据同步、小型集成任务:

```python
import requests

class ManufacturingClient:
    def __init__(self, base_url: str, token: str):
        self.base_url = base_url.rstrip("/")
        self.token = token

    def request(self, method: str, path: str, **kwargs):
        headers = kwargs.pop("headers", {})
        headers["Authorization"] = f"Bearer {self.token}"
        headers["Content-Type"] = "application/json"

        resp = requests.request(
            method,
            self.base_url + path,
            headers=headers,
            timeout=20,
            **kwargs,
        )

        try:
            body = resp.json()
        except Exception:
            body = {}

        if resp.status_code >= 400:
            raise RuntimeError(
                f"API 调用失败: HTTP {resp.status_code}, "
                f"code={body.get('code')}, "
                f"message={body.get('message')}, "
                f"trace_id={body.get('trace_id')}"
            )

        return body

client = ManufacturingClient("http://localhost:8088/api/v1", "<access_token>")
orders = client.request("GET", "/purchase/orders", params={"page": 1, "page_size": 20})
```

## 错误怎么处理

不要只看 HTTP 状态码。系统会返回自己的 `code` 和 `trace_id`:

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

客户端建议这样处理:

| code | 前端提示 | 后端处理 |
|------|----------|----------|
| `40100` | 登录已过期 | 重新登录或刷新 token |
| `40300` | 没有权限 | 检查角色、模块权限、工作范围 |
| `40400` | 数据不存在 | 检查 ID 是否来自当前环境 |
| `40900` | 当前状态不能操作 | 重新查询详情后再判断按钮是否可用 |
| `42200` | 输入有误 | 把 `details` 显示到字段旁边 |
| `42900` | 请求太频繁 | 稍后重试 |
| `50000` | 服务异常 | 记录 `trace_id` 给后端排查 |

## 文档看不懂时怎么定位

先别翻完整 YAML。按这个顺序查:

1. 打开 `/docs/swagger`。
2. 搜索接口关键词，比如 `login`、`purchase`、`template`。
3. 找到接口后只看三个块: `Parameters`、`Request body`、`Responses`。
4. 复制示例请求跑一次。
5. 出错后看 `code`、`message`、`trace_id`。

如果 Swagger 页面异常，打开:

```text
/docs/swagger-official
```

如果连官方兜底也打不开，打开:

```text
/docs/health
```

`ok` 不是 `true` 时，把返回内容发给后端。

## 新增接口怎么写文档

后端新增接口时，至少写到调用方能复制:

```yaml
summary: 创建采购订单
operationId: createPurchaseOrder
description: |
  创建草稿状态的采购订单。创建后可继续写入明细并提交审批。
requestBody:
  required: true
  content:
    application/json:
      schema:
        $ref: "#/components/schemas/PurchaseOrderInput"
      examples:
        minimal:
          value:
            project_id: "项目 ID"
            supplier_id: "供应商 ID"
            expected_date: "2026-07-01"
responses:
  "200":
    description: 创建成功
  "401":
    description: 未登录或 token 过期
  "403":
    description: 无权限
  "422":
    description: 参数或业务规则不通过
```

一句话标准: 别只告诉别人“这个接口是什么”，要告诉别人“怎么调、填什么、错了怎么办”。

## 验证命令

```powershell
cd backend-go
go test ./internal/api/handler ./cmd/swagger-server
go run ./cmd/swagger-server
```

打开:

```text
http://localhost:8090/docs
```
