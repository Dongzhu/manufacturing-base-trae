-- ============================================================
-- 视频监控专项物料主数据（优化02 V6.0 BOM L3/L4 基础物料）
-- 用法：go run ./cmd/loadtestdata database/test-data/power-grid-vs-materials.sql
-- ============================================================
SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

INSERT IGNORE INTO materials (id, code, name, spec, unit, category, ext_attrs, created_at, updated_at) VALUES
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
('vs-mat-012', 'SW-A-VMS', '监控管理平台软件', '电力视频监控专用平台', 'set', 'SW-A', JSON_OBJECT('license_channels', 100), NOW(3), NOW(3));

SELECT 'VS视频监控物料导入完成' AS message, COUNT(*) AS material_count FROM materials WHERE code LIKE 'HW-%' OR code IN ('HW-A-CAM','HW-A-NVR');
