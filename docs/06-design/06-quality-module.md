# 06 质量模块设计

## 1. 业务分类

| 名称 | 时机 | 范围 |
|------|------|------|
| IQC (来料) | 物料入库前 | 单批物料 |
| IPQC (过程) | 工序中 | 半成品 |
| FQC (成品) | 入库前 | 成品 |
| OQC (出货) | 发货前 | 整批 |

## 2. 单表多类型

```sql
quality_inspections (
  id,
  inspection_type VARCHAR(16),   -- iqc / ipqc / fqc / oqc
  entity_type   VARCHAR(64),     -- material / production_order / ...
  entity_id     VARCHAR(64),
  ...
)
```

`entity_type` + `inspection_type` 决定业务场景,无需 4 张表。

## 3. 模板与绑定

- `quality.iqc` / `quality.ipqc` / `quality.fqc` / `quality.oqc` 各有自己的 type_key
- 模板可针对某 entity_type + category (物料分类) 做 binding
- 例如: 高压物料的 IQC 用专门的检验报告

## 4. 检验流程

```
[IQC] 物料到货 → 触发 IQC → 检验员抽样 → 录入结果 → 审核 → PASS/FAIL
  ↓
  PASS → 入库
  FAIL → 退货/让步 (审批)
```

## 5. 检验模板 (quality_templates)

```yaml
QualityTemplate:
  name: 高压电缆 IQC
  type: iqc
  entity_type: material
  items:
    - name: 外观
      method: 目检
      standard: 无破损
    - name: 电压等级
      method: 万用表
      standard: 10kV±5%
      data_type: number
```

## 6. 报告

通过 binding 模式自动生成:

```
material + category=高压 + arrival →
  resolve binding →
  load material + supplier + inspection history →
  render template
```

## 7. 批量启停

`POST /quality/templates/batch-active` 一次启停多个模板,提高运维效率 (v1.5 深化)。
