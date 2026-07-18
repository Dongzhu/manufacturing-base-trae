-- BOM深化设计：多类型BOM支持(DBOM/EBOM/PBOM/MBOM/SBOM/工程BOM) + 双行业场景 + 工艺路线 + 成本核算 + 变更管理
-- 版本：V4.0 BOM Deep Design
-- 日期：2026-07-02

-- =====================================================
-- 1. materials表扩展：物料属性增强
-- =====================================================
ALTER TABLE materials
  ADD COLUMN material_type VARCHAR(30) DEFAULT 'purchased' AFTER category,
  ADD COLUMN make_or_buy VARCHAR(20) DEFAULT 'buy' AFTER material_type,
  ADD COLUMN drawing_no VARCHAR(50) NULL AFTER make_or_buy,
  ADD COLUMN material_version VARCHAR(20) DEFAULT '1.0' AFTER drawing_no,
  ADD COLUMN unit_price DECIMAL(12,2) DEFAULT 0 AFTER material_version,
  ADD COLUMN lead_time_days INT DEFAULT 7 AFTER unit_price,
  ADD COLUMN preferred_supplier_id VARCHAR(20) NULL AFTER lead_time_days,
  ADD COLUMN is_virtual TINYINT(1) DEFAULT 0 AFTER preferred_supplier_id,
  ADD COLUMN is_auxiliary TINYINT(1) DEFAULT 0 AFTER is_virtual,
  ADD COLUMN is_key_material TINYINT(1) DEFAULT 0 AFTER is_auxiliary,
  ADD INDEX idx_materials_type (material_type),
  ADD INDEX idx_materials_make_buy (make_or_buy);

-- 物料类型枚举说明：
-- raw_material(原材料)、purchased_part(外购件)、semi_finished(半成品)、
-- finished_good(成品)、auxiliary(辅料)、package(包装材料)、tooling(工装夹具)、
-- service(服务/工时)、virtual(虚拟件)

-- make_or_buy枚举：make(自制)、buy(采购)、outsource(外协)

-- =====================================================
-- 2. boms表扩展：多类型BOM + 双行业 + 成本 + 审批 + 转换链路
-- =====================================================
ALTER TABLE boms
  ADD COLUMN bom_type VARCHAR(20) NOT NULL DEFAULT 'mbom' AFTER bom_no,
  ADD COLUMN industry_type VARCHAR(20) NOT NULL DEFAULT 'manufacturing' AFTER bom_type,
  ADD COLUMN project_id VARCHAR(20) NULL AFTER industry_type,
  ADD COLUMN source_bom_id VARCHAR(20) NULL AFTER parent_bom_id,
  ADD COLUMN bom_level VARCHAR(20) DEFAULT 'production' AFTER source_bom_id,
  ADD COLUMN created_by VARCHAR(36) NULL AFTER bom_level,
  ADD COLUMN approved_by VARCHAR(36) NULL AFTER created_by,
  ADD COLUMN approved_at DATETIME(3) NULL AFTER approved_by,
  ADD COLUMN material_cost DECIMAL(15,2) DEFAULT 0 AFTER approved_at,
  ADD COLUMN labor_cost DECIMAL(15,2) DEFAULT 0 AFTER material_cost,
  ADD COLUMN overhead_cost DECIMAL(15,2) DEFAULT 0 AFTER labor_cost,
  ADD COLUMN total_cost DECIMAL(15,2) DEFAULT 0 AFTER overhead_cost,
  ADD COLUMN currency VARCHAR(3) DEFAULT 'CNY' AFTER total_cost,
  ADD COLUMN is_reference TINYINT(1) DEFAULT 0 AFTER currency,
  ADD INDEX idx_boms_type (bom_type),
  ADD INDEX idx_boms_industry (industry_type),
  ADD INDEX idx_boms_project (project_id),
  ADD INDEX idx_boms_source (source_bom_id);

-- BOM类型枚举(bom_type)：
-- dbom(初步设计BOM)、ebom(工程设计BOM)、pbom(工艺BOM)、
-- mbom(制造BOM)、sbom(售后/备件BOM)、project_bom(工程项目BOM)

-- 行业类型(industry_type)：
-- manufacturing(生产制造业)、engineering(工程行业)

-- BOM层级(bom_level)：
-- design(设计层)、process(工艺层)、production(生产层)、service(服务层)

-- =====================================================
-- 3. bom_items表扩展：物料行属性全面增强
-- =====================================================
ALTER TABLE bom_items
  ADD COLUMN item_type VARCHAR(30) DEFAULT 'part' AFTER unit,
  ADD COLUMN item_no VARCHAR(30) NULL AFTER item_type,
  ADD COLUMN drawing_no VARCHAR(50) NULL AFTER item_no,
  ADD COLUMN material_version VARCHAR(20) NULL AFTER drawing_no,
  ADD COLUMN unit_price DECIMAL(12,2) DEFAULT 0 AFTER material_version,
  ADD COLUMN total_price DECIMAL(15,2) DEFAULT 0 AFTER unit_price,
  ADD COLUMN supplier_id VARCHAR(20) NULL AFTER total_price,
  ADD COLUMN make_or_buy VARCHAR(20) DEFAULT 'buy' AFTER supplier_id,
  ADD COLUMN is_virtual TINYINT(1) DEFAULT 0 AFTER make_or_buy,
  ADD COLUMN is_auxiliary TINYINT(1) DEFAULT 0 AFTER is_virtual,
  ADD COLUMN is_critical TINYINT(1) DEFAULT 0 AFTER is_auxiliary,
  ADD COLUMN lead_time_days INT DEFAULT 0 AFTER is_critical,
  -- 工程BOM专用字段
  ADD COLUMN installation_point VARCHAR(100) NULL AFTER lead_time_days,
  ADD COLUMN point_code VARCHAR(50) NULL AFTER installation_point,
  ADD COLUMN cable_length DECIMAL(10,2) DEFAULT 0 AFTER point_code,
  ADD COLUMN cable_spec VARCHAR(100) NULL AFTER cable_length,
  ADD COLUMN construction_scrap_rate DECIMAL(5,2) DEFAULT 0 AFTER cable_spec,
  ADD COLUMN unit_price_quoted DECIMAL(12,2) DEFAULT 0 AFTER construction_scrap_rate,
  -- 制造BOM专用字段
  ADD COLUMN workstation VARCHAR(50) NULL AFTER unit_price_quoted,
  ADD COLUMN operation_seq INT DEFAULT 0 AFTER workstation,
  ADD COLUMN setup_minutes DECIMAL(8,2) DEFAULT 0 AFTER operation_seq,
  ADD COLUMN run_minutes DECIMAL(8,2) DEFAULT 0 AFTER setup_minutes,
  ADD COLUMN tooling_code VARCHAR(50) NULL AFTER run_minutes,
  ADD INDEX idx_bi_item_type (item_type),
  ADD INDEX idx_bi_make_buy (make_or_buy),
  ADD INDEX idx_bi_virtual (is_virtual),
  ADD INDEX idx_bi_point (point_code),
  ADD INDEX idx_bi_supplier (supplier_id);

-- item_type枚举：
-- raw(原材料)、part(零件)、component(组件/子装配件)、semi(半成品)、
-- product(成品)、auxiliary(辅料)、package(包装材料)、tooling(工装)、
-- service(服务/工时)、virtual(虚拟件/工艺合件)、cable(线缆)

-- =====================================================
-- 4. 新建：bom_routes 工艺路线主表（PBOM核心）
-- =====================================================
CREATE TABLE bom_routes (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  route_code VARCHAR(50) NOT NULL,
  route_name VARCHAR(100) NOT NULL,
  route_version VARCHAR(20) DEFAULT '1.0',
  status VARCHAR(20) DEFAULT 'draft',
  default_workstation VARCHAR(50) NULL,
  total_labor_minutes DECIMAL(10,2) DEFAULT 0,
  total_setup_minutes DECIMAL(10,2) DEFAULT 0,
  remark TEXT NULL,
  created_by VARCHAR(36) NULL,
  approved_by VARCHAR(36) NULL,
  approved_at DATETIME(3) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_route_bom_code (bom_id, route_code),
  INDEX idx_route_bom (bom_id),
  INDEX idx_route_status (status),
  CONSTRAINT fk_route_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 5. 新建：bom_route_operations 工序明细表（PBOM核心）
-- =====================================================
CREATE TABLE bom_route_operations (
  id VARCHAR(20) PRIMARY KEY,
  route_id VARCHAR(20) NOT NULL,
  bom_id VARCHAR(20) NOT NULL,
  operation_seq INT NOT NULL,
  operation_code VARCHAR(30) NOT NULL,
  operation_name VARCHAR(100) NOT NULL,
  operation_type VARCHAR(30) DEFAULT 'assembly',
  workstation VARCHAR(50) NULL,
  workcenter VARCHAR(50) NULL,
  setup_minutes DECIMAL(8,2) DEFAULT 0,
  run_minutes DECIMAL(8,2) DEFAULT 0,
  total_labor_minutes DECIMAL(8,2) DEFAULT 0,
  required_skill VARCHAR(50) NULL,
  tooling_codes TEXT NULL COMMENT '工装夹具代码列表，逗号分隔',
  inspection_required TINYINT(1) DEFAULT 0,
  inspection_criteria TEXT NULL,
  output_item_id VARCHAR(20) NULL COMMENT '本工序产出的子装配件/半成品',
  remark VARCHAR(200) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_op_route_seq (route_id, operation_seq),
  INDEX idx_op_route (route_id),
  INDEX idx_op_bom (bom_id),
  INDEX idx_op_workstation (workstation),
  CONSTRAINT fk_op_route FOREIGN KEY (route_id) REFERENCES bom_routes(id) ON DELETE CASCADE,
  CONSTRAINT fk_op_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- operation_type枚举：
-- machining(机加工)、assembly(装配)、welding(焊接)、testing(测试)、
-- aging(老化)、packaging(包装)、inspection(检验)、smt(SMT贴片)、
-- dip(插件)、coating(涂覆)、debug(调试)

-- =====================================================
-- 6. 新建：bom_operation_materials 工序-物料关联表（MBOM核心）
-- =====================================================
CREATE TABLE bom_operation_materials (
  id VARCHAR(20) PRIMARY KEY,
  operation_id VARCHAR(20) NOT NULL,
  bom_item_id VARCHAR(20) NOT NULL,
  bom_id VARCHAR(20) NOT NULL,
  quantity_per DECIMAL(12,3) NOT NULL DEFAULT 1 COMMENT '每台件/每批次用量',
  material_role VARCHAR(30) DEFAULT 'input' COMMENT 'input(投料)/output(产出)/consumable(消耗品)/tooling(工装)',
  feed_type VARCHAR(20) DEFAULT 'backflush' COMMENT 'backflush(反冲)/manual(手动领料)/kanban(看板)',
  warehouse_code VARCHAR(20) NULL COMMENT '发料仓库',
  remark VARCHAR(200) NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_op_mat (operation_id, bom_item_id),
  INDEX idx_om_op (operation_id),
  INDEX idx_om_item (bom_item_id),
  INDEX idx_om_bom (bom_id),
  CONSTRAINT fk_om_op FOREIGN KEY (operation_id) REFERENCES bom_route_operations(id) ON DELETE CASCADE,
  CONSTRAINT fk_om_item FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE CASCADE,
  CONSTRAINT fk_om_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 7. 新建：bom_changes 工程变更单主表（ECR/ECO）
-- =====================================================
CREATE TABLE bom_changes (
  id VARCHAR(20) PRIMARY KEY,
  change_no VARCHAR(50) NOT NULL UNIQUE,
  bom_id VARCHAR(20) NOT NULL,
  change_type VARCHAR(20) NOT NULL DEFAULT 'eco',
  title VARCHAR(200) NOT NULL,
  description TEXT NULL,
  reason TEXT NULL,
  status VARCHAR(20) DEFAULT 'draft',
  priority VARCHAR(20) DEFAULT 'normal',
  requested_by VARCHAR(36) NULL,
  requested_at DATETIME(3) NULL,
  reviewed_by VARCHAR(36) NULL,
  reviewed_at DATETIME(3) NULL,
  approved_by VARCHAR(36) NULL,
  approved_at DATETIME(3) NULL,
  effective_date DATE NULL,
  from_version VARCHAR(20) NULL,
  to_version VARCHAR(20) NULL,
  impact_analysis TEXT NULL COMMENT '影响分析：库存、在制品、采购订单影响',
  disposition_inventory VARCHAR(30) DEFAULT 'use_up' COMMENT '库存处理：use_up(用完为止)/scrap(报废)/return(退货)/rework(返工)',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX idx_change_bom (bom_id),
  INDEX idx_change_status (status),
  INDEX idx_change_type (change_type),
  INDEX idx_change_no (change_no),
  CONSTRAINT fk_change_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- change_type枚举：ecr(工程变更请求)、eco(工程变更指令)、deviation(临时偏差)

-- status枚举：draft(草稿)、submitted(提交评审)、reviewing(评审中)、
-- approved(已批准)、rejected(已驳回)、implemented(已执行)、closed(已关闭)

-- priority枚举：low(低)、normal(普通)、high(高)、urgent(紧急)

-- =====================================================
-- 8. 新建：bom_change_items 变更影响明细表
-- =====================================================
CREATE TABLE bom_change_items (
  id VARCHAR(20) PRIMARY KEY,
  change_id VARCHAR(20) NOT NULL,
  change_action VARCHAR(20) NOT NULL COMMENT 'add(新增)/modify(修改)/delete(删除)/replace(替换)',
  bom_item_id VARCHAR(20) NULL COMMENT '被修改/删除的原有BOM行',
  old_material_id VARCHAR(20) NULL,
  new_material_id VARCHAR(20) NULL,
  old_quantity DECIMAL(12,3) NULL,
  new_quantity DECIMAL(12,3) NULL,
  old_subsystem_id VARCHAR(36) NULL,
  new_subsystem_id VARCHAR(36) NULL,
  reason TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_ci_change (change_id),
  CONSTRAINT fk_ci_change FOREIGN KEY (change_id) REFERENCES bom_changes(id) ON DELETE CASCADE,
  CONSTRAINT fk_ci_item FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 9. 新建：bom_installation_points 工程BOM安装点位表
-- =====================================================
CREATE TABLE bom_installation_points (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  point_code VARCHAR(50) NOT NULL COMMENT '点位编码，如 CAM-001',
  point_name VARCHAR(100) NOT NULL COMMENT '点位名称，如 东门入口1号枪机',
  point_type VARCHAR(30) DEFAULT 'camera' COMMENT '点位类型：camera(摄像机)/switch(交换机)/nvr(NVR)/pole(立杆)/cabinet(机柜)',
  location_description TEXT NULL COMMENT '位置描述：XX栋XX层XX位置',
  zone VARCHAR(50) NULL COMMENT '区域：如 园区东门、办公楼1层',
  building VARCHAR(50) NULL COMMENT '楼栋',
  floor VARCHAR(20) NULL COMMENT '楼层',
  gps_lat DECIMAL(10,7) NULL COMMENT 'GPS纬度',
  gps_lng DECIMAL(10,7) NULL COMMENT 'GPS经度',
  elevation DECIMAL(8,2) NULL COMMENT '安装高度(米)',
  pole_height DECIMAL(8,2) NULL COMMENT '立杆高度(米)',
  power_source VARCHAR(50) NULL COMMENT '取电方式：POE/独立电源/太阳能',
  network_type VARCHAR(30) DEFAULT 'wired' COMMENT '网络类型：wired(有线)/wireless(无线)/fiber(光纤)',
  connected_to_point VARCHAR(50) NULL COMMENT '上联点位编码',
  switch_port VARCHAR(20) NULL COMMENT '交换机端口号',
  cable_length_to_switch DECIMAL(10,2) DEFAULT 0 COMMENT '到交换机线缆长度(米)',
  remark TEXT NULL,
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_point_bom_code (bom_id, point_code),
  INDEX idx_point_bom (bom_id),
  INDEX idx_point_type (point_type),
  INDEX idx_point_zone (zone),
  CONSTRAINT fk_point_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 10. 新建：bom_point_devices 点位-设备关联表
-- =====================================================
CREATE TABLE bom_point_devices (
  id VARCHAR(20) PRIMARY KEY,
  point_id VARCHAR(20) NOT NULL,
  bom_item_id VARCHAR(20) NOT NULL,
  bom_id VARCHAR(20) NOT NULL,
  device_role VARCHAR(30) DEFAULT 'main' COMMENT 'main(主设备)/auxiliary(辅助设备)/accessory(配件)',
  quantity INT DEFAULT 1,
  installation_notes TEXT NULL COMMENT '安装说明',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_pd_point_item (point_id, bom_item_id),
  INDEX idx_pd_point (point_id),
  INDEX idx_pd_item (bom_item_id),
  CONSTRAINT fk_pd_point FOREIGN KEY (point_id) REFERENCES bom_installation_points(id) ON DELETE CASCADE,
  CONSTRAINT fk_pd_item FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE CASCADE,
  CONSTRAINT fk_pd_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 11. 新建：bom_where_used 物料反查表（物料使用在哪些BOM中）
-- =====================================================
CREATE TABLE bom_where_used (
  id VARCHAR(20) PRIMARY KEY,
  material_id VARCHAR(20) NOT NULL,
  bom_id VARCHAR(20) NOT NULL,
  bom_item_id VARCHAR(20) NOT NULL,
  bom_type VARCHAR(20) NOT NULL,
  quantity DECIMAL(12,3) NOT NULL,
  level INT NOT NULL DEFAULT 1,
  is_direct TINYINT(1) DEFAULT 1 COMMENT '1=直接使用 0=间接使用(在子装配件中)',
  created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_wu_mat_bom_item (material_id, bom_id, bom_item_id),
  INDEX idx_wu_material (material_id),
  INDEX idx_wu_bom (bom_id),
  INDEX idx_wu_type (bom_type),
  CONSTRAINT fk_wu_material FOREIGN KEY (material_id) REFERENCES materials(id) ON DELETE CASCADE,
  CONSTRAINT fk_wu_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
  CONSTRAINT fk_wu_item FOREIGN KEY (bom_item_id) REFERENCES bom_items(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =====================================================
-- 12. 新建：bom_cost_breakdown BOM成本分解表
-- =====================================================
CREATE TABLE bom_cost_breakdown (
  id VARCHAR(20) PRIMARY KEY,
  bom_id VARCHAR(20) NOT NULL,
  cost_type VARCHAR(30) NOT NULL COMMENT 'material(物料)/labor(人工)/overhead(制造费用)/tooling(工装摊销)/scrap(损耗)',
  cost_category VARCHAR(50) NULL COMMENT '子分类：如 电子料/结构件/包装材料/SMT工时/组装工时',
  amount DECIMAL(15,2) NOT NULL DEFAULT 0,
  percentage DECIMAL(5,2) DEFAULT 0 COMMENT '占总成本百分比',
  calculation_basis VARCHAR(200) NULL COMMENT '计算依据说明',
  calculated_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_cost_bom (bom_id),
  INDEX idx_cost_type (cost_type),
  CONSTRAINT fk_cost_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
