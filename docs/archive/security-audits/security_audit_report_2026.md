# 安全审计报告 - Manufacturing Base TRAE

**审计日期**: 2026-06-26  
**审计范围**: 全代码库（前端 + 后端 Go + 配置文件）  
**审计目标**: 识别中等严重度及以上的已确认漏洞，具备可论证的端到端利用路径

---

## 执行摘要

本次审计发现了 **3个严重漏洞** 和 **1个中等漏洞**，均已确认存在完整的攻击利用路径。主要问题集中在：

1. **调试端点未授权访问** - 可导致密码泄露和账户接管
2. **JWT密钥使用弱默认值** - 可导致令牌伪造
3. **敏感凭证硬编码** - 泄露数据库/存储/JWT密钥

建议立即修复这些问题，特别是生产环境部署前必须移除调试端点并配置强密钥。

---

## 已确认漏洞详情

### 🔴 严重 #1：调试端点未授权访问 - 密码泄露与账户接管

**严重度**: **严重 (Critical)**  
**CVSS评分**: 9.8 (AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H)

#### 漏洞位置

- 路由注册: [backend-go/internal/api/router/router.go#L172-L178](d:\dev\manufacturing-base-trae\backend-go\internal\api\router\router.go#L172-L178)
- 处理器实现: [backend-go/internal/api/handler/debug.go](d:\dev\manufacturing-base-trae\backend-go\internal\api\handler\debug.go)

```go
// router.go:172-178
if os.Getenv("ENABLE_DEBUG_ROUTES") == "1" {
    dbg := handler.NewDebugHandler(deps.DB)
    v1.GET("/debug/user", dbg.CheckUser)      // 泄露密码哈希
    v1.POST("/debug/login", dbg.TestLogin)    // 泄露输入密码
    v1.POST("/debug/password", dbg.TestPassword)
    v1.POST("/debug/set-password", dbg.SetPassword)  // 修改任意密码
}
```

```go
// debug.go:31-37 - CheckUser 泄露密码哈希
c.JSON(http.StatusOK, gin.H{
    "username":      user.Username,
    "password_hash": user.PasswordHash,  // 🔴 泄露 bcrypt 哈希
    "hash_length":   len(user.PasswordHash),
})

// debug.go:127-145 - SetPassword 无认证修改密码
result := h.db.Model(&model.User{}).Where("username = ?", req.Username).Update("password_hash", string(hash))
```

#### 攻击者画像

**外部未认证攻击者**（假设 `ENABLE_DEBUG_ROUTES=1` 已在生产环境设置）

#### 攻击者可控输入

- HTTP请求到 `/api/v1/debug/*` 端点（无认证要求）
- 用户名参数（直接传入数据库查询）
- 密码参数（直接设置为新密码）

#### 完整攻击路径

```
1. 攻击者探测: GET /api/v1/debug/user
   → 返回 admin 用户密码哈希
   
2. 离线破解: 使用 bcrypt 哈希尝试破解（若密码弱）
   或直接利用下一步
   
3. 账户接管: POST /api/v1/debug/set-password
   Body: {"username": "admin", "password": "attacker123"}
   → admin 密码被修改
   
4. 登录系统: POST /api/v1/auth/login
   Body: {"username": "admin", "password": "attacker123"}
   → 获取有效 JWT 令牌
   
5. 完全控制: 使用伪造的 admin 令牌访问所有业务数据
```

#### 造成的影响

- **数据泄露**: 所有业务数据（合同、财务、生产、质量记录）
- **权限提升**: 被接管账户为管理员，拥有 `system:admin` 权限
- **数据篡改**: 可修改/删除任何业务记录
- **拒绝服务**: 可禁用其他用户账户

#### 修复建议

**立即措施**:

1. **生产环境禁止启用调试路由**：确保 `ENABLE_DEBUG_ROUTES` 未设置或设为 `0`
2. **删除调试处理器代码**：在生产构建中完全移除 `debug.go`

**长期修复**:

```go
// 修复方案 1: 添加认证和权限检查
if os.Getenv("ENABLE_DEBUG_ROUTES") == "1" {
    dbg := handler.NewDebugHandler(deps.DB)
    debugGroup := v1.Group("/debug")
    debugGroup.Use(middleware.Auth(jwt))  // 🔒 添加认证
    debugGroup.Use(middleware.RequirePermission(authSvc, "system:admin"))  // 🔒 仅管理员
    {
        debugGroup.GET("/user", dbg.CheckUser)
        // ... 其他端点
    }
}

// 修复方案 2: 移除敏感信息返回
c.JSON(http.StatusOK, gin.H{
    "username":     user.Username,
    "is_active":    user.IsActive,
    // 🔒 移除 password_hash 返回
})
```

---

### 🔴 严重 #2：JWT密钥使用弱默认值 - 令牌伪造

**严重度**: **严重 (Critical)**  
**CVSS评分**: 9.1 (AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:L)

#### 漏洞位置

- 配置加载: [backend-go/internal/config/config.go#L40-L43](d:\dev\manufacturing-base-trae\backend-go\internal\config\config.go#L40-L43)
- 环境变量文件: [.env#L23](d:\dev\manufacturing-base-trae\.env#L23) 和 [.env.example#L30](d:\dev\manufacturing-base-trae\.env.example#L30)

```go
// config.go:40-43
secret := os.Getenv("JWT_SECRET")
if secret == "" {
    secret = "dev-secret-change-in-production"  // 🔴 弱默认密钥
}
```

```env
# .env:23 和 .env.example:30
JWT_SECRET=change-me-in-production-use-long-random-string
```

#### 攻击者画像

**外部未认证攻击者**（当生产环境未配置 JWT_SECRET）

#### 攻击者可控输入

- 无需输入，利用已知的默认密钥

#### 完整攻击路径

```
1. 攻击者获取默认密钥（公开存在于 .env.example）

2. 构造伪造令牌:
   Claims: {
       "user_id": "任意UUID",
       "username": "admin",
       "roles": ["admin"],
       "exp": 未来时间
   }
   使用默认密钥签名
   
3. 发送请求: GET /api/v1/auth/me
   Headers: { Authorization: "Bearer <伪造令牌>" }
   → 通过认证
   
4. 访问所有API端点，拥有admin权限
```

#### 造成的影响

- **认证绕过**: 完全绕过认证机制
- **权限提升**: 可伪造任意角色（admin、财务、质量等）
- **数据泄露**: 所有受保护的业务数据

#### 修复建议

```go
// 修复方案: 强制要求配置密钥
secret := os.Getenv("JWT_SECRET")
if secret == "" || secret == "dev-secret-change-in-production" || secret == "change-me-in-production-use-long-random-string" {
    panic("JWT_SECRET must be set to a strong random string in production")
}
if len(secret) < 32 {
    panic("JWT_SECRET must be at least 32 characters")
}
```

**部署要求**:
- 生产环境必须设置至少32字符的强随机密钥
- 使用 `openssl rand -base64 32` 生成
- 禁止将 `.env` 文件提交到版本控制

---

### 🔴 严重 #3：敏感凭证硬编码在配置文件

**严重度**: **严重 (Critical)**  
**CVSS评分**: 9.1 (AV:L/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H)

#### 漏洞位置

- [.env](d:\dev\manufacturing-base-trae\.env) 和 [.env.example](d:\dev\manufacturing-base-trae\.env.example)

```env
# 数据库凭证（弱密码）
DB_PASSWORD=123456

# MinIO 存储凭证
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin

# JWT密钥（弱值）
JWT_SECRET=change-me-in-production-use-long-random-string
```

#### 攻击者画像

**内部攻击者 / 外部攻击者（获取源码访问）**

#### 攻击者可控输入

- 从版本控制或配置文件中读取凭证

#### 完整攻击路径

```
1. 攻击者获取源码访问（克隆仓库、查看公开仓库）

2. 读取 .env 或 .env.example:
   → 获取 DB_PASSWORD=123456
   → 获取 MINIO_ACCESS_KEY/SECRET_KEY=minioadmin
   
3. 数据库访问:
   mysql -u root -p123456 manufacturing
   → 读取所有用户密码哈希、业务数据
   
4. 存储访问:
   使用 MinIO 凭证访问文件存储
   → 下载合同附件、财务发票等敏感文件
   
5. JWT令牌伪造:
   使用硬编码密钥伪造令牌
```

#### 造成的影响

- **数据库全面泄露**: 用户账户、业务数据
- **存储文件泄露**: 合同扫描件、发票、财务凭证
- **令牌伪造**: 可伪造任意用户身份

#### 修复建议

1. **立即从版本控制移除**:
   ```bash
   git rm --cached .env
   git commit -m "Remove sensitive credentials from repository"
   ```

2. **使用安全的密钥管理**:
   - 环境变量（通过部署平台注入）
   - 密钥管理系统（Vault、AWS Secrets Manager）
   - 加密的配置文件

3. **配置模板不应包含真实凭证**:
   ```env
   # .env.example（安全模板）
   DB_PASSWORD=<SET_STRONG_PASSWORD>
   JWT_SECRET=<GENERATE_WITH_openssl_rand_base64_32>
   MINIO_SECRET_KEY=<SET_MINIO_SECRET>
   ```

---

### 🟡 中等 #4：Refresh Token 未独立生成

**严重度**: **中等 (Medium)**  
**CVSS评分**: 5.3 (AV:N/AC:L/PR:L/UI:N/S:U/C:H/I:N/A:N)

#### 漏洞位置

[backend-go/internal/service/auth/service.go#L79-L80](d:\dev\manufacturing-base-trae\backend-go\internal\service\auth\service.go#L79-L80)

```go
// auth/service.go:79-80
AccessToken:  token,
RefreshToken: token,  // 🟡 与 AccessToken 相同
```

#### 问题说明

Refresh Token 应独立生成且有效期更长，用于刷新 Access Token。当前实现中两者相同，违反 OAuth 2.0 最佳实践。

#### 攻击路径

```
1. 攻击者窃取 Access Token（通过 XSS、日志泄露等）

2. 被窃取的 Token 既是 Access Token 也是 Refresh Token

3. 攻击者可持续刷新令牌，长期维持访问
```

#### 造成的影响

- **延长攻击窗口**: Token 泄露后无法通过刷新机制恢复
- **无法安全吊销**: 吊销 Access Token 也影响 Refresh Token

#### 修复建议

```go
// 修复方案: 独立生成 Refresh Token
func (s *Service) Login(ctx context.Context, username, password string) (*LoginResult, error) {
    // ...验证逻辑
    
    accessToken, err := s.jwt.Sign(user.ID.String(), user.Username, roles, s.accessExpire)
    refreshToken, err := s.jwt.Sign(user.ID.String(), user.Username, roles, s.refreshExpire)
    
    return &LoginResult{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,  // 🔒 独立令牌
        ExpiresIn:    s.jwt.ExpireSeconds(),
        ...
    }
}
```

---

## 未确认的潜在风险（需进一步验证）

### ⚠️ SQL构造使用字符串拼接（低风险）

**位置**: [backend-go/internal/pkg/docno/migrate.go#L217](d:\dev\manufacturing-base-trae\backend-go\internal\pkg\docno\migrate.go#L217)

```go
query := fmt.Sprintf("SELECT id, %s AS doc_no, %s AS sort_at%s FROM %s ORDER BY sort_at ASC, id ASC", noCol, timeCol, extraCols, table)
```

**分析**: `table`、`noCol`、`timeCol` 来自内部代码硬编码映射，非用户输入。此代码用于数据库迁移工具而非运行时 API。风险极低，仅建议重构为更安全的模式。

---

## 安全加固建议汇总

### 立即修复（Critical）

1. **移除调试端点或添加认证**
   - 禁止在生产环境启用 `ENABLE_DEBUG_ROUTES`
   - 或添加认证 + 管理员权限检查

2. **强制配置 JWT 密钥**
   - 生产环境必须设置强随机密钥（≥32字符）
   - 启动时验证密钥强度

3. **移除硬编码凭证**
   - 从版本控制删除 `.env`
   - 使用环境变量或密钥管理系统

### 中期修复（Medium）

4. **独立生成 Refresh Token**
   - 实现刷新令牌机制
   - 不同有效期和吊销策略

### 长期改进

5. **实施安全最佳实践**
   - 依赖最小权限原则配置数据库账户
   - 实施审计日志记录敏感操作
   - 定期密钥轮换机制
   - 入侵检测和异常访问监控

---

## 附录：审计方法论

本次审计按以下攻击面系统检查：

| 攻击面 | 检查项 | 状态 |
|--------|--------|------|
| 认证与访问控制 | 登录流程、JWT、权限校验 | ✅ 发现严重漏洞 |
| 注入向量 | SQL、命令、模板、路径 | ✅ 仅发现低风险 |
| 外部交互 | OCR代理、MinIO集成 | ✅ 未发现问题 |
| 敏感数据处理 | 凭证存储、密钥管理 | ✅ 发现严重漏洞 |

---

**审计完成时间**: 2026-06-26  
**报告生成工具**: TRAE 安全审计助手  
**下次审计建议**: 3个月后或在重大版本发布前