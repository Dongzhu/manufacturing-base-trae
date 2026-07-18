# 06 安全架构

## 1. 认证

- **JWT (HS256)**: 默认 24h 有效,刷新令牌 7d
- 头部: `Authorization: Bearer <token>`
- 刷新: `POST /api/v1/auth/refresh` 携带旧 access token
- 黑名单: Redis 维护已撤销 token (登出/改密后)

### 1.1 Claims

```json
{
  "sub": "<user_id>",
  "user_no": "U0001",
  "username": "zhangsan",
  "roles": ["admin", "quality_manager"],
  "scope": "project:P001,P002",
  "exp": 1719000000
}
```

## 2. 鉴权 (RBAC)

三层模型:

1. **角色 (role)**: 静态权限集 (admin / quality_manager / warehouse_keeper …)
2. **工作范围 (work_scope)**: 数据可见域 (全部/项目/批次/工序)
3. **资源 (resource)**: 接口级权限

中间件链:
```
JWTAuth → LoadContext → ScopeFilter → PermissionCheck
```

- `ScopeFilter`: 在 `WHERE` 中注入 `project_id IN (...)`
- `PermissionCheck`: 检查 `casbin` 策略 (`r.sub, r.obj, r.act`)

## 3. 限流

- **IP 级**: 1000 req/min (Nginx limit_req)
- **用户级**: 200 req/min (Redis 计数)
- **接口级**: 模板渲染 5 req/min, 报告生成 10 req/min

## 4. 审计

- 所有写操作落 `audit_logs` (用户, IP, 时间, 操作, payload diff)
- 保留期: 180 天
- 查询接口: `GET /api/v1/audit-logs` (仅 admin)

## 5. 数据加密

| 场景 | 方案 |
|------|------|
| 密码 | bcrypt (cost=12) |
| 敏感字段 (身份证/银行卡) | AES-256-GCM (字段级) |
| 传输 | TLS 1.2+ |
| 存储 | MySQL TDE (生产) |
| 备份 | 加密压缩 (GPG) |

## 6. 漏洞防护

- **SQL 注入**: GORM 参数化 + 严格输入校验
- **XSS**: 模板渲染输出 escape (html/template);前端 Vue v-html 受控
- **CSRF**: 双 Cookie 模式 (access token 仅 header, refresh cookie httpOnly)
- **SSRF**: 文件下载校验白名单
- **越权**: 所有详情接口经 ScopeFilter

## 7. 密钥管理

- **生产**: HashiCorp Vault (规划) 或 Kubernetes Secret + SealedSecrets
- **本地**: `.env` (不入库, 在 `.gitignore`)
- **轮换**: 季度轮换,紧急情况下立即轮换
