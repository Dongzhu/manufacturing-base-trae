package finance

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/contract"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")

type Service struct {
	db       *gorm.DB
	trace    *trace.Service
	cache    *cache.Cache
	contract *contract.Service
	ocrSvc   *ocr.Service
}

func NewService(db *gorm.DB, traceSvc *trace.Service, c *cache.Cache) *Service {
	return &Service{db: db, trace: traceSvc, cache: c}
}

func (s *Service) SetContractService(cs *contract.Service) {
	s.contract = cs
}

func (s *Service) invalidateFinanceCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, cachekeys.FinanceInvalidate()...)
}

func (s *Service) ListInvoices(ctx context.Context, q query.Page) (*query.Result[model.Invoice], error) {
	if s.cache == nil {
		return s.listInvoicesDB(ctx, q)
	}
	key := cachekeys.InvoicesList(q.Page, q.PageSize, q.Status, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.Invoice]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listInvoicesDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) listInvoicesDB(ctx context.Context, q query.Page) (*query.Result[model.Invoice], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Invoice{}).Preload("Customer")
	// 按发票方向过滤（sales=销项 / purchase=进项），避免销项列表混入进项发票
	if q.Direction != "" {
		dbq = dbq.Where("invoice_direction = ?", q.Direction)
	}
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Invoice
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Invoice]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetInvoice(ctx context.Context, id model.ID) (*model.Invoice, error) {
	var inv model.Invoice
	err := s.db.WithContext(ctx).Preload("Customer").First(&inv, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &inv, nil
}

type CreateInvoiceInput struct {
	CustomerID    *model.ID
	TotalAmount   float64
	TaxRate       float64 // 税率（如 0.13/0.09/0.06/0.03/0.01/0），默认 0.13
	InvoiceType   string  // 发票类型：normal(普票)/special(专票)，默认 normal
	CorrelationID *model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
	UserID        model.ID
}

func (s *Service) CreateInvoice(ctx context.Context, in CreateInvoiceInput) (*model.Invoice, error) {
	corr := model.NewUUID()
	if in.CorrelationID != nil {
		corr = *in.CorrelationID
	}
	// 税率默认 13%，支持 13/9/6/3/1/0 等数电票税率
	taxRate := in.TaxRate
	if taxRate == 0 {
		taxRate = 0.13
	}
	// 发票类型默认普票
	invoiceType := in.InvoiceType
	if invoiceType == "" {
		invoiceType = "normal"
	}
	var customerID *model.ID
	if in.CustomerID != nil {
		customerID = in.CustomerID
	} else {
		return nil, errors.New("创建发票必须指定客户")
	}
	invNo, err := docno.Invoice(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.si_prefix", "SI"))
	if err != nil {
		return nil, err
	}
	// 不含税金额 = 价税合计 / (1 + 税率)；税额 = 价税合计 - 不含税金额
	amountExclTax := round2(in.TotalAmount / (1 + taxRate))
	taxAmount := round2(in.TotalAmount - amountExclTax)
	inv := model.Invoice{
		ID:               model.ID(idgen.InvoiceID()),
		InvoiceNo:        invNo,
		InvoiceType:      invoiceType,
		InvoiceDirection: InvoiceDirectionSales,
		ReferenceType:    "manual",
		ReferenceID:      model.ID(""),
		CorrelationID:    &corr,
		ProjectID:        in.ProjectID,
		BatchID:          in.BatchID,
		CustomerID:       customerID,
		TotalAmount:      in.TotalAmount,
		TaxRate:          taxRate,
		TaxAmount:        taxAmount,
		AmountExclTax:    amountExclTax,
		Status:           "draft",
		CreatedBy:        &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&inv).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	result, err := s.GetInvoice(ctx, inv.ID)
	if err != nil {
		return nil, err
	}
	if s.contract != nil {
		_ = s.contract.EnsureFromInvoice(ctx, result, in.UserID)
	}
	return result, nil
}

type UpdateInvoiceInput struct {
	TotalAmount *float64
	Remark      string
}

func (s *Service) UpdateInvoice(ctx context.Context, id model.ID, in UpdateInvoiceInput) (*model.Invoice, error) {
	inv, err := s.GetInvoice(ctx, id)
	if err != nil {
		return nil, err
	}
	if inv.Status != "draft" {
		return nil, errors.New("仅草稿发票可编辑")
	}
	updates := map[string]interface{}{}
	if in.TotalAmount != nil {
		updates["total_amount"] = *in.TotalAmount
		taxRate := inv.TaxRate
		if taxRate == 0 {
			taxRate = 0.13
		}
		amountExclTax := round2(*in.TotalAmount / (1 + taxRate))
		taxAmount := round2(*in.TotalAmount - amountExclTax)
		updates["amount_excl_tax"] = amountExclTax
		updates["tax_amount"] = taxAmount
	}
	if in.Remark != "" {
		updates["remark"] = in.Remark
	}
	if len(updates) == 0 {
		return inv, nil
	}
	if err := s.db.WithContext(ctx).Model(inv).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetInvoice(ctx, id)
}

func (s *Service) SendInvoice(ctx context.Context, id model.ID, userID model.ID) (*model.Invoice, error) {
	inv, err := s.GetInvoice(ctx, id)
	if err != nil {
		return nil, err
	}
	if inv.Status != "draft" {
		return nil, errors.New("仅草稿发票可发送")
	}
	if err := s.db.WithContext(ctx).Model(&inv).Update("status", "sent").Error; err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType: "INVOICE_SENT", AggregateType: "invoice",
		AggregateID: id, CorrelationID: inv.CorrelationID, UserID: &userID, EventData: inv,
	})
	s.invalidateFinanceCache(ctx)
	return s.GetInvoice(ctx, id)
}

type PaymentInput struct {
	InvoiceID     model.ID
	Amount        float64
	PaymentMethod string
	Remark        string
	UserID        model.ID
}

func (s *Service) RecordPayment(ctx context.Context, in PaymentInput) (*model.Payment, error) {
	inv, err := s.GetInvoice(ctx, in.InvoiceID)
	if err != nil {
		return nil, err
	}
	if inv.Status == "paid" {
		return nil, errors.New("发票已付清")
	}
	if in.Amount <= 0 {
		return nil, errors.New("付款金额必须大于0")
	}
	no, err := docno.Payment(ctx, s.db)
	if err != nil {
		return nil, err
	}
	pay := model.Payment{
		ID: model.NewUUID(), PaymentNo: no, InvoiceID: in.InvoiceID,
		Amount: in.Amount, PaymentMethod: in.PaymentMethod,
		PaidAt: time.Now(), Remark: in.Remark, CreatedBy: &in.UserID,
	}

	var newStatus string
	var totalPaid float64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&pay).Error; err != nil {
			return err
		}
		// 计算累计已付金额
		var sumResult struct{ Total float64 }
		if err := tx.Model(&model.Payment{}).
			Where("invoice_id = ?", in.InvoiceID).
			Select("COALESCE(SUM(amount), 0) as total").
			Scan(&sumResult).Error; err != nil {
			return err
		}
		totalPaid = sumResult.Total

		// 根据已付金额判断发票状态
		const epsilon = 0.01
		switch {
		case totalPaid >= inv.TotalAmount-epsilon:
			newStatus = "paid"
		case totalPaid > 0:
			newStatus = "partial"
		default:
			newStatus = inv.Status
		}

		return tx.Model(&model.Invoice{}).Where("id = ?", in.InvoiceID).Update("status", newStatus).Error
	})
	if err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType: "PAYMENT_RECORDED", AggregateType: "payment",
		AggregateID: pay.ID, CorrelationID: inv.CorrelationID, UserID: &in.UserID, EventData: map[string]interface{}{
			"payment":    pay,
			"paid_total": totalPaid,
			"status":     newStatus,
		},
	})
	s.invalidateFinanceCache(ctx)
	return &pay, nil
}

func (s *Service) DeleteInvoice(ctx context.Context, id model.ID) error {
	inv, err := s.GetInvoice(ctx, id)
	if err != nil {
		return err
	}
	if inv.Status != "draft" {
		return errors.New("仅草稿发票可删除")
	}
	res := s.db.WithContext(ctx).Delete(&model.Invoice{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if res.Error == nil {
		s.invalidateFinanceCache(ctx)
	}
	return res.Error
}

func (s *Service) ListPayments(ctx context.Context, q query.Page) (*query.Result[model.Payment], error) {
	if s.cache == nil {
		return s.listPaymentsDB(ctx, q)
	}
	key := cachekeys.PaymentsList(q.Page, q.PageSize, q.ProjectID, q.BatchID, q.CorrelationID)
	var result query.Result[model.Payment]
	err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
		r, err := s.listPaymentsDB(ctx, q)
		if err != nil {
			return nil, err
		}
		return json.Marshal(r)
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Service) listPaymentsDB(ctx context.Context, q query.Page) (*query.Result[model.Payment], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.Payment{}).Preload("Invoice")
	scope := query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID)
	if scope.ProjectID != "" || scope.BatchID != "" || scope.CorrelationID != "" {
		invQ := query.ApplyScope(s.db.WithContext(ctx).Model(&model.Invoice{}), scope)
		dbq = dbq.Where("invoice_id IN (?)", invQ.Select("id"))
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Payment
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("paid_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.Payment]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// ==================== 货品结算 GoodsSettlement ====================

// CreateGoodsSettlementInput 创建货品结算入参
type CreateGoodsSettlementInput struct {
	SettlementNo string
	GoodsName    string
	Amount       float64
	Status       string
	ProjectID    *model.ID
	BatchID      *model.ID
	CorrelationID *model.ID
	Remark       string
	UserID       model.ID
}

// UpdateGoodsSettlementInput 更新货品结算入参
type UpdateGoodsSettlementInput struct {
	GoodsName    *string
	Amount       *float64
	Status       *string
	ProjectID    *model.ID
	BatchID      *model.ID
	CorrelationID *model.ID
	Remark       *string
	UserID       model.ID
}

func (s *Service) ListGoodsSettlements(ctx context.Context, q query.Page) (*query.Result[model.GoodsSettlement], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.GoodsSettlement{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.ProjectID != "" {
		dbq = dbq.Where("project_id = ?", q.ProjectID)
	}
	kw := q.Keyword
	if kw == "" {
		kw = q.Search
	}
	if kw != "" {
		dbq = dbq.Where("goods_name LIKE ?", "%"+kw+"%")
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.GoodsSettlement
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.GoodsSettlement]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetGoodsSettlement(ctx context.Context, id model.ID) (*model.GoodsSettlement, error) {
	var gs model.GoodsSettlement
	err := s.db.WithContext(ctx).First(&gs, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &gs, nil
}

func (s *Service) CreateGoodsSettlement(ctx context.Context, in CreateGoodsSettlementInput) (*model.GoodsSettlement, error) {
	if in.GoodsName == "" {
		return nil, errors.New("货品名称不能为空")
	}
	status := in.Status
	if status == "" {
		status = "draft"
	}
	no := in.SettlementNo
	if no == "" {
		var err error
		no, err = docno.Sequential(ctx, s.db, "GS-", &model.GoodsSettlement{}, "settlement_no")
		if err != nil {
			return nil, err
		}
	}
	var userID *model.ID
	if in.UserID != "" {
		uid := in.UserID
		userID = &uid
	}
	gs := model.GoodsSettlement{
		ID:            model.NewUUID(),
		SettlementNo:  no,
		GoodsName:     in.GoodsName,
		Amount:        in.Amount,
		Status:        status,
		ProjectID:     in.ProjectID,
		BatchID:       in.BatchID,
		CorrelationID: in.CorrelationID,
		Remark:        in.Remark,
		CreatedBy:     userID,
	}
	if err := s.db.WithContext(ctx).Create(&gs).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetGoodsSettlement(ctx, gs.ID)
}

func (s *Service) UpdateGoodsSettlement(ctx context.Context, id model.ID, in UpdateGoodsSettlementInput) (*model.GoodsSettlement, error) {
	gs, err := s.GetGoodsSettlement(ctx, id)
	if err != nil {
		return nil, err
	}
	if gs.Status == "settled" {
		return nil, errors.New("已结算的货品结算单不可编辑")
	}
	updates := map[string]interface{}{}
	if in.GoodsName != nil {
		if *in.GoodsName == "" {
			return nil, errors.New("货品名称不能为空")
		}
		updates["goods_name"] = *in.GoodsName
	}
	if in.Amount != nil {
		updates["amount"] = *in.Amount
	}
	if in.Status != nil {
		updates["status"] = *in.Status
	}
	if in.ProjectID != nil {
		updates["project_id"] = in.ProjectID
	}
	if in.BatchID != nil {
		updates["batch_id"] = in.BatchID
	}
	if in.CorrelationID != nil {
		updates["correlation_id"] = in.CorrelationID
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if len(updates) == 0 {
		return gs, nil
	}
	if err := s.db.WithContext(ctx).Model(gs).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetGoodsSettlement(ctx, id)
}

func (s *Service) DeleteGoodsSettlement(ctx context.Context, id model.ID) error {
	gs, err := s.GetGoodsSettlement(ctx, id)
	if err != nil {
		return err
	}
	if gs.Status == "settled" {
		return errors.New("已结算的货品结算单不可删除")
	}
	res := s.db.WithContext(ctx).Delete(&model.GoodsSettlement{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if res.Error == nil {
		s.invalidateFinanceCache(ctx)
	}
	return res.Error
}

// SettleGoodsSettlement 将货品结算单状态置为已结算，并记录结算时间
func (s *Service) SettleGoodsSettlement(ctx context.Context, id model.ID) (*model.GoodsSettlement, error) {
	gs, err := s.GetGoodsSettlement(ctx, id)
	if err != nil {
		return nil, err
	}
	if gs.Status == "settled" {
		return nil, errors.New("货品结算单已结算")
	}
	if gs.Status == "cancelled" {
		return nil, errors.New("已取消的货品结算单不可结算")
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(gs).Updates(map[string]interface{}{
		"status":          "settled",
		"settlement_date": now,
	}).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetGoodsSettlement(ctx, id)
}

// ==================== 项目结算 ProjectSettlement ====================

// CreateProjectSettlementInput 创建项目结算入参
type CreateProjectSettlementInput struct {
	SettlementNo string
	ProjectName  string
	ProjectID    *model.ID
	Amount       float64
	Status       string
	CorrelationID *model.ID
	Remark       string
	UserID       model.ID
}

// UpdateProjectSettlementInput 更新项目结算入参
type UpdateProjectSettlementInput struct {
	ProjectName   *string
	ProjectID     *model.ID
	Amount        *float64
	Status        *string
	CorrelationID *model.ID
	Remark        *string
	UserID        model.ID
}

func (s *Service) ListProjectSettlements(ctx context.Context, q query.Page) (*query.Result[model.ProjectSettlement], error) {
	query.NormalizePage(&q)
	dbq := s.db.WithContext(ctx).Model(&model.ProjectSettlement{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.ProjectID != "" {
		dbq = dbq.Where("project_id = ?", q.ProjectID)
	}
	kw := q.Keyword
	if kw == "" {
		kw = q.Search
	}
	if kw != "" {
		dbq = dbq.Where("project_name LIKE ?", "%"+kw+"%")
	}
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.ProjectSettlement
	offset := (q.Page - 1) * q.PageSize
	if err := dbq.Order("created_at DESC").Offset(offset).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	return &query.Result[model.ProjectSettlement]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Service) GetProjectSettlement(ctx context.Context, id model.ID) (*model.ProjectSettlement, error) {
	var ps model.ProjectSettlement
	err := s.db.WithContext(ctx).First(&ps, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ps, nil
}

func (s *Service) CreateProjectSettlement(ctx context.Context, in CreateProjectSettlementInput) (*model.ProjectSettlement, error) {
	if in.ProjectName == "" {
		return nil, errors.New("项目名称不能为空")
	}
	status := in.Status
	if status == "" {
		status = "draft"
	}
	no := in.SettlementNo
	if no == "" {
		var err error
		no, err = docno.Sequential(ctx, s.db, "PS-", &model.ProjectSettlement{}, "settlement_no")
		if err != nil {
			return nil, err
		}
	}
	var userID *model.ID
	if in.UserID != "" {
		uid := in.UserID
		userID = &uid
	}
	ps := model.ProjectSettlement{
		ID:            model.NewUUID(),
		SettlementNo:  no,
		ProjectName:   in.ProjectName,
		ProjectID:     in.ProjectID,
		Amount:        in.Amount,
		Status:        status,
		CorrelationID: in.CorrelationID,
		Remark:        in.Remark,
		CreatedBy:     userID,
	}
	if err := s.db.WithContext(ctx).Create(&ps).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetProjectSettlement(ctx, ps.ID)
}

func (s *Service) UpdateProjectSettlement(ctx context.Context, id model.ID, in UpdateProjectSettlementInput) (*model.ProjectSettlement, error) {
	ps, err := s.GetProjectSettlement(ctx, id)
	if err != nil {
		return nil, err
	}
	if ps.Status == "settled" {
		return nil, errors.New("已结算的项目结算单不可编辑")
	}
	updates := map[string]interface{}{}
	if in.ProjectName != nil {
		if *in.ProjectName == "" {
			return nil, errors.New("项目名称不能为空")
		}
		updates["project_name"] = *in.ProjectName
	}
	if in.ProjectID != nil {
		updates["project_id"] = in.ProjectID
	}
	if in.Amount != nil {
		updates["amount"] = *in.Amount
	}
	if in.Status != nil {
		updates["status"] = *in.Status
	}
	if in.CorrelationID != nil {
		updates["correlation_id"] = in.CorrelationID
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if len(updates) == 0 {
		return ps, nil
	}
	if err := s.db.WithContext(ctx).Model(ps).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetProjectSettlement(ctx, id)
}

func (s *Service) DeleteProjectSettlement(ctx context.Context, id model.ID) error {
	ps, err := s.GetProjectSettlement(ctx, id)
	if err != nil {
		return err
	}
	if ps.Status == "settled" {
		return errors.New("已结算的项目结算单不可删除")
	}
	res := s.db.WithContext(ctx).Delete(&model.ProjectSettlement{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if res.Error == nil {
		s.invalidateFinanceCache(ctx)
	}
	return res.Error
}

// SettleProjectSettlement 将项目结算单状态置为已结算，并记录结算时间
func (s *Service) SettleProjectSettlement(ctx context.Context, id model.ID) (*model.ProjectSettlement, error) {
	ps, err := s.GetProjectSettlement(ctx, id)
	if err != nil {
		return nil, err
	}
	if ps.Status == "settled" {
		return nil, errors.New("项目结算单已结算")
	}
	if ps.Status == "cancelled" {
		return nil, errors.New("已取消的项目结算单不可结算")
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(ps).Updates(map[string]interface{}{
		"status":          "settled",
		"settlement_date": now,
	}).Error; err != nil {
		return nil, err
	}
	s.invalidateFinanceCache(ctx)
	return s.GetProjectSettlement(ctx, id)
}
