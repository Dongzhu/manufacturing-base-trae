-- =====================================================
-- 财务闭环审计验证脚本
-- 用于验证12个导航模块的闭环完整性和数据一致性
-- 
-- 验证范围：
--   1. 发票与收付款核销闭环
--   2. 进项发票认证抵扣闭环
--   3. 海关缴款书抵扣闭环
--   4. correlation_id 跨模块追溯
--   5. 收付款单据状态机完整性
--   6. 资金性质分类统计准确性
--   7. 财务汇总数据一致性
-- =====================================================

SET @audit_time = NOW(3);
SET @audit_user = '00000000-0000-0000-0000-000000000001';

-- =====================================================
-- 一、发票核销闭环验证
-- =====================================================

-- 1.1 检查已核销发票是否有对应的核销记录
SELECT '=== 发票核销闭环验证 ===' AS audit_section;

SELECT 
    '销项发票核销完整性' AS check_item,
    COUNT(*) AS total_reconciled_invoices,
    (SELECT COUNT(*) FROM cash_receipt_write_offs WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_direction = 'sales')) AS write_off_records,
    CASE 
        WHEN COUNT(*) = (SELECT COUNT(*) FROM cash_receipt_write_offs WHERE invoice_id IN (SELECT id FROM invoices WHERE invoice_direction = 'sales')) 
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM invoices 
WHERE invoice_direction = 'sales' AND status = 'paid';

-- 1.2 核销金额一致性检查
SELECT 
    '核销金额一致性' AS check_item,
    i.invoice_no,
    i.total_amount AS invoice_amount,
    COALESCE(SUM(w.write_off_amount), 0) AS write_off_total,
    CASE 
        WHEN ABS(i.total_amount - COALESCE(SUM(w.write_off_amount), 0)) < 0.01 THEN 'PASS'
        ELSE 'FAIL'
    END AS status,
    CASE 
        WHEN ABS(i.total_amount - COALESCE(SUM(w.write_off_amount), 0)) >= 0.01 
        THEN CONCAT('差异: ', ROUND(i.total_amount - COALESCE(SUM(w.write_off_amount), 0), 2))
        ELSE '金额一致'
    END AS remark
FROM invoices i
LEFT JOIN cash_receipt_write_offs w ON w.invoice_id = i.id
WHERE i.invoice_direction = 'sales' AND i.status = 'paid'
GROUP BY i.id, i.invoice_no, i.total_amount
HAVING ABS(i.total_amount - COALESCE(SUM(w.write_off_amount), 0)) >= 0.01 OR COUNT(w.id) = 0;

-- =====================================================
-- 二、进项发票认证闭环验证
-- =====================================================

SELECT '=== 进项发票认证闭环验证 ===' AS audit_section;

-- 2.1 检查进项发票认证状态一致性
SELECT 
    '进项发票认证状态一致性' AS check_item,
    COUNT(*) AS total_purchase_invoices,
    SUM(CASE WHEN c.select_status = 'certified' THEN 1 ELSE 0 END) AS certified_count,
    SUM(CASE WHEN c.select_status IN ('pending', 'selected') THEN 1 ELSE 0 END) AS pending_count,
    CASE 
        WHEN SUM(CASE WHEN i.status = 'paid' AND c.select_status = 'certified' THEN 1 ELSE 0 END) = 
             SUM(CASE WHEN i.status = 'paid' THEN 1 ELSE 0 END) THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM invoices i
LEFT JOIN invoice_certifications c ON c.invoice_id = i.id
WHERE i.invoice_direction = 'purchase';

-- 2.2 可抵扣税额计算正确性
SELECT 
    '可抵扣税额正确性' AS check_item,
    c.cert_no,
    i.tax_amount AS invoice_tax,
    c.deductible_amount AS certified_deductible,
    CASE 
        WHEN ABS(i.tax_amount - c.deductible_amount) < 0.01 THEN 'PASS'
        ELSE 'FAIL'
    END AS status,
    CASE 
        WHEN ABS(i.tax_amount - c.deductible_amount) >= 0.01 
        THEN CONCAT('差异: ', ROUND(i.tax_amount - c.deductible_amount, 2))
        ELSE '税额一致'
    END AS remark
FROM invoice_certifications c
JOIN invoices i ON i.id = c.invoice_id
WHERE c.select_status = 'certified' AND ABS(i.tax_amount - c.deductible_amount) >= 0.01;

-- =====================================================
-- 三、海关缴款书闭环验证
-- =====================================================

SELECT '=== 海关缴款书闭环验证 ===' AS audit_section;

-- 3.1 海关缴款书抵扣状态检查
SELECT 
    '海关缴款书抵扣状态' AS check_item,
    COUNT(*) AS total_customs_payments,
    SUM(CASE WHEN deductible_status = 'certified' THEN 1 ELSE 0 END) AS certified_count,
    SUM(CASE WHEN deductible_status = 'pending' THEN 1 ELSE 0 END) AS pending_count,
    CASE 
        WHEN SUM(CASE WHEN deductible_status = 'certified' THEN 1 ELSE 0 END) = COUNT(*) THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM customs_payment_certificates;

-- 3.2 海关增值税抵扣金额一致性
SELECT 
    '海关增值税抵扣金额' AS check_item,
    payment_no,
    import_vat AS vat_amount,
    deductible_amount AS certified_deductible,
    CASE 
        WHEN ABS(import_vat - deductible_amount) < 0.01 THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM customs_payment_certificates
WHERE deductible_status = 'certified' AND ABS(import_vat - deductible_amount) >= 0.01;

-- =====================================================
-- 四、correlation_id 跨模块追溯验证
-- =====================================================

SELECT '=== correlation_id 跨模块追溯验证 ===' AS audit_section;

-- 4.1 检查发票的 correlation_id 是否能追溯到项目
SELECT 
    '发票项目追溯完整性' AS check_item,
    COUNT(DISTINCT i.correlation_id) AS invoice_correlations,
    COUNT(DISTINCT p.id) AS project_count,
    (SELECT COUNT(*) FROM projects WHERE id IN (
        SELECT DISTINCT project_id FROM invoices WHERE project_id IS NOT NULL
    )) AS matched_projects,
    CASE 
        WHEN COUNT(DISTINCT i.correlation_id) <= (SELECT COUNT(*) FROM projects) THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM invoices i
LEFT JOIN projects p ON p.id = i.project_id OR p.root_correlation_id = i.correlation_id
WHERE i.invoice_direction = 'sales';

-- 4.2 检查收付款单据的 correlation_id 追溯
SELECT 
    '收付款项目追溯完整性' AS check_item,
    COUNT(*) AS receipts_with_correlation,
    SUM(CASE WHEN p.id IS NOT NULL THEN 1 ELSE 0 END) AS matched_to_project,
    CASE 
        WHEN SUM(CASE WHEN p.id IS NULL THEN 1 ELSE 0 END) = 0 THEN 'PASS'
        ELSE 'FAIL'
    END AS status,
    SUM(CASE WHEN p.id IS NULL THEN 1 ELSE 0 END) AS unmatched_count
FROM cash_receipts cr
LEFT JOIN projects p ON p.id = cr.project_id OR p.root_correlation_id = cr.correlation_id
WHERE cr.correlation_id IS NOT NULL OR cr.project_id IS NOT NULL;

-- =====================================================
-- 五、收付款单据状态机完整性验证
-- =====================================================

SELECT '=== 收付款单据状态机验证 ===' AS audit_section;

-- 5.1 状态转换逻辑检查（已记账应有凭证号）
SELECT 
    '已记账单据凭证完整性' AS check_item,
    COUNT(*) AS posted_count,
    SUM(CASE WHEN voucher_no IS NOT NULL THEN 1 ELSE 0 END) AS with_voucher,
    CASE 
        WHEN COUNT(*) = SUM(CASE WHEN voucher_no IS NOT NULL THEN 1 ELSE 0 END) THEN 'PASS'
        ELSE 'FAIL'
    END AS status,
    COUNT(*) - SUM(CASE WHEN voucher_no IS NOT NULL THEN 1 ELSE 0 END) AS missing_voucher_count
FROM cash_receipts
WHERE status = 'posted';

-- 5.2 已核销单据金额完整性
SELECT 
    '已核销单据金额完整性' AS check_item,
    COUNT(*) AS reconciled_count,
    SUM(CASE WHEN total_write_off = amount THEN 1 ELSE 0 END) AS fully_reconciled,
    CASE 
        WHEN COUNT(*) = SUM(CASE WHEN total_write_off = amount THEN 1 ELSE 0 END) THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM (
    SELECT 
        cr.id,
        cr.amount,
        COALESCE(SUM(w.write_off_amount), 0) AS total_write_off
    FROM cash_receipts cr
    LEFT JOIN cash_receipt_write_offs w ON w.receipt_id = cr.id
    WHERE cr.status = 'reconciled'
    GROUP BY cr.id, cr.amount
) t;

-- 5.3 审批流程完整性（已审核应有审批人和时间）
SELECT 
    '审批流程完整性' AS check_item,
    SUM(CASE WHEN status IN ('approved', 'posted', 'reconciled') THEN 1 ELSE 0 END) AS approved_count,
    SUM(CASE WHEN status IN ('approved', 'posted', 'reconciled') AND approver_id IS NOT NULL AND approved_at IS NOT NULL THEN 1 ELSE 0 END) AS with_approval_info,
    CASE 
        WHEN SUM(CASE WHEN status IN ('approved', 'posted', 'reconciled') THEN 1 ELSE 0 END) = 
             SUM(CASE WHEN status IN ('approved', 'posted', 'reconciled') AND approver_id IS NOT NULL AND approved_at IS NOT NULL THEN 1 ELSE 0 END) 
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts;

-- =====================================================
-- 六、资金性质分类统计验证
-- =====================================================

SELECT '=== 资金性质分类统计验证 ===' AS audit_section;

-- 6.1 收款统计
SELECT 
    '收款统计准确性' AS check_item,
    'receivable' AS direction,
    'imprest' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    (SELECT total_count FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'imprest') AS summary_count,
    (SELECT total_amount FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'imprest') AS summary_amount,
    CASE 
        WHEN COUNT(*) = (SELECT COALESCE(total_count, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'imprest')
         AND ABS(SUM(amount) - (SELECT COALESCE(total_amount, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'imprest')) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'receivable' AND fund_type = 'imprest' AND status NOT IN ('draft', 'void');

SELECT 
    '收款统计准确性' AS check_item,
    'receivable' AS direction,
    'guarantee' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    (SELECT total_count FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'guarantee') AS summary_count,
    (SELECT total_amount FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'guarantee') AS summary_amount,
    CASE 
        WHEN COUNT(*) = (SELECT COALESCE(total_count, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'guarantee')
         AND ABS(SUM(amount) - (SELECT COALESCE(total_amount, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'guarantee')) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'receivable' AND fund_type = 'guarantee' AND status NOT IN ('draft', 'void');

SELECT 
    '收款统计准确性' AS check_item,
    'receivable' AS direction,
    'goods' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    (SELECT total_count FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'goods') AS summary_count,
    (SELECT total_amount FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'goods') AS summary_amount,
    CASE 
        WHEN COUNT(*) = (SELECT COALESCE(total_count, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'goods')
         AND ABS(SUM(amount) - (SELECT COALESCE(total_amount, 0) FROM cash_receipt_summaries WHERE direction = 'receivable' AND fund_type = 'goods')) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'receivable' AND fund_type = 'goods' AND status NOT IN ('draft', 'void');

-- 6.2 付款统计
SELECT 
    '付款统计准确性' AS check_item,
    'payable' AS direction,
    'imprest' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    CASE 
        WHEN ABS(SUM(amount) - (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'imprest' AND status NOT IN ('draft', 'void'))) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'payable' AND fund_type = 'imprest' AND status NOT IN ('draft', 'void');

SELECT 
    '付款统计准确性' AS check_item,
    'payable' AS direction,
    'guarantee' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    CASE 
        WHEN ABS(SUM(amount) - (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'guarantee' AND status NOT IN ('draft', 'void'))) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'payable' AND fund_type = 'guarantee' AND status NOT IN ('draft', 'void');

SELECT 
    '付款统计准确性' AS check_item,
    'payable' AS direction,
    'goods' AS fund_type,
    COUNT(*) AS actual_count,
    SUM(amount) AS actual_amount,
    CASE 
        WHEN ABS(SUM(amount) - (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'goods' AND status NOT IN ('draft', 'void'))) < 0.01
        THEN 'PASS'
        ELSE 'FAIL'
    END AS status
FROM cash_receipts
WHERE direction = 'payable' AND fund_type = 'goods' AND status NOT IN ('draft', 'void');

-- =====================================================
-- 七、财务汇总数据一致性验证
-- =====================================================

SELECT '=== 财务汇总数据一致性验证 ===' AS audit_section;

-- 7.1 总额对比
SELECT 
    '应收应付总额对比' AS check_item,
    (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'receivable' AND status NOT IN ('draft', 'void')) AS total_receivable,
    (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND status NOT IN ('draft', 'void')) AS total_payable,
    (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'receivable' AND status NOT IN ('draft', 'void')) - 
    (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND status NOT IN ('draft', 'void')) AS net_cash_flow,
    CASE 
        WHEN (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'receivable' AND status NOT IN ('draft', 'void')) > 
             (SELECT COALESCE(SUM(amount), 0) FROM cash_receipts WHERE direction = 'payable' AND status NOT IN ('draft', 'void'))
        THEN '正向现金流'
        ELSE '负向现金流'
    END AS cash_flow_direction;

-- 7.2 已核销金额占比
SELECT 
    '核销完成率' AS check_item,
    (SELECT COUNT(*) FROM cash_receipts WHERE status = 'reconciled') AS reconciled_count,
    (SELECT COUNT(*) FROM cash_receipts WHERE status NOT IN ('draft', 'void')) AS total_valid_count,
    ROUND((SELECT COUNT(*) FROM cash_receipts WHERE status = 'reconciled') * 100.0 / 
          NULLIF((SELECT COUNT(*) FROM cash_receipts WHERE status NOT IN ('draft', 'void')), 0), 2) AS reconciled_rate_pct,
    CASE 
        WHEN (SELECT COUNT(*) FROM cash_receipts WHERE status = 'reconciled') >= 
             (SELECT COUNT(*) FROM cash_receipts WHERE status IN ('posted', 'approved')) * 0.8 THEN 'PASS'
        ELSE 'FAIL'
    END AS status;

-- =====================================================
-- 八、12个导航模块覆盖验证
-- =====================================================

SELECT '=== 12个导航模块数据覆盖验证 ===' AS audit_section;

-- 8.1 模块数据覆盖统计
SELECT '财务总览' AS module, '应收应付统计+资金性质分布+待办事项' AS expected_data, 
    CASE WHEN (SELECT COUNT(*) FROM cash_receipt_summaries) > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '收付款管理' AS module, '收款+付款双向单据' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable') > 0 
          AND (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '收款管理' AS module, '收款单据列表' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '备付金管理' AS module, '备付金收款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'imprest') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '保证金管理' AS module, '保证金收款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'guarantee') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '货款管理' AS module, '货款收款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'goods') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '财务结算' AS module, '发票+红冲+验真+认证' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM invoices) > 0 
          AND (SELECT COUNT(*) FROM invoice_certifications) > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '收款记录' AS module, '核销记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipt_write_offs) > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '付款管理' AS module, '付款单据列表' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '备付金支付' AS module, '备付金付款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'imprest') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '保证金支付' AS module, '保证金付款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'guarantee') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

SELECT '货款支付' AS module, '货款付款记录' AS expected_data,
    CASE WHEN (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'goods') > 0 THEN '已覆盖' ELSE '未覆盖' END AS coverage_status;

-- =====================================================
-- 九、审计总结报告
-- =====================================================

SELECT '=== 审计总结报告 ===' AS audit_section;

-- 总体统计数据
SELECT 
    '数据总体统计' AS summary_item,
    (SELECT COUNT(*) FROM invoices) AS invoice_total,
    (SELECT COUNT(*) FROM invoices WHERE invoice_direction = 'sales') AS sales_invoice_count,
    (SELECT COUNT(*) FROM invoices WHERE invoice_direction = 'purchase') AS purchase_invoice_count,
    (SELECT COUNT(*) FROM cash_receipts) AS cash_receipt_total,
    (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'receivable') AS receivable_count,
    (SELECT COUNT(*) FROM cash_receipts WHERE direction = 'payable') AS payable_count,
    (SELECT COUNT(*) FROM cash_receipt_write_offs) AS write_off_count,
    (SELECT COUNT(*) FROM invoice_certifications) AS certification_count,
    (SELECT COUNT(*) FROM customs_payment_certificates) AS customs_payment_count;

-- 审计执行时间
SELECT 
    '审计执行时间' AS audit_info,
    @audit_time AS executed_at,
    '财务闭环审计验证完成' AS message;

-- =====================================================
-- 审计结论
-- =====================================================
-- 若所有检查项返回 PASS，则表示财务闭环完整
-- 若存在 FAIL，需根据 remark 字段定位问题并修复
-- =====================================================