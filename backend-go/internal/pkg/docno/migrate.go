package docno

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

// safeIdentPattern SQL identifier whitelist: starts with letter/underscore,
// followed by letters/digits/underscore, max 64 chars.
// This is defense-in-depth: callers should still only pass values from a
// hard-coded allowlist, but this guard prevents accidental misuse.
var safeIdentPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,63}$`)

// assertSafeIdent validates a SQL identifier against the whitelist.
// Allowed: ASCII letters, digits, underscores; max 64 chars.
// Returns nil if safe, descriptive error otherwise.
func assertSafeIdent(field, ident string) error {
	if ident == "" {
		return fmt.Errorf("docno: %s is empty", field)
	}
	if !safeIdentPattern.MatchString(ident) {
		return fmt.Errorf("docno: %s %q contains unsafe characters", field, ident)
	}
	return nil
}

// MigrateReport 单号迁移结果摘要。
type MigrateReport struct {
	Tables    map[string]int
	Refs      map[string]int
	Unchanged int
}

type docRow struct {
	id      string
	oldNo   string
	prefix  string
	sortAt  time.Time
	newNo   string
	tempNo  string
}

type prefixSet struct {
	PO, MO, SO, SH, SI, PI, QR string
}

func loadPrefixes(ctx context.Context, db *gorm.DB) prefixSet {
	get := func(key, fallback string) string {
		var v string
		if err := db.WithContext(ctx).Raw(
			"SELECT setting_value FROM system_settings WHERE setting_key = ? LIMIT 1", key,
		).Scan(&v).Error; err == nil && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		// 兼容旧表结构 key/value
		var legacy int64
		_ = db.WithContext(ctx).Raw(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'system_settings' AND column_name = 'key'",
		).Scan(&legacy).Error
		if legacy > 0 {
			_ = db.WithContext(ctx).Raw(
				"SELECT `value` FROM system_settings WHERE `key` = ? LIMIT 1", key,
			).Scan(&v).Error
		}
		v = strings.TrimSpace(v)
		if v == "" {
			return fallback
		}
		return v
	}
	return prefixSet{
		PO: get("numbering.po_prefix", "PO"),
		MO: get("numbering.mo_prefix", "MO"),
		SO: get("numbering.so_prefix", "SO"),
		SH: get("numbering.sh_prefix", "SH"),
		SI: get("numbering.si_prefix", "SI"),
		PI: get("numbering.pi_prefix", "PI"),
		QR: get("numbering.qr_prefix", "QR"),
	}
}

func resolveNoColumn(ctx context.Context, db *gorm.DB, table string, candidates ...string) (string, error) {
	for _, col := range candidates {
		var n int64
		err := db.WithContext(ctx).Raw(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?",
			table, col,
		).Scan(&n).Error
		if err != nil {
			return "", err
		}
		if n > 0 {
			return col, nil
		}
	}
	return "", fmt.Errorf("表 %s 未找到编号列", table)
}

// PreviewMigrate 预览待修正单号数量（不写库）。
func PreviewMigrate(ctx context.Context, db *gorm.DB) (*MigrateReport, error) {
	p := loadPrefixes(ctx, db)
	report := &MigrateReport{Tables: map[string]int{}}
	for _, spec := range migrateSpecs(p) {
		noCol := spec.noCol
		if spec.noFallback != nil {
			resolved, err := resolveNoColumn(ctx, db, spec.table, append([]string{spec.noCol}, spec.noFallback...)...)
			if err != nil {
				return nil, err
			}
			noCol = resolved
		}
		rows, err := loadRows(ctx, db, spec.table, noCol, spec.timeCol, spec.prefix)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", spec.table, err)
		}
		for _, row := range rows {
			if row.oldNo != row.newNo {
				report.Tables[spec.table]++
			} else {
				report.Unchanged++
			}
		}
	}
	return report, nil
}

// MigrateAll 按「前缀 + yyyyMMdd + 4位序号」规范批量重写历史单号（按 created_at 排序）。
func MigrateAll(ctx context.Context, db *gorm.DB) (*MigrateReport, error) {
	p := loadPrefixes(ctx, db)

	report := &MigrateReport{Tables: map[string]int{}, Refs: map[string]int{}}
	globalMap := map[string]string{}

	specs := migrateSpecs(p)

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, spec := range specs {
			noCol := spec.noCol
			if spec.noFallback != nil {
				resolved, err := resolveNoColumn(ctx, tx, spec.table, append([]string{spec.noCol}, spec.noFallback...)...)
				if err != nil {
					return err
				}
				noCol = resolved
			}
			rows, err := loadRows(ctx, tx, spec.table, noCol, spec.timeCol, spec.prefix)
			if err != nil {
				return fmt.Errorf("%s: %w", spec.table, err)
			}
			changed := 0
			for i := range rows {
				if rows[i].oldNo != rows[i].newNo {
					globalMap[rows[i].oldNo] = rows[i].newNo
					changed++
				} else {
					report.Unchanged++
				}
			}
			if err := applyTableRenumber(ctx, tx, spec.table, noCol, rows); err != nil {
				return fmt.Errorf("%s apply: %w", spec.table, err)
			}
			report.Tables[spec.table] = changed
		}
		if err := applyReferences(ctx, tx, globalMap, report); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}

type migrateSpec struct {
	table      string
	noCol      string
	noFallback []string
	timeCol    string
	prefix     func(map[string]interface{}) string
}

func migrateSpecs(p prefixSet) []migrateSpec {
	return []migrateSpec{
		{"purchase_orders", "purchase_order_no", []string{"order_no"}, "created_at", func(_ map[string]interface{}) string { return p.PO }},
		{"production_orders", "production_order_no", []string{"order_no"}, "created_at", func(_ map[string]interface{}) string { return p.MO }},
		{"sales_orders", "sales_order_no", []string{"order_no"}, "created_at", func(_ map[string]interface{}) string { return p.SO }},
		{"shipments", "shipment_no", nil, "created_at", func(_ map[string]interface{}) string { return p.SH }},
		{"outbound_orders", "outbound_order_no", []string{"doc_no"}, "created_at", func(_ map[string]interface{}) string { return "OB" }},
		{"field_documents", "field_doc_no", []string{"doc_no"}, "created_at", func(r map[string]interface{}) string {
			return FieldModulePrefix(fmt.Sprint(r["module_type"]))
		}},
		{"invoices", "invoice_no", nil, "created_at", func(r map[string]interface{}) string {
			if fmt.Sprint(r["invoice_type"]) == "purchase" {
				return p.PI
			}
			return p.SI
		}},
		{"payments", "payment_no", nil, "paid_at", func(_ map[string]interface{}) string { return "PAY" }},
		{"contracts", "contract_no", nil, "created_at", func(r map[string]interface{}) string {
			return contractPrefix(fmt.Sprint(r["contract_type"]))
		}},
		{"quality_inspections", "inspection_no", nil, "created_at", func(_ map[string]interface{}) string { return p.QR }},
		{"inventory_transactions", "transaction_no", nil, "created_at", func(r map[string]interface{}) string {
			switch fmt.Sprint(r["transaction_type"]) {
			case "receipt":
				return "IN"
			case "issue":
				return "OUT"
			default:
				return "TXN"
			}
		}},
	}
}

func contractPrefix(contractType string) string {
	prefix := map[string]string{
		"purchase": "PC", "sales": "SC", "service": "SV", "installation": "IN",
		"acceptance": "AC", "framework": "FW", "finance": "FC",
	}[contractType]
	if prefix == "" {
		return "CT"
	}
	return prefix
}

func loadRows(ctx context.Context, db *gorm.DB, table, noCol, timeCol string, prefixFn func(map[string]interface{}) string) ([]docRow, error) {
	extraCols := extraColumns(table)
	if err := assertSafeIdent("table", table); err != nil {
		return nil, err
	}
	if err := assertSafeIdent("noCol", noCol); err != nil {
		return nil, err
	}
	if err := assertSafeIdent("timeCol", timeCol); err != nil {
		return nil, err
	}
	for _, c := range strings.Split(extraCols, ", ") {
		if err := assertSafeIdent("extraCol", c); err != nil {
			return nil, err
		}
	}
	query := fmt.Sprintf("SELECT id, `%s` AS doc_no, `%s` AS sort_at%s FROM `%s` ORDER BY sort_at ASC, id ASC", noCol, timeCol, extraCols, table)

	rrows, err := db.WithContext(ctx).Raw(query).Rows()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rrows.Close() }()

	cols, err := rrows.Columns()
	if err != nil {
		return nil, err
	}

	raw := make([]map[string]interface{}, 0)
	for rrows.Next() {
		dest := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range dest {
			ptrs[i] = &dest[i]
		}
		if err := rrows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{}, len(cols))
		for i, c := range cols {
			row[c] = normalizeCell(dest[i])
		}
		raw = append(raw, row)
	}
	if err := rrows.Err(); err != nil {
		return nil, err
	}

	rows := make([]docRow, 0, len(raw))
	for _, r := range raw {
		id := fmt.Sprint(r["id"])
		oldNo := fmt.Sprint(r["doc_no"])
		sortAt := parseTime(r["sort_at"])
		prefix := prefixFn(r)
		rows = append(rows, docRow{id: id, oldNo: oldNo, prefix: prefix, sortAt: sortAt, tempNo: fmt.Sprintf("~TMP~%s", id)})
	}

	type groupKey struct {
		prefix string
		day    string
	}
	groups := map[groupKey][]int{}
	for i, row := range rows {
		k := groupKey{prefix: row.prefix, day: row.sortAt.Format("20060102")}
		groups[k] = append(groups[k], i)
	}

	keys := make([]groupKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].prefix != keys[j].prefix {
			return keys[i].prefix < keys[j].prefix
		}
		return keys[i].day < keys[j].day
	})

	for _, k := range keys {
		idxs := groups[k]
		sort.Slice(idxs, func(i, j int) bool {
			a, b := rows[idxs[i]], rows[idxs[j]]
			if !a.sortAt.Equal(b.sortAt) {
				return a.sortAt.Before(b.sortAt)
			}
			return a.id < b.id
		})
		for seq, idx := range idxs {
			rows[idx].newNo = fmt.Sprintf("%s%s%04d", k.prefix, k.day, seq+1)
		}
	}
	return rows, nil
}

func normalizeCell(v interface{}) interface{} {
	switch t := v.(type) {
	case []byte:
		return string(t)
	case sql.RawBytes:
		return string(t)
	default:
		return v
	}
}

func extraColumns(table string) string {
	switch table {
	case "field_documents":
		return ", module_type"
	case "invoices":
		return ", invoice_type"
	case "contracts":
		return ", contract_type"
	case "inventory_transactions":
		return ", transaction_type"
	default:
		return ""
	}
}

func parseTime(v interface{}) time.Time {
	switch t := v.(type) {
	case time.Time:
		return t
	case *time.Time:
		if t != nil {
			return *t
		}
	}
	return time.Now()
}

func applyTableRenumber(ctx context.Context, db *gorm.DB, table, noCol string, rows []docRow) error {
	if err := assertSafeIdent("table", table); err != nil {
		return err
	}
	if err := assertSafeIdent("noCol", noCol); err != nil {
		return err
	}
	for _, row := range rows {
		if row.oldNo == row.newNo {
			continue
		}
		if err := db.WithContext(ctx).Exec(
			fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE id = ?", table, noCol),
			row.tempNo, row.id,
		).Error; err != nil {
			return err
		}
	}
	for _, row := range rows {
		if row.oldNo == row.newNo {
			continue
		}
		if err := db.WithContext(ctx).Exec(
			fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE id = ?", table, noCol),
			row.newNo, row.id,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

func applyReferences(ctx context.Context, db *gorm.DB, mapping map[string]string, report *MigrateReport) error {
	if len(mapping) == 0 {
		return nil
	}
	keys := make([]string, 0, len(mapping))
	for old := range mapping {
		keys = append(keys, old)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })

	// inventory_transactions.reference_no
	for _, old := range keys {
		res := db.WithContext(ctx).Exec(
			"UPDATE inventory_transactions SET reference_no = ? WHERE reference_no = ?",
			mapping[old], old,
		)
		if res.Error != nil {
			return res.Error
		}
		report.Refs["inventory_transactions.reference_no"] += int(res.RowsAffected)
	}

	// outbound_orders.lot_no（PO-/FG-/PRJ- 前缀）
	for _, old := range keys {
		newNo := mapping[old]
		for _, pair := range []struct{ prefix, col string }{
			{"PO-", "outbound_orders"},
			{"FG-", "outbound_orders"},
			{"PRJ-", "outbound_orders"},
		} {
			if err := assertSafeIdent("pair.col", pair.col); err != nil {
				return err
			}
			res := db.WithContext(ctx).Exec(
				fmt.Sprintf("UPDATE `%s` SET lot_no = ? WHERE lot_no = ?", pair.col),
				pair.prefix+newNo, pair.prefix+old,
			)
			if res.Error != nil {
				return res.Error
			}
			report.Refs[pair.col+".lot_no"] += int(res.RowsAffected)
		}
	}

	// inventory lot_no
	for _, old := range keys {
		newNo := mapping[old]
		for _, prefix := range []string{"PO-", "FG-", "PRJ-"} {
			res := db.WithContext(ctx).Exec(
				"UPDATE inventory SET lot_no = ? WHERE lot_no = ?",
				prefix+newNo, prefix+old,
			)
			if res.Error != nil {
				return res.Error
			}
			report.Refs["inventory.lot_no"] += int(res.RowsAffected)
		}
	}

	// contracts.title
	var contracts []struct {
		ID    string
		Title string
	}
	if err := db.WithContext(ctx).Raw("SELECT id, title FROM contracts").Scan(&contracts).Error; err != nil {
		return err
	}
	for _, c := range contracts {
		title := c.Title
		for _, old := range keys {
			title = strings.ReplaceAll(title, old, mapping[old])
		}
		if title != c.Title {
			if err := db.WithContext(ctx).Exec("UPDATE contracts SET title = ? WHERE id = ?", title, c.ID).Error; err != nil {
				return err
			}
			report.Refs["contracts.title"]++
		}
	}

	// traceability_events.event_data (JSON 文本)
	var events []struct {
		ID   string
		Data []byte
	}
	if err := db.WithContext(ctx).Raw("SELECT id, event_data FROM traceability_events").Scan(&events).Error; err != nil {
		return err
	}
	for _, ev := range events {
		data := string(ev.Data)
		orig := data
		for _, old := range keys {
			data = strings.ReplaceAll(data, old, mapping[old])
		}
		if data != orig {
			if err := db.WithContext(ctx).Exec("UPDATE traceability_events SET event_data = ? WHERE id = ?", data, ev.ID).Error; err != nil {
				return err
			}
			report.Refs["traceability_events.event_data"]++
		}
	}

	// field_documents.ext_data
	var docs []struct {
		ID   string
		Data []byte
	}
	if err := db.WithContext(ctx).Raw("SELECT id, ext_data FROM field_documents WHERE ext_data IS NOT NULL AND ext_data != ''").Scan(&docs).Error; err != nil {
		return err
	}
	for _, d := range docs {
		data := string(d.Data)
		orig := data
		for _, old := range keys {
			data = strings.ReplaceAll(data, old, mapping[old])
		}
		if data != orig {
			if err := db.WithContext(ctx).Exec("UPDATE field_documents SET ext_data = ? WHERE id = ?", data, d.ID).Error; err != nil {
				return err
			}
			report.Refs["field_documents.ext_data"]++
		}
	}

	return nil
}

// IsCanonical 判断单号是否符合 prefix+yyyyMMdd+0001 格式。
func IsCanonical(prefix, no string) bool {
	if !strings.HasPrefix(no, prefix) {
		return false
	}
	rest := no[len(prefix):]
	if len(rest) != 12 {
		return false
	}
	for i, c := range rest {
		if c < '0' || c > '9' {
			return false
		}
		if i == 0 && rest[:8] == "00000000" {
			return false
		}
	}
	return true
}
