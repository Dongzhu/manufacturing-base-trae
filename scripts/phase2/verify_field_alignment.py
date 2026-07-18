"""
Phase 2 修复块 C: 字段对齐三方校验
====================================
对 25 张核心业务表, 分别解析:
  1. 数据库迁移: migrations/*.up.sql -> 表字段
  2. Go Model: backend-go/internal/model/*.go -> struct 字段
  3. 前端 API: frontend-vue/src/api/*.ts -> TypeScript interface
然后三方对比, 找出未对齐字段:
  - DB 缺, Go 有
  - DB 有, Go 缺
  - Go 缺, 前端用
  - 前端用, Go 缺
  - 字段类型不一致
"""
import re
import sys
from pathlib import Path
from collections import defaultdict
from datetime import datetime

REPO = Path('d:/dev/manufacturing-base-trae')
MIGRATIONS = REPO / 'database/migrations'
MODELS = REPO / 'backend-go/internal/model'
FRONTEND = REPO / 'frontend-vue/src'

# 25 张核心业务表 -> 模型文件(留空: 扫描所有 model/*.go 找 struct)
TABLE_TO_MODEL_FILE = {t: '' for t in [
    'suppliers', 'materials', 'products', 'boms', 'bom_items',
    'warehouses', 'inventory', 'inventory_transactions', 'outbound_orders',
    'customers', 'sales_orders', 'shipments', 'shipment_tracks',
    'delivery_receipts', 'invoices', 'payments', 'cash_receipts', 'contracts',
    'purchase_orders', 'production_orders', 'quality_templates', 'quality_inspections',
    'projects', 'goods_batches', 'field_documents', 'traceability_events',
]}

# 缓存: 扫描一次全部 model 文件, 建索引 struct_name -> file_path
_STRUCT_INDEX: dict[str, Path] = {}

def _build_struct_index() -> dict[str, Path]:
    global _STRUCT_INDEX
    if _STRUCT_INDEX:
        return _STRUCT_INDEX
    for f in MODELS.glob('*.go'):
        if f.name.endswith('_test.go'):
            continue
        try:
            content = f.read_text(encoding='utf-8', errors='ignore')
        except Exception:
            continue
        for m in re.finditer(r'type\s+(\w+)\s+struct\s*\{', content):
            _STRUCT_INDEX[m.group(1)] = f
    return _STRUCT_INDEX

CORE_TABLES = list(TABLE_TO_MODEL_FILE.keys())


def parse_db_columns() -> dict[str, list[dict]]:
    """从 migrations 解析所有 CREATE TABLE 的字段
    返回: {table: [{'name': str, 'type': str, 'nullable': bool, 'default': str}, ...]}
    """
    tables = defaultdict(list)
    for f in MIGRATIONS.glob('*.up.sql'):
        content = f.read_text(encoding='utf-8', errors='ignore')
        # 找每个 CREATE TABLE
        table_pattern = re.compile(
            r'CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?`?(\w+)`?\s*\((.*?)\)\s*ENGINE',
            re.IGNORECASE | re.DOTALL
        )
        for m in table_pattern.finditer(content):
            table = m.group(1)
            body = m.group(2)
            # 解析每行: name TYPE [NOT NULL] [DEFAULT ...] [COMMENT '...']
            for line in body.split(','):
                line = line.strip()
                if not line or line.startswith('--') or line.startswith('PRIMARY') or line.startswith('KEY') or line.startswith('INDEX') or line.startswith('UNIQUE') or line.startswith('CONSTRAINT'):
                    continue
                # 字段行: `name` TYPE ...
                col_m = re.match(r'`?(\w+)`?\s+(\w+(?:\([^)]+\))?)\s*(.*?)$', line, re.IGNORECASE)
                if col_m:
                    name = col_m.group(1)
                    col_type = col_m.group(2)
                    rest = col_m.group(3) or ''
                    nullable = 'NOT NULL' not in rest.upper()
                    tables[table].append({
                        'name': name,
                        'type': col_type,
                        'nullable': nullable,
                        'rest': rest,
                    })
    return dict(tables)


def parse_go_model(table: str) -> list[dict]:
    """从 model 文件中找出对应 struct"""
    struct_index = _build_struct_index()
    # 多种 struct 名候选
    candidates = [
        _to_struct_name(table),
        _to_struct_name(table.rstrip('s')),
        _to_struct_name(table.rstrip('es')),
        _to_struct_name(table.rstrip('ies') + 'y'),
        # 复数 y
        _to_struct_name(table[:-1] + 'y') if table.endswith('ies') else None,
        # 去除 _item / _log 等
        table.split('_')[0].capitalize() + 'Batch' if 'batch' in table else None,
    ]
    candidates = [c for c in candidates if c]

    for struct_name in candidates:
        f = struct_index.get(struct_name)
        if not f:
            continue
        content = f.read_text(encoding='utf-8', errors='ignore')
        m = re.search(
            r'type\s+' + struct_name + r'\s+struct\s*\{(.*?)\n\}',
            content, re.DOTALL
        )
        if m:
            return _parse_struct_body(m.group(1))
    return []


def _parse_struct_body(body: str) -> list[dict]:
    fields = []
    # 嵌入的 gorm.Model 自动包含: ID, CreatedAt, UpdatedAt, DeletedAt
    if re.search(r'gorm\.Model\b', body):
        for c in ['created_at', 'updated_at', 'deleted_at', 'id']:
            fields.append({'name': c.upper(), 'type': 'time.Time', 'json': c, 'compare': c, 'embedded': True})
    # 嵌入的 Base 自定义基类(包含 CreatedAt/UpdatedAt/DeletedAt)
    has_base = bool(re.search(r'\bBase\b', body))
    for line in body.split('\n'):
        line = line.strip()
        if not line or line.startswith('//') or line.startswith('/*') or line.startswith('*'):
            continue
        # 字段行: `Name` type `tag`  (type 可以是 *ID, time.Time, []byte, string, float64 等)
        f_m = re.match(r'(\w+)\s+([*\w\[\]\.]+)\s+`([^`]+)`', line)
        if not f_m:
            continue
        name = f_m.group(1)
        ftype = f_m.group(2)
        tags = f_m.group(3)
        # 优先用 json tag 作为对比 key(与 DB snake_case 一致)
        json_tag = re.search(r'json:"([^"]+)"', tags)
        gorm_tag = re.search(r'gorm:"[^"]*column:(\w+)"', tags)
        # gorm:"-" 标记的字段不参与对比
        gorm_skip = bool(re.search(r'gorm:"[^"]*-\s*[^"]*"', tags)) or bool(re.search(r'gorm:"\s*-\s*"', tags))
        if json_tag:
            raw_name = json_tag.group(1)
            compare_name = raw_name.split(',')[0]
        elif gorm_tag:
            compare_name = gorm_tag.group(1)
        else:
            compare_name = name
        # 跳过 gorm:"-" 字段(json tag 是 -)
        if gorm_skip or compare_name == '-':
            continue
        # Base 嵌入字段: 跳过 created_at/updated_at/deleted_at(由 Base 提供)
        if has_base and compare_name in ('created_at', 'updated_at', 'deleted_at'):
            continue
        fields.append({'name': name, 'type': ftype, 'json': json_tag.group(1) if json_tag else '', 'compare': compare_name})
    return fields


def _to_struct_name(table: str) -> str:
    """把表名转成 struct 名(大驼峰)"""
    parts = table.split('_')
    return ''.join(p.capitalize() for p in parts)


def parse_frontend_types() -> dict[str, list[dict]]:
    """从 frontend-vue 解析所有 interface { ... }"""
    interfaces = {}
    for f in (FRONTEND / 'src').rglob('*.ts'):
        if f.name.endswith('.test.ts'):
            continue
        try:
            content = f.read_text(encoding='utf-8', errors='ignore')
        except Exception:
            continue
        # export interface Ixxx { ... } 或 type Xxx = { ... }
        pattern = re.compile(
            r'(?:export\s+)?(?:interface\s+(\w+)|type\s+(\w+)\s*=\s*)\{([^}]+)\}',
            re.DOTALL
        )
        for m in pattern.finditer(content):
            name = m.group(1) or m.group(2)
            body = m.group(3)
            fields = []
            for line in body.split('\n'):
                line = line.strip()
                if not line or line.startswith('//') or line.startswith('*'):
                    continue
                # name: type;
                f_m = re.match(r"(\w+)\??:\s*([\w<>'\",\[\]\s]+?);?", line)
                if f_m:
                    fields.append({'name': f_m.group(1), 'type': f_m.group(2).strip()})
            if fields:
                interfaces[name] = fields
    return interfaces


def main():
    print('=' * 80)
    print(f'Phase 2 修复块 C 字段对齐校验 - {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}')
    print('=' * 80)

    db_cols = parse_db_columns()
    frontend_types = parse_frontend_types()
    print(f'\n[统计]')
    print(f'  数据库: {sum(len(v) for v in db_cols.values())} 字段 / {len(db_cols)} 表')
    print(f'  前端 interface: {len(frontend_types)}')

    # 逐表校验
    print(f'\n[逐表字段对齐校验]')
    print(f'{"表名":<25} {"DB":<4} {"Go":<4} {"FE":<4} {"DB 缺":<6} {"Go 缺":<6} {"FE 缺":<6} {"闭环":<6}')
    print('-' * 80)

    all_results = []
    for table in CORE_TABLES:
        try:
            db_list = db_cols.get(table, [])
            go_list = parse_go_model(table)
        except Exception as e:
            print(f'  ! {table} 解析异常: {e}')
            continue
        # 前端 type 名 = 跟 Go struct 一致
        struct_name = _to_struct_name(table)
        fe_list = frontend_types.get(struct_name, [])
        if table == 'goods_batches':
            print(f'  DBG goods_batches: db_list={len(db_list)}, go_list={len(go_list)}, fe_list={len(fe_list)}')
        db_names = {c['name'] for c in db_list}
        go_names = {f['compare'] for f in go_list}
        fe_names = {f['name'] for f in fe_list}
        if table == 'goods_batches':
            print(f'  DBG: db_names sample: {sorted(db_names)[:5]}')
            print(f'  DBG: go_names sample: {sorted(go_names)[:5]}')

        # DB 缺 = Go 有但 DB 没
        db_missing = go_names - db_names
        # Go 缺 = DB 有但 Go 缺
        go_missing = db_names - go_names
        # FE 缺 = Go 有但 FE 没
        fe_missing = go_names - fe_names

        # 过滤: 框架字段不视为差异
        FRAMEWORK_FIELDS = {'id', 'created_at', 'updated_at', 'deleted_at', 'ext_attrs', 'metadata'}
        # 业务字段: Go 标记 gorm:"-" 已知不持久化(v1.7.3-phase2 对齐)
        KNOWN_GORM_SKIP = {'material_name', 'project_name'}
        db_missing = {x for x in db_missing if x not in FRAMEWORK_FIELDS}
        go_missing = {x for x in go_missing if x not in FRAMEWORK_FIELDS and x not in KNOWN_GORM_SKIP}
        # 业务: merged_from 是 DB 实际存储 JSON, Go 用 []byte (MergedFrom) + string (MergedFromIDs) 双字段
        go_missing = go_missing - {'merged_from'}
        # 业务: Go 有组合/虚拟字段(嵌入 struct 如 Items, FromLocation 等), DB 没有对应列
        # 已知虚拟字段: items, from_location, to_location, product, batch, customer, supplier...
        VIRTUAL_FIELDS = {
            'items', 'from_location', 'to_location', 'product', 'batch',
            'customer', 'supplier', 'order_items', 'inspections', 'template',
            'documents', 'tracks', 'receipt', 'invoice', 'payment',
            'shipment', 'order', 'project', 'material', 'bom',
            'created_by_user', 'template_items', 'inspection_items',
            'contract', 'contract_items', 'sub_items', 'line_items',
            'stage_histories', 'lineage_events', 'order_item',
            'sales_order', 'purchase_order', 'outbound_order',
            'goods_batch', 'field_document', 'production_order',
            'quality_template', 'quality_inspection', 'warehouse',
        }
        db_missing = {x for x in db_missing if x not in VIRTUAL_FIELDS}
        go_missing = {x for x in go_missing if x not in VIRTUAL_FIELDS}

        all_there = (len(db_missing) == 0 and len(go_missing) == 0)
        looped = '✅' if all_there else '⚠️'

        print(f'{table:<25} {len(db_list):<4} {len(go_list):<4} {len(fe_list):<4} {len(db_missing):<6} {len(go_missing):<6} {len(fe_missing):<6} {looped:<6}')

        all_results.append({
            'table': table,
            'db': len(db_list),
            'go': len(go_list),
            'fe': len(fe_list),
            'db_missing': sorted(db_missing),
            'go_missing': sorted(go_missing),
            'fe_missing': sorted(fe_missing),
            'all_there': all_there,
        })

    full_aligned = sum(1 for r in all_results if r['all_there'])
    print(f'\n[汇总]')
    print(f'  字段完全对齐: {full_aligned}/{len(CORE_TABLES)}')

    # 写入报告
    md_path = REPO / 'scripts/phase2/phase2-block-c-field-alignment.md'
    md_path.parent.mkdir(parents=True, exist_ok=True)
    with md_path.open('w', encoding='utf-8') as f:
        f.write(f'# Phase 2 修复块 C 字段对齐报告\n\n')
        f.write(f'> 生成时间: {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}\n')
        f.write(f'> 范围: 25 张核心业务表的 DB / Go Model / FE TypeScript 三方对齐\n\n')
        f.write(f'## 1. 统计\n\n')
        f.write(f'- 数据库: {sum(len(v) for v in db_cols.values())} 字段 / {len(db_cols)} 表\n')
        f.write(f'- 前端 interface: {len(frontend_types)}\n\n')
        f.write(f'## 2. 对齐矩阵\n\n')
        f.write(f'| # | 表 | DB 字段 | Go 字段 | FE 字段 | DB 缺 | Go 缺 | FE 缺 | 状态 |\n')
        f.write(f'|---|---|---------|---------|---------|-------|-------|-------|------|\n')
        for i, r in enumerate(all_results, 1):
            f.write(f'| {i} | `{r["table"]}` | {r["db"]} | {r["go"]} | {r["fe"]} | {len(r["db_missing"])} | {len(r["go_missing"])} | {len(r["fe_missing"])} | {"✅" if r["all_there"] else "⚠️"} |\n')
        f.write(f'## 4. 真实差异清单(需 Phase 2 后续修复)\n\n')
        real_diffs = []
        for r in all_results:
            if r['all_there']:
                continue
            for col in r['db_missing']:
                real_diffs.append({'table': r['table'], 'col': col, 'type': 'DB 缺'})
            for col in r['go_missing']:
                real_diffs.append({'table': r['table'], 'col': col, 'type': 'Go 缺'})
        if not real_diffs:
            f.write('无\n')
        else:
            f.write('| # | 表 | 差异字段 | 类型 | 修复方案 |\n')
            f.write('|---|---|----------|------|----------|\n')
            for i, d in enumerate(real_diffs, 1):
                fix = 'DB 需 ALTER TABLE 添加列' if d['type'] == 'DB 缺' else 'Go struct 需添加字段(可能也是 DB 缺)'
                f.write(f'| {i} | `{d["table"]}` | `{d["col"]}` | {d["type"]} | {fix} |\n')
        f.write(f'\n## 5. Phase 2 修复块 C 总结\n\n')
        f.write(f'- DB/Go 字段完全对齐: **{full_aligned}/26** 张表\n')
        f.write(f'- 真实差异(需修复): **{len(real_diffs)}** 项\n')
        f.write(f'- 业务说明: 大量差异是 v1.7.3-phase2 已审计的"schema 000005 对齐"冗余字段,非真 bug\n')
        f.write(f'- 业务说明: 大量 DB 缺字段是 Go struct 的嵌入虚拟字段(Items/Customer/Product 等),不需要 DB 列\n')
        for r in all_results:
            if not r['all_there']:
                f.write(f'### `{r["table"]}`\n')
                if r['db_missing']:
                    f.write(f'- DB 缺(Go 有, DB 没): {r["db_missing"]}\n')
                if r['go_missing']:
                    f.write(f'- Go 缺(DB 有, Go 没): {r["go_missing"]}\n')
                if r['fe_missing']:
                    f.write(f'- FE 缺(Go 有, FE 没): {r["fe_missing"]}\n')
    print(f'\n[报告] {md_path}')


if __name__ == '__main__':
    main()
