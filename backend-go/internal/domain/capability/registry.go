package capability

// EntityCapability 描述各工序实体的标准能力矩阵（与数据量无关，主线逻辑不变）
type EntityCapability struct {
	Key           string   `json:"key"`
	Stage         string   `json:"stage"`
	Label         string   `json:"label"`
	Route         string   `json:"route"`
	Create        bool     `json:"create"`
	Read          bool     `json:"read"`
	Update        bool     `json:"update"`
	Delete        bool     `json:"delete"`
	Correct       bool     `json:"correct"`
	Approve       bool     `json:"approve"`
	ReportTemplate bool    `json:"report_template"`
	Import        bool     `json:"import"`
	Export        bool     `json:"export"`
	DataIOKey     string   `json:"data_io_key,omitempty"`
	TemplateTypes []string `json:"template_types,omitempty"`
	ApproveActions []string `json:"approve_actions,omitempty"`
}

var Registry = []EntityCapability{
	{Key: "suppliers", Stage: "procurement", Label: "供应商", Route: "purchase-suppliers",
		Create: true, Read: true, Update: true, Delete: true, Import: true, Export: true, DataIOKey: "suppliers"},
	{Key: "materials", Stage: "procurement", Label: "物料主数据", Route: "purchase-materials",
		Create: true, Read: true, Update: true, Delete: true, Import: true, Export: true, DataIOKey: "materials"},
	{Key: "purchase_orders", Stage: "procurement", Label: "采购订单", Route: "purchase-orders",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Export: true,
		ReportTemplate: true, TemplateTypes: []string{"purchase_order"}, DataIOKey: "purchase_orders",
		ApproveActions: []string{"submit", "approve", "reject", "ship", "receive", "close", "cancel"}},
	{Key: "production_orders", Stage: "production", Label: "生产工单", Route: "production-orders",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Export: true,
		ApproveActions: []string{"release", "start", "pause", "inspect", "complete", "close"}, DataIOKey: "production_orders"},
	{Key: "boms", Stage: "production", Label: "BOM 清单", Route: "production-boms",
		Create: true, Read: true, Update: true, Delete: true, Import: true, Export: true, DataIOKey: "boms"},
	{Key: "quality_inspections", Stage: "quality", Label: "质量检验", Route: "quality-inspections",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Import: true, Export: true,
		ReportTemplate: true, TemplateTypes: []string{"quality_report"}, DataIOKey: "quality_inspections",
		ApproveActions: []string{"submit"}},
	{Key: "quality_templates", Stage: "quality", Label: "检验模板", Route: "quality-templates",
		Create: true, Read: true, Update: true, Delete: true},
	{Key: "report_templates", Stage: "quality", Label: "报告模板", Route: "custom-templates",
		Create: true, Read: true, Update: true, Delete: true},
	{Key: "outbound_orders", Stage: "outbound", Label: "出库备运", Route: "warehouse-outbound",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Export: true,
		ApproveActions: []string{"confirm"}, DataIOKey: "outbound_orders"},
	{Key: "inventory", Stage: "outbound", Label: "仓储库存", Route: "warehouse-inventory",
		Read: true, Export: true, DataIOKey: "inventory"},
	{Key: "shipments", Stage: "shipping", Label: "物流发货", Route: "shipments",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Export: true,
		ReportTemplate: true, TemplateTypes: []string{"shipment"}, DataIOKey: "shipments",
		ApproveActions: []string{"shipped", "in_transit", "delivered", "exception"}},
	{Key: "customers", Stage: "shipping", Label: "客户档案", Route: "logistics-customers",
		Create: true, Read: true, Update: true, Delete: true, Export: true, DataIOKey: "customers"},
	{Key: "sales_orders", Stage: "shipping", Label: "销售订单", Route: "sales-orders",
		Create: true, Read: true, Update: true, Delete: true, Approve: true, Export: true,
		DataIOKey: "sales_orders", ApproveActions: []string{"confirm", "ship", "close", "cancel"}},
	{Key: "delivery_receipts", Stage: "delivery-receipt", Label: "签收入库", Route: "delivery-receipts",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Import: true, Export: true,
		ApproveActions: []string{"confirm"}, DataIOKey: "field_delivery_receipts"},
	{Key: "installations", Stage: "installation", Label: "安装调试", Route: "installations",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Import: true, Export: true,
		ApproveActions: []string{"confirm"}, DataIOKey: "field_installations"},
	{Key: "acceptances", Stage: "acceptance", Label: "验收上线", Route: "acceptances",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Import: true, Export: true,
		ReportTemplate: true, TemplateTypes: []string{"acceptance_report"}, DataIOKey: "field_acceptances",
		ApproveActions: []string{"confirm"}},
	{Key: "assets", Stage: "assets", Label: "资产管理", Route: "assets",
		Create: true, Read: true, Update: true, Delete: true, Correct: true, Approve: true, Import: true, Export: true,
		ApproveActions: []string{"confirm"}, DataIOKey: "field_assets"},
	{Key: "projects", Stage: "procurement", Label: "项目管理", Route: "projects",
		Create: true, Read: true, Update: true, Delete: false, Export: true, DataIOKey: "projects"},
	{Key: "invoices", Stage: "procurement", Label: "财务发票", Route: "finance-invoices",
		Create: true, Read: true, Update: true, Delete: true, Approve: true, Export: true, DataIOKey: "invoices",
		ApproveActions: []string{"send", "pay"}},
	{Key: "contracts", Stage: "procurement", Label: "合同管理", Route: "contracts",
		Create: true, Read: true, Update: true, Delete: true, Approve: true, Export: true, DataIOKey: "contracts",
		ApproveActions: []string{"submit", "sign", "execute", "complete", "terminate"}},
	{Key: "payments", Stage: "procurement", Label: "收款记录", Route: "finance-payments",
		Read: true, Export: true, DataIOKey: "payments"},
}

func Get(key string) (*EntityCapability, bool) {
	for _, e := range Registry {
		if e.Key == key {
			return &e, true
		}
	}
	return nil, false
}

func ByStage(stage string) []EntityCapability {
	var out []EntityCapability
	for _, e := range Registry {
		if e.Stage == stage {
			out = append(out, e)
		}
	}
	return out
}
