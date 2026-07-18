-- ============================================================
-- 10 项目差异化 BOM 模拟数据
-- 适用于 V6.1 + V6.2 BOM 层级化重构后的测试
-- 前置：power-grid-vs-materials.sql, power-grid-vs-projects.sql
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-bom-all-projects.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 先清理旧 BOM 数据（仅清理测试数据）
DELETE FROM bom_item_substitutes WHERE bom_item_id IN (SELECT id FROM bom_items WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%'));
DELETE FROM bom_item_processes WHERE bom_item_id IN (SELECT id FROM bom_items WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%'));
DELETE FROM bom_items WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%');
DELETE FROM bom_subsystems WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%');
DELETE FROM bom_versions WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%');
DELETE FROM boms WHERE bom_no LIKE 'BOM-%';

-- ============================================================
-- 确保产品主数据存在（INSERT IGNORE 避免重复）
-- ============================================================
INSERT IGNORE INTO products (id, code, name, spec, unit, category, ext_attrs, created_at, updated_at) VALUES
('vs-prd-001', 'PRD-VS-001', '110kV变电站视频监控系统', '标准交付套装', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('前端采集','传输网络','存储管理','供电防雷','监控中心'), 'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3)),
('vs-prd-002', 'PRD-VS-002', '220kV变电站智能辅助监控系统', '含热成像+环境监测', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('前端采集','传输网络','存储管理','供电防雷','环境监测','监控中心'), 'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3)),
('vs-prd-003', 'PRD-VS-003', '光伏电站视频监控系统', '含环网防护+太阳能供电', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('前端采集','环网防护','传输网络','存储管理'), 'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3)),
('vs-prd-004', 'PRD-VS-004', '输电线路视频在线监测装置', '4G+太阳能一体化', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('采集','供电','通信'), 'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3)),
('vs-prd-005', 'PRD-VS-005', '配电房视频监控系统', '小型化PoE方案', 'set', '视频监控', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('采集','存储','供电'), 'standard', 'DL/T 5588-2021'
), NOW(3), NOW(3)),
('au-prd-001', 'PRD-AU-001', '110kV变电站综合自动化系统', '含远动+测控+保护', 'set', '综合自动化', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('远动通信','测控保护','监控后台','电源系统','柜体结构'), 'standard', 'DL/T 5149-2001'
), NOW(3), NOW(3)),
('pd-prd-001', 'PRD-PD-001', '配电网自动化终端', 'DTU+FTU+通信', 'set', '配电自动化', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('DTU','FTU','通信','电源'), 'standard', 'DL/T 721-2013'
), NOW(3), NOW(3)),
('am-prd-001', 'PRD-AM-001', '智能电表集抄系统', '单相/三相+集中器', 'set', '计量采集', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('采集','通信','集中'), 'standard', 'DL/T 698.45-2016'
), NOW(3), NOW(3)),
('es-prd-001', 'PRD-ES-001', '新能源储能并网监控系统', 'PCS+BMS+EMS', 'set', '储能系统', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('PCS','BMS','EMS','通信','柜体'), 'standard', 'GB/T 36547-2018'
), NOW(3), NOW(3)),
('dn-prd-001', 'PRD-DN-001', '电力调度数据网设备', '路由+交换+加密', 'set', '调度通信', JSON_OBJECT(
  'bom_level', 'L1', 'subsystems', JSON_ARRAY('路由','交换','加密','电源'), 'standard', 'DL/T 5149-2001'
), NOW(3), NOW(3));

-- ============================================================
-- 确保物料主数据存在（INSERT IGNORE 避免重复，补充非VS物料）
-- ============================================================
INSERT IGNORE INTO materials (id, code, name, spec, unit, category, ext_attrs, created_at, updated_at) VALUES
-- VS 物料（已有）
('vs-mat-001', 'HW-A-CAM', '高清网络摄像机', '200万像素，星光级，H.265', 'pcs', 'HW-A', JSON_OBJECT('brand', '海康威视', 'standard', 'GB/T 28181-2016'), NOW(3), NOW(3)),
('vs-mat-002', 'HW-A-NVR', '网络硬盘录像机', '32路16盘位，H.265', 'pcs', 'HW-A', JSON_OBJECT('brand', '海康威视', 'standard', 'DL/T 283.1-2018'), NOW(3), NOW(3)),
('vs-mat-003', 'HW-A-SVR', '视频监控服务器', '机架式，双路CPU，64GB内存', 'pcs', 'HW-A', JSON_OBJECT('brand', '华为', 'standard', 'DL/T 5588-2021'), NOW(3), NOW(3)),
('vs-mat-004', 'HW-B-POLE', '监控立杆', '定制3.8~6.5米，含地笼、避雷针', 'pcs', 'HW-B', JSON_OBJECT('material', 'Q235-BF', 'height_m', '3.8-6.5'), NOW(3), NOW(3)),
('vs-mat-005', 'HW-C-SW', '工业以太网交换机', '24口千兆，工业级，2光口', 'pcs', 'HW-C', JSON_OBJECT('poe', false, 'ports', 24), NOW(3), NOW(3)),
('vs-mat-006', 'HW-D-HDD', '监控级存储硬盘', '6TB/8TB，SATA 3.0', 'pcs', 'HW-D', JSON_OBJECT('type', 'surveillance'), NOW(3), NOW(3)),
('vs-mat-007', 'HW-A-PTZ', '高清网络球型摄像机', '200万像素，云台控制', 'pcs', 'HW-A', JSON_OBJECT('type', 'PTZ'), NOW(3), NOW(3)),
('vs-mat-008', 'HW-A-BUL', '高清网络枪型摄像机', '200万像素，固定焦距', 'pcs', 'HW-A', JSON_OBJECT('type', 'bullet'), NOW(3), NOW(3)),
('vs-mat-009', 'HW-A-DOM', '高清网络半球摄像机', '200万像素，广角', 'pcs', 'HW-A', JSON_OBJECT('type', 'dome'), NOW(3), NOW(3)),
('vs-mat-010', 'HW-A-SPD', '三合一防雷器', '视频+电源+控制信号防雷', 'pcs', 'HW-D', JSON_OBJECT('standard', 'DL/T 5588-2021'), NOW(3), NOW(3)),
('vs-mat-011', 'HW-A-MON', '视频在线监测装置', '摄像机+太阳能+4G通信', 'set', 'HW-A', JSON_OBJECT('power', 'solar', 'comm', '4G'), NOW(3), NOW(3)),
('vs-mat-012', 'SW-A-VMS', '监控管理平台软件', '电力视频监控专用平台', 'set', 'SW-A', JSON_OBJECT('license_channels', 100), NOW(3), NOW(3)),
-- VS-002 补充物料
('vs-mat-013', 'HW-A-PTZ4K', '高清球型摄像机(4K)', '800万像素，星光级，H.265', 'pcs', 'HW-A', JSON_OBJECT('type', 'PTZ', 'resolution', '4K'), NOW(3), NOW(3)),
('vs-mat-014', 'HW-A-THM', '热成像摄像机', '640x512，测温范围-20~550C', 'pcs', 'HW-A', JSON_OBJECT('type', 'thermal', 'resolution', '640x512'), NOW(3), NOW(3)),
('vs-mat-015', 'HW-E-SENS', '温湿度探头', '工业级，RS485，-40~85C', 'pcs', 'HW-E', JSON_OBJECT('protocol', 'RS485'), NOW(3), NOW(3)),
('vs-mat-016', 'HW-A-NVR64', '网络硬盘录像机(64路)', '64路32盘位，H.265+', 'pcs', 'HW-A', JSON_OBJECT('brand', '海康威视', 'channels', 64), NOW(3), NOW(3)),
('vs-mat-017', 'HW-C-POESW', 'PoE交换机', '16口千兆PoE+4光口', 'pcs', 'HW-C', JSON_OBJECT('poe', true, 'ports', 16), NOW(3), NOW(3)),
-- VS-003 补充物料
('vs-mat-018', 'HW-A-EXPCAM', '防爆摄像机', 'ExdIIBT6，200万像素', 'pcs', 'HW-A', JSON_OBJECT('type', 'explosion-proof', 'standard', 'GB 3836'), NOW(3), NOW(3)),
('vs-mat-019', 'HW-C-RINGSW', '环网交换机', '8口千兆工业环网，支持ERPS', 'pcs', 'HW-C', JSON_OBJECT('ring', true, 'ports', 8), NOW(3), NOW(3)),
('vs-mat-020', 'HW-F-SOLAR', '太阳能板', '100W单晶硅，含支架', 'pcs', 'HW-F', JSON_OBJECT('power_w', 100), NOW(3), NOW(3)),
('vs-mat-021', 'HW-D-SPDMOD', '防雷模块', '电源二合一防雷，40kA', 'pcs', 'HW-D', JSON_OBJECT('type', 'power-signal', 'capacity_kA', 40), NOW(3), NOW(3)),
-- VS-004 补充物料
('vs-mat-022', 'HW-A-MON4G', '视频监测装置(4G版)', '摄像机+太阳能+4G+蓄电池', 'set', 'HW-A', JSON_OBJECT('power', 'solar', 'comm', '4G', 'battery', 'yes'), NOW(3), NOW(3)),
('vs-mat-023', 'HW-G-4GMOD', '4G通信模块', '工业级，全网通，IP67', 'pcs', 'HW-G', JSON_OBJECT('standard', 'LTE Cat.4'), NOW(3), NOW(3)),
('vs-mat-024', 'HW-F-BAT', '蓄电池', '12V/100Ah，胶体铅酸', 'pcs', 'HW-F', JSON_OBJECT('capacity_Ah', 100, 'voltage', '12V'), NOW(3), NOW(3)),
-- VS-005 补充物料
('vs-mat-025', 'HW-A-DOM8', '半球摄像机(8路套装)', '200万像素，广角，含8台', 'set', 'HW-A', JSON_OBJECT('type', 'dome', 'kit', 8), NOW(3), NOW(3)),
('vs-mat-026', 'HW-A-NVR8', '网络硬盘录像机(8路)', '8路2盘位，H.265', 'pcs', 'HW-A', JSON_OBJECT('channels', 8), NOW(3), NOW(3)),
('vs-mat-027', 'HW-C-POE8', 'PoE交换机(8口)', '8口百兆PoE+2千兆上联', 'pcs', 'HW-C', JSON_OBJECT('poe', true, 'ports', 8), NOW(3), NOW(3)),
-- AU-001 综合自动化物料
('au-mat-001', 'AU-A-RTU', '远动装置(主控板+通信板)', 'IEC 60870-5-104，双网口', 'pcs', 'AU-A', JSON_OBJECT('standard', 'IEC 60870-5-104', 'type', 'RTU'), NOW(3), NOW(3)),
('au-mat-002', 'AU-A-MCU', '测控装置', '16路遥测+16路遥控，IEC 61850', 'pcs', 'AU-A', JSON_OBJECT('standard', 'IEC 61850', 'type', 'MCU'), NOW(3), NOW(3)),
('au-mat-003', 'AU-A-DIF', '差动保护装置', '光纤电流差动，IEC 61850', 'pcs', 'AU-A', JSON_OBJECT('standard', 'IEC 61850', 'type', 'differential'), NOW(3), NOW(3)),
('au-mat-004', 'AU-A-OVP', '过流保护装置', '三段式电流保护', 'pcs', 'AU-A', JSON_OBJECT('type', 'overcurrent'), NOW(3), NOW(3)),
('au-mat-005', 'AU-B-HMI', '监控主机', '工控机，双显，21寸', 'pcs', 'AU-B', JSON_OBJECT('cpu', 'i7', 'ram', '16GB'), NOW(3), NOW(3)),
('au-mat-006', 'AU-B-SCADA', '监控软件', 'SCADA系统软件许可', 'set', 'AU-B', JSON_OBJECT('license', 'SCADA'), NOW(3), NOW(3)),
('au-mat-007', 'AU-C-PSU', '开关电源', 'DC110V/48V，20A', 'pcs', 'AU-C', JSON_OBJECT('voltage', 'DC110V', 'current', '20A'), NOW(3), NOW(3)),
('au-mat-008', 'AU-D-CAB', '标准屏柜', '2260x800x600mm，含接线端子', 'pcs', 'AU-D', JSON_OBJECT('size_mm', '2260x800x600'), NOW(3), NOW(3)),
('au-mat-009', 'AU-A-ETHSW', '站内交换机', '16口百兆+4口千兆光', 'pcs', 'AU-C', JSON_OBJECT('ports', 20), NOW(3), NOW(3)),
('au-mat-010', 'AU-A-GPS', 'GPS对时装置', '北斗+GPS双模，IEEE 1588', 'pcs', 'AU-A', JSON_OBJECT('standard', 'IEEE 1588'), NOW(3), NOW(3)),
-- PD-001 配电自动化物料
('pd-mat-001', 'PD-A-DTU', 'DTU终端', '双网口，IEC 60870-5-104', 'pcs', 'PD-A', JSON_OBJECT('standard', 'IEC 60870-5-104'), NOW(3), NOW(3)),
('pd-mat-002', 'PD-A-FTU', 'FTU终端', '三遥，AC220V供电', 'pcs', 'PD-A', JSON_OBJECT('function', '三遥'), NOW(3), NOW(3)),
('pd-mat-003', 'PD-B-CMG', '通信管理机', '8串口+2网口，支持多规约', 'pcs', 'PD-B', JSON_OBJECT('serial_ports', 8), NOW(3), NOW(3)),
('pd-mat-004', 'PD-C-INSW', '工业交换机', '8口百兆工业级', 'pcs', 'PD-C', JSON_OBJECT('ports', 8), NOW(3), NOW(3)),
('pd-mat-005', 'PD-D-BAT', '蓄电池(配电)', 'DC24V/38Ah，锂电池', 'pcs', 'PD-D', JSON_OBJECT('voltage', 'DC24V', 'capacity_Ah', 38), NOW(3), NOW(3)),
('pd-mat-006', 'PD-A-FA', '馈线自动化终端', '柱上型，含CT/PT', 'pcs', 'PD-A', JSON_OBJECT('mount', 'pole'), NOW(3), NOW(3)),
-- AM-001 计量采集物料
('am-mat-001', 'AM-A-METER1', '智能电表(单相)', '0.5S级，RS485+红外', 'pcs', 'AM-A', JSON_OBJECT('phase', 'single', 'accuracy', '0.5S'), NOW(3), NOW(3)),
('am-mat-002', 'AM-A-METER3', '智能电表(三相)', '0.5S级，RS485+以太网', 'pcs', 'AM-A', JSON_OBJECT('phase', 'three', 'accuracy', '0.5S'), NOW(3), NOW(3)),
('am-mat-003', 'AM-B-CONC', '集中器', 'GPRS/4G，支持DL/T 698.45', 'pcs', 'AM-B', JSON_OBJECT('comm', 'GPRS/4G'), NOW(3), NOW(3)),
('am-mat-004', 'AM-C-COLL', '采集器', '32路，RS485', 'pcs', 'AM-C', JSON_OBJECT('channels', 32), NOW(3), NOW(3)),
('am-mat-005', 'AM-D-GPRS', 'GPRS模块', '工业级四频，内置天线', 'pcs', 'AM-D', JSON_OBJECT('standard', 'LTE Cat.1'), NOW(3), NOW(3)),
-- ES-001 储能物料
('es-mat-001', 'ES-A-PCS', '储能变流器', '500kW，AC380V，三相', 'pcs', 'ES-A', JSON_OBJECT('power_kW', 500, 'voltage', 'AC380V'), NOW(3), NOW(3)),
('es-mat-002', 'ES-B-BMS', 'BMS模块', '主从架构，支持磷酸铁锂', 'set', 'ES-B', JSON_OBJECT('architecture', 'master-slave'), NOW(3), NOW(3)),
('es-mat-003', 'ES-C-EMS', '能量管理平台', '含EMS软件+工控机', 'set', 'ES-C', JSON_OBJECT('software', 'EMS'), NOW(3), NOW(3)),
('es-mat-004', 'ES-D-FIBSW', '光纤交换机', '8口SFP+，支持IEC 61850', 'pcs', 'ES-D', JSON_OBJECT('standard', 'IEC 61850'), NOW(3), NOW(3)),
('es-mat-005', 'ES-E-BATCAB', '电池柜', '含电池模组+消防系统', 'pcs', 'ES-E', JSON_OBJECT('type', 'battery-cabinet'), NOW(3), NOW(3)),
('es-mat-006', 'ES-A-TRANS', '隔离变压器', 'AC380V/AC220V，10kVA', 'pcs', 'ES-A', JSON_OBJECT('power_kVA', 10), NOW(3), NOW(3)),
('es-mat-007', 'ES-F-PM', '功率模块', 'IGBT模块，1200V/600A', 'pcs', 'ES-F', JSON_OBJECT('voltage', '1200V', 'current', '600A'), NOW(3), NOW(3)),
-- DN-001 调度数据网物料
('dn-mat-001', 'DN-A-ROUTER', '核心路由器', '万兆光口，支持OSPF/BGP', 'pcs', 'DN-A', JSON_OBJECT('ports', '10GE'), NOW(3), NOW(3)),
('dn-mat-002', 'DN-B-ASW', '接入交换机', '24口千兆+4万兆上联', 'pcs', 'DN-B', JSON_OBJECT('ports', 24), NOW(3), NOW(3)),
('dn-mat-003', 'DN-C-ENC', '纵向加密装置', '国密SM2/SM4，100Mbps', 'pcs', 'DN-C', JSON_OBJECT('standard', 'SM2/SM4'), NOW(3), NOW(3)),
('dn-mat-004', 'DN-D-PSUMOD', '电源模块', 'AC220V/DC48V，冗余', 'pcs', 'DN-D', JSON_OBJECT('voltage', 'DC48V', 'redundant', true), NOW(3), NOW(3)),
('dn-mat-005', 'DN-E-FIBER', '光纤跳线', '单模LC-LC，10米', 'pcs', 'DN-E', JSON_OBJECT('type', 'single-mode', 'length_m', 10), NOW(3), NOW(3)),
('dn-mat-006', 'DN-A-FW', '防火墙', '千兆，支持VPN+ACL', 'pcs', 'DN-A', JSON_OBJECT('throughput', '1Gbps'), NOW(3), NOW(3)),
('dn-mat-007', 'DN-B-SW48', '汇聚交换机', '48口千兆+4万兆', 'pcs', 'DN-B', JSON_OBJECT('ports', 48), NOW(3), NOW(3));

-- ============================================================
-- PWR-2026-201: 110kV 变电站视频监控 (PRD-VS-001)
-- 项目ID: PRJ26061900c9  产品ID: vs-prd-001
-- ============================================================
SET @bom201 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom201, 'vs-prd-001', 'BOM-201-001', '1.0', 'active', 1,
  'PWR-2026-201: 110kV变电站视频监控系统BOM，含前端采集/传输网络/存储管理/供电防雷/监控中心',
  NOW(3), NOW(3));

-- 子系统
INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom201, 'SS-FRONT',   '前端采集',   1, '球机+枪机+立杆', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'SS-NETWORK', '传输网络',   2, '工业以太网交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'SS-STORAGE', '存储管理',   3, 'NVR+服务器+硬盘', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'SS-POWER',   '供电防雷',   4, '防雷器', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'SS-CENTER',  '监控中心',   5, 'VMS平台软件', NOW(3));

-- BOM 物料行
INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-007',  5,  'pcs', 4, 'installation', 'VS-4-前端安装',  120.00, 'POS-FRONT-PTZ-01',  0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-008',  10, 'pcs', 4, 'installation', 'VS-4-前端安装',   90.00, 'POS-FRONT-BUL-01',  0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-004',  8,  'pcs', 4, 'installation', 'VS-4-基础施工',  180.00, 'POS-FRONT-POLE-01', 0.00, 0, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-005',  3,  'pcs', 4, 'installation', 'VS-4-网络调试',   60.00, 'POS-NET-SW-01',     0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-002',  2,  'pcs', 4, 'installation', 'VS-4-存储配置',   90.00, 'POS-STOR-NVR-01',   0.00, 1, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-003',  1,  'pcs', 4, 'installation', 'VS-4-存储配置',  120.00, 'POS-STOR-SVR-01',   0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-006',  24, 'pcs', 4, 'installation', 'VS-4-存储配置',   15.00, 'POS-STOR-HDD-01',   0.50, 0, 7,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-010',  15, 'pcs', 4, 'installation', 'VS-4-防雷接地',   30.00, 'POS-PWR-SPD-01',    0.00, 0, 8,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom201, 'vs-mat-012',  1,  'set', 4, 'installation', 'VS-4-平台部署',  240.00, 'POS-CTR-VMS-01',    0.00, 1, 9,  NOW(3));

-- ============================================================
-- PWR-2026-202: 220kV 智能辅助监控 (PRD-VS-002)
-- 项目ID: PRJ26061900ca  产品ID: vs-prd-002
-- ============================================================
SET @bom202 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom202, 'vs-prd-002', 'BOM-202-001', '1.0', 'active', 1,
  'PWR-2026-202: 220kV变电站智能辅助监控系统BOM，含热成像+环境监测',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom202, 'SS-FRONT',   '前端采集',   1, '4K球机+热成像', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'SS-NETWORK', '传输网络',   2, 'PoE交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'SS-STORAGE', '存储管理',   3, '64路NVR+服务器', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'SS-POWER',   '供电防雷',   4, '防雷器', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'SS-ENVMON',  '环境监测',   5, '温湿度探头', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'SS-CENTER',  '监控中心',   6, 'VMS平台', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-013',  6,  'pcs', 4, 'installation', 'VS-4-前端安装',  150.00, 'POS-FRONT-PTZ4K-01', 0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-014',  4,  'pcs', 4, 'installation', 'VS-4-前端安装',  120.00, 'POS-FRONT-THM-01',   0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-008',  12, 'pcs', 4, 'installation', 'VS-4-前端安装',   90.00, 'POS-FRONT-BUL-01',   0.00, 0, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-004',  10, 'pcs', 4, 'installation', 'VS-4-基础施工',  180.00, 'POS-FRONT-POLE-01',  0.00, 0, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-017',  4,  'pcs', 4, 'installation', 'VS-4-网络调试',   60.00, 'POS-NET-POESW-01',   0.00, 1, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-016',  2,  'pcs', 4, 'installation', 'VS-4-存储配置',  120.00, 'POS-STOR-NVR64-01',  0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-003',  1,  'pcs', 4, 'installation', 'VS-4-存储配置',  120.00, 'POS-STOR-SVR-01',   0.00, 1, 7,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-006',  32, 'pcs', 4, 'installation', 'VS-4-存储配置',   15.00, 'POS-STOR-HDD-01',   0.50, 0, 8,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-010',  18, 'pcs', 4, 'installation', 'VS-4-防雷接地',   30.00, 'POS-PWR-SPD-01',    0.00, 0, 9,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-015',  8,  'pcs', 4, 'installation', 'VS-4-环境监测',   20.00, 'POS-ENV-SENS-01',   0.00, 0, 10, NOW(3)),
(REPLACE(UUID(), '-', ''), @bom202, 'vs-mat-012',  1,  'set', 4, 'installation', 'VS-4-平台部署',  240.00, 'POS-CTR-VMS-01',    0.00, 1, 11, NOW(3));

-- ============================================================
-- PWR-2026-203: 光伏电站视频监控 (PRD-VS-003)
-- 项目ID: PRJ26061900cb  产品ID: vs-prd-003
-- ============================================================
SET @bom203 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom203, 'vs-prd-003', 'BOM-203-001', '1.0', 'active', 1,
  'PWR-2026-203: 光伏电站视频监控系统BOM，含环网防护+太阳能供电',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom203, 'SS-FRONT',   '前端采集',   1, '防爆摄像机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'SS-RINGNET', '环网防护',   2, '环网交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'SS-NETWORK', '传输网络',   3, '主干交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'SS-STORAGE', '存储管理',   4, 'NVR+硬盘', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-018',  8,  'pcs', 4, 'installation', 'VS-4-前端安装',  150.00, 'POS-FRONT-EXP-01',  0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-019',  6,  'pcs', 4, 'installation', 'VS-4-网络调试',   90.00, 'POS-RING-SW-01',     0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-005',  2,  'pcs', 4, 'installation', 'VS-4-网络调试',   60.00, 'POS-NET-SW-01',      0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-002',  2,  'pcs', 4, 'installation', 'VS-4-存储配置',   90.00, 'POS-STOR-NVR-01',    0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-006',  16, 'pcs', 4, 'installation', 'VS-4-存储配置',   15.00, 'POS-STOR-HDD-01',    0.50, 0, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-020',  8,  'pcs', 4, 'installation', 'VS-4-供电安装',   60.00, 'POS-PWR-SOLAR-01',   0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-021',  10, 'pcs', 4, 'installation', 'VS-4-防雷接地',   30.00, 'POS-PWR-SPDMOD-01',  0.00, 0, 7,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom203, 'vs-mat-012',  1,  'set', 4, 'installation', 'VS-4-平台部署',  240.00, 'POS-CTR-VMS-01',     0.00, 1, 8,  NOW(3));

-- ============================================================
-- PWR-2026-204: 输电线路视频在线监测 (PRD-VS-004)
-- 项目ID: PRJ26061900cc  产品ID: vs-prd-004
-- ============================================================
SET @bom204 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom204, 'vs-prd-004', 'BOM-204-001', '1.0', 'active', 1,
  'PWR-2026-204: 输电线路视频在线监测装置BOM，4G+太阳能一体化',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom204, 'SS-COLLECT', '采集', 1, '视频监测装置', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'SS-POWER',   '供电', 2, '太阳能+蓄电池', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'SS-COMM',    '通信', 3, '4G通信模块', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom204, 'vs-mat-022',  10, 'set', 4, 'installation', 'VS-4-前端安装',  180.00, 'POS-COL-MON-01',    0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'vs-mat-023',  12, 'pcs', 4, 'installation', 'VS-4-通信调试',   30.00, 'POS-COMM-4G-01',    0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'vs-mat-020',  10, 'pcs', 4, 'installation', 'VS-4-供电安装',   60.00, 'POS-PWR-SOLAR-01',   0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'vs-mat-024',  10, 'pcs', 4, 'installation', 'VS-4-供电安装',   30.00, 'POS-PWR-BAT-01',     0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom204, 'vs-mat-021',  10, 'pcs', 4, 'installation', 'VS-4-防雷接地',   30.00, 'POS-PWR-SPDMOD-01',  0.00, 0, 5,  NOW(3));

-- ============================================================
-- PWR-2026-205: 配电房视频监控 (PRD-VS-005)
-- 项目ID: PRJ26061900cd  产品ID: vs-prd-005
-- ============================================================
SET @bom205 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom205, 'vs-prd-005', 'BOM-205-001', '1.0', 'active', 1,
  'PWR-2026-205: 配电房视频监控系统BOM，小型化PoE方案',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom205, 'SS-COLLECT', '采集', 1, '半球摄像机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'SS-STORAGE', '存储', 2, '8路NVR', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'SS-POWER',   '供电', 3, 'PoE交换机', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom205, 'vs-mat-025',  1,  'set', 4, 'installation', 'VS-4-前端安装',   90.00, 'POS-COL-DOM8-01',   0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'vs-mat-026',  1,  'pcs', 4, 'installation', 'VS-4-存储配置',   60.00, 'POS-STOR-NVR8-01',   0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'vs-mat-006',  2,  'pcs', 4, 'installation', 'VS-4-存储配置',   15.00, 'POS-STOR-HDD-01',    0.50, 0, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'vs-mat-027',  1,  'pcs', 4, 'installation', 'VS-4-网络调试',   30.00, 'POS-PWR-POE8-01',    0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom205, 'vs-mat-010',  3,  'pcs', 4, 'installation', 'VS-4-防雷接地',   30.00, 'POS-PWR-SPD-01',     0.00, 0, 5,  NOW(3));

-- ============================================================
-- PWR-2026-206: 110kV 综合自动化 (PRD-AU-001)
-- 项目ID: PRJ26061900ce  产品ID: au-prd-001
-- ============================================================
SET @bom206 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom206, 'au-prd-001', 'BOM-206-001', '1.0', 'active', 1,
  'PWR-2026-206: 110kV变电站综合自动化系统BOM，含远动+测控+保护',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom206, 'SS-RTU',     '远动通信', 1, '远动装置+站内交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'SS-MCU',     '测控保护', 2, '测控装置+保护装置', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'SS-HMI',     '监控后台', 3, '监控主机+SCADA软件', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'SS-POWER',   '电源系统', 4, '开关电源', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'SS-CABINET', '柜体结构', 5, '标准屏柜', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-001',  2,  'pcs', 4, 'production', 'AU-组装调试',  180.00, 'POS-RTU-01',     0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-009',  2,  'pcs', 4, 'production', 'AU-组装调试',   60.00, 'POS-RTU-SW-01',   0.00, 0, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-002',  4,  'pcs', 4, 'production', 'AU-组装调试',  150.00, 'POS-MCU-01',      0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-003',  2,  'pcs', 4, 'production', 'AU-组装调试',  200.00, 'POS-MCU-DIF-01',   0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-004',  3,  'pcs', 4, 'production', 'AU-组装调试',  120.00, 'POS-MCU-OVP-01',   0.00, 0, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-005',  2,  'pcs', 4, 'production', 'AU-组装调试',  180.00, 'POS-HMI-01',       0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-006',  1,  'set', 4, 'production', 'AU-软件部署',  240.00, 'POS-HMI-SCADA-01', 0.00, 1, 7,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-007',  2,  'pcs', 4, 'production', 'AU-组装调试',   60.00, 'POS-PWR-PSU-01',   0.00, 1, 8,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-008',  5,  'pcs', 4, 'production', 'AU-柜体装配',  300.00, 'POS-CAB-01',       0.00, 0, 9,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom206, 'au-mat-010',  1,  'pcs', 4, 'production', 'AU-组装调试',   60.00, 'POS-RTU-GPS-01',   0.00, 1, 10, NOW(3));

-- ============================================================
-- PWR-2026-207: 配电网自动化终端 (PRD-PD-001)
-- 项目ID: PRJ26061900cf  产品ID: pd-prd-001
-- ============================================================
SET @bom207 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom207, 'pd-prd-001', 'BOM-207-001', '1.0', 'active', 1,
  'PWR-2026-207: 配电网自动化终端BOM，DTU+FTU+通信',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom207, 'SS-DTU',  'DTU',  1, 'DTU终端', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'SS-FTU',  'FTU',  2, 'FTU终端+馈线终端', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'SS-COMM', '通信', 3, '通信管理机+交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'SS-POWER','电源', 4, '蓄电池', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-001',  20, 'pcs', 4, 'production', 'PD-组装测试',  120.00, 'POS-DTU-01',      0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-002',  15, 'pcs', 4, 'production', 'PD-组装测试',  120.00, 'POS-FTU-01',       0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-006',  15, 'pcs', 4, 'production', 'PD-组装测试',  150.00, 'POS-FTU-FA-01',    0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-003',  10, 'pcs', 4, 'production', 'PD-组装测试',   90.00, 'POS-COMM-CMG-01',  0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-004',  10, 'pcs', 4, 'production', 'PD-组装测试',   60.00, 'POS-COMM-SW-01',   0.00, 0, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom207, 'pd-mat-005',  50, 'pcs', 4, 'production', 'PD-组装测试',   30.00, 'POS-PWR-BAT-01',   0.00, 1, 6,  NOW(3));

-- ============================================================
-- PWR-2026-208: 智能电表集抄系统 (PRD-AM-001)
-- 项目ID: PRJ26061900d0  产品ID: am-prd-001
-- ============================================================
SET @bom208 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom208, 'am-prd-001', 'BOM-208-001', '1.0', 'active', 1,
  'PWR-2026-208: 智能电表集抄系统BOM，单相/三相+集中器',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom208, 'SS-METER',  '采集', 1, '智能电表', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'SS-COMM',   '通信', 2, 'GPRS模块', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'SS-CONC',   '集中', 3, '集中器+采集器', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom208, 'am-mat-001',  200, 'pcs', 4, 'production', 'AM-检定',  15.00, 'POS-METER-1P-01',  0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'am-mat-002',  50,  'pcs', 4, 'production', 'AM-检定',  20.00, 'POS-METER-3P-01',  0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'am-mat-003',  10,  'pcs', 4, 'production', 'AM-组装',  60.00, 'POS-CONC-01',      0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'am-mat-004',  20,  'pcs', 4, 'production', 'AM-组装',  30.00, 'POS-CONC-COLL-01', 0.00, 0, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom208, 'am-mat-005',  10,  'pcs', 4, 'production', 'AM-组装',  15.00, 'POS-COMM-GPRS-01', 0.00, 1, 5,  NOW(3));

-- ============================================================
-- PWR-2026-209: 新能源储能并网监控 (PRD-ES-001)
-- 项目ID: PRJ26061900d1  产品ID: es-prd-001
-- ============================================================
SET @bom209 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom209, 'es-prd-001', 'BOM-209-001', '1.0', 'active', 1,
  'PWR-2026-209: 新能源储能并网监控系统BOM，PCS+BMS+EMS',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom209, 'SS-PCS',  'PCS',  1, '储能变流器+功率模块', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'SS-BMS',  'BMS',  2, 'BMS模块', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'SS-EMS',  'EMS',  3, '能量管理平台', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'SS-COMM', '通信', 4, '光纤交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'SS-CAB',  '柜体', 5, '电池柜+隔离变压器', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-001',  4,  'pcs', 4, 'production', 'ES-组装调试',  300.00, 'POS-PCS-01',       0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-007',  8,  'pcs', 4, 'production', 'ES-组装调试',   60.00, 'POS-PCS-PM-01',     0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-002',  2,  'set', 4, 'production', 'ES-组装调试',  240.00, 'POS-BMS-01',       0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-003',  1,  'set', 4, 'production', 'ES-软件部署',  360.00, 'POS-EMS-01',       0.00, 1, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-004',  3,  'pcs', 4, 'production', 'ES-网络调试',    60.00, 'POS-COMM-FIB-01',   0.00, 1, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-005',  4,  'pcs', 4, 'production', 'ES-柜体装配',  480.00, 'POS-CAB-BATCAB-01', 0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom209, 'es-mat-006',  2,  'pcs', 4, 'production', 'ES-组装调试',   90.00, 'POS-CAB-TRANS-01',  0.00, 0, 7,  NOW(3));

-- ============================================================
-- PWR-2026-210: 电力调度数据网 (PRD-DN-001)
-- 项目ID: PRJ26061900d2  产品ID: dn-prd-001
-- ============================================================
SET @bom210 = REPLACE(UUID(), '-', '');
INSERT IGNORE INTO boms (id, product_id, bom_no, version, status, is_active, remark, created_at, updated_at)
VALUES (@bom210, 'dn-prd-001', 'BOM-210-001', '1.0', 'active', 1,
  'PWR-2026-210: 电力调度数据网设备BOM，路由+交换+加密',
  NOW(3), NOW(3));

INSERT IGNORE INTO bom_subsystems (id, bom_id, code, name, sort_order, remark, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom210, 'SS-ROUTE',  '路由', 1, '核心路由器+防火墙', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'SS-SWITCH', '交换', 2, '接入交换机+汇聚交换机', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'SS-ENCRYPT', '加密', 3, '纵向加密装置', NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'SS-POWER',   '电源', 4, '电源模块', NOW(3));

INSERT IGNORE INTO bom_items (id, bom_id, material_id, quantity, unit, level, process_stage, sub_process, labor_minutes, position_no, scrap_rate, is_key_part, sort_order, created_at) VALUES
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-001',  2,  'pcs', 4, 'production', 'DN-配置调试',  180.00, 'POS-ROUTE-01',      0.00, 1, 1,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-006',  2,  'pcs', 4, 'production', 'DN-配置调试',  120.00, 'POS-ROUTE-FW-01',   0.00, 1, 2,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-002',  6,  'pcs', 4, 'production', 'DN-配置调试',   60.00, 'POS-SW-ASW-01',     0.00, 1, 3,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-007',  2,  'pcs', 4, 'production', 'DN-配置调试',   90.00, 'POS-SW-48-01',      0.00, 0, 4,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-003',  4,  'pcs', 4, 'production', 'DN-配置调试',   90.00, 'POS-ENC-01',       0.00, 1, 5,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-004',  6,  'pcs', 4, 'production', 'DN-组装测试',   30.00, 'POS-PWR-MOD-01',    0.00, 1, 6,  NOW(3)),
(REPLACE(UUID(), '-', ''), @bom210, 'dn-mat-005',  20, 'pcs', 4, 'production', 'DN-布线',        15.00, 'POS-FIBER-01',      0.50, 0, 7,  NOW(3));

-- ============================================================
-- 验证汇总
-- ============================================================
SELECT 'BOM汇总' AS message,
  (SELECT COUNT(*) FROM boms WHERE bom_no LIKE 'BOM-%') AS bom_count,
  (SELECT COUNT(*) FROM bom_subsystems WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%')) AS subsystem_count,
  (SELECT COUNT(*) FROM bom_items WHERE bom_id IN (SELECT id FROM boms WHERE bom_no LIKE 'BOM-%')) AS item_count;

SELECT '按产品统计BOM行数' AS message,
  p.code AS product_code,
  p.name AS product_name,
  b.bom_no,
  (SELECT COUNT(*) FROM bom_items bi WHERE bi.bom_id = b.id) AS item_count
FROM boms b
JOIN products p ON b.product_id = p.id
WHERE b.bom_no LIKE 'BOM-%'
ORDER BY b.bom_no;
