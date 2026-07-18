package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/manufacturing_new?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer db.Close()

	fmt.Println("清空现有 field_documents 数据...")
	db.Exec("DELETE FROM field_documents")

	fmt.Println("重新导入完整测试数据...")

	_, err = db.Exec(`
		INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at) VALUES
		('FD260120q7r8', 'delivery_receipt', 'DR-SH-202601200001', 'PRJ260619e75a', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcdef2', 'confirmed', '上海项目智能控制器签收', '{"carrier": "顺丰速运", "transport_type": "陆运", "signer_name": "王经理", "signer_id": "EMP-SH-001", "received_qty": 10, "expected_qty": 10, "sign_time": "2026-01-20T14:30:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-20 14:00:00'),
		('FD260125s9t0', 'delivery_receipt', 'DR-SH-202601250002', 'PRJ260619e75a', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcdef1', 'confirmed', '上海项目主控制系统签收', '{"carrier": "京东物流", "transport_type": "陆运", "signer_name": "李主管", "signer_id": "EMP-SH-002", "received_qty": 1, "expected_qty": 1, "sign_time": "2026-01-25T11:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-25 10:30:00'),
		('FD260128u1v2', 'delivery_receipt', 'DR-SH-202601280003', 'PRJ260619e75a', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcdef3', 'draft', '上海项目B区设备待签收', '{"carrier": "德邦物流", "transport_type": "陆运", "received_qty": 30, "expected_qty": 30}', 'USR0001', '2026-01-28 09:00:00'),
		('FD260122w3x4', 'delivery_receipt', 'DR-SZ-202601220001', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'confirmed', '深圳项目PCB板签收', '{"carrier": "德邦物流", "transport_type": "海运", "signer_name": "张工程师", "signer_id": "EMP-SZ-001", "received_qty": 100, "expected_qty": 100, "sign_time": "2026-01-22T16:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-22 15:30:00'),
		('FD260130y5z6', 'delivery_receipt', 'DR-SZ-202601300002', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'draft', '深圳项目扩容设备待签收', '{"carrier": "顺丰速运", "transport_type": "陆运", "received_qty": 50, "expected_qty": 50}', 'USR0001', '2026-01-30 08:00:00'),
		('FD260115a7b8', 'delivery_receipt', 'DR-BJ-202601150001', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'confirmed', '北京项目产线控制系统签收', '{"carrier": "中通快递", "transport_type": "陆运", "signer_name": "赵主任", "signer_id": "EMP-BJ-001", "received_qty": 3, "expected_qty": 3, "sign_time": "2026-01-15T13:00:00Z", "quality_status": "qualified"}', 'USR0001', '2026-01-15 12:30:00'),
		('FD260125c9d0', 'delivery_receipt', 'DR-BJ-202601250002', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'pending', '北京项目升级配件待签收', '{"carrier": "京东物流", "transport_type": "陆运", "received_qty": 2, "expected_qty": 2}', 'USR0001', '2026-01-25 10:00:00')
	`)
	if err != nil {
		fmt.Printf("导入送货回单失败: %v\n", err)
	} else {
		fmt.Println("送货回单数据导入成功")
	}

	_, err = db.Exec(`
		INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at) VALUES
		('FD260120e1f2', 'installation', 'INS-SH-202601200001', 'PRJ260619e75a', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcdef2', 'in_progress', '上海项目A区智能控制器安装', '{"technician": "李工", "location": "上海 A 区产线", "equipment_type": "智能控制器 V3", "equipment_count": 10, "debug_result": "单机调试完成，等待联调", "test_items": ["电源测试", "通信测试", "功能测试"]}', 'USR0001', '2026-01-20 09:00:00'),
		('FD260121g3h4', 'installation', 'INS-SH-202601210002', 'PRJ260619e75a', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcdef1', 'completed', '上海项目主控制系统安装完成', '{"technician": "王工程师", "location": "上海主控制区", "equipment_type": "主控制系统", "equipment_count": 1, "debug_result": "安装调试完成，运行正常", "test_items": ["系统联调", "负载测试", "稳定性测试"], "completion_date": "2026-01-21"}', 'USR0001', '2026-01-21 08:00:00'),
		('FD260128i5j6', 'installation', 'INS-SH-202601280003', 'PRJ260619e75a', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcdef3', 'pending', '上海项目B区设备待安装', '{"technician": "陈技师", "location": "上海 B 区产线", "equipment_type": "智能控制器 V3", "equipment_count": 30}', 'USR0001', '2026-01-28 10:00:00'),
		('FD260123k7l8', 'installation', 'INS-SZ-202601230001', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'in_progress', '深圳项目PCB板安装调试', '{"technician": "张工程师", "location": "深圳研发中心实验室", "equipment_type": "PCB板测试平台", "equipment_count": 100, "debug_result": "批量测试进行中，已完成60%", "test_items": ["电路测试", "信号测试", "兼容性测试"]}', 'USR0001', '2026-01-23 09:00:00'),
		('FD260130m9n0', 'installation', 'INS-SZ-202601300002', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'pending', '深圳项目扩容设备待安装', '{"technician": "刘技师", "location": "深圳研发中心扩容区", "equipment_type": "扩容服务器组", "equipment_count": 50}', 'USR0001', '2026-01-30 08:00:00'),
		('FD260116o1p2', 'installation', 'INS-BJ-202601160001', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'completed', '北京项目产线控制系统安装完成', '{"technician": "赵工", "location": "北京厂区 B 栋", "equipment_type": "产线控制系统", "equipment_count": 3, "debug_result": "安装调试完成，已通过初步验收", "test_items": ["系统联调", "性能测试", "安全测试"], "completion_date": "2026-01-16"}', 'USR0001', '2026-01-16 08:00:00'),
		('FD260126q3r4', 'installation', 'INS-BJ-202601260002', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'in_progress', '北京项目升级改造进行中', '{"technician": "孙工程师", "location": "北京厂区 C 栋", "equipment_type": "升级配件模块", "equipment_count": 2, "debug_result": "正在进行安全审计整改", "test_items": ["硬件安装", "软件部署", "接口联调", "安全审计"]}', 'USR0001', '2026-01-26 10:00:00')
	`)
	if err != nil {
		fmt.Printf("导入安装记录失败: %v\n", err)
	} else {
		fmt.Println("安装记录数据导入成功")
	}

	_, err = db.Exec(`
		INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at) VALUES
		('FD260125s5t6', 'acceptance', 'ACC-SH-202601250001', 'PRJ260619e75a', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcdef1', 'approved', '上海项目主控制系统验收通过', '{"signoff_by": "刘总工", "acceptance_score": 95, "acceptance_type": "竣工验收", "acceptance_items": ["设备安装质量", "系统功能测试", "性能指标", "文档完整性"], "pass_items": 4, "total_items": 4, "go_live_date": "2026-01-25", "signoff_date": "2026-01-25"}', 'USR0001', '2026-01-25 10:00:00'),
		('FD260127u7v8', 'acceptance', 'ACC-SH-202601270002', 'PRJ260619e75a', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcdef2', 'approved', '上海项目A区智能控制器验收通过', '{"signoff_by": "陈经理", "acceptance_score": 98, "acceptance_type": "分项验收", "acceptance_items": ["智能控制器安装", "网络连接", "远程监控"], "pass_items": 3, "total_items": 3, "go_live_date": "2026-01-27", "signoff_date": "2026-01-27"}', 'USR0001', '2026-01-27 14:00:00'),
		('FD260130w9x0', 'acceptance', 'ACC-SH-202601300003', 'PRJ260619e75a', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcdef3', 'pending', '上海项目B区设备待验收', '{"signoff_by": "王总监", "acceptance_type": "阶段性验收", "acceptance_items": ["设备安装", "功能测试", "安全审计"], "pass_items": 2, "total_items": 3}', 'USR0001', '2026-01-30 09:00:00'),
		('FD260124y1z2', 'acceptance', 'ACC-SZ-202601240001', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'approved', '深圳项目PCB板阶段性验收通过', '{"signoff_by": "张总工", "acceptance_score": 92, "acceptance_type": "阶段性验收", "acceptance_items": ["PCB板测试", "电路连接", "信号传输"], "pass_items": 3, "total_items": 3, "signoff_date": "2026-01-24"}', 'USR0001', '2026-01-24 11:00:00'),
		('FD260131a3b4', 'acceptance', 'ACC-SZ-202601310002', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'pending', '深圳项目扩容设备待验收', '{"signoff_by": "李总监", "acceptance_type": "扩容验收", "acceptance_items": ["服务器安装", "网络配置", "性能测试", "安全审计"], "pass_items": 2, "total_items": 4}', 'USR0001', '2026-01-31 08:00:00'),
		('FD260117c5d6', 'acceptance', 'ACC-BJ-202601170001', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'approved', '北京项目产线控制系统初步验收通过', '{"signoff_by": "周总工", "acceptance_score": 90, "acceptance_type": "初步验收", "acceptance_items": ["系统安装", "功能测试", "性能指标"], "pass_items": 3, "total_items": 3, "signoff_date": "2026-01-17"}', 'USR0001', '2026-01-17 10:00:00'),
		('FD260126e7f8', 'acceptance', 'ACC-BJ-202601260002', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'pending', '北京项目安全审计项需整改', '{"signoff_by": "张总监", "acceptance_score": 88, "acceptance_type": "阶段性验收", "acceptance_items": ["硬件安装", "软件部署", "接口联调", "安全审计"], "pass_items": 3, "total_items": 4}', 'USR0001', '2026-01-26 09:00:00')
	`)
	if err != nil {
		fmt.Printf("导入验收记录失败: %v\n", err)
	} else {
		fmt.Println("验收记录数据导入成功")
	}

	_, err = db.Exec(`
		INSERT INTO field_documents (id, module_type, doc_no, project_id, batch_id, correlation_id, status, remark, ext_data, created_by, created_at) VALUES
		('FD260126g9h0', 'asset', 'AST-SH-202601260001', 'PRJ260619e75a', 'BAT260115g7h8', 'c1234567-89ab-cdef-0123-456789abcdef1', 'active', '上海项目主控制系统资产', '{"asset_name": "智能控制器 V3 - 上海项目主控", "asset_code": "AST-SH-2026-001", "asset_value": 45000, "depreciation_years": 5, "depreciation_method": "直线法", "acceptance_id": "acc-sh-001", "warranty_start": "2026-01-25", "warranty_end": "2028-01-24"}', 'USR0001', '2026-01-26 14:00:00'),
		('FD260127i1j2', 'asset', 'AST-SH-202601270002', 'PRJ260619e75a', 'BAT260115i9j0', 'c1234567-89ab-cdef-0123-456789abcdef2', 'active', '上海项目A区远程监控模块', '{"asset_name": "远程监控模块组", "asset_code": "AST-SH-2026-002", "asset_value": 15000, "depreciation_years": 3, "depreciation_method": "直线法", "acceptance_id": "acc-sh-002", "warranty_start": "2026-01-27", "warranty_end": "2029-01-26"}', 'USR0001', '2026-01-27 10:00:00'),
		('FD260130k3l4', 'asset', 'AST-SH-202601300003', 'PRJ260619e75a', 'BAT260115k1l2', 'c1234567-89ab-cdef-0123-456789abcdef3', 'pending', '上海项目B区设备待验收转固', '{"asset_name": "智能控制器 V3 - 上海B区", "asset_code": "AST-SH-2026-003", "asset_value": 30000, "depreciation_years": 5, "depreciation_method": "直线法"}', 'USR0001', '2026-01-30 08:00:00'),
		('FD260124m5n6', 'asset', 'AST-SZ-202601240001', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'active', '深圳项目PCB板测试平台资产', '{"asset_name": "PCB板测试平台", "asset_code": "AST-SZ-2026-001", "asset_value": 50000, "depreciation_years": 5, "depreciation_method": "直线法", "acceptance_id": "acc-sz-001", "warranty_start": "2026-01-24", "warranty_end": "2028-01-23"}', 'USR0001', '2026-01-24 12:00:00'),
		('FD260131o7p8', 'asset', 'AST-SZ-202601310002', 'PRJ2606193d48', 'BAT260120m3n4', 'c1234567-89ab-cdef-0123-456789abcdef4', 'pending', '深圳项目扩容服务器待验收转固', '{"asset_name": "扩容服务器组", "asset_code": "AST-SZ-2026-002", "asset_value": 80000, "depreciation_years": 8, "depreciation_method": "双倍余额递减法"}', 'USR0001', '2026-01-31 09:00:00'),
		('FD260117q9r0', 'asset', 'AST-BJ-202601170001', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'active', '北京项目产线控制系统资产', '{"asset_name": "产线控制系统（既有）", "asset_code": "AST-BJ-2026-001", "asset_value": 120000, "depreciation_years": 8, "depreciation_method": "双倍余额递减法", "acceptance_id": "acc-bj-001", "warranty_start": "2026-01-17", "warranty_end": "2029-01-16"}', 'USR0001', '2026-01-17 11:00:00'),
		('FD260126s1t2', 'asset', 'AST-BJ-202601260002', 'PRJ2606197436', 'BAT260110o5p6', 'c1234567-89ab-cdef-0123-456789abcdef5', 'pending', '北京项目升级配件待验收转固', '{"asset_name": "升级配件模块", "asset_code": "AST-BJ-2026-002", "asset_value": 25000, "depreciation_years": 5, "depreciation_method": "直线法"}', 'USR0001', '2026-01-26 10:00:00')
	`)
	if err != nil {
		fmt.Printf("导入资产管理失败: %v\n", err)
	} else {
		fmt.Println("资产管理数据导入成功")
	}

	fmt.Println("\n=== 数据导入完成 ===")
	var count int
	db.QueryRow("SELECT COUNT(*) FROM field_documents").Scan(&count)
	fmt.Printf("field_documents 总记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'asset'").Scan(&count)
	fmt.Printf("asset 类型记录数: %d\n", count)

	db.QueryRow("SELECT COUNT(*) FROM field_documents WHERE module_type = 'delivery_receipt'").Scan(&count)
	fmt.Printf("delivery_receipt 类型记录数: %d\n", count)
}