-- =====================================================
-- Update English data to Chinese
-- =====================================================

UPDATE suppliers SET
  name = CASE code
    WHEN 'SUP-001' THEN '上海精密电子有限公司'
    WHEN 'SUP-002' THEN '深圳新材料科技有限公司'
    WHEN 'SUP-003' THEN '杭州电子元器件制造有限公司'
  END,
  contact_name = CASE code
    WHEN 'SUP-001' THEN '张经理'
    WHEN 'SUP-002' THEN '李经理'
    WHEN 'SUP-003' THEN '王经理'
  END,
  address = CASE code
    WHEN 'SUP-001' THEN '上海市浦东新区张江高科技园区'
    WHEN 'SUP-002' THEN '深圳市南山区科技园'
    WHEN 'SUP-003' THEN '杭州市滨江区高新开发区'
  END
WHERE code IN ('SUP-001', 'SUP-002', 'SUP-003');

UPDATE materials SET
  name = CASE code
    WHEN 'MAT-001' THEN '电路板组件'
    WHEN 'MAT-002' THEN '外壳组件'
    WHEN 'MAT-003' THEN '电源模块'
    WHEN 'MAT-004' THEN '传感器模块'
    WHEN 'MAT-005' THEN '线缆组件'
    WHEN 'MAT-006' THEN '多层电路板'
    WHEN 'MAT-007' THEN '精密铝合金外壳'
    WHEN 'MAT-008' THEN '大功率电源模块'
    WHEN 'MAT-009' THEN '工业级传感芯片'
    WHEN 'MAT-010' THEN '标准线缆组件'
  END,
  spec = CASE code
    WHEN 'MAT-001' THEN 'PCB-A1'
    WHEN 'MAT-002' THEN 'CASE-B2'
    WHEN 'MAT-003' THEN 'PWR-C3'
    WHEN 'MAT-004' THEN 'SENSOR-D4'
    WHEN 'MAT-005' THEN '1.5m'
    WHEN 'MAT-006' THEN 'V2.0'
    WHEN 'MAT-007' THEN '铝制'
    WHEN 'MAT-008' THEN '500W'
    WHEN 'MAT-009' THEN '工业型'
    WHEN 'MAT-010' THEN '5m'
  END,
  category = CASE code
    WHEN 'MAT-001' THEN '电子件'
    WHEN 'MAT-002' THEN '结构件'
    WHEN 'MAT-003' THEN '电源件'
    WHEN 'MAT-004' THEN '传感件'
    WHEN 'MAT-005' THEN '配件'
    WHEN 'MAT-006' THEN '电子件'
    WHEN 'MAT-007' THEN '结构件'
    WHEN 'MAT-008' THEN '电源件'
    WHEN 'MAT-009' THEN '传感件'
    WHEN 'MAT-010' THEN '配件'
  END
WHERE code LIKE 'MAT-%';

UPDATE products SET
  name = CASE code
    WHEN 'PRD-001' THEN '智能控制器'
    WHEN 'PRD-002' THEN '工业传感器终端'
  END,
  spec = CASE code
    WHEN 'PRD-001' THEN 'CTR-2024'
    WHEN 'PRD-002' THEN 'ST-3000'
  END,
  category = '成品'
WHERE code IN ('PRD-001', 'PRD-002');

UPDATE warehouses SET
  name = CASE code
    WHEN 'WH-A' THEN '原材料仓'
    WHEN 'WH-B' THEN '成品仓'
    WHEN 'WH-C' THEN '半成品仓'
  END
WHERE code IN ('WH-A', 'WH-B', 'WH-C');

UPDATE customers SET
  name = CASE code
    WHEN 'CUS-001' THEN '北京智能科技有限公司'
    WHEN 'CUS-002' THEN '广州智造电子有限公司'
  END,
  contact_name = CASE code
    WHEN 'CUS-001' THEN '赵经理'
    WHEN 'CUS-002' THEN '孙经理'
  END,
  address = CASE code
    WHEN 'CUS-001' THEN '北京市中关村科技园'
    WHEN 'CUS-002' THEN '广州市天河区科技园'
  END
WHERE code IN ('CUS-001', 'CUS-002');

UPDATE system_settings SET
  label = CASE `key`
    WHEN 'numbering.po_prefix' THEN '采购单号前缀'
    WHEN 'numbering.mo_prefix' THEN '生产工单前缀'
    WHEN 'numbering.so_prefix' THEN '销售单号前缀'
    WHEN 'numbering.sh_prefix' THEN '发货单号前缀'
    WHEN 'numbering.pi_prefix' THEN '采购发票前缀'
    WHEN 'numbering.si_prefix' THEN '销售发票前缀'
    WHEN 'numbering.co_prefix' THEN '合同编号前缀'
    WHEN 'numbering.pr_prefix' THEN '项目编号前缀'
    WHEN 'numbering.ba_prefix' THEN '批次编号前缀'
    WHEN 'numbering.qr_prefix' THEN '质检报告前缀'
  END,
  description = CASE `key`
    WHEN 'numbering.po_prefix' THEN '采购订单编号前缀'
    WHEN 'numbering.mo_prefix' THEN '生产工单编号前缀'
    WHEN 'numbering.so_prefix' THEN '销售订单编号前缀'
    WHEN 'numbering.sh_prefix' THEN '物流发货单编号前缀'
    WHEN 'numbering.pi_prefix' THEN '采购发票编号前缀'
    WHEN 'numbering.si_prefix' THEN '销售发票编号前缀'
    WHEN 'numbering.co_prefix' THEN '合同编号前缀'
    WHEN 'numbering.pr_prefix' THEN '项目编号前缀'
    WHEN 'numbering.ba_prefix' THEN '批次编号前缀'
    WHEN 'numbering.qr_prefix' THEN '质检报告编号前缀'
  END
WHERE `key` LIKE 'numbering.%';

UPDATE quality_templates SET
  template_name = CASE template_code
    WHEN 'RPT-QC-IQC' THEN '来料检验报告'
    WHEN 'RPT-QC-FQC' THEN '成品终检报告'
  END
WHERE template_code IN ('RPT-QC-IQC', 'RPT-QC-FQC');

-- Verify
SELECT 'Suppliers' AS tbl, code, name FROM suppliers WHERE code IN ('SUP-001','SUP-002','SUP-003')
UNION ALL
SELECT 'Materials', code, name FROM materials WHERE code LIKE 'MAT-%'
UNION ALL
SELECT 'Products', code, name FROM products WHERE code IN ('PRD-001','PRD-002')
UNION ALL
SELECT 'Warehouses', code, name FROM warehouses WHERE code IN ('WH-A','WH-B','WH-C')
UNION ALL
SELECT 'Customers', code, name FROM customers WHERE code IN ('CUS-001','CUS-002');
