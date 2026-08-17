package cachekeys

import "fmt"

const Prefix = "mfg:"

func scopeKey(projectID, batchID, correlationID string) string {
	return fmt.Sprintf("prj:%s:bat:%s:corr:%s", projectID, batchID, correlationID)
}

func pageKey(page, pageSize int, parts ...string) string {
	s := fmt.Sprintf("p%d:ps%d", page, pageSize)
	for _, p := range parts {
		s += ":" + p
	}
	return s
}

func SuppliersList(page, pageSize int, search string) string {
	return fmt.Sprintf("%slist:suppliers:%s:s:%s", Prefix, pageKey(page, pageSize), search)
}

func MaterialsList(page, pageSize int, search string) string {
	return fmt.Sprintf("%slist:materials:%s:s:%s", Prefix, pageKey(page, pageSize), search)
}

func PurchaseOrdersList(page, pageSize int, status, search, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:purchase_orders:%s:st:%s:s:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, search, scopeKey(projectID, batchID, correlationID))
}

func DashboardSummary(projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%sdashboard:summary:%s", Prefix, scopeKey(projectID, batchID, correlationID))
}

func ProjectsList(page, pageSize int, status, search string) string {
	return fmt.Sprintf("%slist:projects:%s:st:%s:s:%s", Prefix, pageKey(page, pageSize, status), status, search)
}

func BatchesList(page, pageSize int, projectID, lifecycle string) string {
	return fmt.Sprintf("%slist:batches:%s:prj:%s:lc:%s", Prefix, pageKey(page, pageSize), projectID, lifecycle)
}

func ProductionOrdersList(page, pageSize int, status, search, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:production_orders:%s:st:%s:s:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, search, scopeKey(projectID, batchID, correlationID))
}

func ProductsList(page, pageSize int, search string) string {
	return fmt.Sprintf("%slist:products:%s:s:%s", Prefix, pageKey(page, pageSize), search)
}

func BOMsList(productID string) string {
	return fmt.Sprintf("%slist:boms:product:%s", Prefix, productID)
}

func AllBOMsList(page, pageSize int, search, projectID string) string {
	return fmt.Sprintf("%slist:all_boms:%s:s:%s:prj:%s", Prefix, pageKey(page, pageSize), search, projectID)
}

func ShipmentsList(page, pageSize int, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:shipments:%s:st:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, scopeKey(projectID, batchID, correlationID))
}

func DeliveryReceiptsList(page, pageSize int, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:delivery_receipts:%s:st:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, scopeKey(projectID, batchID, correlationID))
}

func SalesOrdersList(page, pageSize int, status, search, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:sales_orders:%s:st:%s:s:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, search, scopeKey(projectID, batchID, correlationID))
}

func CustomersList() string {
	return Prefix + "list:customers"
}

func InventoryList(page, pageSize int, search, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:inventory:%s:s:%s:%s", Prefix, pageKey(page, pageSize), search, scopeKey(projectID, batchID, correlationID))
}

func InventoryTransactionsList(page, pageSize int, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:inventory_transactions:%s:%s", Prefix, pageKey(page, pageSize), scopeKey(projectID, batchID, correlationID))
}

func WarehousesList() string {
	return Prefix + "list:warehouses:"
}

func InspectionsList(page, pageSize int, inspType, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:inspections:%s:tp:%s:st:%s:%s",
		Prefix, pageKey(page, pageSize, inspType, status), inspType, status, scopeKey(projectID, batchID, correlationID))
}

func QualityTemplatesList(inspectionType string) string {
	return fmt.Sprintf("%slist:quality_templates:tp:%s", Prefix, inspectionType)
}

func FieldDocumentsList(moduleType string, page, pageSize int, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:field_docs:%s:%s:st:%s:%s",
		Prefix, moduleType, pageKey(page, pageSize, status), status, scopeKey(projectID, batchID, correlationID))
}

func OutboundOrdersList(page, pageSize int, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:outbound_orders:%s:st:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, scopeKey(projectID, batchID, correlationID))
}

func InvoicesList(page, pageSize int, status, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:invoices:%s:st:%s:%s",
		Prefix, pageKey(page, pageSize, status), status, scopeKey(projectID, batchID, correlationID))
}

func PaymentsList(page, pageSize int, projectID, batchID, correlationID string) string {
	return fmt.Sprintf("%slist:payments:%s:%s",
		Prefix, pageKey(page, pageSize), scopeKey(projectID, batchID, correlationID))
}

// InvalidatePrefixes 写操作后需失效的缓存前缀
func PurchaseInvalidate() []string {
	return []string{
		Prefix + "list:suppliers:",
		Prefix + "list:materials:",
		Prefix + "list:purchase_orders:",
		Prefix + "dashboard:summary:",
	}
}

func ProjectInvalidate() []string {
	return []string{
		Prefix + "list:projects:",
		Prefix + "list:batches:",
		Prefix + "dashboard:summary:",
	}
}

func DashboardInvalidate() []string {
	return []string{Prefix + "dashboard:summary:"}
}

func ProductionInvalidate() []string {
	return []string{
		Prefix + "list:production_orders:",
		Prefix + "list:products:",
		Prefix + "list:boms:",
		Prefix + "dashboard:summary:",
	}
}

func LogisticsInvalidate() []string {
	return []string{
		Prefix + "list:shipments:",
		Prefix + "list:delivery_receipts:",
		Prefix + "list:sales_orders:",
		Prefix + "list:customers:",
		Prefix + "dashboard:summary:",
	}
}

func WarehouseInvalidate() []string {
	return []string{
		Prefix + "list:inventory:",
		Prefix + "list:inventory_transactions:",
		Prefix + "list:warehouses:",
		Prefix + "dashboard:summary:",
	}
}

func QualityInvalidate() []string {
	return []string{
		Prefix + "list:inspections:",
		Prefix + "list:quality_templates:",
		Prefix + "dashboard:summary:",
	}
}

func FieldInvalidate() []string {
	return []string{
		Prefix + "list:field_docs:",
		Prefix + "list:outbound_orders:",
		Prefix + "dashboard:summary:",
	}
}

func FinanceInvalidate() []string {
	return []string{
		Prefix + "list:invoices:",
		Prefix + "list:payments:",
		Prefix + "dashboard:summary:",
	}
}

// ========== 配置缓存键 ==========
const (
	NavMenus              = "config:nav_menus"
	FieldModules          = "config:field_modules"
	EntityCapabilities    = "config:entity_capabilities"
	EntityLinks           = "config:entity_links"
	ProcessFlows          = "config:process_flows"
	DisplayLabels         = "config:display_labels"
	ImportExportTemplates = "config:import_export_templates"
	DashboardWidgets      = "config:dashboard_widgets"
	StateMachineConfigs   = "config:state_machine_configs"
)

func ConfigInvalidate() []string {
	return []string{
		NavMenus,
		FieldModules,
		EntityCapabilities,
		EntityLinks,
		ProcessFlows,
		DisplayLabels,
		ImportExportTemplates,
		DashboardWidgets,
		StateMachineConfigs,
	}
}
