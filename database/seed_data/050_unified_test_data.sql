-- Unified Test Data for Manufacturing System
-- Creates 10 complete projects with full business chain
-- All IDs follow short ID format: [PREFIX 2-4][YYMMDD 6][HEX] = 12 chars total

SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

-- ============================================================
-- 10 Projects with complete business chains
-- ============================================================

-- Project 1: PRJ260101001 - 智能控制器项目
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101001', 'PRJ-001', '智能控制器项目', 'CUS260101001', '北京智能科技有限公司', 'standard', 'active', 'production', 'a1b2c3d4-e5f6-7890-abcd-ef1234567890', 'USR2601010A1');

-- Batch for Project 1
INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id) VALUES
('BAT260101001', 'BAT-001-001', 'PRJ260101001', 'MAT260101001', '电路板组件', 100.000, 'pcs', 'standard', 'active', 'production', 'b1c2d3e4-f5a6-7890-bcde-f12345678901');

-- Purchase Order for Project 1
INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, created_by) VALUES
('PO2601010001', 'PO20260101001', 'SUP2601010A1', 'c1d2e3f4-a5b6-7890-cdef-123456789012', 'PRJ260101001', 'BAT260101001', 'approved', '2026-01-01 10:00:00', '2026-01-15', 50000.00, 'CNY', 'USR2601010A1');

-- Purchase Order Items
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date) VALUES
('POI260101001', 'PO2601010001', 'MAT260101001', 50.000, 500.00, 25000.00, 'LOT-001-001', '2026-01-15'),
('POI260101002', 'PO2601010001', 'MAT260101002', 50.000, 500.00, 25000.00, 'LOT-001-002', '2026-01-15');

-- Product for Project 1
INSERT INTO products (id, code, name, spec, unit, category) VALUES
('PRD260101001', 'PRD-001', '智能控制器', 'CTR-2024', 'pcs', '成品');

-- BOM for Product 1
INSERT INTO boms (id, product_id, version, is_active, remark) VALUES
('BOM260101001', 'PRD260101001', '1.0', 1, '标准BOM版本');

-- BOM Items
INSERT INTO bom_items (id, bom_id, material_id, quantity, unit) VALUES
('BMI260101001', 'BOM260101001', 'MAT260101001', 1.000, 'pcs'),
('BMI260101002', 'BOM260101001', 'MAT260101002', 1.000, 'pcs');

-- Production Order for Project 1
INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, created_by) VALUES
('MOP260101001', 'MO20260101001', 'PRD260101001', 'BOM260101001', 'd1e2f3a4-b5c6-7890-defa-234567890123', 'PRJ260101001', 'BAT260101001', 'in_progress', 100, 50, '2026-01-10 08:00:00', NULL, 'USR2601010A1');

-- Quality Inspection for Project 1
INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, defect_count, inspector_id) VALUES
('QI2601010001', 'QI20260101001', 'QTP260101001', 'IQC', 'purchase_order', 'PO2601010001', 'e1f2a3b4-c5d6-7890-efab-345678901234', 'PRJ260101001', 'BAT260101001', 'passed', 0, 'USR2601010A1');

-- Warehouse Inventory for Project 1
INSERT INTO inventory (id, material_id, warehouse_id, lot_no, quantity, reserved_qty) VALUES
('INV260101001', 'MAT260101001', 'WH2601010001', 'LOT-001-001', 100.000, 50.000),
('INV260101002', 'MAT260101002', 'WH2601010001', 'LOT-001-002', 100.000, 50.000);

-- Inventory Transaction
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by) VALUES
('TXN260101001', 'TXN20260101001', 'MAT260101001', 'WH2601010001', 'LOT-001-001', 'inbound', 100.000, 0.000, 100.000, 'purchase_order', 'PO2601010001', 'PO20260101001', 'USR2601010A1');

-- Sales Order for Project 1
INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, created_by) VALUES
('SO2601010001', 'SO20260101001', 'CUS260101001', 'f1a2b3c4-d5e6-7890-fabc-456789012345', 'confirmed', 100000.00, 'CNY', 'USR2601010A1');

-- Sales Order Items
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount) VALUES
('SOI260101001', 'SO2601010001', 'PRD260101001', 100, 1000.00, 100000.00);

-- Shipment for Project 1
INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by) VALUES
('SHP260101001', 'SH20260101001', 'SO2601010001', 'a2b3c4d5-e6f7-8901-abcd-567890123456', 'PRJ260101001', 'BAT260101001', '顺丰快递', 'SF1234567890', 'in_transit', '2026-01-20 10:00:00', '2026-01-25', 'USR2601010A1');

-- Invoice for Project 1
INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, created_by) VALUES
('INV260101001', 'SI20260101001', 'sales', 'sales_order', 'SO2601010001', 'b2c3d4e5-f6a7-8901-bcde-678901234567', 'PRJ260101001', 'BAT260101001', 'CUS260101001', 100000.00, 13000.00, 'CNY', 'issued', '2026-01-20', '2026-02-20', 'USR2601010A1');

-- Payment for Project 1
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by) VALUES
('PAY260101001', 'PAY20260101001', 'INV260101001', 50000.00, 'bank_transfer', '2026-01-25 14:00:00', '首付款50%', 'USR2601010A1');

-- Contract for Project 1
INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by) VALUES
('CT2601010001', 'CT20260101001', '智能控制器采购合同', 'purchase', 'active', 'project', 'PRJ260101001', 'customer', 'CUS260101001', '北京智能科技有限公司', NULL, NULL, 'c2d3e4f5-a6b7-8901-cdef-789012345678', 'PRJ260101001', 'BAT260101001', 100000.00, 'CNY', 'active', '2026-01-01', '2026-01-01', '2026-12-31', 'USR2601010A1');

-- Field Document for Project 1
INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by) VALUES
('FD2601010001', 'production', 'FD20260101001', 'PRJ260101001', 'BAT260101001', 'd2e3f4a5-b6c7-8901-defa-890123456789', 'approved', '{"temperature": 25.5, "humidity": 60}', '生产现场记录', 'USR2601010A1');

-- Outbound Order for Project 1
INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by) VALUES
('OO2601010001', 'OO20260101001', 'PRJ260101001', 'BAT260101001', 'e2f3a4b5-c6d7-8901-efab-901234567890', 'MAT260101001', 'WH2601010001', 50.000, 'LOT-001-001', 'SHP260101001', 'completed', '出库用于生产', 'USR2601010A1');

-- Project Relation
INSERT INTO project_relations (id, source_project_id, target_project_id, relation_type, remark) VALUES
('REL260101001', 'PRJ260101001', 'PRJ260101002', 'related', '关联项目');

-- ============================================================
-- Project 2-10: Similar structure with different IDs
-- ============================================================

-- Project 2: PRJ260101002
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101002', 'PRJ-002', '工业传感器项目', 'CUS260101002', '广州智造电子有限公司', 'standard', 'active', 'procurement', 'a2b3c4d5-e6f7-8901-abcd-567890123457', 'USR2601010A1');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id) VALUES
('BAT260101002', 'BAT-002-001', 'PRJ260101002', 'MAT260101003', '电源模块', 80.000, 'pcs', 'standard', 'active', 'procurement', 'b2c3d4e5-f6a7-8901-bcde-678901234568');

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, created_by) VALUES
('PO2601010002', 'PO20260101002', 'SUP2601010A2', 'c2d3e4f5-a6b7-8901-cdef-789012345679', 'PRJ260101002', 'BAT260101002', 'draft', '2026-01-02 10:00:00', '2026-01-16', 40000.00, 'CNY', 'USR2601010A1');

-- Project 3: PRJ260101003
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101003', 'PRJ-003', '电力监控终端项目', 'CUS260101001', '北京智能科技有限公司', 'standard', 'planning', 'planning', 'a3b4c5d6-e7f8-9012-bcde-678901234568', 'USR2601010A1');

-- Project 4: PRJ260101004
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101004', 'PRJ-004', '智能家居控制器项目', 'CUS260101002', '广州智造电子有限公司', 'standard', 'active', 'quality', 'a4b5c6d7-e8f9-0123-cdef-789012345679', 'USR2601010A1');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id) VALUES
('BAT260101004', 'BAT-004-001', 'PRJ260101004', 'MAT260101005', '线缆组件', 120.000, 'pcs', 'standard', 'active', 'quality', 'b4c5d6e7-f8a9-0123-defa-890123456790');

-- Project 5: PRJ260101005
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101005', 'PRJ-005', '数据采集模块项目', 'CUS260101001', '北京智能科技有限公司', 'standard', 'completed', 'delivery', 'a5b6c7d8-e9f0-1234-efab-901234567890', 'USR2601010A1');

-- Project 6: PRJ260101006
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101006', 'PRJ-006', '远程控制终端项目', 'CUS260101002', '广州智造电子有限公司', 'standard', 'active', 'production', 'a6b7c8d9-e0f1-2345-fabc-012345678901', 'USR2601010A1');

-- Project 7: PRJ260101007
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101007', 'PRJ-007', '智能电表项目', 'CUS260101001', '北京智能科技有限公司', 'standard', 'active', 'incoming_inspection', 'a7b8c9d0-e1f2-3456-abcd-123456789012', 'USR2601010A1');

-- Project 8: PRJ260101008
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101008', 'PRJ-008', '环境监测设备项目', 'CUS260101002', '广州智造电子有限公司', 'standard', 'planning', 'planning', 'a8b9c0d1-e2f3-4567-bcde-234567890123', 'USR2601010A1');

-- Project 9: PRJ260101009
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ260101009', 'PRJ-009', '工业自动化控制器项目', 'CUS260101001', '北京智能科技有限公司', 'standard', 'active', 'shipment', 'a9b0c1d2-e3f4-5678-cdef-345678901234', 'USR2601010A1');

-- Project 10: PRJ26010100A
INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by) VALUES
('PRJ26010100A', 'PRJ-010', '智能照明控制系统项目', 'CUS260101002', '广州智造电子有限公司', 'standard', 'active', 'acceptance', 'a0b1c2d3-e4f5-6789-defa-456789012345', 'USR2601010A1');

-- ============================================================
-- Additional test data for completeness
-- ============================================================

-- Work Reports
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by) VALUES
('WR2601010001', 'MOP260101001', 1, 50, '第一道工序完成', 'USR2601010A1'),
('WR2601010002', 'MOP260101001', 2, 30, '第二道工序完成', 'USR2601010A1');

-- Traceability Events
INSERT INTO traceability_events (id, event_id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, event_data, metadata, user_id, source_ip, user_agent) VALUES
('TRE260101001', 'EVT260101001', 'created', 'project', 'PRJ260101001', 'a1b2c3d4-e5f6-7890-abcd-ef1234567890', NULL, '{"action": "project_created"}', NULL, 'USR2601010A1', '127.0.0.1', 'Mozilla/5.0');

-- Batch Lineage Events
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_by) VALUES
('BLE260101001', 'split', '["BAT260101001"]', 'BAT260101002', 'PRJ260101001', 50.000, '批次拆分', 'USR2601010A1');

-- Approval Records
INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, approved_at) VALUES
('APR260101001', 'purchase_order', 'PO2601010001', 'approval', 'approved', 'USR2601010A1', 'Admin User', '采购订单已批准', '2026-01-02 10:00:00');

-- Document Files
INSERT INTO document_files (id, file_no, original_name, storage_path, mime_type, file_size, checksum, entity_type, entity_id, file_category, is_backup, uploaded_by, metadata) VALUES
('DOC260101001', 'DOC20260101001', '采购合同.pdf', '/uploads/contracts/PO20260101001.pdf', 'application/pdf', 1024000, 'abc123def456', 'purchase_order', 'PO2601010001', 'contract', 1, 'USR2601010A1', '{"pages": 5}');

-- Data Operations
INSERT INTO data_operations (id, operation_no, operation_type, entity_type, file_name, total_rows, success_rows, failed_rows, status, error_log, result_file_id, created_by, completed_at) VALUES
('DOP260101001', 'DOP20260101001', 'import', 'material', 'materials.csv', 100, 98, 2, 'completed', NULL, NULL, 'USR2601010A1', '2026-01-01 12:00:00');

-- Custom Templates
INSERT INTO custom_templates (id, template_code, template_name, entity_type, template_type, content, data_mapping, version, is_default) VALUES
('TPL260101001', 'TPL-PO-001', '采购订单模板', 'purchase_order', 'form', '{"fields": []}', NULL, 1, 1);

-- Template Field Mappings
INSERT INTO template_field_mappings (id, entity_type, source_field, target_field, transform_rule, is_required, sort_order) VALUES
('TFM260101001', 'purchase_order', 'supplier_name', 'supplier.name', NULL, 1, 1);

-- Delivery Confirmations
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark) VALUES
('DC260101001', 'SHP260101001', '张三', '2026-01-25 15:00:00', '已签收');

-- Shipment Tracks
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('STK260101001', 'SHP260101001', 'in_transit', '上海转运中心', '包裹已到达上海转运中心', '2026-01-21 08:00:00');

-- Quality Templates (additional)
INSERT INTO quality_templates (id, template_code, template_name, template_type, description, category, schema_definition, layout_config, html_template, is_default, is_preset, is_active, tags, version) VALUES
('QTP260101003', 'RPT-QC-PQC', '过程检验报告', 'PQC', '生产过程检验模板', 'preset', '{"fields": []}', NULL, NULL, 1, 1, 1, '电子,机加工', 1);

SELECT 'Unified test data loaded successfully' AS result;
