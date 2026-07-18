# 安全审计报告 - 制造业基础平台

**审计日期**: 2026-06-26  
**审计范围**: 全代码仓库架构、认证机制、注入向量、外部交互、敏感数据处理  
**审计标准**: 中等严重度及以上已确认漏洞，具备端到端利用路径

---

## 执行摘要

本次审计对制造业基础平台进行了系统性的安全漏洞评估，重点检查认证与访问控制、注入向量、外部交互、敏感数据处理等高风险攻击面。

**审计结论**: 发现 **2个已确认漏洞** (1个高严重度、1个中等严重度)，均已验证完整利用路径。其他攻击面通过安全检查，无中等及以上严重度的已确认漏洞。

**关键发现**:
- `.env` 配置文件未正确排除于版本控制，暴露生产环境凭证 (HIGH)
- JWT密钥使用硬编码fallback值，生产环境可能使用弱密钥 (MEDIUM)

---

## 已确认漏洞详情

### 🔴 高严重度漏洞 (HIGH)

#### VULN-001: 生产环境凭证泄露于版本控制系统

**严重度**: HIGH  
**漏洞类型**: 敏感信息泄露  

**攻击者画像**: 
- 外部用户：获取代码仓库访问权限（通过GitHub/GitLab公开仓库、内部泄露、或恶意内部人员）

**可控输入向量**: 
- 无需用户输入，通过git历史记录直接访问敏感文件

**完整利用路径**:
```
1. 攻击者克隆/访问代码仓库
   → git clone <repository_url>

2. 查看根目录.env文件
   → cat backend-go/.env
   
3. 获取完整生产环境凭证:
   - 数据库密码: DB_PASSWORD=123456
   - MinIO密钥: MINIO_ACCESS_KEY=minioadmin, MINIO_SECRET_KEY=minioadmin
   - JWT密钥: JWT_SECRET=change-me-in-production-use-long-random-string
   - 数据库DSN连接串
   
4. 利用获取的凭证:
   → 直接连接生产数据库
   → 访问MinIO存储系统
   → 伪造JWT token获取任意用户权限
```

**影响**: 
- **数据泄露**: 完整数据库访问权限，可读取/修改/删除所有业务数据
- **权限提升**: 通过伪造JWT token获取管理员权限
- **系统接管**: MinIO存储系统完全控制，可上传恶意文件或删除关键数据
- **拒绝服务**: 删除数据库表或存储文件，导致系统完全瘫痪

**证据代码位置**:
- [backend-go/.env](file:///d:/dev/manufacturing-base-trae/backend-go/.env) - 第5-28行
  ```env
  DB_PASSWORD=123456
  MINIO_ACCESS_KEY=minioadmin
  MINIO_SECRET_KEY=minioadmin
  JWT_SECRET=change-me-in-production-use-long-random-string
  ```

- [.gitignore](file:///d:/dev/manufacturing-base-trae/.gitignore) - 第56-60行 (配置不完整)
  ```gitignore
  # Local env files
  .env.local
  .env.development
  .env.test
  .env.production
  # 缺失: .env 本身未排除
  ```

**修复方案**:
1. **立即修复**:
   ```bash
   # 从git历史中彻底移除.env文件
   git filter-branch --force --index-filter \
     "git rm --cached --ignore-unmatch backend-go/.env .env" \
     --prune-empty --tag-name-filter cat -- --all
   
   # 强制推送到远程仓库
   git push origin --force --all
   ```

2. **更新.gitignore配置**:
   ```gitignore
   # 在第56行后添加
   .env
   backend-go/.env
   sync-work/*/backend/.env
   sync-work/*/frontend/.env
   ```

3. **迁移凭证管理**:
   - 使用环境变量或秘密管理系统（如HashiCorp Vault、AWS Secrets Manager）
   - 生产环境强制使用 `JWT_SECRET` 等环境变量，移除所有硬编码fallback

4. **应急响应**:
   - 立即更换所有已暴露的密码和密钥
   - 检查git历史是否已公开，如已公开需联系GitHub/GitLab支持团队
   - 通知所有相关团队成员更换凭证

---

### 🟡 中等严重度漏洞 (MEDIUM)

#### VULN-002: JWT密钥硬编码fallback导致弱密钥风险

**严重度**: MEDIUM  
**漏洞类型**: 认证机制缺陷  

**攻击者画像**: 
- 外部用户：在生产环境中触发JWT密钥配置错误场景

**可控输入向量**: 
- 无需用户输入，依赖生产环境配置缺失触发

**完整利用路径**:
```
1. 生产环境部署时JWT_SECRET环境变量未设置
   
2. 服务启动时加载配置 (backend-go/internal/config/config.go:L42)
   → secret := os.Getenv("JWT_SECRET")
   → if secret == "" {
   →   secret = "dev-secret-change-in-production"  // 硬编码fallback
   → }
   
3. JWT Manager使用弱密钥初始化
   → jwt := jwtmgr.NewManager("dev-secret-change-in-production", expire)
   
4. 攻击者获取该硬编码密钥（通过阅读代码或.env泄露）
   → 尝试JWT签名伪造
   
5. 伪造JWT token获取任意用户权限
   → payload = {"user_id": "admin_uuid", "username": "admin", "roles": ["admin"]}
   → forged_token = JWT.sign(payload, "dev-secret-change-in-production")
   
6. 使用伪造token访问系统
   → Authorization: Bearer <forged_token>
   → 获得管理员权限，访问所有API端点
```

**影响**:
- **权限提升**: 伪造任意用户的JWT token，包括管理员账户
- **数据泄露**: 访问所有受保护的API端点，获取完整业务数据
- **系统篡改**: 修改用户权限、删除数据、执行管理员操作

**证据代码位置**:
- [backend-go/internal/config/config.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/config/config.go) - 第40-43行
  ```go
  secret := os.Getenv("JWT_SECRET")
  if secret == "" {
      secret = "dev-secret-change-in-production"  // 硬编码fallback
  }
  ```

- [backend-go/.env](file:///d:/dev/manufacturing-base-trae/backend-go/.env) - 第27行 (暴露的密钥)
  ```env
  JWT_SECRET=change-me-in-production-use-long-random-string
  ```

**修复方案**:
1. **移除硬编码fallback**:
   ```go
   // 修改 config.go:L40-43
   secret := os.Getenv("JWT_SECRET")
   if secret == "" {
       panic("JWT_SECRET environment variable must be set in production")
   }
   if len(secret) < 32 {
       panic("JWT_SECRET must be at least 32 characters long")
   }
   ```

2. **强制密钥强度验证**:
   ```go
   // 在jwt.go中添加密钥强度检查
   func NewManager(secret string, expire time.Duration) *Manager {
       if len(secret) < 32 {
           panic("JWT secret must be at least 32 characters for HS256")
       }
       return &Manager{secret: []byte(secret), expire: expire}
   }
   ```

3. **生成生产级密钥**:
   ```bash
   # 使用openssl生成强密钥
   openssl rand -base64 32
   
   # 或使用Python
   python -c "import secrets; print(secrets.token_urlsafe(32))"
   ```

4. **环境变量强制配置**:
   - 在部署脚本中检查JWT_SECRET是否设置
   - 容器启动前验证密钥存在且长度足够

---

## 安全实践验证 ✅

以下攻击面已通过安全检查，未发现中等及以上严重度漏洞：

### ✅ SQL注入防护
**验证位置**: [backend-go/internal/service/auth/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/auth/service.go#L266-L281)

**安全实践**:
```go
// 使用参数化查询，无SQL拼接风险
tx.Exec("DELETE FROM user_roles WHERE user_id = ?", userID)
tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, r.ID)
```

**结论**: 所有数据库查询使用GORM参数化查询或占位符 `?`，无SQL注入风险。

---

### ✅ 认证机制安全
**验证位置**: 
- [backend-go/internal/service/auth/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/auth/service.go#L304-L307)
- [backend-go/internal/pkg/jwt/jwt.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/pkg/jwt/jwt.go)

**安全实践**:
- 密码加密: `bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)` (cost=10)
- JWT算法: `jwt.SigningMethodHS256` (安全算法)
- Token验证: 完整的claims验证和签名校验

**结论**: 密码存储和JWT生成机制符合安全标准。

---

### ✅ 权限控制机制
**验证位置**: [backend-go/internal/api/middleware/rbac.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/middleware/rbac.go)

**安全实践**:
- RBAC权限模型: `RequirePermission`, `RequireModule`, `RequireWorkflowAction`
- 权限校验: 细粒度权限码验证 (`purchase:read`, `purchase:write`, `system:admin`)
- 管理员绕过: `isAdminRole()` 检查Admin/Super_Admin角色

**结论**: 权限控制机制完善，无越权访问风险。

---

### ✅ 安全防护机制
**验证位置**: [backend-go/internal/api/middleware/security.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/api/middleware/security.go)

**安全实践**:
- SecurityHeaders: CSP, XSS-Protection, Frame-Options, HSTS
- RateLimit: 120请求/分钟，防暴力破解
- InputValidation: 10MB请求体限制
- HTMLSanitize: XSS防护，移除危险标签和属性

**结论**: 多层安全防护机制完善。

---

### ✅ 文件导入安全
**验证位置**: [backend-go/internal/service/dataio/service.go](file:///d:/dev/manufacturing-base-trae/backend-go/internal/service/dataio/service.go#L128-L142)

**安全实践**:
```go
// 白名单实体校验
def, ok := GetEntityDef(entityType)
if !ok || !def.Importable {
    return nil, ErrUnsupported
}
```

**结论**: 文件导入使用白名单校验，无路径遍历风险。

---

### ✅ 命令执行安全
**验证位置**: [backend-go/cmd/reloadpwr/main.go](file:///d:/dev/manufacturing-base-trae/backend-go/cmd/reloadpwr/main.go#L85-L92)

**安全实践**:
```go
// 纯运维工具，参数硬编码，无外部输入
cmd := exec.Command("go", "run", "./cmd/loadtestdata", filepath.Join(root, "database/test-data/power-grid-projects.sql"))
```

**结论**: 命令执行为运维工具，参数完全硬编码，无命令注入风险。

---

## 无中等及以上漏洞的攻击面

以下攻击面经审查未发现具备完整利用路径的漏洞：

### 🔍 外部交互 (无Webhook/SSRF风险)
- 未发现Webhook处理器
- Python OCR服务URL为内部配置，不可被外部用户控制
- 前端HTTP请求使用硬编码BASE_URL，无SSRF风险

### 🔍 模板渲染 (无注入风险)
- 未发现模板引擎使用
- 响应数据通过JSON序列化返回，无模板注入

### 🔍 日志记录 (无敏感信息泄露)
- 日志输出为普通业务信息，无密码/token等敏感数据
- [backend-go/cmd/initdb/main.go](file:///d:/dev/manufacturing-base-trae/backend-go/cmd/initdb/main.go#L102) 仅输出初始化进度信息

---

## 修复优先级建议

| 优先级 | 漏洞ID | 修复时间建议 | 影响评估 |
|--------|--------|--------------|----------|
| P0 (立即) | VULN-001 | < 24小时 | 生产环境凭证完全泄露，系统接管风险 |
| P1 (本周) | VULN-002 | < 7天 | 生产环境可能使用弱JWT密钥，权限提升风险 |

---

## 附录：安全审计方法论

本次审计遵循以下系统性流程：

1. **架构梳理**: 识别HTTP API入口点、路由定义、数据库查询路径
2. **认证审查**: 验证登录流程、会话管理、权限校验机制
3. **注入扫描**: 检查SQL查询、Shell命令、模板渲染、文件路径操作
4. **外部交互**: 分析Webhook处理器、API集成、网络请求
5. **敏感数据**: 审查密钥管理、密码加密、日志记录实践
6. **利用路径验证**: 对每个潜在漏洞追踪完整攻击链条

**审计工具**: 代码静态分析 + 手工验证 + 利用路径追踪

---

**审计完成——发现2个已确认漏洞（1 HIGH + 1 MEDIUM），其余攻击面通过安全检查。**