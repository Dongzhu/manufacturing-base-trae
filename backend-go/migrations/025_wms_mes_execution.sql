-- =====================================================
-- WMS/MES 生产执行系统 数据库迁移脚本
-- 版本: v1.0
-- 日期: 2026-07-14
-- 说明: 适配器核心表 + 生产执行核心表
-- =====================================================

-- 1. 行业适配模板表
CREATE TABLE IF NOT EXISTS industry_templates (
  id VARCHAR(36) PRIMARY KEY,
  template_code VARCHAR(50) NOT NULL UNIQUE COMMENT '行业模板编码',
  template_name VARCHAR(100) NOT NULL COMMENT '模板名称',
  industry_category VARCHAR(50) NOT NULL COMMENT '行业大类',
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  description TEXT,
  is_active TINYINT(1) DEFAULT 1,
  config JSON COMMENT '模板配置(工序/字段/规则等)',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='行业适配模板';

-- 2. 企业适配器配置表
CREATE TABLE IF NOT EXISTS enterprise_adapters (
  id VARCHAR(36) PRIMARY KEY,
  enterprise_id VARCHAR(36) NOT NULL COMMENT '企业ID',
  adapter_code VARCHAR(50) NOT NULL UNIQUE COMMENT '适配器编码',
  adapter_name VARCHAR(100) NOT NULL,
  based_on_industry_template VARCHAR(50) COMMENT '基于哪个行业模板',
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  status VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT 'draft/active/deprecated',
  description TEXT,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  activated_at DATETIME,
  UNIQUE KEY uk_enterprise (enterprise_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='企业适配器配置';

-- 3. 工序定义表(行业模板预置+企业自定义)
CREATE TABLE IF NOT EXISTS adapter_operations (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL COMMENT '适配器ID',
  adapter_type VARCHAR(20) NOT NULL COMMENT 'industry/enterprise',
  operation_code VARCHAR(30) NOT NULL COMMENT '工序编码',
  operation_name VARCHAR(100) NOT NULL COMMENT '工序名称',
  operation_type VARCHAR(30) NOT NULL COMMENT 'process/assembly/test/inspection/packaging/aging/other',
  parent_operation_code VARCHAR(30) COMMENT '父工序',
  sequence_no INT NOT NULL COMMENT '工序顺序号',
  is_parallel TINYINT(1) DEFAULT 0 COMMENT '是否可并行',
  is_required TINYINT(1) DEFAULT 1 COMMENT '是否必过工序',
  is_key_point TINYINT(1) DEFAULT 0 COMMENT '是否关键工序',
  standard_cycle_time DECIMAL(10,2) COMMENT '标准工时(秒)',
  workstation_pattern VARCHAR(100) COMMENT '工位编码规则',
  scan_config JSON COMMENT '扫码配置',
  input_fields JSON COMMENT '录入字段配置',
  output_config JSON COMMENT '产出配置',
  quality_check_config JSON COMMENT '质检配置',
  defect_handling VARCHAR(30) DEFAULT 'lock' COMMENT '不良处理: lock/continue/rework/scrap',
  allowed_next_operations JSON COMMENT '允许流转到的下工序',
  required_previous_operations JSON COMMENT '必须完成的前序工序',
  sop_url VARCHAR(500) COMMENT '作业指导书URL',
  is_active TINYINT(1) DEFAULT 1,
  custom_config JSON COMMENT '自定义配置',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_adapter_op (adapter_id, adapter_type, operation_code),
  INDEX idx_sequence (adapter_id, sequence_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-工序定义';

-- 4. 产线主数据表
CREATE TABLE IF NOT EXISTS production_lines (
  id VARCHAR(36) PRIMARY KEY,
  line_code VARCHAR(30) NOT NULL UNIQUE COMMENT '产线编码',
  line_name VARCHAR(100) NOT NULL COMMENT '产线名称',
  line_type VARCHAR(30) COMMENT '产线类型: smt/assembly/packing/mixed',
  workshop VARCHAR(100) COMMENT '车间',
  capacity_per_hour INT DEFAULT 0 COMMENT '每小时产能',
  shift_count INT DEFAULT 1 COMMENT '班次数量',
  status VARCHAR(20) DEFAULT 'active' COMMENT 'active/maintenance/inactive',
  responsible_id VARCHAR(36) COMMENT '负责人ID',
  remark VARCHAR(500),
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME,
  INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='产线主数据';

-- 5. 工位主数据表
CREATE TABLE IF NOT EXISTS workstations (
  id VARCHAR(36) PRIMARY KEY,
  station_code VARCHAR(30) NOT NULL UNIQUE COMMENT '工位编码',
  station_name VARCHAR(100) NOT NULL COMMENT '工位名称',
  line_id VARCHAR(36) NOT NULL COMMENT '所属产线ID',
  line_code VARCHAR(30) NOT NULL COMMENT '产线编码',
  operation_code VARCHAR(30) COMMENT '关联工序编码',
  sequence_no INT COMMENT '顺序号',
  station_type VARCHAR(30) COMMENT '工位类型: process/test/inspection/packing',
  equipment_id VARCHAR(50) COMMENT '设备ID',
  ip_address VARCHAR(50) COMMENT '工位IP地址',
  status VARCHAR(20) DEFAULT 'active' COMMENT 'active/maintenance/inactive',
  remark VARCHAR(500),
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME,
  INDEX idx_line (line_code),
  INDEX idx_operation (operation_code),
  INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工位主数据';

-- 6. SN序列号主表
CREATE TABLE IF NOT EXISTS serial_numbers (
  id VARCHAR(36) PRIMARY KEY,
  sn_no VARCHAR(100) NOT NULL UNIQUE COMMENT '序列号',
  sn_rule VARCHAR(50) NOT NULL COMMENT 'SN规则编码',
  product_id VARCHAR(36) NOT NULL COMMENT '产品ID',
  product_code VARCHAR(50) NOT NULL COMMENT '产品编码',
  product_name VARCHAR(200) COMMENT '产品名称',
  bom_id VARCHAR(36) COMMENT 'BOM ID',
  production_order_id VARCHAR(36) COMMENT '生产工单ID',
  production_order_no VARCHAR(50) COMMENT '工单号',
  batch_id VARCHAR(36) COMMENT '批次ID',
  batch_no VARCHAR(50) COMMENT '批次号',
  project_id VARCHAR(36) COMMENT '项目ID',
  project_code VARCHAR(50) COMMENT '项目编码',
  customer_id VARCHAR(36) COMMENT '客户ID',
  current_status VARCHAR(30) NOT NULL DEFAULT 'created' COMMENT 'created/in_production/testing/rework/packaged/warehoused/shipped/delivered/scrapped',
  current_operation_seq INT COMMENT '当前工序序号',
  current_operation_code VARCHAR(30) COMMENT '当前工序编码',
  current_workstation VARCHAR(50) COMMENT '当前工位',
  line_code VARCHAR(30) COMMENT '当前产线',
  parent_sn VARCHAR(100) COMMENT '父级SN',
  child_sns JSON COMMENT '子SN列表',
  shipment_id VARCHAR(36) COMMENT '发货单ID',
  shipment_no VARCHAR(50) COMMENT '发货单号',
  manufacturing_date DATETIME COMMENT '生产日期',
  first_pass_yield TINYINT(1) DEFAULT 1 COMMENT '是否一次通过',
  rework_count INT DEFAULT 0 COMMENT '返修次数',
  test_data JSON COMMENT '测试数据汇总',
  custom_fields JSON COMMENT '自定义字段',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME,
  INDEX idx_sn_product (product_id),
  INDEX idx_sn_product_code (product_code),
  INDEX idx_sn_order (production_order_id),
  INDEX idx_sn_order_no (production_order_no),
  INDEX idx_sn_batch (batch_id),
  INDEX idx_sn_batch_no (batch_no),
  INDEX idx_sn_project (project_id),
  INDEX idx_sn_status (current_status),
  INDEX idx_sn_current_op (current_operation_seq, current_operation_code),
  INDEX idx_sn_parent (parent_sn)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='产品序列号主表';

-- 7. SN过站记录表
CREATE TABLE IF NOT EXISTS sn_passing_records (
  id VARCHAR(36) PRIMARY KEY,
  sn_id VARCHAR(36) NOT NULL COMMENT 'SN ID',
  sn_no VARCHAR(100) NOT NULL COMMENT '序列号',
  production_order_id VARCHAR(36) NOT NULL COMMENT '生产工单ID',
  production_order_no VARCHAR(50) COMMENT '工单号',
  operation_seq INT NOT NULL COMMENT '工序序号',
  operation_code VARCHAR(30) NOT NULL COMMENT '工序编码',
  operation_name VARCHAR(100) COMMENT '工序名称',
  line_code VARCHAR(30) COMMENT '产线编码',
  workstation VARCHAR(50) NOT NULL COMMENT '工位编码',
  equipment_id VARCHAR(50) COMMENT '设备ID',
  equipment_name VARCHAR(100) COMMENT '设备名称',
  operator_id VARCHAR(36) COMMENT '操作员ID',
  operator_name VARCHAR(100) COMMENT '操作员姓名',
  shift_code VARCHAR(20) COMMENT '班次',
  pass_status VARCHAR(20) NOT NULL DEFAULT 'pass' COMMENT 'pass/fail/rework/scrap',
  start_time DATETIME COMMENT '开工时间',
  end_time DATETIME COMMENT '完工时间',
  duration_seconds INT COMMENT '耗时(秒)',
  input_qty INT DEFAULT 1 COMMENT '投入数量',
  output_qty INT DEFAULT 1 COMMENT '产出数量',
  defect_qty INT DEFAULT 0 COMMENT '不良数量',
  defect_codes JSON COMMENT '不良代码列表',
  defect_description TEXT COMMENT '不良描述',
  test_data JSON COMMENT '本工序测试数据',
  equipment_params JSON COMMENT '设备参数快照',
  remark TEXT COMMENT '备注',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_sn_pass_sn (sn_id),
  INDEX idx_sn_pass_sn_no (sn_no),
  INDEX idx_sn_pass_order (production_order_id, operation_seq),
  INDEX idx_sn_pass_workstation (workstation, created_at),
  INDEX idx_sn_pass_line (line_code, created_at),
  INDEX idx_sn_pass_status (pass_status, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SN过站记录';

-- 8. BOM料站表配置
CREATE TABLE IF NOT EXISTS bom_feeder_configs (
  id VARCHAR(36) PRIMARY KEY,
  bom_id VARCHAR(36) NOT NULL COMMENT 'BOM ID',
  production_line_id VARCHAR(30) NOT NULL COMMENT '产线编码',
  station_code VARCHAR(30) NOT NULL COMMENT '工位编码',
  feeder_slot VARCHAR(20) NOT NULL COMMENT '料站位置',
  feeder_id VARCHAR(50) COMMENT 'Feeder ID',
  material_id VARCHAR(36) NOT NULL COMMENT '物料ID',
  material_code VARCHAR(50) NOT NULL COMMENT '物料编码',
  material_name VARCHAR(200) COMMENT '物料名称',
  material_spec VARCHAR(200) COMMENT '规格型号',
  bom_item_id VARCHAR(36) COMMENT 'BOM项ID',
  quantity_per_panel DECIMAL(12,4) NOT NULL DEFAULT 1 COMMENT '每单板用量',
  panel_size INT DEFAULT 1 COMMENT '拼板数量',
  alternative_materials JSON COMMENT '替代料列表',
  feed_type VARCHAR(20) DEFAULT 'tape' COMMENT '供料方式: tape/tray/stick/bulk',
  is_key_material TINYINT(1) DEFAULT 0 COMMENT '关键物料',
  scan_required TINYINT(1) DEFAULT 1 COMMENT '是否需要扫码',
  remark VARCHAR(200),
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME,
  UNIQUE KEY uk_bom_station_slot (bom_id, production_line_id, station_code, feeder_slot),
  INDEX idx_feeder_material (material_id),
  INDEX idx_feeder_material_code (material_code),
  INDEX idx_feeder_line (production_line_id, station_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM料站表配置(Feeder)';

-- 9. 物料上线/换料记录表
CREATE TABLE IF NOT EXISTS material_feeding_records (
  id VARCHAR(36) PRIMARY KEY,
  feed_no VARCHAR(50) NOT NULL UNIQUE COMMENT '上料单号',
  production_order_id VARCHAR(36) NOT NULL COMMENT '生产工单ID',
  production_order_no VARCHAR(50) COMMENT '工单号',
  bom_id VARCHAR(36) NOT NULL COMMENT 'BOM ID',
  line_code VARCHAR(30) NOT NULL COMMENT '产线编码',
  station_code VARCHAR(30) NOT NULL COMMENT '工位编码',
  feeder_slot VARCHAR(20) NOT NULL COMMENT '料站位置',
  feeder_id VARCHAR(50) COMMENT 'Feeder ID',
  material_id VARCHAR(36) NOT NULL COMMENT '物料ID',
  material_code VARCHAR(50) NOT NULL COMMENT '物料编码',
  material_batch_no VARCHAR(50) NOT NULL COMMENT '物料批次号',
  material_lot_no VARCHAR(50) COMMENT '物料批号',
  quantity_loaded DECIMAL(12,3) COMMENT '上料数量',
  quantity_remaining DECIMAL(12,3) COMMENT '剩余数量',
  operator_id VARCHAR(36) COMMENT '操作员ID',
  operator_name VARCHAR(100) COMMENT '操作员姓名',
  feed_type VARCHAR(20) NOT NULL COMMENT 'first_load/reload/change/unload',
  verify_result VARCHAR(20) DEFAULT 'pending' COMMENT 'pending/pass/fail',
  verify_message VARCHAR(500) COMMENT '校验消息',
  material_sn VARCHAR(100) COMMENT '物料SN/卷盘号',
  start_time DATETIME COMMENT '上料开始时间',
  end_time DATETIME COMMENT '上料完成时间',
  remark VARCHAR(500),
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_feed_order (production_order_id),
  INDEX idx_feed_station (line_code, station_code),
  INDEX idx_feed_material (material_id),
  INDEX idx_feed_material_batch (material_id, material_batch_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料上线/换料记录';

-- 10. 测试日志主表
CREATE TABLE IF NOT EXISTS test_logs (
  id VARCHAR(36) PRIMARY KEY,
  test_no VARCHAR(50) NOT NULL UNIQUE COMMENT '测试单号',
  test_type VARCHAR(30) NOT NULL COMMENT '测试类型: iqc/aoi/ict/fct/aging/final/oqc',
  sn_id VARCHAR(36) COMMENT 'SN ID',
  sn_no VARCHAR(100) COMMENT '序列号',
  production_order_id VARCHAR(36) COMMENT '生产工单ID',
  batch_id VARCHAR(36) COMMENT '批次ID',
  material_id VARCHAR(36) COMMENT '物料ID(IQC)',
  material_batch_no VARCHAR(50) COMMENT '物料批次(IQC)',
  workstation VARCHAR(50) NOT NULL COMMENT '测试工位',
  equipment_id VARCHAR(50) COMMENT '测试设备ID',
  equipment_name VARCHAR(100) COMMENT '设备名称',
  test_program VARCHAR(100) COMMENT '测试程序名',
  test_program_version VARCHAR(30) COMMENT '程序版本',
  operator_id VARCHAR(36) COMMENT '操作员ID',
  operator_name VARCHAR(100) COMMENT '操作员姓名',
  start_time DATETIME NOT NULL COMMENT '测试开始时间',
  end_time DATETIME COMMENT '测试结束时间',
  duration_seconds INT COMMENT '测试耗时(秒)',
  test_result VARCHAR(20) NOT NULL DEFAULT 'running' COMMENT 'running/pass/fail/abort/error',
  total_items INT COMMENT '总测试项数',
  pass_items INT COMMENT '通过项数',
  fail_items INT COMMENT '失败项数',
  first_test TINYINT(1) DEFAULT 1 COMMENT '是否首次测试',
  rework_round INT DEFAULT 0 COMMENT '返修轮次',
  fail_item_details JSON COMMENT '失败项明细',
  test_values JSON COMMENT '所有测试项数值',
  test_data_file_url VARCHAR(500) COMMENT '测试日志文件URL',
  test_screenshot_url VARCHAR(500) COMMENT '测试截图URL',
  quality_inspection_id VARCHAR(36) COMMENT '关联质检单ID',
  defect_codes JSON COMMENT '不良代码',
  remark TEXT,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_test_sn (sn_id, test_type),
  INDEX idx_test_sn_no (sn_no),
  INDEX idx_test_order (production_order_id),
  INDEX idx_test_workstation (workstation, start_time),
  INDEX idx_test_result (test_result, start_time),
  INDEX idx_test_type (test_type, start_time),
  INDEX idx_test_material_batch (material_id, material_batch_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='测试日志';

-- 11. 设备状态与数据采集记录表
CREATE TABLE IF NOT EXISTS equipment_records (
  id VARCHAR(36) PRIMARY KEY,
  equipment_id VARCHAR(50) NOT NULL COMMENT '设备ID',
  equipment_name VARCHAR(100) COMMENT '设备名称',
  equipment_type VARCHAR(30) COMMENT '设备类型',
  production_line_id VARCHAR(30) COMMENT '所属产线',
  workstation VARCHAR(50) COMMENT '工位',
  production_order_id VARCHAR(36) COMMENT '当前工单',
  sn_no VARCHAR(100) COMMENT '当前加工SN',
  status VARCHAR(20) NOT NULL DEFAULT 'idle' COMMENT 'idle/running/waiting/alarm/maintenance/setup',
  status_change_time DATETIME COMMENT '状态变更时间',
  running_duration_seconds INT DEFAULT 0 COMMENT '运行时长(秒)',
  alarm_code VARCHAR(30) COMMENT '报警代码',
  alarm_message VARCHAR(500) COMMENT '报警信息',
  params JSON COMMENT '设备参数',
  counters JSON COMMENT '计数器',
  oee_data JSON COMMENT 'OEE数据',
  collected_at DATETIME NOT NULL COMMENT '采集时间',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_equipment_id_time (equipment_id, collected_at),
  INDEX idx_equipment_status (status, collected_at),
  INDEX idx_equipment_line (production_line_id, collected_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备状态与数据采集记录';

-- 12. 不良代码字典表
CREATE TABLE IF NOT EXISTS defect_codes (
  id VARCHAR(36) PRIMARY KEY,
  defect_code VARCHAR(30) NOT NULL UNIQUE COMMENT '不良代码',
  defect_name VARCHAR(200) NOT NULL COMMENT '不良名称',
  defect_type VARCHAR(30) COMMENT '不良类型',
  operation_code VARCHAR(30) COMMENT '关联工序',
  severity VARCHAR(20) DEFAULT 'minor' COMMENT 'critical/major/minor',
  description TEXT COMMENT '描述',
  disposition VARCHAR(50) COMMENT '处理方式: rework/scrap/use-as-is',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_defect_type (defect_type),
  INDEX idx_defect_operation (operation_code),
  INDEX idx_defect_severity (severity)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='不良代码字典';

-- =====================================================
-- 初始化电子制造行业预置模板数据
-- =====================================================

-- 插入电子制造行业模板
INSERT IGNORE INTO industry_templates (id, template_code, template_name, industry_category, version, description, is_active, config) VALUES
('tpl-electronics-v1', 'electronics', '电子制造(SMT/组装)行业模板', 'electronics', '1.0', '适用于SMT贴片、DIP插件、整机组装、测试、包装等电子制造全流程，预置标准16道工序、料站表、测试日志模板', 1, JSON_OBJECT(
  'default_shift_count', 2,
  'default_capacity_per_hour', 120,
  'sn_scan_mode', 'all_stations',
  'defect_handling', 'lock'
));

-- 预置电子制造行业标准工序
INSERT IGNORE INTO adapter_operations (id, adapter_id, adapter_type, operation_code, operation_name, operation_type, sequence_no, is_required, is_key_point, standard_cycle_time, defect_handling, required_previous_operations, scan_config, quality_check_config, is_active) VALUES
-- 前段工序
('op-010', 'tpl-electronics-v1', 'industry', 'OP-010', 'IQC来料检验', 'inspection', 10, true, false, 30, 'lock', JSON_ARRAY(), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('material_batch')), JSON_OBJECT('type', 'iqc', 'required', true), 1),
('op-020', 'tpl-electronics-v1', 'industry', 'OP-020', '物料入库', 'other', 20, true, false, 60, 'lock', JSON_ARRAY('OP-010'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('material_batch')), JSON_OBJECT(), 1),
('op-030', 'tpl-electronics-v1', 'industry', 'OP-030', '齐套备料/上线', 'other', 30, true, false, 120, 'lock', JSON_ARRAY('OP-020'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('material_batch', 'feeder')), JSON_OBJECT(), 1),
('op-040', 'tpl-electronics-v1', 'industry', 'OP-040', 'SMT贴片', 'process', 40, true, true, 45, 'lock', JSON_ARRAY('OP-030'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT(), 1),
('op-050', 'tpl-electronics-v1', 'industry', 'OP-050', 'AOI自动光学检测', 'test', 50, true, false, 10, 'lock', JSON_ARRAY('OP-040'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'aoi', 'auto_upload', true), 1),
('op-060', 'tpl-electronics-v1', 'industry', 'OP-060', 'DIP插件', 'assembly', 60, true, false, 180, 'lock', JSON_ARRAY('OP-050'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT(), 1),
('op-070', 'tpl-electronics-v1', 'industry', 'OP-070', '波峰焊', 'process', 70, true, false, 30, 'lock', JSON_ARRAY('OP-060'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT(), 1),
('op-080', 'tpl-electronics-v1', 'industry', 'OP-080', 'ICT在线测试', 'test', 80, true, false, 20, 'rework', JSON_ARRAY('OP-070'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'ict', 'auto_upload', true), 1),
('op-090', 'tpl-electronics-v1', 'industry', 'OP-090', 'FCT功能测试', 'test', 90, true, true, 60, 'rework', JSON_ARRAY('OP-080'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'fct', 'auto_upload', true), 1),
('op-100', 'tpl-electronics-v1', 'industry', 'OP-100', '整机组装', 'assembly', 100, true, false, 300, 'lock', JSON_ARRAY('OP-090'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn', 'accessory_sn')), JSON_OBJECT(), 1),
('op-110', 'tpl-electronics-v1', 'industry', 'OP-110', '老化测试', 'test', 110, false, false, 14400, 'rework', JSON_ARRAY('OP-100'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'aging'), 1),
('op-120', 'tpl-electronics-v1', 'industry', 'OP-120', '成品终测/校准', 'test', 120, true, true, 90, 'rework', JSON_ARRAY('OP-100', 'OP-110'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'final', 'required', true), 1),
('op-130', 'tpl-electronics-v1', 'industry', 'OP-130', '包装贴标', 'packaging', 130, true, false, 30, 'lock', JSON_ARRAY('OP-120'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn', 'box_label')), JSON_OBJECT(), 1),
('op-140', 'tpl-electronics-v1', 'industry', 'OP-140', '成品入库', 'other', 140, true, false, 20, 'lock', JSON_ARRAY('OP-130'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn', 'box_label')), JSON_OBJECT(), 1),
('op-150', 'tpl-electronics-v1', 'industry', 'OP-150', 'OQC出货检验', 'inspection', 150, true, false, 15, 'lock', JSON_ARRAY('OP-140'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT('type', 'oqc'), 1),
('op-160', 'tpl-electronics-v1', 'industry', 'OP-160', '发货出库', 'other', 160, true, false, 20, 'lock', JSON_ARRAY('OP-150'), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn', 'shipment')), JSON_OBJECT(), 1),
-- 返修工序
('op-rwk', 'tpl-electronics-v1', 'industry', 'OP-RWK', '返修', 'process', 900, false, false, 600, 'rework', JSON_ARRAY(), JSON_OBJECT('scan', true, 'scan_items', JSON_ARRAY('sn')), JSON_OBJECT(), 1);

-- 预置电子制造标准不良代码
INSERT IGNORE INTO defect_codes (id, defect_code, defect_name, defect_type, operation_code, severity, disposition, is_active) VALUES
-- SMT不良
('def-smt-001', 'SMT-001', '元件缺失', 'smt', 'OP-040', 'major', 'rework', 1),
('def-smt-002', 'SMT-002', '元件偏移', 'smt', 'OP-040', 'major', 'rework', 1),
('def-smt-003', 'SMT-003', '元件极性反', 'smt', 'OP-040', 'critical', 'rework', 1),
('def-smt-004', 'SMT-004', '连锡/桥接', 'smt', 'OP-040', 'major', 'rework', 1),
('def-smt-005', 'SMT-005', '虚焊', 'smt', 'OP-040', 'major', 'rework', 1),
('def-smt-006', 'SMT-006', '锡珠', 'smt', 'OP-040', 'minor', 'rework', 1),
('def-smt-007', 'SMT-007', '错件', 'smt', 'OP-040', 'critical', 'rework', 1),
-- AOI不良
('def-aoi-001', 'AOI-001', '焊点不良', 'aoi', 'OP-050', 'major', 'rework', 1),
('def-aoi-002', 'AOI-002', '器件不良', 'aoi', 'OP-050', 'major', 'rework', 1),
-- ICT不良
('def-ict-001', 'ICT-001', '短路', 'ict', 'OP-080', 'critical', 'rework', 1),
('def-ict-002', 'ICT-002', '开路', 'ict', 'OP-080', 'critical', 'rework', 1),
('def-ict-003', 'ICT-003', '元件值偏差', 'ict', 'OP-080', 'major', 'rework', 1),
-- FCT不良
('def-fct-001', 'FCT-001', '功能异常', 'fct', 'OP-090', 'critical', 'rework', 1),
('def-fct-002', 'FCT-002', '电压异常', 'fct', 'OP-090', 'critical', 'rework', 1),
('def-fct-003', 'FCT-003', '电流异常', 'fct', 'OP-090', 'critical', 'rework', 1),
('def-fct-004', 'FCT-004', '通信异常', 'fct', 'OP-090', 'critical', 'rework', 1),
-- 组装不良
('def-asm-001', 'ASM-001', '配件漏装', 'assembly', 'OP-100', 'major', 'rework', 1),
('def-asm-002', 'ASM-002', '螺丝漏打', 'assembly', 'OP-100', 'major', 'rework', 1),
('def-asm-003', 'ASM-003', '外观划伤', 'assembly', 'OP-100', 'minor', 'rework', 1),
('def-asm-004', 'ASM-004', '装配不到位', 'assembly', 'OP-100', 'major', 'rework', 1),
-- 终测不良
('def-fin-001', 'FIN-001', '性能不达标', 'final', 'OP-120', 'critical', 'rework', 1),
('def-fin-002', 'FIN-002', '校准失败', 'final', 'OP-120', 'critical', 'rework', 1),
('def-fin-003', 'FIN-003', '外观不良', 'final', 'OP-120', 'minor', 'rework', 1),
-- 通用不良
('def-gen-001', 'GEN-001', '来料不良', 'general', 'OP-010', 'major', 'scrap', 1),
('def-gen-002', 'GEN-002', '包装不良', 'packaging', 'OP-130', 'minor', 'rework', 1),
('def-gen-003', 'GEN-003', '标签错误', 'packaging', 'OP-130', 'major', 'rework', 1),
('def-gen-999', 'GEN-999', '其他不良', 'general', '', 'minor', 'rework', 1);

-- =====================================================
-- 预置大华安防电子示范产线和工位（基于大华典型产线）
-- =====================================================

INSERT IGNORE INTO production_lines (id, line_code, line_name, line_type, workshop, capacity_per_hour, shift_count, status, remark) VALUES
('line-smt-01', 'LINE-SMT01', 'SMT一线', 'smt', 'SMT车间', 150, 2, 'active', '高速贴片线'),
('line-smt-02', 'LINE-SMT02', 'SMT二线', 'smt', 'SMT车间', 120, 2, 'active', '多功能贴片机'),
('line-dip-01', 'LINE-DIP01', 'DIP插件一线', 'mixed', 'DIP车间', 100, 2, 'active', '波峰焊+补焊'),
('line-asm-01', 'LINE-ASM01', '组装一线', 'assembly', '组装车间', 80, 2, 'active', 'IPC/FCT/组装/老化'),
('line-pkg-01', 'LINE-PKG01', '包装一线', 'packing', '包装车间', 200, 1, 'active', '包装入库出货');

-- SMT一线工位
INSERT IGNORE INTO workstations (id, station_code, station_name, line_id, line_code, operation_code, sequence_no, station_type, status) VALUES
('st-smt01-010', 'SMT01-LOAD', 'SMT01上料位', 'line-smt-01', 'LINE-SMT01', 'OP-030', 10, 'process', 'active'),
('st-smt01-020', 'SMT01-PRINT', 'SMT01锡膏印刷', 'line-smt-01', 'LINE-SMT01', 'OP-040', 20, 'process', 'active'),
('st-smt01-030', 'SMT01-SPI', 'SMT01锡膏检测', 'line-smt-01', 'LINE-SMT01', 'OP-040', 30, 'inspection', 'active'),
('st-smt01-040', 'SMT01-MOUNT', 'SMT01贴片位', 'line-smt-01', 'LINE-SMT01', 'OP-040', 40, 'process', 'active'),
('st-smt01-050', 'SMT01-AOI', 'SMT01-AOI检测', 'line-smt-01', 'LINE-SMT01', 'OP-050', 50, 'test', 'active'),
('st-smt01-060', 'SMT01-REWORK', 'SMT01返修位', 'line-smt-01', 'LINE-SMT01', 'OP-RWK', 60, 'process', 'active'),

-- DIP线工位
('st-dip01-010', 'DIP01-INSERT', 'DIP01插件位', 'line-dip-01', 'LINE-DIP01', 'OP-060', 10, 'assembly', 'active'),
('st-dip01-020', 'DIP01-WAVE', 'DIP01波峰焊', 'line-dip-01', 'LINE-DIP01', 'OP-070', 20, 'process', 'active'),
('st-dip01-030', 'DIP01-TOUCH', 'DIP01补焊位', 'line-dip-01', 'LINE-DIP01', 'OP-070', 30, 'process', 'active'),
('st-dip01-040', 'DIP01-ICT', 'DIP01-ICT测试', 'line-dip-01', 'LINE-DIP01', 'OP-080', 40, 'test', 'active'),

-- 组装线工位
('st-asm01-010', 'ASM01-FCT', 'ASM01-FCT测试', 'line-asm-01', 'LINE-ASM01', 'OP-090', 10, 'test', 'active'),
('st-asm01-020', 'ASM01-ASSY', 'ASM01整机组装', 'line-asm-01', 'LINE-ASM01', 'OP-100', 20, 'assembly', 'active'),
('st-asm01-030', 'ASM01-AGING', 'ASM01老化房', 'line-asm-01', 'LINE-ASM01', 'OP-110', 30, 'test', 'active'),
('st-asm01-040', 'ASM01-FINAL', 'ASM01终测/校准', 'line-asm-01', 'LINE-ASM01', 'OP-120', 40, 'test', 'active'),
('st-asm01-050', 'ASM01-RWK', 'ASM01返修位', 'line-asm-01', 'LINE-ASM01', 'OP-RWK', 50, 'process', 'active'),

-- 包装线工位
('st-pkg01-010', 'PKG01-PACK', 'PKG01包装贴标', 'line-pkg-01', 'LINE-PKG01', 'OP-130', 10, 'packaging', 'active'),
('st-pkg01-020', 'PKG01-OQC', 'PKG01-OQC检验', 'line-pkg-01', 'LINE-PKG01', 'OP-150', 20, 'inspection', 'active'),
('st-pkg01-030', 'PKG01-IN', 'PKG01成品入库', 'line-pkg-01', 'LINE-PKG01', 'OP-140', 30, 'other', 'active'),
('st-pkg01-040', 'PKG01-OUT', 'PKG01发货出库', 'line-pkg-01', 'LINE-PKG01', 'OP-160', 40, 'other', 'active');
