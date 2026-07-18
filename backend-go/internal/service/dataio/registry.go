package dataio

type Column struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
}

type EntityDef struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Exportable  bool     `json:"exportable"`
	Importable  bool     `json:"importable"`
	Columns     []Column `json:"columns"`
}

var Registry = []EntityDef{
	{
		Key: "suppliers", Label: "供应商", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "code", Label: "编码", Required: true},
			{Key: "name", Label: "名称", Required: true},
			{Key: "contact_name", Label: "联系人"},
			{Key: "contact_phone", Label: "电话"},
			{Key: "status", Label: "状态"},
		},
	},
	{
		Key: "materials", Label: "物料", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "code", Label: "编码", Required: true},
			{Key: "name", Label: "名称", Required: true},
			{Key: "spec", Label: "规格"},
			{Key: "unit", Label: "单位"},
			{Key: "category", Label: "分类"},
		},
	},
	{
		Key: "products", Label: "产品", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "code", Label: "编码", Required: true},
			{Key: "name", Label: "名称", Required: true},
			{Key: "spec", Label: "规格"},
			{Key: "unit", Label: "单位"},
			{Key: "category", Label: "分类"},
		},
	},
	{
		Key: "purchase_orders", Label: "采购订单", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "order_no", Label: "单号"},
			{Key: "status", Label: "状态"},
			{Key: "total_amount", Label: "金额"},
			{Key: "order_date", Label: "订单日期"},
		},
	},
	{
		Key: "production_orders", Label: "生产工单", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "order_no", Label: "单号"},
			{Key: "status", Label: "状态"},
			{Key: "planned_qty", Label: "计划数量"},
			{Key: "actual_qty", Label: "实际数量"},
		},
	},
	{
		Key: "quality_inspections", Label: "质量检验", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "inspection_no", Label: "检验单号"},
			{Key: "inspection_type", Label: "类型", Required: true},
			{Key: "result", Label: "结果"},
			{Key: "defect_count", Label: "缺陷数"},
			{Key: "inspection_date", Label: "检验日期"},
		},
	},
	{
		Key: "inventory", Label: "库存", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "material_code", Label: "物料编码"},
			{Key: "warehouse_code", Label: "仓库编码"},
			{Key: "lot_no", Label: "批次"},
			{Key: "quantity", Label: "数量"},
		},
	},
	{
		Key: "boms", Label: "BOM", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "product_code", Label: "产品编码", Required: true},
			{Key: "version", Label: "版本", Required: true},
			{Key: "material_code", Label: "物料编码", Required: true},
			{Key: "quantity", Label: "用量", Required: true},
			{Key: "unit", Label: "单位"},
		},
	},
	{
		Key: "customers", Label: "客户档案", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "code", Label: "编码"},
			{Key: "name", Label: "名称"},
			{Key: "contact_name", Label: "联系人"},
			{Key: "contact_phone", Label: "电话"},
			{Key: "address", Label: "地址"},
		},
	},
	{
		Key: "sales_orders", Label: "销售订单", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "order_no", Label: "销售单号"},
			{Key: "customer_name", Label: "客户"},
			{Key: "status", Label: "状态"},
			{Key: "total_amount", Label: "金额"},
			{Key: "correlation_id", Label: "链路 ID"},
		},
	},
	{
		Key: "shipments", Label: "物流发货", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "shipment_no", Label: "发货单号"},
			{Key: "status", Label: "状态"},
			{Key: "carrier", Label: "承运商"},
			{Key: "tracking_no", Label: "运单号"},
			{Key: "correlation_id", Label: "链路 ID"},
		},
	},
	{
		Key: "outbound_orders", Label: "出库备运", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "doc_no", Label: "单号"},
			{Key: "status", Label: "状态"},
			{Key: "lot_no", Label: "批次"},
			{Key: "quantity", Label: "数量"},
			{Key: "correlation_id", Label: "链路 ID"},
		},
	},
	{
		Key: "projects", Label: "项目", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "code", Label: "项目编码"},
			{Key: "name", Label: "项目名称"},
			{Key: "flow_line_id", Label: "主线"},
			{Key: "current_stage", Label: "当前工序"},
			{Key: "status", Label: "状态"},
		},
	},
	{
		Key: "field_delivery_receipts", Label: "签收入库", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "doc_no", Label: "单号", Required: true},
			{Key: "status", Label: "状态"},
			{Key: "correlation_id", Label: "链路 ID"},
			{Key: "remark", Label: "备注"},
		},
	},
	{
		Key: "field_installations", Label: "安装调试", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "doc_no", Label: "单号", Required: true},
			{Key: "status", Label: "状态"},
			{Key: "correlation_id", Label: "链路 ID"},
			{Key: "remark", Label: "备注"},
		},
	},
	{
		Key: "field_acceptances", Label: "验收上线", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "doc_no", Label: "单号", Required: true},
			{Key: "status", Label: "状态"},
			{Key: "correlation_id", Label: "链路 ID"},
			{Key: "remark", Label: "备注"},
		},
	},
	{
		Key: "field_assets", Label: "资产管理", Exportable: true, Importable: true,
		Columns: []Column{
			{Key: "doc_no", Label: "单号", Required: true},
			{Key: "status", Label: "状态"},
			{Key: "correlation_id", Label: "链路 ID"},
			{Key: "remark", Label: "备注"},
		},
	},
	{
		Key: "invoices", Label: "财务发票", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "invoice_no", Label: "发票号"},
			{Key: "status", Label: "状态"},
			{Key: "total_amount", Label: "金额"},
			{Key: "tax_amount", Label: "税额"},
			{Key: "issue_date", Label: "开票日期"},
		},
	},
	{
		Key: "payments", Label: "收款记录", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "payment_no", Label: "收款单号"},
			{Key: "invoice_no", Label: "发票号"},
			{Key: "amount", Label: "金额"},
			{Key: "payment_method", Label: "方式"},
			{Key: "paid_at", Label: "收款时间"},
		},
	},
	{
		Key: "contracts", Label: "合同", Exportable: true, Importable: false,
		Columns: []Column{
			{Key: "contract_no", Label: "合同编号"},
			{Key: "title", Label: "标题"},
			{Key: "contract_type", Label: "类型"},
			{Key: "status", Label: "状态"},
			{Key: "total_amount", Label: "金额"},
			{Key: "party_name", Label: "签约方"},
		},
	},
}

func GetEntityDef(key string) (*EntityDef, bool) {
	for _, e := range Registry {
		if e.Key == key {
			return &e, true
		}
	}
	return nil, false
}
