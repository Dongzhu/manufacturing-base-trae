# 01 认证与用户 API

## 1. 认证

### POST /auth/login

请求:

```json
{ "username": "admin", "password": "admin123" }
```

响应:

```json
{
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "user": {
      "id": "u-1",
      "user_no": "U0001",
      "username": "admin",
      "display_name": "管理员",
      "roles": ["admin"]
    },
    "expires_in": 86400
  }
}
```

### POST /auth/refresh

请求:

```json
{ "refresh_token": "eyJhbGc..." }
```

响应同 login。

### POST /auth/logout

撤销当前 token, 200 OK。

## 2. 用户

| Method | Path | 说明 |
|--------|------|------|
| GET | `/users` | 列表, `?role=&scope=&search=` |
| GET | `/users/:id` | 详情 |
| POST | `/users` | 创建 |
| PUT | `/users/:id` | 更新 |
| DELETE | `/users/:id` | 删除 |
| POST | `/users/:id/reset-password` | 重置密码, body `{new_password}` |
| GET | `/users/me` | 当前用户信息 + 角色 + 工作范围 |
| PUT | `/users/me/profile` | 改自己的资料 |
| PUT | `/users/me/password` | 改自己的密码 |

## 3. 角色

| Method | Path | 说明 |
|--------|------|------|
| GET | `/roles` | 列表 |
| GET | `/roles/:id` | 详情 |
| POST | `/roles` | 创建 |
| PUT | `/roles/:id` | 更新 |
| DELETE | `/roles/:id` | 删除 |
| PUT | `/roles/:id/permissions` | 设置权限, body `{permission_ids: [...]}` |

## 4. 权限

| Method | Path |
|--------|------|
| GET | `/permissions` |
| GET | `/permissions/tree` |

## 5. 工作范围

| Method | Path |
|--------|------|
| GET | `/work-scopes` |
| GET | `/work-scopes/me` |
| PUT | `/work-scopes/me` |
