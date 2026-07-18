import re

def split_values(value_str):
    values = []
    current = ''
    depth = 0
    in_string = False
    escape = False
    for c in value_str:
        if escape:
            current += c
            escape = False
            continue
        if c == '\\':
            current += c
            escape = True
            continue
        if c == "'":
            in_string = not in_string
            current += c
            continue
        if in_string:
            current += c
            continue
        if c == '(':
            depth += 1
            current += c
            continue
        if c == ')':
            depth -= 1
            current += c
            continue
        if c == ',' and depth == 0:
            values.append(current.strip())
            current = ''
            continue
        current += c
    if current.strip():
        values.append(current.strip())
    return values

def extract_value_rows(values_str):
    rows = []
    current_row = ''
    depth = 0
    in_string = False
    escape = False
    for c in values_str:
        if escape:
            current_row += c
            escape = False
            continue
        if c == '\\':
            current_row += c
            escape = True
            continue
        if c == "'":
            in_string = not in_string
            current_row += c
            continue
        if in_string:
            current_row += c
            continue
        if c == '(':
            if depth == 0:
                current_row = ''
            else:
                current_row += c
            depth += 1
            continue
        if c == ')':
            depth -= 1
            if depth == 0:
                rows.append(current_row.strip())
            else:
                current_row += c
            continue
        current_row += c
    return rows

def verify_table(content, table_name):
    pattern = re.compile(
        r'INSERT INTO ' + re.escape(table_name) + r'\s*\(([^)]+)\)\s*VALUES\s*(.+?);',
        re.IGNORECASE | re.DOTALL
    )
    matches = list(pattern.finditer(content))
    if not matches:
        print(f"  [未找到] {table_name}")
        return False
    
    all_ok = True
    for i, match in enumerate(matches):
        fields_str = match.group(1)
        values_str = match.group(2)
        
        fields = [f.strip() for f in fields_str.split(',')]
        value_rows = extract_value_rows(values_str)
        
        for j, row in enumerate(value_rows):
            vals = split_values(row)
            if len(vals) != len(fields):
                print(f"  [不匹配] {table_name} 第{i+1}组 第{j+1}行: 字段={len(fields)}个, 值={len(vals)}个")
                all_ok = False
                if len(fields) < 30:
                    print(f"    字段: {fields}")
                    print(f"    值数量: {len(vals)}")
    
    if all_ok:
        print(f"  [OK] {table_name}: {len(matches)}组 INSERT, 字段数={len(fields)}")
    
    return all_ok

tables = [
    'projects',
    'goods_batches',
    'contracts',
    'sales_orders',
    'production_orders',
    'purchase_orders',
    'quality_inspections',
    'outbound_orders',
    'shipments',
    'invoices',
    'approval_records',
    'inventory_transactions',
    'traceability_events'
]

with open('d:/dev/manufacturing-base-trae/database/test_data_to_run.sql', 'r', encoding='utf-8') as f:
    content = f.read()

print("=" * 60)
print("验证所有表的字段与值匹配情况")
print("=" * 60)

all_ok = True
for table in tables:
    if not verify_table(content, table):
        all_ok = False

print("=" * 60)
if all_ok:
    print("所有表验证通过！")
else:
    print("存在不匹配的表，请检查！")
print("=" * 60)
