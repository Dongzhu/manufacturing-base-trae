# 06 集成示例

## 1. cURL

```bash
# 登录
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' \
  | python -c "import sys,json;print(json.load(sys.stdin)['data']['access_token'])")

# 列表模板
curl -H "Authorization: Bearer $TOKEN" \
  'http://localhost:8080/api/v1/templates?entity_type=purchase.order&status=active'

# 创建 binding
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"binding_name":"高压订单-标准","entity_type":"purchase.order","template_id":"<id>","category":"high_voltage","priority":200,"enabled":true}' \
  http://localhost:8080/api/v1/template-bindings

# 解析
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"entity_type":"purchase.order","entity_id":"PO-1","context":{"category":"high_voltage"}}' \
  http://localhost:8080/api/v1/template-bindings/resolve

# 预览
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"entity_type":"purchase.order","entity_id":"PO-1","context":{"category":"high_voltage"}}' \
  http://localhost:8080/api/v1/template-bindings/preview
```

## 2. JavaScript (fetch)

```ts
async function api(path: string, init: RequestInit = {}) {
  const token = localStorage.getItem('access_token')
  const r = await fetch(`/api/v1${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      Authorization: token ? `Bearer ${token}` : '',
      ...(init.headers ?? {}),
    },
  })
  if (!r.ok) throw await r.json()
  return r.json()
}

const r = await api('/template-bindings/resolve', {
  method: 'POST',
  body: JSON.stringify({
    entity_type: 'production.order',
    entity_id: 'PO-1',
    context: { category: 'high_voltage' },
  }),
})
```

## 3. Java (HttpClient)

```java
HttpClient client = HttpClient.newHttpClient();
HttpRequest req = HttpRequest.newBuilder()
    .uri(URI.create("http://localhost:8080/api/v1/template-bindings/resolve"))
    .header("Authorization", "Bearer " + token)
    .header("Content-Type", "application/json")
    .POST(HttpRequest.BodyPublishers.ofString("""
        {"entity_type":"production.order","entity_id":"PO-1","context":{"category":"high_voltage"}}
        """))
    .build();
HttpResponse<String> resp = client.send(req, HttpResponse.BodyHandlers.ofString());
```

## 4. Python (requests)

```python
import requests
r = requests.post(
    'http://localhost:8080/api/v1/template-bindings/resolve',
    headers={'Authorization': f'Bearer {token}'},
    json={
        'entity_type': 'production.order',
        'entity_id': 'PO-1',
        'context': {'category': 'high_voltage'},
    },
)
r.raise_for_status()
data = r.json()['data']
print(data['match_source'], data['template_name'])
```

## 5. Webhook (Go 服务推送)

```
[Go] 业务状态变更
  ↓
POST <webhook_url>
Headers:
  X-Mfg-Event: production.order.state.changed
  X-Mfg-Trace-Id: <uuid>
  X-Signature: hmac-sha256(<body>, <secret>)
Body:
  { entity_type, entity_id, from_state, to_state, payload, occurred_at }
```

订阅方在 5s 内返回 2xx,否则重试 (1s, 5s, 30s)。
