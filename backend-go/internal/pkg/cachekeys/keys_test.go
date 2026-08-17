package cachekeys

import (
	"strings"
	"testing"
)

// ============================ 通用前缀 ============================

func TestPrefix_IsStable(t *testing.T) {
	if Prefix != "mfg:" {
		t.Fatalf("Prefix 变更会立刻让所有现存缓存失效；如确实需要修改，请同步更新部署文档。当前=%q", Prefix)
	}
}

func TestKeys_AllStartWithPrefix(t *testing.T) {
	// 列出所有导出的列表/聚合 key，确保它们都以前缀开头，避免被其他命名空间污染
	keys := []string{
		SuppliersList(1, 10, ""),
		MaterialsList(1, 10, ""),
		PurchaseOrdersList(1, 10, "", "", "", "", ""),
		DashboardSummary("", "", ""),
		ProjectsList(1, 10, "", ""),
		BatchesList(1, 10, "", ""),
		ProductionOrdersList(1, 10, "", "", "", "", ""),
		ProductsList(1, 10, ""),
		BOMsList(""),
		ShipmentsList(1, 10, "", "", "", ""),
		DeliveryReceiptsList(1, 10, "", "", "", ""),
		SalesOrdersList(1, 10, "", "", "", "", ""),
		CustomersList(),
		InventoryList(1, 10, "", "", "", ""),
		InventoryTransactionsList(1, 10, "", "", ""),
		WarehousesList(),
		InspectionsList(1, 10, "", "", "", "", ""),
		QualityTemplatesList(""),
		FieldDocumentsList("", 1, 10, "", "", "", ""),
		OutboundOrdersList(1, 10, "", "", "", ""),
		InvoicesList(1, 10, "", "", "", ""),
		PaymentsList(1, 10, "", "", ""),
	}
	for _, k := range keys {
		if !strings.HasPrefix(k, Prefix) {
			t.Errorf("cache key %q 缺少 %q 前缀", k, Prefix)
		}
	}
}

// ============================ 列表/聚合 key 的稳定性与隔离性 ============================

func TestSuppliersList_EncodesPageAndSearch(t *testing.T) {
	a := SuppliersList(1, 10, "abc")
	b := SuppliersList(2, 10, "abc")
	c := SuppliersList(1, 20, "abc")
	d := SuppliersList(1, 10, "xyz")
	e := SuppliersList(1, 10, "")

	if a == b || a == c || a == d || a == e {
		t.Fatalf("SuppliersList 应区分页码/搜索词；a=%q b=%q c=%q d=%q e=%q", a, b, c, d, e)
	}
}

func TestMaterialsList_EncodesPageAndSearch(t *testing.T) {
	a := MaterialsList(1, 10, "x")
	b := MaterialsList(1, 10, "y")
	if a == b {
		t.Fatalf("MaterialsList 应区分搜索词；a=%q b=%q", a, b)
	}
}

func TestPurchaseOrdersList_EncodesAllParams(t *testing.T) {
	base := PurchaseOrdersList(1, 10, "draft", "s", "p", "b", "c")
	if !strings.Contains(base, "st:draft") {
		t.Errorf("PurchaseOrdersList 应编码 status；key=%q", base)
	}
	// 修改任一参数都应得到不同 key
	if base == PurchaseOrdersList(1, 10, "approved", "s", "p", "b", "c") {
		t.Errorf("status 变化应产生新 key")
	}
	if base == PurchaseOrdersList(1, 10, "draft", "s2", "p", "b", "c") {
		t.Errorf("search 变化应产生新 key")
	}
	if base == PurchaseOrdersList(1, 10, "draft", "s", "p2", "b", "c") {
		t.Errorf("project 变化应产生新 key")
	}
	if base == PurchaseOrdersList(1, 10, "draft", "s", "p", "b2", "c") {
		t.Errorf("batch 变化应产生新 key")
	}
	if base == PurchaseOrdersList(1, 10, "draft", "s", "p", "b", "c2") {
		t.Errorf("correlation 变化应产生新 key")
	}
}

func TestDashboardSummary_DeterministicAndScoped(t *testing.T) {
	a := DashboardSummary("p1", "b1", "c1")
	b := DashboardSummary("p1", "b1", "c1")
	if a != b {
		t.Fatalf("DashboardSummary 应是确定性的；a=%q b=%q", a, b)
	}
	if a == DashboardSummary("p2", "b1", "c1") {
		t.Errorf("不同 project 应产生不同 key")
	}
	if a == DashboardSummary("", "", "") {
		t.Errorf("空 scope 与非空 scope 不应冲突")
	}
}

func TestProjectsList_EncodesAllParams(t *testing.T) {
	base := ProjectsList(1, 10, "draft", "s")
	if base == ProjectsList(2, 10, "draft", "s") {
		t.Errorf("page 变化应产生新 key")
	}
	if base == ProjectsList(1, 10, "approved", "s") {
		t.Errorf("status 变化应产生新 key")
	}
	if base == ProjectsList(1, 10, "draft", "s2") {
		t.Errorf("search 变化应产生新 key")
	}
}

func TestBatchesList_EncodesProjectAndLifecycle(t *testing.T) {
	base := BatchesList(1, 10, "p1", "active")
	if base == BatchesList(1, 10, "p2", "active") {
		t.Errorf("project 变化应产生新 key")
	}
	if base == BatchesList(1, 10, "p1", "closed") {
		t.Errorf("lifecycle 变化应产生新 key")
	}
}

func TestProductionOrdersList_EncodesScope(t *testing.T) {
	base := ProductionOrdersList(1, 10, "draft", "s", "p", "b", "c")
	if !strings.Contains(base, "st:draft") {
		t.Errorf("ProductionOrdersList 应编码 status；key=%q", base)
	}
	if base == ProductionOrdersList(1, 10, "draft", "s", "p", "b", "c2") {
		t.Errorf("correlation 变化应产生新 key")
	}
}

func TestBOMsList_DistinguishesProducts(t *testing.T) {
	if BOMsList("a") == BOMsList("b") {
		t.Errorf("BOMsList 应区分 productID")
	}
}

func TestSalesOrdersList_DistinguishesPages(t *testing.T) {
	if SalesOrdersList(1, 10, "", "", "", "", "") == SalesOrdersList(2, 10, "", "", "", "", "") {
		t.Errorf("SalesOrdersList 应区分 page")
	}
}

func TestCustomersList_StableSingleton(t *testing.T) {
	if CustomersList() != Prefix+"list:customers" {
		t.Fatalf("CustomersList 是单例缓存键；当前=%q", CustomersList())
	}
}

func TestInventoryList_DistinguishesSearch(t *testing.T) {
	if InventoryList(1, 10, "x", "", "", "") == InventoryList(1, 10, "y", "", "", "") {
		t.Errorf("InventoryList 应区分搜索词")
	}
}

func TestInventoryTransactionsList_DistinguishesPages(t *testing.T) {
	if InventoryTransactionsList(1, 10, "", "", "") == InventoryTransactionsList(2, 10, "", "", "") {
		t.Errorf("InventoryTransactionsList 应区分 page")
	}
}

func TestWarehousesList_StableSingleton(t *testing.T) {
	if WarehousesList() != Prefix+"list:warehouses:" {
		t.Fatalf("WarehousesList 是单例缓存键；当前=%q", WarehousesList())
	}
}

func TestInspectionsList_EncodesAllParams(t *testing.T) {
	base := InspectionsList(1, 10, "incoming", "pending", "p", "b", "c")
	if !strings.Contains(base, "tp:incoming") {
		t.Errorf("InspectionsList 应编码 inspType；key=%q", base)
	}
	if !strings.Contains(base, "st:pending") {
		t.Errorf("InspectionsList 应编码 status；key=%q", base)
	}
	if base == InspectionsList(1, 10, "incoming", "passed", "p", "b", "c") {
		t.Errorf("status 变化应产生新 key")
	}
}

func TestQualityTemplatesList_DistinguishesType(t *testing.T) {
	if QualityTemplatesList("incoming") == QualityTemplatesList("outgoing") {
		t.Errorf("QualityTemplatesList 应区分 inspectionType")
	}
}

func TestFieldDocumentsList_EncodesModuleAndScope(t *testing.T) {
	base := FieldDocumentsList("purchase", 1, 10, "active", "p", "b", "c")
	if !strings.Contains(base, "purchase") {
		t.Errorf("FieldDocumentsList 应编码 moduleType；key=%q", base)
	}
	if base == FieldDocumentsList("production", 1, 10, "active", "p", "b", "c") {
		t.Errorf("module 变化应产生新 key")
	}
}

func TestOutboundOrdersList_DistinguishesStatus(t *testing.T) {
	if OutboundOrdersList(1, 10, "active", "p", "b", "c") == OutboundOrdersList(1, 10, "closed", "p", "b", "c") {
		t.Errorf("OutboundOrdersList 应区分 status")
	}
}

func TestInvoicesList_DistinguishesStatus(t *testing.T) {
	if InvoicesList(1, 10, "draft", "p", "b", "c") == InvoicesList(1, 10, "paid", "p", "b", "c") {
		t.Errorf("InvoicesList 应区分 status")
	}
}

func TestPaymentsList_DistinguishesScope(t *testing.T) {
	if PaymentsList(1, 10, "p1", "b1", "c1") == PaymentsList(1, 10, "p2", "b1", "c1") {
		t.Errorf("PaymentsList 应区分 project scope")
	}
}

// ============================ Invalidate 前缀集合 ============================

func TestPurchaseInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := PurchaseInvalidate()
	mustInclude := []string{
		Prefix + "list:suppliers:",
		Prefix + "list:materials:",
		Prefix + "list:purchase_orders:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("PurchaseInvalidate 缺少 %q", want)
		}
	}
}

func TestProjectInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := ProjectInvalidate()
	mustInclude := []string{
		Prefix + "list:projects:",
		Prefix + "list:batches:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("ProjectInvalidate 缺少 %q", want)
		}
	}
}

func TestDashboardInvalidate_OnlySummary(t *testing.T) {
	prefixes := DashboardInvalidate()
	if len(prefixes) != 1 || prefixes[0] != Prefix+"dashboard:summary:" {
		t.Fatalf("DashboardInvalidate 应只失效 dashboard:summary；当前=%v", prefixes)
	}
}

func TestProductionInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := ProductionInvalidate()
	mustInclude := []string{
		Prefix + "list:production_orders:",
		Prefix + "list:products:",
		Prefix + "list:boms:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("ProductionInvalidate 缺少 %q", want)
		}
	}
}

func TestLogisticsInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := LogisticsInvalidate()
	mustInclude := []string{
		Prefix + "list:shipments:",
		Prefix + "list:delivery_receipts:",
		Prefix + "list:sales_orders:",
		Prefix + "list:customers:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("LogisticsInvalidate 缺少 %q", want)
		}
	}
}

func TestWarehouseInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := WarehouseInvalidate()
	mustInclude := []string{
		Prefix + "list:inventory:",
		Prefix + "list:inventory_transactions:",
		Prefix + "list:warehouses:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("WarehouseInvalidate 缺少 %q", want)
		}
	}
}

func TestQualityInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := QualityInvalidate()
	mustInclude := []string{
		Prefix + "list:inspections:",
		Prefix + "list:quality_templates:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("QualityInvalidate 缺少 %q", want)
		}
	}
}

func TestFieldInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := FieldInvalidate()
	mustInclude := []string{
		Prefix + "list:field_docs:",
		Prefix + "list:outbound_orders:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("FieldInvalidate 缺少 %q", want)
		}
	}
}

func TestFinanceInvalidate_CoversKeyEntities(t *testing.T) {
	prefixes := FinanceInvalidate()
	mustInclude := []string{
		Prefix + "list:invoices:",
		Prefix + "list:payments:",
		Prefix + "dashboard:summary:",
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("FinanceInvalidate 缺少 %q", want)
		}
	}
}

// ============================ 配置缓存键 ============================

func TestConfigKeys_Stable(t *testing.T) {
	// 配置键是 Redis 中共享的键名，变更会导致全量缓存失效
	stable := map[string]string{
		"NavMenus":              "config:nav_menus",
		"FieldModules":          "config:field_modules",
		"EntityCapabilities":    "config:entity_capabilities",
		"EntityLinks":           "config:entity_links",
		"ProcessFlows":          "config:process_flows",
		"DisplayLabels":         "config:display_labels",
		"ImportExportTemplates": "config:import_export_templates",
		"DashboardWidgets":      "config:dashboard_widgets",
		"StateMachineConfigs":   "config:state_machine_configs",
	}
	got := map[string]string{
		"NavMenus":              NavMenus,
		"FieldModules":          FieldModules,
		"EntityCapabilities":    EntityCapabilities,
		"EntityLinks":           EntityLinks,
		"ProcessFlows":          ProcessFlows,
		"DisplayLabels":         DisplayLabels,
		"ImportExportTemplates": ImportExportTemplates,
		"DashboardWidgets":      DashboardWidgets,
		"StateMachineConfigs":   StateMachineConfigs,
	}
	for k, v := range stable {
		if got[k] != v {
			t.Errorf("配置键 %s 变更会导致全量配置缓存失效；当前=%q 期望=%q", k, got[k], v)
		}
	}
}

func TestConfigInvalidate_CoversAllConfigKeys(t *testing.T) {
	prefixes := ConfigInvalidate()
	mustInclude := []string{
		NavMenus, FieldModules, EntityCapabilities, EntityLinks,
		ProcessFlows, DisplayLabels, ImportExportTemplates,
		DashboardWidgets, StateMachineConfigs,
	}
	for _, want := range mustInclude {
		if !containsPrefix(prefixes, want) {
			t.Errorf("ConfigInvalidate 缺少 %q", want)
		}
	}
}

func TestConfigInvalidate_NoDuplicates(t *testing.T) {
	prefixes := ConfigInvalidate()
	seen := make(map[string]bool, len(prefixes))
	for _, p := range prefixes {
		if seen[p] {
			t.Errorf("ConfigInvalidate 出现重复前缀 %q", p)
		}
		seen[p] = true
	}
}

// ============================ helpers ============================

func containsPrefix(prefixes []string, target string) bool {
	for _, p := range prefixes {
		if p == target {
			return true
		}
	}
	return false
}
