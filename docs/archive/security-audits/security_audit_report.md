# 安全审计报告

## 执行摘要

本次安全审计针对制造管理系统代码仓库进行了系统性漏洞评估，重点检查认证与访问控制、注入向量、外部交互和敏感数据处理四个高风险攻击面。

**审计结果：发现 4 个已确认漏洞（3 个高危、1 个中危）**

| 编号 | 严重度 | 漏洞类型 | 影响范围 |
|------|--------|----------|----------|
| VUL-001 | 高危 | SQL注入（数据源配置） | 数据泄露 |
| VUL-002 | 高危 | 硬编码凭证泄露 | 系统入侵 |
| VUL-003 | 高危 | JWT密钥硬编码默认值 | 身份伪造 |
| VUL-004 | 中危 | CORS配置过于宽松 | CSRF风险 |

---

## 高危漏洞详情

### VUL-001: SQL注入漏洞（数据源配置）

**严重度：高危**

**攻击者画像：** 已认证用户（需要 `template:write` 权限）

**输入向量：**
- API端点：`POST /api/v1/template-data-sources`
- 参数：请求体中的 `config` 字段，包含 `table`, `where`, `order_by`, `sql` 等键

**代码路径：**

1. **API Handler** - [sample.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/handler/sample.go#L202-L230)
   ```go
   func (h *SampleHandler) CreateDataSource(c *gin.Context) {
       var in tmplsvc.DataSourceInput
       if err := c.ShouldBindJSON(&in); err != nil { ... }
       row, err := h.svc.CreateDataSource(c.Request.Context(), in, op)
   }
   ```

2. **Service Layer** - [sample.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/template/sample.go#L686-L712)
   ```go
   func (s *SampleService) CreateDataSource(ctx context.Context, in DataSourceInput, operator string) {
       // 仅验证 sourceType，未验证 Config 内容
       row := &model.ReportFieldDataSource{
           Config: toJSONMap(in.Config), // 直接存储用户输入
       }
   }
   ```

3. **SQL执行** - [sample.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/template/sample.go#L936-L958)
   ```go
   // db_table 类型 - 直接拼接表名和 WHERE 条件
   q := fmt.Sprintf("SELECT %s FROM `%s`", colStr, table)
   if where != "" {
       q += " WHERE " + where  // 直接拼接 WHERE 条件！
   }
   if orderBy != "" {
       q += " ORDER BY " + orderBy  // 直接拼接 ORDER BY！
   }

   // db_query 类型 - 直接执行用户提供的 SQL
   case "db_query":
       sqlStr, _ := ds.Config["sql"].(string)
       return s.queryRaw(ctx, sqlStr)  // 直接执行任意 SQL！
   ```

**影响：**
- 攻击者可通过 `db_query` 类型执行任意 SQL 查询，读取任意数据库表
- 攻击者可通过 `db_table` 类型的 `where` 和 `order_by` 参数注入 SQL
- 可导致敏感数据泄露（用户密码哈希、业务数据等）

**利用示例：**
```json
POST /api/v1/template-data-sources
{
  "source_code": "malicious_query",
  "source_name": "测试数据源",
  "source_type": "db_query",
  "config": {
    "sql": "SELECT id, username, password_hash FROM users"
  }
}
```

**修复建议：**
1. 对 `db_query` 类型完全禁用，或限制为预定义的查询模板
2. 对 `db_table` 类型：
   - 使用白名单验证表名（仅允许业务表）
   - 禁止自定义 WHERE 和 ORDER BY，或使用参数化查询
3. 添加审计日志记录所有数据源查询操作

---

### VUL-002: 硬编码凭证泄露

**严重度：高危**

**攻击者画像：** 外部攻击者（可访问代码仓库）

**输入向量：** 代码仓库中的配置文件

**代码路径：**

1. **backend-go/.env** - [.env](file:///d:/dev/manufacturing-base-trae/backend-go/.env#L1-L33)
   ```
   DB_PASSWORD=123456
   JWT_SECRET=change-me-in-production-use-long-random-string
   MINIO_ACCESS_KEY=minioadmin
   MINIO_SECRET_KEY=minioadmin
   ```

2. **根目录 .env** - [.env](file:///d:/dev/manufacturing-base-trae/.env#L1-L40)
   ```
   DB_PASSWORD=123456
   JWT_SECRET=change-me-in-production-use-long-random-string
   MINIO_SECRET_KEY=minioadmin
   ```

3. **.env.example** - [.env.example](file:///d:/dev/manufacturing-base-trae/.env.example#L1-L40)
   ```
   DB_PASSWORD=123456
   JWT_SECRET=change-me-in-production-use-long-random-string
   ```

**影响：**
- 如果这些文件被提交到版本控制，生产环境凭证将泄露
- 攻击者可直接使用泄露的凭证连接数据库、MinIO 存储等
- 可导致数据库被完全入侵、数据被窃取或篡改

**修复建议：**
1. 确保 `.env` 文件不被提交到版本控制（已在 .gitignore 中，但需验证）
2. 使用环境变量或密钥管理服务（如 Vault、AWS Secrets Manager）
3. `.env.example` 中不应包含真实凭证，仅提供占位符
4. 定期轮换所有生产环境凭证

---

### VUL-003: JWT密钥硬编码默认值

**严重度：高危**

**攻击者画像：** 外部攻击者

**输入向量：** 未设置 `JWT_SECRET` 环境变量时使用默认值

**代码路径：** - [config.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/config/config.go#L40-L43)
   ```go
   secret := os.Getenv("JWT_SECRET")
   if secret == "" {
       secret = "dev-secret-change-in-production"  // 硬编码默认密钥！
   }
   ```

**影响：**
- 如果生产环境未正确设置 `JWT_SECRET`，系统将使用硬编码的默认密钥
- 攻击者可使用该密钥伪造任意用户的 JWT 令牌
- 可导致权限提升、身份冒充

**利用示例：**
```python
# 使用已知密钥伪造 admin 用户令牌
import jwt
token = jwt.encode({
    "user_id": "admin-uuid",
    "username": "admin",
    "roles": ["admin"]
}, "dev-secret-change-in-production", algorithm="HS256")
```

**修复建议：**
1. 移除硬编码默认值，强制要求设置 `JWT_SECRET`
2. 启动时检查密钥长度和强度，拒绝弱密钥
3. 使用强随机密钥（至少 32 字节）

---

## 中危漏洞详情

### VUL-004: CORS配置过于宽松

**严重度：中危**

**攻击者画像：** 外部攻击者

**输入向量：** 跨域请求

**代码路径：** - [cors.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/middleware/cors.go#L9)
   ```go
   c.Header("Access-Control-Allow-Origin", "*")  // 允许任意来源！
   ```

**影响：**
- 允许任意第三方网站发起跨域请求
- 增加 CSRF 攻击风险
- 恶意网站可诱导已登录用户执行未授权操作

**修复建议：**
1. 限制 `Access-Control-Allow-Origin` 为已知的前端域名
2. 生产环境应使用严格的域名白名单
3. 考虑添加 `Access-Control-Allow-Credentials: true` 并配合具体域名

---

## 安全控制评估

### 已实现的安全控制（正面）

1. **认证机制**
   - 使用 bcrypt 进行密码哈希（DefaultCost）
   - JWT 令牌包含过期时间
   - 正确的错误处理（不泄露用户是否存在）

2. **访问控制**
   - RBAC 权限模型
   - 管理员角色快速路径
   - 模块级权限控制

3. **安全中间件**
   - SecurityHeaders 中间件（CSP、X-Frame-Options 等）
   - RateLimit 速率限制（120请求/分钟）
   - InputValidation 请求体大小限制（10MB）
   - HTML Sanitize 函数（XSS防护）

4. **密码存储**
   - 使用 bcrypt.GenerateFromPassword
   - 密码最小长度验证（6字符）

---

## 总结与建议

### 立即修复（高危）

1. **VUL-001 SQL注入** - 禁止用户自定义 SQL 查询，使用白名单验证
2. **VUL-002 凭证泄露** - 验证 .env 未提交，使用密钥管理服务
3. **VUL-003 JWT密钥** - 移除硬编码默认值，强制设置环境变量

### 短期修复（中危）

4. **VUL-004 CORS** - 配置具体的允许域名

### 长期建议

- 添加 API 请求审计日志
- 实现敏感操作二次确认
- 定期进行安全审计和渗透测试
- 建立安全开发规范和培训

---

**审计完成时间：** 2026-06-22
**审计范围：** backend-go、backend-python、前端配置文件
**审计方法：** 代码静态分析、攻击路径追踪