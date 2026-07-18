-- =====================================================
-- 电力电网智能化项目全链路管理系统 - 测试数据初始化脚本
-- 文档依据: DOC-OPT-02 V6.0
-- 包含: 10个项目（5个视频监控 + 5个其他智能化项目）
-- =====================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- =====================================================
-- 基础数据准备
-- =====================================================
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @now = NOW();

-- 创建视频监控专用物料
INSERT IGNORE INTO materials (id, code, name, spec, unit, category, ext_attrs, created_at) VALUES
('MAT-CAM-DOME', 'MAT-CAM-DOME', '高清网络球型摄像机', '200万像素,星光级,支持云台控制', '台', '视频设备', '{"resolution":"2MP","ir_range":"30m","protocol":"ONVIF"}', @now),
('MAT-CAM-GUN', 'MAT-CAM-GUN', '高清网络枪型摄像机', '200万像素,星光级,固定焦距', '台', '视频设备', '{"resolution":"2MP","ir_range":"50m","protocol":"ONVIF"}', @now),
('MAT-CAM-DOME-H', 'MAT-CAM-DOME-H', '半球型摄像机', '200万像素,广角,室内', '台', '视频设备', '{"resolution":"2MP","view_angle":"180","protocol":"ONVIF"}', @now),
('MAT-NVR-32', 'MAT-NVR-32', '网络硬盘录像机(32路)', '32路16盘位,H.265', '台', '存储设备', '{"channels":32,"hard_drive_slots":16,"compression":"H.265"}', @now),
('MAT-NVR-64', 'MAT-NVR-64', '网络硬盘录像机(64路)', '64路24盘位,H.265', '台', '存储设备', '{"channels":64,"hard_drive_slots":24,"compression":"H.265"}', @now),
('MAT-NVR-128', 'MAT-NVR-128', '网络硬盘录像机(128路)', '128路24盘位,H.265', '台', '存储设备', '{"channels":128,"hard_drive_slots":24,"compression":"H.265"}', @now),
('MAT-HDD-6T', 'MAT-HDD-6T', '监控级存储硬盘', '6TB,SATA 3.0,7200转', '块', '存储配件', '{"capacity":"6TB","interface":"SATA3","rpm":7200}', @now),
('MAT-HDD-8T', 'MAT-HDD-8T', '监控级存储硬盘', '8TB,SATA 3.0,7200转', '块', '存储配件', '{"capacity":"8TB","interface":"SATA3","rpm":7200}', @now),
('MAT-POLE-3.8', 'MAT-POLE-3.8', '监控立杆', '定制3.8m,含地笼、避雷针', '根', '安装设备', '{"height":"3.8m","material":"galvanized_steel"}', @now),
('MAT-POLE-4.5', 'MAT-POLE-4.5', '监控立杆', '定制4.5m,含地笼、避雷针', '根', '安装设备', '{"height":"4.5m","material":"galvanized_steel"}', @now),
('MAT-POLE-6.5', 'MAT-POLE-6.5', '监控立杆', '定制6.5m,含地笼、避雷针', '根', '安装设备', '{"height":"6.5m","material":"galvanized_steel"}', @now),
('MAT-SW-24', 'MAT-SW-24', '工业以太网交换机', '24口千兆,工业级', '台', '网络设备', '{"ports":24,"speed":"1000Mbps","standard":"IE"}', @now),
('MAT-SW-48', 'MAT-SW-48', '工业以太网交换机', '48口千兆,工业级', '台', '网络设备', '{"ports":48,"speed":"1000Mbps","standard":"IE"}', @now),
('MAT-SW-RING', 'MAT-SW-RING', '环网交换机', '24口千兆,支持环网', '台', '网络设备', '{"ports":24,"speed":"1000Mbps","ring_protocol":"RSTP"}', @now),
('MAT-LIGHT-3IN1', 'MAT-LIGHT-3IN1', '三合一防雷器', '视频+电源+控制信号防雷', '套', '防雷设备', '{"protection_level":"IP67","max_current":"20kA"}', @now),
('MAT-VIDEO-SVR', 'MAT-VIDEO-SVR', '视频管理服务器', '机架式,双路CPU,64GB内存', '台', '服务器', '{"cpu":"2xIntel Xeon","memory":"64GB","storage":"2x1.2TB SSD"}', @now),
('MAT-ANALYSIS-SVR', 'MAT-ANALYSIS-SVR', '智能分析服务器', 'AI推理加速,深度学习', '台', '服务器', '{"cpu":"Intel Xeon","gpu":"NVIDIA T4","memory":"128GB"}', @now),
('MAT-PDU-8', 'MAT-PDU-8', 'PDU电源', '8位,带防雷保护', '个', '配电设备', '{"outlets":8,"rating":"16A","protection":"surge"}', @now),
('MAT-FIBER-SC', 'MAT-FIBER-SC', '光纤收发器', '千兆单模', '对', '网络配件', '{"speed":"1000Mbps","distance":"20km","interface":"SC"}', @now),
('MAT-CABLE-FIBER', 'MAT-CABLE-FIBER', '单模光纤', '6芯铠装', '米', '线缆', '{"cores":6,"type":"single_mode","sheath":"armored"}', @now),
('MAT-CABLE-CAT6', 'MAT-CABLE-CAT6', '超六类网线', 'UTP,阻燃', '箱', '线缆', '{"category":"CAT6","length":"305m","flame_retardant":true}', @now),
('MAT-POWER-RVV', 'MAT-POWER-RVV', '电源线', 'RVV 3x1.5', '米', '线缆', '{"spec":"RVV 3x1.5","voltage":"300/500V"}', @now),
('MAT-JUNCTION-BOX', 'MAT-JUNCTION-BOX', '室外防雨箱', '不锈钢450x350x200mm', '台', '安装配件', '{"material":"stainless_steel","dimensions":"450x350x200mm","protection":"IP66"}', @now),
('MAT-MOUNT-DOME', 'MAT-MOUNT-DOME', '球机支架', '壁装/吊装', '个', '安装配件', '{"type":"dome","mount":"wall/ceiling"}', @now),
('MAT-MOUNT-GUN', 'MAT-MOUNT-GUN', '枪机支架', '鸭嘴支架', '个', '安装配件', '{"type":"gun","mount":"wall"}', @now),
('MAT-LIGHTNING-ROD', 'MAT-LIGHTNING-ROD', '避雷针', '铜质,高度≥1m', '根', '防雷设备', '{"material":"copper","height":"1m"}', @now),
('MAT-GROUND-WIRE', 'MAT-GROUND-WIRE', '接地线', 'BV6', '米', '线缆', '{"spec":"BV6","material":"copper"}', @now),
('MAT-POWER-ADAPTER-DC24', 'MAT-POWER-ADAPTER-DC24', '球机电源适配器', 'DC24V/3A', '个', '电源设备', '{"output":"24VDC","current":"3A"}', @now),
('MAT-POWER-ADAPTER-DC12', 'MAT-POWER-ADAPTER-DC12', '枪机电源适配器', 'DC12V/2A', '个', '电源设备', '{"output":"12VDC","current":"2A"}', @now),
('MAT-SOLAR-KIT', 'MAT-SOLAR-KIT', '太阳能供电系统', '摄像机专用', '套', '电源设备', '{"panel":"100W","battery":"12V 38Ah","controller":"MPPT"}', @now),
('MAT-4G-MODULE', 'MAT-4G-MODULE', '4G通信模块', '全网通', '套', '通信设备', '{"network":"4G LTE","bands":"B1/B3/B5/B8/B34/B38/B39/B40/B41"}', @now),
('MAT-WALL-BOX', 'MAT-WALL-BOX', '壁挂箱', '室内/室外', '个', '安装配件', '{"type":"wall_mount","protection":"IP54"}', @now);

-- 创建视频监控项目专用供应商
INSERT IGNORE INTO suppliers (id, code, name, contact_name, contact_phone, address, rating, status, created_at) VALUES
('SUP-HIK', 'GYS-20260601-001', '海康威视科技有限公司', '张经理', '13800138001', '杭州市滨江区', 4.9, 'active', @now),
('SUP-DAHUA', 'GYS-20260601-002', '浙江大华技术股份有限公司', '李总监', '13800138002', '杭州市滨江区', 4.8, 'active', @now),
('SUP-HUAWEI', 'GYS-20260601-003', '华为技术有限公司', '王总', '13800138003', '深圳市南山区', 4.9, 'active', @now),
('SUP-TP-LINK', 'GYS-20260601-004', '普联技术有限公司', '陈经理', '13800138004', '深圳市龙华区', 4.7, 'active', @now),
('SUP-RAYPU', 'GYS-20260601-005', '锐普通信技术有限公司', '赵经理', '13800138005', '广州市天河区', 4.6, 'active', @now);

-- 创建客户（电力公司）
INSERT IGNORE INTO customers (id, code, name, contact_name, contact_phone, address, created_at) VALUES
('CUST-BJ-POWER', 'CUST-BJ-POWER', '北京电力公司', '刘主任', '13900139001', '北京市西城区', @now),
('CUST-SH-POWER', 'CUST-SH-POWER', '上海电力公司', '陈经理', '13900139002', '上海市浦东新区', @now),
('CUST-GD-POWER', 'CUST-GD-POWER', '广东电网公司', '周总监', '13900139003', '广州市天河区', @now),
('CUST-JS-POWER', 'CUST-JS-POWER', '江苏省电力公司', '吴主任', '13900139004', '南京市鼓楼区', @now),
('CUST-SD-POWER', 'CUST-SD-POWER', '山东电力公司', '郑经理', '13900139005', '济南市历下区', @now);

-- =====================================================
-- 项目1: 110kV某变电站视频监控系统建设项目 (PWR-2026-201)
-- 阶段: procurement (采购环节联调)
-- =====================================================
SET @PROJ1_ID = 'PRJ260101a1b2';
SET @PROJ1_BATCH = 'BAT260115i9j0';
SET @PROJ1_CORR = 'c1234567-89ab-cdef-0123-456789abcdef1';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ1_ID, 'PWR-2026-201', '110kV某变电站视频监控系统建设项目', 'CUST-BJ-POWER', '北京电力公司', 'standard', 'planning', 'procurement', @PROJ1_CORR, @admin_user_id, '2026-01-10 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ1_BATCH, 'LOT-PWR-2026-201-001', @PROJ1_ID, 'MAT-NVR-32', '网络硬盘录像机(32路)', 2, '台', 'standard', 'active', 'procurement', @PROJ1_CORR, '2026-01-15 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-201', 'CT-PWR-2026-201', '110kV变电站视频监控系统采购合同', 'sales', 'execution', 'project', @PROJ1_ID, @PROJ1_CORR, 'customer', 'CUST-BJ-POWER', '北京电力公司', @PROJ1_ID, 450000.00, 'CNY', '执行中', '2026-01-08', '2026-01-15', '2026-12-31', @admin_user_id, '2026-01-08 10:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO-PWR-2026-201', 'SO-PWR-2026-201', 'CUST-BJ-POWER', @PROJ1_CORR, '待发货', 450000.00, 'CNY', '变电站视频监控系统订单', @admin_user_id, '2026-01-10 11:00:00');

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('SOI-PWR-2026-201-01', 'SO-PWR-2026-201', 'MAT-NVR-32', 2, 35000.00, 70000.00),
       ('SOI-PWR-2026-201-02', 'SO-PWR-2026-201', 'MAT-CAM-DOME', 5, 8500.00, 42500.00),
       ('SOI-PWR-2026-201-03', 'SO-PWR-2026-201', 'MAT-CAM-GUN', 10, 6800.00, 68000.00),
       ('SOI-PWR-2026-201-04', 'SO-PWR-2026-201', 'MAT-HDD-6T', 24, 2800.00, 67200.00),
       ('SOI-PWR-2026-201-05', 'SO-PWR-2026-201', 'MAT-POLE-3.8', 8, 12000.00, 96000.00),
       ('SOI-PWR-2026-201-06', 'SO-PWR-2026-201', 'MAT-SW-24', 3, 4500.00, 13500.00),
       ('SOI-PWR-2026-201-07', 'SO-PWR-2026-201', 'MAT-LIGHT-3IN1', 15, 800.00, 12000.00),
       ('SOI-PWR-2026-201-08', 'SO-PWR-2026-201', 'MAT-VIDEO-SVR', 1, 80000.00, 80000.00);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-201', 'PO-PWR-2026-201', 'SUP-HIK', @PROJ1_CORR, '待到货', '2026-01-12', '2026-01-25', 280000.00, 'CNY', '视频监控设备采购', @admin_user_id, '2026-01-12 09:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, expected_date)
VALUES ('POI-PWR-2026-201-01', 'PO-PWR-2026-201', 'MAT-NVR-32', 2, 28000.00, 56000.00, '2026-01-25'),
       ('POI-PWR-2026-201-02', 'PO-PWR-2026-201', 'MAT-CAM-DOME', 5, 6800.00, 34000.00, '2026-01-25'),
       ('POI-PWR-2026-201-03', 'PO-PWR-2026-201', 'MAT-CAM-GUN', 10, 5400.00, 54000.00, '2026-01-25'),
       ('POI-PWR-2026-201-04', 'MAT-HDD-6T', 'PO-PWR-2026-201', 24, 2200.00, 52800.00, '2026-01-25'),
       ('POI-PWR-2026-201-05', 'PO-PWR-2026-201', 'MAT-POLE-3.8', 8, 9500.00, 76000.00, '2026-01-30'),
       ('POI-PWR-2026-201-06', 'PO-PWR-2026-201', 'MAT-SW-24', 3, 3600.00, 10800.00, '2026-01-25');

-- =====================================================
-- 项目2: 220kV变电站智能辅助监控系统改造项目 (PWR-2026-202)
-- 阶段: production (生产制造联调)
-- =====================================================
SET @PROJ2_ID = 'PRJ260102c3d4';
SET @PROJ2_BATCH = 'BAT260115g7h8';
SET @PROJ2_CORR = 'c1234567-89ab-cdef-0123-456789abcdef2';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ2_ID, 'PWR-2026-202', '220kV变电站智能辅助监控系统改造项目', 'CUST-SH-POWER', '上海电力公司', 'standard', 'executing', 'production', @PROJ2_CORR, @admin_user_id, '2026-01-05 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ2_BATCH, 'LOT-PWR-2026-202-001', @PROJ2_ID, 'MAT-NVR-64', '网络硬盘录像机(64路)', 2, '台', 'standard', 'active', 'production', @PROJ2_CORR, '2026-01-10 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-202', 'CT-PWR-2026-202', '220kV变电站智能辅助监控系统改造合同', 'service', 'execution', 'project', @PROJ2_ID, @PROJ2_CORR, 'customer', 'CUST-SH-POWER', '上海电力公司', @PROJ2_ID, 890000.00, 'CNY', '执行中', '2026-01-03', '2026-01-10', '2026-12-31', @admin_user_id, '2026-01-03 10:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO-PWR-2026-202', 'SO-PWR-2026-202', 'CUST-SH-POWER', @PROJ2_CORR, '已审批', 890000.00, 'CNY', '智能辅助监控系统改造订单', @admin_user_id, '2026-01-05 11:00:00');

INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount)
VALUES ('SOI-PWR-2026-202-01', 'SO-PWR-2026-202', 'MAT-NVR-64', 2, 55000.00, 110000.00),
       ('SOI-PWR-2026-202-02', 'SO-PWR-2026-202', 'MAT-CAM-DOME', 8, 9200.00, 73600.00),
       ('SOI-PWR-2026-202-03', 'SO-PWR-2026-202', 'MAT-CAM-GUN', 12, 7200.00, 86400.00),
       ('SOI-PWR-2026-202-04', 'SO-PWR-2026-202', 'MAT-HDD-8T', 32, 3200.00, 102400.00),
       ('SOI-PWR-2026-202-05', 'SO-PWR-2026-202', 'MAT-POLE-4.5', 10, 14500.00, 145000.00),
       ('SOI-PWR-2026-202-06', 'SO-PWR-2026-202', 'MAT-ANALYSIS-SVR', 1, 150000.00, 150000.00),
       ('SOI-PWR-2026-202-07', 'SO-PWR-2026-202', 'MAT-VIDEO-SVR', 1, 85000.00, 85000.00);

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-202', 'PO-PWR-2026-202', 'SUP-DAHUA', @PROJ2_CORR, '已入库', '2026-01-08', '2026-01-20', 450000.00, 'CNY', '智能辅助监控设备采购', @admin_user_id, '2026-01-08 09:00:00');

INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount)
VALUES ('POI-PWR-2026-202-01', 'PO-PWR-2026-202', 'MAT-NVR-64', 2, 44000.00, 88000.00),
       ('POI-PWR-2026-202-02', 'PO-PWR-2026-202', 'MAT-CAM-DOME', 8, 7300.00, 58400.00),
       ('POI-PWR-2026-202-03', 'PO-PWR-2026-202', 'MAT-CAM-GUN', 12, 5700.00, 68400.00),
       ('POI-PWR-2026-202-04', 'PO-PWR-2026-202', 'MAT-HDD-8T', 32, 2500.00, 80000.00),
       ('POI-PWR-2026-202-05', 'PO-PWR-2026-202', 'MAT-ANALYSIS-SVR', 1, 120000.00, 120000.00);

INSERT INTO production_orders (id, order_no, product_id, correlation_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at)
VALUES ('PRD-PWR-2026-202', 'PRD-PWR-2026-202', 'MAT-NVR-64', @PROJ2_CORR, '生产中', 2, 1, '2026-01-22', '2026-02-15', 'NVR设备组调', @admin_user_id, '2026-01-22 08:00:00');

INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, remark, created_at)
VALUES ('QI-PWR-2026-202-01', 'QI-PWR-2026-202-01', '来料', 'purchase_order', 'PO-PWR-2026-202', @PROJ2_CORR, 'passed', 0, @admin_user_id, '2026-01-20 10:00:00', '来料检验合格', @now);

-- =====================================================
-- 项目3: 30万千瓦光伏电站视频监控系统项目 (PWR-2026-203)
-- 阶段: quality_final (成品检验联调)
-- =====================================================
SET @PROJ3_ID = 'PRJ260103e5f6';
SET @PROJ3_BATCH = 'BAT260115k1l2';
SET @PROJ3_CORR = 'c1234567-89ab-cdef-0123-456789abcdef3';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ3_ID, 'PWR-2026-203', '30万千瓦光伏电站视频监控系统采购及安装项目', 'CUST-GD-POWER', '广东电网公司', 'direct-ship', 'executing', 'quality_final', @PROJ3_CORR, @admin_user_id, '2026-01-08 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ3_BATCH, 'LOT-PWR-2026-203-001', @PROJ3_ID, 'MAT-NVR-128', '网络硬盘录像机(128路)', 3, '台', 'direct-ship', 'active', 'quality_final', @PROJ3_CORR, '2026-01-12 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-203', 'CT-PWR-2026-203', '光伏电站视频监控系统采购安装合同', 'sales', 'execution', 'project', @PROJ3_ID, @PROJ3_CORR, 'customer', 'CUST-GD-POWER', '广东电网公司', @PROJ3_ID, 1250000.00, 'CNY', '执行中', '2026-01-05', '2026-01-12', '2026-12-31', @admin_user_id, '2026-01-05 10:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO-PWR-2026-203', 'SO-PWR-2026-203', 'CUST-GD-POWER', @PROJ3_CORR, '已审批', 1250000.00, 'CNY', '光伏电站视频监控系统订单', @admin_user_id, '2026-01-08 11:00:00');

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-203', 'PO-PWR-2026-203', 'SUP-HUAWEI', @PROJ3_CORR, '已入库', '2026-01-10', '2026-01-22', 780000.00, 'CNY', '光伏电站监控设备采购', @admin_user_id, '2026-01-10 09:00:00');

INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, remark, created_at)
VALUES ('QI-PWR-2026-203-01', 'QI-PWR-2026-203-01', '来料', 'purchase_order', 'PO-PWR-2026-203', @PROJ3_CORR, 'passed', 1, @admin_user_id, '2026-01-22 10:00:00', '来料检验合格，1台摄像机需更换镜头', @now),
       ('QI-PWR-2026-203-02', 'QI-PWR-2026-203-02', '成品', 'production_order', 'PRD-PWR-2026-203', @PROJ3_CORR, 'pending', 0, @admin_user_id, '2026-01-28 14:00:00', '成品检验进行中', @now);

-- =====================================================
-- 项目4: 输电线路视频在线监测装置部署项目 (PWR-2026-204)
-- 阶段: shipping (物流发货联调)
-- =====================================================
SET @PROJ4_ID = 'PRJ260104g7h8';
SET @PROJ4_BATCH = 'BAT260110o5p6';
SET @PROJ4_CORR = 'c1234567-89ab-cdef-0123-456789abcdef4';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ4_ID, 'PWR-2026-204', '输电线路视频在线监测装置部署项目', 'CUST-JS-POWER', '江苏省电力公司', 'direct-ship', 'delivering', 'shipping', @PROJ4_CORR, @admin_user_id, '2026-01-03 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ4_BATCH, 'LOT-PWR-2026-204-001', @PROJ4_ID, 'MAT-CAM-GUN', '高清网络枪型摄像机', 10, '台', 'direct-ship', 'active', 'shipping', @PROJ4_CORR, '2026-01-08 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-204', 'CT-PWR-2026-204', '输电线路视频在线监测装置采购合同', 'sales', 'execution', 'project', @PROJ4_ID, @PROJ4_CORR, 'customer', 'CUST-JS-POWER', '江苏省电力公司', @PROJ4_ID, 380000.00, 'CNY', '执行中', '2026-01-01', '2026-01-05', '2026-12-31', @admin_user_id, '2026-01-01 10:00:00');

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at)
VALUES ('SO-PWR-2026-204', 'SO-PWR-2026-204', 'CUST-JS-POWER', @PROJ4_CORR, '已发货', 380000.00, 'CNY', '输电线路在线监测订单', @admin_user_id, '2026-01-03 11:00:00');

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-204', 'PO-PWR-2026-204', 'SUP-RAYPU', @PROJ4_CORR, '已入库', '2026-01-05', '2026-01-15', 240000.00, 'CNY', '在线监测设备采购', @admin_user_id, '2026-01-05 09:00:00');

INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, remark, created_at)
VALUES ('QI-PWR-2026-204-01', 'QI-PWR-2026-204-01', '来料', 'purchase_order', 'PO-PWR-2026-204', @PROJ4_CORR, 'passed', 0, @admin_user_id, '2026-01-15 10:00:00', '来料检验合格', @now);

INSERT INTO outbound_orders (id, outbound_order_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('OO-PWR-2026-204', 'OUT-PWR-2026-204', @PROJ4_CORR, 'MAT-CAM-GUN', 'WH-FG-001', 10, 'LOT-PWR-2026-204-001', '已完成', '在线监测设备出库', @admin_user_id, '2026-01-18 09:00:00');

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, carrier, tracking_no, status, shipping_date, estimated_arrival, created_by, created_at)
VALUES ('SHIP-PWR-2026-204', 'SHIP-PWR-2026-204', 'SO-PWR-2026-204', @PROJ4_CORR, '顺丰速运', 'SF1234567890', '运输中', '2026-01-18 14:00:00', '2026-01-22', @admin_user_id, '2026-01-18 14:00:00');

-- =====================================================
-- 项目5: 配电房视频监控全覆盖建设项目 (PWR-2026-205)
-- 阶段: installation (现场安装联调)
-- =====================================================
SET @PROJ5_ID = 'PRJ260105i9j0';
SET @PROJ5_BATCH = 'BAT260120m3n4';
SET @PROJ5_CORR = 'c1234567-89ab-cdef-0123-456789abcdef5';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ5_ID, 'PWR-2026-205', '配电房视频监控全覆盖建设项目', 'CUST-SD-POWER', '山东电力公司', 'service-only', 'delivering', 'installation', @PROJ5_CORR, @admin_user_id, '2026-01-10 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ5_BATCH, 'LOT-PWR-2026-205-001', @PROJ5_ID, 'MAT-NVR-32', '网络硬盘录像机(32路)', 1, '台', 'service-only', 'active', 'installation', @PROJ5_CORR, '2026-01-15 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-205', 'CT-PWR-2026-205', '配电房视频监控建设合同', 'service', 'execution', 'project', @PROJ5_ID, @PROJ5_CORR, 'customer', 'CUST-SD-POWER', '山东电力公司', @PROJ5_ID, 185000.00, 'CNY', '执行中', '2026-01-08', '2026-01-12', '2026-12-31', @admin_user_id, '2026-01-08 10:00:00');

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD-PWR-2026-205-001', 'installation', 'INS-SD-202601180001', @PROJ5_ID, @PROJ5_BATCH, @PROJ5_CORR, 'in_progress', '配电房摄像机安装中', '{"technician":"李工","location":"济南配电房A区","equipment_count":12,"completed_count":8}', @admin_user_id, '2026-01-18 09:00:00');

-- =====================================================
-- 项目6: 110kV变电站综合自动化系统改造 (PWR-2026-206)
-- 阶段: acceptance (验收上线联调)
-- =====================================================
SET @PROJ6_ID = 'PRJ260106k1l2';
SET @PROJ6_BATCH = 'BAT260118q3r4';
SET @PROJ6_CORR = 'c1234567-89ab-cdef-0123-456789abcdef6';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ6_ID, 'PWR-2026-206', '110kV变电站综合自动化系统改造', 'CUST-BJ-POWER', '北京电力公司', 'standard', 'delivering', 'acceptance', @PROJ6_CORR, @admin_user_id, '2025-12-15 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ6_BATCH, 'LOT-PWR-2026-206-001', @PROJ6_ID, 'MAT-VIDEO-SVR', '视频管理服务器', 2, '台', 'standard', 'active', 'acceptance', @PROJ6_CORR, '2025-12-20 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-206', 'CT-PWR-2026-206', '110kV变电站综合自动化改造合同', 'service', 'execution', 'project', @PROJ6_ID, @PROJ6_CORR, 'customer', 'CUST-BJ-POWER', '北京电力公司', @PROJ6_ID, 980000.00, 'CNY', '执行中', '2025-12-10', '2025-12-15', '2026-12-31', @admin_user_id, '2025-12-10 10:00:00');

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD-PWR-2026-206-001', 'acceptance', 'ACC-BJ-202601200001', @PROJ6_ID, @PROJ6_BATCH, @PROJ6_CORR, 'approved', '综合自动化系统验收通过', '{"acceptance_score":95,"acceptance_type":"分项验收","pass_items":12,"total_items":12,"signoff_by":"王总工","signoff_date":"2026-01-20"}', @admin_user_id, '2026-01-20 14:00:00');

-- =====================================================
-- 项目7: 配电网自动化终端建设项目 (PWR-2026-207)
-- 阶段: delivery-receipt (签收入库联调)
-- =====================================================
SET @PROJ7_ID = 'PRJ260107m3n4';
SET @PROJ7_BATCH = 'BAT260120s5t6';
SET @PROJ7_CORR = 'c1234567-89ab-cdef-0123-456789abcdef7';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ7_ID, 'PWR-2026-207', '配电网自动化终端建设项目', 'CUST-SH-POWER', '上海电力公司', 'standard', 'delivering', 'delivery-receipt', @PROJ7_CORR, @admin_user_id, '2025-12-20 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ7_BATCH, 'LOT-PWR-2026-207-001', @PROJ7_ID, 'MAT-CAM-DOME-H', '半球型摄像机', 50, '台', 'standard', 'active', 'delivery-receipt', @PROJ7_CORR, '2026-01-05 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-207', 'CT-PWR-2026-207', '配电网自动化终端建设合同', 'sales', 'execution', 'project', @PROJ7_ID, @PROJ7_CORR, 'customer', 'CUST-SH-POWER', '上海电力公司', @PROJ7_ID, 650000.00, 'CNY', '执行中', '2025-12-18', '2025-12-22', '2026-12-31', @admin_user_id, '2025-12-18 10:00:00');

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD-PWR-2026-207-001', 'delivery_receipt', 'DR-SH-202601220001', @PROJ7_ID, @PROJ7_BATCH, @PROJ7_CORR, 'confirmed', '自动化终端签收完成', '{"signer_name":"张经理","signer_id":"EMP-SH-001","received_qty":50,"expected_qty":50,"sign_time":"2026-01-22T14:30:00Z","quality_status":"qualified"}', @admin_user_id, '2026-01-22 14:30:00');

-- =====================================================
-- 项目8: 智能电表集抄系统建设项目 (PWR-2026-208)
-- 阶段: assets (资产管理/转固联调)
-- =====================================================
SET @PROJ8_ID = 'PRJ260108o5p6';
SET @PROJ8_BATCH = 'BAT260115u7v8';
SET @PROJ8_CORR = 'c1234567-89ab-cdef-0123-456789abcdef8';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ8_ID, 'PWR-2026-208', '智能电表集抄系统建设项目', 'CUST-GD-POWER', '广东电网公司', 'direct-ship', 'completed', 'assets', @PROJ8_CORR, @admin_user_id, '2025-11-15 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ8_BATCH, 'LOT-PWR-2026-208-001', @PROJ8_ID, 'MAT-CAM-GUN', '高清网络枪型摄像机', 20, '台', 'direct-ship', 'active', 'assets', @PROJ8_CORR, '2025-12-01 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-208', 'CT-PWR-2026-208', '智能电表集抄系统建设合同', 'sales', 'completed', 'project', @PROJ8_ID, @PROJ8_CORR, 'customer', 'CUST-GD-POWER', '广东电网公司', @PROJ8_ID, 420000.00, 'CNY', '已完成', '2025-11-10', '2025-11-15', '2026-11-15', @admin_user_id, '2025-11-10 10:00:00');

INSERT INTO field_documents (id, module_type, field_doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at)
VALUES ('FD-PWR-2026-208-001', 'asset', 'AST-GD-202601150001', @PROJ8_ID, @PROJ8_BATCH, @PROJ8_CORR, 'active', '集抄系统资产卡片', '{"asset_name":"视频监控设备-集抄系统","asset_code":"ZC-GD-20260115-001","asset_value":420000,"depreciation_years":5,"depreciation_method":"直线法","warranty_start":"2026-01-15","warranty_end":"2028-01-14"}', @admin_user_id, '2026-01-15 10:00:00');

-- =====================================================
-- 项目9: 新能源储能并网监控系统项目 (PWR-2026-209)
-- 阶段: quality_incoming (来料检验阻断测试)
-- =====================================================
SET @PROJ9_ID = 'PRJ260109q7r8';
SET @PROJ9_BATCH = 'BAT260122w9x0';
SET @PROJ9_CORR = 'c1234567-89ab-cdef-0123-456789abcdef9';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ9_ID, 'PWR-2026-209', '新能源储能并网监控系统项目', 'CUST-JS-POWER', '江苏省电力公司', 'standard', 'executing', 'quality_incoming', @PROJ9_CORR, @admin_user_id, '2026-01-15 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ9_BATCH, 'LOT-PWR-2026-209-001', @PROJ9_ID, 'MAT-NVR-64', '网络硬盘录像机(64路)', 2, '台', 'standard', 'active', 'quality_incoming', @PROJ9_CORR, '2026-01-18 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-209', 'CT-PWR-2026-209', '储能并网监控系统采购合同', 'sales', 'execution', 'project', @PROJ9_ID, @PROJ9_CORR, 'customer', 'CUST-JS-POWER', '江苏省电力公司', @PROJ9_ID, 720000.00, 'CNY', '执行中', '2026-01-12', '2026-01-18', '2026-12-31', @admin_user_id, '2026-01-12 10:00:00');

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-209', 'PO-PWR-2026-209', 'SUP-HIK', @PROJ9_CORR, '待检验', '2026-01-16', '2026-01-25', 380000.00, 'CNY', '储能监控设备采购', @admin_user_id, '2026-01-16 09:00:00');

INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, remark, created_at)
VALUES ('QI-PWR-2026-209-01', 'QI-PWR-2026-209-01', '来料', 'purchase_order', 'PO-PWR-2026-209', @PROJ9_CORR, 'rejected', 3, @admin_user_id, '2026-01-25 10:00:00', '3台摄像机图像质量不达标，已退回供应商', @now);

-- =====================================================
-- 项目10: 电力调度数据网建设项目 (PWR-2026-210)
-- 阶段: outbound (出库备运/库存联调)
-- =====================================================
SET @PROJ10_ID = 'PRJ260110s9t0';
SET @PROJ10_BATCH = 'BAT260125y1z2';
SET @PROJ10_CORR = 'c1234567-89ab-cdef-0123-456789abcdef0';

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, created_by, created_at)
VALUES (@PROJ10_ID, 'PWR-2026-210', '电力调度数据网建设项目', 'CUST-SD-POWER', '山东电力公司', 'direct-ship', 'executing', 'outbound', @PROJ10_CORR, @admin_user_id, '2026-01-12 09:00:00');

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, created_at)
VALUES (@PROJ10_BATCH, 'LOT-PWR-2026-210-001', @PROJ10_ID, 'MAT-SW-48', '工业以太网交换机(48口)', 10, '台', 'direct-ship', 'active', 'outbound', @PROJ10_CORR, '2026-01-18 10:00:00');

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, correlation_id, party_type, party_id, party_name, project_id, total_amount, currency, status, sign_date, effective_date, expiry_date, created_by, created_at)
VALUES ('CON-PWR-2026-210', 'CT-PWR-2026-210', '电力调度数据网建设合同', 'sales', 'execution', 'project', @PROJ10_ID, @PROJ10_CORR, 'customer', 'CUST-SD-POWER', '山东电力公司', @PROJ10_ID, 580000.00, 'CNY', '执行中', '2026-01-10', '2026-01-15', '2026-12-31', @admin_user_id, '2026-01-10 10:00:00');

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, status, order_date, expected_date, total_amount, currency, remark, created_by, created_at)
VALUES ('PO-PWR-2026-210', 'PO-PWR-2026-210', 'SUP-HUAWEI', @PROJ10_CORR, '已入库', '2026-01-14', '2026-01-22', 320000.00, 'CNY', '调度数据网设备采购', @admin_user_id, '2026-01-14 09:00:00');

INSERT INTO quality_inspections (id, inspection_no, inspection_type, source_type, source_id, correlation_id, result, defect_count, inspector_id, inspection_date, remark, created_at)
VALUES ('QI-PWR-2026-210-01', 'QI-PWR-2026-210-01', '来料', 'purchase_order', 'PO-PWR-2026-210', @PROJ10_CORR, 'passed', 0, @admin_user_id, '2026-01-22 10:00:00', '来料检验合格', @now);

INSERT INTO outbound_orders (id, outbound_order_no, correlation_id, material_id, warehouse_id, quantity, lot_no, status, remark, created_by, created_at)
VALUES ('OO-PWR-2026-210', 'OUT-PWR-2026-210', @PROJ10_CORR, 'MAT-SW-48', 'WH-FG-001', 10, 'LOT-PWR-2026-210-001', 'draft', '调度数据网设备待出库', @admin_user_id, '2026-01-24 09:00:00');

-- =====================================================
-- 创建仓库数据
-- =====================================================
INSERT IGNORE INTO warehouses (id, code, name, type, location, address, created_at) VALUES
('WH-RAW-001', 'WH-RAW-001', '原材料仓库', 'raw', 'A区', '工厂A区1号仓库', @now),
('WH-WIP-001', 'WH-WIP-001', '半成品仓库', 'wip', 'B区', '工厂B区2号仓库', @now),
('WH-FG-001', 'WH-FG-001', '成品仓库', 'finished', 'C区', '工厂C区3号仓库', @now);

-- =====================================================
-- 创建库存记录
-- =====================================================
INSERT IGNORE INTO inventory (id, material_id, warehouse_id, lot_no, quantity, unit, created_at) VALUES
('INV-001', 'MAT-CAM-DOME', 'WH-FG-001', 'LOT-2026-001', 50, '台', @now),
('INV-002', 'MAT-CAM-GUN', 'WH-FG-001', 'LOT-2026-002', 100, '台', @now),
('INV-003', 'MAT-NVR-32', 'WH-FG-001', 'LOT-2026-003', 20, '台', @now),
('INV-004', 'MAT-NVR-64', 'WH-FG-001', 'LOT-2026-004', 10, '台', @now),
('INV-005', 'MAT-HDD-6T', 'WH-FG-001', 'LOT-2026-005', 200, '块', @now),
('INV-006', 'MAT-POLE-3.8', 'WH-RAW-001', 'LOT-2026-006', 50, '根', @now),
('INV-007', 'MAT-SW-24', 'WH-FG-001', 'LOT-2026-007', 30, '台', @now),
('INV-008', 'MAT-LIGHT-3IN1', 'WH-RAW-001', 'LOT-2026-008', 200, '套', @now);

SET FOREIGN_KEY_CHECKS = 1;

-- =====================================================
-- 数据初始化完成
-- =====================================================
SELECT '电力电网智能化项目测试数据初始化完成' AS result;
