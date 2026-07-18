// fix_receipts.go - 通过 GORM 执行 SQL
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN not set")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// 先查 shipments 状态确认
	var delivered int64
	db.Raw("SELECT COUNT(*) FROM shipments WHERE shipment_no LIKE 'SHIP-PWR-%' AND status = 'delivered'").Scan(&delivered)
	fmt.Printf("待补签收单 shipments: %d\n", delivered)

	// 执行补齐
	res := db.Exec(`
INSERT INTO delivery_receipts (
  id, receipt_no, shipment_id, sales_order_id, customer_id,
  correlation_id, project_id, batch_id, status, sign_method,
  signer_name, signer_phone, signer_role, signed_at,
  received_quantity, exception_quantity, package_count,
  cargo_condition, exception_reason, sign_location,
  proof_url, attachment_url, remark, created_by, created_at, updated_at
)
SELECT
  UUID() AS id,
  CONCAT('DR-', RIGHT(s.shipment_no, 12), '-', DATE_FORMAT(NOW(), '%y%m%d'), '-', RIGHT(s.id, 4)) AS receipt_no,
  s.id AS shipment_id,
  s.sales_order_id,
  (SELECT customer_id FROM sales_orders WHERE id = s.sales_order_id LIMIT 1) AS customer_id,
  s.correlation_id,
  s.project_id,
  s.batch_id,
  'confirmed' AS status,
  'manual' AS sign_method,
  COALESCE((SELECT contact_name FROM customers WHERE id = (SELECT customer_id FROM sales_orders WHERE id = s.sales_order_id LIMIT 1) LIMIT 1), '客户签收') AS signer_name,
  '13900000000' AS signer_phone,
  '客户经理' AS signer_role,
  DATE_SUB(NOW(), INTERVAL 5 DAY) AS signed_at,
  1.0000 AS received_quantity,
  0.0000 AS exception_quantity,
  1 AS package_count,
  'intact' AS cargo_condition,
  NULL AS exception_reason,
  CONCAT('项目现场-', s.project_id) AS sign_location,
  NULL AS proof_url,
  NULL AS attachment_url,
  '系统补齐签收记录' AS remark,
  '00000000-0000-0000-0000-000000000001' AS created_by,
  NOW() AS created_at,
  NOW() AS updated_at
FROM shipments s
WHERE s.shipment_no LIKE 'SHIP-PWR-%'
  AND s.status = 'delivered'
  AND NOT EXISTS (
    SELECT 1 FROM delivery_receipts dr WHERE dr.shipment_id = s.id
  )`)

	if res.Error != nil {
		log.Fatalf("执行失败: %v", res.Error)
	}
	fmt.Printf("补签收单: 成功 (rows affected = %d)\n", res.RowsAffected)

	// 验证
	var total int64
	db.Raw("SELECT COUNT(*) FROM delivery_receipts").Scan(&total)
	fmt.Printf("delivery_receipts 总数: %d\n", total)
}
