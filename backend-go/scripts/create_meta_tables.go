package main

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/manufacturing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("connect err:", err)
		os.Exit(1)
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS material_favorites (
			id          VARCHAR(36)  NOT NULL,
			user_id     VARCHAR(36)  NOT NULL,
			material_id VARCHAR(20)  NOT NULL,
			created_at  DATETIME(3)  DEFAULT CURRENT_TIMESTAMP(3),
			PRIMARY KEY (id),
			UNIQUE KEY idx_uf_user_material (user_id, material_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '物料收藏（用户级）'`,

		`CREATE TABLE IF NOT EXISTS material_recents (
			id          VARCHAR(36)  NOT NULL,
			user_id     VARCHAR(36)  NOT NULL,
			material_id VARCHAR(20)  NOT NULL,
			used_at     DATETIME(3)  DEFAULT CURRENT_TIMESTAMP(3),
			PRIMARY KEY (id),
			UNIQUE KEY idx_mr_user_material (user_id, material_id),
			KEY idx_mr_user_used (user_id, used_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT '物料最近使用（用户级，最多 100 条）'`,
	}

	for _, sql := range statements {
		if err := db.Exec(sql).Error; err != nil {
			fmt.Println("FAIL:", err)
		} else {
			fmt.Println("OK: ", sql[:50], "...")
		}
	}

	// 验证
	var tables []string
	db.Raw("SHOW TABLES LIKE 'material_%'").Scan(&tables)
	fmt.Println("Tables:", tables)
}
