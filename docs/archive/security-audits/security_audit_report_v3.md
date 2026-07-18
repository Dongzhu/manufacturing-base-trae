# 安全审计报告 v3 - Manufacturing Base Trae

**审计日期**: 2026-06-27
**审计范围**: Go 后端、Python 后端、Vue 前端
**审计方法**: 基于安全最佳实践的系统代码路径追踪

---

## 执行摘要

本次审计识别出 **6 个已确认的安全漏洞**，其中：
- **严重（Critical）**: 2 个
- **高（High）**: 2 个  
- **中等（Medium）**: 2 个

所有漏洞均具备可论证的端到端利用路径，攻击者可从外部输入向量触发漏洞导致实际影响。

---

## 已确认漏洞详情

### CRITICAL-001: 生产环境配置文件包含硬编码凭证

**规则 ID**: GO-CONFIG-001, FASTAPI-SECRETS-001
**严重度**: **严重（Critical）**
**攻击者画像**: 代码仓库访问者（内部/外部）

**证据位置**:
- [backend-go/.env](file:///d:/dev/manufacturing-base-trae/backend-go/.env) (行 1-8, 14-18, 26-29)
- [.env](file:///d:/dev/manufacturing-base-trae/.env) (行 1-7, 17-19, 22-24)

**证据代码**:
```bash
# backend-go/.env
DB_PASSWORD=123456
MINIO_SECRET_KEY=minioadmin
JWT_SECRET=change-me-in-production-use-long-random-string

# .env
DB_PASSWORD=123456
MINIO_SECRET_KEY=minioadmin
JWT_SECRET=change-me-in-production-use-long-random-string
```

**攻击路径**:
1. 攻击者获取代码仓库访问权限（通过 GitHub 泄露、内部人员等）
2. 读取 `.env` 文件获取数据库密码、MinIO 密钥、JWT secret
3. 使用凭证直接访问数据库/存储系统，或伪造 JWT token

**影响**:
- 数据库完全访问（数据泄露、篡改、删除）
- MinIO 存储系统完全访问（文件泄露、篡改）
- JWT token 伪造（身份冒充、权限提升）

**修复建议**:
1. **立即**: 将 `.env` 文件添加到 `.gitignore`，从仓库中移除所有 `.env` 文件
2. **立即**: 生成强随机 JWT secret（至少 32 字节的随机字符串）
3. **长期**: 使用 Secret Manager（Vault、AWS Secrets Manager、K8s Secrets）
4. **长期**: 实施环境变量注入机制，不在代码仓库中存储任何凭证

---

### CRITICAL-002: JWT Secret 使用弱示例密钥

**规则 ID**: GO-AUTH-001, FASTAPI-AUTH-004
**严重度**: **严重（Critical）**
**攻击者画像**: 已认证用户或代码仓库访问者

**证据位置**:
- [backend-go/.env](file:///d:/dev/manufacturing-base-trae/backend-go/.env) (行 27)
- [.env](file:///d:/dev/manufacturing-base-trae/.env) (行 23)
- [backend-go/internal/pkg/jwt/jwt.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/pkg/jwt/jwt.go) (行 23-25)

**证据代码**:
```bash
# .env 文件
JWT_SECRET=change-me-in-production-use-long-random-string

# jwt.go - 使用该密钥签名 token
func NewManager(secret string, expire time.Duration) *Manager {
	return &Manager{secret: []byte(secret), expire: expire}
}
```

**攻击路径**:
1. 攻击者获取 JWT secret（通过代码仓库或配置文件泄露）
2. 使用该 secret 伪造任意用户的 JWT token
3. 通过伪造 token 访问需要认证的 API，冒充任意用户身份

**影响**:
- 完全绕过认证机制
- 权限提升（可冒充管理员）
- 敏感业务数据访问（订单、财务、合同等）

**修复建议**:
1. **立即**: 生成强随机 JWT secret（使用 `openssl rand -base64 32` 或类似工具）
2. **立即**: 更新所有现有 token（强制用户重新登录）
3. **长期**: 实施 JWT key rotation 机制
4. **长期**: 在 JWT claims 中添加 `iss` (issuer) 和 `aud` (audience) 校验

---

### HIGH-001: 前端敏感 Token 存储在 localStorage

**规则 ID**: VUE-AUTH-001, JS-STORAGE-001
**严重度**: **高（High）**
**攻击者画像**: 外部攻击者（通过 XSS）

**证据位置**:
- [frontend-vue/src/stores/auth.ts](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/stores/auth.ts) (行 6-8, 31-33)

**证据代码**:
```typescript
function loadToken(): string | null {
  const raw = localStorage.getItem('access_token')
  return raw
}

function persistSession(accessToken: string, userInfo: UserInfo | null) {
  localStorage.setItem('access_token', accessToken)
  localStorage.setItem('user', JSON.stringify(userInfo))
}
```

**攻击路径**:
1. 攻击者在应用中发现 XSS 漏洞（例如通过 ContractEditorView 的 v-html）
2. XSS payload 执行 `localStorage.getItem('access_token')`
3. Token 发送到攻击者服务器
4. 攻击者使用 token 访问受害者的账户

**影响**:
- 用户 session 被劫持
- 敏感业务数据泄露
- 用户身份冒充

**修复建议**:
1. **优先**: 切换到 HttpOnly Cookie 存储 session token（后端设置）
2. **优先**: 在前端仅存储短期 token，使用内存存储
3. **防御**: 增强 XSS 防护（严格 CSP、禁用不必要的 v-html）
4. **防御**: 实施 token rotation（每次 API 调用后刷新 token）

---

### HIGH-002: 前端多处使用 v-html 渲染用户内容

**规则 ID**: VUE-XSS-001, JS-XSS-001
**严重度**: **高（High）**
**攻击者画像**: 已认证用户（可编辑合同/报告）

**证据位置**:
- [frontend-vue/src/views/contracts/ContractEditorView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/contracts/ContractEditorView.vue) (行 552)
- [frontend-vue/src/views/purchase/PurchaseOrderDetailView.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/views/purchase/PurchaseOrderDetailView.vue) (行 698, 707)
- [frontend-vue/src/components/LayoutDesigner.vue](file:///d:/dev/manufacturing-base-trae/frontend-vue/src/components/LayoutDesigner.vue) (行 1682)

**证据代码**:
```vue
<!-- ContractEditorView.vue - 直接渲染合同 HTML -->
<div v-if="contract.body_html" class="contract-body" v-html="contract.body_html"></div>

<!-- PurchaseOrderDetailView.vue - 渲染打印 HTML -->
<div v-html="printHtml" style="background: white; padding: 20px;"></div>
```

**攻击路径**:
1. 用户（或攻击者）在合同正文/PDF模板中注入恶意 HTML（如 `<script>alert(1)</script>`）
2. 后端存储该 HTML 内容
3. 其他用户查看合同/报告时，恶意脚本执行
4. 脚本窃取 localStorage 中的 token 或执行其他恶意操作

**影响**:
- XSS 攻击导致 token 窃取（结合 HIGH-001）
- 用户 session 劫持
- 敏感数据泄露
- 钓鱼/恶意操作

**修复建议**:
1. **优先**: 对所有 v-html 内容实施严格 HTML sanitization（使用 DOMPurify）
2. **优先**: 后端验证存储的 HTML 内容（禁止 script/iframe/事件处理器）
3. **防御**: 部署严格的 CSP（Content-Security-Policy），禁止 inline script
4. **防御**: 对高风险内容使用 sandboxed iframe 渲染

---

### MEDIUM-001: Python 后端以开发模式运行

**规则 ID**: FASTAPI-DEPLOY-001
**严重度**: **中等（Medium）**
**攻击者画像**: 外部攻击者（如果服务暴露）

**证据位置**:
- [backend-python/app/main.py](file:///d:/dev/manufacturing-base-trae/backend-python/app/main.py) (行 60-61)

**证据代码**:
```python
if __name__ == "__main__":
    import uvicorn
    uvicorn.run("app.main:app", host="0.0.0.0", port=15056, reload=True)
```

**攻击路径**:
1. Python 服务暴露在网络上（host="0.0.0.0"）
2. 启用了 reload=True（开发模式）
3. 如果在生产环境部署，可能暴露调试信息、不稳定运行

**影响**:
- 服务不稳定性
- 可能暴露敏感错误信息
- 开发调试功能在生产环境可用

**修复建议**:
1. **立即**: 移除 `reload=True`，使用生产级 ASGI 配置
2. **立即**: 在 Dockerfile/部署脚本中使用 `uvicorn app.main:app --host 0.0.0.0 --port 15056 --workers 4`（无 reload）
3. **长期**: 实施环境检测（仅在 dev 环境启用 reload）

---

### MEDIUM-002: HTTP 客户端未设置超时（部分）

**规则 ID**: GO-HTTPCLIENT-001, FASTAPI-SSRF-001
**严重度**: **中等（Medium）**
**攻击者画像**: 外部攻击者（通过恶意 URL）

**证据位置**:
- [backend-go/cmd/apidata/main.go](file:///d:/dev/manufacturing-base-trae/backend-go/cmd/apidata/main.go) (行 20, 56, 99)
- [backend-go/cmd/apitest/main.go](file:///d:/dev/manufacturing-base-trae/backend-go/cmd/apitest/main.go) (行 68-69)

**证据代码**:
```go
// apidata/main.go - 使用 http.Get 无超时
resp, err := http.Get(baseURL + "/api/v1/projects?page=1&page_size=50")

// apitest/main.go - 创建 client 无 Timeout
client := &http.Client{}
resp, err = client.Do(req)
```

**攻击路径**:
1. 这些是测试/工具脚本，但如果用于生产调用外部 URL
2. 恶意服务响应缓慢或永不响应
3. Go 服务资源耗尽（连接池耗尽、goroutine 泄漏）

**影响**:
- DoS（拒绝服务）
- 资源耗尽
- 服务延迟

**修复建议**:
1. **优先**: 所有 HTTP 客户端设置 Timeout（至少 30s）
2. **防御**: 使用共享的 configured client，避免 `http.Get`/`http.Post`
3. **防御**: 对测试脚本明确标记为非生产代码

---

## 防御态势评估

### ✅ 安全设计良好的部分

1. **认证机制**:
   - 使用 bcrypt 哈希密码（[backend-go/internal/service/auth/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/auth/service.go) 行 64-65）
   - JWT 签名验证算法正确（HMAC-SHA256，[jwt.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/pkg/jwt/jwt.go) 行 45-47）

2. **SQL 注入防护**:
   - 使用 GORM ORM，参数化查询（未发现 `fmt.Sprintf` 构建用户可控 SQL）

3. **命令注入防护**:
   - 仅在工具脚本中使用 `exec.Command`（[reloadpwr/main.go](file:///d:/dev/manufacturing-base-trae/backend-go/cmd/reloadpwr/main.go)），参数来自常量

4. **模板安全**:
   - 使用 `html/template` 并调用 `HTMLEscapeString`（[templates.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/report/templates.go) 行 27, 46）

### ⚠️ 需要加强的防御

1. **CSP**: 未发现 Content-Security-Policy 配置（需在 nginx/edge 设置）
2. **CSRF**: 未发现 CSRF token 机制（如果使用 cookie auth）
3. **Rate Limiting**: 未发现 API rate limiting 机制
4. **Security Headers**: 未发现 `X-Frame-Options`、`X-Content-Type-Options` 等设置

---

## 修复优先级建议

### P0 - 立即修复（24小时内）
1. 移除所有 `.env` 文件，生成强 JWT secret
2. 强制所有用户重新登录（更新 JWT secret 后）

### P1 - 高优先级（本周内）
1. 前端切换到 HttpOnly Cookie 存储 token
2. 对所有 v-html 内容实施 HTML sanitization
3. 部署 CSP header

### P2 - 中优先级（两周内）
1. Python 服务移除 reload=True
2. HTTP 客户端统一设置 Timeout
3. 添加 CSRF protection（如果使用 cookie）

### P3 - 长期改进（一个月内）
1. 实施 Secret Manager
2. 添加 API rate limiting
3. 完整 Security Headers 配置
4. 添加 JWT key rotation

---

## 附录：审计方法论

本次审计基于以下安全最佳实践：
- OWASP Top 10 2021
- OWASP API Security Top 10 2023
- Go Security Spec (golang-general-backend-security.md)
- FastAPI Security Spec (python-fastapi-web-server-security.md)
- Vue Security Spec (javascript-typescript-vue-web-frontend-security.md)

**审计限制**:
- 未覆盖运行时配置（nginx、CDN、K8s）
- 未执行动态应用测试（DAST）
- 未审计依赖库 CVE（需运行 `govulncheck`/`npm audit`）

---

**审计完成日期**: 2026-06-27
**审计工具**: Trae Security Audit Framework v3