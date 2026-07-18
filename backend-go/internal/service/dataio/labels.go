package dataio

// formatExportValue 将原始值格式化为导出友好的展示文本
func formatExportValue(entityType, key, raw string) string {
	if raw == "" {
		return raw
	}
	if label := statusLabel(entityType, key, raw); label != "" {
		return label
	}
	return raw
}

func statusLabel(entityType, key, raw string) string {
	if key != "status" && key != "result" {
		return ""
	}
	m := entityStatusLabels(entityType)
	if m == nil {
		return ""
	}
	if label, ok := m[raw]; ok {
		return label
	}
	return ""
}

func entityStatusLabels(entityType string) map[string]string {
	switch entityType {
	case "suppliers":
		return map[string]string{"active": "启用", "inactive": "停用"}
	case "purchase_orders":
		return map[string]string{
			"draft": "草稿", "submitted": "已提交", "approved": "已审批", "shipped": "已发货",
			"received": "已收货", "closed": "已关闭", "rejected": "已驳回", "cancelled": "已取消",
		}
	case "production_orders":
		return map[string]string{
			"planned": "计划中", "released": "已下达", "in_progress": "生产中",
			"completed": "已完工", "closed": "已关闭", "cancelled": "已取消",
		}
	case "quality_inspections":
		return map[string]string{"pass": "合格", "fail": "不合格", "pending": "待检"}
	case "shipments":
		return map[string]string{
			"created": "已创建", "shipped": "已发货", "in_transit": "运输中",
			"delivered": "已签收", "closed": "已关闭", "exception": "异常",
		}
	case "sales_orders":
		return map[string]string{
			"draft": "草稿", "confirmed": "已确认", "shipped": "已发货",
			"closed": "已关闭", "cancelled": "已取消",
		}
	case "outbound_orders":
		return map[string]string{
			"draft": "草稿", "pending": "待出库", "completed": "已出库", "cancelled": "已取消",
		}
	case "projects":
		return map[string]string{
			"planning": "规划中", "active": "进行中", "completed": "已完成", "archived": "已归档",
		}
	case "invoices":
		return map[string]string{
			"draft": "草稿", "sent": "已发送", "paid": "已付款", "cancelled": "已取消",
		}
	case "field_delivery_receipts", "field_installations", "field_acceptances", "field_assets":
		return map[string]string{
			"draft": "草稿", "submitted": "已提交", "confirmed": "已确认",
			"completed": "已完成", "cancelled": "已取消",
		}
	default:
		return nil
	}
}
