package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	docsvc "github.com/manufacturing-base/backend-go/internal/service/document"
	ocrsvc "github.com/manufacturing-base/backend-go/internal/service/ocr"
	qualsvc "github.com/manufacturing-base/backend-go/internal/service/quality"
	sigsvc "github.com/manufacturing-base/backend-go/internal/service/signature"
	settingssvc "github.com/manufacturing-base/backend-go/internal/service/settings"
	tmplsvc "github.com/manufacturing-base/backend-go/internal/service/template"
	"gorm.io/gorm"
)

type Service struct {
	db         *gorm.DB
	quality    *qualsvc.Service
	template   *tmplsvc.Service
	document   *docsvc.Service
	ocr        *ocrsvc.Service
	signature  *sigsvc.Service
	settings   *settingssvc.Service
}

func NewService(db *gorm.DB, quality *qualsvc.Service, template *tmplsvc.Service, document *docsvc.Service, ocr *ocrsvc.Service, signature *sigsvc.Service, settings *settingssvc.Service) *Service {
	return &Service{db: db, quality: quality, template: template, document: document, ocr: ocr, signature: signature, settings: settings}
}

type ReportResult struct {
	HTML         string     `json:"html"`
	FileID       model.ID  `json:"file_id"`
	FileNo       string     `json:"file_no"`
	ReportURL    string     `json:"report_url"`
	PDFFileID    *model.ID `json:"pdf_file_id,omitempty"`
	PDFReportURL string     `json:"pdf_report_url,omitempty"`
}

func (s *Service) buildReportData(ctx context.Context, inspectionID model.ID) (map[string]interface{}, error) {
	insp, err := s.quality.GetInspection(ctx, inspectionID, query.Scope{})
	if err != nil {
		return nil, err
	}
	var measurements map[string]interface{}
	_ = json.Unmarshal(insp.Measurements, &measurements)
	resultLabel := map[string]string{"pass": "合格", "fail": "不合格", "pending": "待检"}[insp.Result]
	templateName := ""
	if insp.Template != nil {
		templateName = insp.Template.TemplateName
	}
	data := map[string]interface{}{
		"InspectionNo": insp.InspectionNo, "InspectionType": insp.InspectionType, "TemplateName": templateName,
		"Result": resultLabel, "ResultCode": insp.Result, "DefectCount": insp.DefectCount,
		"InspectionDate": insp.InspectionDate.Format("2006-01-02 15:04:05"),
		"Remark":         insp.Remark, "Measurements": measurements,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05"),
	}
	return data, nil
}

// buildLayoutRenderContext 从检验单及其模板构建布局渲染上下文
func (s *Service) buildLayoutRenderContext(ctx context.Context, inspectionID model.ID) (*RenderContext, *model.QualityTemplate, error) {
	insp, err := s.quality.GetInspection(ctx, inspectionID, query.Scope{})
	if err != nil {
		return nil, nil, err
	}
	var measurements map[string]interface{}
	_ = json.Unmarshal(insp.Measurements, &measurements)
	resultLabel := map[string]string{"pass": "合格", "fail": "不合格", "pending": "待检"}[insp.Result]

	// 解析模板 Schema 字段
	var schemaFields []RenderSchemaField
	if insp.Template != nil {
		var schema struct {
			Fields []RenderSchemaField `json:"fields"`
		}
		_ = json.Unmarshal(insp.Template.SchemaDefinition, &schema)
		schemaFields = schema.Fields
	}

	renderCtx := &RenderContext{
		InspectionNo:   insp.InspectionNo,
		InspectionType: insp.InspectionType,
		InspectionDate: insp.InspectionDate.Format("2006-01-02 15:04:05"),
		Result:         insp.Result,
		ResultLabel:    resultLabel,
		TemplateName:   "",
		DefectCount:    insp.DefectCount,
		Measurements:   measurements,
		SchemaFields:   schemaFields,
		Remark:         insp.Remark,
		GeneratedAt:    time.Now().Format("2006-01-02 15:04:05"),
	}
	if insp.Template != nil {
		renderCtx.TemplateName = insp.Template.TemplateName
	}
	return renderCtx, insp.Template, nil
}

func (s *Service) buildQualityHTML(ctx context.Context, inspectionID model.ID) (string, error) {
	data, err := s.buildReportData(ctx, inspectionID)
	if err != nil {
		return "", err
	}

	// 优先级 1：检验模板的 HTML 模板（Go html/template 安全渲染）
	renderCtx, tpl, err := s.buildLayoutRenderContext(ctx, inspectionID)
	if err == nil && tpl != nil && tpl.HTMLTemplate != "" {
		// 使用 Go html/template 渲染（自动转义，防 XSS）
		rendered, renderErr := RenderHTMLTemplate(tpl.HTMLTemplate, data)
		if renderErr == nil && rendered != "" {
			return rendered, nil
		}
	}

	// 优先级 2：检验模板的布局配置（LayoutConfig 组件树渲染）
	if err == nil && tpl != nil && len(tpl.LayoutConfig) > 0 {
		layoutCfg, parseErr := ParseLayoutConfig(tpl.LayoutConfig)
		if parseErr == nil && layoutCfg != nil && len(layoutCfg.Components) > 0 {
			bodyHTML := RenderLayout(layoutCfg, renderCtx)
			if bodyHTML != "" {
				// 使用报告页面外壳包裹布局渲染结果
				badge := resultBadge(data["ResultCode"].(string), fmt.Sprint(data["Result"]))
				subtitle := fmt.Sprintf("单号 %s · 类型 %s", data["InspectionNo"], data["InspectionType"])
				return RenderReportPage(
					ReportTheme{Accent: "#165DFF", Title: "质量检验报告", DocTitle: fmt.Sprint(data["InspectionNo"]) + " 检验报告"},
					subtitle, badge, bodyHTML, fmt.Sprint(data["GeneratedAt"]),
				)
			}
		}
	}

	// 优先级 3：custom_templates（Go text/template）
	html, err := s.template.Render(ctx, "quality_report", data)
	if err != nil {
		// 优先级 4：内置默认报告
		html, err = buildQualityReportHTML(data)
	}
	return html, err
}

func (s *Service) PreviewQualityReport(ctx context.Context, inspectionID model.ID) (string, error) {
	return s.buildQualityHTML(ctx, inspectionID)
}

func (s *Service) GenerateQualityReport(ctx context.Context, inspectionID, userID model.ID) (*ReportResult, error) {
	data, err := s.buildReportData(ctx, inspectionID)
	if err != nil {
		return nil, err
	}
	html, err := s.buildQualityHTML(ctx, inspectionID)
	if err != nil {
		return nil, err
	}
	// 应用签章
	html, _ = s.appendSignatureToHTML(ctx, html, "quality_report")
	insp, _ := s.quality.GetInspection(ctx, inspectionID, query.Scope{})

	htmlDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
		OriginalName: fmt.Sprintf("%s-report.html", insp.InspectionNo),
		MimeType:     "text/html", EntityType: "quality_inspection", EntityID: inspectionID,
		Category: "generated_report", IsBackup: true, UserID: userID,
		Reader: strings.NewReader(html),
	})
	if err != nil {
		return nil, err
	}

	result := &ReportResult{
		HTML: html, FileID: htmlDoc.ID, FileNo: htmlDoc.DocumentFileNo,
		ReportURL: fmt.Sprintf("/api/v1/files/%s/download", htmlDoc.ID.String()),
	}

	// PDF：优先 Python 服务（支持中文），回退 Go 内置
	var pdfBytes []byte
	if s.ocr != nil {
		pdfBytes, _ = s.ocr.HTMLToPDF(html)
	}
	if len(pdfBytes) == 0 {
		pdfBytes, _ = BuildQualityPDF(data)
	}
	if len(pdfBytes) > 0 {
		pdfDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
			OriginalName: fmt.Sprintf("%s-report.pdf", insp.InspectionNo),
			MimeType:     "application/pdf", EntityType: "quality_inspection", EntityID: inspectionID,
			Category: "generated_report_pdf", IsBackup: true, UserID: userID,
			Reader: bytes.NewReader(pdfBytes),
		})
		if err == nil {
			result.PDFFileID = &pdfDoc.ID
			result.PDFReportURL = fmt.Sprintf("/api/v1/files/%s/download", pdfDoc.ID.String())
		}
	}

	if err := s.quality.MarkReportGenerated(ctx, inspectionID, result.ReportURL, result.PDFReportURL); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) attachPDF(ctx context.Context, result *ReportResult, html, pdfFileName, entityType string, entityID, userID model.ID, fallbackData map[string]interface{}) {
	if s.document == nil || result == nil {
		return
	}
	var pdfBytes []byte
	if s.ocr != nil {
		pdfBytes, _ = s.ocr.HTMLToPDF(html)
	}
	if len(pdfBytes) == 0 && fallbackData != nil {
		pdfBytes, _ = BuildGenericPDF(fallbackData)
	}
	if len(pdfBytes) == 0 {
		return
	}
	pdfDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
		OriginalName: pdfFileName,
		MimeType:     "application/pdf",
		EntityType:   entityType,
		EntityID:     entityID,
		Category:     "generated_report_pdf",
		IsBackup:     true,
		UserID:       userID,
		Reader:       bytes.NewReader(pdfBytes),
	})
	if err != nil {
		return
	}
	result.PDFFileID = &pdfDoc.ID
	result.PDFReportURL = fmt.Sprintf("/api/v1/files/%s/download", pdfDoc.ID.String())
}

func (s *Service) buildShipmentData(ctx context.Context, shipmentID model.ID) (map[string]interface{}, error) {
	var ship model.Shipment
	if err := s.db.WithContext(ctx).Preload("SalesOrder").Preload("SalesOrder.Customer").
		Preload("Tracks", func(db *gorm.DB) *gorm.DB { return db.Order("tracked_at ASC") }).
		First(&ship, "id = ?", shipmentID).Error; err != nil {
		return nil, err
	}
	customerName := ""
	salesOrderNo := ""
	if ship.SalesOrder != nil {
		salesOrderNo = ship.SalesOrder.SalesOrderNo
		if ship.SalesOrder.Customer != nil {
			customerName = ship.SalesOrder.Customer.Name
		}
	}
	statusLabel := map[string]string{
		"created": "已创建", "picking": "拣货中", "shipped": "已发货", "in_transit": "运输中",
		"delivered": "已送达", "received": "已签收", "closed": "已关闭", "exception": "异常", "cancelled": "已取消",
	}[ship.Status]
	trackStatus := map[string]string{
		"created": "已创建", "picking": "拣货中", "shipped": "已发货", "in_transit": "运输中",
		"delivered": "已送达", "received": "已签收", "closed": "已关闭", "exception": "异常", "cancelled": "已取消",
	}
	tracks := make([]map[string]interface{}, 0, len(ship.Tracks))
	for _, t := range ship.Tracks {
		label := trackStatus[t.Status]
		if label == "" {
			label = t.Status
		}
		tracks = append(tracks, map[string]interface{}{
			"Time": t.TrackedAt.Format("2006-01-02 15:04"), "Status": label,
			"Location": t.Location, "Description": t.Description,
		})
	}
	data := map[string]interface{}{
		"ShipmentNo": ship.ShipmentNo, "Carrier": ship.Carrier, "TrackingNo": ship.TrackingNo,
		"Status": statusLabel, "StatusCode": ship.Status, "CustomerName": customerName,
		"SalesOrderNo": salesOrderNo, "Tracks": tracks,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05"),
	}
	if ship.ShippingDate != nil {
		data["ShippingDate"] = ship.ShippingDate.Format("2006-01-02")
	}
	return data, nil
}

func (s *Service) PreviewShipmentReport(ctx context.Context, shipmentID model.ID) (string, error) {
	data, err := s.buildShipmentData(ctx, shipmentID)
	if err != nil {
		return "", err
	}
	html, err := s.template.Render(ctx, "shipment", data)
	if err != nil {
		html, err = buildShipmentReportHTML(data)
	}
	return html, err
}

func (s *Service) GenerateShipmentReport(ctx context.Context, shipmentID, userID model.ID) (*ReportResult, error) {
	html, err := s.PreviewShipmentReport(ctx, shipmentID)
	if err != nil {
		return nil, err
	}
	// 应用签章
	html, _ = s.appendSignatureToHTML(ctx, html, "shipment")
	var ship model.Shipment
	dberr.LogWarn("report find shipment for upload",
		s.db.WithContext(ctx).First(&ship, "id = ?", shipmentID).Error)
	htmlDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
		OriginalName: fmt.Sprintf("%s-shipment.html", ship.ShipmentNo),
		MimeType:     "text/html", EntityType: "shipment", EntityID: shipmentID,
		Category: "generated_report", IsBackup: true, UserID: userID,
		Reader: strings.NewReader(html),
	})
	if err != nil {
		return nil, err
	}
	result := &ReportResult{
		HTML: html, FileID: htmlDoc.ID, FileNo: htmlDoc.DocumentFileNo,
		ReportURL: fmt.Sprintf("/api/v1/files/%s/download", htmlDoc.ID.String()),
	}
	data, _ := s.buildShipmentData(ctx, shipmentID)
	s.attachPDF(ctx, result, html, fmt.Sprintf("%s-shipment.pdf", ship.ShipmentNo), "shipment", shipmentID, userID, data)
	return result, nil
}

func (s *Service) buildPurchaseOrderData(ctx context.Context, orderID model.ID) (map[string]interface{}, error) {
	var order model.PurchaseOrder
	if err := s.db.WithContext(ctx).Preload("Supplier").Preload("Items").Preload("Items.Material").
		First(&order, "id = ?", orderID).Error; err != nil {
		return nil, err
	}
	statusLabel := map[string]string{
		"draft": "草稿", "submitted": "已提交", "approved": "已审批", "shipped": "已发货",
		"received": "已收货", "closed": "已关闭", "rejected": "已驳回", "cancelled": "已取消",
	}[order.Status]
	supplierName := ""
	if order.Supplier != nil {
		supplierName = order.Supplier.Name
	}
	items := make([]map[string]interface{}, 0, len(order.Items))
	for _, item := range order.Items {
		matCode, matName := "", ""
		if item.Material != nil {
			matCode = item.Material.Code
			matName = item.Material.Name
		}
		items = append(items, map[string]interface{}{
			"MaterialCode": matCode, "MaterialName": matName,
			"Quantity": item.Quantity, "UnitPrice": item.UnitPrice,
			"Amount": item.Amount, "LotNo": item.LotNo,
		})
	}
	currency := order.Currency
	if currency == "" {
		currency = "CNY"
	}
	return map[string]interface{}{
		"OrderNo": order.PurchaseOrderNo, "SupplierName": supplierName, "Status": statusLabel,
		"TotalAmount": order.TotalAmount, "Currency": currency, "Items": items,
		"OrderDate": order.OrderDate.Format("2006-01-02"), "Remark": order.Remark,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *Service) PreviewPurchaseReport(ctx context.Context, orderID model.ID) (string, error) {
	data, err := s.buildPurchaseOrderData(ctx, orderID)
	if err != nil {
		return "", err
	}
	html, err := s.template.Render(ctx, "purchase_order", data)
	if err != nil {
		html, err = buildPurchaseReportHTML(data)
	}
	return html, err
}

func (s *Service) GeneratePurchaseReport(ctx context.Context, orderID, userID model.ID) (*ReportResult, error) {
	html, err := s.PreviewPurchaseReport(ctx, orderID)
	if err != nil {
		return nil, err
	}
	// 应用签章
	html, _ = s.appendSignatureToHTML(ctx, html, "purchase_order")
	var order model.PurchaseOrder
	dberr.LogWarn("report find purchase_order for upload",
		s.db.WithContext(ctx).First(&order, "id = ?", orderID).Error)
	htmlDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
		OriginalName: fmt.Sprintf("%s-purchase.html", order.PurchaseOrderNo),
		MimeType:     "text/html", EntityType: "purchase_order", EntityID: orderID,
		Category: "generated_report", IsBackup: true, UserID: userID,
		Reader: strings.NewReader(html),
	})
	if err != nil {
		return nil, err
	}
	result := &ReportResult{
		HTML: html, FileID: htmlDoc.ID, FileNo: htmlDoc.DocumentFileNo,
		ReportURL: fmt.Sprintf("/api/v1/files/%s/download", htmlDoc.ID.String()),
	}
	data, _ := s.buildPurchaseOrderData(ctx, orderID)
	s.attachPDF(ctx, result, html, fmt.Sprintf("%s-purchase.pdf", order.PurchaseOrderNo), "purchase_order", orderID, userID, data)
	return result, nil
}

func (s *Service) buildAcceptanceData(ctx context.Context, docID model.ID) (map[string]interface{}, error) {
	var doc model.FieldDocument
	if err := s.db.WithContext(ctx).First(&doc, "id = ? AND module_type = ?", docID, "acceptance").Error; err != nil {
		return nil, err
	}
	_ = doc.AfterFind(nil)
	statusLabel := map[string]string{
		"draft": "草稿", "submitted": "已提交", "confirmed": "已确认",
		"completed": "已完成", "cancelled": "已取消", "passed": "验收通过", "pending": "待验收",
	}[doc.Status]
	if statusLabel == "" {
		statusLabel = doc.Status
	}
	skipKeys := map[string]bool{
		"doc_no": true, "status": true, "remark": true, "correlation_id": true,
		"project_id": true, "batch_id": true, "module_type": true,
		"installation_checks": true, "function_tests": true,
		"image_quality_tests": true, "storage_tests": true,
	}
	extraFields := make([][2]string, 0, len(doc.Extra))
	labelMap := map[string]string{
		"signoff_by": "验收签字人", "acceptance_type": "验收类型", "acceptance_score": "验收得分",
		"go_live_date": "上线日期", "acceptance_standard": "验收标准", "vs_trial_run_hours": "试运行(h)",
		"pass_items": "合格项数", "total_items": "总项数",
	}
	for k, v := range doc.Extra {
		if skipKeys[k] || v == nil || fmt.Sprint(v) == "" {
			continue
		}
		label := labelMap[k]
		if label == "" {
			label = k
		}
		extraFields = append(extraFields, [2]string{label, fmt.Sprint(v)})
	}
	data := map[string]interface{}{
		"DocNo": doc.FieldDocNo, "Status": statusLabel, "Remark": doc.Remark,
		"ExtraFields": extraFields,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05"),
	}
	for k, v := range doc.Extra {
		data[k] = v
	}
	if doc.ProjectID != nil && !doc.ProjectID.IsEmpty() {
		var proj model.Project
		if err := s.db.WithContext(ctx).First(&proj, "id = ?", *doc.ProjectID).Error; err == nil {
			data["ProjectName"] = proj.Name
			data["ProjectCode"] = proj.Code
		}
	}
	if doc.BatchID != nil && !doc.BatchID.IsEmpty() {
		var batch model.GoodsBatch
		if err := s.db.WithContext(ctx).First(&batch, "id = ?", *doc.BatchID).Error; err == nil {
			data["ProductName"] = batch.MaterialName
			data["EquipmentName"] = batch.MaterialName
		}
	}
	enrichAcceptanceDLT283(data)
	return data, nil
}

func (s *Service) PreviewAcceptanceReport(ctx context.Context, docID model.ID) (string, error) {
	data, err := s.buildAcceptanceData(ctx, docID)
	if err != nil {
		return "", err
	}
	html, err := s.template.Render(ctx, "acceptance_report", data)
	if err != nil {
		html, err = buildAcceptanceReportHTML(data)
	}
	return html, err
}

func (s *Service) GenerateAcceptanceReport(ctx context.Context, docID, userID model.ID) (*ReportResult, error) {
	html, err := s.PreviewAcceptanceReport(ctx, docID)
	if err != nil {
		return nil, err
	}
	// 应用签章
	html, _ = s.appendSignatureToHTML(ctx, html, "acceptance_report")
	var doc model.FieldDocument
	dberr.LogWarn("report find field_doc for upload",
		s.db.WithContext(ctx).First(&doc, "id = ?", docID).Error)
	htmlDoc, err := s.document.Upload(ctx, docsvc.UploadInput{
		OriginalName: fmt.Sprintf("%s-acceptance.html", doc.FieldDocNo),
		MimeType:     "text/html", EntityType: "acceptance_report", EntityID: docID,
		Category: "generated_report", IsBackup: true, UserID: userID,
		Reader: strings.NewReader(html),
	})
	if err != nil {
		return nil, err
	}
	result := &ReportResult{
		HTML: html, FileID: htmlDoc.ID, FileNo: htmlDoc.DocumentFileNo,
		ReportURL: fmt.Sprintf("/api/v1/files/%s/download", htmlDoc.ID.String()),
	}
	data, _ := s.buildAcceptanceData(ctx, docID)
	s.attachPDF(ctx, result, html, fmt.Sprintf("%s-acceptance.pdf", doc.FieldDocNo), "acceptance_report", docID, userID, data)
	return result, nil
}

// ========== 签章辅助方法 ==========

// isSignatureEnabled 检查签章功能是否启用
// BuildInspectionFile 按指定 format（pdf/docx/xlsx/html）输出报告文件字节。
// 可选 overrides: css_override / js_override / layout_override（layout_override 将优先使用自定义布局组件树）
func (s *Service) BuildInspectionFile(ctx context.Context, inspectionID model.ID, format string, overrides map[string]interface{}) ([]byte, string, error) {
	if format == "" {
		format = "html"
	}
	format = strings.ToLower(format)
	html, err := s.buildInspectionHTMLWithOverrides(ctx, inspectionID, overrides)
	if err != nil {
		return nil, "", err
	}
	if format == "html" {
		return []byte(html), MIMEByFormat("html"), nil
	}
	bytes, err := BuildReportBytes(html, format)
	if err != nil {
		// 兜底：返回 HTML
		return []byte(html), MIMEByFormat("html"), nil
	}
	return bytes, MIMEByFormat(format), nil
}

// buildInspectionHTMLWithOverrides 使用 overrides 生成完整 HTML
func (s *Service) buildInspectionHTMLWithOverrides(ctx context.Context, inspectionID model.ID, overrides map[string]interface{}) (string, error) {
	data, err := s.buildReportData(ctx, inspectionID)
	if err != nil {
		return "", err
	}
	renderCtx, tpl, err := s.buildLayoutRenderContext(ctx, inspectionID)
	if err != nil {
		return "", err
	}
	// 注入主题信息
	if tpl != nil {
		renderCtx.ThemeColor = defaultStr(tpl.ThemeColor, "#165DFF")
		renderCtx.BrandName = tpl.BrandName
		renderCtx.LogoDataURL = tpl.LogoDataURL
	}

	// 1. 如果 overrides 中有 layout_override，则优先使用它渲染
	var bodyHTML string
	if overrides != nil {
		if layoutOverride, ok := overrides["layout_override"]; ok && layoutOverride != nil {
			var jsonBytes []byte
			switch v := layoutOverride.(type) {
			case string:
				jsonBytes = []byte(v)
			default:
				jsonBytes, _ = json.Marshal(layoutOverride)
			}
			if len(jsonBytes) > 0 {
				cfg, parseErr := ParseLayoutConfig(jsonBytes)
				if parseErr == nil && cfg != nil {
					bodyHTML = RenderLayout(cfg, renderCtx)
				}
			}
		}
	}
	// 2. 使用模板的 HTMLTemplate
	if bodyHTML == "" && tpl != nil && tpl.HTMLTemplate != "" {
		bodyHTML, _ = RenderHTMLTemplate(tpl.HTMLTemplate, data)
	}
	// 3. 使用模板的 LayoutConfig
	if bodyHTML == "" && tpl != nil && len(tpl.LayoutConfig) > 0 {
		cfg, parseErr := ParseLayoutConfig(tpl.LayoutConfig)
		if parseErr == nil && cfg != nil {
			bodyHTML = RenderLayout(cfg, renderCtx)
		}
	}
	// 4. 回退到 custom_templates
	if bodyHTML == "" {
		bodyHTML, _ = s.template.Render(ctx, "quality_report", data)
	}
	// 5. 最后兜底
	if bodyHTML == "" {
		bodyHTML, _ = buildQualityReportHTML(data)
	}

	// 应用签章（可选，失败不阻塞）
	bodyHTML, _ = s.appendSignatureToHTML(ctx, bodyHTML, "quality_report")

	// 构建完整页面：额外样式注入
	cssOverride := ""
	jsOverride := ""
	if overrides != nil {
		if v, ok := overrides["css_override"].(string); ok {
			cssOverride = v
		}
		if v, ok := overrides["js_override"].(string); ok {
			jsOverride = v
		}
	}
	accent := renderCtx.ThemeColor
	if accent == "" {
		accent = "#165DFF"
	}
	title := "质量检验报告"
	if tpl != nil && tpl.TemplateName != "" {
		title = tpl.TemplateName
	}
	// 组装完整 HTML 页面
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<title>")
	sb.WriteString(html.EscapeString(title))
	sb.WriteString("</title>\n<style>\n")
	sb.WriteString(GetReportThemeCSS(renderCtx))
	if cssOverride != "" {
		sb.WriteString("\n/* user css override */\n")
		sb.WriteString(sanitizeStyleContent(cssOverride))
	}
	sb.WriteString("\n</style>\n")
	// inject brand logo / name to header 视觉提示
	brandHeader := ""
	if renderCtx.BrandName != "" || renderCtx.LogoDataURL != "" {
		var inner strings.Builder
		inner.WriteString("<div class=\"brand-header\" style=\"display:flex;align-items:center;gap:8px;margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid #e5e6eb;\">")
		if renderCtx.LogoDataURL != "" {
			inner.WriteString(fmt.Sprintf(`<img src="%s" alt="logo" style="height:32px;" />`, html.EscapeString(renderCtx.LogoDataURL)))
		}
		if renderCtx.BrandName != "" {
			inner.WriteString(fmt.Sprintf(`<span style="font-weight:700;color:%s;">%s</span>`, html.EscapeString(accent), html.EscapeString(renderCtx.BrandName)))
		}
		inner.WriteString("</div>")
		brandHeader = inner.String()
	}
	sb.WriteString("</head>\n<body>\n<div class=\"quality-report\" style=\"max-width:900px;margin:0 auto;padding:24px;font-family:-apple-system,BlinkMacSystemFont,Segoe UI,Roboto,PingFang SC,Microsoft YaHei,sans-serif;color:#1d2129;\">\n")
	sb.WriteString(brandHeader)
	sb.WriteString(bodyHTML)
	sb.WriteString("\n</div>\n")
	if jsOverride != "" {
		sb.WriteString("\n<script>\n// user js override\n")
		sb.WriteString(jsOverride)
		sb.WriteString("\n</script>\n")
	}
	sb.WriteString("</body>\n</html>")
	return sb.String(), nil
}

func defaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func (s *Service) isSignatureEnabled(ctx context.Context) bool {
	if s.settings == nil {
		return false
	}
	items, err := s.settings.List(ctx)
	if err != nil {
		return false
	}
	for _, item := range items {
		if item.SettingKey == "signature.enabled" {
			return item.SettingValue == "true"
		}
	}
	return false
}

// appendSignatureToHTML 将签章HTML附加到报告HTML
func (s *Service) appendSignatureToHTML(ctx context.Context, html, entityType string) (string, error) {
	if !s.isSignatureEnabled(ctx) || s.signature == nil {
		return html, nil
	}

	// 获取签章位置配置
	positions, err := s.signature.ListPositions(ctx, entityType)
	if err != nil {
		return html, nil
	}

	var signaturesHTML bytes.Buffer
	for _, pos := range positions {
		if !pos.IsEnabled {
			continue
		}
		if pos.SealID != nil {
			seal, err := s.signature.GetSeal(ctx, *pos.SealID)
			if err == nil && seal != nil {
				signaturesHTML.WriteString(s.signature.BuildSealHTML(seal))
			}
		}
		if pos.SignatureID != nil {
			sig, err := s.signature.GetSignature(ctx, *pos.SignatureID)
			if err == nil && sig != nil {
				signaturesHTML.WriteString(s.signature.BuildSignatureHTML(sig))
			}
		}
	}

	if signaturesHTML.Len() == 0 {
		return html, nil
	}

	// 插入签章HTML到body结束标签前
	sigHTML := signaturesHTML.String()
	if strings.Contains(html, "</body>") {
		return strings.Replace(html, "</body>", sigHTML+"</body>", 1), nil
	}
	return html + sigHTML, nil
}

// ApplySignatureToReport 对报告应用签章
func (s *Service) ApplySignatureToReport(ctx context.Context, html, entityType string) (string, error) {
	return s.appendSignatureToHTML(ctx, html, entityType)
}

