package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
	auditlogsvc "github.com/manufacturing-base/backend-go/internal/service/auditlog"
)

// AuditLogConfig 审计中间件配置
type AuditLogConfig struct {
	// ResourceExtractor 从 gin.Context 提取 (resourceType, resourceID, projectID) 的函数
	// 默认实现根据路径前缀推断;业务方可在 NewAuditLog 时覆盖
	ResourceExtractor func(c *gin.Context) (resourceType, resourceID, projectID string)
	// SkippedPathPrefixes 跳过审计的路径前缀
	SkippedPathPrefixes []string
	// SkippedMethods 跳过审计的方法(默认只记录写操作)
	SkippedMethods []string
	// MaxBodyCapture 最多捕获请求体字节数,超过则截断
	MaxBodyCapture int
}

// AuditLog 全局审计日志中间件
// 自动拦截所有写操作(POST/PUT/PATCH/DELETE),记录到 audit_logs 表
//
// 与 BOMWriteProtect 的区别:
//   - BOMWriteProtect 专注于 bom-scope 路径,做"写前快照 + 写后审计"
//   - 本中间件覆盖**全系统**所有路径,只做"写后审计",用于全局可观测性
//
// 两者互不冲突, 在 router 中叠加使用即可
type AuditLog struct {
	svc    *auditlogsvc.Service
	cfg    AuditLogConfig
}

// NewAuditLog 构造全系统审计中间件
func NewAuditLog(db *gorm.DB, cfg AuditLogConfig) *AuditLog {
	if cfg.ResourceExtractor == nil {
		cfg.ResourceExtractor = defaultResourceExtractor
	}
	if cfg.MaxBodyCapture <= 0 {
		cfg.MaxBodyCapture = 32 * 1024 // 32 KB
	}
	return &AuditLog{svc: auditlogsvc.NewService(db), cfg: cfg}
}

// Middleware 返回 gin 中间件
func (a *AuditLog) Middleware() gin.HandlerFunc {
	skippedMethods := map[string]bool{}
	for _, m := range a.cfg.SkippedMethods {
		skippedMethods[strings.ToUpper(m)] = true
	}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := strings.ToUpper(c.Request.Method)

		// 跳过不需要审计的路径
		for _, prefix := range a.cfg.SkippedPathPrefixes {
			if strings.HasPrefix(path, prefix) {
				c.Next()
				return
			}
		}
		// 跳过不需要审计的方法
		if skippedMethods[method] {
			c.Next()
			return
		}
		// 只审计写操作 + 一些特殊读操作(导入/导出/批处理)
		if !isAuditableMethod(method) {
			c.Next()
			return
		}

		// 提取资源信息
		resourceType, resourceID, projectID := a.cfg.ResourceExtractor(c)
		if resourceType == "" {
			// 无法识别资源类型,放行不审计(避免记录无效日志)
			c.Next()
			return
		}

		// 捕获请求体(用于审计 after 数据)
		var bodyJSON map[string]any
		if (method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch) &&
			strings.Contains(c.GetHeader("Content-Type"), "application/json") {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				_ = json.Unmarshal(bodyBytes, &bodyJSON)
			}
		}

		// 解析 action
		action := a.inferAction(method, path)
		if action == "" {
			// 非 CRUD 操作不审计
			c.Next()
			return
		}

		userID, _ := GetUserID(c)
		ip := c.ClientIP()
		ua := c.Request.UserAgent()
		requestID, _ := c.Get("trace_id")
		requestIDStr, _ := requestID.(string)

		// 让 handler 执行
		c.Next()

		// 写后:记录审计
		httpStatus := c.Writer.Status()
		result := model.AuditActionUpdate
		if httpStatus >= 400 {
			result = "fail"
		}
		switch action {
		case "create":
			result = model.AuditActionCreate
		case "delete":
			result = model.AuditActionDelete
		case "import":
			result = model.AuditActionImport
		case "export":
			result = model.AuditActionExport
		}
		if httpStatus >= 400 {
			result = "fail"
		}

		input := auditlogsvc.RecordInput{
			UserID:       userID,
			Action:       action,
			ResourceType: resourceType,
			ResourceID:   resourceID,
			ProjectID:    projectID,
			RequestID:    requestIDStr,
			IP:           ip,
			UserAgent:    ua,
			Method:       method,
			Path:         path,
			HTTPStatus:   httpStatus,
			Result:       result,
			After:        bodyJSON,
		}
		a.svc.RecordAsync(input)
	}
}

// isAuditableMethod 判断方法是否需要审计
func isAuditableMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// inferAction 根据 HTTP 方法 + 路径推断动作
func (a *AuditLog) inferAction(method, path string) string {
	m := strings.ToUpper(method)
	// 路径关键字优先级最高(用于识别 import/export/batch 等特殊动作)
	pathLower := strings.ToLower(path)
	switch {
	case strings.Contains(pathLower, "/import"):
		return model.AuditActionImport
	case strings.Contains(pathLower, "/export"):
		return model.AuditActionExport
	case strings.Contains(pathLower, "/rollback"):
		return model.AuditActionRollback
	case strings.Contains(pathLower, "/commit"):
		return model.AuditActionCommit
	case strings.Contains(pathLower, "/restore"):
		return "restore"
	}
	switch m {
	case http.MethodPost:
		return model.AuditActionCreate
	case http.MethodPut, http.MethodPatch:
		return model.AuditActionUpdate
	case http.MethodDelete:
		return model.AuditActionDelete
	}
	return ""
}

// defaultResourceExtractor 默认资源提取器
// 根据路径前缀推断 resourceType, 从路径参数或 body 提取 resourceID
func defaultResourceExtractor(c *gin.Context) (resourceType, resourceID, projectID string) {
	path := c.Request.URL.Path
	pathLower := strings.ToLower(path)

	// 路径前缀 → 资源类型映射
	type prefixMap struct {
		prefix      string
		rsType      string
		paramName   string // :id 路径参数名
	}
	prefixes := []prefixMap{
		{"/api/v1/projects/", model.AuditResourceProject, "id"},
		{"/api/v1/projects/batches/", model.AuditResourceBatch, "id"},
		{"/api/v1/production/products/", model.AuditResourceProduct, "id"},
		{"/api/v1/production/orders/", model.AuditResourceProductionOrder, "id"},
		{"/api/v1/production/boms/", model.AuditResourceBOM, "id"},
		{"/api/v1/production/subsystems/", "subsystem", "id"},
		{"/api/v1/production/process-routes/", "process_route", "id"},
		{"/api/v1/purchase/suppliers/", model.AuditResourceSupplier, "id"},
		{"/api/v1/purchase/materials/", model.AuditResourceMaterial, "id"},
		{"/api/v1/purchase/orders/", model.AuditResourcePurchaseOrder, "id"},
		{"/api/v1/contracts/", model.AuditResourceContract, "id"},
		{"/api/v1/finance/invoices/", model.AuditResourceInvoice, "id"},
		{"/api/v1/finance/payments/", model.AuditResourcePayment, "id"},
		{"/api/v1/finance/cash-receipts/", "cash_receipt", "id"},
		{"/api/v1/finance/goods-settlements/", "goods_settlement", "id"},
		{"/api/v1/finance/project-settlements/", "project_settlement", "id"},
		{"/api/v1/finance/purchase-invoices/", "purchase_invoice", "id"},
		{"/api/v1/finance/customs-payments/", "customs_payment", "id"},
		{"/api/v1/logistics/customers/", model.AuditResourceCustomer, "id"},
		{"/api/v1/logistics/sales-orders/", model.AuditResourceSalesOrder, "id"},
		{"/api/v1/logistics/shipments/", model.AuditResourceShipment, "id"},
		{"/api/v1/logistics/receipts/", "delivery_receipt", "id"},
		{"/api/v1/quality/inspections/", model.AuditResourceQuality, "id"},
		{"/api/v1/quality/templates/", "quality_template", "id"},
		{"/api/v1/warehouse/inventory/", model.AuditResourceInventory, "id"},
		{"/api/v1/warehouse/warehouses/", "warehouse", "id"},
		{"/api/v1/warehouse/transfers/", "transfer", "id"},
		{"/api/v1/warehouse/issue", "inventory_issue", ""},
		{"/api/v1/warehouse/receipt", "inventory_receipt", ""},
		{"/api/v1/warehouse/transfer", "inventory_transfer", ""},
		{"/api/v1/auth/users/", model.AuditResourceUser, "id"},
		{"/api/v1/contract-templates/", "contract_template", "id"},
		{"/api/v1/contract-clauses/", "contract_clause", "id"},
		{"/api/v1/contract-versions/", "contract_version", "contract_id"},
		{"/api/v1/contract-originals/", "contract_original", "id"},
		{"/api/v1/contract-flows/", "contract_flow", "id"},
		{"/api/v1/contract-archives/", "contract_archive", "archive_id"},
		{"/api/v1/invoice-templates/", "invoice_template", "id"},
		{"/api/v1/invoice-designs/", "invoice_design", "id"},
		{"/api/v1/templates/", model.AuditResourceTemplate, "id"},
		{"/api/v1/template-samples/", "template_sample", "id"},
		{"/api/v1/template-data-sources/", "template_data_source", "id"},
		{"/api/v1/entity-types/", "entity_type", "key"},
		{"/api/v1/template-bindings/", "template_binding", "id"},
		{"/api/v1/model-assets/", "model_asset", "id"},
		{"/api/v1/bom-items/", model.AuditResourceBOMItem, "itemId"},
		{"/api/v1/bom-scope/", model.AuditResourceBOM, "bomId"},
		{"/api/v1/bom-guard/", model.AuditResourceBOM, "id"},
		{"/api/v1/signatures/seals/", "seal", "id"},
		{"/api/v1/signatures/signatures/", model.AuditResourceSignature, "id"},
		{"/api/v1/signatures/positions/", "signature_position", "id"},
	}

	for _, p := range prefixes {
		if strings.HasPrefix(path, p.prefix) {
			resourceType = p.rsType
			if p.paramName != "" {
				resourceID = c.Param(p.paramName)
			}
			// 从常见字段提取 project_id
			projectID = c.Param("projectId")
			if projectID == "" {
				projectID = c.Query("project_id")
			}
			return
		}
	}

	// 兜底:根据路径关键词推断
	switch {
	case strings.Contains(pathLower, "/projects"):
		resourceType = model.AuditResourceProject
	case strings.Contains(pathLower, "/batches"):
		resourceType = model.AuditResourceBatch
	case strings.Contains(pathLower, "/products"):
		resourceType = model.AuditResourceProduct
	case strings.Contains(pathLower, "/purchase"):
		resourceType = model.AuditResourcePurchaseOrder
	case strings.Contains(pathLower, "/production"):
		resourceType = model.AuditResourceProductionOrder
	case strings.Contains(pathLower, "/quality"):
		resourceType = model.AuditResourceQuality
	case strings.Contains(pathLower, "/contracts"):
		resourceType = model.AuditResourceContract
	case strings.Contains(pathLower, "/finance"):
		resourceType = model.AuditResourceInvoice
	case strings.Contains(pathLower, "/logistics"):
		resourceType = model.AuditResourceShipment
	case strings.Contains(pathLower, "/warehouse"):
		resourceType = model.AuditResourceInventory
	case strings.Contains(pathLower, "/bom"):
		resourceType = model.AuditResourceBOM
	}
	return
}
