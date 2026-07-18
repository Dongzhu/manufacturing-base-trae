SET FOREIGN_KEY_CHECKS = 0;

-- 删除现有的PWR资产数据
DELETE FROM field_documents WHERE field_doc_no LIKE 'AST-PWR-%';

-- 为项目1添加资产数据
SET @p1_id = 'a1000001-0000-0000-0000-000000000101';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000201', 'asset', 'AST-PWR-101-001', @p1_id, 'c1000001-0000-0000-0000-000000000101', 'active', '500kV智能终端转固', '{"asset_code":"AST-500-001","asset_name":"500kV变电站智能监控终端","category":"电力设备","location":"华东电网500kV变电站","value":2500000.00,"depreciation_method":"直线法","useful_life":20}', NOW(3), NOW(3)),
('f1000001-0000-0000-0000-000000000202', 'asset', 'AST-PWR-101-002', @p1_id, 'c1000001-0000-0000-0000-000000000101', 'active', '视频监控系统转固', '{"asset_code":"AST-VMS-001","asset_name":"视频监控系统","category":"监控设备","location":"华东电网500kV变电站","value":850000.00,"depreciation_method":"直线法","useful_life":8}', NOW(3), NOW(3));

-- 为项目2添加资产数据
SET @p2_id = 'a1000001-0000-0000-0000-000000000102';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000203', 'asset', 'AST-PWR-102-001', @p2_id, 'c1000001-0000-0000-0000-000000000102', 'pending', '数字化控制柜转固', '{"asset_code":"AST-220-001","asset_name":"220kV配电站数字化控制柜","category":"电力设备","location":"华中电网220kV配电站","value":1200000.00,"depreciation_method":"直线法","useful_life":15}', NOW(3), NOW(3));

-- 为项目3添加资产数据
SET @p3_id = 'a1000001-0000-0000-0000-000000000103';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000204', 'asset', 'AST-PWR-103-001', @p3_id, 'c1000001-0000-0000-0000-000000000103', 'active', '智能调度系统转固', '{"asset_code":"AST-DIS-001","asset_name":"省级智能调度系统","category":"软件系统","location":"西北电网调度中心","value":5800000.00,"depreciation_method":"直线法","useful_life":5}', NOW(3), NOW(3)),
('f1000001-0000-0000-0000-000000000205', 'asset', 'AST-PWR-103-002', @p3_id, 'c1000001-0000-0000-0000-000000000103', 'active', '数据采集终端转固', '{"asset_code":"AST-DAT-001","asset_name":"数据采集终端集群","category":"通信设备","location":"西北电网各变电站","value":1500000.00,"depreciation_method":"直线法","useful_life":10}', NOW(3), NOW(3));

-- 为项目5添加资产数据
SET @p5_id = 'a1000001-0000-0000-0000-000000000105';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000206', 'asset', 'AST-PWR-105-001', @p5_id, 'c1000001-0000-0000-0000-000000000105', 'draft', '特高压控制保护系统转固', '{"asset_code":"AST-UHV-001","asset_name":"1000kV特高压控制保护系统","category":"电力设备","location":"蒙西-天津特高压线路","value":12500000.00,"depreciation_method":"直线法","useful_life":25}', NOW(3), NOW(3));

-- 为项目6添加资产数据
SET @p6_id = 'a1000001-0000-0000-0000-000000000106';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000207', 'asset', 'AST-PWR-106-001', @p6_id, 'c1000001-0000-0000-0000-000000000106', 'active', '分布式光伏监控转固', '{"asset_code":"AST-PV-001","asset_name":"分布式光伏监控平台","category":"软件系统","location":"浙江分布式光伏示范区","value":3200000.00,"depreciation_method":"直线法","useful_life":5}', NOW(3), NOW(3));

-- 为项目7添加资产数据（服务型项目）
SET @p7_id = 'a1000001-0000-0000-0000-000000000107';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000208', 'asset', 'AST-PWR-107-001', @p7_id, 'c1000001-0000-0000-0000-000000000107', 'pending', '智能终端设备转固', '{"asset_code":"AST-TER-001","asset_name":"配电网智能终端","category":"电力设备","location":"西南电网配电网","value":4500000.00,"depreciation_method":"直线法","useful_life":12}', NOW(3), NOW(3));

-- 为项目8添加资产数据
SET @p8_id = 'a1000001-0000-0000-0000-000000000108';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000209', 'asset', 'AST-PWR-108-001', @p8_id, 'c1000001-0000-0000-0000-000000000108', 'draft', '储能电站运维系统转固', '{"asset_code":"AST-ESS-001","asset_name":"储能电站智能运维系统","category":"软件系统","location":"华东电网储能电站","value":6800000.00,"depreciation_method":"直线法","useful_life":8}', NOW(3), NOW(3));

-- 为项目9添加资产数据（已存在一个，添加更多）
SET @p9_id = 'a1000001-0000-0000-0000-000000000109';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000210', 'asset', 'AST-PWR-109-002', @p9_id, 'c1000001-0000-0000-0000-000000000109', 'active', '新能源接入控制转固', '{"asset_code":"AST-NEA-001","asset_name":"新能源接入控制系统","category":"电力设备","location":"华北电网新能源汇集站","value":8900000.00,"depreciation_method":"直线法","useful_life":15}', NOW(3), NOW(3)),
('f1000001-0000-0000-0000-000000000211', 'asset', 'AST-PWR-109-003', @p9_id, 'c1000001-0000-0000-0000-000000000109', 'active', 'SCADA系统转固', '{"asset_code":"AST-SCA-001","asset_name":"SCADA监控系统","category":"软件系统","location":"华北电网调度中心","value":2300000.00,"depreciation_method":"直线法","useful_life":6}', NOW(3), NOW(3));

-- 为项目10添加资产数据（服务型项目）
SET @p10_id = 'a1000001-0000-0000-0000-000000000110';
INSERT INTO field_documents (id, module_type, field_doc_no, project_id, correlation_id, status, remark, ext_data, created_at, updated_at)
VALUES 
('f1000001-0000-0000-0000-000000000212', 'asset', 'AST-PWR-110-001', @p10_id, 'c1000001-0000-0000-0000-000000000110', 'pending', '数字孪生平台转固', '{"asset_code":"AST-DT-001","asset_name":"数字孪生平台","category":"软件系统","location":"南方电网总部","value":15000000.00,"depreciation_method":"直线法","useful_life":5}', NOW(3), NOW(3));

SET FOREIGN_KEY_CHECKS = 1;

SELECT '资产数据添加完成' as result;