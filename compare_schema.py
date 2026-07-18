import re

def parse_schema_fields(schema_content, table_name):
    pattern = re.compile(
        r'CREATE TABLE ' + re.escape(table_name) + r'\s*\((.+?)\)\s*ENGINE=',
        re.IGNORECASE | re.DOTALL
    )
    match = pattern.search(schema_content)
    if not match:
        return None
    
    body = match.group(1)
    fields = []
    lines = body.split('\n')
    for line in lines:
        line = line.strip()
        if not line or line.startswith('INDEX') or line.startswith('CONSTRAINT') or line.startswith('PRIMARY KEY') or line.startswith('UNIQUE') or line.startswith('FOREIGN KEY') or line.startswith('KEY'):
            continue
        field_match = re.match(r'`?(\w+)`?\s+', line)
        if field_match:
            fields.append(field_match.group(1))
    return fields

def parse_insert_fields(sql_content, table_name):
    pattern = re.compile(
        r'INSERT INTO ' + re.escape(table_name) + r'\s*\(([^)]+)\)',
        re.IGNORECASE
    )
    match = pattern.search(sql_content)
    if not match:
        return None
    fields = [f.strip() for f in match.group(1).split(',')]
    return fields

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

with open('d:/dev/manufacturing-base-trae/database/init-database.sql', 'r', encoding='utf-8') as f:
    schema_content = f.read()

with open('d:/dev/manufacturing-base-trae/database/test_data_to_run.sql', 'r', encoding='utf-8') as f:
    sql_content = f.read()

print("=" * 70)
print("对比 schema 字段与 INSERT 字段")
print("=" * 70)

all_ok = True
for table in tables:
    schema_fields = parse_schema_fields(schema_content, table)
    insert_fields = parse_insert_fields(sql_content, table)
    
    if schema_fields is None:
        print(f"  [未找到schema] {table}")
        continue
    if insert_fields is None:
        print(f"  [未找到INSERT] {table}")
        continue
    
    schema_set = set(schema_fields)
    insert_set = set(insert_fields)
    
    missing_in_insert = schema_set - insert_set
    extra_in_insert = insert_set - schema_set
    
    if missing_in_insert or extra_in_insert:
        print(f"  [不匹配] {table}")
        if missing_in_insert:
            print(f"    INSERT 缺失字段: {missing_in_insert}")
        if extra_in_insert:
            print(f"    INSERT 多余字段: {extra_in_insert}")
        all_ok = False
    else:
        order_ok = schema_fields == insert_fields
        if order_ok:
            print(f"  [OK] {table}: {len(schema_fields)}个字段, 顺序一致")
        else:
            print(f"  [顺序不同] {table}: {len(schema_fields)}个字段, 字段齐全但顺序不同")

print("=" * 70)
if all_ok:
    print("所有表字段与 schema 完全匹配！")
else:
    print("存在字段不匹配的表，请检查！")
print("=" * 70)
