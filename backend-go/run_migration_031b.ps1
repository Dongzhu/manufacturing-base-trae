$mysql = "C:\Program Files\MySQL\MySQL Server 8.4\bin\mysql.exe"
$stmt = @"
ALTER TABLE manufacturing.boms MODIFY COLUMN project_id CHAR(36) DEFAULT NULL;
ALTER TABLE manufacturing.boms MODIFY COLUMN batch_id CHAR(36) DEFAULT NULL;
ALTER TABLE manufacturing.boms MODIFY COLUMN parent_bom_id CHAR(36) DEFAULT NULL;
ALTER TABLE manufacturing.boms MODIFY COLUMN source_bom_id CHAR(36) DEFAULT NULL;
"@
& $mysql -uroot -p123456 -P3306 -e $stmt
if ($LASTEXITCODE -eq 0) {
    Write-Host "Migration 031b applied successfully"
} else {
    Write-Host "Migration 031b failed with exit code $LASTEXITCODE"
}
