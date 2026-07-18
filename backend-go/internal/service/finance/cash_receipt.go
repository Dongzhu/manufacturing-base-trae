package finance

import (
	"context"
	"errors"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"gorm.io/gorm"
)

// ========== 收付款单据服务（资金核算）
// 遵循：制单 → 提交 → 审核 → 记账 → 核销 的标准财务内控流程

// CashReceiptQuery 收付款单据查询参数
type CashReceiptQuery struct {
	Page             int
	PageSize         int
	Search           string
	Status           string
	ProjectID        string
	BatchID          string
	CorrelationID    string
	Direction        string
	FundType         string
	CounterpartyName string
	PeriodFrom       string
	PeriodTo         string
}

func (q *CashReceiptQuery) normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
}

// ListCashReceipts 列出收付款单据列表
func (s *Service) ListCashReceipts(ctx context.Context, q CashReceiptQuery) (*query.Result[model.CashReceipt], error) {
	q.normalize()
	dbq := s.db.WithContext(ctx).Model(&model.CashReceipt{})

	if q.Direction != "" {
		dbq = dbq.Where("direction = ?", q.Direction)
	}
	if q.FundType != "" {
		dbq = dbq.Where("fund_type = ?", q.FundType)
	}
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.CounterpartyName != "" {
		dbq = dbq.Where("counterparty_name LIKE ?", "%"+q.CounterpartyName+"%")
	}
	if q.PeriodFrom != "" {
		dbq = dbq.Where("receipt_date >= ?", q.PeriodFrom)
	}
	if q.PeriodTo != "" {
		dbq = dbq.Where("receipt_date <= ?", q.PeriodTo)
	}
	if q.Search != "" {
		dbq = dbq.Where("(receipt_no LIKE ? OR summary LIKE ? OR remark LIKE ?)",
			"%"+q.Search+"%", "%"+q.Search+"%", "%"+q.Search+"%")
	}

	scope := query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID)
	dbq = query.ApplyScope(dbq, scope)

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.CashReceipt
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("receipt_date DESC, created_at DESC").
		Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.CashReceipt]{
		Items: items, Total: total, Page: q.Page, PageSize: q.PageSize,
	}, nil
}

// GetCashReceipt 获取单条收付款单据
func (s *Service) GetCashReceipt(ctx context.Context, id model.ID) (*model.CashReceipt, error) {
	var r model.CashReceipt
	err := s.db.WithContext(ctx).Preload("WriteOffs").First(&r, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &r, nil
}

type CreateCashReceiptInput struct {
	Direction         model.CashReceiptDirection
	FundType          model.CashReceiptFundType
	CounterpartyID    *model.ID
	CounterpartyName  string
	CounterpartyType  string
	Amount            float64
	Currency          string
	ExchangeRate      *float64
	PaymentMethod     string
	BankAccount       string
	CounterBankAccount string
	TransactionNo     string
	ReceiptDate       string
	DebitAccount      string
	CreditAccount     string
	DepartmentID      *model.ID
	ProjectID         *model.ID
	BatchID           *model.ID
	CorrelationID     *model.ID
	ReferenceType     string
	ReferenceID       *model.ID
	Summary           string
	Remark            string
	AttachmentURL     string
	UserID            model.ID
}

// CreateCashReceipt 创建收付款单据（制单）
func (s *Service) CreateCashReceipt(ctx context.Context, in CreateCashReceiptInput) (*model.CashReceipt, error) {
	if in.Amount <= 0 {
		return nil, errors.New("金额必须大于 0")
	}
	if in.ReceiptDate == "" {
		in.ReceiptDate = time.Now().Format("2006-01-02")
	}
	if in.Currency == "" {
		in.Currency = "CNY"
	}
	if in.PaymentMethod == "" {
		in.PaymentMethod = "bank_transfer"
	}

	prefix := "CR"
	if in.Direction == model.CashPayable {
		prefix = "CP"
	}
	receiptNo, err := docno.Sequential(ctx, s.db, prefix, &model.CashReceipt{}, "receipt_no")
	if err != nil {
		return nil, err
	}

	// 自动生成本位币金额
	var amountBase *float64
	if in.ExchangeRate != nil && *in.ExchangeRate > 0 && in.Currency != "CNY" {
		ab := in.Amount * (*in.ExchangeRate)
		amountBase = &ab
	}

	receipt := &model.CashReceipt{
		ID:                 model.ID(idgen.CashReceiptID()),
		ReceiptNo:          receiptNo,
		Direction:          in.Direction,
		FundType:           in.FundType,
		CounterpartyID:    in.CounterpartyID,
		CounterpartyName:  in.CounterpartyName,
		CounterpartyType:  in.CounterpartyType,
		Amount:            in.Amount,
		Currency:          in.Currency,
		ExchangeRate:      in.ExchangeRate,
		AmountBase:        amountBase,
		PaymentMethod:     in.PaymentMethod,
		BankAccount:       in.BankAccount,
		CounterBankAccount: in.CounterBankAccount,
		TransactionNo:     in.TransactionNo,
		ReceiptDate:       in.ReceiptDate,
		DebitAccount:      in.DebitAccount,
		CreditAccount:     in.CreditAccount,
		DepartmentID:      in.DepartmentID,
		ProjectID:         in.ProjectID,
		BatchID:           in.BatchID,
		CorrelationID:     in.CorrelationID,
		ReferenceType:     in.ReferenceType,
		ReferenceID:       in.ReferenceID,
		Status:            model.CashDraft,
		Summary:           in.Summary,
		Remark:            in.Remark,
		AttachmentURL:     in.AttachmentURL,
		CreatedBy:         &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(receipt).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, receipt.ID)
}

type UpdateCashReceiptInput struct {
	CounterpartyID    *model.ID
	CounterpartyName  *string
	Amount            *float64
	Currency          *string
	PaymentMethod     *string
	BankAccount       *string
	CounterBankAccount *string
	TransactionNo     *string
	ReceiptDate       *string
	DebitAccount      *string
	CreditAccount     *string
	ProjectID         *model.ID
	BatchID           *model.ID
	CorrelationID     *model.ID
	Summary           *string
	Remark            *string
	AttachmentURL     *string
}

// UpdateCashReceipt 更新收付款单据（仅草稿可编辑）
func (s *Service) UpdateCashReceipt(ctx context.Context, id model.ID, in UpdateCashReceiptInput) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashDraft && r.Status != model.CashRejected {
		return nil, errors.New("仅草稿或驳回状态可编辑")
	}
	updates := map[string]interface{}{}
	if in.CounterpartyID != nil {
		updates["counterparty_id"] = *in.CounterpartyID
	}
	if in.CounterpartyName != nil {
		updates["counterparty_name"] = *in.CounterpartyName
	}
	if in.Amount != nil {
		updates["amount"] = *in.Amount
	}
	if in.Currency != nil {
		updates["currency"] = *in.Currency
	}
	if in.PaymentMethod != nil {
		updates["payment_method"] = *in.PaymentMethod
	}
	if in.BankAccount != nil {
		updates["bank_account"] = *in.BankAccount
	}
	if in.CounterBankAccount != nil {
		updates["counter_bank_account"] = *in.CounterBankAccount
	}
	if in.TransactionNo != nil {
		updates["transaction_no"] = *in.TransactionNo
	}
	if in.ReceiptDate != nil {
		updates["receipt_date"] = *in.ReceiptDate
	}
	if in.DebitAccount != nil {
		updates["debit_account"] = *in.DebitAccount
	}
	if in.CreditAccount != nil {
		updates["credit_account"] = *in.CreditAccount
	}
	if in.ProjectID != nil {
		updates["project_id"] = *in.ProjectID
	}
	if in.BatchID != nil {
		updates["batch_id"] = *in.BatchID
	}
	if in.CorrelationID != nil {
		updates["correlation_id"] = *in.CorrelationID
	}
	if in.Summary != nil {
		updates["summary"] = *in.Summary
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if in.AttachmentURL != nil {
		updates["attachment_url"] = *in.AttachmentURL
	}
	if len(updates) == 0 {
		return r, nil
	}
	if err := s.db.WithContext(ctx).Model(r).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// SubmitCashReceipt 提交审核
func (s *Service) SubmitCashReceipt(ctx context.Context, id model.ID, userID model.ID) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashDraft {
		return nil, errors.New("仅草稿可提交审核")
	}
	err = s.db.WithContext(ctx).Model(r).Update("status", model.CashSubmitted).Error
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// ApproveCashReceipt 审核通过
func (s *Service) ApproveCashReceipt(ctx context.Context, id model.ID, userID model.ID, remark string) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashSubmitted {
		return nil, errors.New("仅已提交单据可审核")
	}
	now := time.Now()
	err = s.db.WithContext(ctx).Model(r).Updates(map[string]interface{}{
		"status":          model.CashApproved,
		"approver_id":     userID,
		"approved_at":     now,
		"approval_remark": remark,
	}).Error
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// RejectCashReceipt 驳回
func (s *Service) RejectCashReceipt(ctx context.Context, id model.ID, userID model.ID, remark string) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashSubmitted {
		return nil, errors.New("仅已提交单据可驳回")
	}
	err = s.db.WithContext(ctx).Model(r).Updates(map[string]interface{}{
		"status":          model.CashRejected,
		"approver_id":     userID,
		"approved_at":     time.Now(),
		"approval_remark": remark,
	}).Error
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// PostCashReceipt 记账
func (s *Service) PostCashReceipt(ctx context.Context, id model.ID, userID model.ID, voucherNo string) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashApproved {
		return nil, errors.New("仅审核通过后方可记账")
	}
	if voucherNo == "" {
		return nil, errors.New("凭证号不能为空")
	}
	err = s.db.WithContext(ctx).Model(r).Updates(map[string]interface{}{
		"status":     model.CashPosted,
		"voucher_no": voucherNo,
		"posted_at":  time.Now(),
	}).Error
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// VoidCashReceipt 作废
func (s *Service) VoidCashReceipt(ctx context.Context, id model.ID, userID model.ID, remark string) (*model.CashReceipt, error) {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status == model.CashPosted || r.Status == model.CashReconciled || r.Status == model.CashVoid {
		return nil, errors.New("已记账/已核销/已作废单据不可作废")
	}
	err = s.db.WithContext(ctx).Model(r).Updates(map[string]interface{}{
		"status":    model.CashVoid,
		"voided_at": time.Now(),
		"voided_by": userID,
		"remark":    remark,
	}).Error
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetCashReceipt(ctx, id)
}

// DeleteCashReceipt 删除（仅草稿）
func (s *Service) DeleteCashReceipt(ctx context.Context, id model.ID) error {
	r, err := s.GetCashReceipt(ctx, id)
	if err != nil {
		return err
	}
	if r.Status != model.CashDraft {
		return errors.New("仅草稿单据可删除")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("receipt_id = ?", id).Delete(&model.CashReceiptWriteOff{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(r).Error; err != nil {
			return err
		}
		return nil
	})
}

// CashReceiptStats 资金汇总（按方向+资金性质）
type CashReceiptStats struct {
	Direction model.CashReceiptDirection `json:"direction"`
	FundType  model.CashReceiptFundType  `json:"fund_type"`
	Count    int64   `json:"count"`
	Amount   float64 `json:"amount"`
}

type CreateCashReceiptWriteOffInput struct {
	ReceiptID     model.ID
	InvoiceID     *model.ID
	ReferenceType string
	ReferenceID   *model.ID
	WriteOffAmount float64
	WriteOffDate  string
	Remark        string
	UserID        model.ID
}

// CreateCashReceiptWriteOff 创建核销记录
func (s *Service) CreateCashReceiptWriteOff(ctx context.Context, in CreateCashReceiptWriteOffInput) (*model.CashReceiptWriteOff, error) {
	r, err := s.GetCashReceipt(ctx, in.ReceiptID)
	if err != nil {
		return nil, err
	}
	if r.Status != model.CashPosted && r.Status != model.CashApproved {
		return nil, errors.New("仅审核通过或已记账单据可核销")
	}
	if in.WriteOffAmount <= 0 {
		return nil, errors.New("核销金额必须大于 0")
	}
	if in.WriteOffDate == "" {
		in.WriteOffDate = time.Now().Format("2006-01-02")
	}

	totalWriteOff := float64(0)
	for _, wo := range r.WriteOffs {
		totalWriteOff += wo.WriteOffAmount
	}
	if totalWriteOff+in.WriteOffAmount > r.Amount {
		return nil, errors.New("核销金额超出单据总额")
	}

	writeOff := &model.CashReceiptWriteOff{
		ID:              model.NewUUID(),
		ReceiptID:       in.ReceiptID,
		InvoiceID:       in.InvoiceID,
		ReferenceType:   in.ReferenceType,
		ReferenceID:     in.ReferenceID,
		WriteOffAmount:  in.WriteOffAmount,
		WriteOffDate:    in.WriteOffDate,
		Remark:          in.Remark,
		CreatedBy:       &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(writeOff).Error; err != nil {
		return nil, err
	}

	if totalWriteOff+in.WriteOffAmount == r.Amount {
		dberr.LogWarn("finance reconcile cash_receipt",
			s.db.WithContext(ctx).Model(r).Update("status", model.CashReconciled).Error)
	}

	s.invalidateFinanceCache(ctx)
	return writeOff, nil
}

// ListCashReceiptWriteOffs 列出核销记录
func (s *Service) ListCashReceiptWriteOffs(ctx context.Context, receiptID model.ID) ([]model.CashReceiptWriteOff, error) {
	var writeOffs []model.CashReceiptWriteOff
	err := s.db.WithContext(ctx).
		Where("receipt_id = ?", receiptID).
		Order("write_off_date DESC, created_at DESC").
		Find(&writeOffs).Error
	return writeOffs, err
}

// GetCashReceiptStats 汇总统计
func (s *Service) GetCashReceiptStats(ctx context.Context, direction model.CashReceiptDirection, projectID, batchID, correlationID string) ([]CashReceiptStats, error) {
	type agg struct {
		FundType model.CashReceiptFundType
		Count    int64
		Amount   float64
	}
	var rows []agg
	dbq := s.db.WithContext(ctx).Model(&model.CashReceipt{}).
		Select("fund_type, COUNT(*) as count, COALESCE(SUM(amount), 0) as amount").
		Where("direction = ? AND status IN ?", direction, []model.CashReceiptStatus{
			model.CashSubmitted, model.CashApproved, model.CashPosted, model.CashReconciled,
		}).
		Group("fund_type")
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(projectID, batchID, correlationID))
	if err := dbq.Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]CashReceiptStats, 0, len(rows))
	for _, r := range rows {
		result = append(result, CashReceiptStats{
			Direction: direction,
			FundType:  r.FundType,
			Count:     r.Count,
			Amount:    r.Amount,
		})
	}
	return result, nil
}