package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
	bomguardsvc "github.com/manufacturing-base/backend-go/internal/service/bomguard"
)

// BOMWriteProtect BOM 写操作保护中间件
// 自动在写操作前创建全表快照(BackupService)，写操作后记录审计日志(AuditLogService)。
// 零侵入设计:不修改 handler/service 签名，通过中间件包装层接入。
//
// 中间件链顺序: RequireModule → RequireBOMGuardApproval → RequireOperationPassword → BOMWriteProtect → handler
// 到达此中间件时,请求已通过审批+密码校验,本层只负责"兜底备份 + 全链路审计"。
type BOMWriteProtect struct {
	backup *bomguardsvc.BackupService
	audit  *bomguardsvc.AuditLogService
	db     *gorm.DB
}

// NewBOMWriteProtect 创建 BOM 写保护中间件实例
func NewBOMWriteProtect(backup *bomguardsvc.BackupService, audit *bomguardsvc.AuditLogService, db *gorm.DB) *BOMWriteProtect {
	return &BOMWriteProtect{backup: backup, audit: audit, db: db}
}

// Middleware 返回 gin 中间件
func (p *BOMWriteProtect) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method

		// 仅处理 bom-scope 写操作(排除 export 和 bom-guard 自身路由)
		if isBOMGuardPath(path) {
			c.Next()
			return
		}
		if !isBOMScopePath(path) {
			c.Next()
			return
		}
		if !isBOMWriteMethod(method) {
			c.Next()
			return
		}

		// bomguard 内部 commit 流程已有自己的备份+审计,跳过避免重复
		if v, exists := c.Get(BOMGuardInternalCommitKey); exists && v == true {
			c.Next()
			return
		}

		// 提取 BOM ID(路径参数优先,其次 JSON body)
		bomID := extractBOMID(c)
		scope, refID := inferScopeFromPath(c)
		if scope == "" {
			scope = "unknown"
		}
		action := bomActionFromRequest(method, path)
		actorID, _ := GetUserID(c)
		ip := c.ClientIP()
		userAgent := c.Request.UserAgent()

		// ── 写前:自动全表快照 ──────────────────────────────
		// 仅当能确定 bomID 时才创建快照(POST create 类操作无既有 BOM,跳过)
		var snapshotResult *bomguardsvc.CreateBackupResult
		var snapshotErr error
		var pseudoSessionID string
		if bomID != "" {
			pseudoSessionID = "direct-" + uuid.NewString()
			ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
			snapshotResult, snapshotErr = p.backup.CreateBackup(ctx, bomguardsvc.CreateBackupInput{
				SessionID: pseudoSessionID,
				BOMID:     bomID,
				BOMScope:  scope,
				ActorID:   actorID,
				IP:        ip,
			})
			cancel()
			if snapshotErr != nil {
				// 快照失败不阻断写操作(审批+密码已通过),但打印警告便于运维排查
				log.Printf("[bom-write-protect] pre-snapshot failed: %v, bomId=%s, scope=%s, path=%s",
					snapshotErr, bomID, scope, path)
			}
		}

		// 将快照信息存入 context,供 handler 或回滚使用
		if snapshotResult != nil {
			c.Set("bom_write_backup_session", snapshotResult.SessionID)
			c.Set("bom_write_backup_snapshots", snapshotResult.SnapshotIDs)
		}

		// ── 执行实际 handler ──────────────────────────────
		c.Next()

		// ── 写后:自动审计日志 ──────────────────────────────
		httpStatus := c.Writer.Status()
		result := model.BOMGuardResultSuccess
		errMsg := ""
		if httpStatus >= 400 {
			result = model.BOMGuardResultFail
			errMsg = http.StatusText(httpStatus)
		}

		auditInput := bomguardsvc.RecordInput{
			ActorID:    actorID,
			Action:     action,
			EntityType: "bom",
			Result:     result,
			ErrorMsg:   errMsg,
			IP:         ip,
			UserAgent:  userAgent,
		}
		if bomID != "" {
			bid := bomID
			auditInput.BOMID = &bid
		}
		if scope != "" && scope != "unknown" {
			auditInput.BOMScope = &scope
		}
		if pseudoSessionID != "" {
			auditInput.SessionID = &pseudoSessionID
		}

		// payload 记录快照结果 + 请求元信息,便于追溯
		payload := map[string]interface{}{
			"http_status": httpStatus,
			"method":      method,
			"path":        path,
			"scope_ref":   refID,
		}
		if snapshotResult != nil {
			payload["backup_session"] = snapshotResult.SessionID
			payload["snapshot_ids"] = snapshotResult.SnapshotIDs
			payload["table_row_count"] = snapshotResult.TableRowCount
			payload["payload_hashes"] = snapshotResult.PayloadHashes
		} else if snapshotErr != nil {
			payload["backup_error"] = snapshotErr.Error()
		} else {
			payload["backup_skipped"] = true
		}
		auditInput.Payload = payload

		// 异步记录审计日志,不阻塞响应返回
		go func(in bomguardsvc.RecordInput) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[bom-write-protect] async audit panic recovered: %v", r)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := p.audit.Record(ctx, in); err != nil {
				log.Printf("[bom-write-protect] async audit record failed: %v", err)
			}
		}(auditInput)
	}
}

// extractBOMID 从路径参数或 JSON body 提取 BOM ID
// 优先级: :bomId 路径参数 > body.bom_id > body.bomId
func extractBOMID(c *gin.Context) string {
	// 1. 路径参数
	if v, ok := c.Params.Get("bomId"); ok && v != "" {
		return v
	}

	// 2. JSON body(仅 POST/PUT/PATCH 且 Content-Type 含 application/json)
	method := c.Request.Method
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch {
		return ""
	}
	ct := c.GetHeader("Content-Type")
	if !strings.Contains(ct, "application/json") {
		return ""
	}

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}
	// 恢复 body 供后续 handler 读取
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// 解析顶层 JSON 字段
	var body map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return ""
	}
	if v, ok := body["bom_id"].(string); ok && v != "" {
		return v
	}
	if v, ok := body["bomId"].(string); ok && v != "" {
		return v
	}
	return ""
}

// bomActionFromRequest 将 HTTP 方法 + 路径映射为审计动作字符串
// 与 bom_guard_risk_rules 表的 action 列保持一致(create/update/delete/sync/rollback 等)
func bomActionFromRequest(method, path string) string {
	m := strings.ToUpper(method)
	switch m {
	case http.MethodPost:
		// 部分 POST 路由语义为批量更新/删除/回滚/撤销重做
		switch {
		case strings.Contains(path, "/batch-update"):
			return "batch_update"
		case strings.Contains(path, "/batch-delete"):
			return "batch_delete"
		case strings.Contains(path, "/rollback"):
			return "rollback"
		case strings.Contains(path, "/undo"):
			return "undo"
		case strings.Contains(path, "/redo"):
			return "redo"
		case strings.Contains(path, "/sync-rules"):
			return "sync"
		case strings.Contains(path, "/import"):
			return "import"
		case strings.Contains(path, "/clone"):
			return "clone"
		case strings.Contains(path, "/save-as-template"):
			return "save_template"
		case strings.Contains(path, "/inherit"):
			return "inherit"
		case strings.Contains(path, "/assemble"):
			return "assemble"
		case strings.Contains(path, "/override"):
			return "override"
		case strings.Contains(path, "/substitutes"):
			return "substitute"
		case strings.Contains(path, "/process-steps"):
			return "process_step"
		case strings.Contains(path, "/3d-editor-state"):
			return "3d_editor"
		}
		return "create"
	case http.MethodPut, http.MethodPatch:
		if strings.Contains(path, "/3d-editor-state") {
			return "3d_editor"
		}
		if strings.Contains(path, "/override") {
			return "override"
		}
		if strings.Contains(path, "/process-steps") {
			return "process_step"
		}
		return "update"
	case http.MethodDelete:
		switch {
		case strings.Contains(path, "/inherit"):
			return "inherit"
		case strings.Contains(path, "/assemble"):
			return "assemble"
		case strings.Contains(path, "/override"):
			return "override"
		case strings.Contains(path, "/substitutes"):
			return "substitute"
		case strings.Contains(path, "/process-steps"):
			return "process_step"
		}
		return "delete"
	default:
		return strings.ToLower(m)
	}
}
