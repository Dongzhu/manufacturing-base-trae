# BOM Guard API 文档

> 文档版本: v1.0
> 编写日期: 2026-07-10
> 适用版本: 制造基础平台 v3.2 / Sprint 7
> 配套文档:
> - [架构文档](../01-architecture/07-bom-data-safety-architecture.md)
> - [实施计划 v5](../../.trae/documents/bom-data-safety-impl-v5.md)

---

## 0. 总览

BOM Guard 提供 **17 业务端点 + 2 admin 端点 = 19 端点**,全部位于 `/api/v1/bom-guard/*` 之下。

所有端点需 `production` 模块权限(JWT 认证)。Admin 端点额外需 `system:admin` 权限。

### 0.1 端点总表

| 类别 | 数量 | 端点 |
|------|------|------|
| 风险规则 | 1 | GET `/risk-rules` |
| 会话生命周期 | 6 | POST/GET `/operations/session/*` |
| 多级审批 | 5 | POST/GET `/operations/approval/*` |
| 测试库 + 提交 | 3 | POST/GET `/operations/session/*/staging*` |
| 回滚 | 2 | POST `/operations/rollback*` |
| 快照 / 日志 | 2 | GET `/operations/snapshots`, `/operations/logs` |
| Admin | 2 | GET/POST `/admin/*` |

### 0.2 通用响应格式

```json
{
  "code": 0,
  "message": "ok",
  "data": { ... }
}
```

错误响应:
```json
{
  "code": 400,
  "message": "请求参数无效",
  "data": null
}
```

### 0.3 错误码

| code | 含义 | HTTP |
|------|------|------|
| 0 | 成功 | 200 |
| 400 | 请求参数错误 | 400 |
| 401 | 未认证 | 401 |
| 403 | 权限不足 / 密码锁定 | 403 |
| 404 | session/request/snapshot 不存在 | 404 |
| 500 | 内部错误 | 500 |
| 503 | 沙箱未初始化 | 503 |

---

## 1. 风险规则

### 1.1 GET /api/v1/bom-guard/risk-rules

列出所有风险规则。

**请求:** 无参数

**响应:**
```json
{
  "code": 0,
  "data": {
    "items": [
      { "action": "create", "scope": "project", "risk_level": "mid",  "required_levels": 2 },
      { "action": "update", "scope": "project", "risk_level": "high", "required_levels": 3 },
      { "action": "delete", "scope": "project", "risk_level": "high", "required_levels": 3 }
    ],
    "count": 9
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:15055/api/v1/bom-guard/risk-rules
```

---

## 2. 会话生命周期

### 2.1 POST /api/v1/bom-guard/operations/session/open

打开沙箱会话。

**请求体:**
```json
{
  "bom_id": "uuid-xxx",
  "bom_scope": "project"
}
```

**字段:**
- `bom_id` (string, required):BOM ID(36 字符 UUID)
- `bom_scope` (string, required):`project` | `batch` | `product`

**响应:**
```json
{
  "code": 0,
  "data": {
    "id": "sess-uuid-1",
    "user_id": "user-uuid-1",
    "bom_id": "uuid-xxx",
    "bom_scope": "project",
    "status": "editing",
    "created_at": "2026-07-10T10:00:00Z",
    "expire_at": "2026-07-11T10:00:00Z"
  }
}
```

**错误:**
- 400: `bom_id 必填` / `bom_scope 必填`
- 400: BOM 不存在
- 401: 未认证

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"bom_id":"proj-001","bom_scope":"project"}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/open
```

### 2.2 GET /api/v1/bom-guard/operations/session/:id

获取会话信息。

**路径参数:** `id` - session ID

**响应:**
```json
{
  "code": 0,
  "data": {
    "session": { ... 完整 session 对象 },
    "edit_count": 3
  }
}
```

**错误:**
- 404: session 不存在

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-uuid-1
```

### 2.3 POST /api/v1/bom-guard/operations/session/:id/edit

应用编辑(可多次调用)。

**请求体:**
```json
{
  "op": "update",
  "entity_type": "bom",
  "target_id": "bom-uuid-1",
  "old_value": { "name": "OldName" },
  "new_value": { "name": "NewName" }
}
```

**字段:**
- `op` (string, required):`create` | `update` | `delete`
- `entity_type` (string, required):`bom` | `bom_item` | `bom_subsystem` | `bom_substitute` | ...
- `target_id` (string, required):目标实体 ID
- `old_value` (object, optional):旧值
- `new_value` (object, optional):新值

**响应:**
```json
{
  "code": 0,
  "data": {
    "applied": true,
    "edit": { ... }
  }
}
```

**错误:**
- 400: 字段缺失 / session 状态不允许编辑
- 404: session 不存在

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"op":"update","entity_type":"bom","target_id":"bom-1","new_value":{"name":"NewName"}}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/edit
```

### 2.4 POST /api/v1/bom-guard/operations/session/:id/validate

校验编辑操作。

**请求体:** `{}`

**响应:**
```json
{
  "code": 0,
  "data": {
    "checks": [
      { "op": "update", "entity_type": "bom", "passed": true }
    ],
    "session_id": "sess-1"
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/validate
```

### 2.5 POST /api/v1/bom-guard/operations/session/:id/backup

创建操作前快照。

**请求体:** `{}`

**响应:**
```json
{
  "code": 0,
  "data": {
    "snapshot_ids": {
      "boms": "snap-uuid-1",
      "bom_items": "snap-uuid-2",
      "bom_subsystems": "snap-uuid-3"
    },
    "created_at": "2026-07-10T10:05:00Z"
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/backup
```

### 2.6 POST /api/v1/bom-guard/operations/session/:id/permission-check

权限检查(确定风险等级和审批级数)。

**请求体:**
```json
{
  "action": "update"
}
```

**响应:**
```json
{
  "code": 0,
  "data": {
    "risk_level": "high",
    "required_levels": 3
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"action":"update"}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/permission-check
```

---

## 3. 多级审批

### 3.1 POST /api/v1/bom-guard/operations/session/:id/approval-request

提交审批请求。

**请求体:**
```json
{
  "action": "update",
  "request_reason": "需要修改项目BOM的xxx字段",
  "level_passwords": ["password-l1", "password-l2", "password-l3"]
}
```

**字段:**
- `action` (string, required):`create` | `update` | `delete`
- `request_reason` (string, required):申请原因
- `level_passwords` (array, required):三级密码(1/2/3 级)

**响应:**
```json
{
  "code": 0,
  "data": {
    "id": "req-uuid-1",
    "session_id": "sess-1",
    "action": "update",
    "risk_level": "high",
    "required_levels": 3,
    "status": "pending",
    "created_at": "2026-07-10T10:10:00Z"
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"action":"update","request_reason":"xxx","level_passwords":["a","b","c"]}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/approval-request
```

### 3.2 POST /api/v1/bom-guard/operations/approval/:reqId/step

提交审批步骤(可多次)。

**请求体:**
```json
{
  "level": 1,
  "password": "password-l1",
  "comment": "通过",
  "approve": true
}
```

**字段:**
- `level` (int, required):`1` | `2` | `3`
- `password` (string, required):对应级别密码
- `comment` (string, optional):审批意见
- `approve` (bool, required):true=通过 / false=拒绝

**响应:**
```json
{
  "code": 0,
  "data": {
    "step_status": "approved",
    "current_level": 2,
    "all_approved": false
  }
}
```

**错误:**
- 400: level 错误 / 密码错误
- 401: 密码错误
- 403: request 已锁定(3 次错误)

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"level":1,"password":"a","comment":"approve","approve":true}' \
  http://localhost:15055/api/v1/bom-guard/operations/approval/req-1/step
```

### 3.3 GET /api/v1/bom-guard/operations/approval/:reqId

获取审批请求详情。

**响应:**
```json
{
  "code": 0,
  "data": {
    "request": { "id": "req-1", "status": "approved", ... },
    "steps": [
      { "level": 1, "status": "approved", "reviewer_id": "user-2", "comment": "ok" },
      { "level": 2, "status": "approved", "reviewer_id": "user-3", "comment": "ok" },
      { "level": 3, "status": "approved", "reviewer_id": "user-4", "comment": "ok" }
    ]
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:15055/api/v1/bom-guard/operations/approval/req-1
```

### 3.4 GET /api/v1/bom-guard/operations/approval/pending?level=1

列出待我审批的请求。

**查询参数:**
- `level` (int, optional):`1` | `2` | `3`
- `page` (int, optional, default=1)
- `size` (int, optional, default=20)

**响应:**
```json
{
  "code": 0,
  "data": {
    "items": [
      { "id": "req-1", "action": "delete", "risk_level": "high", "required_levels": 3, "status": "pending" }
    ],
    "total": 5
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:15055/api/v1/bom-guard/operations/approval/pending?level=2&page=1&size=10"
```

### 3.5 GET /api/v1/bom-guard/operations/approval/mine

列出我提交的审批。

**查询参数:** `page`, `size`

**响应:** 同 3.4 但只包含 requester_id = 当前用户

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:15055/api/v1/bom-guard/operations/approval/mine"
```

---

## 4. 测试库验证 + 持久化

### 4.1 POST /api/v1/bom-guard/operations/session/:id/staging

推送到沙箱库验证。

**请求体:** `{}`

**响应:**
```json
{
  "code": 0,
  "data": {
    "passed": true,
    "checks": [
      { "name": "FK check", "passed": true },
      { "name": "quantity non-negative", "passed": true },
      { "name": "no self-reference", "passed": true }
    ],
    "violations": [],
    "duration_ms": 125
  }
}
```

**错误情况响应示例:**
```json
{
  "code": 0,
  "data": {
    "passed": false,
    "checks": [{ "name": "FK check", "passed": false, "detail": "material_id=invalid-mat-999999 不存在" }],
    "violations": [
      { "type": "fk", "entity": "bom_item", "field": "material_id", "value": "invalid-mat-999999" }
    ]
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/staging
```

### 4.2 GET /api/v1/bom-guard/operations/session/:id/staging-report

获取 staging 报告(幂等,可重复调用)。

**响应:** 同 4.1

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/staging-report
```

### 4.3 POST /api/v1/bom-guard/operations/session/:id/commit

提交主库(单事务)。

**请求体:**
```json
{
  "request_id": "req-uuid-1"
}
```

**响应:**
```json
{
  "code": 0,
  "data": {
    "committed": true,
    "committed_at": "2026-07-10T10:30:00Z",
    "rows_affected": {
      "boms": 1,
      "bom_items": 3
    }
  }
}
```

**错误:**
- 400: 审批未通过 / session 状态不对
- 500: 主库写入失败(整体回滚)

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"request_id":"req-1"}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/commit
```

---

## 5. 回滚

### 5.1 POST /api/v1/bom-guard/operations/session/:id/rollback

按 session 回滚(恢复该 session 的所有 snapshot)。

**请求体:**
```json
{
  "reason": "用户主动取消"
}
```

**响应:**
```json
{
  "code": 0,
  "data": {
    "rolled_back": true,
    "restored_tables": ["boms", "bom_items", "bom_subsystems"],
    "restored_rows": 15
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"reason":"cancel"}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/sess-1/rollback
```

### 5.2 POST /api/v1/bom-guard/operations/rollback/snapshot/:id

按 snapshot 回滚(恢复单个 snapshot)。

**请求体:**
```json
{
  "reason": "数据回退"
}
```

**响应:**
```json
{
  "code": 0,
  "data": {
    "rolled_back": true,
    "snapshot_id": "snap-uuid-1",
    "table": "boms",
    "restored_rows": 1
  }
}
```

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"reason":"revert"}' \
  http://localhost:15055/api/v1/bom-guard/operations/rollback/snapshot/snap-1
```

---

## 6. 快照 / 日志查询

### 6.1 GET /api/v1/bom-guard/operations/snapshots?bom_id=xxx

列出某 BOM 的快照。

**查询参数:**
- `bom_id` (string, required)
- `limit` (int, optional, default=20)

**响应:**
```json
{
  "code": 0,
  "data": {
    "items": [
      {
        "id": "snap-1",
        "session_id": "sess-1",
        "table_name": "boms",
        "bom_id": "bom-1",
        "bom_scope": "project",
        "rows_count": 1,
        "hash": "sha256-...",
        "consumed_at": null,
        "created_at": "2026-07-10T10:05:00Z"
      }
    ],
    "count": 3
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:15055/api/v1/bom-guard/operations/snapshots?bom_id=bom-1&limit=5"
```

### 6.2 GET /api/v1/bom-guard/operations/logs

查询操作日志。

**查询参数:**
- `actor_id` (string, optional)
- `bom_id` (string, optional)
- `action` (string, optional)
- `page` (int, optional, default=1)
- `size` (int, optional, default=20)

**响应:**
```json
{
  "code": 0,
  "data": {
    "items": [
      {
        "id": "log-1",
        "session_id": "sess-1",
        "actor_id": "user-1",
        "action": "commit",
        "entity_type": "session",
        "bom_id": "bom-1",
        "bom_scope": "project",
        "result": "success",
        "ip": "192.168.1.100",
        "payload": { ... },
        "created_at": "2026-07-10T10:30:00Z"
      }
    ],
    "total": 150
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:15055/api/v1/bom-guard/operations/logs?bom_id=bom-1&page=1&size=10"
```

---

## 7. Admin 端点

> 需要 `system:admin` 权限

### 7.1 GET /api/v1/bom-guard/admin/sandbox-stats

获取沙箱库统计信息。

**响应:**
```json
{
  "code": 0,
  "data": {
    "tables": [
      { "name": "boms", "row_count": 5 },
      { "name": "bom_items", "row_count": 23 }
    ],
    "healthy": true,
    "dsn_masked": "root:****@tcp(localhost:3306)/manufacturing_sandbox",
    "sandbox_set": true
  }
}
```

**curl:**
```bash
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  http://localhost:15055/api/v1/bom-guard/admin/sandbox-stats
```

### 7.2 POST /api/v1/bom-guard/admin/sandbox-rebuild

重建沙箱库(DROP + CREATE + 重新应用 migrations)。

**请求体:** `{}`

**响应:**
```json
{
  "code": 0,
  "data": {
    "rebuilt_at": "2026-07-10T11:00:00Z"
  }
}
```

**注意:**
- 重建会清空沙箱库所有数据
- 重建会断开所有 staging 中的 session
- 操作记录到 audit log

**curl:**
```bash
curl -X POST -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  http://localhost:15055/api/v1/bom-guard/admin/sandbox-rebuild
```

---

## 8. 完整调用链示例(场景 1:正常链路)

```bash
# 1. 登录
TOKEN=$(curl -X POST -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' \
  http://localhost:15055/api/v1/auth/login | jq -r .data.token)

# 2. 打开沙箱
SESS=$(curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"bom_id":"proj-001","bom_scope":"project"}' \
  http://localhost:15055/api/v1/bom-guard/operations/session/open | jq -r .data.id)

# 3. 应用编辑 × 3
for i in 1 2 3; do
  curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"op\":\"update\",\"entity_type\":\"bom\",\"target_id\":\"proj-001\",\"new_value\":{\"name\":\"Name-$i\"}}" \
    "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/edit"
done

# 4. 校验
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/validate"

# 5. 备份
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/backup"

# 6. 权限检查
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"action":"update"}' \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/permission-check"

# 7. 提交审批
REQ=$(curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"action":"update","request_reason":"e2e test","level_passwords":["pw1","pw2","pw3"]}' \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/approval-request" | jq -r .data.id)

# 8. 三级审批(每个审批人需不同 token)
for LEVEL in 1 2 3; do
  REVIEWER_TOKEN=$(get_reviewer_token $LEVEL)
  curl -X POST -H "Authorization: Bearer $REVIEWER_TOKEN" -H "Content-Type: application/json" \
    -d "{\"level\":$LEVEL,\"password\":\"pw$LEVEL\",\"approve\":true}" \
    "http://localhost:15055/api/v1/bom-guard/operations/approval/$REQ/step"
done

# 9. 推 staging
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{}' \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/staging"

# 10. 提交主库
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d "{\"request_id\":\"$REQ\"}" \
  "http://localhost:15055/api/v1/bom-guard/operations/session/$SESS/commit"

# 11. 查看日志
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:15055/api/v1/bom-guard/operations/logs?bom_id=proj-001"
```

---

## 9. 字段长度限制

| 字段 | 长度限制 | 说明 |
|------|----------|------|
| session_id | 36 (UUID) | 服务端生成 |
| request_id | 36 (UUID) | 服务端生成 |
| snapshot_id | 36 (UUID) | 服务端生成 |
| bom_id | 36 (UUID) | 业务 ID |
| bom_scope | enum | project/batch/product |
| action | enum | create/update/delete/rollback/... |
| level | 1-3 | 审批级别 |
| risk_level | enum | low/mid/high |
| edits | N/A | JSON object 数组 |
| password | 8-64 | 审批密码 |
| comment | <500 | 审批意见 |
| ip | <64 | 客户端 IP |
| payload | <10KB | 操作详情 |

---

## 10. 错误处理最佳实践

### 10.1 客户端重试

- 5xx 错误:重试 1-2 次(指数退避)
- 4xx 错误:不重试,展示错误信息

### 10.2 常见错误

| 错误 | 原因 | 处理 |
|------|------|------|
| 400 `bom_id 必填` | 缺字段 | 补充必填字段 |
| 401 Unauthorized | token 缺失/过期 | 重新登录 |
| 403 `request locked` | 3 次密码错误 | 联系 admin 解锁 |
| 404 `session 不存在` | session 已过期或被删 | 重新打开 session |
| 500 `主库写入失败` | DB 故障 | 触发自动回滚,联系 admin |

---

## 11. SDK 示例

### 11.1 TypeScript

```typescript
import axios from 'axios'

const api = axios.create({
  baseURL: 'http://localhost:15055/api/v1',
  headers: { Authorization: `Bearer ${token}` },
})

// 打开沙箱
const { data: sess } = await api.post('/bom-guard/operations/session/open', {
  bom_id: 'proj-001',
  bom_scope: 'project',
})

// 应用编辑
await api.post(`/bom-guard/operations/session/${sess.data.id}/edit`, {
  op: 'update',
  entity_type: 'bom',
  target_id: 'proj-001',
  new_value: { name: 'NewName' },
})

// 备份
await api.post(`/bom-guard/operations/session/${sess.data.id}/backup`, {})

// 提交审批
const { data: req } = await api.post(
  `/bom-guard/operations/session/${sess.data.id}/approval-request`,
  { action: 'update', request_reason: 'change', level_passwords: ['a', 'b', 'c'] }
)
```

### 11.2 Go

```go
client := &http.Client{Timeout: 30 * time.Second}

req, _ := http.NewRequest("POST", "http://localhost:15055/api/v1/bom-guard/operations/session/open", strings.NewReader(`{"bom_id":"proj-1","bom_scope":"project"}`))
req.Header.Set("Authorization", "Bearer "+token)
req.Header.Set("Content-Type", "application/json")
resp, _ := client.Do(req)
defer resp.Body.Close()
```

---

**文档结束** — 如有疑问请参考 [架构文档](../01-architecture/07-bom-data-safety-architecture.md) 或联系 BOM 安全机制 Owner。
