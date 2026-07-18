package linkage

import (
	"context"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
)

// LinkAttachment 链路内实体关联的报告/附件
type LinkAttachment struct {
	ID           model.ID `json:"id"`
	EntityType   string    `json:"entity_type"`
	EntityID     string    `json:"entity_id"`
	EntityDocNo  string    `json:"entity_doc_no,omitempty"`
	OriginalName string    `json:"original_name"`
	FileCategory string    `json:"file_category"`
	MimeType     string    `json:"mime_type"`
	RouteHint    string    `json:"route_hint"`
	CreatedAt    string    `json:"created_at"`
}

func (s *Service) appendAttachments(ctx context.Context, g *LinkGraph) {
	if len(g.Links) == 0 {
		return
	}
	ids := make([]string, 0, len(g.Links))
	docNoByID := make(map[string]string)
	routeByType := map[string]string{
		"purchase_order": "purchase-order-detail", "production_order": "production-order-detail",
		"quality_inspection": "inspection-detail", "shipment": "shipment-detail",
		"outbound_order": "warehouse-outbound", "invoice": "finance-invoice-detail",
		"field_document": "delivery-receipt-detail", "sales_order": "sales-order-detail",
	}
	for _, link := range g.Links {
		ids = append(ids, link.EntityID)
		docNoByID[link.EntityID] = link.DocNo
	}
	var files []model.DocumentFile
	dberr.LogWarn("linkage find attachments",
		s.db.WithContext(ctx).
			Where("entity_id IN ?", ids).
			Order("created_at DESC").
			Limit(50).
			Find(&files).Error)
	for _, f := range files {
		hint := routeByType[f.EntityType]
		entityKey := f.EntityID.String()
		if f.EntityType == "field_document" {
			for _, link := range g.Links {
				if link.EntityID == entityKey && link.SourceType != "" {
					if m := fieldRouteMap[link.SourceType]; m != "" {
						hint = m
					}
					break
				}
			}
		}
		g.Attachments = append(g.Attachments, LinkAttachment{
			ID: f.ID, EntityType: f.EntityType, EntityID: entityKey,
			EntityDocNo: docNoByID[entityKey], OriginalName: f.OriginalName,
			FileCategory: f.FileCategory, MimeType: f.MimeType, RouteHint: hint,
			CreatedAt: f.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
}

var fieldRouteMap = map[string]string{
	"delivery_receipt": "delivery-receipt-detail",
	"installation":     "installation-detail",
	"acceptance":       "acceptance-detail",
	"asset":            "asset-detail",
}
