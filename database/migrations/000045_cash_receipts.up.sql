-- 000045: 收付款单据表（符合《企业会计准则》资金核算规范）
-- 业务背景：
--   1. 同一单位既存在收款（应收/预收）也存在付款（应付/预付）
--   2. 资金性质分为：备付金 / 保证金 / 货款（主营业务收入/成本）
--   3. 支持制单 → 审核 → 记账 → 核销的标准财务内控流程
--
-- 字段设计遵循：
--   - 借贷方向（direction）：receivable = 收款 / payable = 付款
--   - 资金性质（fund_type）：imprest = 备付金 / guarantee = 保证金 / goods = 货款
--   - 状态机：draft(制单) → submitted(提交) → approved(审核通过) → posted(已记账) → reconciled(已核销)
--   - 会计要素：借方科目 / 贷方科目 / 凭证号 / 辅助核算（部门、项目、客户、供应商）

CREATE TABLE IF NOT EXISTS cash_receipts (
  id                VARCHAR(20)  NOT NULL PRIMARY KEY COMMENT '单据ID',
  receipt_no        VARCHAR(50)  NOT NULL COMMENT '单据编号（收/付字第X号）',
  direction         VARCHAR(15)  NOT NULL COMMENT '方向：receivable=收款 / payable=付款',
  fund_type         VARCHAR(20)  NOT NULL COMMENT '资金性质：imprest=备付金 / guarantee=保证金 / goods=货款',

  -- 往来单位
  counterparty_id   VARCHAR(20)  NULL COMMENT '往来单位ID（客户/供应商/其他）',
  counterparty_name VARCHAR(200) NOT NULL COMMENT '往来单位名称（冗余，便于查询）',
  counterparty_type VARCHAR(20)  NULL COMMENT '往来单位类型：customer / supplier / other',

  -- 金额与币种
  amount            DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '金额',
  currency          VARCHAR(3)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
  exchange_rate     DECIMAL(18,8) NULL COMMENT '汇率（外币时使用）',
  amount_base       DECIMAL(15,2) NULL COMMENT '本位币金额',

  -- 结算方式
  payment_method    VARCHAR(30)  NOT NULL DEFAULT 'bank_transfer' COMMENT '结算方式：bank_transfer=银行转账 / cash=现金 / check=支票 / letter_of_credit=信用证 / other=其他',
  bank_account      VARCHAR(50)  NULL COMMENT '本方银行账号',
  counter_bank_account VARCHAR(50) NULL COMMENT '对方银行账号',
  transaction_no    VARCHAR(100) NULL COMMENT '银行流水号/交易号',
  receipt_date      DATE         NOT NULL COMMENT '收/付款日期（业务发生日）',

  -- 核算要素
  debit_account     VARCHAR(30)  NULL COMMENT '借方科目编码（符合企业会计准则科目表）',
  credit_account    VARCHAR(30)  NULL COMMENT '贷方科目编码',
  voucher_no        VARCHAR(50)  NULL COMMENT '记账凭证号',
  posted_at         DATETIME     NULL COMMENT '记账时间',

  -- 辅助核算
  department_id     VARCHAR(20)  NULL COMMENT '部门ID',
  project_id        VARCHAR(20)  NULL COMMENT '项目ID',
  batch_id          VARCHAR(20)  NULL COMMENT '批次ID',
  correlation_id    VARCHAR(36)  NULL COMMENT '关联ID（跨系统追踪用）',

  -- 关联单据
  reference_type    VARCHAR(30)  NULL COMMENT '关联单据类型：invoice / contract / purchase_order / sales_order / customs',
  reference_id      VARCHAR(20)  NULL COMMENT '关联单据ID',

  -- 审批流
  status            VARCHAR(20)  NOT NULL DEFAULT 'draft' COMMENT '状态：draft=草稿 / submitted=已提交 / approved=已审核 / rejected=已驳回 / posted=已记账 / reconciled=已核销 / void=已作废',
  approver_id       VARCHAR(36)  NULL COMMENT '审核人ID',
  approved_at       DATETIME     NULL COMMENT '审核时间',
  approval_remark   VARCHAR(500) NULL COMMENT '审核意见',

  -- 摘要
  summary           VARCHAR(200) NULL COMMENT '摘要',
  remark            VARCHAR(500) NULL COMMENT '备注',

  -- 附件
  attachment_url    VARCHAR(500) NULL COMMENT '附件URL（银行回单等原始凭证）',

  -- 审计
  created_by        VARCHAR(36)  NULL COMMENT '制单人',
  created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  voided_at         DATETIME     NULL COMMENT '作废时间',
  voided_by         VARCHAR(36)  NULL COMMENT '作废人',

  UNIQUE KEY uk_receipt_no (receipt_no),
  INDEX idx_direction_fund (direction, fund_type),
  INDEX idx_status (status),
  INDEX idx_receipt_date (receipt_date),
  INDEX idx_counterparty (counterparty_id),
  INDEX idx_project (project_id),
  INDEX idx_correlation (correlation_id),
  INDEX idx_reference (reference_type, reference_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='收付款单据（资金核算）';


-- 收付款核销表（用于部分收/付款场景：一张应收/应付可分多次收/付）
CREATE TABLE IF NOT EXISTS cash_receipt_write_offs (
  id                VARCHAR(20)  NOT NULL PRIMARY KEY COMMENT '核销记录ID',
  receipt_id        VARCHAR(20)  NOT NULL COMMENT '收付款单据ID',
  invoice_id        VARCHAR(20)  NULL COMMENT '关联发票ID（可空）',
  reference_type    VARCHAR(30)  NULL COMMENT '被核销单据类型',
  reference_id      VARCHAR(20)  NULL COMMENT '被核销单据ID',
  write_off_amount  DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '本次核销金额',
  write_off_date    DATE         NOT NULL COMMENT '核销日期',
  remark            VARCHAR(500) NULL COMMENT '核销备注',
  created_by        VARCHAR(36)  NULL COMMENT '操作人',
  created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

  INDEX idx_receipt (receipt_id),
  INDEX idx_reference (reference_type, reference_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='收付款核销记录';


-- 资金汇总统计表（按方向+资金性质+期间聚合，用于报表）
CREATE TABLE IF NOT EXISTS cash_receipt_summaries (
  id                VARCHAR(20)  NOT NULL PRIMARY KEY COMMENT '汇总ID',
  period            VARCHAR(7)   NOT NULL COMMENT '会计期间 YYYY-MM',
  direction         VARCHAR(15)  NOT NULL COMMENT '方向：receivable / payable',
  fund_type         VARCHAR(20)  NOT NULL COMMENT '资金性质：imprest / guarantee / goods',
  total_count       INT          NOT NULL DEFAULT 0 COMMENT '单据数量',
  total_amount      DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '总金额',
  reconciled_amount DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '已核销金额',
  pending_amount    DECIMAL(15,2) NOT NULL DEFAULT 0 COMMENT '未核销金额',
  created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  UNIQUE KEY uk_period_direction_fund (period, direction, fund_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='资金汇总统计（按期间+方向+资金性质）';
