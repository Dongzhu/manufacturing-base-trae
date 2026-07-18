$mysql = "C:\Program Files\MySQL\MySQL Server 8.4\bin\mysql.exe"
$stmt = @"
ALTER TABLE manufacturing.boms DROP INDEX uk_bom_product_version;
ALTER TABLE manufacturing.boms MODIFY COLUMN product_id CHAR(36) NULL COMMENT '产品ID（v4.3 项目级/批次级BOM可为空）';
ALTER TABLE manufacturing.boms ADD UNIQUE KEY uk_bom_product_version (product_id, version);
"@
& $mysql -uroot -p123456 -P3306 -e $stmt
if ($LASTEXITCODE -eq 0) {
    Write-Host "Migration 031 applied successfully"
} else {
    Write-Host "Migration 031 failed with exit code $LASTEXITCODE"
}
