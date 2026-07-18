# 04 后端 Go SDK

> service 调用、handler 写法、错误包装、跨服务调用

## 1. Service 调用范式

```go
// 1. 注入 (在 router 装配)
templateSvc := template.NewService(db)
bindingSvc := template.NewBindingService(db)
bindingRender := template.NewBindingRender(db, bindingSvc, dl, templateSvc)

// 2. Service 间调用
result, err := bindingSvc.ResolveBinding(ctx, "production.order", "PO-1", bizCtx)
if err != nil {
    return nil, err
}

// 3. 渲染
rendered, err := bindingRender.GenerateByBinding(ctx, "production.order", "PO-1", bizCtx, nil, operator)
// rendered.HTML, rendered.ReportID
```

## 2. Handler 范式

```go
func (h *Handler) Create(c *gin.Context) {
    var in Input
    if err := c.ShouldBindJSON(&in); err != nil {
        apperr.WriteJSON(c, apperr.New(apperr.CodeBadRequest, err.Error()))
        return
    }
    op := middleware.UserNoFromContext(c)
    out, err := h.svc.Create(c.Request.Context(), in, op)
    if err != nil {
        apperr.WriteJSON(c, err)
        return
    }
    c.JSON(http.StatusCreated, gin.H{"data": out})
}
```

## 3. 错误包装

`internal/apperr/`:

```go
type AppError struct {
    Code    int
    Message string
    Err     error
}

func New(code int, msg string) *AppError { ... }
func Wrap(err error, code int, msg string) *AppError { ... }

func WriteJSON(c *gin.Context, err error) {
    if appErr, ok := err.(*AppError); ok {
        c.JSON(httpStatus(appErr.Code), gin.H{
            "code": appErr.Code,
            "message": appErr.Message,
            "trace_id": trace.FromCtx(c),
        })
        return
    }
    c.JSON(500, gin.H{"code": 50000, "message": "服务异常", "trace_id": trace.FromCtx(c)})
}
```

## 4. 跨服务调用 (Go → Python)

```go
import "yourapp/internal/platform/httpx"

func (r *Renderer) RenderPDF(html string) (string, error) {
    body := map[string]any{"html": html, "format": "pdf"}
    var resp struct {
        Data struct {
            FileID string `json:"file_id"`
        } `json:"data"`
    }
    if err := httpx.Post(c, cfg.PythonURL+"/api/render", body, &resp); err != nil {
        return "", err
    }
    return resp.Data.FileID, nil
}
```

## 5. 数据库事务

```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    var po PurchaseOrder
    if err := tx.First(&po, "id = ?", id).Error; err != nil {
        return err
    }
    if err := tx.Model(&po).Update("state", "approved").Error; err != nil {
        return err
    }
    if err := tx.Create(&TraceabilityEvent{...}).Error; err != nil {
        return err
    }
    return nil
})
```

## 6. 缓存使用

```go
import "yourapp/internal/platform/redis"

func (s *Service) GetEntityTypes(ctx context.Context) ([]EntityType, error) {
    var cached []EntityType
    if err := redis.Get(ctx, "entity_types", &cached); err == nil {
        return cached, nil
    }
    rows, err := s.db.WithContext(ctx).Find(&rows).Error
    if err != nil { return nil, err }
    redis.Set(ctx, "entity_types", rows, 5*time.Minute)
    return rows, nil
}
```

## 7. 限流

```go
import "yourapp/internal/api/middleware"

router.Use(middleware.RateLimit(redis, 200, time.Minute)) // 200 req/min/user
```

## 8. 可观测性

```go
import "yourapp/internal/platform/logger"

slog.Info("create template", "template_id", tpl.ID, "operator", op, "trace_id", trace.FromCtx(ctx))
```

## 9. 模板渲染 SDK (后端)

```go
import "yourapp/internal/service/template"

// 1. 简单渲染
html, err := templateSvc.RenderAdvanced(ctx, "purchase.order", data, &template.RenderOptions{
    ThemeColor: "#0E7C66",
})

// 2. Binding 解析 + 渲染
result, err := bindingRender.GenerateByBinding(ctx, "purchase.order", "PO-1", bizCtx, nil, op)
// result.HTML, result.MatchSource, result.ReportID
```

## 10. 注入清单 (cmd/server/main.go)

```go
db := platformdb.New(cfg.MySQL)
redis := platformredis.New(cfg.Redis)
minio := platformminio.New(cfg.MinIO)
logger := platformlogger.New(cfg.LogLevel)

// 业务
authSvc := auth.NewService(db)
templateSvc := template.NewService(db, minio)
bindingSvc := template.NewBindingService(db)
dataLoader := template.NewDataLoader(db)
bindingRender := template.NewBindingRender(db, bindingSvc, dataLoader, templateSvc)

// 路由
router.New(db, redis, minio, authSvc, templateSvc, bindingSvc, bindingRender, ...)
```
