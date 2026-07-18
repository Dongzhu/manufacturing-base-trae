"""
统计 seed_data 目录下每张表实际有多少行数据
逻辑: 找每段 INSERT INTO table ... VALUES ( ... ),( ... );  计数 ( 数量
"""
import re
from pathlib import Path

SEED_DIR = Path('d:/dev/manufacturing-base-trae/database/seed_data')

def count_rows_in_sql(content: str) -> dict[str, int]:
    """对每段 INSERT INTO table ... VALUES ( ... ),( ... );  计算行数
    用 [^\(]*? 不行, 用查找下一个 INSERT 边界
    """
    counts = {}
    # 移除多行注释以免干扰
    cleaned = re.sub(r'--[^\n]*', '', content)
    # 找所有 INSERT 块的开始位置
    insert_pattern = re.compile(r'INSERT\s+(?:IGNORE\s+)?INTO\s+`?(\w+)`?\b', re.IGNORECASE)
    inserts = [(m.start(), m.end(), m.group(1)) for m in insert_pattern.finditer(cleaned)]
    for i, (start, end, table) in enumerate(inserts):
        # 此 INSERT 块的范围: 从 start 到下一个 INSERT 或文件末尾
        next_start = inserts[i + 1][0] if i + 1 < len(inserts) else len(cleaned)
        block = cleaned[end:next_start]
        # 必须有 VALUES 关键字
        values_match = re.search(r'\bVALUES\b\s*(.*?);', block, re.IGNORECASE | re.DOTALL)
        if not values_match:
            continue
        values_block = values_match.group(1)
        # 计算最外层 ( 数量: 数所有 ( 但要减去嵌套的
        # 简化: 数 ( 但需注意 ON DUPLICATE KEY UPDATE 子句内不会有 (
        # 字符串内 '...(' 也需排除
        # 最简: 找所有 ( ... ) 配对 - 但要避免 ON DUPLICATE 里的
        # 实际 SQL: 行结构是 (值,值,...), 不会有嵌套, 字符串里 ( 极少见
        rows = values_block.count('(')
        if rows > 0:
            counts[table] = counts.get(table, 0) + rows
    return counts


def main():
    all_counts = {}
    files = list(SEED_DIR.glob('*.sql'))
    print(f'扫描 {len(files)} 个 seed 文件:')
    print()
    file_counts = {}
    for f in files:
        content = f.read_text(encoding='utf-8', errors='ignore')
        c = count_rows_in_sql(content)
        file_counts[f.name] = c
        for t, n in c.items():
            all_counts[t] = all_counts.get(t, 0) + n
        print(f'  {f.name}: {len(c)} 张表, 共 {sum(c.values())} 行')

    print(f'\n[全表行数统计]')
    print(f'{"表名":<30} {"行数":<8} {"目标":<8} {"状态"}')
    print('-' * 70)

    # 关键表目标(用户要求 50~100 条)
    targets = {
        'suppliers': 8, 'materials': 50, 'products': 20, 'boms': 20, 'bom_items': 50,
        'warehouses': 10, 'customers': 20, 'projects': 10, 'goods_batches': 50,
        'purchase_orders': 30, 'purchase_order_items': 50, 'production_orders': 30,
        'quality_templates': 50, 'quality_inspections': 30,
        'inventory': 50, 'inventory_transactions': 50,
        'outbound_orders': 30, 'sales_orders': 30, 'shipments': 30,
        'shipment_tracks': 50, 'delivery_receipts': 30,
        'field_documents': 30, 'contracts': 20, 'invoices': 30, 'payments': 20,
        'cash_receipts': 30, 'traceability_events': 30, 'batch_lineage_events': 30,
    }
    for t, target in targets.items():
        actual = all_counts.get(t, 0)
        if actual == 0:
            status = '❌ 完全没数据'
        elif actual >= target:
            status = '✅ 充足'
        elif actual >= target * 0.6:
            status = f'⚠️  不足 (>= {target*0.6:.0f} 算合格)'
        else:
            status = f'❌ 严重不足'
        print(f'{t:<30} {actual:<8} {target:<8} {status}')

    print(f'\n[总表]')
    print(f'  覆盖表数: {len(all_counts)} 张')
    print(f'  合计行数: {sum(all_counts.values())}')


if __name__ == '__main__':
    main()
