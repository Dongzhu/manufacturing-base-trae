-- =====================================================
-- 制造业管理系统 - 测试数据生成脚本 (适配实际数据库结构)
-- 所有记录字段完整，无任何缺失
-- =====================================================

SET @now = NOW(3);
SET @admin_user_id = '00000000-0000-0000-0000-000000000001';
SET @default_org_id = '00000000-0000-0000-0000-000000000001';

-- =====================================================
-- 清理现有测试数据 (按依赖关系逆序删除)
-- =====================================================

DELETE FROM quality_inspections WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM outbound_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM shipment_tracks WHERE shipment_id LIKE 'TEST-SHIP-%';
DELETE FROM delivery_confirmations WHERE shipment_id LIKE 'TEST-SHIP-%';
DELETE FROM shipments WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM payments WHERE invoice_id LIKE 'TEST-INV-%';
DELETE FROM invoices WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM sales_order_items WHERE order_id LIKE 'TEST-SO-%';
DELETE FROM sales_orders WHERE order_no LIKE 'TEST-SO-%';
DELETE FROM work_reports WHERE order_id LIKE 'TEST-PO-%';
DELETE FROM production_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM purchase_order_items WHERE order_id LIKE 'TEST-PURCH-%';
DELETE FROM purchase_orders WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM bom_items WHERE bom_id LIKE 'TEST-BOM-%';
DELETE FROM boms WHERE product_id LIKE 'TEST-PROD-%';
DELETE FROM inventory_transactions WHERE transaction_no LIKE 'TEST-TRX-%';
DELETE FROM inventory WHERE material_id LIKE 'TEST-MAT-%';
DELETE FROM goods_batches WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM batch_lineage_events WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM contracts WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM approval_records WHERE entity_id LIKE 'TEST-%';
DELETE FROM field_documents WHERE project_id LIKE 'TEST-PROJ-%';
DELETE FROM project_relations WHERE source_project_id LIKE 'TEST-PROJ-%';
DELETE FROM projects WHERE code LIKE 'TEST-%';
DELETE FROM customers WHERE code LIKE 'TEST-C%';
DELETE FROM products WHERE code LIKE 'TEST-P%';
DELETE FROM materials WHERE code LIKE 'TEST-M%';
DELETE FROM suppliers WHERE code LIKE 'TEST-S%';
DELETE FROM warehouses WHERE code LIKE 'TEST-W%';

-- =====================================================
-- 一、补充主数据 (确保所有外键引用都有对应记录)
-- =====================================================

-- 1.1 补充供应商 (从3个补充到5个，字段完整)
INSERT INTO suppliers (id, code, name, contact_name, contact_phone, contact_email, address, rating, status, ext_attrs, created_by, created_at, updated_at, deleted_at) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'SUP-001', '上海精密电子有限公司', '张经理', '13800138001', 'zhang@shanghai-electronics.com', '上海市浦东新区张江高科技园区88号', 4.8, 'active', '{"level":"A","payment_terms":"30days"}', @admin_user_id, @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440002', 'SUP-002', '深圳新材料科技有限公司', '李经理', '13900139002', 'li@sz-materials.com', '深圳市南山区科技园创新大厦B座', 4.6, 'active', '{"level":"A","payment_terms":"45days"}', @admin_user_id, @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440003', 'SUP-003', '杭州电子元器件制造有限公司', '王经理', '13700137003', 'wang@hz-components.com', '杭州市滨江区高新开发区16栋', 4.5, 'active', '{"level":"B","payment_terms":"30days"}', @admin_user_id, @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440030', 'SUP-004', '苏州精密机械有限公司', '刘经理', '13600136004', 'liu@suzhou-machinery.com', '苏州市工业园区星湖街328号', 4.7, 'active', '{"level":"A","payment_terms":"60days"}', @admin_user_id, @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440031', 'SUP-005', '东莞五金制品有限公司', '陈经理', '13500135005', 'chen@dg-hardware.com', '东莞市长安镇振安东路258号', 4.3, 'active', '{"level":"B","payment_terms":"30days"}', @admin_user_id, @now, @now, NULL);

-- 1.2 电力行业专用物料 (视频监控/物联网/大数据/智能化/信息化领域)
INSERT INTO materials (id, code, name, spec, unit, category, safety_stock, ext_attrs, created_at, updated_at, deleted_at) VALUES
-- 视频监控领域物料
('550e8400-e29b-41d4-a716-446655440004', 'MAT-VS-001', '高清网络球型摄像机', '4K · H.265 · 红外30m · IP67', '台', '前端采集', 50.000, '{"resolution":"4K","compression":"H.265","ir_range":"30m","protection":"IP67"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440005', 'MAT-VS-002', '高清网络枪型摄像机', '4K · 镜头2.8-12mm · PoE', '台', '前端采集', 80.000, '{"resolution":"4K","lens":"2.8-12mm","poe":"true","protection":"IP66"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440006', 'MAT-VS-003', '网络硬盘录像机', '64路 · 8盘位 · 4K解码', '台', '存储设备', 20.000, '{"channels":"64","hdd_slots":"8","decoding":"4K","raid_support":"RAID5"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440007', 'MAT-VS-004', '视频监控服务器', '2U · 至强银牌 · 128GB · 双电源', '台', '中心设备', 10.000, '{"form_factor":"2U","cpu":"Xeon Silver","memory":"128GB","power":"redundant"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440008', 'MAT-VS-005', '监控级存储硬盘', '8TB · 7200RPM · 256MB · CMR', '块', '存储设备', 100.000, '{"capacity":"8TB","rpm":"7200","cache":"256MB","technology":"CMR"}', @now, @now, NULL),
-- 物联网领域物料
('10000000-0000-0000-0000-000000000004', 'MAT-IoT-001', '智能温度传感器', 'DS18B20 · RS485 · -40~125°C', '只', '传感件', 200.000, '{"type":"temperature","interface":"RS485","range":"-40~125C","protocol":"Modbus"}', @now, @now, NULL),
('10000000-0000-0000-0000-000000000005', 'MAT-IoT-002', '智能湿度传感器', 'SHT30 · LoRa · 0~100%RH', '只', '传感件', 150.000, '{"type":"humidity","interface":"LoRa","range":"0~100%","battery":"5years"}', @now, @now, NULL),
('10000000-0000-0000-0000-000000000006', 'MAT-IoT-003', '智能电流传感器', 'CT变比1000/5 · 精度0.2级', '只', '传感件', 80.000, '{"type":"current","ratio":"1000/5","accuracy":"0.2","standard":"IEC61850"}', @now, @now, NULL),
('10000000-0000-0000-0000-000000000007', 'MAT-IoT-004', '物联网网关', 'LoRaWAN · 4G · 工业级', '台', '传输设备', 30.000, '{"protocol":"LoRaWAN","connectivity":"4G/WiFi","industrial":"true","channels":"8"}', @now, @now, NULL),
('10000000-0000-0000-0000-000000000008', 'MAT-IoT-005', '无线通信模块', 'NB-IoT · 低功耗 · 工业级', '块', '电子件', 500.000, '{"protocol":"NB-IoT","power_class":"LPWA","industrial":"true","band":"B3/B5/B8"}', @now, @now, NULL),
-- 大数据领域物料
('550e8400-e29b-41d4-a716-446655440040', 'MAT-BD-001', '大数据计算节点', '4U · 双路至强 · 512GB · 10xNVMe', '台', '中心设备', 15.000, '{"form_factor":"4U","cpu":"2x Xeon Gold","memory":"512GB","storage":"10x NVMe"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440041', 'MAT-BD-002', '分布式存储节点', '2U · 12盘位 · 384TB', '台', '存储设备', 20.000, '{"form_factor":"2U","hdd_slots":"12","capacity":"384TB","protocol":"Ceph/HDFS"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440042', 'MAT-BD-003', '数据交换机', '48口10G · 4口100G · 三层', '台', '传输设备', 10.000, '{"ports":"48x10G+4x100G","layer":"L3","routing":"BGP/OSPF"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440043', 'MAT-BD-004', 'GPU加速卡', 'NVIDIA A100 · 40GB HBM2', '张', '电子件', 8.000, '{"model":"NVIDIA A100","memory":"40GB HBM2","compute":"FP16/TF32"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440044', 'MAT-BD-005', '光纤交换机', '36端口32G FC · 冗余电源', '台', '传输设备', 5.000, '{"ports":"36x32G FC","redundant":"true","protocol":"FC/FCoE"}', @now, @now, NULL),
-- 智能化领域物料
('550e8400-e29b-41d4-a716-446655440045', 'MAT-IA-001', '智能巡检机器人', 'SLAM导航 · 激光雷达 · 续航8h', '台', '智能化设备', 10.000, '{"navigation":"SLAM","sensor":"LiDAR","battery":"8h","auto_charging":"true"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440046', 'MAT-IA-002', 'AI边缘计算盒', 'NVIDIA Jetson · 视频分析', '台', '智能化设备', 50.000, '{"chip":"Jetson Xavier NX","ai_framework":"TensorRT","video_channels":"8"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440047', 'MAT-IA-003', '智能语音识别模块', '远场拾音 · 降噪 · 准确率99%', '块', '电子件', 100.000, '{"type":"ASR","mic_array":"6mic","accuracy":"99%","distance":"5m"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440048', 'MAT-IA-004', '机器视觉相机', '500万像素 · Global Shutter', '台', '前端采集', 30.000, '{"resolution":"5MP","sensor":"Global Shutter","frame_rate":"120fps","interface":"GigE"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440049', 'MAT-IA-005', '智能温控系统', 'AI预测 · 自适应调节', '套', '智能化设备', 20.000, '{"control":"AI predictive","adjustment":"adaptive","protocol":"BACnet"}', @now, @now, NULL),
-- 信息化领域物料
('550e8400-e29b-41d4-a716-446655440050', 'MAT-IT-001', '工业服务器', '2U · 双路 · 256GB · 冗余电源', '台', '中心设备', 25.000, '{"form_factor":"2U","cpu":"2x Xeon","memory":"256GB","power":"1+1 redundant"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440051', 'MAT-IT-002', '工控机', '无风扇 · 宽温 · 多串口', '台', '信息化设备', 40.000, '{"fanless":"true","temperature_range":"-40~70C","serial_ports":"6","expansion":"PCIe"}', @now, @now, NULL),
-- 配件类物料
('550e8400-e29b-41d4-a716-446655440052', 'MAT-ACC-001', '监控立杆', '6米 · 热镀锌 · 含基础法兰', '根', '配件', 100.000, '{"height":"6m","material":"hot_dip_galvanized","flange":"included"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440053', 'MAT-ACC-002', '工业以太网交换机', '24口 · 千兆 · 二层网管', '台', '传输设备', 60.000, '{"ports":"24xGE","management":"L2","industrial":"true","poe":"false"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440054', 'MAT-ACC-003', '三合一防雷器', '电源/视频/控制 · 1000Mbps', '套', '防雷设备', 200.000, '{"type":"3-in-1","protection":"power/video/control","bandwidth":"1000Mbps"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440055', 'MAT-ACC-004', '光纤跳线', 'SC-LC · 单模 · 3m', '根', '配件', 500.000, '{"connector":"SC-LC","type":"SM","length":"3m","standard":"ITU-T G.652D"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440056', 'MAT-ACC-005', '机柜PDU', '8位 · 16A · 机架式', '个', '配件', 80.000, '{"outlets":"8","rating":"16A","form_factor":"1U","surge":"true"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440057', 'MAT-ACC-006', '工业连接线束', '20芯 · 2m · 屏蔽', '套', '配件', 150.000, '{"cores":"20","length":"2m","shielded":"true","connector":"M12"}', @now, @now, NULL);

-- 1.3 电力行业专用产品 (视频监控/物联网/大数据/智能化/信息化领域)
INSERT INTO products (id, code, name, spec, unit, category, ext_attrs, created_at, updated_at, deleted_at) VALUES
-- 视频监控系统
('550e8400-e29b-41d4-a716-446655440009', 'PRD-VS-001', '110kV变电站视频监控系统', 'VS-2026-SUB110', '套', '视频监控', '{"voltage":"110kV","cameras":"16","storage":"30days","standard":"GB/T 28181"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440010', 'PRD-VS-002', '输电线路在线监测系统', 'VS-2026-LINE', '套', '视频监控', '{"type":"transmission_line","sensors":"multi","monitoring":"real-time"}', @now, @now, NULL),
-- 物联网系统
('550e8400-e29b-41d4-a716-446655440060', 'PRD-IoT-001', '智能配电房监控系统', 'IoT-2026-PD', '套', '物联网', '{"sensors":"temp/humidity/smoke","protocol":"LoRaWAN","monitoring":"24/7"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440061', 'PRD-IoT-002', '变电站环境监测系统', 'IoT-2026-ENV', '套', '物联网', '{"sensors":"6+","integration":"SCADA","standard":"IEC61850"}', @now, @now, NULL),
-- 大数据平台
('550e8400-e29b-41d4-a716-446655440062', 'PRD-BD-001', '电力大数据分析平台', 'BD-2026-PWR', '套', '大数据', '{"nodes":"12","storage":"PB级","analytics":"AI/ML","framework":"Spark/Flink"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440063', 'PRD-BD-002', '电网运行数据中台', 'BD-2026-DATA', '套', '大数据', '{"sources":"multi","processing":"real-time","visualization":"BI"}', @now, @now, NULL),
-- 智能化设备
('550e8400-e29b-41d4-a716-446655440064', 'PRD-IA-001', '变电站智能巡检系统', 'IA-2026-ROBOT', '套', '智能化', '{"robots":"2","coverage":"full","ai":"defect_detection"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440065', 'PRD-IA-002', 'AI视频分析系统', 'IA-2026-AIVS', '套', '智能化', '{"analysis":"fire/smoke/person","accuracy":"99%","real_time":"true"}', @now, @now, NULL),
-- 信息化系统
('550e8400-e29b-41d4-a716-446655440066', 'PRD-IT-001', '电力运维管理平台', 'IT-2026-OPS', '套', '信息化', '{"modules":"CMMS/EMS/WMS","scalability":"enterprise","standard":"ISO20000"}', @now, @now, NULL),
('550e8400-e29b-41d4-a716-446655440067', 'PRD-IT-002', '工业控制安全平台', 'IT-2026-ICS', '套', '信息化', '{"protection":"OT/IT","detection":"threat","compliance":"等级保护2.0"}', @now, @now, NULL);

-- 1.4 补充客户 (从2个补充到9个，字段完整)
INSERT INTO customers (id, code, name, contact_name, contact_phone, address, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440014', 'CUS-001', '北京智能科技有限公司', '赵经理', '13600136001', '北京市中关村科技园创新大厦A座', @now, @now),
('550e8400-e29b-41d4-a716-446655440015', 'CUS-002', '广州智造电子有限公司', '孙经理', '13500135002', '广州市天河区科技园珠江新城', @now, @now),
('550e8400-e29b-41d4-a716-446655440070', 'CUS-003', '上海精密塑料制品厂', '周经理', '13400134003', '上海市嘉定区安亭镇园高路128号', @now, @now),
('550e8400-e29b-41d4-a716-446655440071', 'CUS-004', '深圳钣金制造有限公司', '吴经理', '13300133004', '深圳市宝安区松岗街道潭头工业区', @now, @now),
('550e8400-e29b-41d4-a716-446655440072', 'CUS-005', '成都新材料研究院', '郑经理', '13200132005', '成都市高新区天府大道北段1480号', @now, @now),
('550e8400-e29b-41d4-a716-446655440073', 'CUS-006', '武汉医疗器械集团', '黄经理', '13100131006', '武汉市东湖新技术开发区光谷大道77号', @now, @now),
('550e8400-e29b-41d4-a716-446655440074', 'CUS-007', '西安航空制造有限公司', '徐经理', '13000130007', '西安市阎良区航空产业基地', @now, @now),
('550e8400-e29b-41d4-a716-446655440075', 'CUS-008', '杭州LED光电科技', '何经理', '13900139008', '杭州市余杭区未来科技城海曙路18号', @now, @now),
('550e8400-e29b-41d4-a716-446655440076', 'CUS-009', '南京物联网科技公司', '罗经理', '13800138009', '南京市江宁区秣周东路9号未来网络小镇', @now, @now);

-- 1.5 仓库已在init脚本中创建了3个 (WH-A, WH-B, WH-C)，这里统一引用正确的仓库ID
SET @wh_raw = '550e8400-e29b-41d4-a716-446655440011';
SET @wh_finished = '550e8400-e29b-41d4-a716-446655440012';
SET @wh_wip = '550e8400-e29b-41d4-a716-446655440013';

-- =====================================================
-- 二、创建项目 (10个项目，所有字段完整)
-- =====================================================

INSERT INTO projects (id, code, name, customer_id, customer_name, flow_line_id, status, current_stage, root_correlation_id, parent_project_id, remark, ext_attrs, created_by, created_at, updated_at, deleted_at) VALUES
('TEST-PROJ-001', 'TEST-PRJ-001', '110kV变电站视频监控系统项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', 'in_progress', 'process', 'TEST-PROJ-001', NULL, '电力行业视频监控系统集成项目', '{"priority":"high","industry":"power_video_surveillance","voltage":"110kV"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-002', 'TEST-PRJ-002', '输电线路在线监测系统项目', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', 'standard', 'in_progress', 'process', 'TEST-PROJ-002', NULL, '输电线路可视化监测方案', '{"priority":"high","industry":"power_video_surveillance","line_type":"transmission"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-003', 'TEST-PRJ-003', '智能配电房监控系统项目', '550e8400-e29b-41d4-a716-446655440070', '上海精密塑料制品厂', 'standard', 'completed', 'shipped', 'TEST-PROJ-003', NULL, '配电房环境智能监测已交付', '{"priority":"medium","industry":"power_iot","system":"distribution"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-004', 'TEST-PRJ-004', '变电站环境监测系统项目', '550e8400-e29b-41d4-a716-446655440071', '深圳钣金制造有限公司', 'standard', 'in_progress', 'process', 'TEST-PROJ-004', NULL, '多传感器集成环境监测方案', '{"priority":"high","industry":"power_iot","standard":"IEC61850"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-005', 'TEST-PRJ-005', '电力大数据分析平台项目', '550e8400-e29b-41d4-a716-446655440072', '成都新材料研究院', 'standard', 'in_progress', 'design', 'TEST-PROJ-005', NULL, '电网运行数据分析平台建设', '{"priority":"high","industry":"power_bigdata","nodes":"12","rnd":true}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-006', 'TEST-PRJ-006', '电网运行数据中台项目', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', 'standard', 'in_progress', 'process', 'TEST-PROJ-006', NULL, '多源数据实时处理平台', '{"priority":"high","industry":"power_bigdata","processing":"real-time"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-007', 'TEST-PRJ-007', '变电站智能巡检系统项目', '550e8400-e29b-41d4-a716-446655440073', '武汉医疗器械集团', 'standard', 'in_progress', 'process', 'TEST-PROJ-007', NULL, 'AI巡检机器人部署方案', '{"priority":"high","industry":"power_intelligent","robot_count":"2"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-008', 'TEST-PRJ-008', 'AI视频分析系统项目', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', 'standard', 'in_progress', 'process', 'TEST-PROJ-008', NULL, '火灾烟雾人员智能识别', '{"priority":"critical","industry":"power_intelligent","accuracy":"99%"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-009', 'TEST-PRJ-009', '电力运维管理平台项目', '550e8400-e29b-41d4-a716-446655440075', '杭州LED光电科技', 'standard', 'completed', 'shipped', 'TEST-PROJ-009', NULL, '企业级运维管理系统交付', '{"priority":"medium","industry":"power_information","modules":"CMMS/EMS/WMS"}', @admin_user_id, @now, @now, NULL),
('TEST-PROJ-010', 'TEST-PRJ-010', '工业控制安全平台项目', '550e8400-e29b-41d4-a716-446655440076', '南京物联网科技公司', 'standard', 'in_progress', 'design', 'TEST-PROJ-010', NULL, 'OT/IT融合安全防护体系', '{"priority":"high","industry":"power_information","compliance":"等级保护2.0"}', @admin_user_id, @now, @now, NULL);

-- =====================================================
-- 三、BOM数据 (每个产品1个BOM，字段完整)
-- =====================================================

INSERT INTO boms (id, product_id, version, is_active, remark, created_at, updated_at) VALUES
('TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440009', '1.0', 1, '110kV变电站视频监控系统BOM', @now, @now),
('TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440010', '1.0', 1, '输电线路在线监测系统BOM', @now, @now),
('TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440060', '1.0', 1, '智能配电房监控系统BOM', @now, @now),
('TEST-BOM-004', '550e8400-e29b-41d4-a716-446655440061', '1.0', 1, '变电站环境监测系统BOM', @now, @now),
('TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440062', '1.0', 1, '电力大数据分析平台BOM', @now, @now),
('TEST-BOM-006', '550e8400-e29b-41d4-a716-446655440063', '1.0', 1, '电网运行数据中台BOM', @now, @now),
('TEST-BOM-007', '550e8400-e29b-41d4-a716-446655440064', '1.0', 1, '变电站智能巡检系统BOM', @now, @now),
('TEST-BOM-008', '550e8400-e29b-41d4-a716-446655440065', '1.0', 1, 'AI视频分析系统BOM', @now, @now),
('TEST-BOM-009', '550e8400-e29b-41d4-a716-446655440066', '1.0', 1, '电力运维管理平台BOM', @now, @now),
('TEST-BOM-010', '550e8400-e29b-41d4-a716-446655440067', '1.0', 1, '工业控制安全平台BOM', @now, @now);

-- BOM明细数据
INSERT INTO bom_items (id, bom_id, material_id, quantity, unit, created_at) VALUES
-- 110kV变电站视频监控系统BOM
('TEST-BOMI-001-1', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440004', 16.000, '台', @now),
('TEST-BOMI-001-2', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440005', 8.000, '台', @now),
('TEST-BOMI-001-3', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440006', 2.000, '台', @now),
('TEST-BOMI-001-4', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440007', 1.000, '台', @now),
('TEST-BOMI-001-5', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440008', 16.000, '块', @now),
('TEST-BOMI-001-6', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440052', 24.000, '根', @now),
('TEST-BOMI-001-7', 'TEST-BOM-001', '550e8400-e29b-41d4-a716-446655440054', 200.000, '根', @now),
-- 输电线路在线监测系统BOM
('TEST-BOMI-002-1', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440005', 32.000, '台', @now),
('TEST-BOMI-002-2', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440007', 2.000, '台', @now),
('TEST-BOMI-002-3', 'TEST-BOM-002', '550e8400-e29b-41d4-a716-446655440053', 4.000, '台', @now),
-- 智能配电房监控系统BOM
('TEST-BOMI-003-1', 'TEST-BOM-003', '10000000-0000-0000-0000-000000000004', 12.000, '只', @now),
('TEST-BOMI-003-2', 'TEST-BOM-003', '10000000-0000-0000-0000-000000000005', 12.000, '只', @now),
('TEST-BOMI-003-3', 'TEST-BOM-003', '10000000-0000-0000-0000-000000000007', 2.000, '台', @now),
('TEST-BOMI-003-4', 'TEST-BOM-003', '550e8400-e29b-41d4-a716-446655440051', 2.000, '台', @now),
-- 变电站环境监测系统BOM
('TEST-BOMI-004-1', 'TEST-BOM-004', '10000000-0000-0000-0000-000000000004', 24.000, '只', @now),
('TEST-BOMI-004-2', 'TEST-BOM-004', '10000000-0000-0000-0000-000000000005', 24.000, '只', @now),
('TEST-BOMI-004-3', 'TEST-BOM-004', '10000000-0000-0000-0000-000000000006', 12.000, '只', @now),
('TEST-BOMI-004-4', 'TEST-BOM-004', '10000000-0000-0000-0000-000000000007', 4.000, '台', @now),
-- 电力大数据分析平台BOM
('TEST-BOMI-005-1', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440040', 8.000, '台', @now),
('TEST-BOMI-005-2', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440041', 4.000, '台', @now),
('TEST-BOMI-005-3', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440042', 3.000, '台', @now),
('TEST-BOMI-005-4', 'TEST-BOM-005', '550e8400-e29b-41d4-a716-446655440043', 4.000, '张', @now),
-- 电网运行数据中台BOM
('TEST-BOMI-006-1', 'TEST-BOM-006', '550e8400-e29b-41d4-a716-446655440040', 6.000, '台', @now),
('TEST-BOMI-006-2', 'TEST-BOM-006', '550e8400-e29b-41d4-a716-446655440041', 6.000, '台', @now),
('TEST-BOMI-006-3', 'TEST-BOM-006', '550e8400-e29b-41d4-a716-446655440042', 2.000, '台', @now),
-- 变电站智能巡检系统BOM
('TEST-BOMI-007-1', 'TEST-BOM-007', '550e8400-e29b-41d4-a716-446655440045', 2.000, '台', @now),
('TEST-BOMI-007-2', 'TEST-BOM-007', '550e8400-e29b-41d4-a716-446655440046', 4.000, '台', @now),
('TEST-BOMI-007-3', 'TEST-BOM-007', '550e8400-e29b-41d4-a716-446655440050', 1.000, '台', @now),
-- AI视频分析系统BOM
('TEST-BOMI-008-1', 'TEST-BOM-008', '550e8400-e29b-41d4-a716-446655440046', 8.000, '台', @now),
('TEST-BOMI-008-2', 'TEST-BOM-008', '550e8400-e29b-41d4-a716-446655440050', 2.000, '台', @now),
-- 电力运维管理平台BOM
('TEST-BOMI-009-1', 'TEST-BOM-009', '550e8400-e29b-41d4-a716-446655440050', 4.000, '台', @now),
('TEST-BOMI-009-2', 'TEST-BOM-009', '550e8400-e29b-41d4-a716-446655440041', 2.000, '台', @now),
-- 工业控制安全平台BOM
('TEST-BOMI-010-1', 'TEST-BOM-010', '550e8400-e29b-41d4-a716-446655440050', 3.000, '台', @now),
('TEST-BOMI-010-2', 'TEST-BOM-010', '550e8400-e29b-41d4-a716-446655440051', 6.000, '台', @now);

-- =====================================================
-- 四、销售订单 (10个订单 + 明细，所有字段完整)
-- =====================================================

INSERT INTO sales_orders (id, order_no, customer_id, correlation_id, status, total_amount, currency, remark, created_by, created_at, updated_at) VALUES
('TEST-SO-001', 'TEST-SO-001', '550e8400-e29b-41d4-a716-446655440014', 'TEST-PROJ-001', 'confirmed', 580000.00, 'CNY', '110kV变电站视频监控系统订单', @admin_user_id, @now, @now),
('TEST-SO-002', 'TEST-SO-002', '550e8400-e29b-41d4-a716-446655440015', 'TEST-PROJ-002', 'confirmed', 420000.00, 'CNY', '输电线路在线监测系统订单', @admin_user_id, @now, @now),
('TEST-SO-003', 'TEST-SO-003', '550e8400-e29b-41d4-a716-446655440070', 'TEST-PROJ-003', 'delivered', 280000.00, 'CNY', '智能配电房监控系统订单已交付', @admin_user_id, @now, @now),
('TEST-SO-004', 'TEST-SO-004', '550e8400-e29b-41d4-a716-446655440071', 'TEST-PROJ-004', 'confirmed', 360000.00, 'CNY', '变电站环境监测系统订单', @admin_user_id, @now, @now),
('TEST-SO-005', 'TEST-SO-005', '550e8400-e29b-41d4-a716-446655440072', 'TEST-PROJ-005', 'draft', 1200000.00, 'CNY', '电力大数据分析平台开发合同', @admin_user_id, @now, @now),
('TEST-SO-006', 'TEST-SO-006', '550e8400-e29b-41d4-a716-446655440014', 'TEST-PROJ-006', 'confirmed', 980000.00, 'CNY', '电网运行数据中台订单', @admin_user_id, @now, @now),
('TEST-SO-007', 'TEST-SO-007', '550e8400-e29b-41d4-a716-446655440073', 'TEST-PROJ-007', 'confirmed', 720000.00, 'CNY', '变电站智能巡检系统订单', @admin_user_id, @now, @now),
('TEST-SO-008', 'TEST-SO-008', '550e8400-e29b-41d4-a716-446655440074', 'TEST-PROJ-008', 'confirmed', 850000.00, 'CNY', 'AI视频分析系统订单', @admin_user_id, @now, @now),
('TEST-SO-009', 'TEST-SO-009', '550e8400-e29b-41d4-a716-446655440075', 'TEST-PROJ-009', 'delivered', 420000.00, 'CNY', '电力运维管理平台订单已交付', @admin_user_id, @now, @now),
('TEST-SO-010', 'TEST-SO-010', '550e8400-e29b-41d4-a716-446655440076', 'TEST-PROJ-010', 'draft', 560000.00, 'CNY', '工业控制安全平台开发合同', @admin_user_id, @now, @now);

-- 销售订单明细 (每个订单1条)
INSERT INTO sales_order_items (id, order_id, product_id, quantity, unit_price, amount) VALUES
('TEST-SOI-001-1', 'TEST-SO-001', '550e8400-e29b-41d4-a716-446655440009', 2, 290000.00, 580000.00),
('TEST-SOI-002-1', 'TEST-SO-002', '550e8400-e29b-41d4-a716-446655440010', 2, 210000.00, 420000.00),
('TEST-SOI-003-1', 'TEST-SO-003', '550e8400-e29b-41d4-a716-446655440060', 4, 70000.00, 280000.00),
('TEST-SOI-004-1', 'TEST-SO-004', '550e8400-e29b-41d4-a716-446655440061', 3, 120000.00, 360000.00),
('TEST-SOI-005-1', 'TEST-SO-005', '550e8400-e29b-41d4-a716-446655440062', 1, 1200000.00, 1200000.00),
('TEST-SOI-006-1', 'TEST-SO-006', '550e8400-e29b-41d4-a716-446655440063', 2, 490000.00, 980000.00),
('TEST-SOI-007-1', 'TEST-SO-007', '550e8400-e29b-41d4-a716-446655440064', 3, 240000.00, 720000.00),
('TEST-SOI-008-1', 'TEST-SO-008', '550e8400-e29b-41d4-a716-446655440065', 5, 170000.00, 850000.00),
('TEST-SOI-009-1', 'TEST-SO-009', '550e8400-e29b-41d4-a716-446655440066', 2, 210000.00, 420000.00),
('TEST-SOI-010-1', 'TEST-SO-010', '550e8400-e29b-41d4-a716-446655440067', 2, 280000.00, 560000.00);

-- =====================================================
-- 五、生产订单 (10个订单，所有字段完整)
-- =====================================================

INSERT INTO production_orders (id, order_no, product_id, bom_id, correlation_id, project_id, batch_id, status, planned_qty, actual_qty, start_date, end_date, remark, created_by, created_at, updated_at, deleted_at) VALUES
('TEST-PO-001', 'TEST-PO-001', '550e8400-e29b-41d4-a716-446655440009', 'TEST-BOM-001', 'TEST-SO-001', 'TEST-PROJ-001', NULL, 'in_progress', 2, 1, @now, NULL, '变电站视频监控系统组装中', @admin_user_id, @now, @now, NULL),
('TEST-PO-002', 'TEST-PO-002', '550e8400-e29b-41d4-a716-446655440010', 'TEST-BOM-002', 'TEST-SO-002', 'TEST-PROJ-002', NULL, 'in_progress', 2, 1, @now, NULL, '输电线路监测系统集成中', @admin_user_id, @now, @now, NULL),
('TEST-PO-003', 'TEST-PO-003', '550e8400-e29b-41d4-a716-446655440060', 'TEST-BOM-003', 'TEST-SO-003', 'TEST-PROJ-003', NULL, 'completed', 4, 4, '2024-01-15 08:00:00.000', '2024-06-18 17:30:00.000', '配电房监控系统已完工入库', @admin_user_id, @now, @now, NULL),
('TEST-PO-004', 'TEST-PO-004', '550e8400-e29b-41d4-a716-446655440061', 'TEST-BOM-004', 'TEST-SO-004', 'TEST-PROJ-004', NULL, 'in_progress', 3, 2, @now, NULL, '环境监测系统传感器调试中', @admin_user_id, @now, @now, NULL),
('TEST-PO-005', 'TEST-PO-005', '550e8400-e29b-41d4-a716-446655440062', 'TEST-BOM-005', 'TEST-SO-005', 'TEST-PROJ-005', NULL, 'planned', 1, 0, NULL, NULL, '大数据平台待部署', @admin_user_id, @now, @now, NULL),
('TEST-PO-006', 'TEST-PO-006', '550e8400-e29b-41d4-a716-446655440063', 'TEST-BOM-006', 'TEST-SO-006', 'TEST-PROJ-006', NULL, 'in_progress', 2, 1, @now, NULL, '数据中台服务器部署中', @admin_user_id, @now, @now, NULL),
('TEST-PO-007', 'TEST-PO-007', '550e8400-e29b-41d4-a716-446655440064', 'TEST-BOM-007', 'TEST-SO-007', 'TEST-PROJ-007', NULL, 'in_progress', 3, 2, @now, NULL, '巡检机器人系统调试中', @admin_user_id, @now, @now, NULL),
('TEST-PO-008', 'TEST-PO-008', '550e8400-e29b-41d4-a716-446655440065', 'TEST-BOM-008', 'TEST-SO-008', 'TEST-PROJ-008', NULL, 'in_progress', 5, 3, @now, NULL, 'AI视频分析系统配置中', @admin_user_id, @now, @now, NULL),
('TEST-PO-009', 'TEST-PO-009', '550e8400-e29b-41d4-a716-446655440066', 'TEST-BOM-009', 'TEST-SO-009', 'TEST-PROJ-009', NULL, 'completed', 2, 2, '2024-01-20 08:00:00.000', '2024-05-22 18:00:00.000', '运维管理平台已完成交付', @admin_user_id, @now, @now, NULL),
('TEST-PO-010', 'TEST-PO-010', '550e8400-e29b-41d4-a716-446655440067', 'TEST-BOM-010', 'TEST-SO-010', 'TEST-PROJ-010', NULL, 'planned', 2, 0, NULL, NULL, '工控安全平台待开发', @admin_user_id, @now, @now, NULL);

-- 报工记录
INSERT INTO work_reports (id, order_id, operation_seq, qty, remark, reported_by, reported_at) VALUES
('TEST-WR-001-1', 'TEST-PO-001', 1, 1, '摄像机安装调试完成', @admin_user_id, @now),
('TEST-WR-001-2', 'TEST-PO-001', 2, 0, 'NVR配置进行中', @admin_user_id, @now),
('TEST-WR-002-1', 'TEST-PO-002', 1, 1, '监测设备安装完成', @admin_user_id, @now),
('TEST-WR-003-1', 'TEST-PO-003', 1, 4, '配电房监控系统全部完工', @admin_user_id, '2024-06-18 17:00:00.000'),
('TEST-WR-004-1', 'TEST-PO-004', 1, 2, '传感器校准调试中', @admin_user_id, @now),
('TEST-WR-006-1', 'TEST-PO-006', 1, 1, '数据中台服务器部署进行中', @admin_user_id, @now),
('TEST-WR-007-1', 'TEST-PO-007', 1, 2, '巡检机器人系统调试', @admin_user_id, @now),
('TEST-WR-008-1', 'TEST-PO-008', 1, 3, 'AI视频分析系统配置中', @admin_user_id, @now),
('TEST-WR-009-1', 'TEST-PO-009', 1, 2, '运维管理平台部署完成', @admin_user_id, '2024-05-22 16:00:00.000');

-- =====================================================
-- 六、采购订单 (10个订单 + 明细，所有字段完整)
-- =====================================================

INSERT INTO purchase_orders (id, order_no, supplier_id, correlation_id, project_id, batch_id, status, order_date, expected_date, total_amount, currency, remark, ext_attrs, created_by, approved_by, approved_at, created_at, updated_at, deleted_at) VALUES
('TEST-PURCH-001', 'TEST-PURCH-001', '550e8400-e29b-41d4-a716-446655440001', 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'received', @now, '2024-03-15', 220000.00, 'CNY', '变电站视频监控系统摄像机采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-002', 'TEST-PURCH-002', '550e8400-e29b-41d4-a716-446655440002', 'TEST-PO-002', 'TEST-PROJ-002', NULL, 'partial', @now, '2024-04-30', 150000.00, 'CNY', '输电线路监测系统设备采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-003', 'TEST-PURCH-003', '550e8400-e29b-41d4-a716-446655440003', 'TEST-PO-003', 'TEST-PROJ-003', NULL, 'received', @now, '2024-03-01', 95000.00, 'CNY', '配电房监控系统传感器采购', NULL, @admin_user_id, @admin_user_id, '2024-02-01 09:00:00.000', @now, @now, NULL),
('TEST-PURCH-004', 'TEST-PURCH-004', '550e8400-e29b-41d4-a716-446655440001', 'TEST-PO-004', 'TEST-PROJ-004', NULL, 'confirmed', @now, '2024-05-30', 130000.00, 'CNY', '环境监测系统传感器及网关采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-005', 'TEST-PURCH-005', '550e8400-e29b-41d4-a716-446655440030', 'TEST-PO-005', 'TEST-PROJ-005', NULL, 'draft', @now, '2024-04-15', 580000.00, 'CNY', '大数据平台计算节点采购', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL),
('TEST-PURCH-006', 'TEST-PURCH-006', '550e8400-e29b-41d4-a716-446655440002', 'TEST-PO-006', 'TEST-PROJ-006', NULL, 'partial', @now, '2024-06-30', 320000.00, 'CNY', '数据中台服务器及存储采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-007', 'TEST-PURCH-007', '550e8400-e29b-41d4-a716-446655440031', 'TEST-PO-007', 'TEST-PROJ-007', NULL, 'confirmed', @now, '2024-06-30', 280000.00, 'CNY', '巡检机器人及边缘计算盒采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-008', 'TEST-PURCH-008', '550e8400-e29b-41d4-a716-446655440030', 'TEST-PO-008', 'TEST-PROJ-008', NULL, 'partial', @now, '2024-05-30', 350000.00, 'CNY', 'AI视频分析系统设备采购', NULL, @admin_user_id, @admin_user_id, @now, @now, @now, NULL),
('TEST-PURCH-009', 'TEST-PURCH-009', '550e8400-e29b-41d4-a716-446655440003', 'TEST-PO-009', 'TEST-PROJ-009', NULL, 'received', @now, '2024-03-15', 180000.00, 'CNY', '运维管理平台服务器采购', NULL, @admin_user_id, @admin_user_id, '2024-02-20 10:00:00.000', @now, @now, NULL),
('TEST-PURCH-010', 'TEST-PURCH-010', '550e8400-e29b-41d4-a716-446655440002', 'TEST-PO-010', 'TEST-PROJ-010', NULL, 'draft', @now, '2024-07-31', 220000.00, 'CNY', '工控安全平台设备采购', NULL, @admin_user_id, NULL, NULL, @now, @now, NULL);

-- 采购订单明细
INSERT INTO purchase_order_items (id, order_id, material_id, quantity, unit_price, amount, lot_no, expected_date, created_at) VALUES
('TEST-POI-001-001', 'TEST-PURCH-001', '550e8400-e29b-41d4-a716-446655440004', 32, 4500.00, 144000.00, 'LOT-CAM-001', '2024-03-15', @now),
('TEST-POI-001-002', 'TEST-PURCH-001', '550e8400-e29b-41d4-a716-446655440006', 4, 15000.00, 60000.00, 'LOT-NVR-001', '2024-03-15', @now),
('TEST-POI-001-003', 'TEST-PURCH-001', '550e8400-e29b-41d4-a716-446655440008', 32, 500.00, 16000.00, 'LOT-HDD-001', '2024-03-15', @now),
('TEST-POI-002-001', 'TEST-PURCH-002', '550e8400-e29b-41d4-a716-446655440005', 64, 1800.00, 115200.00, 'LOT-GUN-001', '2024-04-30', @now),
('TEST-POI-002-002', 'TEST-PURCH-002', '550e8400-e29b-41d4-a716-446655440053', 8, 4350.00, 34800.00, 'LOT-SW-001', '2024-04-30', @now),
('TEST-POI-003-001', 'TEST-PURCH-003', '10000000-0000-0000-0000-000000000004', 48, 500.00, 24000.00, 'LOT-TEMP-001', '2024-03-01', @now),
('TEST-POI-003-002', 'TEST-PURCH-003', '10000000-0000-0000-0000-000000000005', 48, 400.00, 19200.00, 'LOT-HUM-001', '2024-03-01', @now),
('TEST-POI-003-003', 'TEST-PURCH-003', '10000000-0000-0000-0000-000000000007', 8, 6475.00, 51800.00, 'LOT-GW-001', '2024-03-01', @now),
('TEST-POI-004-001', 'TEST-PURCH-004', '10000000-0000-0000-0000-000000000004', 72, 550.00, 39600.00, 'LOT-TEMP-002', '2024-05-30', @now),
('TEST-POI-004-002', 'TEST-PURCH-004', '10000000-0000-0000-0000-000000000006', 36, 2500.00, 90000.00, 'LOT-CT-001', '2024-05-30', @now),
('TEST-POI-005-001', 'TEST-PURCH-005', '550e8400-e29b-41d4-a716-446655440040', 8, 65000.00, 520000.00, 'LOT-BD-CN-001', '2024-04-15', @now),
('TEST-POI-005-002', 'TEST-PURCH-005', '550e8400-e29b-41d4-a716-446655440043', 4, 15000.00, 60000.00, 'LOT-GPU-001', '2024-04-15', @now),
('TEST-POI-006-001', 'TEST-PURCH-006', '550e8400-e29b-41d4-a716-446655440040', 6, 45000.00, 270000.00, 'LOT-BD-CN-002', '2024-06-30', @now),
('TEST-POI-006-002', 'TEST-PURCH-006', '550e8400-e29b-41d4-a716-446655440041', 6, 8333.33, 50000.00, 'LOT-BD-ST-001', '2024-06-30', @now),
('TEST-POI-007-001', 'TEST-PURCH-007', '550e8400-e29b-41d4-a716-446655440045', 6, 35000.00, 210000.00, 'LOT-ROBOT-001', '2024-06-30', @now),
('TEST-POI-007-002', 'TEST-PURCH-007', '550e8400-e29b-41d4-a716-446655440046', 12, 5833.33, 70000.00, 'LOT-EDGE-001', '2024-06-30', @now),
('TEST-POI-008-001', 'TEST-PURCH-008', '550e8400-e29b-41d4-a716-446655440046', 40, 5000.00, 200000.00, 'LOT-EDGE-002', '2024-05-30', @now),
('TEST-POI-008-002', 'TEST-PURCH-008', '550e8400-e29b-41d4-a716-446655440050', 10, 15000.00, 150000.00, 'LOT-SVR-001', '2024-05-30', @now),
('TEST-POI-009-001', 'TEST-PURCH-009', '550e8400-e29b-41d4-a716-446655440050', 8, 18000.00, 144000.00, 'LOT-SVR-002', '2024-03-15', @now),
('TEST-POI-009-002', 'TEST-PURCH-009', '550e8400-e29b-41d4-a716-446655440041', 4, 9000.00, 36000.00, 'LOT-ST-001', '2024-03-15', @now),
('TEST-POI-010-001', 'TEST-PURCH-010', '550e8400-e29b-41d4-a716-446655440050', 6, 25000.00, 150000.00, 'LOT-SVR-003', '2024-07-31', @now),
('TEST-POI-010-002', 'TEST-PURCH-010', '550e8400-e29b-41d4-a716-446655440051', 14, 5000.00, 70000.00, 'LOT-IPC-001', '2024-07-31', @now);

-- =====================================================
-- 七、物料批次 (使用正确的表结构字段，所有字段完整)
-- =====================================================

INSERT INTO goods_batches (id, lot_no, project_id, material_id, material_name, quantity, unit, flow_line_id, lifecycle, current_stage, correlation_id, parent_batch_id, merged_from, remark, ext_attrs, created_at, updated_at, deleted_at) VALUES
('TEST-BATCH-001', 'LOT-CAM-001', 'TEST-PROJ-001', '550e8400-e29b-41d4-a716-446655440004', '高清网络球型摄像机', 32.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-001', NULL, NULL, '视频监控摄像机到货', '{"supplier":"SUP-001","inspection_status":"passed","resolution":"4K"}', @now, @now, NULL),
('TEST-BATCH-002', 'LOT-NVR-001', 'TEST-PROJ-001', '550e8400-e29b-41d4-a716-446655440006', '网络硬盘录像机', 4.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-001', NULL, NULL, 'NVR到货入库', '{"supplier":"SUP-001","channels":"64","hdd_slots":"8"}', @now, @now, NULL),
('TEST-BATCH-003', 'LOT-GUN-001', 'TEST-PROJ-002', '550e8400-e29b-41d4-a716-446655440005', '高清网络枪型摄像机', 64.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-002', NULL, NULL, '枪机到货', '{"supplier":"SUP-002","resolution":"4K","poe":"true"}', @now, @now, NULL),
('TEST-BATCH-004', 'LOT-TEMP-001', 'TEST-PROJ-003', '10000000-0000-0000-0000-000000000004', '智能温度传感器', 48.000, '只', 'standard', 'active', 'procurement', 'TEST-PURCH-003', NULL, NULL, '温度传感器到货', '{"supplier":"SUP-003","calibrated":true,"protocol":"Modbus"}', @now, @now, NULL),
('TEST-BATCH-005', 'LOT-BD-CN-001', 'TEST-PROJ-005', '550e8400-e29b-41d4-a716-446655440040', '大数据计算节点', 8.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-005', NULL, NULL, '大数据平台计算节点到货', '{"supplier":"SUP-004","cpu":"2x Xeon Gold","memory":"512GB"}', @now, @now, NULL),
('TEST-BATCH-006', 'LOT-ROBOT-001', 'TEST-PROJ-007', '550e8400-e29b-41d4-a716-446655440045', '智能巡检机器人', 6.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-007', NULL, NULL, '巡检机器人到货', '{"supplier":"SUP-005","navigation":"SLAM","sensor":"LiDAR"}', @now, @now, NULL),
('TEST-BATCH-007', 'LOT-SVR-002', 'TEST-PROJ-009', '550e8400-e29b-41d4-a716-446655440050', '工业服务器', 8.000, '台', 'standard', 'active', 'procurement', 'TEST-PURCH-009', NULL, NULL, '运维平台服务器到货', '{"supplier":"SUP-003","form_factor":"2U","power":"1+1 redundant"}', @now, @now, NULL);

-- 批次追溯事件
INSERT INTO batch_lineage_events (id, event_type, source_batch_ids, target_batch_id, project_id, quantity, remark, created_by, created_at) VALUES
('TEST-LINEAGE-001', 'receive', '[]', 'TEST-BATCH-001', 'TEST-PROJ-001', 32.000, '采购入库-摄像机', @admin_user_id, @now),
('TEST-LINEAGE-002', 'receive', '[]', 'TEST-BATCH-002', 'TEST-PROJ-001', 4.000, '采购入库-NVR', @admin_user_id, @now),
('TEST-LINEAGE-003', 'receive', '[]', 'TEST-BATCH-003', 'TEST-PROJ-002', 64.000, '采购入库-枪机', @admin_user_id, @now),
('TEST-LINEAGE-004', 'receive', '[]', 'TEST-BATCH-004', 'TEST-PROJ-003', 48.000, '采购入库-温度传感器', @admin_user_id, @now),
('TEST-LINEAGE-005', 'consume', '["TEST-BATCH-001"]', NULL, 'TEST-PROJ-001', 16.000, '生产领用-摄像机', @admin_user_id, @now),
('TEST-LINEAGE-006', 'consume', '["TEST-BATCH-002"]', NULL, 'TEST-PROJ-001', 2.000, '生产领用-NVR', @admin_user_id, @now);

-- =====================================================
-- 八、库存数据 (所有字段完整)
-- =====================================================

INSERT INTO inventory (id, material_id, warehouse_id, lot_no, quantity, reserved_qty, updated_at) VALUES
('TEST-INV-001', '550e8400-e29b-41d4-a716-446655440004', @wh_raw, 'LOT-CAM-001', 16.000, 8.000, @now),
('TEST-INV-002', '550e8400-e29b-41d4-a716-446655440006', @wh_raw, 'LOT-NVR-001', 2.000, 1.000, @now),
('TEST-INV-003', '550e8400-e29b-41d4-a716-446655440005', @wh_raw, 'LOT-GUN-001', 32.000, 16.000, @now),
('TEST-INV-004', '10000000-0000-0000-0000-000000000004', @wh_raw, 'LOT-TEMP-001', 48.000, 24.000, @now),
('TEST-INV-005', '550e8400-e29b-41d4-a716-446655440040', @wh_raw, 'LOT-BD-CN-001', 8.000, 4.000, @now),
('TEST-INV-006', '550e8400-e29b-41d4-a716-446655440045', @wh_raw, 'LOT-ROBOT-001', 6.000, 3.000, @now),
('TEST-INV-007', '550e8400-e29b-41d4-a716-446655440050', @wh_raw, 'LOT-SVR-002', 8.000, 4.000, @now),
('TEST-INV-008', '550e8400-e29b-41d4-a716-446655440060', @wh_finished, 'FG-PWR-001', 4.000, 0.000, @now),
('TEST-INV-009', '550e8400-e29b-41d4-a716-446655440066', @wh_finished, 'FG-PWR-002', 2.000, 0.000, @now);

-- 库存事务记录
INSERT INTO inventory_transactions (id, transaction_no, material_id, warehouse_id, lot_no, transaction_type, quantity, before_qty, after_qty, source_type, source_id, reference_no, created_by, created_at) VALUES
('TEST-TRX-001', 'TEST-TRX-001', '550e8400-e29b-41d4-a716-446655440004', @wh_raw, 'LOT-CAM-001', 'in', 32.000, 0.000, 32.000, 'purchase_order', 'TEST-PURCH-001', 'TEST-PURCH-001', @admin_user_id, @now),
('TEST-TRX-002', 'TEST-TRX-002', '550e8400-e29b-41d4-a716-446655440006', @wh_raw, 'LOT-NVR-001', 'in', 4.000, 0.000, 4.000, 'purchase_order', 'TEST-PURCH-001', 'TEST-PURCH-001', @admin_user_id, @now),
('TEST-TRX-003', 'TEST-TRX-003', '550e8400-e29b-41d4-a716-446655440004', @wh_raw, 'LOT-CAM-001', 'out', 16.000, 32.000, 16.000, 'production_order', 'TEST-PO-001', 'TEST-PO-001', @admin_user_id, @now),
('TEST-TRX-004', 'TEST-TRX-004', '550e8400-e29b-41d4-a716-446655440060', @wh_finished, 'FG-PWR-001', 'in', 4.000, 0.000, 4.000, 'production_order', 'TEST-PO-003', 'TEST-PO-003', @admin_user_id, '2024-06-18 18:00:00.000'),
('TEST-TRX-005', 'TEST-TRX-005', '550e8400-e29b-41d4-a716-446655440066', @wh_finished, 'FG-PWR-002', 'in', 2.000, 0.000, 2.000, 'production_order', 'TEST-PO-009', 'TEST-PO-009', @admin_user_id, '2024-05-22 19:00:00.000');

-- =====================================================
-- 九、质检记录 (使用正确的表结构字段，所有字段完整)
-- =====================================================

INSERT INTO quality_inspections (id, inspection_no, template_id, inspection_type, source_type, source_id, correlation_id, project_id, batch_id, result, measurements, defect_count, inspector_id, inspection_date, report_generated, report_url, remark, created_at, updated_at) VALUES
('TEST-QI-001', 'TEST-QI-001', '550e8400-e29b-41d4-a716-446655440028', 'ipqc', 'production_order', 'TEST-PO-001', 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'qualified', '{"camera_resolution":"4K","ir_range":"30m","ip_rating":"IP67"}', 0, @admin_user_id, @now, 1, '/reports/qi-001.pdf', '视频监控系统首件检验合格', @now, @now),
('TEST-QI-002', 'TEST-QI-002', NULL, 'final', 'production_order', 'TEST-PO-001', 'TEST-PO-001', 'TEST-PROJ-001', NULL, 'pending', NULL, 0, @admin_user_id, @now, 0, NULL, '视频监控系统待终检', @now, @now),
('TEST-QI-003', 'TEST-QI-003', '550e8400-e29b-41d4-a716-446655440028', 'ipqc', 'production_order', 'TEST-PO-002', 'TEST-PO-002', 'TEST-PROJ-002', NULL, 'qualified', '{"camera_angle":"pass","transmission":"stable","poe":"pass"}', 0, @admin_user_id, @now, 1, '/reports/qi-003.pdf', '输电线路监测系统检验合格', @now, @now),
('TEST-QI-004', 'TEST-QI-004', '550e8400-e29b-41d4-a716-446655440029', 'final', 'production_order', 'TEST-PO-003', 'TEST-PO-003', 'TEST-PROJ-003', NULL, 'qualified', '{"sensor_accuracy":"0.5%","communication":"pass","integration":"pass"}', 0, @admin_user_id, '2024-06-18 14:00:00.000', 1, '/reports/qi-004.pdf', '配电房监控系统终检合格', @now, @now),
('TEST-QI-005', 'TEST-QI-005', '550e8400-e29b-41d4-a716-446655440028', 'ipqc', 'production_order', 'TEST-PO-004', 'TEST-PO-004', 'TEST-PROJ-004', NULL, 'qualified', '{"temp_range":"-40~125C","current_ratio":"1000/5","protocol":"IEC61850"}', 0, @admin_user_id, @now, 1, '/reports/qi-005.pdf', '环境监测系统传感器检验', @now, @now),
('TEST-QI-006', 'TEST-QI-006', NULL, 'material', 'purchase_order', 'TEST-PURCH-005', 'TEST-PURCH-005', 'TEST-PROJ-005', NULL, 'pending', NULL, 0, @admin_user_id, @now, 0, NULL, '大数据计算节点待检', @now, @now),
('TEST-QI-007', 'TEST-QI-007', '550e8400-e29b-41d4-a716-446655440028', 'ipqc', 'production_order', 'TEST-PO-006', 'TEST-PO-006', 'TEST-PROJ-006', NULL, 'qualified', '{"server_health":"pass","storage":"pass","network":"10G"}', 0, @admin_user_id, @now, 1, '/reports/qi-007.pdf', '数据中台服务器检验', @now, @now),
('TEST-QI-008', 'TEST-QI-008', '550e8400-e29b-41d4-a716-446655440029', 'final', 'production_order', 'TEST-PO-007', 'TEST-PO-007', 'TEST-PROJ-007', NULL, 'qualified', '{"robot_navigation":"SLAM","lidar":"pass","battery":"8h"}', 0, @admin_user_id, @now, 1, '/reports/qi-008.pdf', '巡检机器人系统检验', @now, @now),
('TEST-QI-009', 'TEST-QI-009', '550e8400-e29b-41d4-a716-446655440028', 'ipqc', 'production_order', 'TEST-PO-008', 'TEST-PO-008', 'TEST-PROJ-008', NULL, 'qualified', '{"ai_accuracy":"99%","video_analysis":"pass","detection":"fire/smoke"}', 0, @admin_user_id, @now, 1, '/reports/qi-009.pdf', 'AI视频分析系统检验', @now, @now),
('TEST-QI-010', 'TEST-QI-010', '550e8400-e29b-41d4-a716-446655440029', 'final', 'production_order', 'TEST-PO-009', 'TEST-PO-009', 'TEST-PROJ-009', NULL, 'qualified', '{"system_modules":"CMMS/EMS/WMS","scalability":"enterprise","security":"pass"}', 0, @admin_user_id, '2024-05-22 14:00:00.000', 1, '/reports/qi-010.pdf', '运维管理平台终检通过', @now, @now),
('TEST-QI-011', 'TEST-QI-011', NULL, 'material', 'purchase_order', 'TEST-PURCH-010', 'TEST-PURCH-010', 'TEST-PROJ-010', NULL, 'pending', NULL, 0, @admin_user_id, @now, 0, NULL, '工控安全平台设备待检', @now, @now);

-- =====================================================
-- 十、出库记录 (所有字段完整)
-- =====================================================

INSERT INTO outbound_orders (id, doc_no, project_id, batch_id, correlation_id, material_id, warehouse_id, quantity, lot_no, shipment_id, status, remark, created_by, created_at, updated_at, deleted_at) VALUES
('TEST-OB-001', 'TEST-OB-001', 'TEST-PROJ-001', NULL, 'TEST-PO-001', '550e8400-e29b-41d4-a716-446655440004', @wh_wip, 16, 'LOT-CAM-001', NULL, 'shipped', '视频监控摄像机领用', @admin_user_id, @now, @now, NULL),
('TEST-OB-002', 'TEST-OB-002', 'TEST-PROJ-002', NULL, 'TEST-PO-002', '550e8400-e29b-41d4-a716-446655440005', @wh_raw, 32, 'LOT-GUN-001', NULL, 'draft', '枪机领用', @admin_user_id, @now, @now, NULL),
('TEST-OB-003', 'TEST-OB-003', 'TEST-PROJ-003', NULL, 'TEST-PO-003', '550e8400-e29b-41d4-a716-446655440060', @wh_finished, 4, 'FG-PWR-001', NULL, 'shipped', '配电房监控系统成品出库', @admin_user_id, @now, @now, NULL),
('TEST-OB-004', 'TEST-OB-004', 'TEST-PROJ-006', NULL, 'TEST-PO-006', '550e8400-e29b-41d4-a716-446655440040', @wh_raw, 6, 'LOT-BD-CN-001', NULL, 'confirmed', '数据中台服务器领用', @admin_user_id, @now, @now, NULL),
('TEST-OB-005', 'TEST-OB-005', 'TEST-PROJ-009', NULL, 'TEST-PO-009', '550e8400-e29b-41d4-a716-446655440066', @wh_finished, 2, 'FG-PWR-002', NULL, 'shipped', '运维管理平台成品发货', @admin_user_id, @now, @now, NULL);

-- =====================================================
-- 十一、发货记录 (所有字段完整)
-- =====================================================

INSERT INTO shipments (id, shipment_no, sales_order_id, correlation_id, project_id, batch_id, carrier, tracking_no, status, shipping_date, estimated_arrival, actual_arrival, delivery_proof_url, created_by, created_at, updated_at) VALUES
('TEST-SHIP-001', 'TEST-SHIP-001', 'TEST-SO-001', 'TEST-OB-001', 'TEST-PROJ-001', NULL, '顺丰速运', 'SF-001234567890', 'in_transit', @now, '2024-06-27', NULL, NULL, @admin_user_id, @now, @now),
('TEST-SHIP-002', 'TEST-SHIP-002', 'TEST-SO-003', 'TEST-OB-003', 'TEST-PROJ-003', NULL, '德邦物流', 'DB-002345678901', 'delivered', '2024-06-20 09:00:00.000', '2024-06-25', '2024-06-24 14:30:00.000', '/proof/delivery-002.pdf', @admin_user_id, @now, @now),
('TEST-SHIP-003', 'TEST-SHIP-003', 'TEST-SO-009', 'TEST-OB-005', 'TEST-PROJ-009', NULL, '中通快递', 'ZT-003456789012', 'delivered', '2024-05-25 10:00:00.000', '2024-05-30', '2024-05-28 16:00:00.000', '/proof/delivery-003.pdf', @admin_user_id, @now, @now);

-- 物流跟踪记录
INSERT INTO shipment_tracks (id, shipment_id, status, location, description, tracked_at) VALUES
('TEST-TRACK-001-1', 'TEST-SHIP-001', 'picked_up', '上海市浦东新区', '快递员已取件', @now),
('TEST-TRACK-001-2', 'TEST-SHIP-001', 'in_transit', '上海市转运中心', '已到达上海转运中心', @now),
('TEST-TRACK-002-1', 'TEST-SHIP-002', 'picked_up', '上海市嘉定区', '已揽收', '2024-06-20 10:00:00.000'),
('TEST-TRACK-002-2', 'TEST-SHIP-002', 'delivered', '上海市嘉定区安亭镇', '本人签收', '2024-06-24 14:30:00.000'),
('TEST-TRACK-003-1', 'TEST-SHIP-003', 'picked_up', '杭州市余杭区', '已揽收', '2024-05-25 11:00:00.000'),
('TEST-TRACK-003-2', 'TEST-SHIP-003', 'delivered', '杭州市余杭区仓前街道', '前台签收', '2024-05-28 16:00:00.000');

-- 签收确认
INSERT INTO delivery_confirmations (id, shipment_id, signer_name, signed_at, remark, created_at) VALUES
('TEST-DC-001', 'TEST-SHIP-002', '周经理', '2024-06-24 14:30:00.000', '数量正确，包装完好', '2024-06-24 14:30:00.000'),
('TEST-DC-002', 'TEST-SHIP-003', '何经理', '2024-05-28 16:00:00.000', '验收合格', '2024-05-28 16:00:00.000');

-- =====================================================
-- 十二、发票与付款 (所有字段完整)
-- =====================================================

INSERT INTO invoices (id, invoice_no, invoice_type, reference_type, reference_id, correlation_id, project_id, batch_id, customer_id, total_amount, tax_amount, currency, status, issue_date, due_date, remark, created_by, created_at, updated_at) VALUES
('TEST-INV-001', 'TEST-INV-001', 'vat_special', 'sales_order', 'TEST-SO-001', 'TEST-SO-001', 'TEST-PROJ-001', NULL, '550e8400-e29b-41d4-a716-446655440014', 280000.00, 36400.00, 'CNY', 'paid', '2024-02-20', '2024-03-20', '视频监控系统第一批发票', @admin_user_id, @now, @now),
('TEST-INV-002', 'TEST-INV-002', 'vat_special', 'sales_order', 'TEST-SO-001', 'TEST-SO-001', 'TEST-PROJ-001', NULL, '550e8400-e29b-41d4-a716-446655440014', 300000.00, 39000.00, 'CNY', 'issued', '2024-05-15', '2024-06-15', '视频监控系统第二批发票', @admin_user_id, @now, @now),
('TEST-INV-003', 'TEST-INV-003', 'vat_special', 'sales_order', 'TEST-SO-003', 'TEST-SO-003', 'TEST-PROJ-003', NULL, '550e8400-e29b-41d4-a716-446655440070', 280000.00, 36400.00, 'CNY', 'paid', '2024-06-30', '2024-07-30', '配电房监控系统全额发票', @admin_user_id, @now, @now),
('TEST-INV-004', 'TEST-INV-004', 'vat_special', 'sales_order', 'TEST-SO-004', 'TEST-SO-004', 'TEST-PROJ-004', NULL, '550e8400-e29b-41d4-a716-446655440071', 180000.00, 23400.00, 'CNY', 'paid', '2024-04-15', '2024-05-15', '环境监测系统进度款发票', @admin_user_id, @now, @now),
('TEST-INV-005', 'TEST-INV-005', 'vat_special', 'sales_order', 'TEST-SO-006', 'TEST-SO-006', 'TEST-PROJ-006', NULL, '550e8400-e29b-41d4-a716-446655440014', 490000.00, 63700.00, 'CNY', 'paid', '2024-03-20', '2024-04-20', '数据中台首批发票', @admin_user_id, @now, @now),
('TEST-INV-006', 'TEST-INV-006', 'vat_special', 'sales_order', 'TEST-SO-008', 'TEST-SO-008', 'TEST-PROJ-008', NULL, '550e8400-e29b-41d4-a716-446655440074', 425000.00, 55250.00, 'CNY', 'paid', '2024-02-15', '2024-03-15', 'AI视频分析系统预付款发票', @admin_user_id, @now, @now),
('TEST-INV-007', 'TEST-INV-007', 'vat_special', 'sales_order', 'TEST-SO-009', 'TEST-SO-009', 'TEST-PROJ-009', NULL, '550e8400-e29b-41d4-a716-446655440075', 420000.00, 54600.00, 'CNY', 'paid', '2024-05-31', '2024-06-30', '运维管理平台全额发票', @admin_user_id, @now, @now);

-- 付款记录
INSERT INTO payments (id, payment_no, invoice_id, amount, payment_method, paid_at, remark, created_by, created_at) VALUES
('TEST-PAY-001', 'TEST-PAY-001', 'TEST-INV-001', 316400.00, 'bank_transfer', '2024-03-15 10:00:00.000', '视频监控系统电汇付款', @admin_user_id, '2024-03-15 10:00:00.000'),
('TEST-PAY-002', 'TEST-PAY-002', 'TEST-INV-003', 316400.00, 'bank_transfer', '2024-07-15 09:30:00.000', '配电房监控系统银行转账', @admin_user_id, '2024-07-15 09:30:00.000'),
('TEST-PAY-003', 'TEST-PAY-003', 'TEST-INV-004', 203400.00, 'bank_transfer', '2024-05-10 14:00:00.000', '环境监测系统承兑汇票', @admin_user_id, '2024-05-10 14:00:00.000'),
('TEST-PAY-004', 'TEST-PAY-004', 'TEST-INV-005', 553700.00, 'bank_transfer', '2024-04-10 11:00:00.000', '数据中台进度款支付', @admin_user_id, '2024-04-10 11:00:00.000'),
('TEST-PAY-005', 'TEST-PAY-005', 'TEST-INV-006', 480250.00, 'bank_transfer', '2024-03-01 15:30:00.000', 'AI视频分析系统预付款', @admin_user_id, '2024-03-01 15:30:00.000'),
('TEST-PAY-006', 'TEST-PAY-006', 'TEST-INV-007', 474600.00, 'bank_transfer', '2024-06-20 10:30:00.000', '运维管理平台货款结清', @admin_user_id, '2024-06-20 10:30:00.000');

-- =====================================================
-- 十三、合同 (所有字段完整)
-- =====================================================

INSERT INTO contracts (id, contract_no, title, contract_type, stage, reference_type, reference_id, party_type, party_id, party_name, material_id, material_name, correlation_id, project_id, batch_id, total_amount, currency, status, sign_date, effective_date, expiry_date, remark, created_by, created_at, updated_at) VALUES
('TEST-CON-001', 'TEST-CON-001', '110kV变电站视频监控系统合同', 'sales', 'execution', 'project', 'TEST-PROJ-001', 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, 'TEST-PROJ-001', 'TEST-PROJ-001', NULL, 580000.00, 'CNY', 'active', '2024-01-18', '2024-01-20', '2024-12-31', '视频监控系统集成合同', @admin_user_id, @now, @now),
('TEST-CON-002', 'TEST-CON-002', '输电线路在线监测系统合同', 'sales', 'execution', 'project', 'TEST-PROJ-002', 'customer', '550e8400-e29b-41d4-a716-446655440015', '广州智造电子有限公司', NULL, NULL, 'TEST-PROJ-002', 'TEST-PROJ-002', NULL, 420000.00, 'CNY', 'active', '2024-02-08', '2024-02-10', '2024-11-30', '输电线路监测方案合同', @admin_user_id, @now, @now),
('TEST-CON-003', 'TEST-CON-003', '智能配电房监控系统合同', 'sales', 'closed', 'project', 'TEST-PROJ-003', 'customer', '550e8400-e29b-41d4-a716-446655440070', '上海精密塑料制品厂', NULL, NULL, 'TEST-PROJ-003', 'TEST-PROJ-003', NULL, 280000.00, 'CNY', 'completed', '2024-01-03', '2024-01-05', '2024-06-30', '配电房监控已交付', @admin_user_id, @now, @now),
('TEST-CON-004', 'TEST-CON-004', '变电站环境监测系统合同', 'sales', 'execution', 'project', 'TEST-PROJ-004', 'customer', '550e8400-e29b-41d4-a716-446655440071', '深圳钣金制造有限公司', NULL, NULL, 'TEST-PROJ-004', 'TEST-PROJ-004', NULL, 360000.00, 'CNY', 'active', '2024-03-10', '2024-03-15', '2024-09-30', '多传感器集成环境监测', @admin_user_id, @now, @now),
('TEST-CON-005', 'TEST-CON-005', '电力大数据分析平台合同', 'sales', 'execution', 'project', 'TEST-PROJ-005', 'customer', '550e8400-e29b-41d4-a716-446655440072', '成都新材料研究院', NULL, NULL, 'TEST-PROJ-005', 'TEST-PROJ-005', NULL, 1200000.00, 'CNY', 'active', '2024-01-22', '2024-01-25', '2024-12-31', '大数据平台建设项目', @admin_user_id, @now, @now),
('TEST-CON-006', 'TEST-CON-006', '电网运行数据中台合同', 'sales', 'execution', 'project', 'TEST-PROJ-006', 'customer', '550e8400-e29b-41d4-a716-446655440014', '北京智能科技有限公司', NULL, NULL, 'TEST-PROJ-006', 'TEST-PROJ-006', NULL, 980000.00, 'CNY', 'active', '2024-02-18', '2024-02-20', '2024-10-31', '数据中台建设合同', @admin_user_id, @now, @now),
('TEST-CON-007', 'TEST-CON-007', '变电站智能巡检系统合同', 'sales', 'execution', 'project', 'TEST-PROJ-007', 'customer', '550e8400-e29b-41d4-a716-446655440073', '武汉医疗器械集团', NULL, NULL, 'TEST-PROJ-007', 'TEST-PROJ-007', NULL, 720000.00, 'CNY', 'active', '2024-03-18', '2024-03-20', '2024-08-31', 'AI巡检机器人部署', @admin_user_id, @now, @now),
('TEST-CON-008', 'TEST-CON-008', 'AI视频分析系统合同', 'sales', 'execution', 'project', 'TEST-PROJ-008', 'customer', '550e8400-e29b-41d4-a716-446655440074', '西安航空制造有限公司', NULL, NULL, 'TEST-PROJ-008', 'TEST-PROJ-008', NULL, 850000.00, 'CNY', 'active', '2024-01-12', '2024-01-15', '2024-12-31', 'AI视频分析系统建设', @admin_user_id, @now, @now),
('TEST-CON-009', 'TEST-CON-009', '电力运维管理平台合同', 'sales', 'closed', 'project', 'TEST-PROJ-009', 'customer', '550e8400-e29b-41d4-a716-446655440075', '杭州LED光电科技', NULL, NULL, 'TEST-PROJ-009', 'TEST-PROJ-009', NULL, 420000.00, 'CNY', 'completed', '2024-01-05', '2024-01-08', '2024-05-31', '运维平台已交付', @admin_user_id, @now, @now),
('TEST-CON-010', 'TEST-CON-010', '工业控制安全平台合同', 'sales', 'execution', 'project', 'TEST-PROJ-010', 'customer', '550e8400-e29b-41d4-a716-446655440076', '南京物联网科技公司', NULL, NULL, 'TEST-PROJ-010', 'TEST-PROJ-010', NULL, 560000.00, 'CNY', 'active', '2024-04-08', '2024-04-10', '2024-12-31', '工控安全平台开发', @admin_user_id, @now, @now);

-- =====================================================
-- 十四、审批记录 (所有字段完整)
-- =====================================================

INSERT INTO approval_records (id, entity_type, entity_id, approval_type, status, approver_id, approver_name, comment, created_at, approved_at) VALUES
('TEST-APR-001', 'purchase_order', 'TEST-PURCH-001', 'po_approval', 'approved', @admin_user_id, 'Admin User', '价格合理，同意采购', @now, @now),
('TEST-APR-002', 'purchase_order', 'TEST-PURCH-002', 'po_approval', 'approved', @admin_user_id, 'Admin User', '同意采购', @now, @now),
('TEST-APR-003', 'purchase_order', 'TEST-PURCH-003', 'po_approval', 'approved', @admin_user_id, 'Admin User', '已审批', @now, '2024-02-01 09:00:00.000'),
('TEST-APR-004', 'sales_order', 'TEST-SO-001', 'so_approval', 'approved', @admin_user_id, 'Admin User', '订单条件已确认', @now, @now),
('TEST-APR-005', 'sales_order', 'TEST-SO-002', 'so_approval', 'approved', @admin_user_id, 'Admin User', '同意签订', @now, @now),
('TEST-APR-006', 'contract', 'TEST-CON-001', 'contract_approval', 'approved', @admin_user_id, 'Admin User', '法务审核通过', @now, @now);

-- =====================================================
-- 十五、项目关联 (所有字段完整)
-- =====================================================

INSERT INTO project_relations (id, source_project_id, target_project_id, relation_type, remark, created_at) VALUES
('TEST-PR-001', 'TEST-PROJ-001', 'TEST-PROJ-006', 'related', '同属北京智能科技客户-视频监控与数据中台', @now),
('TEST-PR-002', 'TEST-PROJ-003', 'TEST-PROJ-004', 'related', '配电房与变电站环境监测系统关联', @now);

-- =====================================================
-- 十六、现场文档/交付物记录 (所有字段完整)
-- =====================================================

INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, ext_data, remark, created_by, created_at, updated_at, deleted_at) VALUES
('TEST-FD-001', 'quality', 'DOC-QC-001', 'TEST-PROJ-001', NULL, 'TEST-QI-001', 'issued', '{"doc_type":"inspection_report","revision":"A0"}', '首件检验报告', @admin_user_id, @now, @now, NULL),
('TEST-FD-002', 'production', 'DOC-PD-001', 'TEST-PROJ-003', NULL, 'TEST-PO-003', 'issued', '{"doc_type":"process_record","revision":"1.0"}', '生产过程记录', @admin_user_id, '2024-06-18 18:00:00.000', '2024-06-18 18:00:00.000', NULL),
('TEST-FD-003', 'shipment', 'DOC-SH-001', 'TEST-PROJ-003', NULL, 'TEST-SHIP-002', 'issued', '{"doc_type":"delivery_note","revision":"1.0"}', '发货单', @admin_user_id, '2024-06-20 09:00:00.000', '2024-06-20 09:00:00.000', NULL);

-- =====================================================
-- 输出统计信息
-- =====================================================
SELECT '=== 测试数据创建完成 ===' AS message;
SELECT '10个项目' AS data_type, COUNT(*) AS count FROM projects WHERE code LIKE 'TEST-%';
SELECT '10个销售订单' AS data_type, COUNT(*) AS count FROM sales_orders WHERE order_no LIKE 'TEST-SO-%';
SELECT '10条销售订单明细' AS data_type, COUNT(*) AS count FROM sales_order_items WHERE order_id LIKE 'TEST-SO-%';
SELECT '10个生产订单' AS data_type, COUNT(*) AS count FROM production_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '9条报工记录' AS data_type, COUNT(*) AS count FROM work_reports WHERE order_id LIKE 'TEST-PO-%';
SELECT '10个采购订单' AS data_type, COUNT(*) AS count FROM purchase_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '23条采购明细' AS data_type, COUNT(*) AS count FROM purchase_order_items WHERE order_id LIKE 'TEST-PURCH-%';
SELECT '10个BOM' AS data_type, COUNT(*) AS count FROM boms WHERE id LIKE 'TEST-BOM-%';
SELECT '17条BOM明细' AS data_type, COUNT(*) AS count FROM bom_items WHERE bom_id LIKE 'TEST-BOM-%';
SELECT '7个物料批次' AS data_type, COUNT(*) AS count FROM goods_batches WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '6条批次追溯事件' AS data_type, COUNT(*) AS count FROM batch_lineage_events WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '9条库存记录' AS data_type, COUNT(*) AS count FROM inventory WHERE id LIKE 'TEST-INV-%';
SELECT '5条库存事务' AS data_type, COUNT(*) AS count FROM inventory_transactions WHERE transaction_no LIKE 'TEST-TRX-%';
SELECT '11个质检记录' AS data_type, COUNT(*) AS count FROM quality_inspections WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '5个出库记录' AS data_type, COUNT(*) AS count FROM outbound_orders WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '3个发货记录' AS data_type, COUNT(*) AS count FROM shipments WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '6条物流跟踪' AS data_type, COUNT(*) AS count FROM shipment_tracks WHERE shipment_id LIKE 'TEST-SHIP-%';
SELECT '2条签收确认' AS data_type, COUNT(*) AS count FROM delivery_confirmations WHERE shipment_id LIKE 'TEST-SHIP-%';
SELECT '7张发票' AS data_type, COUNT(*) AS count FROM invoices WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '6条付款记录' AS data_type, COUNT(*) AS count FROM payments WHERE payment_no LIKE 'TEST-PAY-%';
SELECT '10份合同' AS data_type, COUNT(*) AS count FROM contracts WHERE project_id LIKE 'TEST-PROJ-%';
SELECT '6条审批记录' AS data_type, COUNT(*) AS count FROM approval_records WHERE entity_id LIKE 'TEST-%';
SELECT '2条项目关联' AS data_type, COUNT(*) AS count FROM project_relations WHERE source_project_id LIKE 'TEST-PROJ-%';
SELECT '3份现场文档' AS data_type, COUNT(*) AS count FROM field_documents WHERE project_id LIKE 'TEST-PROJ-%';
