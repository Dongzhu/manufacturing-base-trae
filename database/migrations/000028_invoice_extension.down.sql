-- 回滚发票模块扩展：与 000028_invoice_extension.up.sql 对应

-- 1. 删除 invoices 表新增索引
DROP INDEX IF EXISTS idx_invoices_verify_status ON invoices;
DROP INDEX IF EXISTS idx_invoices_source ON invoices;
DROP INDEX IF EXISTS idx_invoices_is_red ON invoices;
DROP INDEX IF EXISTS idx_invoices_period ON invoices;
DROP INDEX IF EXISTS idx_invoices_kind ON invoices;
DROP INDEX IF EXISTS idx_invoices_direction ON invoices;

-- 2. 删除附件表
DROP TABLE IF EXISTS invoice_attachments;

-- 3. 删除验真记录表
DROP TABLE IF EXISTS invoice_verifications;

-- 4. 删除红字信息表
DROP TABLE IF EXISTS invoice_red_letters;

-- 5. 删除明细行表
DROP TABLE IF EXISTS invoice_items;

-- 6. 回退 invoices 表新增字段
ALTER TABLE invoices
    DROP COLUMN IF EXISTS verify_at,
    DROP COLUMN IF EXISTS verify_status,
    DROP COLUMN IF EXISTS is_red,
    DROP COLUMN IF EXISTS original_invoice_id,
    DROP COLUMN IF EXISTS red_letter_no,
    DROP COLUMN IF EXISTS source_id,
    DROP COLUMN IF EXISTS source_type,
    DROP COLUMN IF EXISTS drawer,
    DROP COLUMN IF EXISTS reviewer,
    DROP COLUMN IF EXISTS payee,
    DROP COLUMN IF EXISTS seller_bank_account,
    DROP COLUMN IF EXISTS seller_address_phone,
    DROP COLUMN IF EXISTS seller_tax_no,
    DROP COLUMN IF EXISTS seller_name,
    DROP COLUMN IF EXISTS buyer_bank_account,
    DROP COLUMN IF EXISTS buyer_address_phone,
    DROP COLUMN IF EXISTS buyer_tax_no,
    DROP COLUMN IF EXISTS buyer_name,
    DROP COLUMN IF EXISTS amount_excl_tax,
    DROP COLUMN IF EXISTS exchange_rate,
    DROP COLUMN IF EXISTS period,
    DROP COLUMN IF EXISTS source_platform,
    DROP COLUMN IF EXISTS invoice_direction,
    DROP COLUMN IF EXISTS invoice_kind,
    DROP COLUMN IF EXISTS invoice_code;
