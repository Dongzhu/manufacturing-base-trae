-- 055 BOM 模板库种子数据
-- 12 个行业标准模板，覆盖电力装备 / 工业控制 / 智能制造 / 新能源 / 食品机械 / 医疗器械 / 汽车零部件
-- 数值均遵循"四舍五入保留两位小数"项目硬约束

SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 清理已有同名种子（保留用户自定义）
DELETE FROM bom_config_templates WHERE code LIKE 'TPL_INDUSTRY_%';

-- ============= 1. 智能控制器（电子工业）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_001', '智能控制器标准BOM', 'TPL_INDUSTRY_001', '电子工业 · 智能控制器产品级标准BOM，包含主控板/电源/外壳/接口/接线端子', 'electronics', 'product', '{"items":[{"material_code":"MAT-MCU-001","name":"STM32F4主控芯片","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-PCB-001","name":"主控电路板(4层)","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-PWR-001","name":"DC24V开关电源","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CSE-001","name":"铝合金外壳","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CON-001","name":"凤凰端子5P","quantity":2.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '电子,控制器,标准', '1.0', NOW(), NOW());

-- ============= 2. 低压配电柜（电力装备）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_002', '低压配电柜标准BOM', 'TPL_INDUSTRY_001A', '电力装备 · 400V低压配电柜产品级模板，含主开关/分路断路器/母线/计量', 'power', 'product', '{"items":[{"material_code":"MAT-MCB-001","name":"400V/630A主断路器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-MCB-002","name":"400V/100A分路断路器","quantity":8.00,"unit":"pcs"},{"material_code":"MAT-BUSBAR","name":"TMY-100×10铜母线","quantity":12.50,"unit":"m"},{"material_code":"MAT-CT","name":"电流互感器400/5A","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-METER","name":"多功能电表","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ENCL","name":"配电柜体 2000x800x600","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '电力,配电,低压', '1.0', NOW(), NOW());

-- ============= 3. 工业 PLC 控制柜（工业控制）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_003', '工业PLC控制柜标准BOM', 'TPL_INDUSTRY_002A', '工业控制 · 西门子S7-1500系列PLC控制柜模板', 'industrial_control', 'product', '{"items":[{"material_code":"MAT-PLC-CPU","name":"S7-1500 CPU 1515","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-PLC-DI","name":"DI 32x24VDC模块","quantity":2.00,"unit":"pcs"},{"material_code":"MAT-PLC-DO","name":"DO 32x24VDC模块","quantity":2.00,"unit":"pcs"},{"material_code":"MAT-PLC-AI","name":"AI 8xU/I/RTD模块","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-HMI","name":"10寸触摸屏 KTP1200","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-RELAY","name":"24V中间继电器","quantity":12.00,"unit":"pcs"},{"material_code":"MAT-ENCL-PLC","name":"PLC柜体 2000x800x600","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, 'PLC,西门子,工业控制', '1.0', NOW(), NOW());

-- ============= 4. 变频器柜（工业控制）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_004', '变频器柜标准BOM', 'TPL_INDUSTRY_003A', '工业控制 · ABB/西门子变频器柜产品级模板', 'industrial_control', 'product', '{"items":[{"material_code":"MAT-VFD-22","name":"22kW变频器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-LINE-FILTER","name":"输入电抗器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-OUT-FILTER","name":"输出电抗器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-BREAKER-VFD","name":"40A断路器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-FAN","name":"柜内散热风扇","quantity":2.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '变频器,VFD,工业控制', '1.0', NOW(), NOW());

-- ============= 5. 光伏逆变器（新能源）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_005', '光伏逆变器标准BOM', 'TPL_INDUSTRY_004A', '新能源 · 50kW组串式光伏逆变器产品级模板', 'renewable', 'product', '{"items":[{"material_code":"MAT-IGBT","name":"IGBT模块 1200V/600A","quantity":6.00,"unit":"pcs"},{"material_code":"MAT-DSP","name":"DSP控制板 TMS320F28377","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CAP-DC","name":"DC-Link电容 1100uF","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-INDUCTOR","name":"输出滤波电感","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-COOLER","name":"铝散热器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ENCL-PV","name":"IP65户外机箱","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '光伏,逆变器,新能源', '1.0', NOW(), NOW());

-- ============= 6. 电池PACK（新能源）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_006', '动力电池PACK标准BOM', 'TPL_INDUSTRY_005A', '新能源 · 电动汽车动力电池PACK(1P48S)产品级模板', 'renewable', 'product', '{"items":[{"material_code":"MAT-CELL-NMC","name":"NMC811电芯 50Ah","quantity":48.00,"unit":"pcs"},{"material_code":"MAT-BMU","name":"电池管理主控BMU","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CMU","name":"电池管理从控CMU","quantity":4.00,"unit":"pcs"},{"material_code":"MAT-BUSBAR-PACK","name":"铜排连接片","quantity":96.00,"unit":"pcs"},{"material_code":"MAT-COOL-PACK","name":"液冷板组件","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CASE-PACK","name":"铝合金箱体","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '电池,PACK,新能源', '1.0', NOW(), NOW());

-- ============= 7. 食品包装机械（食品机械）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_007', '立式包装机标准BOM', 'TPL_INDUSTRY_006A', '食品机械 · 立式包装机产品级模板，含送料/封口/切刀', 'food_machinery', 'product', '{"items":[{"material_code":"MAT-SERVO-PKG","name":"1.5kW伺服电机","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-HEATER","name":"封口加热块","quantity":2.00,"unit":"pcs"},{"material_code":"MAT-CUTTER","name":"切刀组件","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-FEEDER","name":"螺杆送料器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-FRAME-PKG","name":"304不锈钢机架","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '食品,包装,机械', '1.0', NOW(), NOW());

-- ============= 8. 注塑机（智能制造）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_008', '注塑机标准BOM', 'TPL_INDUSTRY_007A', '智能制造 · 200T注塑机产品级模板', 'smart_manufacturing', 'product', '{"items":[{"material_code":"MAT-INJ-CYL","name":"注塑油缸 Φ200","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-INJ-SCREW","name":"注塑螺杆 Φ55","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-INJ-MOLD","name":"标准模具","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-SERVO-PUMP","name":"伺服油泵 37kW","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-HEATER-BAND","name":"加热圈","quantity":4.00,"unit":"pcs"},{"material_code":"MAT-FRAME-INJ","name":"铸钢机架","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '注塑机,智能制造', '1.0', NOW(), NOW());

-- ============= 9. 医疗监护仪（医疗器械）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_009', '医疗监护仪标准BOM', 'TPL_INDUSTRY_008A', '医疗器械 · 多参数监护仪产品级模板', 'medical', 'product', '{"items":[{"material_code":"MAT-MED-DSP","name":"医疗级DSP处理板","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-MED-DISP","name":"15寸医疗级液晶屏","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ECG","name":"心电采集模块","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-SPO2","name":"血氧探头模块","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-NIBP","name":"血压测量模块","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-BAT-MED","name":"锂电池 14.4V/6.8Ah","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '医疗,监护仪', '1.0', NOW(), NOW());

-- ============= 10. 汽车零部件（汽车零部件）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_010', '汽车发动机BOM', 'TPL_INDUSTRY_009A', '汽车零部件 · 1.5T汽油发动机产品级模板', 'automotive', 'product', '{"items":[{"material_code":"MAT-ENG-BLOCK","name":"发动机缸体","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ENG-HEAD","name":"发动机缸盖","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-PISTON","name":"活塞 Φ77","quantity":4.00,"unit":"pcs"},{"material_code":"MAT-CRKSHAFT","name":"曲轴","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-CAMSHAFT","name":"凸轮轴","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-INJ-ECU","name":"发动机ECU","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-TURBO","name":"涡轮增压器","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '汽车,发动机', '1.0', NOW(), NOW());

-- ============= 11. 电梯控制柜（特种设备）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_011', '电梯控制柜标准BOM', 'TPL_INDUSTRY_010A', '特种设备 · 客梯控制柜产品级模板', 'special_equipment', 'product', '{"items":[{"material_code":"MAT-ELV-INV","name":"电梯专用变频器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ELV-CB","name":"主控制板","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ELV-DOOR","name":"门机控制器","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-ELV-CONTACT","name":"交流接触器","quantity":4.00,"unit":"pcs"},{"material_code":"MAT-ELV-BRAKE","name":"抱闸线圈","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '电梯,控制柜', '1.0', NOW(), NOW());

-- ============= 12. 通信基站（通信设备）=============
INSERT INTO bom_config_templates (id, name, code, description, industry_type, scope, template_data, formulas, is_active, tags, version, created_at, updated_at) VALUES
('TPL_INDUSTRY_012', '5G基站BOM', 'TPL_INDUSTRY_011A', '通信设备 · 5G宏基站产品级模板', 'telecom', 'product', '{"items":[{"material_code":"MAT-BBU","name":"基带处理单元 BBU","quantity":1.00,"unit":"pcs"},{"material_code":"MAT-RRU-64","name":"64TR RRU","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-ANT-MASS","name":"Massive MIMO天线","quantity":3.00,"unit":"pcs"},{"material_code":"MAT-PSU-48","name":"-48V开关电源","quantity":2.00,"unit":"pcs"},{"material_code":"MAT-CABINET-OUT","name":"户外一体化机柜","quantity":1.00,"unit":"pcs"}],"formulas":[{"target":"quantity","expr":"qty * 1.00"}]}', NULL, 1, '5G,通信,基站', '1.0', NOW(), NOW());
