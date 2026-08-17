package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	contractdomain "github.com/manufacturing-base/backend-go/internal/domain/contract"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/cachekeys"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")
var ErrInvalidTransition = errors.New("状态流转不合法")

// ContractResponse 增强的合同响应结构
type ContractResponse struct {
	model.Contract
	// 预填充的可读字段名称
	ProjectName   string `json:"project_name,omitempty"`    // 项目名称
	BatchName     string `json:"batch_name,omitempty"`      // 批次名称
	CreatorName   string `json:"creator_name,omitempty"`    // 创建人名称
	PartyName     string `json:"party_name,omitempty"`     // 签约方名称
	MaterialName  string `json:"material_name,omitempty"`   // 物料名称
	ReferenceName string `json:"reference_name,omitempty"` // 关联对象名称
}

type Service struct {
	db          *gorm.DB
	trace       *trace.Service
	cache       *cache.Cache
	signAdapter SignServiceAdapter      // M5 电子签署服务商适配器
	ocrSvc      *ocr.Service            // M6 OCR 服务
}

func NewService(db *gorm.DB, traceSvc *trace.Service, c *cache.Cache) *Service {
	return &Service{db: db, trace: traceSvc, cache: c}
}

// EnrichContractResponse 将 Contract 转换为 ContractResponse，填充可读字段
func (s *Service) EnrichContractResponse(c *model.Contract) *ContractResponse {
	resp := &ContractResponse{Contract: *c}

	// 填充项目名称
	if c.ProjectID != nil {
		var project model.Project
		if err := s.db.Select("name").First(&project, "id = ?", c.ProjectID).Error; err == nil {
			resp.ProjectName = project.Name
		}
	}

	// 填充批次名称
	if c.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.Select("lot_no").First(&batch, "id = ?", c.BatchID).Error; err == nil {
			resp.BatchName = batch.LotNo
		}
	}

	// 填充创建人名称
	if c.CreatedBy != nil {
		var user model.User
		if err := s.db.Select("display_name").First(&user, "id = ?", c.CreatedBy).Error; err == nil {
			resp.CreatorName = user.DisplayName
		}
	}

	// 填充签约方名称（从关联表获取）
	if len(c.Parties) > 0 {
		resp.PartyName = c.Parties[0].PartyName
	}

	// 填充物料名称
	if c.MaterialID != nil {
		var material model.Material
		if err := s.db.Select("name").First(&material, "id = ?", c.MaterialID).Error; err == nil {
			resp.MaterialName = material.Name
		}
	}

	// 填充关联对象名称
	if c.ReferenceID != nil && c.ReferenceType != "" {
		switch c.ReferenceType {
		case "project":
			var project model.Project
			if err := s.db.Select("name").First(&project, "id = ?", c.ReferenceID).Error; err == nil {
				resp.ReferenceName = project.Name
			}
		case "purchase_order":
			var po model.PurchaseOrder
			if err := s.db.Select("purchase_order_no").First(&po, "id = ?", c.ReferenceID).Error; err == nil {
				resp.ReferenceName = po.PurchaseOrderNo
			}
		case "sales_order":
			var so model.SalesOrder
			if err := s.db.Select("sales_order_no").First(&so, "id = ?", c.ReferenceID).Error; err == nil {
				resp.ReferenceName = so.SalesOrderNo
			}
		}
	}

	return resp
}

// EnrichContracts 批量填充合同的可读字段
func (s *Service) EnrichContracts(contracts []model.Contract) []ContractResponse {
	responses := make([]ContractResponse, len(contracts))
	for i := range contracts {
		responses[i] = *s.EnrichContractResponse(&contracts[i])
	}
	return responses
}

type ListQuery struct {
	query.Page
	ContractType  string
	Stage         string
	ReferenceType string
	ReferenceID   string
	View          string
}

type DimensionItem struct {
	Key          string  `json:"key"`
	Label        string  `json:"label"`
	Count        int64   `json:"count"`
	TotalAmount  float64 `json:"total_amount"`
	PendingCount int64   `json:"pending_count"`
	SignedCount  int64   `json:"signed_count"`
}

type Summary struct {
	Total      int64                      `json:"total"`
	ByStatus   map[string]int64           `json:"by_status"`
	ByType     map[string]int64           `json:"by_type"`
	Dimensions map[string][]DimensionItem `json:"dimensions"`
}

func (s *Service) invalidateCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidatePrefixes(ctx, "contracts:", cachekeys.Prefix+"dashboard:summary:")
}

func (s *Service) List(ctx context.Context, q ListQuery) (*query.Result[ContractResponse], error) {
	query.NormalizePage(&q.Page)
	dbq := s.db.WithContext(ctx).Model(&model.Contract{})
	if q.Status != "" {
		dbq = dbq.Where("status = ?", q.Status)
	}
	if q.ContractType != "" {
		dbq = dbq.Where("contract_type = ?", q.ContractType)
	}
	if q.Stage != "" {
		dbq = dbq.Where("stage = ?", q.Stage)
	}
	if q.ReferenceType != "" {
		dbq = dbq.Where("reference_type = ?", q.ReferenceType)
	}
	if q.ReferenceID != "" {
		dbq = dbq.Where("reference_id = ?", q.ReferenceID)
	}
	dbq = s.applyContractSearch(dbq, q.Search, q.Exact, q.SearchField)
	dbq = query.ApplyScope(dbq, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	dbq = s.applyViewFilter(dbq, q.View)
	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.Contract
	offset := (q.Page.Page - 1) * q.Page.PageSize
	if err := dbq.Preload("Parties").Order("created_at DESC").Offset(offset).Limit(q.Page.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	// 填充可读字段
	responses := s.EnrichContracts(items)
	return &query.Result[ContractResponse]{Items: responses, Total: total, Page: q.Page.Page, PageSize: q.Page.PageSize}, nil
}

// applyContractSearch 在合同列表上应用搜索条件，覆盖：
//   - 合同自身字段：contract_no、title、id、contract_type、stage、reference_type、reference_id
//   - 关联签约方：contract_parties.party_name、tax_no
//   - 关联标的：contract_items.item_name、spec_model
//   - 关联项目：projects.code、projects.name
// 支持精确（exact=true）/模糊匹配；field 非空时仅匹配指定字段。
func (s *Service) applyContractSearch(dbq *gorm.DB, search string, exact bool, field string) *gorm.DB {
	if search == "" {
		return dbq
	}
	if exact {
		switch field {
		case "contract_no":
			return dbq.Where("contract_no = ?", search)
		case "title":
			return dbq.Where("title = ?", search)
		case "id":
			return dbq.Where("id = ?", search)
		case "contract_type":
			return dbq.Where("contract_type = ?", search)
		case "stage":
			return dbq.Where("stage = ?", search)
		case "reference_id":
			return dbq.Where("reference_id = ?", search)
		case "correlation_id":
			return dbq.Where("correlation_id = ?", search)
		case "project_id":
			return dbq.Where("project_id = ?", search)
		default:
			return dbq.Where(`contract_no = ? OR title = ? OR id = ? OR contract_type = ? OR stage = ? OR reference_id = ? OR correlation_id = ? OR project_id = ?`,
				search, search, search, search, search, search, search, search)
		}
	}
	like := "%" + search + "%"
	switch field {
	case "contract_no":
		return dbq.Where("contract_no LIKE ?", like)
	case "title":
		return dbq.Where("title LIKE ?", like)
	case "contract_type":
		return dbq.Where("contract_type LIKE ?", like)
	case "stage":
		return dbq.Where("stage LIKE ?", like)
	case "party_name":
		return dbq.Where("EXISTS (SELECT 1 FROM contract_parties cp WHERE cp.contract_id = contracts.id AND cp.party_name LIKE ?)", like)
	case "item_name", "material_name":
		return dbq.Where("EXISTS (SELECT 1 FROM contract_items ci WHERE ci.contract_id = contracts.id AND (ci.item_name LIKE ? OR ci.spec_model LIKE ?))", like, like)
	case "project_code", "project_name":
		return dbq.Where("project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)", like, like)
	default:
		// 跨字段模糊：合同自身 + 签约方 + 标的清单 + 关联项目
		return dbq.Where(
			`contract_no LIKE ? OR title LIKE ? OR contract_type LIKE ? OR stage LIKE ?
			 OR EXISTS (SELECT 1 FROM contract_parties cp WHERE cp.contract_id = contracts.id AND (cp.party_name LIKE ? OR cp.tax_no LIKE ?))
			 OR EXISTS (SELECT 1 FROM contract_items ci WHERE ci.contract_id = contracts.id AND (ci.item_name LIKE ? OR ci.spec_model LIKE ?))
			 OR project_id IN (SELECT id FROM projects WHERE code LIKE ? OR name LIKE ?)`,
			like, like, like, like, like, like, like, like, like, like,
		)
	}
}

func (s *Service) applyViewFilter(dbq *gorm.DB, view string) *gorm.DB {
	switch view {
	case "finance":
		return dbq.Where("contract_type IN ?", []string{"purchase", "sales", "finance", "framework"})
	case "goods":
		return dbq.Where("(material_id IS NOT NULL OR batch_id IS NOT NULL)")
	case "stage":
		return dbq.Where("stage != ''")
	case "project":
		return dbq.Where("project_id IS NOT NULL")
	default:
		return dbq
	}
}

func (s *Service) Get(ctx context.Context, id model.ID) (*ContractResponse, error) {
	var c model.Contract
	err := s.db.WithContext(ctx).Preload("Parties").First(&c, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.EnrichContractResponse(&c), nil
}

type CreateInput struct {
	Title         string
	ContractType  string
	Stage         string
	ReferenceType string
	ReferenceID   *model.ID
	PartyType     string
	PartyID       *model.ID
	MaterialID    *model.ID
	CorrelationID model.ID
	ProjectID     *model.ID
	BatchID       *model.ID
	TotalAmount   float64
	Currency      string
	EffectiveDate *time.Time
	ExpiryDate    *time.Time
	Remark        string
	UserID        model.ID
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*ContractResponse, error) {
	currency := in.Currency
	if currency == "" {
		currency = "CNY"
	}
	contractNo, err := docno.Contract(ctx, s.db, in.ContractType)
	if err != nil {
		return nil, err
	}
	c := model.Contract{
		ID:            model.ID(idgen.ContractID()),
		ContractNo:    contractNo,
		Title:         in.Title,
		ContractType:  in.ContractType,
		Stage:         in.Stage,
		ReferenceType: in.ReferenceType,
		ReferenceID:   in.ReferenceID,
		PartyType:     in.PartyType,
		PartyID:       in.PartyID,
		MaterialID:    in.MaterialID,
		CorrelationID: in.CorrelationID,
		ProjectID:     in.ProjectID,
		BatchID:       in.BatchID,
		TotalAmount:   in.TotalAmount,
		Currency:      currency,
		Status:        "draft",
		EffectiveDate: in.EffectiveDate,
		ExpiryDate:    in.ExpiryDate,
		Remark:        in.Remark,
		CreatedBy:     &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&c).Error; err != nil {
		return nil, err
	}
	corr := c.CorrelationID
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_CREATED",
		AggregateType: "contract",
		AggregateID:   c.ID,
		CorrelationID: &corr,
		UserID:        &in.UserID,
		EventData: map[string]interface{}{
			"contract_no": c.ContractNo,
			"type":        c.ContractType,
		},
	})
	s.invalidateCache(ctx)
	// 填充可读字段后返回
	return s.EnrichContractResponse(&c), nil
}

type UpdateInput struct {
	Title         *string
	TotalAmount   *float64
	EffectiveDate *time.Time
	ExpiryDate    *time.Time
	Remark        *string
}

func (s *Service) Update(ctx context.Context, id model.ID, in UpdateInput) (*ContractResponse, error) {
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.Status != "draft" && c.Status != "pending" {
		return nil, errors.New("仅草稿或待签状态可编辑")
	}
	updates := map[string]interface{}{}
	if in.Title != nil {
		updates["title"] = *in.Title
	}
	if in.TotalAmount != nil {
		updates["total_amount"] = *in.TotalAmount
	}
	if in.EffectiveDate != nil {
		updates["effective_date"] = *in.EffectiveDate
	}
	if in.ExpiryDate != nil {
		updates["expiry_date"] = *in.ExpiryDate
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	if len(updates) == 0 {
		return c, nil
	}
	if err := s.db.WithContext(ctx).Model(&model.Contract{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.invalidateCache(ctx)
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id model.ID) error {
	c, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if c.Status != "draft" {
		return errors.New("仅草稿合同可删除")
	}
	if err := s.db.WithContext(ctx).Delete(&model.Contract{}, "id = ?", id).Error; err != nil {
		return err
	}
	s.invalidateCache(ctx)
	return nil
}

func (s *Service) Transition(ctx context.Context, id model.ID, action string, userID model.ID) (*ContractResponse, error) {
	newStatus, ok := contractdomain.ActionToStatus(action)
	if !ok {
		return nil, errors.New("未知操作")
	}
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !contractdomain.CanTransition(c.Status, newStatus) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, c.Status, newStatus)
	}
	updates := map[string]interface{}{"status": newStatus}
	if newStatus == "signed" {
		now := time.Now()
		updates["sign_date"] = now
	}
	if err := s.db.WithContext(ctx).Model(&model.Contract{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	corr := c.CorrelationID
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_" + newStatus,
		AggregateType: "contract",
		AggregateID:   id,
		CorrelationID: &corr,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"from":   c.Status,
			"to":     newStatus,
			"action": action,
		},
	})
	s.invalidateCache(ctx)
	return s.Get(ctx, id)
}

func (s *Service) Summary(ctx context.Context, q ListQuery) (*Summary, error) {
	if s.cache != nil {
		key := fmt.Sprintf("contracts:summary:%s:%s:%s:%s:%s", q.View, q.ProjectID, q.BatchID, q.CorrelationID, q.Status)
		var result Summary
		err := s.cache.GetJSON(ctx, key, &result, cache.TTLList, func() ([]byte, error) {
			r, err := s.summaryDB(ctx, q)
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
	return s.summaryDB(ctx, q)
}

func (s *Service) summaryDB(ctx context.Context, q ListQuery) (*Summary, error) {
	base := s.db.WithContext(ctx).Model(&model.Contract{})
	base = query.ApplyScope(base, query.ScopeFromQuery(q.ProjectID, q.BatchID, q.CorrelationID))
	if q.Status != "" {
		base = base.Where("status = ?", q.Status)
	}
	base = s.applyViewFilter(base, q.View)

	var total int64
	dberr.LogWarn("contract summary count total", base.Count(&total).Error)

	byStatus := map[string]int64{}
	type statusRow struct {
		Status string
		Count  int64
	}
	var statusRows []statusRow
	dberr.LogWarn("contract summary group by status",
		base.Session(&gorm.Session{}).Select("status, count(*) as count").Group("status").Scan(&statusRows).Error)
	for _, r := range statusRows {
		byStatus[r.Status] = r.Count
	}

	byType := map[string]int64{}
	type typeRow struct {
		ContractType string
		Count        int64
	}
	var typeRows []typeRow
	dberr.LogWarn("contract summary group by type",
		base.Session(&gorm.Session{}).Select("contract_type, count(*) as count").Group("contract_type").Scan(&typeRows).Error)
	for _, r := range typeRows {
		byType[r.ContractType] = r.Count
	}

	dimensions := map[string][]DimensionItem{}
	dimensions["project"] = s.aggregateDimension(ctx, base, "project_id", "project")
	dimensions["goods"] = s.aggregateGoods(ctx, base)
	dimensions["stage"] = s.aggregateDimension(ctx, base, "stage", "stage")
	dimensions["finance"] = s.aggregateFinance(ctx, base)

	return &Summary{
		Total:      total,
		ByStatus:   byStatus,
		ByType:     byType,
		Dimensions: dimensions,
	}, nil
}

func (s *Service) aggregateDimension(ctx context.Context, base *gorm.DB, column, dimKey string) []DimensionItem {
	type row struct {
		Key         string
		Count       int64
		TotalAmount float64
	}
	var rows []row
	q := base.Session(&gorm.Session{}).
		Select(fmt.Sprintf("%s as `key`, count(*) as count, coalesce(sum(total_amount),0) as total_amount", column)).
		Where(fmt.Sprintf("%s IS NOT NULL AND %s != ''", column, column)).
		Group(column)
	if err := q.Scan(&rows).Error; err != nil {
		return nil
	}

	// Batch load project names to avoid N+1 queries
	projectNames := make(map[string]string)
	if dimKey == "project" && len(rows) > 0 {
		projectIDs := make([]model.ID, 0, len(rows))
		for _, r := range rows {
			projectIDs = append(projectIDs, model.ID(r.Key))
		}
		var projects []model.Project
		if err := s.db.WithContext(ctx).Where("id IN ?", projectIDs).Find(&projects).Error; err == nil {
			for _, p := range projects {
				projectNames[p.ID.String()] = p.Name
			}
		}
	}

	items := make([]DimensionItem, 0, len(rows))
	for _, r := range rows {
		label := r.Key
		if dimKey == "stage" {
			label = stageLabel(r.Key)
		} else if dimKey == "project" {
			if name, ok := projectNames[r.Key]; ok {
				label = name
			}
		}
		pending, signed := s.countByStatusForKey(base, column, r.Key)
		items = append(items, DimensionItem{
			Key: r.Key, Label: label, Count: r.Count,
			TotalAmount: r.TotalAmount, PendingCount: pending, SignedCount: signed,
		})
	}
	return items
}

func (s *Service) aggregateGoods(ctx context.Context, base *gorm.DB) []DimensionItem {
	type row struct {
		MaterialID  *model.ID
		BatchID     *model.ID
		Count       int64
		TotalAmount float64
	}
	var rows []row
	if err := base.Session(&gorm.Session{}).
		Select("material_id, batch_id, count(*) as count, coalesce(sum(total_amount),0) as total_amount").
		Where("material_id IS NOT NULL OR batch_id IS NOT NULL").
		Group("material_id, batch_id").
		Scan(&rows).Error; err != nil {
		return nil
	}

	// Batch load materials and batches to avoid N+1 queries
	materialIDs := make(map[model.ID]bool)
	batchIDs := make(map[model.ID]bool)
	for _, r := range rows {
		if r.MaterialID != nil {
			materialIDs[*r.MaterialID] = true
		}
		if r.BatchID != nil {
			batchIDs[*r.BatchID] = true
		}
	}
	materialNames := make(map[string]string)
	if len(materialIDs) > 0 {
		matIDs := make([]model.ID, 0, len(materialIDs))
		for id := range materialIDs {
			matIDs = append(matIDs, id)
		}
		var materials []model.Material
		if err := s.db.WithContext(ctx).Where("id IN ?", matIDs).Find(&materials).Error; err == nil {
			for _, m := range materials {
				materialNames[m.ID.String()] = m.Name
			}
		}
	}
	batchMap := make(map[string]*model.GoodsBatch)
	if len(batchIDs) > 0 {
		bIDs := make([]model.ID, 0, len(batchIDs))
		for id := range batchIDs {
			bIDs = append(bIDs, id)
		}
		var batches []model.GoodsBatch
		if err := s.db.WithContext(ctx).Where("id IN ?", bIDs).Find(&batches).Error; err == nil {
			for i := range batches {
				batchMap[batches[i].ID.String()] = &batches[i]
			}
		}
	}

	items := make([]DimensionItem, 0, len(rows))
	for _, r := range rows {
		key := ""
		label := ""
		if r.MaterialID != nil {
			key = r.MaterialID.String()
			if name, ok := materialNames[key]; ok {
				label = name
			}
		}
		if key == "" && r.BatchID != nil {
			bKey := r.BatchID.String()
			key = bKey
			if batch, ok := batchMap[bKey]; ok {
				label = batch.LotNo
				if batch.MaterialID != nil {
					if matName, ok := materialNames[batch.MaterialID.String()]; ok {
						label = matName + " (" + batch.LotNo + ")"
					}
				}
			}
		}
		if key == "" {
			continue
		}
		items = append(items, DimensionItem{
			Key: key, Label: label, Count: r.Count, TotalAmount: r.TotalAmount,
		})
	}
	return items
}

func (s *Service) aggregateFinance(ctx context.Context, base *gorm.DB) []DimensionItem {
	type row struct {
		ContractType string
		Count        int64
		TotalAmount  float64
	}
	var rows []row
	_ = base.Session(&gorm.Session{}).
		Select("contract_type, count(*) as count, coalesce(sum(total_amount),0) as total_amount").
		Where("contract_type IN ?", []string{"purchase", "sales", "finance", "framework"}).
		Group("contract_type").
		Scan(&rows).Error

	typeLabels := map[string]string{
		"purchase": "采购合同", "sales": "销售合同", "finance": "财务合同", "framework": "框架合同",
	}
	items := make([]DimensionItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, DimensionItem{
			Key: r.ContractType, Label: typeLabels[r.ContractType], Count: r.Count, TotalAmount: r.TotalAmount,
		})
	}
	return items
}

func (s *Service) countByStatusForKey(base *gorm.DB, column, key string) (pending, signed int64) {
	dberr.LogWarn("contract count pending by key",
		base.Session(&gorm.Session{}).Where(column+" = ? AND status IN ?", key, []string{"draft", "pending"}).Count(&pending).Error)
	dberr.LogWarn("contract count signed by key",
		base.Session(&gorm.Session{}).Where(column+" = ? AND status IN ?", key, []string{"signed", "executing"}).Count(&signed).Error)
	return
}

func stageLabel(key string) string {
	labels := map[string]string{
		"procurement": "原料采购", "production": "生产制造", "quality": "质量检验",
		"outbound": "出库备运", "shipping": "物流发货", "delivery-receipt": "签收入库",
		"installation": "安装调试", "acceptance": "验收上线", "assets": "资产管理",
	}
	if l, ok := labels[key]; ok {
		return l
	}
	return key
}

// EnsureFromPurchaseOrder 采购审批通过后自动创建采购合同草稿
func (s *Service) EnsureFromPurchaseOrder(ctx context.Context, order *model.PurchaseOrder, userID model.ID) error {
	if order == nil {
		return nil
	}
	var existing int64
	s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("reference_type = ? AND reference_id = ?", "purchase_order", order.ID).
		Count(&existing)
	if existing > 0 {
		return nil
	}
	var materialID *model.ID
	if len(order.Items) > 0 {
		materialID = &order.Items[0].MaterialID
	}
	refID := order.ID
	supID := order.SupplierID
	_, err := s.Create(ctx, CreateInput{
		Title:         fmt.Sprintf("采购合同 - %s", order.PurchaseOrderNo),
		ContractType:  "purchase",
		Stage:         "procurement",
		ReferenceType: "purchase_order",
		ReferenceID:   &refID,
		PartyType:     "supplier",
		PartyID:       &supID,
		MaterialID:    materialID,
		CorrelationID: order.CorrelationID,
		ProjectID:     order.ProjectID,
		BatchID:       order.BatchID,
		TotalAmount:   order.TotalAmount,
		UserID:        userID,
	})
	return err
}

// EnsureFromSalesOrder 销售订单确认后自动创建销售合同草稿
func (s *Service) EnsureFromSalesOrder(ctx context.Context, order *model.SalesOrder, userID model.ID) error {
	if order == nil {
		return nil
	}
	var existing int64
	s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("reference_type = ? AND reference_id = ?", "sales_order", order.ID).
		Count(&existing)
	if existing > 0 {
		return nil
	}
	refID := order.ID
	custID := order.CustomerID
	_, err := s.Create(ctx, CreateInput{
		Title:         fmt.Sprintf("销售合同 - %s", order.SalesOrderNo),
		ContractType:  "sales",
		Stage:         "shipping",
		ReferenceType: "sales_order",
		ReferenceID:   &refID,
		PartyType:     "customer",
		PartyID:       &custID,
		CorrelationID: order.CorrelationID,
		ProjectID:     order.ProjectID,
		BatchID:       order.BatchID,
		TotalAmount:   order.TotalAmount,
		UserID:        userID,
	})
	return err
}

// EnsureFromFieldDocument 现场模块确认后创建服务/验收类合同
func (s *Service) EnsureFromFieldDocument(ctx context.Context, doc *model.FieldDocument, userID model.ID) error {
	if doc == nil {
		return nil
	}
	var existing int64
	s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("reference_type = ? AND reference_id = ?", "field_document", doc.ID).
		Count(&existing)
	if existing > 0 {
		return nil
	}
	contractType := "service"
	stage := doc.ModuleType
	switch doc.ModuleType {
	case "installation":
		contractType = "installation"
	case "acceptance":
		contractType = "acceptance"
	case "delivery_receipt":
		contractType = "service"
		stage = "delivery-receipt"
	}
	var materialID *model.ID
	if doc.BatchID != nil {
		var batch model.GoodsBatch
		if err := s.db.WithContext(ctx).First(&batch, "id = ?", *doc.BatchID).Error; err == nil {
			materialID = batch.MaterialID
		}
	}
	refID := doc.ID
	_, err := s.Create(ctx, CreateInput{
		Title:         fmt.Sprintf("%s合同 - %s", stageLabel(stage), doc.FieldDocNo),
		ContractType:  contractType,
		Stage:         stage,
		ReferenceType: "field_document",
		ReferenceID:   &refID,
		MaterialID:    materialID,
		CorrelationID: doc.CorrelationID,
		ProjectID:     doc.ProjectID,
		BatchID:       doc.BatchID,
		UserID:        userID,
	})
	return err
}

// EnsureFromInvoice 发票创建时关联财务合同
func (s *Service) EnsureFromInvoice(ctx context.Context, inv *model.Invoice, userID model.ID) error {
	if inv == nil {
		return nil
	}
	var existing int64
	s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("reference_type = ? AND reference_id = ?", "invoice", inv.ID).
		Count(&existing)
	if existing > 0 {
		return nil
	}

	// 根据发票方向确定合同阶段：销项发票→sales，进项发票→procurement
	stage := "procurement"
	if inv.InvoiceDirection == "sales" {
		stage = "sales"
	}

	refID := inv.ID
	corr := derefID(inv.CorrelationID)
	_, err := s.Create(ctx, CreateInput{
		Title:         fmt.Sprintf("财务合同 - %s", inv.InvoiceNo),
		ContractType:  "finance",
		Stage:         stage,
		ReferenceType: "invoice",
		ReferenceID:   &refID,
		PartyType:     "customer",
		PartyID:       inv.CustomerID,
		CorrelationID: corr,
		ProjectID:     inv.ProjectID,
		BatchID:       inv.BatchID,
		TotalAmount:   inv.TotalAmount,
		UserID:        userID,
	})
	return err
}

func derefID(p *model.ID) model.ID {
	if p == nil || p.IsEmpty() {
		return model.NewUUID()
	}
	return *p
}
