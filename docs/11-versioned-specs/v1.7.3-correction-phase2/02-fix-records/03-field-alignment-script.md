# 修复块 C:全表字段对齐审计脚本

> **修复版本**: v1.7.3-correction-phase2
> **撰写日期**: 2026-06-26
> **目的**: 自动扫描 DB schema ↔ GORM struct ↔ 前端 TS interface 的字段不一致
> **关联审计**: `01-audit-reports/02-field-alignment-audit.md`

---

## 1. 审计范围

### 1.1 数据源

| 来源 | 解析方法 |
|------|----------|
| `database/migrations/000*.up.sql` | 正则提取 `CREATE TABLE (\w+) ... (...);` 的字段列表 |
| `backend-go/internal/model/*.go` | 正则提取 `type (\w+) struct { ... }` 的 GORM 字段 |
| `frontend-vue/src/domain/*.ts` + `frontend-vue/src/api/*.ts` | 正则提取 `interface (\w+) { ... }` 和 `type (\w+) = { ... }` 的 TS 字段 |

### 1.2 比对规则

对每张表,做三方比对:
- **DB 字段 ↔ GORM 字段**: snake_case ↔ PascalCase,差异点列出
- **GORM 字段 ↔ JSON tag**: GORM `CustomerName` → JSON `customer_name` 应一致
- **JSON tag ↔ TS interface**: 后端 JSON 输出字段名应与前端 interface 字段名一致

---

## 2. 审计脚本(占位)

**完整脚本规划** `c:\Users\Pheobus\.trae-cn\work\6a3db15b38cc41f082fff913\audit_field_alignment.py`(Phase 2 启动后实现):

```python
import re
import sys
from pathlib import Path
from collections import defaultdict

def parse_db_schema(migrations_dir: Path) -> dict[str, set[str]]:
    """解析所有 CREATE TABLE 语句,返回 {table_name: {field_name}}"""
    fields = defaultdict(set)
    pattern = re.compile(
        r'CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?`?(\w+)`?\s*\((.*?)\);',
        re.IGNORECASE | re.DOTALL
    )
    for f in migrations_dir.glob('*.up.sql'):
        content = f.read_text(encoding='utf-8', errors='ignore')
        for m in pattern.finditer(content):
            table = m.group(1).lower()
            body = m.group(2)
            # 提取字段名(每行第一个 token,去除反引号)
            for line in body.split('\n'):
                line = line.strip().rstrip(',')
                if not line or line.startswith('--') or line.startswith('PRIMARY KEY') \
                   or line.startswith('UNIQUE') or line.startswith('KEY') \
                   or line.startswith('INDEX') or line.startswith('CONSTRAINT') \
                   or line.startswith('FOREIGN') or line.startswith('CHARSET') \
                   or line.startswith('ENGINE'):
                    continue
                # 提取第一个 token(字段名)
                token = re.match(r'`?(\w+)`?', line)
                if token:
                    fields[table].add(token.group(1).lower())
    return fields

def parse_gorm_models(model_dir: Path) -> dict[str, set[str]]:
    """解析 GORM struct,返回 {struct_name: {json_field_name}}"""
    fields = defaultdict(set)
    for f in model_dir.glob('*.go'):
        content = f.read_text(encoding='utf-8', errors='ignore')
        # 找 type X struct { ... }
        pattern = re.compile(
            r'type\s+(\w+)\s+struct\s*\{([^}]+)\}',
            re.DOTALL
        )
        for m in pattern.finditer(content):
            struct = m.group(1)
            body = m.group(2)
            # 找 json tag
            for line in body.split('\n'):
                json_match = re.search(r'json:"([^"]+)"', line)
                if json_match:
                    tag = json_match.group(1)
                    # 去掉 ,omitempty
                    name = tag.split(',')[0]
                    if name and name != '-':
                        fields[struct].add(name)
    return fields

def parse_ts_interfaces(domain_dir: Path) -> dict[str, set[str]]:
    """解析 TS interface,返回 {interface_name: {field_name}}"""
    fields = defaultdict(set)
    for f in domain_dir.rglob('*.ts'):
        content = f.read_text(encoding='utf-8', errors='ignore')
        # 找 interface X { ... } 或 type X = { ... }
        patterns = [
            re.compile(r'interface\s+(\w+)\s*\{([^}]+)\}', re.DOTALL),
            re.compile(r'type\s+(\w+)\s*=\s*\{([^}]+)\}', re.DOTALL),
        ]
        for pattern in patterns:
            for m in pattern.finditer(content):
                name = m.group(1)
                body = m.group(2)
                for line in body.split('\n'):
                    field_match = re.match(r'\s*(\w+)\s*[?:]', line)
                    if field_match:
                        fields[name].add(field_match.group(1))
    return fields

def audit(db, gorm, ts, struct_to_table: dict[str, str]):
    print(f"{'Table':<30} {'DB':<6} {'GORM':<6} {'TS':<6} {'Issues'}")
    print('-' * 100)
    for struct, table in struct_to_table.items():
        db_fields = db.get(table, set())
        gorm_fields = gorm.get(struct, set())
        ts_fields = ts.get(struct, set())  # TS interface 通常用 struct 同名
        issues = []
        # DB → GORM
        missing_in_gorm = db_fields - gorm_fields
        if missing_in_gorm:
            issues.append(f"GORM缺:{missing_in_gorm}")
        # GORM → TS
        missing_in_ts = gorm_fields - ts_fields
        extra_in_ts = ts_fields - gorm_fields
        if missing_in_ts:
            issues.append(f"TS缺:{missing_in_ts}")
        if extra_in_ts:
            issues.append(f"TS多余:{extra_in_ts}")
        print(f"{table:<30} {len(db_fields):<6} {len(gorm_fields):<6} {len(ts_fields):<6} {'; '.join(issues) if issues else 'OK'}")

if __name__ == '__main__':
    base = Path('d:/dev/manufacturing-base-trae')
    db = parse_db_schema(base / 'database/migrations')
    gorm = parse_gorm_models(base / 'backend-go/internal/model')
    ts = parse_ts_interfaces(base / 'frontend-vue/src/domain')
    # struct → table 映射(从 GORM TableName() 解析)
    struct_to_table = {
        'Project': 'projects',
        'GoodsBatch': 'goods_batches',
        'Supplier': 'suppliers',
        'Material': 'materials',
        'PurchaseOrder': 'purchase_orders',
        'ProductionOrder': 'production_orders',
        'Shipment': 'shipments',
        'SalesOrder': 'sales_orders',
        'DeliveryReceipt': 'delivery_receipts',
        'OutboundOrder': 'outbound_orders',
        'Warehouse': 'warehouses',
        'Inventory': 'inventory',
        'InventoryTransaction': 'inventory_transactions',
        'Customer': 'customers',
        'Contract': 'contracts',
        'Invoice': 'invoices',
        'Payment': 'payments',
        'CashReceipt': 'cash_receipts',
        'QualityTemplate': 'quality_templates',
        'QualityInspection': 'quality_inspections',
        'FieldDocument': 'field_documents',
        'Bom': 'boms',
        'BomItem': 'bom_items',
    }
    audit(db, gorm, ts, struct_to_table)
```

---

## 3. 执行方式

```powershell
cd d:\dev\manufacturing-base-trae
python c:\Users\Pheobus\.trae-cn\work\6a3db15b38cc41f082fff913\audit_field_alignment.py
```

输出会显示 25 张表 × 3 方字段对比,每张表标注 "OK" 或具体缺失/多余字段。

---

## 4. 工作量

- 脚本实现: **2h**
- 执行 + 解读报告: **2h**
- 全表修复: **20-30h**(取决于差异数)

---

## 5. 与 F-01/F-02/F-03 的关系

- F-01/F-02/F-03 是**手动抽样发现**的 3 个致命问题,**已在修复记录 01 中完成**
- 本脚本是**全表自动审计**,会发现剩余的 ~20-30 个不一致点
- 全部修复后,DB ↔ GORM ↔ TS **100% 对齐**

---

## 6. 验收标准

- [ ] 脚本能解析所有 25 张核心业务表
- [ ] 脚本输出表格,清晰显示每张表的三方对比
- [ ] 修复后,所有表 "Issues" 列 = "OK"
- [ ] 修复后,API 返回字段名 == 前端 interface 字段名

---

**报告结束**。
