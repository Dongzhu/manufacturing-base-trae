package references

import (
	"context"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")

// RefItem 反向引用条目
type RefItem struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	DocNo      string    `json:"doc_no"`
	Label      string    `json:"label,omitempty"`
	Status     string    `json:"status,omitempty"`
	RouteHint  string    `json:"route_hint"`
}

// MaterialRefs 物料被引用情况
type MaterialRefs struct {
	Material        model.Material `json:"material"`
	PurchaseOrders  []RefItem      `json:"purchase_orders,omitempty"`
	BOMUsages       []RefItem      `json:"bom_usages,omitempty"`
	Inventory       []RefItem      `json:"inventory,omitempty"`
	OutboundOrders  []RefItem      `json:"outbound_orders,omitempty"`
}

// SupplierRefs 供应商被引用情况
type SupplierRefs struct {
	Supplier       model.Supplier `json:"supplier"`
	PurchaseOrders []RefItem      `json:"purchase_orders,omitempty"`
}

// CustomerRefs 客户被引用情况
type CustomerRefs struct {
	Customer    model.Customer `json:"customer"`
	SalesOrders []RefItem      `json:"sales_orders,omitempty"`
	Shipments   []RefItem      `json:"shipments,omitempty"`
	Projects    []RefItem      `json:"projects,omitempty"`
	Invoices    []RefItem      `json:"invoices,omitempty"`
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) MaterialReferences(ctx context.Context, id model.ID) (*MaterialRefs, error) {
	var mat model.Material
	if err := s.db.WithContext(ctx).First(&mat, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := &MaterialRefs{Material: mat}

	var poItems []struct {
		OrderID model.ID
		OrderNo string
		Status  string
		Qty     float64
	}
	dberr.LogWarn("references material purchase_order_items",
		s.db.WithContext(ctx).Table("purchase_order_items poi").
			Select("po.id as order_id, po.purchase_order_no as order_no, po.status, poi.quantity as qty").
			Joins("JOIN purchase_orders po ON po.id = poi.order_id").
			Where("poi.material_id = ?", id).
			Order("po.created_at DESC").Limit(50).Scan(&poItems).Error)
	for _, r := range poItems {
		out.PurchaseOrders = append(out.PurchaseOrders, RefItem{
			EntityType: "purchase_order", EntityID: r.OrderID.String(), DocNo: r.OrderNo,
			Label: "采购明细", Status: r.Status, RouteHint: "purchase-order-detail",
		})
	}

	var bomRows []struct {
		BOMID       model.ID
		Version     string
		ProductCode string
		ProductName string
		Qty         float64
	}
	dberr.LogWarn("references material bom_items",
		s.db.WithContext(ctx).Table("bom_items bi").
			Select("b.id as bom_id, b.version, p.code as product_code, p.name as product_name, bi.quantity as qty").
			Joins("JOIN boms b ON b.id = bi.bom_id").
			Joins("JOIN products p ON p.id = b.product_id").
			Where("bi.material_id = ?", id).
			Order("b.created_at DESC").Limit(50).Scan(&bomRows).Error)
	for _, r := range bomRows {
		out.BOMUsages = append(out.BOMUsages, RefItem{
			EntityType: "bom", EntityID: r.BOMID.String(),
			DocNo: r.ProductCode, Label: r.ProductName + " · v" + r.Version,
			RouteHint: "production-boms",
		})
	}

	var invRows []model.Inventory
	dberr.LogWarn("references material inventory",
		s.db.WithContext(ctx).Preload("Warehouse").Where("material_id = ?", id).Limit(20).Find(&invRows).Error)
	for _, inv := range invRows {
		wh := ""
		if inv.Warehouse != nil {
			wh = inv.Warehouse.Name
		}
		out.Inventory = append(out.Inventory, RefItem{
			EntityType: "inventory", EntityID: inv.ID.String(),
			DocNo: inv.LotNo, Label: wh, Status: fmt.Sprintf("%.3f", inv.Quantity),
			RouteHint: "warehouse-inventory",
		})
	}

	var obRows []model.OutboundOrder
	dberr.LogWarn("references material outbound_orders",
		s.db.WithContext(ctx).Where("material_id = ?", id).Order("created_at DESC").Limit(30).Find(&obRows).Error)
	for _, o := range obRows {
		out.OutboundOrders = append(out.OutboundOrders, RefItem{
			EntityType: "outbound_order", EntityID: o.ID.String(), DocNo: o.OutboundOrderNo,
			Status: o.Status, RouteHint: "warehouse-outbound",
		})
	}

	return out, nil
}

func (s *Service) SupplierReferences(ctx context.Context, id model.ID) (*SupplierRefs, error) {
	var sup model.Supplier
	if err := s.db.WithContext(ctx).First(&sup, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := &SupplierRefs{Supplier: sup}

	var orders []model.PurchaseOrder
	dberr.LogWarn("references supplier purchase_orders",
		s.db.WithContext(ctx).Where("supplier_id = ?", id).Order("created_at DESC").Limit(50).Find(&orders).Error)
	for _, o := range orders {
		out.PurchaseOrders = append(out.PurchaseOrders, RefItem{
			EntityType: "purchase_order", EntityID: o.ID.String(), DocNo: o.PurchaseOrderNo,
			Status: o.Status, RouteHint: "purchase-order-detail",
		})
	}
	return out, nil
}

func (s *Service) CustomerReferences(ctx context.Context, id model.ID) (*CustomerRefs, error) {
	var cust model.Customer
	if err := s.db.WithContext(ctx).First(&cust, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := &CustomerRefs{Customer: cust}

	var sales []model.SalesOrder
	dberr.LogWarn("references customer sales_orders",
		s.db.WithContext(ctx).Where("customer_id = ?", id).Order("created_at DESC").Limit(50).Find(&sales).Error)
	for _, o := range sales {
		out.SalesOrders = append(out.SalesOrders, RefItem{
			EntityType: "sales_order", EntityID: o.ID.String(), DocNo: o.SalesOrderNo,
			Status: o.Status, RouteHint: "sales-order-detail",
		})
	}

	var ships []model.Shipment
	dberr.LogWarn("references customer shipments",
		s.db.WithContext(ctx).
			Joins("JOIN sales_orders ON sales_orders.id = shipments.sales_order_id").
			Where("sales_orders.customer_id = ?", id).
			Order("shipments.created_at DESC").Limit(30).Find(&ships).Error)
	for _, sh := range ships {
		out.Shipments = append(out.Shipments, RefItem{
			EntityType: "shipment", EntityID: sh.ID.String(), DocNo: sh.ShipmentNo,
			Status: sh.Status, RouteHint: "shipment-detail",
		})
	}

	var projects []model.Project
	dberr.LogWarn("references customer projects",
		s.db.WithContext(ctx).Where("customer_id = ?", id).Order("created_at DESC").Limit(30).Find(&projects).Error)
	for _, p := range projects {
		out.Projects = append(out.Projects, RefItem{
			EntityType: "project", EntityID: p.ID.String(), DocNo: p.Code,
			Label: p.Name, Status: p.Status, RouteHint: "project-detail",
		})
	}

	var invoices []model.Invoice
	dberr.LogWarn("references customer invoices",
		s.db.WithContext(ctx).Where("customer_id = ?", id).Order("created_at DESC").Limit(30).Find(&invoices).Error)
	for _, inv := range invoices {
		out.Invoices = append(out.Invoices, RefItem{
			EntityType: "invoice", EntityID: inv.ID.String(), DocNo: inv.InvoiceNo,
			Status: inv.Status, RouteHint: "finance-invoice-detail",
		})
	}

	return out, nil
}
