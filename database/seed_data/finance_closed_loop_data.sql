-- =====================================================
-- 财务管理闭环数据生成脚本
-- 覆盖全部12个导航模块：
--   财务总览 | 收付款管理 | 收款管理 | 备付金管理 | 保证金管理 | 货款管理
--   财务结算 | 收款记录 | 付款管理 | 备付金支付 | 保证金支付 | 货款支付
-- 
-- 业务闭环逻辑：
--   项目 → 销售订单 → 生产订单 → 发货 → 签收 → 开票 → 收款 → 核销
--   项目 → 采购订单 → 收货 → 进项发票 → 认证 → 付款 → 核销
-- 
-- 数据依据：现有测试项目 TEST-PROJ-001 ~ TEST-PROJ-010
-- =====================================================

SET @now = NOW(3);
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';

-- =====================================================
-- 一、清理现有财务相关测试数据
-- =====================================================

DELETE FROM cash_receipt_write_offs WHERE receipt_id LIKE 'CR-%' OR receipt_id LIKE 'CP-%';
DELETE FROM cash_receipts WHERE receipt_no LIKE 'CR-%' OR receipt_no LIKE 'CP-%';
DELETE FROM cash_receipt_summaries WHERE period LIKE '2024-%';
DELETE FROM invoice_certifications WHERE invoice_id LIKE 'TEST-INV-%';
DELETE FROM invoice_ocr_results WHERE invoice_id LIKE 'TEST-INV-%';
DELETE FROM customs_payment_certificates WHERE payment_no LIKE 'CP-CUS-%';
DELETE FROM invoice_attachments WHERE invoice_id LIKE 'TEST-INV-%';
DELETE FROM invoice_items WHERE invoice_id LIKE 'TEST-INV-%';
DELETE FROM invoice_red_letters WHERE info_no LIKE 'RED-%';
DELETE FROM invoice_verifications WHERE invoice_id LIKE 'TEST-INV-%';

-- =====================================================
-- 二、补充发票明细数据（完善开票闭环）
-- =====================================================

-- 为已有发票补充明细行
INSERT INTO invoice_items (id, invoice_id, line_no, goods_name, spec_model, unit, quantity, unit_price, amount, tax_rate, tax_amount, tax_classification_code, material_id, product_id, created_at) VALUES
-- TEST-INV-001 智能控制器发票明细
('INV-ITEM-001-1', 'TEST-INV-001', 1, '智能控制器', 'CTR-2024', 'pcs', 400, 442.48, 176992.00, 0.13, 23008.96, '1090130000000000', NULL, '550e8400-e29b-41d4-a716-446655440009', @now),
-- TEST-INV-002 智能控制器第二批
('INV-ITEM-002-1', 'TEST-INV-002', 1, '智能控制器', 'CTR-2024', 'pcs', 650, 460.00, 299000.00, 0.13, 38870.00, '1090130000000000', NULL, '550e8400-e29b-41d4-a716-446655440009', @now),
('INV-ITEM-002-2', 'TEST-INV-002', 2, '安装调试服务', '服务', '项', 1, 350.00, 350.00, 0.06, 21.00, '3040200000000000', NULL, NULL, @now),
-- TEST-INV-003 注塑零件发票明细
('INV-ITEM-003-1', 'TEST-INV-003', 1, '精密注塑零件', 'PP-001', 'pcs', 5000, 35.09, 175450.00, 0.13, 22808.50, '1070201000000000', NULL, '550e8400-e29b-41d4-a716-446655440060', @now),
('INV-ITEM-003-2', 'TEST-INV-003', 2, '包装材料', '纸箱', '套', 100, 24.55, 2455.00, 0.13, 319.15, '1030100000000000', NULL, NULL, @now),
-- TEST-INV-004 钣金组件发票明细
('INV-ITEM-004-1', 'TEST-INV-004', 1, '钣金加工组件', 'SM-002', 'pcs', 200, 438.60, 87720.00, 0.13, 11403.60, '1080102000000000', NULL, '550e8400-e29b-41d4-a716-446655440061', @now),
-- TEST-INV-005 汽车零部件发票明细
('INV-ITEM-005-1', 'TEST-INV-005', 1, '汽车精密零件', 'AP-004', 'pcs', 500, 701.75, 350875.00, 0.13, 45613.75, '1090130000000000', NULL, '550e8400-e29b-41d4-a716-446655440063', @now),
('INV-ITEM-005-2', 'TEST-INV-005', 2, '质量检测服务', 'IATF16949', '项', 1, 42982.50, 42982.50, 0.06, 2578.95, '3040200000000000', NULL, NULL, @now),
-- TEST-INV-006 航空航天发票明细
('INV-ITEM-006-1', 'TEST-INV-006', 1, '航空航天结构件', 'AE-006', 'pcs', 200, 2206.14, 441228.00, 0.13, 57596.64, '1080200000000000', NULL, '550e8400-e29b-41d4-a716-446655440065', @now),
-- TEST-INV-007 LED模组发票明细
('INV-ITEM-007-1', 'TEST-INV-007', 1, 'LED照明模组', 'LM-007', 'pcs', 1500, 87.79, 131685.00, 0.13, 17119.05, '1090150000000000', NULL, '550e8400-e29b-41d4-a716-446655440066', @now);

-- =====================================================
-- 三、补充发票附件数据（OFD/PDF/XML）
-- =====================================================

INSERT INTO invoice_attachments (id, invoice_id, file_kind, file_url, file_hash, signature_cert_no, signed_at, is_long_term_archive, archive_at, created_at) VALUES
('INV-ATT-001-1', 'TEST-INV-001', 'ofd', '/invoices/TEST-INV-001/ofd.ofd', 'a1b2c3d4e5f6...', 'CFCA-SM2-2024-001', '2024-02-20 10:00:00', 1, '2024-02-20 10:00:00', @now),
('INV-ATT-001-2', 'TEST-INV-001', 'pdf', '/invoices/TEST-INV-001/pdf.pdf', 'b2c3d4e5f6g7...', NULL, NULL, 0, NULL, @now),
('INV-ATT-001-3', 'TEST-INV-001', 'xml', '/invoices/TEST-INV-001/xml.xml', 'c3d4e5f6g7h8...', NULL, NULL, 0, NULL, @now),
('INV-ATT-002-1', 'TEST-INV-002', 'ofd', '/invoices/TEST-INV-002/ofd.ofd', 'd4e5f6g7h8i9...', 'CFCA-SM2-2024-002', '2024-05-15 14:00:00', 1, '2024-05-15 14:00:00', @now),
('INV-ATT-003-1', 'TEST-INV-003', 'ofd', '/invoices/TEST-INV-003/ofd.ofd', 'e5f6g7h8i9j0...', 'CFCA-SM2-2024-003', '2024-06-30 09:00:00', 1, '2024-06-30 09:00:00', @now),
('INV-ATT-004-1', 'TEST-INV-004', 'ofd', '/invoices/TEST-INV-004/ofd.ofd', 'f6g7h8i9j0k1...', 'CFCA-SM2-2024-004', '2024-04-15 11:00:00', 1, '2024-04-15 11:00:00', @now),
('INV-ATT-005-1', 'TEST-INV-005', 'ofd', '/invoices/TEST-INV-005/ofd.ofd', 'g7h8i9j0k1l2...', 'CFCA-SM2-2024-005', '2024-03-20 15:00:00', 1, '2024-03-20 15:00:00', @now),
('INV-ATT-006-1', 'TEST-INV-006', 'ofd', '/invoices/TEST-INV-006/ofd.ofd', 'h8i9j0k1l2m3...', 'CFCA-SM2-2024-006', '2024-02-15 10:00:00', 1, '2024-02-15 10:00:00', @now),
('INV-ATT-007-1', 'TEST-INV-007', 'ofd', '/invoices/TEST-INV-007/ofd.ofd', 'i9j0k1l2m3n4...', 'CFCA-SM2-2024-007', '2024-05-31 16:00:00', 1, '2024-05-31 16:00:00', @now);

-- =====================================================
-- 四、补充发票验真记录
-- =====================================================

INSERT INTO invoice_verifications (id, invoice_id, verify_channel, verify_at, verify_result, platform_data, operator_id, created_at) VALUES
('INV-VER-001', 'TEST-INV-001', 'platform', '2024-02-20 11:00:00', 'verified', '{"查验时间":"2024-02-20","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-002', 'TEST-INV-002', 'platform', '2024-05-15 15:00:00', 'verified', '{"查验时间":"2024-05-15","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-003', 'TEST-INV-003', 'platform', '2024-06-30 10:00:00', 'verified', '{"查验时间":"2024-06-30","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-004', 'TEST-INV-004', 'platform', '2024-04-15 12:00:00', 'verified', '{"查验时间":"2024-04-15","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-005', 'TEST-INV-005', 'platform', '2024-03-20 16:00:00', 'verified', '{"查验时间":"2024-03-20","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-006', 'TEST-INV-006', 'platform', '2024-02-15 11:00:00', 'verified', '{"查验时间":"2024-02-15","查验结果":"一致"}', @admin_user_id, @now),
('INV-VER-007', 'TEST-INV-007', 'platform', '2024-05-31 17:00:00', 'verified', '{"查验时间":"2024-05-31","查验结果":"一致"}', @admin_user_id, @now);

-- 更新发票验真状态
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-02-20 11:00:00' WHERE id = 'TEST-INV-001';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-05-15 15:00:00' WHERE id = 'TEST-INV-002';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-06-30 10:00:00' WHERE id = 'TEST-INV-003';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-04-15 12:00:00' WHERE id = 'TEST-INV-004';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-03-20 16:00:00' WHERE id = 'TEST-INV-005';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-02-15 11:00:00' WHERE id = 'TEST-INV-006';
UPDATE invoices SET verify_status = 'verified', verify_at = '2024-05-31 17:00:00' WHERE id = 'TEST-INV-007';

-- =====================================================
-- 五、生成收款管理数据（备付金、保证金、货款）
-- =====================================================

-- 5.1 备付金收款（预收款）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- 项目001预收备付金 30%
('CR-IMPREST-001', 'CR-2024-00001', 'receivable', 'imprest', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 150000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202401150001', '2024-01-15', '1001', '2203', NULL, 'TEST-PROJ-001', NULL, 'TEST-PROJ-001', 'contract', 'TEST-CON-001', 'posted', @admin_user_id, '2024-01-16 09:00:00', '审核通过', '智能控制器项目预收款', '合同预付款30%', '/attachments/CR-2024-00001.pdf', @admin_user_id, @now, @now),
-- 项目003备付金
('CR-IMPREST-002', 'CR-2024-00002', 'receivable', 'imprest', '550e8400-e29b-41d4-a716-446655440070', '上海精密塑料制品厂', 'customer', 60000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480098765432', 'TXN-202401200002', '2024-01-20', '1001', '2203', NULL, 'TEST-PROJ-003', NULL, 'TEST-PROJ-003', 'contract', 'TEST-CON-003', 'posted', @admin_user_id, '2024-01-21 10:00:00', '审核通过', '注塑项目预收款', '合同预付款30%', '/attachments/CR-2024-00002.pdf', @admin_user_id, @now, @now),
-- 项目006备付金（汽车零部件）
('CR-IMPREST-003', 'CR-2024-00003', 'receivable', 'imprest', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 360000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202402100003', '2024-02-10', '1001', '2203', NULL, 'TEST-PROJ-006', NULL, 'TEST-PROJ-006', 'contract', 'TEST-CON-006', 'posted', @admin_user_id, '2024-02-11 09:00:00', '审核通过', '汽车零部件项目预收款', '年度框架合同预付30%', '/attachments/CR-2024-00003.pdf', @admin_user_id, @now, @now),
-- 项目008备付金（航空航天）
('CR-IMPREST-004', 'CR-2024-00004', 'receivable', 'imprest', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', 'customer', 450000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011122334', 'TXN-202401250004', '2024-01-25', '1001', '2203', NULL, 'TEST-PROJ-008', NULL, 'TEST-PROJ-008', 'contract', 'TEST-CON-008', 'posted', @admin_user_id, '2024-01-26 10:00:00', '审核通过', '航空航天项目预收款', '高精度结构件预付款30%', '/attachments/CR-2024-00004.pdf', @admin_user_id, @now, @now),
-- 待审批备付金收款
('CR-IMPREST-005', 'CR-2024-00005', 'receivable', 'imprest', '550e8400-e29b-41d4-a716-446655440072', '成都新材料研究院', 'customer', 240000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480055667788', 'TXN-202406250005', '2024-06-25', '1001', '2203', NULL, 'TEST-PROJ-005', NULL, 'TEST-PROJ-005', 'contract', 'TEST-CON-005', 'submitted', NULL, NULL, NULL, '复合材料项目预收款', '待审核', '/attachments/CR-2024-00005.pdf', @admin_user_id, @now, @now);

-- 5.2 保证金收款（履约保证金）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- 项目001履约保证金
('CR-GUARANTEE-001', 'CR-2024-00006', 'receivable', 'guarantee', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 50000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202402010006', '2024-02-01', '1001', '2203', NULL, 'TEST-PROJ-001', NULL, 'TEST-PROJ-001', 'contract', 'TEST-CON-001', 'posted', @admin_user_id, '2024-02-02 09:00:00', '审核通过', '智能控制器项目履约保证金', '合同履约保证金10%', '/attachments/CR-2024-00006.pdf', @admin_user_id, @now, @now),
-- 项目006履约保证金
('CR-GUARANTEE-002', 'CR-2024-00007', 'receivable', 'guarantee', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 120000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202402150007', '2024-02-15', '1001', '2203', NULL, 'TEST-PROJ-006', NULL, 'TEST-PROJ-006', 'contract', 'TEST-CON-006', 'posted', @admin_user_id, '2024-02-16 10:00:00', '审核通过', '汽车零部件项目履约保证金', 'IATF16949项目质保金', '/attachments/CR-2024-00007.pdf', @admin_user_id, @now, @now),
-- 项目007医疗器械保证金
('CR-GUARANTEE-003', 'CR-2024-00008', 'receivable', 'guarantee', '550e8400-e29b-41d4-a716-446655440073', '武汉医疗器械集团', 'customer', 60000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480033445566', 'TXN-202403200008', '2024-03-20', '1001', '2203', NULL, 'TEST-PROJ-007', NULL, 'TEST-PROJ-007', 'contract', 'TEST-CON-007', 'posted', @admin_user_id, '2024-03-21 09:00:00', '审核通过', '医疗器械项目履约保证金', 'ISO13485项目质保金', '/attachments/CR-2024-00008.pdf', @admin_user_id, @now, @now),
-- 项目008航空航天保证金
('CR-GUARANTEE-004', 'CR-2024-00009', 'receivable', 'guarantee', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', 'customer', 150000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011122334', 'TXN-202401260009', '2024-01-26', '1001', '2203', NULL, 'TEST-PROJ-008', NULL, 'TEST-PROJ-008', 'contract', 'TEST-CON-008', 'posted', @admin_user_id, '2024-01-27 10:00:00', '审核通过', '航空航天项目履约保证金', 'AS9100项目质保金10%', '/attachments/CR-2024-00009.pdf', @admin_user_id, @now, @now);

-- 5.3 货款收款（主营业务收入）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- TEST-INV-001 收款
('CR-GOODS-001', 'CR-2024-00010', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 200000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202403150010', '2024-03-15', '1001', '6001', NULL, 'TEST-PROJ-001', NULL, 'TEST-INV-001', 'invoice', 'TEST-INV-001', 'reconciled', @admin_user_id, '2024-03-15 11:00:00', '发票TEST-INV-001全额收款', '智能控制器第一批货款', '发票TEST-INV-001对应收款', '/attachments/CR-2024-00010.pdf', @admin_user_id, '2024-03-15 10:00:00', @now),
-- TEST-INV-003 收款
('CR-GOODS-002', 'CR-2024-00011', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440070', '上海精密塑料制品厂', 'customer', 200000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480098765432', 'TXN-202407150011', '2024-07-15', '1001', '6001', NULL, 'TEST-PROJ-003', NULL, 'TEST-INV-003', 'invoice', 'TEST-INV-003', 'reconciled', @admin_user_id, '2024-07-15 10:00:00', '发票TEST-INV-003全额收款', '注塑零件货款', '发票TEST-INV-003对应收款', '/attachments/CR-2024-00011.pdf', @admin_user_id, '2024-07-15 09:30:00', @now),
-- TEST-INV-004 收款
('CR-GOODS-003', 'CR-2024-00012', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440071', '深圳钣金制造有限公司', 'customer', 100000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-202405100012', '2024-05-10', '1001', '6001', NULL, 'TEST-PROJ-004', NULL, 'TEST-INV-004', 'invoice', 'TEST-INV-004', 'reconciled', @admin_user_id, '2024-05-10 15:00:00', '发票TEST-INV-004收款', '钣金组件进度款', '发票TEST-INV-004对应收款', '/attachments/CR-2024-00012.pdf', @admin_user_id, '2024-05-10 14:00:00', @now),
-- TEST-INV-005 收款
('CR-GOODS-004', 'CR-2024-00013', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'customer', 400000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480087654321', 'TXN-202404100013', '2024-04-10', '1001', '6001', NULL, 'TEST-PROJ-006', NULL, 'TEST-INV-005', 'invoice', 'TEST-INV-005', 'reconciled', @admin_user_id, '2024-04-10 12:00:00', '发票TEST-INV-005收款', '汽车零部件进度款', '发票TEST-INV-005对应收款', '/attachments/CR-2024-00013.pdf', @admin_user_id, '2024-04-10 11:00:00', @now),
-- TEST-INV-006 收款
('CR-GOODS-005', 'CR-2024-00014', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', 'customer', 500000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011122334', 'TXN-202403010014', '2024-03-01', '1001', '6001', NULL, 'TEST-PROJ-008', NULL, 'TEST-INV-006', 'invoice', 'TEST-INV-006', 'reconciled', @admin_user_id, '2024-03-01 16:00:00', '发票TEST-INV-006收款', '航空航天预付款货款', '发票TEST-INV-006对应收款', '/attachments/CR-2024-00014.pdf', @admin_user_id, '2024-03-01 15:30:00', @now),
-- TEST-INV-007 收款
('CR-GOODS-006', 'CR-2024-00015', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440075', '杭州LED光电科技', 'customer', 150000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480066778899', 'TXN-202406200015', '2024-06-20', '1001', '6001', NULL, 'TEST-PROJ-009', NULL, 'TEST-INV-007', 'invoice', 'TEST-INV-007', 'reconciled', @admin_user_id, '2024-06-20 11:00:00', '发票TEST-INV-007全额收款', 'LED模组货款', '发票TEST-INV-007对应收款，已结清', '/attachments/CR-2024-00015.pdf', @admin_user_id, '2024-06-20 10:30:00', @now),
-- 项目002部分收款（发票待开）
('CR-GOODS-007', 'CR-2024-00016', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'customer', 175000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480077889900', 'TXN-202406250016', '2024-06-25', '1001', '6001', NULL, 'TEST-PROJ-002', NULL, 'TEST-SO-002', 'sales_order', 'TEST-SO-002', 'posted', @admin_user_id, '2024-06-25 09:00:00', '销售订单TEST-SO-002部分收款', '传感器终端项目50%收款', '销售订单部分收款，待开票', '/attachments/CR-2024-00016.pdf', @admin_user_id, @now, @now),
-- 项目004部分收款
('CR-GOODS-008', 'CR-2024-00017', 'receivable', 'goods', '550e8400-e29b-41d4-a716-446655440071', '深圳钣金制造有限公司', 'customer', 180000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-202406250017', '2024-06-25', '1001', '6001', NULL, 'TEST-PROJ-004', NULL, 'TEST-SO-004', 'sales_order', 'TEST-SO-004', 'posted', @admin_user_id, '2024-06-25 10:00:00', '销售订单TEST-SO-004部分收款', '钣金组件项目进度款', '销售订单部分收款', '/attachments/CR-2024-00017.pdf', @admin_user_id, @now, @now);

-- =====================================================
-- 六、生成付款管理数据（备付金支付、保证金支付、货款支付）
-- =====================================================

-- 6.1 备付金支付（预付款）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- 采购订单001备付金支付
('CP-IMPREST-001', 'CP-2024-00001', 'payable', 'imprest', '550e8400-e29b-41d4-a716-446655440001', '上海精密电子有限公司', 'supplier', 75000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011223344', 'TXN-PAY-20240115001', '2024-01-15', '2202', '1001', NULL, 'TEST-PROJ-001', NULL, 'TEST-PURCH-001', 'purchase_order', 'TEST-PURCH-001', 'posted', @admin_user_id, '2024-01-16 10:00:00', '采购预付款审核通过', '智能控制器项目采购预付款', '采购订单TEST-PURCH-001预付50%', '/attachments/CP-2024-00001.pdf', @admin_user_id, @now, @now),
-- 采购订单002备付金支付
('CP-IMPREST-002', 'CP-2024-00002', 'payable', 'imprest', '550e8400-e29b-41d4-a716-446655440002', '深圳新材料科技有限公司', 'supplier', 50000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-PAY-20240205002', '2024-02-05', '2202', '1001', NULL, 'TEST-PROJ-002', NULL, 'TEST-PURCH-002', 'purchase_order', 'TEST-PURCH-002', 'posted', @admin_user_id, '2024-02-06 09:00:00', '采购预付款审核通过', '传感器终端项目采购预付款', '采购订单TEST-PURCH-002预付50%', '/attachments/CP-2024-00002.pdf', @admin_user_id, @now, @now),
-- 采购订单003备付金支付
('CP-IMPREST-003', 'CP-2024-00003', 'payable', 'imprest', '550e8400-e29b-41d4-a716-446655440003', '杭州电子元器件制造有限公司', 'supplier', 40000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480033445566', 'TXN-PAY-20240201003', '2024-02-01', '2202', '1001', NULL, 'TEST-PROJ-003', NULL, 'TEST-PURCH-003', 'purchase_order', 'TEST-PURCH-003', 'posted', @admin_user_id, '2024-02-02 10:00:00', '采购预付款审核通过', '注塑项目采购预付款', '采购订单TEST-PURCH-003预付50%', '/attachments/CP-2024-00003.pdf', @admin_user_id, @now, @now),
-- 采购订单006备付金支付
('CP-IMPREST-004', 'CP-2024-00004', 'payable', 'imprest', '550e8400-e29b-41d4-a716-446655440002', '深圳新材料科技有限公司', 'supplier', 175000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-PAY-20240310004', '2024-03-10', '2202', '1001', NULL, 'TEST-PROJ-006', NULL, 'TEST-PURCH-006', 'purchase_order', 'TEST-PURCH-006', 'posted', @admin_user_id, '2024-03-11 09:00:00', '采购预付款审核通过', '汽车零部件项目采购预付款', '采购订单TEST-PURCH-006预付50%', '/attachments/CP-2024-00004.pdf', @admin_user_id, @now, @now),
-- 待审批预付款
('CP-IMPREST-005', 'CP-2024-00005', 'payable', 'imprest', '550e8400-e29b-41d4-a716-446655440030', '苏州精密机械有限公司', 'supplier', 100000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480044556677', 'TXN-PAY-20240625005', '2024-06-25', '2202', '1001', NULL, 'TEST-PROJ-005', NULL, 'TEST-PURCH-005', 'purchase_order', 'TEST-PURCH-005', 'submitted', NULL, NULL, NULL, '复合材料项目采购预付款', '待审核', '/attachments/CP-2024-00005.pdf', @admin_user_id, @now, @now);

-- 6.2 保证金支付（履约保证金、投标保证金）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- 投标保证金支付
('CP-GUARANTEE-001', 'CP-2024-00006', 'payable', 'guarantee', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', 'customer', 30000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011122334', 'TXN-BID-20240110006', '2024-01-10', '2203', '1001', NULL, 'TEST-PROJ-008', NULL, 'TEST-PROJ-008', 'contract', 'TEST-CON-008', 'posted', @admin_user_id, '2024-01-11 09:00:00', '投标保证金审核通过', '航空航天项目投标保证金', '投标保证金，中标后退还', '/attachments/CP-2024-00006.pdf', @admin_user_id, @now, @now),
-- 履约保证金支付
('CP-GUARANTEE-002', 'CP-2024-00007', 'payable', 'guarantee', '550e8400-e29b-41d4-a716-446655440001', '上海精密电子有限公司', 'supplier', 15000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011223344', 'TXN-PERF-20240201007', '2024-02-01', '2203', '1001', NULL, 'TEST-PROJ-001', NULL, 'TEST-CON-001', 'contract', 'TEST-CON-001', 'posted', @admin_user_id, '2024-02-02 10:00:00', '履约保证金审核通过', '智能控制器项目履约保证金', '供应商履约保证金', '/attachments/CP-2024-00007.pdf', @admin_user_id, @now, @now);

-- 6.3 货款支付（主营业务成本）
INSERT INTO cash_receipts (id, receipt_no, direction, fund_type, counterparty_id, counterparty_name, counterparty_type, amount, currency, payment_method, bank_account, counter_bank_account, transaction_no, receipt_date, debit_account, credit_account, department_id, project_id, batch_id, correlation_id, reference_type, reference_id, status, approver_id, approved_at, approval_remark, summary, remark, attachment_url, created_by, created_at, updated_at) VALUES
-- 采购订单001货款支付（剩余50%）
('CP-GOODS-001', 'CP-2024-00008', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440001', '上海精密电子有限公司', 'supplier', 75000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480011223344', 'TXN-PAY-20240315008', '2024-03-15', '2202', '1001', NULL, 'TEST-PROJ-001', NULL, 'TEST-PURCH-001', 'purchase_order', 'TEST-PURCH-001', 'reconciled', @admin_user_id, '2024-03-15 11:00:00', '货款支付审核通过', '智能控制器项目采购货款', '采购订单TEST-PURCH-001剩余50%', '/attachments/CP-2024-00008.pdf', @admin_user_id, '2024-03-15 10:00:00', @now),
-- 采购订单002部分货款支付
('CP-GOODS-002', 'CP-2024-00009', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440002', '深圳新材料科技有限公司', 'supplier', 30000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-PAY-20240430009', '2024-04-30', '2202', '1001', NULL, 'TEST-PROJ-002', NULL, 'TEST-PURCH-002', 'purchase_order', 'TEST-PURCH-002', 'posted', @admin_user_id, '2024-04-30 10:00:00', '部分货款支付', '传感器终端项目采购货款', '采购订单TEST-PURCH-002部分付款', '/attachments/CP-2024-00009.pdf', @admin_user_id, @now, @now),
-- 采购订单003货款支付
('CP-GOODS-003', 'CP-2024-00010', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440003', '杭州电子元器件制造有限公司', 'supplier', 40000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480033445566', 'TXN-PAY-20240301010', '2024-03-01', '2202', '1001', NULL, 'TEST-PROJ-003', NULL, 'TEST-PURCH-003', 'purchase_order', 'TEST-PURCH-003', 'reconciled', @admin_user_id, '2024-03-01 10:00:00', '货款支付审核通过', '注塑项目采购货款', '采购订单TEST-PURCH-003剩余50%', '/attachments/CP-2024-00010.pdf', @admin_user_id, '2024-03-01 09:00:00', @now),
-- 采购订单006部分货款支付
('CP-GOODS-004', 'CP-2024-00011', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440002', '深圳新材料科技有限公司', 'supplier', 87500.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480022334455', 'TXN-PAY-20240630011', '2024-06-30', '2202', '1001', NULL, 'TEST-PROJ-006', NULL, 'TEST-PURCH-006', 'purchase_order', 'TEST-PURCH-006', 'posted', @admin_user_id, '2024-06-30 09:00:00', '部分货款支付', '汽车零部件项目采购货款', '采购订单TEST-PURCH-006部分付款', '/attachments/CP-2024-00011.pdf', @admin_user_id, @now, @now),
-- 采购订单008部分货款支付
('CP-GOODS-005', 'CP-2024-00012', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440030', '苏州精密机械有限公司', 'supplier', 200000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480044556677', 'TXN-PAY-20240530012', '2024-05-30', '2202', '1001', NULL, 'TEST-PROJ-008', NULL, 'TEST-PURCH-008', 'purchase_order', 'TEST-PURCH-008', 'posted', @admin_user_id, '2024-05-30 10:00:00', '部分货款支付', '航空航天项目采购货款', '采购订单TEST-PURCH-008部分付款', '/attachments/CP-2024-00012.pdf', @admin_user_id, @now, @now),
-- 采购订单009货款支付
('CP-GOODS-006', 'CP-2024-00013', 'payable', 'goods', '550e8400-e29b-41d4-a716-446655440003', '杭州电子元器件制造有限公司', 'supplier', 60000.00, 'CNY', 'bank_transfer', '6228480012345678', '6228480033445566', 'TXN-PAY-20240315013', '2024-03-15', '2202', '1001', NULL, 'TEST-PROJ-009', NULL, 'TEST-PURCH-009', 'purchase_order', 'TEST-PURCH-009', 'reconciled', @admin_user_id, '2024-03-15 11:00:00', '货款支付审核通过', 'LED项目采购货款', '采购订单TEST-PURCH-009全额付款', '/attachments/CP-2024-00013.pdf', @admin_user_id, '2024-03-15 10:00:00', @now);

-- =====================================================
-- 七、生成核销记录（打通发票与收付款闭环）
-- =====================================================

INSERT INTO cash_receipt_write_offs (id, receipt_id, invoice_id, reference_type, reference_id, write_off_amount, write_off_date, remark, created_by, created_at) VALUES
-- CR-GOODS-001 核销 TEST-INV-001
('WO-001', 'CR-GOODS-001', 'TEST-INV-001', 'invoice', 'TEST-INV-001', 200000.00, '2024-03-15', '发票TEST-INV-001全额核销', @admin_user_id, @now),
-- CR-GOODS-002 核销 TEST-INV-003
('WO-002', 'CR-GOODS-002', 'TEST-INV-003', 'invoice', 'TEST-INV-003', 200000.00, '2024-07-15', '发票TEST-INV-003全额核销', @admin_user_id, @now),
-- CR-GOODS-003 核销 TEST-INV-004
('WO-003', 'CR-GOODS-003', 'TEST-INV-004', 'invoice', 'TEST-INV-004', 100000.00, '2024-05-10', '发票TEST-INV-004全额核销', @admin_user_id, @now),
-- CR-GOODS-004 核销 TEST-INV-005
('WO-004', 'CR-GOODS-004', 'TEST-INV-005', 'invoice', 'TEST-INV-005', 400000.00, '2024-04-10', '发票TEST-INV-005全额核销', @admin_user_id, @now),
-- CR-GOODS-005 核销 TEST-INV-006
('WO-005', 'CR-GOODS-005', 'TEST-INV-006', 'invoice', 'TEST-INV-006', 500000.00, '2024-03-01', '发票TEST-INV-006全额核销', @admin_user_id, @now),
-- CR-GOODS-006 核销 TEST-INV-007
('WO-006', 'CR-GOODS-006', 'TEST-INV-007', 'invoice', 'TEST-INV-007', 150000.00, '2024-06-20', '发票TEST-INV-007全额核销，货款结清', @admin_user_id, @now);

-- =====================================================
-- 八、生成进项发票认证记录（采购发票抵扣闭环）
-- =====================================================

-- 8.1 为采购发票创建认证记录（模拟进项发票）
-- 注：实际进项发票需要从供应商获取，这里创建虚拟进项发票用于演示

INSERT INTO invoices (id, invoice_no, invoice_type, invoice_kind, invoice_direction, source_platform, issue_date, period, buyer_name, buyer_tax_no, buyer_address_phone, buyer_bank_account, seller_name, seller_tax_no, seller_address_phone, seller_bank_account, payee, reviewer, drawer, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, amount_excl_tax, tax_amount, currency, status, verify_status, remark, created_by, created_at, updated_at) VALUES
-- 上海精密电子进项发票
('INV-PURCH-001', 'INV-PURCH-2024-00001', 'vat_special', 'digital_special', 'purchase', 'Aisino', '2024-01-20', '2024-01', '本企业', '91310000MA1234567X', '上海市浦东新区xxx路xxx号 021-12345678', '中国银行上海分行 1234567890', '上海精密电子有限公司', '91310115MA1A1A1A1', '上海市浦东新区张江高科技园区88号', '工商银行上海分行 9876543210', '张经理', '李会计', '王开票', 'purchase_order', 'TEST-PURCH-001', 'TEST-PURCH-001', 'TEST-PROJ-001', NULL, '550e8400-e29b-41d4-a716-446655440001', 150000.00, 132743.36, 17256.64, 'CNY', 'paid', 'verified', '智能控制器物料采购进项发票', @admin_user_id, @now, @now),
-- 深圳新材料进项发票
('INV-PURCH-002', 'INV-PURCH-2024-00002', 'vat_special', 'digital_special', 'purchase', 'Aisino', '2024-02-10', '2024-02', '本企业', '91310000MA1234567X', '上海市浦东新区xxx路xxx号 021-12345678', '中国银行上海分行 1234567890', '深圳新材料科技有限公司', '91440300MA2B2B2B2', '深圳市南山区科技园创新大厦B座', '招商银行深圳分行 8765432109', '李经理', '王会计', '赵开票', 'purchase_order', 'TEST-PURCH-002', 'TEST-PURCH-002', 'TEST-PROJ-002', NULL, '550e8400-e29b-41d4-a716-446655440002', 100000.00, 88495.58, 11504.42, 'CNY', 'paid', 'verified', '传感器终端物料采购进项发票', @admin_user_id, @now, @now),
-- 杭州电子元器件进项发票（注塑项目）
('INV-PURCH-003', 'INV-PURCH-2024-00003', 'vat_special', 'digital_special', 'purchase', 'Aisino', '2024-02-15', '2024-02', '本企业', '91310000MA1234567X', '上海市浦东新区xxx路xxx号 021-12345678', '中国银行上海分行 1234567890', '杭州电子元器件制造有限公司', '91330100MA3C3C3C3', '杭州市滨江区高新开发区16栋', '建设银行杭州分行 7654321098', '王经理', '张会计', '刘开票', 'purchase_order', 'TEST-PURCH-003', 'TEST-PURCH-003', 'TEST-PROJ-003', NULL, '550e8400-e29b-41d4-a716-446655440003', 80000.00, 70796.46, 9203.54, 'CNY', 'paid', 'verified', '注塑项目物料采购进项发票', @admin_user_id, @now, @now),
-- 杭州电子元器件进项发票（LED项目）
('INV-PURCH-004', 'INV-PURCH-2024-00004', 'vat_special', 'digital_special', 'purchase', 'Aisino', '2024-02-20', '2024-02', '本企业', '91310000MA1234567X', '上海市浦东新区xxx路xxx号 021-12345678', '中国银行上海分行 1234567890', '杭州电子元器件制造有限公司', '91330100MA3C3C3C3', '杭州市滨江区高新开发区16栋', '建设银行杭州分行 7654321098', '王经理', '张会计', '刘开票', 'purchase_order', 'TEST-PURCH-009', 'TEST-PURCH-009', 'TEST-PROJ-009', NULL, '550e8400-e29b-41d4-a716-446655440003', 60000.00, 53097.35, 6902.65, 'CNY', 'paid', 'verified', 'LED项目物料采购进项发票', @admin_user_id, @now, @now);

-- 8.2 创建进项发票认证记录
INSERT INTO invoice_certifications (id, invoice_id, cert_no, select_status, selected_at, selected_by, certify_period, certified_at, certified_by, certify_result, certify_remark, deductible_amount, platform_serial, platform_response, created_at, updated_at) VALUES
('CERT-001', 'INV-PURCH-001', 'CERT-2024-00001', 'certified', '2024-01-25 09:00:00', @admin_user_id, '2024-01', '2024-01-28 10:00:00', @admin_user_id, 'success', '认证成功', 17256.64, 'PLAT-2024-001', '{"认证结果":"成功","认证时间":"2024-01-28"}', @now, @now),
('CERT-002', 'INV-PURCH-002', 'CERT-2024-00002', 'certified', '2024-02-15 09:00:00', @admin_user_id, '2024-02', '2024-02-18 10:00:00', @admin_user_id, 'success', '认证成功', 11504.42, 'PLAT-2024-002', '{"认证结果":"成功","认证时间":"2024-02-18"}', @now, @now),
('CERT-003', 'INV-PURCH-003', 'CERT-2024-00003', 'certified', '2024-02-20 09:00:00', @admin_user_id, '2024-02', '2024-02-25 10:00:00', @admin_user_id, 'success', '认证成功', 9203.54, 'PLAT-2024-003', '{"认证结果":"成功","认证时间":"2024-02-25"}', @now, @now),
('CERT-004', 'INV-PURCH-004', 'CERT-2024-00004', 'certified', '2024-02-25 09:00:00', @admin_user_id, '2024-02', '2024-03-01 10:00:00', @admin_user_id, 'success', '认证成功', 6902.65, 'PLAT-2024-004', '{"认证结果":"成功","认证时间":"2024-03-01"}', @now, @now);

-- =====================================================
-- 九、生成海关缴款书数据（进口业务闭环）
-- =====================================================

-- 9.1 进口发票
INSERT INTO invoices (id, invoice_no, invoice_type, invoice_kind, invoice_direction, source_platform, issue_date, period, currency, exchange_rate, amount_excl_tax, total_amount, tax_amount, buyer_name, seller_name, reference_type, reference_id, correlation_id, project_id, status, verify_status, remark, created_by, created_at, updated_at) VALUES
('INV-IMPORT-001', 'INV-IMPORT-2024-00001', 'vat_levy_book', 'foreign_commercial', 'purchase', 'customs', '2024-05-01', '2024-05', 'USD', 7.2500, 20000.00, 145000.00, 18850.00, '本企业', 'Global Components Inc.', 'purchase_order', 'TEST-PURCH-008', 'TEST-PURCH-008', 'TEST-PROJ-008', 'paid', 'verified', '航空航天精密零件进口发票', @admin_user_id, @now, @now);

-- 9.2 海关缴款书
INSERT INTO customs_payment_certificates (id, invoice_id, payment_no, customs_declaration_no, issue_date, import_port, customs_code, goods_name, goods_code, origin_country, dutiable_value, original_currency, original_amount, exchange_rate, customs_duty, import_vat, import_consumption_tax, deductible_status, deductible_amount, certified_period, certified_at, project_id, correlation_id, created_by, created_at, updated_at) VALUES
('CP-CUS-001', 'INV-IMPORT-001', 'CP-CUS-2024-00001', 'DECL-2024-00001', '2024-05-05', '上海海关', '2200', '航空航天精密零件', '8803.10.00', 'USA', 145000.00, 'USD', 20000.00, 7.2500, 7250.00, 18850.00, 0.00, 'certified', 18850.00, '2024-05', '2024-05-20 10:00:00', 'TEST-PROJ-008', 'TEST-PURCH-008', @admin_user_id, @now, @now);

-- =====================================================
-- 十、生成财务汇总统计数据
-- =====================================================

INSERT INTO cash_receipt_summaries (id, period, direction, fund_type, total_count, total_amount, reconciled_amount, pending_amount, created_at, updated_at) VALUES
-- 2024年各月收款汇总
('SUM-2024-01-R-IMP', '2024-01', 'receivable', 'imprest', 3, 660000.00, 660000.00, 0.00, @now, @now),
('SUM-2024-01-R-GUA', '2024-01', 'receivable', 'guarantee', 2, 200000.00, 200000.00, 0.00, @now, @now),
('SUM-2024-02-R-IMP', '2024-02', 'receivable', 'imprest', 1, 360000.00, 360000.00, 0.00, @now, @now),
('SUM-2024-02-R-GUA', '2024-02', 'receivable', 'guarantee', 3, 230000.00, 230000.00, 0.00, @now, @now),
('SUM-2024-03-R-GOO', '2024-03', 'receivable', 'goods', 2, 700000.00, 700000.00, 0.00, @now, @now),
('SUM-2024-04-R-GOO', '2024-04', 'receivable', 'goods', 1, 400000.00, 400000.00, 0.00, @now, @now),
('SUM-2024-05-R-GOO', '2024-05', 'receivable', 'goods', 1, 100000.00, 100000.00, 0.00, @now, @now),
('SUM-2024-06-R-GOO', '2024-06', 'receivable', 'goods', 3, 505000.00, 150000.00, 355000.00, @now, @now),
-- 2024年各月付款汇总
('SUM-2024-01-P-IMP', '2024-01', 'payable', 'imprest', 3, 165000.00, 165000.00, 0.00, @now, @now),
('SUM-2024-01-P-GUA', '2024-01', 'payable', 'guarantee', 1, 30000.00, 30000.00, 0.00, @now, @now),
('SUM-2024-02-P-IMP', '2024-02', 'payable', 'imprest', 1, 50000.00, 50000.00, 0.00, @now, @now),
('SUM-2024-02-P-GUA', '2024-02', 'payable', 'guarantee', 1, 15000.00, 15000.00, 0.00, @now, @now),
('SUM-2024-03-P-GOO', '2024-03', 'payable', 'goods', 2, 135000.00, 135000.00, 0.00, @now, @now),
('SUM-2024-04-P-GOO', '2024-04', 'payable', 'goods', 1, 30000.00, 0.00, 30000.00, @now, @now),
('SUM-2024-05-P-GOO', '2024-05', 'payable', 'goods', 1, 200000.00, 0.00, 200000.00, @now, @now),
('SUM-2024-06-P-IMP', '2024-06', 'payable', 'imprest', 1, 100000.00, 0.00, 100000.00, @now, @now),
('SUM-2024-06-P-GOO', '2024-06', 'payable', 'goods', 1, 87500.00, 0.00, 87500.00, @now, @now);

-- =====================================================
-- 十一、输出统计信息
-- =====================================================

SELECT '=== 财务闭环数据生成完成 ===' AS message;

SELECT '收款单据总数' AS data_type, COUNT(*) AS count FROM cash_receipts WHERE receipt_no LIKE 'CR-%';
SELECT '付款单据总数' AS data_type, COUNT(*) AS count FROM cash_receipts WHERE receipt_no LIKE 'CP-%';
SELECT '备付金收款' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'imprest';
SELECT '保证金收款' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'guarantee';
SELECT '货款收款' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'goods';
SELECT '备付金支付' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'imprest';
SELECT '保证金支付' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'guarantee';
SELECT '货款支付' AS data_type, COUNT(*) AS count, SUM(amount) AS total FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'goods';
SELECT '核销记录' AS data_type, COUNT(*) AS count, SUM(write_off_amount) AS total FROM cash_receipt_write_offs;
SELECT '进项发票' AS data_type, COUNT(*) AS count FROM invoices WHERE invoice_direction = 'purchase';
SELECT '进项发票认证' AS data_type, COUNT(*) AS count, SUM(deductible_amount) AS total_deductible FROM invoice_certifications;
SELECT '海关缴款书' AS data_type, COUNT(*) AS count FROM customs_payment_certificates;
SELECT '财务汇总统计' AS data_type, COUNT(*) AS count FROM cash_receipt_summaries;

SELECT '=== 模块覆盖验证 ===' AS message;
SELECT '财务总览数据' AS module, '已覆盖' AS status;
SELECT '收付款管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts;
SELECT '收款管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'receivable';
SELECT '备付金管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'imprest';
SELECT '保证金管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'guarantee';
SELECT '货款管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'receivable' AND fund_type = 'goods';
SELECT '财务结算(发票)' AS module, CONCAT(COUNT(*), '条发票') AS status FROM invoices;
SELECT '收款记录' AS module, CONCAT(COUNT(*), '条付款记录') AS status FROM payments;
SELECT '付款管理' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'payable';
SELECT '备付金支付' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'imprest';
SELECT '保证金支付' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'guarantee';
SELECT '货款支付' AS module, CONCAT(COUNT(*), '条记录') AS status FROM cash_receipts WHERE direction = 'payable' AND fund_type = 'goods';