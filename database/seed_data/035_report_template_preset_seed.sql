-- =============================================================================
-- 报告模板预置种子(报告模板画廊参考样例)
-- 适用场景:
--   1. 无法执行 `go run ./cmd/migrate up` 的环境(纯 SQL 部署)
--   2. CI 数据库已经初始化但缺失报告模板时手动补充
-- 幂等性: 通过 template_code 唯一索引实现 INSERT IGNORE,重复执行安全。
-- 与 cmd/migrate/main.go 中 ensureReportTemplates 功能等价,二者择一即可。
-- =============================================================================

-- -----------------------------------------------------------------------------
-- QR-DEFAULT 标准质检报告
-- 关联实体: quality_report
-- 适用: IQC / IPQC / FQC / OQC 全类型
-- 变量: InspectionNo, InspectionType, InspectionTypeName, TemplateName,
--       Result, ResultCode, DefectCount, InspectionDate, Inspector, LotNo,
--       MaterialCode, MaterialName, ProductCode, ProductName, ContractNo,
--       ProjectName, Status, Remark, GeneratedAt, Measurements
-- -----------------------------------------------------------------------------
INSERT IGNORE INTO custom_templates (
  id, template_code, template_name, description, entity_type, category, tags,
  template_type, content, version, is_default, status,
  last_published_at, last_published_by, created_by
) VALUES (
  'tQR-DEFAULT0000000',
  'QR-DEFAULT',
  '标准质检报告',
  '标准质量检验报告模板，支持测量数据表格、缺陷统计、合格/不合格状态徽章，适用于 IQC/IPQC/FQC/OQC 全部检验类型。',
  'quality_report',
  'report',
  '质检,内置,标准,IQC,IPQC,FQC,OQC',
  'html',
  '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title><style>*,*::before,*::after{box-sizing:border-box}body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;line-height:1.6;font-size:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}.page{max-width:880px;margin:0 auto;background:#fff;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}.header{padding:28px 32px 20px;border-bottom:3px solid #165DFF;background:linear-gradient(135deg,#165DFF08 0%,transparent 60%)}.brand h1{margin:0;font-size:22px;font-weight:700;color:#165DFF}.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}.badge{display:inline-block;padding:4px 12px;border-radius:20px;font-size:12px;font-weight:600}.badge.pass{background:#e8ffea;color:#00B42A}.badge.fail{background:#ffece8;color:#F53F3F}.badge.pending{background:#fff7e8;color:#FF7D00}.badge.info{background:#e8f3ff;color:#165DFF}.content{padding:24px 32px 32px}.section{margin-bottom:24px}.section-title{margin:0 0 12px;font-size:15px;font-weight:600;padding-left:10px;border-left:3px solid #165DFF}.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.meta-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px}.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}.meta-item .value{font-size:14px;font-weight:500;word-break:break-all}.data-table{width:100%;border-collapse:collapse;font-size:13px}.data-table th,.data-table td{border:1px solid #e5e6eb;padding:10px 12px;text-align:left}.data-table th{background:#f2f3f5;font-weight:600;color:#4e5969}.data-table tbody tr:nth-child(even){background:#fafafa}.data-table .num{text-align:right}.remark{background:#fffbe6;border:1px solid #ffe58f;border-radius:8px;padding:12px 14px;font-size:13px}.footer{padding:16px 32px;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}@media print{body{background:#fff;padding:0}.page{box-shadow:none;border-radius:0;max-width:none}}</style></head><body><div class="page"><div class="header"><div class="brand"><div><h1>质量检验报告</h1><p class="doc-id">单号 {{.InspectionNo}} · 类型 {{.InspectionType}}</p></div><span class="badge {{.ResultCode}}">{{.Result}}</span></div></div><div class="content"><div class="section"><div class="meta"><div class="meta-item"><div class="label">检验模板</div><div class="value">{{.TemplateName}}</div></div><div class="meta-item"><div class="label">检验日期</div><div class="value">{{.InspectionDate}}</div></div><div class="meta-item"><div class="label">缺陷数</div><div class="value">{{.DefectCount}}</div></div></div></div><h3 class="section-title">测量数据</h3><table class="data-table"><thead><tr><th>项目</th><th>数值</th></tr></thead><tbody>{{range $k, $v := .Measurements}}<tr><td>{{$k}}</td><td>{{$v}}</td></tr>{{end}}</tbody></table>{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>',
  1, 1, 'active',
  NOW(), '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'
);

-- -----------------------------------------------------------------------------
-- PO-DEFAULT 标准采购订单报告
-- 关联实体: purchase_order
-- 变量: OrderNo, SupplierCode, SupplierName, ContactName, ContactPhone,
--       Currency, TotalAmount, TaxAmount, OrderDate, DeliveryDate,
--       PaymentTerm, ShippingAddress, Status, Remark, GeneratedAt, Items[]
-- -----------------------------------------------------------------------------
INSERT IGNORE INTO custom_templates (
  id, template_code, template_name, description, entity_type, category, tags,
  template_type, content, version, is_default, status,
  last_published_at, last_published_by, created_by
) VALUES (
  'tPO-DEFAULT0000000',
  'PO-DEFAULT',
  '标准采购报告',
  '标准采购订单报告模板，包含订单基本信息、明细清单、合计金额，适用于采购下单后的存档与发送。',
  'purchase_order',
  'report',
  '采购,内置,标准,订单',
  'html',
  '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.OrderNo}} 采购单</title><style>*,*::before,*::after{box-sizing:border-box}body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;line-height:1.6;font-size:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}.page{max-width:880px;margin:0 auto;background:#fff;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}.header{padding:28px 32px 20px;border-bottom:3px solid #00B42A;background:linear-gradient(135deg,#00B42A08 0%,transparent 60%)}.brand h1{margin:0;font-size:22px;font-weight:700;color:#00B42A}.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}.badge{display:inline-block;padding:4px 12px;border-radius:20px;font-size:12px;font-weight:600}.badge.info{background:#e8ffea;color:#00B42A}.content{padding:24px 32px 32px}.section{margin-bottom:24px}.section-title{margin:0 0 12px;font-size:15px;font-weight:600;padding-left:10px;border-left:3px solid #00B42A}.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.meta-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px}.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}.meta-item .value{font-size:14px;font-weight:500;word-break:break-all}.data-table{width:100%;border-collapse:collapse;font-size:13px}.data-table th,.data-table td{border:1px solid #e5e6eb;padding:10px 12px;text-align:left}.data-table th{background:#f2f3f5;font-weight:600;color:#4e5969}.data-table tbody tr:nth-child(even){background:#fafafa}.data-table .num{text-align:right}.remark{background:#fffbe6;border:1px solid #ffe58f;border-radius:8px;padding:12px 14px;font-size:13px}.footer{padding:16px 32px;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}@media print{body{background:#fff;padding:0}.page{box-shadow:none;border-radius:0;max-width:none}}</style></head><body><div class="page"><div class="header"><div class="brand"><div><h1>采购订单</h1><p class="doc-id">单号 {{.OrderNo}} · 供应商 {{.SupplierName}}</p></div><span class="badge info">{{.Status}}</span></div></div><div class="content"><div class="section"><div class="meta"><div class="meta-item"><div class="label">订单日期</div><div class="value">{{.OrderDate}}</div></div><div class="meta-item"><div class="label">币种</div><div class="value">{{.Currency}}</div></div></div></div><h3 class="section-title">明细清单</h3><table class="data-table"><thead><tr><th>物料编码</th><th>物料名称</th><th class="num">数量</th><th class="num">单价</th><th class="num">金额</th><th>批次</th></tr></thead><tbody>{{range .Items}}<tr><td>{{.MaterialCode}}</td><td>{{.MaterialName}}</td><td class="num">{{.Quantity}}</td><td class="num">{{.UnitPrice}}</td><td class="num">{{.Amount}}</td><td>{{.LotNo}}</td></tr>{{end}}</tbody><tfoot><tr><td colspan="4" style="text-align:right">合计</td><td class="num">{{.Currency}} {{.TotalAmount}}</td><td></td></tr></tfoot></table>{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>',
  1, 1, 'active',
  NOW(), '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'
);

-- -----------------------------------------------------------------------------
-- SH-DEFAULT 标准物流发货单
-- 关联实体: shipment
-- 变量: ShipmentNo, Carrier, CarrierCode, TrackingNo, CustomerName,
--       CustomerCode, CustomerAddress, ContactPerson, Status, StatusCode,
--       ShippingDate, EstimatedDeliveryDate, SalesOrderNo, GoodsValue,
--       Weight, Volume, Remark, GeneratedAt, Tracks[]
-- -----------------------------------------------------------------------------
INSERT IGNORE INTO custom_templates (
  id, template_code, template_name, description, entity_type, category, tags,
  template_type, content, version, is_default, status,
  last_published_at, last_published_by, created_by
) VALUES (
  'tSH-DEFAULT0000000',
  'SH-DEFAULT',
  '标准发货报告',
  '标准物流发货单报告模板，含承运商、运单号、客户信息及物流轨迹时间线，适用于发运环节客户告知。',
  'shipment',
  'report',
  '物流,内置,标准,发货,轨迹',
  'html',
  '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.ShipmentNo}} 发货单</title><style>*,*::before,*::after{box-sizing:border-box}body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;line-height:1.6;font-size:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}.page{max-width:880px;margin:0 auto;background:#fff;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}.header{padding:28px 32px 20px;border-bottom:3px solid #722ED1;background:linear-gradient(135deg,#722ED108 0%,transparent 60%)}.brand h1{margin:0;font-size:22px;font-weight:700;color:#722ED1}.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}.badge{display:inline-block;padding:4px 12px;border-radius:20px;font-size:12px;font-weight:600}.badge.info{background:#f4eafe;color:#722ED1}.content{padding:24px 32px 32px}.section{margin-bottom:24px}.section-title{margin:0 0 12px;font-size:15px;font-weight:600;padding-left:10px;border-left:3px solid #722ED1}.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.meta-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px}.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}.meta-item .value{font-size:14px;font-weight:500;word-break:break-all}.timeline{list-style:none;margin:0;padding:0}.timeline li{position:relative;padding:0 0 16px 20px;border-left:2px solid #e5e6eb}.timeline li:last-child{border-left-color:transparent}.timeline li::before{content:"";position:absolute;left:-5px;top:4px;width:8px;height:8px;border-radius:50%;background:#722ED1}.timeline .time{font-size:12px;color:#86909c}.footer{padding:16px 32px;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}@media print{body{background:#fff;padding:0}.page{box-shadow:none;border-radius:0;max-width:none}}</style></head><body><div class="page"><div class="header"><div class="brand"><div><h1>物流发货单</h1><p class="doc-id">单号 {{.ShipmentNo}}</p></div><span class="badge info">{{.Status}}</span></div></div><div class="content"><div class="section"><div class="meta"><div class="meta-item"><div class="label">承运商</div><div class="value">{{.Carrier}}</div></div><div class="meta-item"><div class="label">运单号</div><div class="value">{{.TrackingNo}}</div></div><div class="meta-item"><div class="label">客户</div><div class="value">{{.CustomerName}}</div></div><div class="meta-item"><div class="label">发货日期</div><div class="value">{{.ShippingDate}}</div></div></div></div><h3 class="section-title">物流轨迹</h3><ul class="timeline">{{range .Tracks}}<li><div class="time">{{.Time}}</div><div>{{.Status}}{{if .Location}} · {{.Location}}{{end}}</div></li>{{end}}</ul></div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>',
  1, 1, 'active',
  NOW(), '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'
);

-- -----------------------------------------------------------------------------
-- AC-DEFAULT 标准现场验收报告
-- 关联实体: acceptance_report
-- 变量: DocNo, AcceptanceType, AcceptanceDate, Acceptor, AcceptorDepartment,
--       EquipmentNo, EquipmentName, SupplierName, InstallationDate,
--       PassedItems, FailedItems, Status, Remark, GeneratedAt,
--       AcceptanceCriteria[], Measurements
-- -----------------------------------------------------------------------------
INSERT IGNORE INTO custom_templates (
  id, template_code, template_name, description, entity_type, category, tags,
  template_type, content, version, is_default, status,
  last_published_at, last_published_by, created_by
) VALUES (
  'tAC-DEFAULT0000000',
  'AC-DEFAULT',
  '标准验收报告',
  '标准现场验收报告模板，含验收项明细、合格/不合格统计、设备信息，适用于到货、安装、调试等阶段验收。',
  'acceptance_report',
  'report',
  '验收,内置,标准,设备,现场',
  'html',
  '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.DocNo}} 验收报告</title><style>*,*::before,*::after{box-sizing:border-box}body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#f2f3f5;line-height:1.6;font-size:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}.page{max-width:880px;margin:0 auto;background:#fff;border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}.header{padding:28px 32px 20px;border-bottom:3px solid #0FC6C2;background:linear-gradient(135deg,#0FC6C208 0%,transparent 60%)}.brand h1{margin:0;font-size:22px;font-weight:700;color:#0FC6C2}.brand .doc-id{margin:6px 0 0;font-size:13px;color:#4e5969}.badge{display:inline-block;padding:4px 12px;border-radius:20px;font-size:12px;font-weight:600}.badge.info{background:#e6fbf9;color:#0FC6C2}.content{padding:24px 32px 32px}.section{margin-bottom:24px}.section-title{margin:0 0 12px;font-size:15px;font-weight:600;padding-left:10px;border-left:3px solid #0FC6C2}.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.meta-item{background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px}.meta-item .label{font-size:12px;color:#86909c;margin-bottom:4px}.meta-item .value{font-size:14px;font-weight:500;word-break:break-all}.data-table{width:100%;border-collapse:collapse;font-size:13px}.data-table th,.data-table td{border:1px solid #e5e6eb;padding:10px 12px;text-align:left}.data-table th{background:#f2f3f5;font-weight:600;color:#4e5969}.data-table tbody tr:nth-child(even){background:#fafafa}.remark{background:#fffbe6;border:1px solid #ffe58f;border-radius:8px;padding:12px 14px;font-size:13px}.footer{padding:16px 32px;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}@media print{body{background:#fff;padding:0}.page{box-shadow:none;border-radius:0;max-width:none}}</style></head><body><div class="page"><div class="header"><div class="brand"><div><h1>验收报告</h1><p class="doc-id">单号 {{.DocNo}}</p></div><span class="badge info">{{.Status}}</span></div></div><div class="content"><div class="section"><div class="meta"><div class="meta-item"><div class="label">状态</div><div class="value">{{.Status}}</div></div></div></div>{{if .Remark}}<div class="section"><h3 class="section-title">备注</h3><div class="remark">{{.Remark}}</div></div>{{end}}</div><div class="footer"><span>智造全链路管控系统</span><span>生成时间：{{.GeneratedAt}}</span></div></div></body></html>',
  1, 1, 'active',
  NOW(), '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'
);

-- -----------------------------------------------------------------------------
-- 可选:扩展更多预设主题样例(蓝商务/绿质检/橙警示/紫高端/暗色科技)
-- 以下 5 个主题是 CustomTemplateListView 主题色样例,用于"模板画廊"展示。
-- 取消下方注释可启用;启用后会出现在"系统预设"筛选下。
-- -----------------------------------------------------------------------------
-- INSERT IGNORE INTO custom_templates (...) VALUES (... 'RPT-THEME-BLUE',  '蓝商务主题报告',  'custom', '蓝商务,主题' ...);
-- INSERT IGNORE INTO custom_templates (...) VALUES (... 'RPT-THEME-GREEN', '绿质检主题报告',  'custom', '绿质检,主题' ...);
-- INSERT IGNORE INTO custom_templates (...) VALUES (... 'RPT-THEME-ORANGE','橙警示主题报告',  'custom', '橙警示,主题' ...);
-- INSERT IGNORE INTO custom_templates (...) VALUES (... 'RPT-THEME-PURPLE','紫高端主题报告',  'custom', '紫高端,主题' ...);
-- INSERT IGNORE INTO custom_templates (...) VALUES (... 'RPT-THEME-DARK',  '暗色科技主题报告','custom', '暗色,主题' ...);
