-- 三级BOM体系：BOM关联表（支持继承与覆盖）
-- 版本：V1.0 BOM Relations
-- 日期：2026-07-06

-- BOM继承关联表：记录BOM之间的继承关系
CREATE TABLE bom_inheritances (
    id VARCHAR(20) PRIMARY KEY,
    parent_bom_id VARCHAR(20) NOT NULL COMMENT '父BOM ID（被继承的BOM）',
    child_bom_id VARCHAR(20) NOT NULL COMMENT '子BOM ID（继承的BOM）',
    inheritance_type VARCHAR(20) NOT NULL DEFAULT 'full' COMMENT 'full(完全继承)/partial(部分继承)',
    override_rules JSON NULL COMMENT '覆盖规则：哪些字段允许子BOM覆盖父BOM',
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_parent_child (parent_bom_id, child_bom_id),
    INDEX idx_inh_parent (parent_bom_id),
    INDEX idx_inh_child (child_bom_id),
    CONSTRAINT fk_inh_parent FOREIGN KEY (parent_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_inh_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- BOM引用组装表：记录BOM之间的组装关系（项目BOM由多个批次BOM组成）
CREATE TABLE bom_assemblies (
    id VARCHAR(20) PRIMARY KEY,
    assembly_bom_id VARCHAR(20) NOT NULL COMMENT '组装BOM ID（父级BOM）',
    component_bom_id VARCHAR(20) NOT NULL COMMENT '组件BOM ID（子级BOM）',
    quantity DECIMAL(12,3) NOT NULL DEFAULT 1 COMMENT '组件数量',
    sort_order INT DEFAULT 0 COMMENT '排序',
    remark VARCHAR(200) NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_assembly_component (assembly_bom_id, component_bom_id),
    INDEX idx_asm_assembly (assembly_bom_id),
    INDEX idx_asm_component (component_bom_id),
    CONSTRAINT fk_asm_assembly FOREIGN KEY (assembly_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_asm_component FOREIGN KEY (component_bom_id) REFERENCES boms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- BOM覆盖项表：记录子BOM对父BOM物料行的覆盖
CREATE TABLE bom_overrides (
    id VARCHAR(20) PRIMARY KEY,
    child_bom_id VARCHAR(20) NOT NULL COMMENT '子BOM ID',
    parent_item_id VARCHAR(20) NOT NULL COMMENT '父BOM物料行ID',
    override_type VARCHAR(20) NOT NULL COMMENT 'replace(替换)/modify(修改)/delete(删除)',
    new_material_id VARCHAR(20) NULL COMMENT '新物料ID（替换时）',
    new_quantity DECIMAL(12,3) NULL COMMENT '新数量',
    new_unit_price DECIMAL(12,2) NULL COMMENT '新单价',
    new_remark VARCHAR(200) NULL COMMENT '新备注',
    reason VARCHAR(200) NULL COMMENT '覆盖原因',
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    INDEX idx_ovr_child (child_bom_id),
    INDEX idx_ovr_parent_item (parent_item_id),
    CONSTRAINT fk_ovr_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    CONSTRAINT fk_ovr_parent_item FOREIGN KEY (parent_item_id) REFERENCES bom_items(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
