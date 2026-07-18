#!/usr/bin/env python3
"""
将测试数据SQL文件中的字符串ID替换为UUID
简单版本：所有字符串ID都替换为UUID
"""
import re
import hashlib

uuid_map = {}

def make_uuid(seed):
    if seed in uuid_map:
        return uuid_map[seed]
    h = hashlib.sha256(seed.encode('utf-8')).hexdigest()
    uuid = f"{h[0:8]}-{h[8:12]}-4{h[13:16]}-8{h[17:20]}-{h[20:32]}"
    uuid_map[seed] = uuid
    return uuid

# 这些表的id列是@变量(如 @PROJ1_ID, @PROJ1_BATCH, @PROJ1_CORR)
# 它们是合法的SQL，不需要处理
SQL_VAR_TABLES = {'projects', 'goods_batches'}

def process_sql(content):
    # 1. 收集所有字符串ID
    pattern = re.compile(r"'([A-Z]{2,5}-2024-\d{3}(?:-\d+)?)'")
    matches = pattern.findall(content)
    unique_ids = sorted(set(matches))
    print(f"找到 {len(unique_ids)} 个唯一ID")

    # 2. 为每个ID生成UUID
    for id_str in unique_ids:
        make_uuid(id_str)

    # 3. 简单替换：所有字符串ID替换为UUID
    new_content = content
    for old_id, new_id in uuid_map.items():
        new_content = new_content.replace(f"'{old_id}'", f"'{new_id}'")

    return new_content

if __name__ == '__main__':
    input_file = 'database/test_data_10_projects_complete_cn.sql'
    output_file = 'database/test_data_10_projects_uuid.sql'

    with open(input_file, 'r', encoding='utf-8') as f:
        content = f.read()

    new_content = process_sql(content)

    with open(output_file, 'w', encoding='utf-8') as f:
        f.write(new_content)

    print(f"已生成 {output_file}")
    print(f"UUID映射总数: {len(uuid_map)}")
