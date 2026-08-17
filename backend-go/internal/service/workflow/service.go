package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
	projsvc "github.com/manufacturing-base/backend-go/internal/service/project"
	"github.com/manufacturing-base/backend-go/internal/service/quality"
	"github.com/manufacturing-base/backend-go/internal/service/settings"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/service/warehouse"
	"gorm.io/gorm"
)

// Service 跨模块业务联动编排
type Service struct {
	db      *gorm.DB
	wh      *warehouse.Service
	qual    *quality.Service
	trace   *trace.Service
	project *projsvc.Service
}

func NewService(db *gorm.DB, wh *warehouse.Service, qual *quality.Service, traceSvc *trace.Service, project *projsvc.Service) *Service {
	return &Service{db: db, wh: wh, qual: qual, trace: traceSvc, project: project}
}

func (s *Service) advanceBatch(ctx context.Context, batchID *model.ID, stage string, userID model.ID) {
	if s.project == nil || batchID == nil || batchID.IsEmpty() || stage == "" {
		return
	}
	_, _ = s.project.AdvanceBatchStage(ctx, *batchID, stage, userID)
}

func (s *Service) OnPurchaseReceived(ctx context.Context, orderID model.ID, userID model.ID) error {
	var order model.PurchaseOrder
	if err := s.db.WithContext(ctx).Preload("Items").First(&order, "id = ?", orderID).Error; err != nil {
		return err
	}
	rawWh, err := s.findWarehouseByCode(ctx, "RAW")
	if err != nil {
		return err
	}

	var tpl model.QualityTemplate
	tplErr := s.db.WithContext(ctx).Where("template_type = ? AND is_default = ?", "IQC", true).First(&tpl).Error

	for _, item := range order.Items {
		lotNo := item.LotNo
		if lotNo == "" {
			lotNo = fmt.Sprintf("PO-%s", order.PurchaseOrderNo)
		}
		_, err := s.wh.Receipt(ctx, warehouse.StockMovementInput{
			MaterialID:    item.MaterialID,
			WarehouseID:   rawWh.ID,
			LotNo:         lotNo,
			Quantity:      item.Quantity,
			SourceType:    "purchase_order",
			SourceID:      &order.ID,
			ReferenceNo:   order.PurchaseOrderNo,
			CorrelationID: &order.CorrelationID,
			UserID:        userID,
		})
		if err != nil {
			log.Printf("workflow: 采购入库失败 material=%s: %v", item.MaterialID, err)
			continue
		}

		if tplErr == nil {
			var pending int64
			dberr.LogWarn("workflow count pending IQC",
				s.db.WithContext(ctx).Model(&model.QualityInspection{}).
					Where("inspection_type = ? AND source_type = ? AND source_id = ? AND result = ?",
						"IQC", "purchase_order", order.ID, "pending").
					Count(&pending).Error)
			if pending > 0 {
				continue
			}
			corr := order.CorrelationID
			_, _ = s.qual.CreatePendingInspection(ctx, quality.CreateInspectionInput{
				TemplateID:     &tpl.ID,
				InspectionType: "IQC",
				SourceType:     "purchase_order",
				SourceID:       order.ID,
				CorrelationID:  &corr,
				ProjectID:      order.ProjectID,
				BatchID:        order.BatchID,
				InspectorID:    userID,
				Remark:         fmt.Sprintf("采购收货自动创建 IQC - 物料批次 %s", lotNo),
			})
		}
	}

	s.advanceBatch(ctx, order.BatchID, "quality_incoming", userID)

	return s.trace.Record(ctx, trace.RecordInput{
		EventType:     "WORKFLOW_PURCHASE_RECEIVED",
		AggregateType: "purchase_order",
		AggregateID:   orderID,
		CorrelationID: &order.CorrelationID,
		UserID:        &userID,
		EventData:     map[string]string{"action": "auto_receipt_and_iqc"},
	})
}

func (s *Service) OnProductionStart(ctx context.Context, orderID model.ID, userID model.ID) error {
	var order model.ProductionOrder
	if err := s.db.WithContext(ctx).First(&order, "id = ?", orderID).Error; err != nil {
		return err
	}
	if order.BOMID == nil {
		return nil
	}
	var items []model.BOMItem
	if err := s.db.WithContext(ctx).Where("bom_id = ?", *order.BOMID).Find(&items).Error; err != nil {
		return err
	}
	rawWh, err := s.findWarehouseByCode(ctx, "RAW")
	if err != nil {
		return err
	}
	for _, bi := range items {
		qty := bi.Quantity * float64(order.PlannedQty)
		_, err := s.wh.Issue(ctx, warehouse.StockMovementInput{
			MaterialID:    bi.MaterialID,
			WarehouseID:   rawWh.ID,
			LotNo:         "LOT001",
			Quantity:      qty,
			SourceType:    "production_order",
			SourceID:      &order.ID,
			ReferenceNo:   order.ProductionOrderNo,
			CorrelationID: &order.CorrelationID,
			UserID:        userID,
		})
		if err != nil {
			log.Printf("workflow: 生产领料失败 material=%s: %v", bi.MaterialID, err)
		}
	}
	s.advanceBatch(ctx, order.BatchID, "production", userID)
	return s.trace.Record(ctx, trace.RecordInput{
		EventType:     "WORKFLOW_PRODUCTION_MATERIAL_ISSUED",
		AggregateType: "production_order",
		AggregateID:   orderID,
		CorrelationID: &order.CorrelationID,
		UserID:        &userID,
		EventData:     map[string]interface{}{"bom_id": order.BOMID},
	})
}

func (s *Service) OnProductionComplete(ctx context.Context, orderID model.ID, userID model.ID) error {
	var order model.ProductionOrder
	if err := s.db.WithContext(ctx).First(&order, "id = ?", orderID).Error; err != nil {
		return err
	}
	fgWh, err := s.findWarehouseByCode(ctx, "FG")
	if err != nil {
		return err
	}
	matID, err := s.resolveFinishedMaterialID(ctx, order.ProductID)
	if err != nil {
		return err
	}
	lotNo := fmt.Sprintf("FG-%s", order.ProductionOrderNo)
	qty := float64(order.PlannedQty)
	if order.ActualQty > 0 {
		qty = float64(order.ActualQty)
	}
	corr := order.CorrelationID
	_, _ = s.wh.Receipt(ctx, warehouse.StockMovementInput{
		MaterialID:    matID,
		WarehouseID:   fgWh.ID,
		LotNo:         lotNo,
		Quantity:      qty,
		SourceType:    "production_order",
		SourceID:      &order.ID,
		ReferenceNo:   order.ProductionOrderNo,
		CorrelationID: &corr,
		UserID:        userID,
	})

	var tpl model.QualityTemplate
	if err := s.db.WithContext(ctx).Where("template_type = ? AND is_default = ?", "FQC", true).First(&tpl).Error; err == nil {
		var pending int64
		dberr.LogWarn("workflow count pending FQC",
			s.db.WithContext(ctx).Model(&model.QualityInspection{}).
				Where("inspection_type = ? AND source_type = ? AND source_id = ? AND result = ?",
					"FQC", "production_order", order.ID, "pending").
				Count(&pending).Error)
		if pending == 0 {
			_, _ = s.qual.CreatePendingInspection(ctx, quality.CreateInspectionInput{
				TemplateID:     &tpl.ID,
				InspectionType: "FQC",
				SourceType:     "production_order",
				SourceID:       order.ID,
				CorrelationID:  &corr,
				ProjectID:      order.ProjectID,
				BatchID:        order.BatchID,
				InspectorID:    userID,
				Remark:         fmt.Sprintf("生产完工自动创建 FQC - %s", order.ProductionOrderNo),
			})
		}
	}

	s.advanceBatch(ctx, order.BatchID, "quality_final", userID)

	return s.trace.Record(ctx, trace.RecordInput{
		EventType:     "WORKFLOW_PRODUCTION_FINISHED_GOODS",
		AggregateType: "production_order",
		AggregateID:   orderID,
		CorrelationID: &order.CorrelationID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"product_id": order.ProductID,
			"quantity":   order.PlannedQty,
			"warehouse":  "FG",
		},
	})
}

func (s *Service) OnInspectionPassed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error {
	if insp.Result != "pass" || insp.CorrelationID == nil {
		return nil
	}
	corr := *insp.CorrelationID
	switch insp.InspectionType {
	case "IQC":
		// 来料检验合格 → 推进到生产工序
		// 携带上游节点业务主键：采购订单ID → 检验报告ID
		s.advanceBatch(ctx, insp.BatchID, "production", userID)
		// 记录追溯事件：检验合格，携带采购订单ID和检验报告ID
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORKFLOW_IQC_PASSED",
			AggregateType: "quality_inspection",
			AggregateID:   insp.ID,
			CorrelationID: &corr,
			UserID:        &userID,
			EventData: map[string]interface{}{
				"inspection_no": insp.InspectionNo,
				"source_type":   insp.SourceType,
				"source_id":     insp.SourceID.String(),
				"result":        "pass",
				"next_stage":    "production",
			},
		})
	case "FQC":
		// 成品检验合格 → 推进到出库工序
		// 携带上游节点业务主键：生产批次号 → 成品检验报告ID
		var existing int64
		dberr.LogWarn("workflow count existing outbound",
			s.db.WithContext(ctx).Model(&model.OutboundOrder{}).
				Where("correlation_id = ? AND status NOT IN ?", corr, []string{"cancelled"}).
				Count(&existing).Error)
		if existing == 0 {
			fgWh, whErr := s.findWarehouseByCode(ctx, "FG")
			matID := s.resolveInspectionMaterial(ctx, insp)
			if whErr == nil && !matID.IsEmpty() {
				lotNo := fmt.Sprintf("FG-%s", insp.InspectionNo)
				if insp.SourceType == "production_order" {
					var po model.ProductionOrder
					if err := s.db.WithContext(ctx).First(&po, "id = ?", insp.SourceID).Error; err == nil {
						lotNo = fmt.Sprintf("FG-%s", po.ProductionOrderNo)
					}
				}
				qty := 1.0
				if insp.SourceType == "production_order" {
					var po model.ProductionOrder
					if err := s.db.WithContext(ctx).Select("planned_qty, actual_qty").First(&po, "id = ?", insp.SourceID).Error; err == nil {
						if po.ActualQty > 0 {
							qty = float64(po.ActualQty)
						} else if po.PlannedQty > 0 {
							qty = float64(po.PlannedQty)
						}
					}
				}
				obNo, err := docno.OutboundOrder(ctx, s.db)
				if err != nil {
					log.Printf("workflow: generate outbound no: %v", err)
				} else {
					ob := model.OutboundOrder{
						ID:              model.ID(idgen.OutboundOrderID()),
						OutboundOrderNo: obNo,
						ProjectID:       insp.ProjectID,
						BatchID:         insp.BatchID,
						CorrelationID:   corr,
						MaterialID:      matID,
						WarehouseID:     fgWh.ID,
						Quantity:        qty,
						LotNo:           lotNo,
						Status:          "draft",
						Remark:          "FQC 合格自动创建出库单",
						CreatedBy:       &userID,
					}
					dberr.LogWarn("workflow create outbound for FQC", s.db.WithContext(ctx).Create(&ob).Error)
				}
			}
		}
		s.advanceBatch(ctx, insp.BatchID, "outbound", userID)
		// 记录追溯事件：成品检验合格，携带生产批次号和成品检验报告ID
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORKFLOW_FQC_PASSED",
			AggregateType: "quality_inspection",
			AggregateID:   insp.ID,
			CorrelationID: &corr,
			UserID:        &userID,
			EventData: map[string]interface{}{
				"inspection_no": insp.InspectionNo,
				"source_type":   insp.SourceType,
				"source_id":     insp.SourceID.String(),
				"result":        "pass",
				"next_stage":    "outbound",
			},
		})
	}
	return nil
}

// OnInspectionFailed 质检不合格时的阻断逻辑
// 检验不合格时，禁止进入下一工序，冻结对应采购订单，禁止流入生产环节
func (s *Service) OnInspectionFailed(ctx context.Context, insp *model.QualityInspection, userID model.ID) error {
	if insp.Result != "fail" || insp.CorrelationID == nil {
		return nil
	}
	corr := *insp.CorrelationID

	switch insp.InspectionType {
	case "IQC":
		// 来料检验不合格 → 阻断进入生产工序
		// 冻结对应采购订单，禁止流入生产环节
		if insp.SourceType == "purchase_order" {
			dberr.LogWarn("workflow freeze purchase_order on IQC failed",
				s.db.WithContext(ctx).Model(&model.PurchaseOrder{}).
					Where("id = ?", insp.SourceID).
					Update("remark", "来料检验不合格，已冻结。请前往【质量检验】处理后再重新采购或退货。").Error)
		}
		// 推进批次到rejected状态（阻断状态）
		s.advanceBatch(ctx, insp.BatchID, "rejected", userID)
		// 记录追溯事件：检验不合格，阻断流程
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORKFLOW_IQC_FAILED_BLOCKED",
			AggregateType: "quality_inspection",
			AggregateID:   insp.ID,
			CorrelationID: &corr,
			UserID:        &userID,
			EventData: map[string]interface{}{
				"inspection_no": insp.InspectionNo,
				"source_type":   insp.SourceType,
				"source_id":     insp.SourceID.String(),
				"result":        "fail",
				"defect_count":  insp.DefectCount,
				"action":        "blocked",
				"reason":        "来料检验不合格，禁止进入生产环节",
			},
		})
	case "FQC":
		// 成品检验不合格 → 阻断进入出库工序
		// 推进批次到rejected状态（阻断状态）
		s.advanceBatch(ctx, insp.BatchID, "rejected", userID)
		// 记录追溯事件：成品检验不合格，阻断流程
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORKFLOW_FQC_FAILED_BLOCKED",
			AggregateType: "quality_inspection",
			AggregateID:   insp.ID,
			CorrelationID: &corr,
			UserID:        &userID,
			EventData: map[string]interface{}{
				"inspection_no": insp.InspectionNo,
				"source_type":   insp.SourceType,
				"source_id":     insp.SourceID.String(),
				"result":        "fail",
				"defect_count":  insp.DefectCount,
				"action":        "blocked",
				"reason":        "成品检验不合格，禁止进入出库环节",
			},
		})
	}
	return nil
}

func (s *Service) resolveInspectionMaterial(ctx context.Context, insp *model.QualityInspection) model.ID {
	switch insp.SourceType {
	case "production_order":
		var po model.ProductionOrder
		if err := s.db.WithContext(ctx).Select("product_id").First(&po, "id = ?", insp.SourceID).Error; err == nil {
			if matID, err := s.resolveFinishedMaterialID(ctx, po.ProductID); err == nil {
				return matID
			}
		}
	case "purchase_order":
		var item model.PurchaseOrderItem
		if err := s.db.WithContext(ctx).Where("order_id = ?", insp.SourceID).First(&item).Error; err == nil {
			return item.MaterialID
		}
	}
	var mat model.Material
	if err := s.db.WithContext(ctx).Order("created_at ASC").First(&mat).Error; err == nil {
		return mat.ID
	}
	return model.ID("")
}

func (s *Service) OnShipmentDelivered(ctx context.Context, shipmentID model.ID, userID model.ID) (*model.Invoice, error) {
	var ship model.Shipment
	if err := s.db.WithContext(ctx).Preload("SalesOrder").First(&ship, "id = ?", shipmentID).Error; err != nil {
		return nil, err
	}

	var invCount int64
	dberr.LogWarn("workflow count invoices by shipment",
		s.db.WithContext(ctx).Model(&model.Invoice{}).Where("correlation_id = ?", ship.CorrelationID).Count(&invCount).Error)

	var inv *model.Invoice
	if invCount == 0 {
		var customerID *model.ID
		totalAmount := 0.0
		if ship.SalesOrder != nil {
			customerID = &ship.SalesOrder.CustomerID
			totalAmount = ship.SalesOrder.TotalAmount
		} else {
			var so model.SalesOrder
			if err := s.db.WithContext(ctx).Where("correlation_id = ?", ship.CorrelationID).Order("created_at DESC").First(&so).Error; err == nil {
				customerID = &so.CustomerID
				totalAmount = so.TotalAmount
			}
		}
		if customerID == nil || totalAmount <= 0 {
			s.ensureFieldDocument(ctx, "installation", ship.CorrelationID, ship.ProjectID, ship.BatchID, "planned", map[string]interface{}{
				"shipment_id": ship.ID.String(),
				"shipment_no": ship.ShipmentNo,
			}, userID)
			s.advanceBatch(ctx, ship.BatchID, "installation", userID)
			return nil, nil
		}
		invNo, err := docno.Invoice(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.si_prefix", "SI"))
		if err != nil {
			return nil, err
		}
		taxRate := 0.13
		amountExclTax := round2(totalAmount / (1 + taxRate))
		taxAmount := round2(totalAmount - amountExclTax)
		now := time.Now()
		due := now.AddDate(0, 0, 30)
		issueDate := now
		created := model.Invoice{
			ID:               model.ID(idgen.InvoiceID()),
			InvoiceNo:        invNo,
			InvoiceType:      "sales",
			ReferenceType:    "shipment",
			ReferenceID:      shipmentID,
			CorrelationID:    &ship.CorrelationID,
			ProjectID:        ship.ProjectID,
			BatchID:          ship.BatchID,
			CustomerID:       customerID,
			TotalAmount:      totalAmount,
			TaxRate:          taxRate,
			AmountExclTax:    amountExclTax,
			TaxAmount:        taxAmount,
			Status:           "draft",
			IssueDate:        &issueDate,
			DueDate:          &due,
			CreatedBy:        &userID,
		}
		if err := s.db.WithContext(ctx).Create(&created).Error; err != nil {
			return nil, err
		}
		inv = &created
		_ = s.trace.Record(ctx, trace.RecordInput{
			EventType:     "WORKFLOW_INVOICE_AUTO_CREATED",
			AggregateType: "invoice",
			AggregateID:   created.ID,
			CorrelationID: &ship.CorrelationID,
			UserID:        &userID,
			EventData:     created,
		})
	}

	s.ensureFieldDocument(ctx, "installation", ship.CorrelationID, ship.ProjectID, ship.BatchID, "planned", map[string]interface{}{
		"shipment_id": ship.ID.String(),
		"shipment_no": ship.ShipmentNo,
	}, userID)
	s.advanceBatch(ctx, ship.BatchID, "installation", userID)
	return inv, nil
}

// OnOutboundConfirmed 出库确认：扣减库存并自动创建发货单（若链路中尚无在途发货）
func (s *Service) OnOutboundConfirmed(ctx context.Context, ob *model.OutboundOrder, userID model.ID) (*model.Shipment, error) {
	obID := ob.ID
	corr := ob.CorrelationID
	_, err := s.wh.Issue(ctx, warehouse.StockMovementInput{
		MaterialID:    ob.MaterialID,
		WarehouseID:   ob.WarehouseID,
		LotNo:         ob.LotNo,
		Quantity:      ob.Quantity,
		SourceType:    "outbound_order",
		SourceID:      &obID,
		ReferenceNo:   ob.OutboundOrderNo,
		CorrelationID: &corr,
		UserID:        userID,
	})
	if err != nil {
		return nil, err
	}

	var existing int64
	dberr.LogWarn("workflow count existing shipments",
		s.db.WithContext(ctx).Model(&model.Shipment{}).
			Where("correlation_id = ? AND status NOT IN ?", ob.CorrelationID, []string{"delivered", "closed"}).
			Count(&existing).Error)
	if existing > 0 {
		return nil, nil
	}

	no, err := docno.Sequential(ctx, s.db, settings.Prefix(ctx, s.db, "numbering.sh_prefix", "SH"), &model.Shipment{}, "shipment_no")
	if err != nil {
		return nil, err
	}
	trackingNo, err := docno.Tracking(ctx, s.db)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ship := model.Shipment{
		ID:            model.ID(idgen.ShipmentID()),
		ShipmentNo:    no,
		CorrelationID: ob.CorrelationID,
		ProjectID:     ob.ProjectID,
		BatchID:       ob.BatchID,
		Carrier:       "",
		TrackingNo:    trackingNo,
		Status:        "created",
		ShippingDate:  &now,
		CreatedBy:     &userID,
	}
	var so model.SalesOrder
	if err := s.db.WithContext(ctx).Where("correlation_id = ?", ob.CorrelationID).First(&so).Error; err != nil {
		dberr.LogWarn("workflow fallback find earliest sales_order",
			s.db.WithContext(ctx).Order("created_at ASC").First(&so).Error)
	}
	if !so.ID.IsEmpty() {
		ship.SalesOrderID = &so.ID
	}
	if err := s.db.WithContext(ctx).Create(&ship).Error; err != nil {
		return nil, err
	}
	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "WORKFLOW_SHIPMENT_FROM_OUTBOUND",
		AggregateType: "shipment",
		AggregateID:   ship.ID,
		CorrelationID: &ob.CorrelationID,
		UserID:        &userID,
		EventData:     ship,
	})
	return &ship, nil
}

func (s *Service) OnDeliveryReceiptConfirmed(ctx context.Context, doc *model.FieldDocument, userID model.ID) error {
	wipWh, err := s.findWarehouseByCode(ctx, "WIP")
	if err != nil {
		wipWh, err = s.findWarehouseByCode(ctx, "FG")
	}
	if err != nil {
		return err
	}
	var product model.Product
	matID := model.ID("")
	if err := s.db.WithContext(ctx).Order("created_at ASC").First(&product).Error; err == nil {
		matID = product.ID
	} else {
		var mat model.Material
		if err := s.db.WithContext(ctx).Order("created_at ASC").First(&mat).Error; err == nil {
			matID = mat.ID
		}
	}
	if !matID.IsEmpty() && wipWh != nil {
		qty := 1.0
		if doc.Extra != nil {
			if v, ok := doc.Extra["received_qty"].(float64); ok && v > 0 {
				qty = v
			}
		}
		corr := doc.CorrelationID
		_, _ = s.wh.Receipt(ctx, warehouse.StockMovementInput{
			MaterialID:    matID,
			WarehouseID:   wipWh.ID,
			LotNo:         fmt.Sprintf("PRJ-%s", doc.FieldDocNo),
			Quantity:      qty,
			SourceType:    "field_document",
			ReferenceNo:   doc.FieldDocNo,
			CorrelationID: &corr,
			UserID:        userID,
		})
	}
	s.ensureFieldDocument(ctx, "asset", doc.CorrelationID, doc.ProjectID, doc.BatchID, "active", map[string]interface{}{
		"asset_name":         "产线设备资产",
		"asset_value":        99999,
		"depreciation_years": 5,
		"delivery_receipt_id": doc.ID.String(),
	}, userID)
	s.advanceBatch(ctx, doc.BatchID, "assets", userID)
	return nil
}

func (s *Service) OnInstallationComplete(ctx context.Context, doc *model.FieldDocument, userID model.ID) error {
	s.ensureFieldDocument(ctx, "acceptance", doc.CorrelationID, doc.ProjectID, doc.BatchID, "pending", nil, userID)
	s.advanceBatch(ctx, doc.BatchID, "acceptance", userID)
	return nil
}

func (s *Service) OnAcceptancePassed(ctx context.Context, doc *model.FieldDocument, userID model.ID) error {
	s.ensureFieldDocument(ctx, "delivery_receipt", doc.CorrelationID, doc.ProjectID, doc.BatchID, "pending", map[string]interface{}{
		"acceptance_id": doc.ID.String(),
		"field_doc_no":  doc.FieldDocNo,
	}, userID)
	s.advanceBatch(ctx, doc.BatchID, "delivery-receipt", userID)
	return nil
}

func (s *Service) ensureFieldDocument(
	ctx context.Context,
	moduleType string,
	corr model.ID,
	projectID, batchID *model.ID,
	status string,
	extra map[string]interface{},
	userID model.ID,
) {
	var count int64
	dberr.LogWarn("workflow count existing field_docs",
		s.db.WithContext(ctx).Model(&model.FieldDocument{}).
			Where("module_type = ? AND correlation_id = ? AND status NOT IN ?", moduleType, corr, []string{"cancelled"}).
			Count(&count).Error)
	if count > 0 {
		return
	}
	docNo, err := docno.FieldDoc(ctx, s.db, moduleType)
	if err != nil {
		log.Printf("workflow: generate field doc no: %v", err)
		return
	}
	doc := model.FieldDocument{
		ID:            model.ID(idgen.FieldDocID()),
		ModuleType:    moduleType,
		FieldDocNo:    docNo,
		ProjectID:     projectID,
		BatchID:       batchID,
		CorrelationID: corr,
		Status:        status,
		CreatedBy:     &userID,
	}
	if extra != nil {
		doc.Extra = extra
		_ = doc.BeforeSave(nil)
	}
	dberr.LogWarn("workflow create field_document", s.db.WithContext(ctx).Create(&doc).Error)
}

func (s *Service) findWarehouseByCode(ctx context.Context, code string) (*model.Warehouse, error) {
	var wh model.Warehouse
	if err := s.db.WithContext(ctx).Where("code = ?", code).First(&wh).Error; err != nil {
		return nil, fmt.Errorf("仓库 %s 不存在", code)
	}
	return &wh, nil
}

// GraphNode 追溯图谱节点
type GraphNode struct {
	ID            string                 `json:"id"`
	Label         string                 `json:"label"`
	Type          string                 `json:"type"`
	EventType     string                 `json:"event_type,omitempty"`
	AggregateType string                 `json:"aggregate_type,omitempty"`
	AggregateID   string                 `json:"aggregate_id,omitempty"`
	Stage         string                 `json:"stage,omitempty"`
	RouteHint     string                 `json:"route_hint,omitempty"`
	Timestamp     time.Time              `json:"timestamp"`
	Data          map[string]interface{} `json:"data,omitempty"`
}

type GraphEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label"`
}

type Graph struct {
	CorrelationID model.ID   `json:"correlation_id"`
	Nodes         []GraphNode `json:"nodes"`
	Edges         []GraphEdge `json:"edges"`
}

// eventTypeLabel 将事件类型映射为中文标签
var eventTypeLabel = map[string]string{
	"contract_signed":      "合同签订",
	"purchase_created":     "采购下单",
	"purchase_approved":    "采购审批",
	"purchase_rejected":    "采购驳回",
	"purchase_shipped":     "采购发货",
	"purchase_received":    "采购收货",
	"production_created":   "工单下达",
	"production_started":   "工单开工",
	"production_reported":  "工单报工",
	"production_completed": "工单完工",
	"inspection_created":   "检验创建",
	"inspection_passed":    "检验通过",
	"inspection_failed":    "检验不合格",
	"outbound_created":     "出库创建",
	"outbound_confirmed":   "出库确认",
	"shipment_created":     "发货创建",
	"shipment_dispatched":  "发运在途",
	"shipment_delivered":   "发货送达",
	"delivery_received":    "签收确认",
	"installation_started":  "安装开始",
	"installation_completed": "安装完成",
	"acceptance_passed":    "验收通过",
	"acceptance_rejected":  "验收驳回",
	"asset_registered":     "资产登记",
	"correlation":          "链路起点",
}

// entityTypeLabel 将实体类型映射为中文名称
var entityTypeLabel = map[string]string{
	"purchase_order":     "采购订单",
	"production_order":   "生产工单",
	"quality_inspection": "质量检验",
	"outbound_order":     "出库单",
	"shipment":           "发货单",
	"sales_order":        "销售订单",
	"field_document":     "现场单据",
	"contract":           "合同",
	"invoice":            "发票",
	"payment":            "付款记录",
	"asset":              "资产",
	"delivery_receipt":   "签收单",
	"installation":       "安装单",
	"acceptance":         "验收单",
	"correlation":        "链路",
}

// entityTypeToStage 将实体类型映射到工序阶段
var entityTypeToStage = map[string]string{
	"purchase_order":     "procurement",
	"production_order":   "production",
	"quality_inspection": "quality",
	"outbound_order":     "outbound",
	"shipment":           "shipping",
	"sales_order":        "shipping",
	"field_document":     "delivery-receipt",
	"contract":           "procurement",
	"invoice":            "procurement",
	"payment":            "procurement",
	"asset":              "assets",
}

// entityTypeToRoute 将实体类型映射到前端路由名
var entityTypeToRoute = map[string]string{
	"purchase_order":     "purchase-order-detail",
	"production_order":   "production-order-detail",
	"quality_inspection": "inspection-detail",
	"outbound_order":     "warehouse-outbound-detail",
	"shipment":           "shipment-detail",
	"sales_order":        "sales-order-detail",
	"field_document":     "delivery-receipt-detail",
	"contract":           "contract-detail",
	"invoice":            "finance-invoice-detail",
	"payment":            "finance-payments",
	"asset":              "asset-detail",
}

// EntityTypeLabel 返回实体类型的中文标签
func EntityTypeLabel(entityType string) string {
	return entityTypeLabel[entityType]
}

// isUUIDLike 判断字符串是否类似 UUID 格式
func isUUIDLike(s string) bool {
	if len(s) != 36 {
		return false
	}
	return s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-'
}

func (s *Service) BuildTraceGraph(ctx context.Context, correlationID model.ID) (*Graph, error) {
	var events []model.TraceabilityEvent
	if err := s.db.WithContext(ctx).
		Where("correlation_id = ?", correlationID).
		Order("occurred_at ASC").
		Find(&events).Error; err != nil {
		return nil, err
	}

	graph := &Graph{CorrelationID: correlationID, Nodes: []GraphNode{}, Edges: []GraphEdge{}}
	prevID := ""
	for i, ev := range events {
		nodeID := ev.EventID.String()
		// 优先使用中文事件标签，回退到原始事件类型
		label, ok := eventTypeLabel[ev.EventType]
		if !ok {
			label = ev.EventType
		}
		// 如果 aggregate_id 不是 UUID 格式（是业务单据号），附到标签后
		if ev.AggregateID != "" && !isUUIDLike(ev.AggregateID) {
			label = label + " · " + ev.AggregateID
		}
		var data map[string]interface{}
		_ = json.Unmarshal(ev.EventData, &data)

		// 根据实体类型推断 stage 和 route_hint
		stage := entityTypeToStage[ev.AggregateType]
		route := entityTypeToRoute[ev.AggregateType]

		graph.Nodes = append(graph.Nodes, GraphNode{
			ID:            nodeID,
			Label:         label,
			Type:          ev.AggregateType,
			EventType:     ev.EventType,
			AggregateType: ev.AggregateType,
			AggregateID:   ev.AggregateID,
			Stage:         stage,
			RouteHint:     route,
			Timestamp:     ev.OccurredAt,
			Data:          data,
		})
		if prevID != "" {
			graph.Edges = append(graph.Edges, GraphEdge{
				Source: prevID,
				Target: nodeID,
				Label:  "→",
			})
		}
		prevID = nodeID
		if i == 0 && len(events) > 0 {
			graph.Nodes = append([]GraphNode{{
				ID:    correlationID.String(),
				Label: "链路起点",
				Type:  "correlation",
			}}, graph.Nodes...)
			if len(graph.Nodes) > 1 {
				graph.Edges = append([]GraphEdge{{
					Source: correlationID.String(),
					Target: nodeID,
					Label:  "起点",
				}}, graph.Edges...)
			}
		}
	}
	return graph, nil
}

// resolveFinishedMaterialID 将产品映射为成品物料（inventory/outbound 外键指向 materials）
func (s *Service) resolveFinishedMaterialID(ctx context.Context, productID model.ID) (model.ID, error) {
	var product model.Product
	if err := s.db.WithContext(ctx).First(&product, "id = ?", productID).Error; err != nil {
		return model.ID(""), err
	}
	code := "FG-" + product.Code
	var mat model.Material
	if err := s.db.WithContext(ctx).Where("code = ?", code).First(&mat).Error; err == nil {
		return mat.ID, nil
	}
	return model.ID(""), fmt.Errorf("成品物料 %s 未配置，请先运行数据种子迁移", code)
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
