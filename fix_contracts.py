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
    """从 VALUES 部分提取每行记录"""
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

# =====================================================
# 修复 contracts 表
# =====================================================
# 当前字段顺序（25个，正确的）:
# id, contract_no, title, contract_type, stage, reference_type, reference_id, 
# party_type, party_id, party_name, material_id, material_name, correlation_id, 
# project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, 
# remark, created_by, created_at, updated_at
#
# 但值的顺序（来自第一个脚本的错误输出）是：
# id(0), contract_no(1), title(2), contract_type(3), stage(4), reference_type(5), reference_id(6),
# material_id(7)=NULL, material_name(8)=NULL, correlation_id(9)=@PROJ1_CORR,
# party_type(10)='customer', party_id(11)='550e8400...', party_name(12)='北京智能科技有限公司',
# project_id(13)=@PROJ1_ID, batch_id(14)=NULL,
# total_amount(15)=500000.00, currency(16)='CNY', status(17)='执行中', sign_date(18)='2024-01-15', effective_date(19)='2024-02-01', expiry_date(20)='2024-12-31',
# remark(21)=NULL, created_by(22)=@admin_user_id, created_at(23)=@now, updated_at(24)=@now
#
# 正确的值顺序应该是：
# 索引: 0    1          2     3            4      5              6            7          8         9           10           11            12              13         14        15            16       17      18        19            20           21       22          23        24
#       id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at
#
# 当前错位的值索引:
# 正确位置 <- 当前位置
# 7 (party_type) <- 10
# 8 (party_id) <- 11
# 9 (party_name) <- 12
# 10 (material_id) <- 7
# 11 (material_name) <- 8
# 12 (correlation_id) <- 9
# 其他不变

pattern = re.compile(
    r"INSERT INTO contracts\s*\(([^)]+)\)\s*VALUES\s*(.+?);",
    re.IGNORECASE | re.DOTALL
)

def fix_contracts(match):
    fields_part = match.group(1).strip()
    values_part = match.group(2)
    
    fields = [f.strip() for f in fields_part.split(',')]
    
    # 确认字段数是25个（已经是新的字段列表）
    if len(fields) != 25:
        return match.group(0)
    
    value_rows = extract_value_rows(values_part)
    
    new_rows = []
    for vals in value_rows:
        if len(vals) != 25:
            return match.group(0)
        
        # 重新排列值
        # 当前: [0..6, 7=material_id?, 8=material_name?, 9=correlation_id?, 10=party_type?, 11=party_id?, 12=party_name?, 13..24]
        # 正确: [0..6, 7=party_type, 8=party_id, 9=party_name, 10=material_id, 11=material_name, 12=correlation_id, 13..24]
        new_vals = (vals[:7] +       # id, contract_no, title, contract_type, stage, reference_type, reference_id
                    [vals[10], vals[11], vals[12]] +  # party_type, party_id, party_name (从位置10-12来)
                    [vals[7], vals[8]] +  # material_id, material_name (从位置7-8来)
                    [vals[9]] +  # correlation_id (从位置9来)
                    vals[13:25])  # project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at
        
        new_rows.append('(' + ', '.join(new_vals) + ')')
    
    result = f"INSERT INTO contracts ({fields_part})\nVALUES\n"
    result += ',\n'.join(new_rows) + ';'
    return result

content, count = pattern.subn(fix_contracts, content)
print(f'contracts: 修复了 {count} 个 INSERT')

# 写回文件
with open(output_file, 'w', encoding='utf-8') as f:
    f.write(content)

print('修复完成！')
