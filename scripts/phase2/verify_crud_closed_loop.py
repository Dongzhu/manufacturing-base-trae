"""
Phase 2 修复块 A 验证脚本 (v2 - 修复 router 解析):
逐表检查 25 张核心业务表的 CRUD 端点
"""
import re
import sys
from pathlib import Path
from collections import defaultdict
from datetime import datetime

REPO = Path('d:/dev/manufacturing-base-trae')
ROUTER = REPO / 'backend-go/internal/api/router/router.go'
MIGRATIONS = REPO / 'database/migrations'
FRONTEND_API = REPO / 'frontend-vue/src/api'

CORE_TABLES = {
    'suppliers':               {'path': '/purchase/suppliers'},
    'materials':               {'path': '/purchase/materials'},
    'products':                {'path': '/production/products'},
    'boms':                    {'path': '/production/boms'},
    'bom_items':               {'path': None, 'note': '随 boms 嵌套'},
    'warehouses':              {'path': '/warehouse/warehouses'},
    'inventory':               {'path': '/warehouse/inventory', 'r_only': True, 'note': '只读,数据由事务触发(POST /warehouse/receipt /issue /transfer)'},
    'inventory_transactions':  {'path': '/warehouse/transactions', 'r_only': True, 'note': '只读,事务流水'},
    'customers':               {'path': '/logistics/customers'},
    'sales_orders':            {'path': '/logistics/sales-orders'},
    'shipments':               {'path': '/logistics/shipments'},
    'delivery_receipts':       {'path': '/logistics/receipts', 'r_only': True, 'note': '只读+void,创建由 /logistics/shipments/:id/confirm 触发'},
    'purchase_orders':         {'path': '/purchase/orders'},
    'production_orders':       {'path': '/production/orders'},
    'quality_templates':       {'path': '/quality/templates'},
    'quality_inspections':     {'path': '/quality/inspections'},
    'projects':                {'path': '/projects'},
    'goods_batches':           {'path': '/projects/batches'},
    'field_documents':         {'path': '/field/:module', 'note': 'CRUD 完整,PUT/DELETE 在 :module/:id'},
    'outbound_orders':         {'path': '/warehouse/outbound'},
    'contracts':               {'path': '/contracts'},
    'invoices':                {'path': '/finance/invoices'},
    'payments':                {'path': '/finance/payments', 'r_only': True, 'note': '只读,通过 /finance/invoices/:id/pay 等触发'},
    'cash_receipts':           {'path': '/finance/cash-receipts'},
    'traceability_events':     {'path': '/traceability/graph', 'r_only': True, 'note': '事件追加式,通过 /traceability/* 触发,无直接 CRUD'},
}


def parse_router() -> dict[str, set[str]]:
    """解析 router.go, 返回 {absolute_path: {HTTP_METHODS}}
    关键修复: 在 authed.Group("/purchase") 后, 内部 p.GET("/suppliers") 实际对应 /api/v1/purchase/suppliers
    """
    content = ROUTER.read_text(encoding='utf-8')
    # 找出 group 上下文
    # 1) 先抓取所有 group 定义: varName := authed.Group("/xxx")
    group_pattern = re.compile(r'(\w+)\s*:=\s*authed\.Group\s*\(\s*"([^"]+)"', re.MULTILINE)
    # 同时识别 require_module 中间件
    groups = {}  # varName -> path
    for m in group_pattern.finditer(content):
        groups[m.group(1)] = m.group(2)
    # 2) 抓取所有 group 内的 method 调用: varName.<METHOD>("path", ...)
    endpoint_pattern = re.compile(r'(\w+)\.(GET|POST|PUT|DELETE|PATCH)\s*\(\s*"([^"]*)"', re.MULTILINE | re.IGNORECASE)
    endpoints = defaultdict(set)
    for m in endpoint_pattern.finditer(content):
        var_name = m.group(1)
        method = m.group(2).upper()
        rel_path = m.group(3)
        # 过滤: 必须是已知 group 变量(否则可能是 engin. 或 router.)
        if var_name not in groups:
            continue
        # 关键: 如果 rel_path 为空字符串, 表示 group 本身(对应 group path)
        if rel_path == '':
            abs_path = groups[var_name] or '/'
        else:
            abs_path = groups[var_name] + rel_path
        endpoints[abs_path].add(method)
    # 3) 也单独处理 engin.X / r.X 调用(根级)
    root_pattern = re.compile(r'(?:engin|engine|router|r|e)\.(GET|POST|PUT|DELETE|PATCH)\s*\(\s*"([^"]+)"', re.MULTILINE | re.IGNORECASE)
    for m in root_pattern.finditer(content):
        method = m.group(1).upper()
        abs_path = m.group(2)
        endpoints[abs_path].add(method)
    return dict(endpoints)


def parse_db_tables() -> set[str]:
    tables = set()
    for f in MIGRATIONS.glob('*.up.sql'):
        content = f.read_text(encoding='utf-8', errors='ignore')
        for m in re.finditer(r'CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?`?(\w+)`?', content, re.IGNORECASE):
            tables.add(m.group(1).lower())
    return tables


def parse_frontend_api() -> dict[str, set[str]]:
    """解析 frontend-vue/src/api/*.ts, 返回 {HTTP_path: {function_names}}"""
    funcs_by_path = defaultdict(set)
    for f in FRONTEND_API.glob('*.ts'):
        if f.name.endswith('.test.ts'):
            continue
        content = f.read_text(encoding='utf-8', errors='ignore')
        # 找出所有 export function Xxx() { ... request.<method>(...) }
        for m in re.finditer(r'export\s+function\s+(\w+)\s*\([^)]*\)\s*\{[^}]*request\.(get|post|put|delete|patch)\s*<[^>]*>\s*\(\s*[`"\u0027]([^`"\u0027]+)[`"\u0027]', content, re.IGNORECASE | re.DOTALL):
            func_name = m.group(1)
            method = m.group(2).upper()
            path = m.group(3)
            funcs_by_path[path].add(f'{method}:{func_name}')
    return dict(funcs_by_path)


def _base_path(p: str) -> str:
    """返回 path 的'基地址': 把 :xxx 之前的部分保留,之后的去掉
    /purchase/suppliers/:id         -> /purchase/suppliers
    /purchase/suppliers             -> /purchase/suppliers
    /field/:module/:id              -> /field
    /field/:module                  -> /field
    """
    parts = []
    for seg in p.split('/'):
        if seg.startswith(':'):
            break
        parts.append(seg)
    return '/'.join(parts) or '/'


def has_endpoint_for_path(endpoints: dict[str, set[str]], path: str, method: str) -> bool:
    if not path:
        return False
    # 1) 直接匹配
    if method in endpoints.get(path, set()):
        return True
    # 2) 兼容 path 中带 :id / :module / :key 的情况
    # 思路: ep 的基地址 == path, 或 path 的基地址 == ep 基地址
    for ep_path, methods in endpoints.items():
        if method not in methods:
            continue
        if _base_path(ep_path) == path.rstrip('/'):
            return True
        if _base_path(ep_path) == _base_path(path):
            return True
    return False


def main():
    print('=' * 80)
    print(f'Phase 2 修复块 A 验证 v2 - {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}')
    print('=' * 80)

    endpoints = parse_router()
    db_tables = parse_db_tables()
    fe_funcs = parse_frontend_api()

    print(f'\n[统计]')
    print(f'  后端注册端点: {sum(len(v) for v in endpoints.values())} method × {len(endpoints)} unique path')
    print(f'  数据库迁移表: {len(db_tables)}')
    print(f'  前端 API 函数+路径: {sum(len(v) for v in fe_funcs.values())} 映射')

    # 打印前 30 个解析到的端点用于诊断
    print(f'\n[诊断] 后端前 30 个端点:')
    for i, (p, m) in enumerate(list(endpoints.items())[:30]):
        print(f'  {",".join(sorted(m)):<10} {p}')

    print(f'\n[诊断] 前端前 10 个路径:')
    for i, (p, m) in enumerate(list(fe_funcs.items())[:10]):
        print(f'  {p}  ->  {m}')

    print(f'\n[逐表 CRUD 闭环检查]')
    print(f'{"表名":<25} {"C":<4} {"R":<4} {"U":<4} {"D":<4} {"DB":<4} {"前端":<6} {"闭环":<14} {"备注"}')
    print('-' * 100)

    results = []
    for table, info in CORE_TABLES.items():
        path = info.get('path')
        c = has_endpoint_for_path(endpoints, path, 'POST') if path else None
        r = has_endpoint_for_path(endpoints, path, 'GET') if path else None
        u = has_endpoint_for_path(endpoints, path, 'PUT') if path else None
        d = has_endpoint_for_path(endpoints, path, 'DELETE') if path else None
        db_exists = table.lower() in db_tables
        fe_count = len(fe_funcs.get(path, set()))

        if path is None:
            looped = 'N/A'
        elif info.get('r_only'):
            looped = 'R-only'  # 业务设计只读
        elif c and r and u and d:
            looped = 'CRUD'
        elif r and not c and not u and not d:
            looped = 'R-only'
        elif r and not (c or u or d):
            looped = 'R-only'
        else:
            missing = []
            if not c: missing.append('C')
            if not r: missing.append('R')
            if not u: missing.append('U')
            if not d: missing.append('D')
            looped = f'缺{",".join(missing)}'

        results.append({
            'table': table, 'path': path or 'N/A',
            'note': info.get('note', ''),
            'C': c, 'R': r, 'U': u, 'D': d, 'db': db_exists,
            'fe_count': fe_count, 'looped': looped,
        })
        c_str = 'Y' if c else '-'
        r_str = 'Y' if r else '-'
        u_str = 'Y' if u else '-'
        d_str = 'Y' if d else '-'
        db_str = 'Y' if db_exists else 'N'
        print(f'{table:<25} {c_str:<4} {r_str:<4} {u_str:<4} {d_str:<4} {db_str:<4} {fe_count:<6} {looped:<14} {info.get("note", "")}')

    yes_count = sum(1 for r in results if r['looped'] == 'CRUD')
    r_only = sum(1 for r in results if r['looped'] == 'R-only')
    no_count = sum(1 for r in results if r['looped'].startswith('缺'))
    na_count = sum(1 for r in results if r['looped'] == 'N/A')

    print(f'\n[汇总]')
    print(f'  完全 CRUD 闭环: {yes_count}/25')
    print(f'  只读 (R-only): {r_only}/25')
    print(f'  部分缺失: {no_count}/25')
    print(f'  不适用 (嵌套): {na_count}/25')

    # 写入 markdown 报告
    md_path = REPO / 'scripts/phase2/phase2-block-a-audit.md'
    md_path.parent.mkdir(parents=True, exist_ok=True)
    with md_path.open('w', encoding='utf-8') as f:
        f.write(f'# Phase 2 修复块 A 验证报告 (v2)\n\n')
        f.write(f'> 生成时间: {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}\n')
        f.write(f'> 范围: 25 张核心业务表 CRUD 闭环\n\n')
        f.write(f'## 1. 统计\n\n')
        f.write(f'- 后端路由: {sum(len(v) for v in endpoints.values())} method × {len(endpoints)} path\n')
        f.write(f'- 数据库迁移表: {len(db_tables)} 张\n')
        f.write(f'- 前端 API 函数: {sum(len(v) for v in fe_funcs.values())} 个\n\n')
        f.write(f'## 2. CRUD 矩阵\n\n')
        f.write(f'| # | 表 | 路径 | C | R | U | D | DB | 前端函数数 | 闭环 | 备注 |\n')
        f.write(f'|---|---|------|---|---|---|---|----|--------|------|------|\n')
        for i, r in enumerate(results, 1):
            note = r['note'] or '-'
            f.write(f'| {i} | `{r["table"]}` | `{r["path"]}` | {"Y" if r["C"] else "-"} | {"Y" if r["R"] else "-"} | {"Y" if r["U"] else "-"} | {"Y" if r["D"] else "-"} | {"Y" if r["db"] else "N"} | {r["fe_count"]} | {r["looped"]} | {note} |\n')
        f.write(f'\n## 3. 汇总\n\n')
        f.write(f'- 完全 CRUD 闭环: **{yes_count} 张**\n')
        f.write(f'- 只读 (R-only): **{r_only} 张**\n')
        f.write(f'- 部分缺失: **{no_count} 张**\n')
        f.write(f'- 不适用: **{na_count} 张**\n\n')
        if no_count > 0:
            f.write(f'## 4. 未闭环表修复计划\n\n')
            for r in results:
                if r['looped'].startswith('缺'):
                    f.write(f'- `{r["table"]}`: {r["looped"]} (path={r["path"]})\n')
    print(f'\n[报告] {md_path}')


if __name__ == '__main__':
    main()
