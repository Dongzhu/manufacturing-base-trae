$mysql = "C:\Program Files\MySQL\MySQL Server 8.4\bin\mysql.exe"
$stmt = @"
ALTER TABLE manufacturing.bom_inheritances DROP FOREIGN KEY fk_inh_parent;
ALTER TABLE manufacturing.bom_inheritances DROP FOREIGN KEY fk_inh_child;
ALTER TABLE manufacturing.bom_inheritances DROP FOREIGN KEY fk_bom_inheritances_child_bom;
ALTER TABLE manufacturing.bom_inheritances MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_inheritances MODIFY COLUMN parent_bom_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_inheritances MODIFY COLUMN child_bom_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_inheritances ADD CONSTRAINT fk_inh_parent FOREIGN KEY (parent_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE manufacturing.bom_inheritances ADD CONSTRAINT fk_inh_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE manufacturing.bom_assemblies DROP FOREIGN KEY fk_asm_assembly;
ALTER TABLE manufacturing.bom_assemblies DROP FOREIGN KEY fk_asm_component;
ALTER TABLE manufacturing.bom_assemblies MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_assemblies MODIFY COLUMN assembly_bom_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_assemblies MODIFY COLUMN component_bom_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_assemblies ADD CONSTRAINT fk_asm_assembly FOREIGN KEY (assembly_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE manufacturing.bom_assemblies ADD CONSTRAINT fk_asm_component FOREIGN KEY (component_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE manufacturing.bom_overrides DROP FOREIGN KEY fk_ovr_child;
ALTER TABLE manufacturing.bom_overrides DROP FOREIGN KEY fk_ovr_parent_item;
ALTER TABLE manufacturing.bom_overrides MODIFY COLUMN id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_overrides MODIFY COLUMN child_bom_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_overrides MODIFY COLUMN parent_item_id CHAR(36) NOT NULL;
ALTER TABLE manufacturing.bom_overrides MODIFY COLUMN new_material_id CHAR(36) DEFAULT NULL;
ALTER TABLE manufacturing.bom_overrides ADD CONSTRAINT fk_ovr_child FOREIGN KEY (child_bom_id) REFERENCES boms(id) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE manufacturing.bom_overrides ADD CONSTRAINT fk_ovr_parent_item FOREIGN KEY (parent_item_id) REFERENCES bom_items(id) ON DELETE CASCADE ON UPDATE CASCADE;
"@
& $mysql -uroot -p123456 -P3306 -e $stmt
if ($LASTEXITCODE -eq 0) {
    Write-Host "Migration 031c applied successfully"
} else {
    Write-Host "Migration 031c failed with exit code $LASTEXITCODE"
}
