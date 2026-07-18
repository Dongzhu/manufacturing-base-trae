package finance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// 发票状态常量（依据规范文档 3.2 节状态机）
const (
	InvoiceStatusDraft   = "draft"
	InvoiceStatusIssuing = "issuing"
	InvoiceStatusIssued  = "issued"
	InvoiceStatusSent    = "sent"
	InvoiceStatusPaid    = "paid"
	InvoiceStatusVoid    = "void"
)

// 发票类型常量
const (
	InvoiceKindDigitalNormal   = "digital_normal"   // 数电普票
	InvoiceKindDigitalSpecial  = "digital_special"  // 数电专票
	InvoiceKindPaperSpecial    = "paper_special"    // 纸质专票
	InvoiceKindForeignCommercial = "foreign_commercial" // 外币商业发票
	InvoiceKindForeignProforma = "foreign_proforma" // 外币形式发票
	InvoiceKindCustomsVAT      = "customs_vat"      // 海关缴款书
)

// 发票方向
const (
	InvoiceDirectionSales    = "sales"    // 销项
	InvoiceDirectionPurchase = "purchase" // 进项
)

// 验真状态
const (
	VerifyStatusUnverified   = "unverified"
	VerifyStatusVerified     = "verified"
	VerifyStatusInconsistent = "inconsistent"
)

// 验真结果
const (
	VerifyResultConsistent   = "consistent"
	VerifyResultInconsistent = "inconsistent"
	VerifyResultNotFound     = "not_found"
)

// 红字信息表状态
const (
	RedLetterStatusDraft     = "draft"
	RedLetterStatusSubmitted = "submitted"
	RedLetterStatusConfirmed = "confirmed"
	RedLetterStatusRedIssued = "red_issued"
)

// 红字原因
const (
	RedReasonSalesReturn       = "sales_return"
	RedReasonInvoiceError      = "invoice_error"
	RedReasonDiscountAdjust    = "discount_adjustment"
	RedReasonServiceTermination = "service_termination"
)

// GetInvoiceDetail 获取发票详情（含明细/红字/附件）。
func (s *Service) GetInvoiceDetail(ctx context.Context, id model.ID) (*model.Invoice, error) {
	var inv model.Invoice
	err := s.db.WithContext(ctx).
		Preload("Customer").
		Preload("Items").
		Preload("RedLetter").
		Preload("Attachments").
		First(&inv, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &inv, nil
}

// ListInvoiceItems 列出发票明细行。
func (s *Service) ListInvoiceItems(ctx context.Context, invoiceID model.ID) ([]model.InvoiceItem, error) {
	var items []model.InvoiceItem
	if err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).
		Order("line_no ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// ========== 明细行管理 ==========

// InvoiceItemInput 明细行输入
type InvoiceItemInput struct {
	GoodsName             string
	SpecModel             string
	Unit                  string
	Quantity              float64
	UnitPrice             float64
	TaxRate               float64
	TaxClassificationCode string
	DiscountFlag          int
	DiscountAmount        float64
	ZeroTaxFlag           string
	MaterialID            *model.ID
	ProductID             *model.ID
}

// AddInvoiceItem 添加明细行并重算发票金额。
func (s *Service) AddInvoiceItem(ctx context.Context, invoiceID model.ID, in InvoiceItemInput) (*model.InvoiceItem, error) {
	inv, err := s.GetInvoice(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if inv.Status != InvoiceStatusDraft {
		return nil, errors.New("仅草稿发票可编辑明细")
	}

	// 计算行金额
	amount, taxAmount := calcLineAmount(in.Quantity, in.UnitPrice, in.TaxRate, in.ZeroTaxFlag)

	// 获取下一行号
	var maxLineNo int
	s.db.WithContext(ctx).Model(&model.InvoiceItem{}).
		Where("invoice_id = ?", invoiceID).
		Select("COALESCE(MAX(line_no), 0)").Scan(&maxLineNo)

	item := model.InvoiceItem{
		ID:                    model.NewUUID(),
		InvoiceID:             invoiceID,
		LineNo:                maxLineNo + 1,
		GoodsName:             in.GoodsName,
		SpecModel:             in.SpecModel,
		Unit:                  in.Unit,
		Quantity:              in.Quantity,
		UnitPrice:             in.UnitPrice,
		Amount:                amount,
		TaxRate:               in.TaxRate,
		TaxAmount:             taxAmount,
		TaxClassificationCode: in.TaxClassificationCode,
		DiscountFlag:          in.DiscountFlag,
		DiscountAmount:        in.DiscountAmount,
		ZeroTaxFlag:           in.ZeroTaxFlag,
		MaterialID:            in.MaterialID,
		ProductID:             in.ProductID,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		return s.recalcInvoiceAmount(tx, invoiceID)
	})
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return &item, nil
}

// UpdateInvoiceItem 更新明细行并重算发票金额。
func (s *Service) UpdateInvoiceItem(ctx context.Context, invoiceID, itemID model.ID, in InvoiceItemInput) (*model.InvoiceItem, error) {
	inv, err := s.GetInvoice(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	if inv.Status != InvoiceStatusDraft {
		return nil, errors.New("仅草稿发票可编辑明细")
	}

	var item model.InvoiceItem
	if err := s.db.WithContext(ctx).First(&item, "id = ? AND invoice_id = ?", itemID, invoiceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	amount, taxAmount := calcLineAmount(in.Quantity, in.UnitPrice, in.TaxRate, in.ZeroTaxFlag)

	updates := map[string]interface{}{
		"goods_name":              in.GoodsName,
		"spec_model":              in.SpecModel,
		"unit":                    in.Unit,
		"quantity":                in.Quantity,
		"unit_price":              in.UnitPrice,
		"amount":                  amount,
		"tax_rate":                in.TaxRate,
		"tax_amount":              taxAmount,
		"tax_classification_code": in.TaxClassificationCode,
		"discount_flag":           in.DiscountFlag,
		"discount_amount":         in.DiscountAmount,
		"zero_tax_flag":           in.ZeroTaxFlag,
		"material_id":             in.MaterialID,
		"product_id":              in.ProductID,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&item).Updates(updates).Error; err != nil {
			return err
		}
		return s.recalcInvoiceAmount(tx, invoiceID)
	})
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)

	item.Amount = amount
	item.TaxAmount = taxAmount
	item.GoodsName = in.GoodsName
	return &item, nil
}

// DeleteInvoiceItem 删除明细行并重算发票金额。
func (s *Service) DeleteInvoiceItem(ctx context.Context, invoiceID, itemID model.ID) error {
	inv, err := s.GetInvoice(ctx, invoiceID)
	if err != nil {
		return err
	}
	if inv.Status != InvoiceStatusDraft {
		return errors.New("仅草稿发票可编辑明细")
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.InvoiceItem{}, "id = ? AND invoice_id = ?", itemID, invoiceID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return s.recalcInvoiceAmount(tx, invoiceID)
	})
	if err != nil {
		return err
	}
	s.invalidateFinanceCache(ctx)
	return nil
}

// calcLineAmount 计算行金额（不含税）与税额。
// 零税率/免税/不征税情况下税额为 0。
func calcLineAmount(quantity, unitPrice, taxRate float64, zeroTaxFlag string) (amount, taxAmount float64) {
	amount = round2(quantity * unitPrice)
	if zeroTaxFlag != "" {
		taxAmount = 0
		return
	}
	taxAmount = round2(amount * taxRate)
	return
}

// recalcInvoiceAmount 重算发票不含税金额、税额、价税合计。
func (s *Service) recalcInvoiceAmount(tx *gorm.DB, invoiceID model.ID) error {
	var items []model.InvoiceItem
	if err := tx.Where("invoice_id = ?", invoiceID).Find(&items).Error; err != nil {
		return err
	}
	var amountExclTax, taxAmount float64
	for _, it := range items {
		amountExclTax += it.Amount
		taxAmount += it.TaxAmount
	}
	total := round2(amountExclTax + taxAmount)
	return tx.Model(&model.Invoice{}).Where("id = ?", invoiceID).
		Updates(map[string]interface{}{
			"amount_excl_tax": round2(amountExclTax),
			"tax_amount":      round2(taxAmount),
			"total_amount":    total,
		}).Error
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

// ========== 销项开票（数电票开具） ==========

// IssueInvoiceInput 开票输入
type IssueInvoiceInput struct {
	InvoiceID    model.ID
	InvoiceKind  string // digital_normal|digital_special|paper_special
	BuyerName    string
	BuyerTaxNo   string
	BuyerAddressPhone string
	BuyerBankAccount  string
	Payee        string
	Reviewer     string
	Drawer       string
	UserID       model.ID
}

// IssueInvoice 销项发票开具：draft → issuing → issued。
// 依据数电票规范，开具后发票号码由平台分配，此处先标记为 issued 并记录开具时间。
// 实际对接电子税务局时，可在 issuing 状态调用平台接口，成功后置为 issued。
func (s *Service) IssueInvoice(ctx context.Context, in IssueInvoiceInput) (*model.Invoice, error) {
	inv, err := s.GetInvoiceDetail(ctx, in.InvoiceID)
	if err != nil {
		return nil, err
	}
	if inv.Status != InvoiceStatusDraft {
		return nil, fmt.Errorf("仅草稿发票可开具，当前状态：%s", inv.Status)
	}
	if in.InvoiceKind == InvoiceKindDigitalSpecial && in.BuyerTaxNo == "" {
		return nil, errors.New("数电专票必须提供购买方统一社会信用代码")
	}
	if len(inv.Items) == 0 {
		return nil, errors.New("发票明细不能为空")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":              InvoiceStatusIssued,
		"invoice_kind":        in.InvoiceKind,
		"invoice_direction":   InvoiceDirectionSales,
		"buyer_name":          in.BuyerName,
		"buyer_tax_no":        in.BuyerTaxNo,
		"buyer_address_phone": in.BuyerAddressPhone,
		"buyer_bank_account":  in.BuyerBankAccount,
		"payee":               in.Payee,
		"reviewer":            in.Reviewer,
		"drawer":              in.Drawer,
		"issue_date":          now,
		"verify_status":       VerifyStatusUnverified,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Invoice{}).Where("id = ?", in.InvoiceID).Updates(updates).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:    "INVOICE_ISSUED",
		AggregateType: "invoice",
		AggregateID:  in.InvoiceID,
		CorrelationID: inv.CorrelationID,
		UserID:       &in.UserID,
		EventData:    updates,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetInvoiceDetail(ctx, in.InvoiceID)
}

// ========== 红字发票 ==========

// RedLetterInput 红字信息表申请输入
type RedLetterInput struct {
	OriginalInvoiceID model.ID
	Reason            string // sales_return|invoice_error|discount_adjustment|service_termination
	ApplyType         string // buyer_apply|seller_apply
	ApplyOrganization string
	UserID            model.ID
}

// CreateRedLetter 创建红字发票信息表（draft 状态）。
// 依据国家税务总局规定，红字发票需先申请信息表，审核通过后开具红字发票。
func (s *Service) CreateRedLetter(ctx context.Context, in RedLetterInput) (*model.InvoiceRedLetter, error) {
	orig, err := s.GetInvoice(ctx, in.OriginalInvoiceID)
	if err != nil {
		return nil, err
	}
	if orig.IsRed == 1 {
		return nil, errors.New("红字发票不能再次红冲")
	}
	if orig.Status != InvoiceStatusIssued && orig.Status != InvoiceStatusSent && orig.Status != InvoiceStatusPaid {
		return nil, fmt.Errorf("原发票状态不允许红冲：%s", orig.Status)
	}

	infoNo, err := docno.RedLetter(ctx, s.db)
	if err != nil {
		return nil, err
	}

	rl := model.InvoiceRedLetter{
		ID:                model.NewUUID(),
		InfoNo:            infoNo,
		OriginalInvoiceID: in.OriginalInvoiceID,
		Reason:            in.Reason,
		ApplyType:         in.ApplyType,
		ApplyOrganization: in.ApplyOrganization,
		TotalAmount:       orig.AmountExclTax,
		TaxAmount:         orig.TaxAmount,
		Status:            RedLetterStatusDraft,
		CreatedBy:         &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&rl).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return &rl, nil
}

// SubmitRedLetter 提交红字信息表至税务局审核。
func (s *Service) SubmitRedLetter(ctx context.Context, id model.ID, userID model.ID) (*model.InvoiceRedLetter, error) {
	var rl model.InvoiceRedLetter
	if err := s.db.WithContext(ctx).First(&rl, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if rl.Status != RedLetterStatusDraft {
		return nil, fmt.Errorf("仅草稿状态可提交，当前：%s", rl.Status)
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&rl).Updates(map[string]interface{}{
		"status":       RedLetterStatusSubmitted,
		"submitted_at": now,
	}).Error; err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "RED_LETTER_SUBMITTED",
		AggregateType: "invoice_red_letter",
		AggregateID:   id,
		UserID:        &userID,
		EventData:     rl,
	})
	s.invalidateFinanceCache(ctx)
	return &rl, nil
}

// IssueRedInvoice 基于已确认的红字信息表开具红字发票。
// 红字发票金额为负数，关联原蓝字发票。
func (s *Service) IssueRedInvoice(ctx context.Context, redLetterID model.ID, userID model.ID) (*model.Invoice, error) {
	var rl model.InvoiceRedLetter
	if err := s.db.WithContext(ctx).First(&rl, "id = ?", redLetterID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if rl.Status != RedLetterStatusConfirmed && rl.Status != RedLetterStatusSubmitted {
		return nil, fmt.Errorf("红字信息表状态不允许开票，当前：%s", rl.Status)
	}

	orig, err := s.GetInvoiceDetail(ctx, rl.OriginalInvoiceID)
	if err != nil {
		return nil, err
	}

	// 生成红字发票编号
	invNo, err := docno.Invoice(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.red_invoice_prefix", "RI"))
	if err != nil {
		return nil, err
	}

	now := time.Now()
	redInv := model.Invoice{
		ID:               model.NewUUID(),
		InvoiceNo:        invNo,
		InvoiceType:      "sales",
		InvoiceKind:      orig.InvoiceKind,
		InvoiceDirection: InvoiceDirectionSales,
		AmountExclTax:    -orig.AmountExclTax,
		TaxAmount:        -orig.TaxAmount,
		TotalAmount:      -orig.TotalAmount,
		Currency:         orig.Currency,
		Status:           InvoiceStatusIssued,
		IssueDate:        &now,
		IsRed:            1,
		OriginalInvoiceID: &rl.OriginalInvoiceID,
		RedLetterNo:      rl.InfoNo,
		BuyerName:        orig.BuyerName,
		BuyerTaxNo:       orig.BuyerTaxNo,
		SellerName:       orig.SellerName,
		SellerTaxNo:      orig.SellerTaxNo,
		Payee:            orig.Payee,
		Reviewer:         orig.Reviewer,
		Drawer:           orig.Drawer,
		VerifyStatus:     VerifyStatusUnverified,
		ReferenceType:    "red_letter",
		ReferenceID:      model.ID(rl.ID),
		CorrelationID:    orig.CorrelationID,
		ProjectID:        orig.ProjectID,
		BatchID:          orig.BatchID,
		CustomerID:       orig.CustomerID,
		CreatedBy:        &userID,
	}

	// 复制明细行（负数）
	for _, it := range orig.Items {
		redItem := model.InvoiceItem{
			ID:                    model.NewUUID(),
			InvoiceID:             redInv.ID,
			LineNo:                it.LineNo,
			GoodsName:             it.GoodsName,
			SpecModel:             it.SpecModel,
			Unit:                  it.Unit,
			Quantity:              -it.Quantity,
			UnitPrice:             it.UnitPrice,
			Amount:                -it.Amount,
			TaxRate:               it.TaxRate,
			TaxAmount:             -it.TaxAmount,
			TaxClassificationCode: it.TaxClassificationCode,
			DiscountFlag:          it.DiscountFlag,
			ZeroTaxFlag:           it.ZeroTaxFlag,
			MaterialID:            it.MaterialID,
			ProductID:             it.ProductID,
		}
		redInv.Items = append(redInv.Items, redItem)
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Omit("Items") 避免 has-many 关联在 Create(&redInv) 时自动创建明细行，
		// 随后 tx.Create(&redInv.Items) 再次插入导致 UNIQUE 约束冲突。
		if err := tx.Omit("Items").Create(&redInv).Error; err != nil {
			return err
		}
		if len(redInv.Items) > 0 {
			if err := tx.Create(&redInv.Items).Error; err != nil {
				return err
			}
		}
		// 更新红字信息表状态
		return tx.Model(&rl).Updates(map[string]interface{}{
			"status":         RedLetterStatusRedIssued,
			"red_invoice_id": redInv.ID,
		}).Error
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "RED_INVOICE_ISSUED",
		AggregateType: "invoice",
		AggregateID:   redInv.ID,
		CorrelationID: orig.CorrelationID,
		UserID:        &userID,
		EventData:     redInv,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetInvoiceDetail(ctx, redInv.ID)
}

// ListRedLetters 列出红字信息表。
func (s *Service) ListRedLetters(ctx context.Context, originalInvoiceID *model.ID) ([]model.InvoiceRedLetter, error) {
	dbq := s.db.WithContext(ctx).Model(&model.InvoiceRedLetter{})
	if originalInvoiceID != nil {
		dbq = dbq.Where("original_invoice_id = ?", *originalInvoiceID)
	}
	var items []model.InvoiceRedLetter
	if err := dbq.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// ========== 验真 ==========

// VerifyInput 验真输入
type VerifyInput struct {
	InvoiceID     model.ID
	VerifyChannel string // platform|platform_dedicated|integrated_service
	PlatformData  string // 平台返回的票面信息 JSON
	VerifyResult  string // consistent|inconsistent|not_found
	UserID        model.ID
}

// VerifyInvoice 发票验真：记录验真结果并更新发票验真状态。
// 依据《发票管理办法》及数电票规范，企业应通过官方渠道验真。
func (s *Service) VerifyInvoice(ctx context.Context, in VerifyInput) (*model.InvoiceVerification, error) {
	inv, err := s.GetInvoice(ctx, in.InvoiceID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	v := model.InvoiceVerification{
		ID:            model.NewUUID(),
		InvoiceID:     in.InvoiceID,
		VerifyChannel: in.VerifyChannel,
		VerifyAt:      now,
		VerifyResult:  in.VerifyResult,
		PlatformData:  in.PlatformData,
		OperatorID:    &in.UserID,
	}

	// 根据验真结果更新发票验真状态
	var verifyStatus string
	switch in.VerifyResult {
	case VerifyResultConsistent:
		verifyStatus = VerifyStatusVerified
	case VerifyResultInconsistent:
		verifyStatus = VerifyStatusInconsistent
	case VerifyResultNotFound:
		verifyStatus = VerifyStatusInconsistent
	default:
		return nil, fmt.Errorf("未知验真结果：%s", in.VerifyResult)
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		return tx.Model(&model.Invoice{}).Where("id = ?", in.InvoiceID).
			Updates(map[string]interface{}{
				"verify_status": verifyStatus,
				"verify_at":     now,
			}).Error
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "INVOICE_VERIFIED",
		AggregateType: "invoice",
		AggregateID:   in.InvoiceID,
		CorrelationID: inv.CorrelationID,
		UserID:        &in.UserID,
		EventData:     v,
	})
	s.invalidateFinanceCache(ctx)
	return &v, nil
}

// ListVerifications 列出发票验真记录。
func (s *Service) ListVerifications(ctx context.Context, invoiceID model.ID) ([]model.InvoiceVerification, error) {
	var items []model.InvoiceVerification
	if err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).
		Order("verify_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// ========== 附件管理 ==========

// AttachmentInput 附件输入
type AttachmentInput struct {
	InvoiceID       model.ID
	FileKind        string // ofd|pdf|xml|paper_scan|customs_declaration
	FileURL         string
	FileHash        string
	SignatureCertNo string
	SignedAt        *time.Time
	UserID          model.ID
}

// AddAttachment 添加发票附件。
// 依据 GB/T 33190-2016（OFD）与 GM/T 0031-2014（SM2 电子印章），
// 数电票 OFD/PDF/XML 文件应记录 SHA-256 完整性校验值与签名证书编号。
func (s *Service) AddAttachment(ctx context.Context, in AttachmentInput) (*model.InvoiceAttachment, error) {
	if _, err := s.GetInvoice(ctx, in.InvoiceID); err != nil {
		return nil, err
	}
	if in.FileHash == "" {
		return nil, errors.New("附件完整性校验值不能为空")
	}

	att := model.InvoiceAttachment{
		ID:              model.NewUUID(),
		InvoiceID:       in.InvoiceID,
		FileKind:        in.FileKind,
		FileURL:         in.FileURL,
		FileHash:        in.FileHash,
		SignatureCertNo: in.SignatureCertNo,
		SignedAt:        in.SignedAt,
	}
	if err := s.db.WithContext(ctx).Create(&att).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return &att, nil
}

// ListAttachments 列出发票附件。
func (s *Service) ListAttachments(ctx context.Context, invoiceID model.ID) ([]model.InvoiceAttachment, error) {
	var items []model.InvoiceAttachment
	if err := s.db.WithContext(ctx).Where("invoice_id = ?", invoiceID).
		Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// DeleteAttachment 删除发票附件。
func (s *Service) DeleteAttachment(ctx context.Context, invoiceID, attachmentID model.ID) error {
	res := s.db.WithContext(ctx).Delete(&model.InvoiceAttachment{},
		"id = ? AND invoice_id = ?", attachmentID, invoiceID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidateFinanceCache(ctx)
	return nil
}

// ArchiveAttachment 将附件标记为长期保存归档。
// 依据 GB/T 18894-2016 电子档案管理四性要求。
func (s *Service) ArchiveAttachment(ctx context.Context, attachmentID model.ID) error {
	now := time.Now()
	res := s.db.WithContext(ctx).Model(&model.InvoiceAttachment{}).
		Where("id = ?", attachmentID).
		Updates(map[string]interface{}{
			"is_long_term_archive": 1,
			"archive_at":           now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidateFinanceCache(ctx)
	return nil
}
