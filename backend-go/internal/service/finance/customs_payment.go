package finance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// 海关缴款书抵扣状态
const (
	CustomsDeductiblePending  = "pending"
	CustomsDeductibleSelected = "selected"
	CustomsDeductibleCertified = "certified"
	CustomsDeductibleRevoked  = "revoked"
)

// ========== 外币/进口发票 ==========

// ForeignInvoiceInput 外币发票输入
type ForeignInvoiceInput struct {
	InvoiceNo       string  // 外币发票号码
	InvoiceKind     string  // foreign_commercial|foreign_proforma
	SellerName      string  // 销售方（外国供应商）
	SellerCountry   string  // 销售方国家
	BuyerName       string  // 购买方（本公司）
	OriginalAmount  float64 // 原始币种金额
	OriginalCurrency string  // 原始币种 USD/EUR/JPY...
	ExchangeRate    float64 // 折算汇率（原始币种→CNY）
	IssueDate       *time.Time
	UserID          model.ID
	Remark          string
}

// CreateForeignInvoice 创建外币发票。
// 依据《外汇管理条例》及《进出口税收管理办法》，外币发票需记录原始币种与折算汇率。
// 折算后的人民币金额 = 原始金额 × 汇率
func (s *Service) CreateForeignInvoice(ctx context.Context, in ForeignInvoiceInput) (*model.Invoice, error) {
	if in.InvoiceNo == "" {
		return nil, errors.New("发票号码不能为空")
	}
	if in.OriginalCurrency == "" {
		return nil, errors.New("原始币种不能为空")
	}
	if in.OriginalCurrency == "CNY" {
		return nil, errors.New("外币发票不应使用 CNY，请使用进项收票功能")
	}
	if in.ExchangeRate <= 0 {
		return nil, errors.New("折算汇率必须大于 0")
	}

	// 计算人民币金额
	cnyAmount := round2(in.OriginalAmount * in.ExchangeRate)

	inv := model.Invoice{
		ID:              model.ID(idgen.InvoiceID()),
		InvoiceNo:       in.InvoiceNo,
		InvoiceType:     "purchase",
		InvoiceKind:     in.InvoiceKind,
		InvoiceDirection: InvoiceDirectionPurchase,
		SellerName:      in.SellerName,
		BuyerName:       in.BuyerName,
		TotalAmount:     cnyAmount,
		AmountExclTax:   cnyAmount, // 外币发票通常不含税
		Currency:        in.OriginalCurrency,
		ExchangeRate:    in.ExchangeRate,
		Status:          InvoiceStatusIssued,
		IssueDate:       in.IssueDate,
		VerifyStatus:    VerifyStatusUnverified,
		ReferenceType:   "foreign_purchase",
		ReferenceID:     model.ID(""),
		CreatedBy:       &in.UserID,
	}
	if inv.InvoiceKind == "" {
		inv.InvoiceKind = InvoiceKindForeignCommercial
	}

	if err := s.db.WithContext(ctx).Create(&inv).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "FOREIGN_INVOICE_CREATED",
		AggregateType: "invoice",
		AggregateID:   inv.ID,
		UserID:        &in.UserID,
		EventData:     inv,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetInvoiceDetail(ctx, inv.ID)
}

// ========== 海关缴款书 ==========

// CustomsPaymentInput 海关缴款书输入
type CustomsPaymentInput struct {
	PaymentNo            string  // 海关缴款书号码
	CustomsDeclarationNo string  // 报关单编号
	IssueDate            *time.Time // 填发日期
	ImportPort           string  // 进口口岸
	CustomsCode          string  // 海关代码
	GoodsName            string  // 货物名称
	GoodsCode            string  // HS编码
	OriginCountry        string  // 原产国
	DutiableValue        float64 // 完税价格（人民币）
	OriginalCurrency     string  // 原始币种
	OriginalAmount       float64 // 原始币种金额
	ExchangeRate         float64 // 折算汇率
	CustomsDuty          float64 // 关税税额
	ImportVAT            float64 // 进口环节增值税
	ImportConsumptionTax float64 // 进口环节消费税
	UserID               model.ID
}

// CreateCustomsPayment 创建海关缴款书。
// 依据《海关进口环节增值税管理办法》，进口货物凭海关缴款书抵扣进项增值税。
// 同时创建一张 invoice_kind=customs_vat 的进项发票关联。
func (s *Service) CreateCustomsPayment(ctx context.Context, in CustomsPaymentInput) (*model.CustomsPaymentCertificate, error) {
	if in.PaymentNo == "" {
		return nil, errors.New("海关缴款书号码不能为空")
	}
	if in.ImportVAT <= 0 {
		return nil, errors.New("进口环节增值税额必须大于 0")
	}

	// 检查缴款书号码是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).
		Where("payment_no = ?", in.PaymentNo).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("海关缴款书 %s 已存在", in.PaymentNo)
	}

	// 创建关联发票（invoice_kind=customs_vat）
	totalAmount := round2(in.DutiableValue + in.CustomsDuty + in.ImportVAT + in.ImportConsumptionTax)
	inv := model.Invoice{
		ID:               model.ID(idgen.InvoiceID()),
		InvoiceNo:        in.PaymentNo, // 海关缴款书号码作为发票号
		InvoiceType:      "purchase",
		InvoiceKind:      InvoiceKindCustomsVAT,
		InvoiceDirection: InvoiceDirectionPurchase,
		SellerName:       in.ImportPort + " 海关",
		BuyerName:        "本公司",
		TotalAmount:      totalAmount,
		TaxAmount:        in.ImportVAT,
		AmountExclTax:    round2(totalAmount - in.ImportVAT),
		Currency:         "CNY",
		Status:           InvoiceStatusIssued,
		IssueDate:        in.IssueDate,
		VerifyStatus:     VerifyStatusUnverified,
		ReferenceType:    "customs_payment",
		ReferenceID:      model.ID(""),
		CreatedBy:        &in.UserID,
	}

	cert := model.CustomsPaymentCertificate{
		ID:                   model.ID(idgen.CustomsPaymentID()),
		InvoiceID:            inv.ID,
		PaymentNo:            in.PaymentNo,
		CustomsDeclarationNo: in.CustomsDeclarationNo,
		IssueDate:            in.IssueDate,
		ImportPort:           in.ImportPort,
		CustomsCode:          in.CustomsCode,
		GoodsName:            in.GoodsName,
		GoodsCode:            in.GoodsCode,
		OriginCountry:        in.OriginCountry,
		DutiableValue:        in.DutiableValue,
		OriginalCurrency:     in.OriginalCurrency,
		OriginalAmount:       in.OriginalAmount,
		ExchangeRate:         in.ExchangeRate,
		CustomsDuty:          in.CustomsDuty,
		ImportVAT:            in.ImportVAT,
		ImportConsumptionTax: in.ImportConsumptionTax,
		DeductibleStatus:     CustomsDeductiblePending,
		CreatedBy:            &in.UserID,
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&inv).Error; err != nil {
			return err
		}
		return tx.Create(&cert).Error
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CUSTOMS_PAYMENT_CREATED",
		AggregateType: "customs_payment",
		AggregateID:   cert.ID,
		UserID:        &in.UserID,
		EventData:     cert,
	})
	s.invalidateFinanceCache(ctx)
	return &cert, nil
}

// ListCustomsPayments 列出海关缴款书。
func (s *Service) ListCustomsPayments(ctx context.Context, status string, scope query.Scope) ([]model.CustomsPaymentCertificate, error) {
	dbq := s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{})
	if status != "" {
		dbq = dbq.Where("deductible_status = ?", status)
	}
	dbq = query.ApplyScope(dbq, scope)
	var items []model.CustomsPaymentCertificate
	if err := dbq.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// GetCustomsPayment 获取海关缴款书详情。
func (s *Service) GetCustomsPayment(ctx context.Context, id model.ID) (*model.CustomsPaymentCertificate, error) {
	var cert model.CustomsPaymentCertificate
	err := s.db.WithContext(ctx).First(&cert, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &cert, nil
}

// CertifyCustomsPayment 认证海关缴款书（用于进口增值税抵扣）。
// 依据《增值税进项税额抵扣管理办法》，海关缴款书需在增值税综合服务平台确认抵扣。
func (s *Service) CertifyCustomsPayment(ctx context.Context, id model.ID, period string, userID model.ID) (*model.CustomsPaymentCertificate, error) {
	cert, err := s.GetCustomsPayment(ctx, id)
	if err != nil {
		return nil, err
	}
	if cert.DeductibleStatus != CustomsDeductiblePending && cert.DeductibleStatus != CustomsDeductibleSelected {
		return nil, fmt.Errorf("当前状态不可认证：%s", cert.DeductibleStatus)
	}

	now := time.Now()
	if err := s.db.WithContext(ctx).Model(cert).Updates(map[string]interface{}{
		"deductible_status": CustomsDeductibleCertified,
		"deductible_amount": cert.ImportVAT,
		"certified_period":  period,
		"certified_at":      now,
	}).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CUSTOMS_PAYMENT_CERTIFIED",
		AggregateType: "customs_payment",
		AggregateID:   id,
		UserID:        &userID,
		EventData:     cert,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetCustomsPayment(ctx, id)
}

// RevokeCustomsPayment 撤销海关缴款书认证。
func (s *Service) RevokeCustomsPayment(ctx context.Context, id model.ID, userID model.ID) (*model.CustomsPaymentCertificate, error) {
	cert, err := s.GetCustomsPayment(ctx, id)
	if err != nil {
		return nil, err
	}
	if cert.DeductibleStatus != CustomsDeductibleCertified && cert.DeductibleStatus != CustomsDeductibleSelected {
		return nil, fmt.Errorf("当前状态不可撤销：%s", cert.DeductibleStatus)
	}

	if err := s.db.WithContext(ctx).Model(cert).Update("deductible_status", CustomsDeductibleRevoked).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CUSTOMS_PAYMENT_REVOKED",
		AggregateType: "customs_payment",
		AggregateID:   id,
		UserID:        &userID,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetCustomsPayment(ctx, id)
}

// 海关缴款书统计
type CustomsPaymentStats struct {
	TotalCount       int64   `json:"total_count"`
	PendingCount     int64   `json:"pending_count"`
	CertifiedCount   int64   `json:"certified_count"`
	RevokedCount     int64   `json:"revoked_count"`
	TotalImportVAT   float64 `json:"total_import_vat"`
	TotalDeductible  float64 `json:"total_deductible"`
}

// GetCustomsPaymentStats 海关缴款书统计。
func (s *Service) GetCustomsPaymentStats(ctx context.Context) (*CustomsPaymentStats, error) {
	var stats CustomsPaymentStats
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).Count(&stats.TotalCount)
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).Where("deductible_status = ?", CustomsDeductiblePending).Count(&stats.PendingCount)
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).Where("deductible_status = ?", CustomsDeductibleCertified).Count(&stats.CertifiedCount)
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).Where("deductible_status = ?", CustomsDeductibleRevoked).Count(&stats.RevokedCount)
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).
		Select("COALESCE(SUM(import_vat), 0)").Scan(&stats.TotalImportVAT)
	s.db.WithContext(ctx).Model(&model.CustomsPaymentCertificate{}).
		Where("deductible_status = ?", CustomsDeductibleCertified).
		Select("COALESCE(SUM(deductible_amount), 0)").Scan(&stats.TotalDeductible)
	return &stats, nil
}
