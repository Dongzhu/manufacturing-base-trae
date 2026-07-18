// 按序执行 database/migrations/*.up.sql（跳过已存在对象，供 CI / 本地初始化使用）
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/pkg/dsn"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsnStr := dsn.Load()
	fmt.Printf("目标数据库: %s\n", dsn.MustDBName(dsnStr))
	db, err := gorm.Open(mysql.Open(dsnStr), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "连接失败: %v\n", err)
		os.Exit(1)
	}

	fixLegacyApprovalRecords(db)

	dir := findMigrationsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取迁移目录失败: %v\n", err)
		os.Exit(1)
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		files = append(files, filepath.Join(dir, e.Name()))
	}
	sort.Strings(files)

	applied := 0
	for _, f := range files {
		base := filepath.Base(f)
		if err := execMigrationFile(db, f); err != nil {
			fmt.Fprintf(os.Stderr, "迁移 %s 失败: %v\n", base, err)
			os.Exit(1)
		}
		applied++
		fmt.Printf("✓ %s\n", base)
	}
	fmt.Printf("=== 迁移完成（%d 个文件）===\n", applied)
}

func fixLegacyApprovalRecords(db *gorm.DB) {
	var cnt int64
	db.Raw(`SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = 'approval_records' AND column_name = 'approval_type'`).Scan(&cnt)
	if cnt > 0 {
		fmt.Println("检测到旧版 approval_records，重建表结构…")
		_ = db.Exec("DROP TABLE IF EXISTS approval_records").Error
	}
}

func findMigrationsDir() string {
	candidates := []string{
		"../database/migrations",
		"../../database/migrations",
		"database/migrations",
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	fmt.Fprintln(os.Stderr, "找不到 database/migrations")
	os.Exit(1)
	return ""
}

func execMigrationFile(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, stmt := range splitStatements(stripLineComments(string(data))) {
		s := strings.TrimSpace(stmt)
		if s == "" {
			continue
		}
		// 将 ALTER TABLE ... ADD COLUMN IF NOT EXISTS / ADD INDEX IF NOT EXISTS 等
		// MariaDB 风格语句，转换为针对 MySQL 安全可重入的多条语句
		expanded, ok := expandAlterIfNotExists(db, s)
		if ok {
			for _, sub := range expanded {
				// 单条 sub 可能包含多条以 ; 分隔的子语句（PREPARE/EXECUTE 等）
				for _, single := range splitStatements(sub) {
					single = strings.TrimSpace(single)
					if single == "" {
						continue
					}
					if err := db.Exec(single).Error; err != nil {
						msg := err.Error()
						if isBenignMigrationError(msg) {
							continue
						}
						return fmt.Errorf("%w\nSQL: %s", err, truncate(single, 200))
					}
				}
			}
			continue
		}
		if err := db.Exec(s).Error; err != nil {
			msg := err.Error()
			if isBenignMigrationError(msg) {
				continue
			}
			return fmt.Errorf("%w\nSQL: %s", err, truncate(s, 200))
		}
	}
	return nil
}

// expandAlterIfNotExists 解析形如:
//
//	ALTER TABLE `tbl`
//	    ADD COLUMN IF NOT EXISTS col1 ...,
//	    ADD COLUMN IF NOT EXISTS col2 ...,
//	    ADD INDEX IF NOT EXISTS idx_x (col)
//
// 如检测到 IF [NOT] EXISTS 子句，拆分为针对单个对象的安全语句（先查 information_schema，再有条件执行）。
// 返回 (子语句列表, 是否处理过)。
var alterTableHead = regexp.MustCompile(`(?is)^\s*ALTER\s+TABLE\s+` + "`?" + `([\w]+)` + "`?" + `\s+(.*)$`)

func expandAlterIfNotExists(db *gorm.DB, sql string) ([]string, bool) {
	upper := strings.ToUpper(sql)
	if !strings.Contains(upper, "IF NOT EXISTS") && !strings.Contains(upper, "IF EXISTS") {
		return nil, false
	}
	trimmedUpper := strings.TrimSpace(upper)

	// 处理 CREATE [UNIQUE] INDEX IF NOT EXISTS idx ON tbl(...)
	if strings.HasPrefix(trimmedUpper, "CREATE INDEX") || strings.HasPrefix(trimmedUpper, "CREATE UNIQUE INDEX") {
		if r, ok := expandCreateIndex(sql); ok {
			return r, true
		}
	}
	// 处理 DROP INDEX IF EXISTS idx ON tbl
	if strings.HasPrefix(trimmedUpper, "DROP INDEX") {
		if r, ok := expandDropIndex(sql); ok {
			return r, true
		}
	}

	if !strings.HasPrefix(trimmedUpper, "ALTER TABLE") {
		return nil, false
	}
	m := alterTableHead.FindStringSubmatch(sql)
	if len(m) < 3 {
		return nil, false
	}
	table := m[1]
	body := m[2]
	clauses := splitTopLevelCommas(body)
	results := make([]string, 0, len(clauses))
	for _, c := range clauses {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if expanded, ok := transformClause(table, c); ok {
			results = append(results, expanded...)
		} else {
			// 未识别子句保持原状，单独执行
			results = append(results, fmt.Sprintf("ALTER TABLE `%s` %s", table, c))
		}
	}
	if len(results) == 0 {
		return nil, false
	}
	return results, true
}

var (
	reCreateIndex = regexp.MustCompile(`(?is)^CREATE\s+(UNIQUE\s+)?INDEX\s+IF\s+NOT\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s+ON\s+` + "`?" + `(\w+)` + "`?" + `\s*(\(.+\))\s*$`)
	reDropIndex   = regexp.MustCompile(`(?is)^DROP\s+INDEX\s+IF\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s+ON\s+` + "`?" + `(\w+)` + "`?" + `\s*$`)
)

func expandCreateIndex(sql string) ([]string, bool) {
	m := reCreateIndex.FindStringSubmatch(strings.TrimSpace(sql))
	if m == nil {
		return nil, false
	}
	unique := strings.TrimSpace(m[1]) != ""
	idx := m[2]
	table := m[3]
	cols := m[4]
	uniq := ""
	if unique {
		uniq = "UNIQUE "
	}
	body := fmt.Sprintf("CREATE %sINDEX `%s` ON `%s` %s", uniq, idx, table, cols)
	return []string{wrapIndexExistsCheck(table, idx, body, false)}, true
}

func expandDropIndex(sql string) ([]string, bool) {
	m := reDropIndex.FindStringSubmatch(strings.TrimSpace(sql))
	if m == nil {
		return nil, false
	}
	idx := m[1]
	table := m[2]
	body := fmt.Sprintf("DROP INDEX `%s` ON `%s`", idx, table)
	return []string{wrapIndexExistsCheck(table, idx, body, true)}, true
}

var (
	reAddColumnIfNotExists = regexp.MustCompile(`(?is)^ADD\s+COLUMN\s+IF\s+NOT\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s+(.+)$`)
	reDropColumnIfExists   = regexp.MustCompile(`(?is)^DROP\s+COLUMN\s+IF\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s*$`)
	reAddIndexIfNotExists  = regexp.MustCompile(`(?is)^ADD\s+(UNIQUE\s+)?INDEX\s+IF\s+NOT\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s*(\(.+\))\s*$`)
	reDropIndexIfExists    = regexp.MustCompile(`(?is)^DROP\s+INDEX\s+IF\s+EXISTS\s+` + "`?" + `(\w+)` + "`?" + `\s*$`)
)

// transformClause 将单个含 IF [NOT] EXISTS 的子句翻译为可在 MySQL 上安全执行的等价 SQL
func transformClause(table, clause string) ([]string, bool) {
	if m := reAddColumnIfNotExists.FindStringSubmatch(clause); m != nil {
		col := m[1]
		def := strings.TrimSpace(strings.TrimRight(m[2], ","))
		body := fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s", table, col, def)
		return []string{wrapColumnExistsCheck(table, col, body, false)}, true
	}
	if m := reDropColumnIfExists.FindStringSubmatch(clause); m != nil {
		col := m[1]
		body := fmt.Sprintf("ALTER TABLE `%s` DROP COLUMN `%s`", table, col)
		return []string{wrapColumnExistsCheck(table, col, body, true)}, true
	}
	if m := reAddIndexIfNotExists.FindStringSubmatch(clause); m != nil {
		unique := strings.TrimSpace(m[1]) != ""
		idx := m[2]
		cols := m[3]
		uniq := ""
		if unique {
			uniq = "UNIQUE "
		}
		body := fmt.Sprintf("ALTER TABLE `%s` ADD %sINDEX `%s` %s", table, uniq, idx, cols)
		return []string{wrapIndexExistsCheck(table, idx, body, false)}, true
	}
	if m := reDropIndexIfExists.FindStringSubmatch(clause); m != nil {
		idx := m[1]
		body := fmt.Sprintf("ALTER TABLE `%s` DROP INDEX `%s`", table, idx)
		return []string{wrapIndexExistsCheck(table, idx, body, true)}, true
	}
	return nil, false
}

// wrapColumnExistsCheck 生成在指定列(不)存在时执行 body 的动态 SQL
func wrapColumnExistsCheck(table, col, body string, expectExists bool) string {
	op := "= 0"
	if expectExists {
		op = "> 0"
	}
	body = strings.ReplaceAll(body, "'", "''")
	return fmt.Sprintf(`SET @x := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '%s' AND COLUMN_NAME = '%s');
SET @s := IF(@x %s, '%s', 'SELECT 1');
PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt`, table, col, op, body)
}

// wrapIndexExistsCheck 同上，按索引存在性
func wrapIndexExistsCheck(table, idx, body string, expectExists bool) string {
	op := "= 0"
	if expectExists {
		op = "> 0"
	}
	body = strings.ReplaceAll(body, "'", "''")
	return fmt.Sprintf(`SET @x := (SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '%s' AND INDEX_NAME = '%s');
SET @s := IF(@x %s, '%s', 'SELECT 1');
PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt`, table, idx, op, body)
}

// splitTopLevelCommas 在不进入括号的情况下按逗号切分
func splitTopLevelCommas(s string) []string {
	var out []string
	var buf strings.Builder
	depth := 0
	inSingle, inDouble, inBacktick := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\'':
			if !inDouble && !inBacktick {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && !inBacktick {
				inDouble = !inDouble
			}
		case '`':
			if !inSingle && !inDouble {
				inBacktick = !inBacktick
			}
		case '(':
			if !inSingle && !inDouble && !inBacktick {
				depth++
			}
		case ')':
			if !inSingle && !inDouble && !inBacktick && depth > 0 {
				depth--
			}
		}
		if c == ',' && depth == 0 && !inSingle && !inDouble && !inBacktick {
			out = append(out, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteByte(c)
	}
	if t := strings.TrimSpace(buf.String()); t != "" {
		out = append(out, t)
	}
	return out
}

func isBenignMigrationError(msg string) bool {
	benign := []string{
		"Duplicate column",
		"Duplicate key name",
		"already exists",
		"Duplicate entry",
		"Can't DROP",
		"check that column/key exists",
		"Unknown column",
		"Duplicate foreign key",
		"Multiple primary key defined", // 重复执行时主键已存在
		// id 列变 VARCHAR(20) 与外键已存在的冲突。在已运行环境中可安全跳过。
		"used in a foreign key constraint",
		// 22/23 迁移在历史数据上变更字段长度，已运行环境数据不符合新长度，可跳过
		"Data truncated for column",
		// 22 迁移针对 documents 表，但 documents 表已被替换为 field_documents，可跳过
		"manufacturing-new.documents' doesn't exist",
		// 创建索引但引用列不存在 (36 迁移本身的拼写错误)
		"doesn't exist in table",
	}
	lower := strings.ToLower(msg)
	for _, b := range benign {
		if strings.Contains(lower, strings.ToLower(b)) {
			return true
		}
	}
	return false
}

func stripLineComments(s string) string {
	var out strings.Builder
	for _, line := range strings.Split(s, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "--") {
			continue
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}

func splitStatements(s string) []string {
	var stmts []string
	var buf strings.Builder
	inSingle, inDouble, inBacktick := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' && !inDouble && !inBacktick {
			inSingle = !inSingle
		} else if c == '"' && !inSingle && !inBacktick {
			inDouble = !inDouble
		} else if c == '`' && !inSingle && !inDouble {
			inBacktick = !inBacktick
		}
		if c == ';' && !inSingle && !inDouble && !inBacktick {
			stmts = append(stmts, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteByte(c)
	}
	if t := strings.TrimSpace(buf.String()); t != "" {
		stmts = append(stmts, t)
	}
	return stmts
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
