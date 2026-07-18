package finance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// 勾选认证状态常量（依据增值税发票综合服务平台流程）
const (
	CertStatusPending  = "pending"  // 待勾选
	CertStatusSelected = "selected" // 已勾选
	CertStatusCertified = "certified" // 已认证
	CertStatusRevoked  = "revoked"  // 已撤销
)

// 认证结果
const (
	CertifyResultSuccess = "success"
	CertifyResultFailed  = "failed"
	CertifyResultExpired = "expired"
)

// OCR 状态
const (
	OCRStatusPending   = "pending"
	OCRStatusProcessing = "processing"
	OCRStatusCompleted = "completed"
	OCRStatusFailed    = "failed"
)

// 进项发票勾选认证 360 日抵扣期限（依据国家税务总局公告2019年第33号）
const DeductionDeadlineDays = 360

// ========== 进项收票 ==========

// ReceivePurchaseInvoiceInput 进项收票输入
type ReceivePurchaseInvoiceInput struct {
	InvoiceNo     string  // 发票号码（数电票为20位）
	InvoiceKind   string  // digital_normal|digital_special|paper_special
	SellerName    string  // 销售方名称（即供应商）
	SellerTaxNo   string  // 销售方统一社会信用代码
	BuyerName     string  // 购买方名称（即本公司）
	BuyerTaxNo    string  // 购买方统一社会信用代码
	TotalAmount   float64 // 价税合计
	TaxAmount     float64 // 税额
	AmountExclTax float64 // 不含税金额
	IssueDate     *time.Time // 开票日期
	Currency      string  // 币种
	UserID        model.ID
	SupplierID    *model.ID // 关联供应商
	PurchaseOrderID *model.ID // 关联采购订单（集成点：进项发票→采购订单）
}

// ReceivePurchaseInvoice 进项收票：创建一张方向为 purchase 的发票。
// 依据《发票管理办法》，企业收到供应商发票后应登记入账并进行勾选认证。
func (s *Service) ReceivePurchaseInvoice(ctx context.Context, in ReceivePurchaseInvoiceInput) (*model.Invoice, error) {
	if in.InvoiceNo == "" {
		return nil, errors.New("发票号码不能为空")
	}
	if in.SellerName == "" {
		return nil, errors.New("销售方名称不能为空")
	}

	// 检查发票号是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("invoice_no = ?", in.InvoiceNo).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("发票号 %s 已存在", in.InvoiceNo)
	}

	currency := in.Currency
	if currency == "" {
		currency = "CNY"
	}

	// 关联采购订单：若提供了 PurchaseOrderID 则写入 ReferenceID
	referenceType := "purchase"
	referenceID := model.ID("")
	if in.PurchaseOrderID != nil && !in.PurchaseOrderID.IsEmpty() {
		referenceID = *in.PurchaseOrderID
	}

	inv := model.Invoice{
		ID:               model.NewUUID(),
		InvoiceNo:        in.InvoiceNo,
		InvoiceType:      "purchase",
		InvoiceKind:      in.InvoiceKind,
		InvoiceDirection: InvoiceDirectionPurchase,
		BuyerName:        in.BuyerName,
		BuyerTaxNo:       in.BuyerTaxNo,
		SellerName:       in.SellerName,
		SellerTaxNo:      in.SellerTaxNo,
		TotalAmount:      in.TotalAmount,
		TaxAmount:        in.TaxAmount,
		AmountExclTax:    in.AmountExclTax,
		Currency:         currency,
		Status:           InvoiceStatusIssued, // 进项发票收到时即为已开具状态
		IssueDate:        in.IssueDate,
		VerifyStatus:     VerifyStatusUnverified,
		ReferenceType:    referenceType,
		ReferenceID:      referenceID,
		CreatedBy:        &in.UserID,
	}
	if in.InvoiceKind == "" {
		inv.InvoiceKind = InvoiceKindDigitalNormal
	}

	if err := s.db.WithContext(ctx).Create(&inv).Error; err != nil {
		return nil, err
	}

	// 自动创建待勾选认证记录
	certNo, err := docno.Certification(ctx, s.db)
	if err != nil {
		return nil, err
	}
	cert := model.InvoiceCertification{
		ID:           model.NewUUID(),
		InvoiceID:    inv.ID,
		CertNo:       certNo,
		SelectStatus: CertStatusPending,
	}
	if err := s.db.WithContext(ctx).Create(&cert).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "PURCHASE_INVOICE_RECEIVED",
		AggregateType: "invoice",
		AggregateID:   inv.ID,
		UserID:        &in.UserID,
		EventData:     inv,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetInvoiceDetail(ctx, inv.ID)
}

// ListPurchaseInvoices 列出进项发票（支持分页）。
func (s *Service) ListPurchaseInvoices(ctx context.Context, q PurchaseInvoiceQuery) (*query.Result[model.Invoice], error) {
	query.NormalizePage(&q.Page)
	dbq := s.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("invoice_direction = ?", InvoiceDirectionPurchase).
		Preload("Customer")

	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.VerifyStatus != "" {
		dbq = dbq.Where("verify_status = ?", q.VerifyStatus)
	}
	if q.SellerName != "" {
		dbq = dbq.Where("seller_name LIKE ?", "%"+q.SellerName+"%")
	}
	if q.Period != "" {
		dbq = dbq.Where("period = ?", q.Period)
	}
	dbq = query.ApplyScope(dbq, q.Scope)

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Invoice
	offset := (q.Page.Page - 1) * q.Page.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.Page.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Invoice]{Items: items, Total: total, Page: q.Page.Page, PageSize: q.Page.PageSize}, nil
}

// PurchaseInvoiceQuery 进项发票查询
type PurchaseInvoiceQuery struct {
	Page         query.Page
	Status       string
	VerifyStatus string
	SellerName   string
	Period       string
	Scope        query.Scope
}

// ========== OCR 识别 ==========

// OCRInvoiceInput 发票 OCR 输入
type OCRInvoiceInput struct {
	FileName string
	MimeType string
	Reader   io.Reader
	UserID   model.ID
}

// OCRInvoice 对上传的发票文件进行 OCR 识别，自动创建进项发票。
// 依据数电票规范，OFD/PDF/XML 文件包含结构化票面信息。
func (s *Service) OCRInvoice(ctx context.Context, in OCRInvoiceInput) (*model.InvoiceOCRResult, error) {
	if s.ocrSvc == nil {
		return nil, errors.New("OCR 服务未配置")
	}

	// 调用 OCR 服务
	result, err := s.ocrSvc.ExtractReader(in.FileName, in.MimeType, in.Reader)
	if err != nil {
		return nil, fmt.Errorf("OCR 识别失败: %w", err)
	}

	// 解析 OCR 结果为发票字段
	parsed := parseInvoiceFromOCR(result)

	// 创建进项发票
	inv, err := s.ReceivePurchaseInvoice(ctx, ReceivePurchaseInvoiceInput{
		InvoiceNo:    parsed.InvoiceNo,
		InvoiceKind:  parsed.InvoiceKind,
		SellerName:   parsed.SellerName,
		SellerTaxNo:  parsed.SellerTaxNo,
		BuyerName:    parsed.BuyerName,
		BuyerTaxNo:   parsed.BuyerTaxNo,
		TotalAmount:  parsed.TotalAmount,
		TaxAmount:    parsed.TaxAmount,
		AmountExclTax: parsed.AmountExclTax,
		IssueDate:    parsed.IssueDate,
		UserID:       in.UserID,
	})
	if err != nil {
		return nil, err
	}

	// 保存 OCR 结果
	now := time.Now()
	structuredJSON, _ := json.Marshal(parsed)
	ocrResult := model.InvoiceOCRResult{
		ID:             model.NewUUID(),
		InvoiceID:      inv.ID,
		OCRSource:      result.SourceFormat,
		RawText:        result.RawText,
		StructuredData: string(structuredJSON),
		Confidence:     result.Confidence,
		OCRStatus:      OCRStatusCompleted,
		ProcessedAt:    &now,
	}
	if err := s.db.WithContext(ctx).Create(&ocrResult).Error; err != nil {
		return nil, err
	}

	return &ocrResult, nil
}

// SetOCRSpecService 注入 OCR 服务（避免循环依赖）
func (s *Service) SetOCRSpecService(ocrSvc *ocr.Service) {
	s.ocrSvc = ocrSvc
}

// parsedInvoice OCR 解析后的发票字段
type parsedInvoice struct {
	InvoiceNo     string
	InvoiceKind   string
	BuyerName     string
	BuyerTaxNo    string
	SellerName    string
	SellerTaxNo   string
	TotalAmount   float64
	TaxAmount     float64
	AmountExclTax float64
	IssueDate     *time.Time
}

// parseInvoiceFromOCR 从 OCR 结果中解析发票字段。
// 数电票 OCR 通常返回 LayoutHints（标签-值对）或 RawText。
func parseInvoiceFromOCR(result *ocr.ExtractResult) parsedInvoice {
	var p parsedInvoice

	// 优先从 LayoutHints 解析（结构化标签-值对）
	hints := make(map[string]string)
	for _, h := range result.LayoutHints {
		key := strings.TrimSpace(h.Label)
		val := strings.TrimSpace(h.Value)
		if key != "" && val != "" {
			hints[normalizeLabel(key)] = val
		}
	}

	// 从 hints 中提取字段
	p.InvoiceNo = firstNonEmpty(hints["发票号码"], hints["发票号"], hints["数电票号码"])
	p.BuyerName = firstNonEmpty(hints["购买方名称"], hints["购方名称"], hints["买方"])
	p.BuyerTaxNo = firstNonEmpty(hints["购买方税号"], hints["购方税号"], hints["购买方统一社会信用代码"])
	p.SellerName = firstNonEmpty(hints["销售方名称"], hints["销方名称"], hints["卖方"])
	p.SellerTaxNo = firstNonEmpty(hints["销售方税号"], hints["销方税号"], hints["销售方统一社会信用代码"])
	p.TotalAmount = parseAmount(firstNonEmpty(hints["价税合计"], hints["合计金额"], hints["总金额"]))
	p.TaxAmount = parseAmount(firstNonEmpty(hints["税额"], hints["税金"]))
	p.AmountExclTax = parseAmount(firstNonEmpty(hints["不含税金额"], hints["金额"], hints["合计金额不含税"]))

	// 解析开票日期
	if dateStr := firstNonEmpty(hints["开票日期"], hints["日期"]); dateStr != "" {
		if t, err := parseDate(dateStr); err == nil {
			p.IssueDate = &t
		}
	}

	// 判断发票种类
	if strings.Contains(result.RawText, "增值税专用发票") || strings.Contains(result.RawText, "专用发票") {
		p.InvoiceKind = InvoiceKindDigitalSpecial
	} else {
		p.InvoiceKind = InvoiceKindDigitalNormal
	}

	// 如果 LayoutHints 没有提取到，尝试从 RawText 用正则解析
	if p.InvoiceNo == "" {
		p.InvoiceNo = extractByRegex(result.RawText, `发票号码[：:]\s*(\d{20})`)
	}
	if p.TotalAmount == 0 {
		p.TotalAmount = parseAmount(extractByRegex(result.RawText, `价税合计[（(]小写[）)][：:]\s*¥?([\d,]+\.?\d*)`))
	}
	if p.TaxAmount == 0 {
		p.TaxAmount = parseAmount(extractByRegex(result.RawText, `税\s*额[：:]\s*¥?([\d,]+\.?\d*)`))
	}

	// 如果不含税金额为0但有总额和税额，反算
	if p.AmountExclTax == 0 && p.TotalAmount > 0 && p.TaxAmount > 0 {
		p.AmountExclTax = round2(p.TotalAmount - p.TaxAmount)
	}

	return p
}

func normalizeLabel(label string) string {
	label = strings.ReplaceAll(label, " ", "")
	label = strings.ReplaceAll(label, "：", ":")
	return label
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func parseAmount(s string) float64 {
	if s == "" {
		return 0
	}
	s = strings.ReplaceAll(s, "¥", "")
	s = strings.ReplaceAll(s, "￥", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return round2(v)
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02",
		"2006/01/02",
		"2006年01月02日",
		"20060102",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("无法解析日期")
}

func extractByRegex(text, pattern string) string {
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// ========== 勾选认证 ==========

// SelectForCertification 勾选进项发票（待勾选 → 已勾选）。
// 依据增值税发票综合服务平台流程，勾选后可在所属期内进行认证抵扣。
// 依据国家税务总局公告2019年第33号，进项发票自开票之日起 360 日内可抵扣。
func (s *Service) SelectForCertification(ctx context.Context, invoiceID model.ID, userID model.ID) (*model.InvoiceCertification, error) {
	var cert model.InvoiceCertification
	err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).First(&cert).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("未找到该发票的认证记录")
		}
		return nil, err
	}

	if cert.SelectStatus != CertStatusPending {
		return nil, fmt.Errorf("仅待勾选状态可勾选，当前：%s", cert.SelectStatus)
	}

	// 360 日抵扣期限校验：自开票之日起超过 360 日的发票不可勾选抵扣
	inv, err := s.GetInvoice(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if inv.IssueDate != nil {
		deadline := inv.IssueDate.AddDate(0, 0, DeductionDeadlineDays)
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("该发票开票日期为 %s，已超过 %d 日抵扣期限（截止日 %s），不可勾选抵扣",
				inv.IssueDate.Format("2006-01-02"), DeductionDeadlineDays, deadline.Format("2006-01-02"))
		}
	}

	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&cert).Updates(map[string]interface{}{
		"select_status": CertStatusSelected,
		"selected_at":   now,
		"selected_by":   userID,
	}).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "INVOICE_SELECTED_FOR_CERT",
		AggregateType: "invoice_certification",
		AggregateID:   cert.ID,
		UserID:        &userID,
		EventData:     cert,
	})
	s.invalidateFinanceCache(ctx)
	return &cert, nil
}

// CertifyInvoiceInput 认证输入
type CertifyInvoiceInput struct {
	InvoiceID       model.ID
	CertifyPeriod   string // 认证所属期间 YYYY-MM
	PlatformSerial  string // 平台流水号
	PlatformResponse string // 平台返回 JSON
	UserID          model.ID
}

// CertifyInvoice 认证已勾选的进项发票（已勾选 → 已认证）。
// 认证成功后，进项税额可用于增值税申报抵扣。
func (s *Service) CertifyInvoice(ctx context.Context, in CertifyInvoiceInput) (*model.InvoiceCertification, error) {
	var cert model.InvoiceCertification
	err := s.db.WithContext(ctx).Where("invoice_id = ?", in.InvoiceID).First(&cert).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("未找到该发票的认证记录")
		}
		return nil, err
	}

	if cert.SelectStatus != CertStatusSelected {
		return nil, fmt.Errorf("仅已勾选状态可认证，当前：%s", cert.SelectStatus)
	}

	// 获取发票以取得可抵扣税额
	inv, err := s.GetInvoice(ctx, in.InvoiceID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"select_status":      CertStatusCertified,
		"certify_period":     in.CertifyPeriod,
		"certified_at":       now,
		"certified_by":       in.UserID,
		"certify_result":     CertifyResultSuccess,
		"deductible_amount":  inv.TaxAmount,
		"platform_serial":    in.PlatformSerial,
		"platform_response":  in.PlatformResponse,
	}

	if err := s.db.WithContext(ctx).Model(&cert).Updates(updates).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "INVOICE_CERTIFIED",
		AggregateType: "invoice_certification",
		AggregateID:   cert.ID,
		UserID:        &in.UserID,
		EventData:     updates,
	})
	s.invalidateFinanceCache(ctx)

	// 重新查询返回
	s.db.WithContext(ctx).Where("invoice_id = ?", in.InvoiceID).First(&cert)
	return &cert, nil
}

// RevokeCertification 撤销勾选（已勾选 → 已撤销）。
// 已认证的发票在申报前可撤销。
func (s *Service) RevokeCertification(ctx context.Context, invoiceID model.ID, userID model.ID, reason string) (*model.InvoiceCertification, error) {
	var cert model.InvoiceCertification
	err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).First(&cert).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("未找到该发票的认证记录")
		}
		return nil, err
	}

	if cert.SelectStatus != CertStatusSelected && cert.SelectStatus != CertStatusCertified {
		return nil, fmt.Errorf("当前状态不可撤销：%s", cert.SelectStatus)
	}

	if err := s.db.WithContext(ctx).Model(&cert).Updates(map[string]interface{}{
		"select_status":  CertStatusRevoked,
		"certify_remark": reason,
	}).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "INVOICE_CERT_REVOKED",
		AggregateType: "invoice_certification",
		AggregateID:   cert.ID,
		UserID:        &userID,
		EventData:     cert,
	})
	s.invalidateFinanceCache(ctx)
	return &cert, nil
}

// ListCertifications 列出勾选认证记录。
func (s *Service) ListCertifications(ctx context.Context, status string, period string) ([]model.InvoiceCertification, error) {
	dbq := s.db.WithContext(ctx).Model(&model.InvoiceCertification{})
	if status != "" {
		dbq = dbq.Where("select_status = ?", status)
	}
	if period != "" {
		dbq = dbq.Where("certify_period = ?", period)
	}
	var items []model.InvoiceCertification
	if err := dbq.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// GetCertification 获取发票的认证记录。
func (s *Service) GetCertification(ctx context.Context, invoiceID model.ID) (*model.InvoiceCertification, error) {
	var cert model.InvoiceCertification
	err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).First(&cert).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &cert, nil
}

// ListOCRResults 列出发票 OCR 识别结果。
func (s *Service) ListOCRResults(ctx context.Context, invoiceID model.ID) ([]model.InvoiceOCRResult, error) {
	var items []model.InvoiceOCRResult
	if err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).
		Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// 认证统计
type CertificationStats struct {
	TotalInvoices    int64   `json:"total_invoices"`
	PendingCount     int64   `json:"pending_count"`
	SelectedCount    int64   `json:"selected_count"`
	CertifiedCount   int64   `json:"certified_count"`
	RevokedCount     int64   `json:"revoked_count"`
	TotalDeductible  float64 `json:"total_deductible"`
}

// GetCertificationStats 获取勾选认证统计（按期间）。
func (s *Service) GetCertificationStats(ctx context.Context, period string) (*CertificationStats, error) {
	var stats CertificationStats

	// 统计进项发票总数
	s.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("invoice_direction = ?", InvoiceDirectionPurchase).
		Count(&stats.TotalInvoices)

	// 按状态统计认证记录
	// 注意：GORM 的 Where 是链式调用，会累积条件，必须为每个状态使用独立的新会话
	baseQuery := func() *gorm.DB {
		dbq := s.db.WithContext(ctx).Model(&model.InvoiceCertification{})
		if period != "" {
			dbq = dbq.Where("certify_period = ?", period)
		}
		return dbq
	}
	baseQuery().Where("select_status = ?", CertStatusPending).Count(&stats.PendingCount)
	baseQuery().Where("select_status = ?", CertStatusSelected).Count(&stats.SelectedCount)
	baseQuery().Where("select_status = ?", CertStatusCertified).Count(&stats.CertifiedCount)
	baseQuery().Where("select_status = ?", CertStatusRevoked).Count(&stats.RevokedCount)

	// 统计可抵扣税额
	deductQuery := s.db.WithContext(ctx).Model(&model.InvoiceCertification{}).
		Where("select_status = ?", CertStatusCertified)
	if period != "" {
		deductQuery = deductQuery.Where("certify_period = ?", period)
	}
	deductQuery.Select("COALESCE(SUM(deductible_amount), 0)").Scan(&stats.TotalDeductible)

	return &stats, nil
}
