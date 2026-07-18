package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/manufacturing-base/backend-go/internal/api/handler"
	"github.com/manufacturing-base/backend-go/internal/model"
	bomguardsvc "github.com/manufacturing-base/backend-go/internal/service/bomguard"
	"github.com/manufacturing-base/backend-go/internal/pkg/sandbox"
	"gorm.io/gorm"
)

// makeTestDB 创建带 BOM Guard 全部 6 张表的内存 SQLite,返回 *gorm.DB。
//
// 通过 t.Cleanup() 注册 db.Close() 以保证 t.TempDir() 删除临时 db 文件前
// SQLite 连接已释放,避免 Windows 下"另一个进程正在使用此文件"错误。
func makeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "router_test.db")
	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	// BOMGuardEditOp 含 map[string]interface{} 字段,sqlite 不支持 AutoMigrate,跳过
	if err := db.AutoMigrate(
		&model.BOMGuardSandboxSession{},
		&model.BOMGuardPreSnapshot{},
		&model.BOMGuardOperationLog{},
		&model.BOMGuardApprovalRequest{},
		&model.BOMGuardApprovalStep{},
		&model.BOMGuardRiskRule{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

// makeTestHandler 用 db + bomguard 服务栈构造 BOMGuardHandler
func makeTestHandler(t *testing.T, db *gorm.DB) *handler.BOMGuardHandler {
	cfg := bomguardsvc.LoadConfig()
	bomguardsvc.SetEnvLookup(func(k string) (string, bool) { return "", false })
	auditSvc := bomguardsvc.NewAuditLogService(db)
	riskSvc := bomguardsvc.NewRiskService(db)
	backupSvc := bomguardsvc.NewBackupService(db, auditSvc, cfg)
	sessionSvc := bomguardsvc.NewSessionService(db, auditSvc, cfg)
	approvalSvc := bomguardsvc.NewApprovalService(db, auditSvc, riskSvc, cfg)
	stagingSvc := bomguardsvc.NewStagingService(db, sandbox.Default(), auditSvc)
	commitSvc := bomguardsvc.NewCommitService(db, sessionSvc, backupSvc, auditSvc, approvalSvc)
	rollbackSvc := bomguardsvc.NewRollbackService(db, sessionSvc, backupSvc, auditSvc)
	sandCli := sandbox.Default()
	_ = sandCli.Init(db)
	return handler.NewBOMGuardHandler(
		db, sessionSvc, backupSvc, riskSvc, approvalSvc,
		stagingSvc, commitSvc, rollbackSvc, auditSvc, sandCli,
	)
}

// 注册所有 BOM Guard 路由到给定 gin engine
func registerBOMGuardRoutes(r *gin.Engine, h *handler.BOMGuardHandler) {
	bg := r.Group("/api/v1/bom-guard")
	{
		bg.GET("/risk-rules", h.ListRiskRules)
		bg.POST("/operations/session/open", h.OpenSession)
		bg.GET("/operations/session/:id", h.GetSession)
		bg.POST("/operations/session/:id/edit", h.ApplyEdit)
		bg.POST("/operations/session/:id/validate", h.ValidateSession)
		bg.POST("/operations/session/:id/backup", h.CreateBackup)
		bg.POST("/operations/session/:id/permission-check", h.PermissionCheck)
		bg.POST("/operations/session/:id/approval-request", h.ApprovalRequest)
		bg.POST("/operations/approval/:reqId/step", h.ApprovalStep)
		bg.GET("/operations/approval/:reqId", h.ApprovalStatus)
		bg.GET("/operations/approval/pending", h.ApprovalListPending)
		bg.GET("/operations/approval/mine", h.ApprovalListMine)
		bg.POST("/operations/session/:id/staging", h.PushStaging)
		bg.GET("/operations/session/:id/staging-report", h.StagingReport)
		bg.POST("/operations/session/:id/commit", h.Commit)
		bg.POST("/operations/session/:id/rollback", h.Rollback)
		bg.POST("/operations/rollback/snapshot/:id", h.RollbackToSnapshot)
		bg.GET("/operations/snapshots", h.ListSnapshots)
		bg.GET("/operations/logs", h.ListLogs)
		admin := bg.Group("/admin")
		admin.GET("/sandbox-stats", h.SandboxStats)
		admin.POST("/sandbox-rebuild", h.RebuildSandbox)
	}
}

// TestBOMGuardHandlerRoutesRegistered 验证 19 个 BOM Guard 端点全部注册成功。
//
// 策略:
//   1. 用 engine.Routes() 验证路由已注册(method + path)
//   2. 用 httptest 验证路由可访问(handler 不 panic),允许 4xx/5xx(业务错),
//      但不能是 Gin 默认 404(空 body,说明路由未注册)
func TestBOMGuardHandlerRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := makeTestDB(t)
	h := makeTestHandler(t, db)

	r := gin.New()
	registerBOMGuardRoutes(r, h)

	// 1) 验证 engine.Routes() 包含全部 19 端点
	expectedRoutes := []struct{ method, path string }{
		{"GET", "/api/v1/bom-guard/risk-rules"},
		{"POST", "/api/v1/bom-guard/operations/session/open"},
		{"GET", "/api/v1/bom-guard/operations/session/:id"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/edit"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/validate"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/backup"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/permission-check"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/approval-request"},
		{"POST", "/api/v1/bom-guard/operations/approval/:reqId/step"},
		{"GET", "/api/v1/bom-guard/operations/approval/:reqId"},
		{"GET", "/api/v1/bom-guard/operations/approval/pending"},
		{"GET", "/api/v1/bom-guard/operations/approval/mine"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/staging"},
		{"GET", "/api/v1/bom-guard/operations/session/:id/staging-report"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/commit"},
		{"POST", "/api/v1/bom-guard/operations/session/:id/rollback"},
		{"POST", "/api/v1/bom-guard/operations/rollback/snapshot/:id"},
		{"GET", "/api/v1/bom-guard/operations/snapshots"},
		{"GET", "/api/v1/bom-guard/operations/logs"},
		{"GET", "/api/v1/bom-guard/admin/sandbox-stats"},
		{"POST", "/api/v1/bom-guard/admin/sandbox-rebuild"},
	}

	actual := r.Routes()
	routeSet := make(map[string]bool)
	for _, rt := range actual {
		routeSet[rt.Method+" "+rt.Path] = true
	}

	if len(expectedRoutes) != 21 {
		t.Fatalf("test bug: expected 21 routes, got %d", len(expectedRoutes))
	}

	for _, want := range expectedRoutes {
		key := want.method + " " + want.path
		if !routeSet[key] {
			t.Errorf("route not registered: %s", key)
		}
	}

	// 2) 验证路由可访问(不 panic,允许业务 4xx)
	// 注意:handler 业务返回的 404 是 JSON body("session 不存在"),不是 Gin 默认 404
	// 区分:Gin 默认 404 = 空 body 或 text/plain
	callRoutes := []struct {
		method, path, body string
	}{
		{"GET", "/api/v1/bom-guard/risk-rules", ""},
		{"POST", "/api/v1/bom-guard/operations/session/open", `{"bom_id":"test-uuid-1234","bom_scope":"project"}`},
		{"GET", "/api/v1/bom-guard/operations/session/test-id", ""},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/edit", `{"op":"update","entity_type":"bom","target_id":"t1","new_value":{"name":"x"}}`},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/validate", `{}`},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/backup", `{}`},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/permission-check", `{"action":"update"}`},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/approval-request", `{"action":"update","level_passwords":["a","b","c"]}`},
		{"POST", "/api/v1/bom-guard/operations/approval/test-req/step", `{"level":1,"password":"a","approve":true}`},
		{"GET", "/api/v1/bom-guard/operations/approval/test-req", ""},
		{"GET", "/api/v1/bom-guard/operations/approval/pending?level=1", ""},
		{"GET", "/api/v1/bom-guard/operations/approval/mine", ""},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/staging", `{}`},
		{"GET", "/api/v1/bom-guard/operations/session/test-id/staging-report", ""},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/commit", `{"request_id":"x"}`},
		{"POST", "/api/v1/bom-guard/operations/session/test-id/rollback", `{"reason":"test"}`},
		{"POST", "/api/v1/bom-guard/operations/rollback/snapshot/test-snap", `{"reason":"test"}`},
		{"GET", "/api/v1/bom-guard/operations/snapshots?bom_id=test", ""},
		{"GET", "/api/v1/bom-guard/operations/logs?bom_id=test", ""},
		{"GET", "/api/v1/bom-guard/admin/sandbox-stats", ""},
		{"POST", "/api/v1/bom-guard/admin/sandbox-rebuild", `{}`},
	}

	for _, rt := range callRoutes {
		path := rt.path
		if idx := strings.Index(path, "?"); idx >= 0 {
			path = path[:idx]
		}
		var body *bytes.Reader
		if rt.body != "" {
			body = bytes.NewReader([]byte(rt.body))
		} else {
			body = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(rt.method, rt.path, body)
		if rt.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		// 判定逻辑:必须是 JSON 响应(说明路由已注册,handler 工作)
		// 如果是空 body 或 text/plain,说明 Gin 找不到路由(404 page not found)
		ct := w.Header().Get("Content-Type")
		bodyStr := w.Body.String()
		if !strings.Contains(ct, "json") && bodyStr != "" && !strings.HasPrefix(bodyStr, "{") {
			t.Errorf("route %s %s returned non-JSON response (Gin 404?): ct=%s body=%q", rt.method, rt.path, ct, bodyStr[:min(200, len(bodyStr))])
		}
	}
}

// TestBOMGuardOpenSession_Validation 验证 open session 端点的基本校验逻辑
func TestBOMGuardOpenSession_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := makeTestDB(t)
	h := makeTestHandler(t, db)

	r := gin.New()
	bg := r.Group("/api/v1/bom-guard")
	bg.POST("/operations/session/open", h.OpenSession)

	// 缺 bom_id 应返回 400
	req := httptest.NewRequest("POST", "/api/v1/bom-guard/operations/session/open",
		bytes.NewReader([]byte(`{"bom_scope":"project"}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing bom_id, got %d body=%s", w.Code, w.Body.String())
	}

	// 缺 bom_scope 应返回 400
	req = httptest.NewRequest("POST", "/api/v1/bom-guard/operations/session/open",
		bytes.NewReader([]byte(`{"bom_id":"test-uuid-1234"}`)))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing bom_scope, got %d body=%s", w.Code, w.Body.String())
	}

	// 正确字段应返回 200(成功)或 400(因无 user_id 上下文)
	req = httptest.NewRequest("POST", "/api/v1/bom-guard/operations/session/open",
		bytes.NewReader([]byte(`{"bom_id":"test-uuid-1234","bom_scope":"project"}`)))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK && w.Code != http.StatusBadRequest && w.Code != http.StatusUnauthorized {
		t.Errorf("expected 200/400/401 for valid input, got %d body=%s", w.Code, w.Body.String())
	}

	// 解析成功响应,验证 data.code = 0
	if w.Code == http.StatusOK {
		var resp map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v body=%s", err, w.Body.String())
		}
		if code, ok := resp["code"]; !ok {
			t.Errorf("response missing 'code' field: %v", resp)
		} else if c, ok := code.(float64); !ok || c != 0 {
			t.Errorf("expected code=0, got %v", code)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
