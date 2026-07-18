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

def fix_sales_orders(content):
    table_name = 'sales_orders'
    pattern = re.compile(
        r'INSERT INTO ' + re.escape(table_name) + r'\s*\(([^)]+)\)\s*VALUES\s*(.+?);',
        re.IGNORECASE | re.DOTALL
    )
    
    def replace_fn(match):
        fields_str = match.group(1)
        values_str = match.group(2)
        
        fields = [f.strip() for f in fields_str.split(',')]
        
        project_id_idx = None
        for i, f in enumerate(fields):
            if f == 'project_id':
                project_id_idx = i
                break
        
        if project_id_idx is None:
            return match.group(0)
        
        new_fields = fields[:project_id_idx] + fields[project_id_idx+1:]
        
        value_rows = extract_value_rows(values_str)
        new_rows = []
        for row in value_rows:
            vals = split_values(row)
            new_vals = vals[:project_id_idx] + vals[project_id_idx+1:]
            new_rows.append('(' + ', '.join(new_vals) + ')')
        
        new_fields_str = ', '.join(new_fields)
        new_values_str = ',\n'.join(new_rows)
        
        return f'INSERT INTO {table_name} ({new_fields_str})\nVALUES\n{new_values_str};'
    
    new_content, count = pattern.subn(replace_fn, content)
    print(f"修复了 {count} 组 {table_name} 的 INSERT 语句")
    return new_content

with open('d:/dev/manufacturing-base-trae/database/test_data_to_run.sql', 'r', encoding='utf-8') as f:
    content = f.read()

content = fix_sales_orders(content)

with open('d:/dev/manufacturing-base-trae/database/test_data_to_run.sql', 'w', encoding='utf-8') as f:
    f.write(content)

print("保存完成")
