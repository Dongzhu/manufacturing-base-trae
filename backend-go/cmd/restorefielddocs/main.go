package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, _ := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	defer db.Close()

	fmt.Println("重新导入 field_documents 数据...")

	_, err := db.Exec(`
		INSERT INTO field_documents (id, module_type, doc_no, project_id, status, remark, created_by) VALUES
		('FD2601010001', 'delivery_receipt', 'DR-SH-202601200001', 'PRJ260619e75a', 'confirmed', '上海项目智能控制器签收', 'USR0001'),
		('FD2601010002', 'delivery_receipt', 'DR-SH-202601250002', 'PRJ260619e75a', 'confirmed', '上海项目主控制系统签收', 'USR0001'),
		('FD2601010003', 'delivery_receipt', 'DR-SH-202601280003', 'PRJ260619e75a', 'draft', '上海项目B区设备待签收', 'USR0001'),
		('FD2601010004', 'delivery_receipt', 'DR-SZ-202601220001', 'PRJ2606193d48', 'confirmed', '深圳项目PCB板签收', 'USR0001'),
		('FD2601010005', 'delivery_receipt', 'DR-SZ-202601300002', 'PRJ2606193d48', 'draft', '深圳项目扩容设备待签收', 'USR0001'),
		('FD2601010006', 'delivery_receipt', 'DR-BJ-202601150001', 'PRJ2606197436', 'confirmed', '北京项目产线控制系统签收', 'USR0001'),
		('FD2601010007', 'delivery_receipt', 'DR-BJ-202601250002', 'PRJ2606197436', 'pending', '北京项目升级配件待签收', 'USR0001'),
		('FD2601020001', 'installation', 'INS-SH-202601200001', 'PRJ260619e75a', 'in_progress', '上海项目A区智能控制器安装', 'USR0001'),
		('FD2601020002', 'installation', 'INS-SH-202601210002', 'PRJ260619e75a', 'completed', '上海项目主控制系统安装完成', 'USR0001'),
		('FD2601020003', 'installation', 'INS-SH-202601280003', 'PRJ260619e75a', 'pending', '上海项目B区设备待安装', 'USR0001'),
		('FD2601020004', 'installation', 'INS-SZ-202601230001', 'PRJ2606193d48', 'in_progress', '深圳项目PCB板安装调试', 'USR0001'),
		('FD2601020005', 'installation', 'INS-SZ-202601300002', 'PRJ2606193d48', 'pending', '深圳项目扩容设备待安装', 'USR0001'),
		('FD2601020006', 'installation', 'INS-BJ-202601160001', 'PRJ2606197436', 'completed', '北京项目产线控制系统安装完成', 'USR0001'),
		('FD2601020007', 'installation', 'INS-BJ-202601260002', 'PRJ2606197436', 'in_progress', '北京项目升级改造进行中', 'USR0001'),
		('FD2601030001', 'acceptance', 'ACC-SH-202601250001', 'PRJ260619e75a', 'approved', '上海项目主控制系统验收通过', 'USR0001'),
		('FD2601030002', 'acceptance', 'ACC-SH-202601270002', 'PRJ260619e75a', 'approved', '上海项目A区智能控制器验收通过', 'USR0001'),
		('FD2601030003', 'acceptance', 'ACC-SH-202601300003', 'PRJ260619e75a', 'pending', '上海项目B区设备待验收', 'USR0001'),
		('FD2601030004', 'acceptance', 'ACC-SZ-202601240001', 'PRJ2606193d48', 'approved', '深圳项目PCB板阶段性验收通过', 'USR0001'),
		('FD2601030005', 'acceptance', 'ACC-SZ-202601310002', 'PRJ2606193d48', 'pending', '深圳项目扩容设备待验收', 'USR0001'),
		('FD2601030006', 'acceptance', 'ACC-BJ-202601170001', 'PRJ2606197436', 'approved', '北京项目产线控制系统初步验收通过', 'USR0001'),
		('FD2601030007', 'acceptance', 'ACC-BJ-202601260002', 'PRJ2606197436', 'pending', '北京项目安全审计项需整改', 'USR0001'),
		('FD2601040001', 'asset', 'AST-SH-202601260001', 'PRJ260619e75a', 'active', '上海项目主控制系统资产', 'USR0001'),
		('FD2601040002', 'asset', 'AST-SH-202601270002', 'PRJ260619e75a', 'active', '上海项目A区远程监控模块', 'USR0001'),
		('FD2601040003', 'asset', 'AST-SH-202601300003', 'PRJ260619e75a', 'pending', '上海项目B区设备待验收转固', 'USR0001'),
		('FD2601040004', 'asset', 'AST-SZ-202601240001', 'PRJ2606193d48', 'active', '深圳项目PCB板测试平台资产', 'USR0001'),
		('FD2601040005', 'asset', 'AST-SZ-202601310002', 'PRJ2606193d48', 'pending', '深圳项目扩容服务器待验收转固', 'USR0001'),
		('FD2601040006', 'asset', 'AST-BJ-202601170001', 'PRJ2606197436', 'active', '北京项目产线控制系统资产', 'USR0001'),
		('FD2601040007', 'asset', 'AST-BJ-202601260002', 'PRJ2606197436', 'pending', '北京项目升级配件待验收转固', 'USR0001')
	`)
	if err != nil {
		fmt.Printf("导入失败: %v\n", err)
		return
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM field_documents").Scan(&count)
	fmt.Printf("\n成功导入 %d 条记录\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'asset'").Scan(&count)
	fmt.Printf("asset: %d 条\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'delivery_receipt'").Scan(&count)
	fmt.Printf("delivery_receipt: %d 条\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'installation'").Scan(&count)
	fmt.Printf("installation: %d 条\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'acceptance'").Scan(&count)
	fmt.Printf("acceptance: %d 条\n", count)
}