import re

input_file = r'd:\dev\manufacturing-base-trae\database\test_data_to_run.sql'
output_file = r'd:\dev\manufacturing-base-trae\database\test_data_to_run.sql'

with open(input_file, 'r', encoding='utf-8') as f:
    content = f.read()

def split_values(s):
    """按逗号分割值列表，但忽略括号内的逗号"""
    result = []
    current = []
    depth = 0
    for ch in s:
        if ch == '(':
            depth += 1
            current.append(ch)
        elif ch == ')':
            depth -= 1
            current.append(ch)
        elif ch == ',' and depth == 0:
            result.append(''.join(current).strip())
            current = []
        else:
            current.append(ch)
    if current:
        result.append(''.join(current).strip())
    return result

def extract_value_rows(values_str):
    """从 VALUES 部分提取每行记录（每行是一个括号内的值列表）"""
    rows = []
    i = 0
    while i < len(values_str):
        if values_str[i] == '(':
            depth = 1
            j = i + 1
            while j < len(values_str) and depth > 0:
                if values_str[j] == '(':
                    depth += 1
                elif values_str[j] == ')':
                    depth -= 1
                j += 1
            row_content = values_str[i+1:j-1]
            rows.append(split_values(row_content))
            i = j
        else:
            i += 1
    return rows

def fix_table(content, table_name, old_fields_list, new_fields_list, value_transform_fn):
    """
    修复指定表的所有 INSERT 语句
    value_transform_fn: 函数，接受旧值列表，返回新值列表
    """
    old_fields_str = ', '.join(old_fields_list)
    new_fields_str = ', '.join(new_fields_list)
    
    # 匹配 INSERT INTO table_name (...)  ...  ;
    # 使用更宽松的匹配，支持多行和多记录
    pattern = re.compile(
        r'INSERT INTO ' + re.escape(table_name) + r'\s*\(([^)]+)\)\s*VALUES\s*(.+?);',
        re.IGNORECASE | re.DOTALL
    )
    
    def replace_fn(match):
        fields_part = match.group(1).strip()
        values_part = match.group(2)
        
        # 确认字段列表匹配
        fields = [f.strip() for f in fields_part.split(',')]
        if fields != old_fields_list:
            # 不匹配则返回原文
            return match.group(0)
        
        # 提取值行
        value_rows = extract_value_rows(values_part)
        
        # 转换每行
        new_rows = []
        for row in value_rows:
            new_row = value_transform_fn(row)
            new_rows.append('(' + ', '.join(new_row) + ')')
        
        # 重新构建
        result = f'INSERT INTO {table_name} ({new_fields_str})\nVALUES\n'
        result += ',\n'.join(new_rows) + ';'
        return result
    
    new_content, count = pattern.subn(replace_fn, content)
    return new_content, count

fixes = []

# =====================================================
# 1. projects 表
# =====================================================
projects_old_fields = ['id', 'code', 'name', 'customer_id', 'customer_name', 'flow_line_id', 'status', 'current_stage', 'root_correlation_id', 'created_by', 'created_at']
projects_new_fields = ['id', 'code', 'name', 'customer_id', 'customer_name', 'flow_line_id', 'status', 'current_stage', 'root_correlation_id', 'parent_project_id', 'remark', 'ext_attrs', 'created_by', 'created_at', 'updated_at', 'deleted_at']

def transform_projects(vals):
    # 原: 0:id, 1:code, 2:name, 3:customer_id, 4:customer_name, 5:flow_line_id, 6:status, 7:current_stage, 8:root_correlation_id, 9:created_by, 10:created_at
    # 新: 增加 parent_project_id(NULL), remark(NULL), ext_attrs(NULL) 在 root_correlation_id 后
    #     增加 updated_at(@now), deleted_at(NULL) 在最后
    return (vals[:9] + ['NULL', 'NULL', 'NULL'] + vals[9:11] + ['@now', 'NULL'])

content, count = fix_table(content, 'projects', projects_old_fields, projects_new_fields, transform_projects)
fixes.append(f'projects: 修复了 {count} 个 INSERT')

# =====================================================
# 2. goods_batches 表
# =====================================================
gb_old_fields = ['id', 'lot_no', 'project_id', 'material_id', 'material_name', 'quantity', 'unit', 'flow_line_id', 'lifecycle', 'current_stage', 'correlation_id', 'created_at']
gb_new_fields = ['id', 'lot_no', 'project_id', 'material_id', 'material_name', 'quantity', 'unit', 'flow_line_id', 'lifecycle', 'current_stage', 'correlation_id', 'parent_batch_id', 'merged_from', 'remark', 'ext_attrs', 'created_at', 'updated_at', 'deleted_at']

def transform_gb(vals):
    return (vals[:11] + ['NULL', 'NULL', 'NULL', 'NULL'] + vals[11:12] + ['@now', 'NULL'])

content, count = fix_table(content, 'goods_batches', gb_old_fields, gb_new_fields, transform_gb)
fixes.append(f'goods_batches: 修复了 {count} 个 INSERT')

# =====================================================
# 3. contracts 表
# =====================================================
c_old_fields = ['id', 'contract_no', 'title', 'contract_type', 'stage', 'reference_type', 'reference_id', 'correlation_id', 'party_type', 'party_id', 'party_name', 'project_id', 'total_amount', 'currency', 'status', 'sign_date', 'effective_date', 'expiry_date', 'created_by', 'created_at']
c_new_fields = ['id', 'contract_no', 'title', 'contract_type', 'stage', 'reference_type', 'reference_id', 'party_type', 'party_id', 'party_name', 'material_id', 'material_name', 'correlation_id', 'project_id', 'batch_id', 'total_amount', 'currency', 'status', 'sign_date', 'effective_date', 'expiry_date', 'remark', 'created_by', 'created_at', 'updated_at']

def transform_contracts(vals):
    # 原: 0:id, 1:contract_no, 2:title, 3:contract_type, 4:stage, 5:reference_type, 6:reference_id, 7:correlation_id, 8:party_type, 9:party_id, 10:party_name, 11:project_id, 12:total_amount, 13:currency, 14:status, 15:sign_date, 16:effective_date, 17:expiry_date, 18:created_by, 19:created_at
    # 新: ...reference_id(6), party_type(8), party_id(9), party_name(10), material_id(新增), material_name(新增), correlation_id(7), project_id(11), batch_id(新增), total_amount(12), ...expiry_date(17), remark(新增), created_by(18), created_at(19), updated_at(新增)
    return (vals[:7] +  # id, contract_no, title, contract_type, stage, reference_type, reference_id
            [vals[8], vals[9], vals[10]] +  # party_type, party_id, party_name
            ['NULL', 'NULL'] +  # material_id, material_name
            [vals[7]] +  # correlation_id
            [vals[11]] +  # project_id
            ['NULL'] +  # batch_id
            vals[12:18] +  # total_amount, currency, status, sign_date, effective_date, expiry_date
            ['NULL'] +  # remark
            vals[18:20] +  # created_by, created_at
            ['@now'])  # updated_at

content, count = fix_table(content, 'contracts', c_old_fields, c_new_fields, transform_contracts)
fixes.append(f'contracts: 修复了 {count} 个 INSERT')

# =====================================================
# 4. sales_orders 表
# =====================================================
so_old_fields = ['id', 'order_no', 'customer_id', 'correlation_id', 'status', 'total_amount', 'currency', 'remark', 'created_by', 'created_at']
so_new_fields = ['id', 'order_no', 'customer_id', 'correlation_id', 'project_id', 'status', 'total_amount', 'currency', 'remark', 'created_by', 'created_at', 'updated_at']

def transform_so(vals):
    return vals[:4] + ['NULL'] + vals[4:10] + ['@now']

content, count = fix_table(content, 'sales_orders', so_old_fields, so_new_fields, transform_so)
fixes.append(f'sales_orders: 修复了 {count} 个 INSERT')

# =====================================================
# 5. production_orders 表
# =====================================================
po_old_fields = ['id', 'order_no', 'product_id', 'bom_id', 'correlation_id', 'status', 'planned_qty', 'actual_qty', 'start_date', 'end_date', 'remark', 'created_by', 'created_at']
po_new_fields = ['id', 'order_no', 'product_id', 'bom_id', 'correlation_id', 'project_id', 'batch_id', 'status', 'planned_qty', 'actual_qty', 'start_date', 'end_date', 'remark', 'created_by', 'created_at', 'updated_at', 'deleted_at']

def transform_po(vals):
    return vals[:5] + ['NULL', 'NULL'] + vals[5:13] + ['@now', 'NULL']

content, count = fix_table(content, 'production_orders', po_old_fields, po_new_fields, transform_po)
fixes.append(f'production_orders: 修复了 {count} 个 INSERT')

# =====================================================
# 6. purchase_orders 表
# =====================================================
pur_old_fields = ['id', 'order_no', 'supplier_id', 'correlation_id', 'status', 'order_date', 'expected_date', 'total_amount', 'currency', 'remark', 'created_by', 'created_at']
pur_new_fields = ['id', 'order_no', 'supplier_id', 'correlation_id', 'project_id', 'batch_id', 'status', 'order_date', 'expected_date', 'total_amount', 'currency', 'remark', 'ext_attrs', 'created_by', 'approved_by', 'approved_at', 'created_at', 'updated_at', 'deleted_at']

def transform_pur(vals):
    return (vals[:4] + ['NULL', 'NULL'] + vals[4:10] + ['NULL'] + vals[10:11] + ['NULL', 'NULL'] + vals[11:12] + ['@now', 'NULL'])

content, count = fix_table(content, 'purchase_orders', pur_old_fields, pur_new_fields, transform_pur)
fixes.append(f'purchase_orders: 修复了 {count} 个 INSERT')

# =====================================================
# 7. quality_inspections 表 (注意: 移除 pdf_report_url)
# =====================================================
qi_old_fields = ['id', 'inspection_no', 'template_id', 'inspection_type', 'source_type', 'source_id', 'correlation_id', 'result', 'defect_count', 'inspector_id', 'inspection_date', 'report_generated', 'report_url', 'pdf_report_url', 'remark', 'created_at']
qi_new_fields = ['id', 'inspection_no', 'template_id', 'inspection_type', 'source_type', 'source_id', 'correlation_id', 'project_id', 'batch_id', 'result', 'measurements', 'defect_count', 'inspector_id', 'inspection_date', 'report_generated', 'report_url', 'remark', 'created_at', 'updated_at']

def transform_qi(vals):
    # 原: 0:id, 1:inspection_no, 2:template_id, 3:inspection_type, 4:source_type, 5:source_id, 6:correlation_id, 7:result, 8:defect_count, 9:inspector_id, 10:inspection_date, 11:report_generated, 12:report_url, 13:pdf_report_url, 14:remark, 15:created_at
    # 新: 移除 pdf_report_url(13), 新增 project_id, batch_id 在 correlation_id(6) 后, measurements 在 result(7) 后, updated_at 在最后
    return (vals[:7] + ['NULL', 'NULL'] + [vals[7]] + ['NULL'] + vals[8:13] + vals[14:16] + ['@now'])

content, count = fix_table(content, 'quality_inspections', qi_old_fields, qi_new_fields, transform_qi)
fixes.append(f'quality_inspections: 修复了 {count} 个 INSERT')

# =====================================================
# 8. outbound_orders 表
# =====================================================
oo_old_fields = ['id', 'doc_no', 'correlation_id', 'material_id', 'warehouse_id', 'quantity', 'lot_no', 'status', 'remark', 'created_by', 'created_at']
oo_new_fields = ['id', 'doc_no', 'project_id', 'batch_id', 'correlation_id', 'material_id', 'warehouse_id', 'quantity', 'lot_no', 'shipment_id', 'status', 'remark', 'created_by', 'created_at', 'updated_at', 'deleted_at']

def transform_oo(vals):
    return (vals[:2] + ['NULL', 'NULL'] + vals[2:7] + ['NULL'] + vals[7:11] + ['@now', 'NULL'])

content, count = fix_table(content, 'outbound_orders', oo_old_fields, oo_new_fields, transform_oo)
fixes.append(f'outbound_orders: 修复了 {count} 个 INSERT')

# =====================================================
# 9. shipments 表 (有两种形式)
# =====================================================
# 形式1: 有 actual_arrival
ship2_old_fields = ['id', 'shipment_no', 'sales_order_id', 'correlation_id', 'carrier', 'tracking_no', 'status', 'shipping_date', 'estimated_arrival', 'actual_arrival', 'created_by', 'created_at']
ship2_new_fields = ['id', 'shipment_no', 'sales_order_id', 'correlation_id', 'project_id', 'batch_id', 'carrier', 'tracking_no', 'status', 'shipping_date', 'estimated_arrival', 'actual_arrival', 'delivery_proof_url', 'created_by', 'created_at', 'updated_at']

def transform_ship2(vals):
    return vals[:4] + ['NULL', 'NULL'] + vals[4:10] + ['NULL'] + vals[10:12] + ['@now']

content, count = fix_table(content, 'shipments', ship2_old_fields, ship2_new_fields, transform_ship2)
fixes.append(f'shipments (有actual_arrival): 修复了 {count} 个 INSERT')

# 形式2: 没有 actual_arrival
ship1_old_fields = ['id', 'shipment_no', 'sales_order_id', 'correlation_id', 'carrier', 'tracking_no', 'status', 'shipping_date', 'estimated_arrival', 'created_by', 'created_at']
ship1_new_fields = ['id', 'shipment_no', 'sales_order_id', 'correlation_id', 'project_id', 'batch_id', 'carrier', 'tracking_no', 'status', 'shipping_date', 'estimated_arrival', 'actual_arrival', 'delivery_proof_url', 'created_by', 'created_at', 'updated_at']

def transform_ship1(vals):
    return vals[:4] + ['NULL', 'NULL'] + vals[4:9] + ['NULL', 'NULL'] + vals[9:11] + ['@now']

content, count = fix_table(content, 'shipments', ship1_old_fields, ship1_new_fields, transform_ship1)
fixes.append(f'shipments (无actual_arrival): 修复了 {count} 个 INSERT')

# =====================================================
# 10. invoices 表
# =====================================================
inv_old_fields = ['id', 'invoice_no', 'invoice_type', 'reference_type', 'reference_id', 'correlation_id', 'customer_id', 'total_amount', 'tax_amount', 'currency', 'status', 'issue_date', 'due_date', 'created_by', 'created_at']
inv_new_fields = ['id', 'invoice_no', 'invoice_type', 'reference_type', 'reference_id', 'correlation_id', 'project_id', 'batch_id', 'customer_id', 'total_amount', 'tax_amount', 'currency', 'status', 'issue_date', 'due_date', 'created_by', 'created_at', 'updated_at']

def transform_inv(vals):
    return vals[:6] + ['NULL', 'NULL'] + vals[6:15] + ['@now']

content, count = fix_table(content, 'invoices', inv_old_fields, inv_new_fields, transform_inv)
fixes.append(f'invoices: 修复了 {count} 个 INSERT')

# =====================================================
# 11. approval_records 表
# =====================================================
ar_old_fields = ['id', 'entity_type', 'entity_id', 'approval_type', 'status', 'approver_id', 'comment', 'created_at']
ar_new_fields = ['id', 'entity_type', 'entity_id', 'approval_type', 'status', 'approver_id', 'approver_name', 'comment', 'created_at', 'approved_at']

def transform_ar(vals):
    status_val = vals[4].strip("'\"")
    if '已审批' in status_val or '已完成' in status_val:
        approved_at_val = '@now'
    else:
        approved_at_val = 'NULL'
    return vals[:6] + ["'Admin User'"] + vals[6:8] + [approved_at_val]

content, count = fix_table(content, 'approval_records', ar_old_fields, ar_new_fields, transform_ar)
fixes.append(f'approval_records: 修复了 {count} 个 INSERT')

# =====================================================
# 12. inventory_transactions 表
# =====================================================
it_old_fields = ['id', 'transaction_no', 'material_id', 'warehouse_id', 'lot_no', 'transaction_type', 'quantity', 'source_type', 'source_id', 'reference_no', 'created_by', 'created_at']
it_new_fields = ['id', 'transaction_no', 'material_id', 'warehouse_id', 'lot_no', 'transaction_type', 'quantity', 'before_qty', 'after_qty', 'source_type', 'source_id', 'reference_no', 'created_by', 'created_at']

def transform_it(vals):
    return vals[:7] + ['NULL', 'NULL'] + vals[7:12]

content, count = fix_table(content, 'inventory_transactions', it_old_fields, it_new_fields, transform_it)
fixes.append(f'inventory_transactions: 修复了 {count} 个 INSERT')

# =====================================================
# 13. traceability_events 表
# =====================================================
te_old_fields = ['id', 'event_id', 'event_type', 'aggregate_type', 'aggregate_id', 'correlation_id', 'event_data', 'user_id', 'occurred_at']
te_new_fields = ['id', 'event_id', 'event_type', 'aggregate_type', 'aggregate_id', 'correlation_id', 'causation_id', 'event_data', 'metadata', 'user_id', 'source_ip', 'user_agent', 'occurred_at']

def transform_te(vals):
    return vals[:6] + ['NULL'] + [vals[6]] + ['NULL'] + [vals[7]] + ['NULL', 'NULL'] + [vals[8]]

content, count = fix_table(content, 'traceability_events', te_old_fields, te_new_fields, transform_te)
fixes.append(f'traceability_events: 修复了 {count} 个 INSERT')

# 写回文件
with open(output_file, 'w', encoding='utf-8') as f:
    f.write(content)

print("修复完成！以下是修复内容：")
for fix in fixes:
    print(f"  - {fix}")
