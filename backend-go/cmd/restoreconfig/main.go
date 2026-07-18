package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("重新导入缺失的配置数据...")

	_, err := db.Exec(`
		INSERT INTO entity_capabilities (id, entity_type, capability_key, capability_name, capability_type, icon, sort_order, is_active, config_json) VALUES
		(UUID(), 'purchase_order', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/purchase/orders/{id}/trace"}'),
		(UUID(), 'purchase_order', 'revise', '修订', 'action', 'Edit', 2, 1, '{"api": "/api/v1/purchase/orders/{id}/revise"}'),
		(UUID(), 'purchase_order', 'approve', '审批', 'action', 'CheckCircle', 3, 1, '{"api": "/api/v1/purchase/orders/{id}/approve"}'),
		(UUID(), 'purchase_order', 'export', '导出', 'action', 'Download', 4, 1, '{"api": "/api/v1/purchase/orders/{id}/export"}'),
		(UUID(), 'production_order', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/production/orders/{id}/trace"}'),
		(UUID(), 'production_order', 'revise', '修订', 'action', 'Edit', 2, 1, '{"api": "/api/v1/production/orders/{id}/revise"}'),
		(UUID(), 'production_order', 'approve', '审批', 'action', 'CheckCircle', 3, 1, '{"api": "/api/v1/production/orders/{id}/approve"}'),
		(UUID(), 'project', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/projects/{id}/trace"}'),
		(UUID(), 'project', 'linkage', '关联', 'link', 'Link', 2, 1, '{"api": "/api/v1/projects/{id}/linkage"}'),
		(UUID(), 'contract', 'trace', '追溯', 'action', 'GitBranch', 1, 1, '{"api": "/api/v1/contracts/{id}/trace"}'),
		(UUID(), 'contract', 'related', '关联单据', 'link', 'Link', 2, 1, '{"api": "/api/v1/contracts/{id}/related"}')
	`)
	if err != nil {
		fmt.Printf("导入 entity_capabilities 失败: %v\n", err)
	} else {
		fmt.Println("entity_capabilities 导入成功")
	}

	_, err = db.Exec(`
		INSERT INTO entity_links (id, source_entity_type, target_entity_type, link_type, link_name, display_order, is_active, config_json) VALUES
		(UUID(), 'project', 'purchase_order', 'child', '采购订单', 1, 1, '{"displayField": "order_no", "api": "/api/v1/purchase/orders?project_id={source_id}"}'),
		(UUID(), 'project', 'production_order', 'child', '生产订单', 2, 1, '{"displayField": "order_no", "api": "/api/v1/production/orders?project_id={source_id}"}'),
		(UUID(), 'project', 'sales_order', 'child', '销售订单', 3, 1, '{"displayField": "order_no", "api": "/api/v1/logistics/sales-orders?project_id={source_id}"}'),
		(UUID(), 'project', 'shipment', 'child', '发货单', 4, 1, '{"displayField": "shipment_no", "api": "/api/v1/logistics/shipments?project_id={source_id}"}'),
		(UUID(), 'project', 'quality_inspection', 'child', '质检记录', 5, 1, '{"displayField": "inspection_no", "api": "/api/v1/quality/inspections?project_id={source_id}"}'),
		(UUID(), 'project', 'contract', 'reference', '关联合同', 6, 1, '{"displayField": "contract_no", "api": "/api/v1/contracts?project_id={source_id}"}'),
		(UUID(), 'purchase_order', 'project', 'parent', '所属项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}'),
		(UUID(), 'purchase_order', 'supplier', 'reference', '供应商', 2, 1, '{"displayField": "name", "api": "/api/v1/purchase/suppliers/{target_id}"}'),
		(UUID(), 'production_order', 'project', 'parent', '所属项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}'),
		(UUID(), 'sales_order', 'customer', 'reference', '客户', 1, 1, '{"displayField": "name", "api": "/api/v1/logistics/customers/{target_id}"}'),
		(UUID(), 'contract', 'project', 'reference', '关联项目', 1, 1, '{"displayField": "name", "api": "/api/v1/projects/{target_id}"}')
	`)
	if err != nil {
		fmt.Printf("导入 entity_links 失败: %v\n", err)
	} else {
		fmt.Println("entity_links 导入成功")
	}

	fmt.Println("\n数据恢复完成！")
}