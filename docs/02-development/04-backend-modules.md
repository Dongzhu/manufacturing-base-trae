# 04 后端模块 (Go)

## 1. 目录结构

```
backend-go/
├── cmd/
│   ├── server/                # 主服务入口
│   │   └── main.go
│   └── migrate/               # migration 工具
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handler/           # HTTP handler
│   │   │   ├── auth.go
│   │   │   ├── template.go
│   │   │   ├── binding.go
│   │   │   ├── sample.go      # 模板样例工作台 handler (v1.7)
│   │   │   └── ...
│   │   ├── middleware/        # JWT / RBAC / Scope / Trace
│   │   │   ├── auth.go
│   │   │   ├── scope.go
│   │   │   └── ratelimit.go
│   │   └── router/
│   │       └── router.go      # 路由注册
│   ├── service/               # 业务服务
│   │   ├── template/          # 模板子域
│   │   │   ├── service.go     # CustomTemplate 核心
│   │   │   ├── binding.go     # 业务-模板 binding
│   │   │   ├── data_loader.go # 数据加载
│   │   │   ├── binding_render.go # 解析+渲染
│   │   │   ├── renderer.go    # html/template
│   │   │   ├── func_map.go    # FuncMap
│   │   │   └── sample.go      # 模板样例工作台 (v1.7: 5 张新表 + 19 端点)
│   │   ├── quality/           # 质量子域
│   │   ├── purchase/          # 采购
│   │   ├── production/        # 生产
│   │   └── ...
│   ├── model/                 # GORM 模型
│   │   ├── auth.go
│   │   ├── documents.go       # 合同/发票/模板
│   │   └── ...
│   ├── repository/            # 仓储层 (可选, 简单场景直接 service 调 gorm)
│   ├── apperr/                # 错误码
│   │   └── codes.go
│   ├── config/                # 配置加载
│   │   └── config.go
│   └── platform/              # 平台能力
│       ├── db/                # MySQL 连接
│       ├── redis/             # Redis 客户端
│       ├── minio/             # MinIO 客户端
│       ├── logger/            # slog
│       └── httpx/             # 请求工具
├── go.mod
├── go.sum
└── Dockerfile
```

## 2. 写一个新 Service

以"模板绑定"为例:

```go
// internal/service/template/binding.go
package template

import (
  "context"
  "gorm.io/gorm"
)

type BindingService struct {
  db *gorm.DB
}

func NewBindingService(db *gorm.DB) *BindingService {
  return &BindingService{db: db}
}

// List 列表
func (s *BindingService) List(ctx context.Context, q ListBindingQuery) ([]TemplateBinding, error) {
  var rows []TemplateBinding
  tx := s.db.WithContext(ctx).Model(&TemplateBinding{})
  if q.EntityType != "" { tx = tx.Where("entity_type = ?", q.EntityType) }
  if q.Enabled != nil { tx = tx.Where("enabled = ?", *q.Enabled) }
  if err := tx.Order("priority DESC, updated_at DESC").Find(&rows).Error; err != nil {
    return nil, err
  }
  return rows, nil
}

// GetByID
func (s *BindingService) GetByID(ctx context.Context, id string) (*TemplateBinding, error) {
  var b TemplateBinding
  if err := s.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
    if errors.Is(err, gorm.ErrRecordNotFound) {
      return nil, apperr.New(apperr.CodeNotFound, "binding 不存在")
    }
    return nil, err
  }
  return &b, nil
}

// Create
func (s *BindingService) Create(ctx context.Context, in TemplateBindingInput, operator string) (*TemplateBinding, error) {
  b := &TemplateBinding{
    ID: uuid.NewString(),
    BindingName: in.BindingName,
    EntityType: in.EntityType,
    TemplateID: in.TemplateID,
    ProjectID: in.ProjectID,
    Category: in.Category,
    Status: in.Status,
    Priority: orDefault(in.Priority, 100),
    Enabled: orDefaultTrue(in.Enabled),
    Description: in.Description,
    CreatedBy: operator,
  }
  if err := s.db.WithContext(ctx).Create(b).Error; err != nil {
    return nil, err
  }
  return b, nil
}

// ResolveBinding 多维匹配
func (s *BindingService) ResolveBinding(ctx context.Context, entityType, entityID string, bizCtx BusinessContext) (*ResolveResult, error) {
  var cands []TemplateBinding
  if err := s.db.WithContext(ctx).
    Where("entity_type = ? AND enabled = TRUE", entityType).
    Find(&cands).Error; err != nil {
    return nil, err
  }

  // 评分
  best := (*TemplateBinding)(nil)
  bestScore := -1
  for i := range cands {
    c := &cands[i]
    if !matchCtx(c, bizCtx) { continue }
    sc := score(c, bizCtx)
    if sc > bestScore {
      best = c
      bestScore = sc
    }
  }
  if best != nil {
    return &ResolveResult{
      EntityType: entityType,
      EntityID: entityID,
      Binding: best,
      TemplateID: best.TemplateID,
      MatchSource: "binding",
      RuleSnapshot: snapshot(best),
    }, nil
  }

  // 回退
  // ...
  return &ResolveResult{MatchSource: "none"}, nil
}
```

## 3. 写一个新 Handler

```go
// internal/api/handler/binding.go
package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "yourapp/internal/service/template"
)

type BindingHandler struct {
  svc *template.BindingService
}

func NewBindingHandler(svc *template.BindingService) *BindingHandler {
  return &BindingHandler{svc: svc}
}

func (h *BindingHandler) List(c *gin.Context) {
  q := template.ListBindingQuery{
    EntityType: c.Query("entity_type"),
  }
  if v := c.Query("enabled"); v != "" {
    b := v == "true"
    q.Enabled = &b
  }
  rows, err := h.svc.List(c.Request.Context(), q)
  if err != nil {
    apperr.WriteJSON(c, err)
    return
  }
  c.JSON(http.StatusOK, gin.H{"data": rows})
}

func (h *BindingHandler) Create(c *gin.Context) {
  var in template.TemplateBindingInput
  if err := c.ShouldBindJSON(&in); err != nil {
    apperr.WriteJSON(c, apperr.New(apperr.CodeBadRequest, err.Error()))
    return
  }
  op := middleware.UserNoFromContext(c)
  row, err := h.svc.Create(c.Request.Context(), in, op)
  if err != nil {
    apperr.WriteJSON(c, err)
    return
  }
  c.JSON(http.StatusCreated, gin.H{"data": row})
}
```

## 4. 注册路由

```go
// internal/api/router/router.go
binding := handler.NewBindingHandler(svc)
api.GET("/template-bindings", binding.List)
api.POST("/template-bindings", binding.Create)
api.GET("/template-bindings/:id", binding.Get)
api.PUT("/template-bindings/:id", binding.Update)
api.DELETE("/template-bindings/:id", binding.Delete)
api.POST("/template-bindings/resolve", binding.Resolve)
api.POST("/template-bindings/preview", binding.Preview)
api.POST("/template-bindings/generate", binding.Generate)
api.GET("/template-bindings/reports", binding.ListReports)
```

## 5. 中间件

- `JWTAuth`: 解析 Authorization 头,塞 `c.Set("user_no", ...)`
- `RequireRole(roles ...)`: 检查 role
- `WorkScope`: 根据 `scope` claim 在 DB 注入过滤
- `RateLimit`: Redis 计数
- `Trace`: 生成/透传 `X-Trace-Id`
- `Audit`: 写 `audit_logs`

## 6. 测试

```go
func TestBindingService_Resolve(t *testing.T) {
  db := testutil.NewTestDB(t)
  defer testutil.Cleanup(db)
  s := template.NewBindingService(db)

  seed := testutil.SeedBinding(t, db, template.TemplateBinding{
    EntityType: "production.order",
    Category: "high_voltage",
    Priority: 200,
    Enabled: true,
  })

  res, err := s.ResolveBinding(context.Background(), "production.order", "PO-1", template.BusinessContext{
    Category: "high_voltage",
  })
  require.NoError(t, err)
  assert.Equal(t, "binding", res.MatchSource)
  assert.Equal(t, seed.ID, res.Binding.ID)
}
```

## 7. 错误码

`internal/apperr/codes.go`:

```go
const (
  CodeOK         = 0
  CodeBadRequest = 40000
  CodeUnauthorized = 40100
  CodeForbidden    = 40300
  CodeNotFound     = 40400
  CodeConflict     = 40900
  CodeInternal     = 50000
)
```

## 8. 配置加载

```go
type Config struct {
  MySQL     string  `env:"MYSQL_DSN,required"`
  Redis     string  `env:"REDIS_ADDR,required"`
  MinIO     MinioConfig
  JWTSecret string  `env:"JWT_SECRET,required"`
  LogLevel  string  `env:"LOG_LEVEL" envDefault:"info"`
}
```

使用 `caarlos0/env` 或 `kelseyhightower/envconfig`。
