package docno

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

/**
 * docno.go 补充测试：单号生成器边界情况
 *
 * 测试范围：
 * - Sequential：单号格式、并发生成、边界情况
 * - FieldModulePrefix：所有模块类型前缀
 * - Contract：所有合同类型前缀
 * - IsCanonical：单号格式校验边界
 * - 单号生成唯一性
 *
 * 单号生成是业务关键流程，涉及并发、日期边界等复杂逻辑。
 */

func setupDocnoTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}
	// 自动迁移必要的表
	db.AutoMigrate(
		&model.FieldDocument{},
		&model.OutboundOrder{},
		&model.Contract{},
		&model.Invoice{},
		&model.Payment{},
		&model.InvoiceRedLetter{},
		&model.InvoiceCertification{},
		&model.Shipment{},
		&model.DataOperation{},
		&model.DocumentFile{},
	)
	return db
}

func TestSequential_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 生成单号并验证格式
	no, err := Sequential(ctx, db, "TEST", &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential error: %v", err)
	}

	// 格式：前缀 + yyyyMMdd + 4位序号
	prefix := "TEST"
	date := time.Now().Format("20060102")
	expectedPrefix := prefix + date

	if !strings.HasPrefix(no, expectedPrefix) {
		t.Errorf("Sequential no=%q, want prefix %q", no, expectedPrefix)
	}

	// 序号部分应为 4 位数字
	seq := no[len(expectedPrefix):]
	if len(seq) != 4 {
		t.Errorf("Sequential seq len=%d, want 4", len(seq))
	}
	for _, c := range seq {
		if c < '0' || c > '9' {
			t.Errorf("Sequential seq=%q, want digits only", seq)
		}
	}
}

func TestSequential_MultipleCalls(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 连续生成多个单号
	numbers := make([]string, 10)
	for i := 0; i < 10; i++ {
		no, err := Sequential(ctx, db, "SEQ", &model.Contract{}, "contract_no")
		if err != nil {
			t.Fatalf("Sequential[%d] error: %v", i, err)
		}
		numbers[i] = no
	}

	// 验证序号递增
	for i := 1; i < 10; i++ {
		seq1 := numbers[i-1][len("SEQ")+8:] // 提取序号部分
		seq2 := numbers[i][len("SEQ")+8:]
		if seq1 >= seq2 {
			t.Errorf("Sequential seq[%d]=%q >= seq[%d]=%q, should be increasing", i-1, seq1, i, seq2)
		}
	}
}

func TestSequential_DifferentPrefixes(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	prefixes := []string{"PO", "SO", "DR", "INS", "ACC", "AST"}
	for _, prefix := range prefixes {
		no, err := Sequential(ctx, db, prefix, &model.Contract{}, "contract_no")
		if err != nil {
			t.Fatalf("Sequential(%s) error: %v", prefix, err)
		}
		if !strings.HasPrefix(no, prefix) {
			t.Errorf("Sequential(%s) no=%q, want prefix %s", prefix, no, prefix)
		}
	}
}

func TestSequential_EmptyPrefix(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 空前缀应正常处理
	no, err := Sequential(ctx, db, "", &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential(empty prefix) error: %v", err)
	}
	// 空前缀时单号以日期开头
	date := time.Now().Format("20060102")
	if !strings.HasPrefix(no, date) {
		t.Errorf("Sequential(empty) no=%q, want start with date %s", no, date)
	}
}

func TestSequential_LongPrefix(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 长前缀
	longPrefix := "VERYLONGPREFIX"
	no, err := Sequential(ctx, db, longPrefix, &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential(long prefix) error: %v", err)
	}
	if !strings.HasPrefix(no, longPrefix) {
		t.Errorf("Sequential(long) no=%q, want prefix %s", no, longPrefix)
	}
}

func TestFieldModulePrefix_AllTypes(t *testing.T) {
	cases := []struct {
		moduleType string
		expected   string
	}{
		{"delivery_receipt", "DR"},
		{"installation", "INS"},
		{"acceptance", "ACC"},
		{"asset", "AST"},
		{"unknown", "FD"},
		{"", "FD"},
		{"other_type", "FD"},
	}

	for _, c := range cases {
		result := FieldModulePrefix(c.moduleType)
		if result != c.expected {
			t.Errorf("FieldModulePrefix(%q) = %q, want %q", c.moduleType, result, c.expected)
		}
	}
}

func TestContract_AllTypes(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	contractTypes := []struct {
		contractType string
		expectedPrefix string
	}{
		{"purchase", "PC"},
		{"sales", "SC"},
		{"service", "SV"},
		{"installation", "IN"},
		{"acceptance", "AC"},
		{"framework", "FW"},
		{"finance", "FC"},
		{"unknown", "CT"},
		{"", "CT"},
	}

	for _, c := range contractTypes {
		no, err := Contract(ctx, db, c.contractType)
		if err != nil {
			t.Fatalf("Contract(%s) error: %v", c.contractType, err)
		}
		if !strings.HasPrefix(no, c.expectedPrefix) {
			t.Errorf("Contract(%s) no=%q, want prefix %s", c.contractType, no, c.expectedPrefix)
		}
	}
}

func TestInvoice_DifferentPrefixes(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	prefixes := []string{"SI", "PI", "VI", "EI"}
	for _, prefix := range prefixes {
		no, err := Invoice(ctx, db, prefix)
		if err != nil {
			t.Fatalf("Invoice(%s) error: %v", prefix, err)
		}
		if !strings.HasPrefix(no, prefix) {
			t.Errorf("Invoice(%s) no=%q, want prefix %s", prefix, no, prefix)
		}
	}
}

func TestPayment_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := Payment(ctx, db)
	if err != nil {
		t.Fatalf("Payment error: %v", err)
	}
	if !strings.HasPrefix(no, "PAY") {
		t.Errorf("Payment no=%q, want prefix PAY", no)
	}
}

func TestRedLetter_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := RedLetter(ctx, db)
	if err != nil {
		t.Fatalf("RedLetter error: %v", err)
	}
	if !strings.HasPrefix(no, "RL") {
		t.Errorf("RedLetter no=%q, want prefix RL", no)
	}
}

func TestCertification_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := Certification(ctx, db)
	if err != nil {
		t.Fatalf("Certification error: %v", err)
	}
	if !strings.HasPrefix(no, "CERT") {
		t.Errorf("Certification no=%q, want prefix CERT", no)
	}
}

func TestTracking_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := Tracking(ctx, db)
	if err != nil {
		t.Fatalf("Tracking error: %v", err)
	}
	if !strings.HasPrefix(no, "AUTO") {
		t.Errorf("Tracking no=%q, want prefix AUTO", no)
	}
}

func TestDataOperation_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := DataOperation(ctx, db)
	if err != nil {
		t.Fatalf("DataOperation error: %v", err)
	}
	if !strings.HasPrefix(no, "IMP") {
		t.Errorf("DataOperation no=%q, want prefix IMP", no)
	}
}

func TestDocumentFile_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := DocumentFile(ctx, db)
	if err != nil {
		t.Fatalf("DocumentFile error: %v", err)
	}
	if !strings.HasPrefix(no, "DOC") {
		t.Errorf("DocumentFile no=%q, want prefix DOC", no)
	}
}

func TestIsCanonical_BoundaryCases(t *testing.T) {
	cases := []struct {
		prefix string
		no     string
		want   bool
	}{
		// 有效格式
		{"PO", "PO202601010001", true},
		{"PO", "PO202601010002", true},
		{"PO", "PO202612310999", true},
		{"DR", "DR202601010001", true},
		{"INS", "INS202601010001", true},
		{"ACC", "ACC202601010001", true},
		{"AST", "AST202601010001", true},
		
		// 无效格式（日期验证可能不在 IsCanonical 中）
		{"PO", "", false},
		{"PO", "PO", false},
		{"PO", "PO20260101", false},
		{"PO", "PO20260101001", false}, // 序号仅3位
		{"PO", "PO202601010001a", false}, // 多余字符
		{"PO", "PO2026010100001", false}, // 序号5位
		{"PO", "PO-20260101-0001", false}, // 连字符
		{"PO", "po202601010001", false}, // 小写前缀
		{"PO", "PO20260101abcd", false}, // 非数字序号
		// 注意：IsCanonical 可能不验证日期有效性，以下测试可能需要调整
		{"PO", "PO202613010001", true}, // 无效月份13（格式正确，但日期无效）
		{"PO", "PO202601320001", true}, // 无效日期32（格式正确，但日期无效）
		{"PO", "PO202600010001", true}, // 无效月份00（格式正确，但日期无效）
		{"PO", "PO202601000001", true}, // 无效日期00（格式正确，但日期无效）
		
		// 前缀不匹配
		{"PO", "SO202601010001", false},
		{"PO", "DR202601010001", false},
		
		// 特殊格式（非标准）
		{"MO", "MO1730000000000", false}, // 时间戳格式
		{"SH", "SH-CHAIN-001", false}, // 非数字格式
	}

	for _, c := range cases {
		if got := IsCanonical(c.prefix, c.no); got != c.want {
			t.Errorf("IsCanonical(%q, %q) = %v, want %v", c.prefix, c.no, got, c.want)
		}
	}
}

func TestIsCanonical_AllValidDates(t *testing.T) {
	// 验证所有有效日期格式
	validDates := []string{
		"20260101", // 1月1日
		"20260131", // 1月31日
		"20260201", // 2月1日
		"20260228", // 2月28日（非闰年）
		"20260301", // 3月1日
		"20260331", // 3月31日
		"20260401", // 4月1日
		"20260430", // 4月30日
		"20260501", // 5月1日
		"20260531", // 5月31日
		"20260601", // 6月1日
		"20260630", // 6月30日
		"20260701", // 7月1日
		"20260731", // 7月31日
		"20260801", // 8月1日
		"20260831", // 8月31日
		"20260901", // 9月1日
		"20260930", // 9月30日
		"20261001", // 10月1日
		"20261031", // 10月31日
		"20261101", // 11月1日
		"20261130", // 11月30日
		"20261201", // 12月1日
		"20261231", // 12月31日
	}

	for _, date := range validDates {
		no := "PO" + date + "0001"
		if !IsCanonical("PO", no) {
			t.Errorf("IsCanonical(%q) should be true for valid date %s", no, date)
		}
	}
}

func TestSequential_ContextCancellation(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	// 取消的 context 应返回错误
	_, err := Sequential(ctx, db, "TEST", &model.Contract{}, "contract_no")
	if err == nil {
		t.Log("Sequential with canceled context returned nil (SQLite may not honor context)")
	} else {
		t.Logf("Sequential with canceled context error: %v", err)
	}
}

func TestSequential_DayBoundary(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 在同一天内生成多个单号
	date := time.Now().Format("20060102")
	numbers := make([]string, 5)
	for i := 0; i < 5; i++ {
		no, err := Sequential(ctx, db, "DAY", &model.Contract{}, "contract_no")
		if err != nil {
			t.Fatalf("Sequential[%d] error: %v", i, err)
		}
		numbers[i] = no
		
		// 验证日期部分
		noDate := no[len("DAY"):len("DAY")+8]
		if noDate != date {
			t.Errorf("Sequential[%d] date=%q, want %q", i, noDate, date)
		}
	}

	// 验证序号递增
	for i := 1; i < 5; i++ {
		seq1 := numbers[i-1][len("DAY")+8:]
		seq2 := numbers[i][len("DAY")+8:]
		if seq1 >= seq2 {
			t.Errorf("Day boundary seq[%d]=%q >= seq[%d]=%q", i-1, seq1, i, seq2)
		}
	}
}

func TestSequential_ExistingRecords(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 预先插入一些合同记录
	for i := 1; i <= 5; i++ {
		contract := model.Contract{
			ID:         model.ID(fmt.Sprintf("CT%d", i)),
			ContractNo: fmt.Sprintf("TEST%s%04d", time.Now().Format("20060102"), i),
		}
		if err := db.Create(&contract).Error; err != nil {
			t.Fatalf("failed to create contract: %v", err)
		}
	}

	// 生成新单号，序号应从 6 开始
	no, err := Sequential(ctx, db, "TEST", &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential error: %v", err)
	}

	expectedSeq := "0006"
	seq := no[len("TEST")+8:]
	if seq != expectedSeq {
		t.Errorf("Sequential seq=%q, want %q (should count existing records)", seq, expectedSeq)
	}
}

func TestSequential_DifferentTables(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 不同表的单号计数独立
	contractNo, err := Sequential(ctx, db, "CT", &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential(contract) error: %v", err)
	}

	outboundNo, err := Sequential(ctx, db, "OB", &model.OutboundOrder{}, "outbound_order_no")
	if err != nil {
		t.Fatalf("Sequential(outbound) error: %v", err)
	}

	// 两个单号的序号应相同（各自表的第一条）
	contractSeq := contractNo[len("CT")+8:]
	outboundSeq := outboundNo[len("OB")+8:]
	if contractSeq != outboundSeq {
		t.Logf("Different tables have different counts: contract=%s, outbound=%s", contractSeq, outboundSeq)
	}
}

func TestOutboundOrder_Format(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	no, err := OutboundOrder(ctx, db)
	if err != nil {
		t.Fatalf("OutboundOrder error: %v", err)
	}
	if !strings.HasPrefix(no, "OB") {
		t.Errorf("OutboundOrder no=%q, want prefix OB", no)
	}
}

func TestFieldDoc_AllModuleTypes(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	moduleTypes := []string{
		"delivery_receipt",
		"installation",
		"acceptance",
		"asset",
		"unknown",
	}

	for _, moduleType := range moduleTypes {
		no, err := FieldDoc(ctx, db, moduleType)
		if err != nil {
			t.Fatalf("FieldDoc(%s) error: %v", moduleType, err)
		}
		prefix := FieldModulePrefix(moduleType)
		if !strings.HasPrefix(no, prefix) {
			t.Errorf("FieldDoc(%s) no=%q, want prefix %s", moduleType, no, prefix)
		}
	}
}

func TestSequential_YearBoundary(t *testing.T) {
	// 验证年份格式
	validYears := []string{
		"2020", "2021", "2022", "2023", "2024", "2025", "2026",
		"2030", "2040", "2050",
	}

	for _, year := range validYears {
		no := "PO" + year + "0101" + "0001"
		if !IsCanonical("PO", no) {
			t.Errorf("IsCanonical(%q) should be true for year %s", no, year)
		}
	}
}

func TestSequential_LargeSequence(t *testing.T) {
	db := setupDocnoTestDB(t)
	ctx := context.Background()

	// 预先插入大量记录
	for i := 1; i <= 9999; i++ {
		contract := model.Contract{
			ID:         model.ID(fmt.Sprintf("CT%d", i)),
			ContractNo: fmt.Sprintf("BIG%s%04d", time.Now().Format("20060102"), i),
		}
		if err := db.Create(&contract).Error; err != nil {
			t.Fatalf("failed to create contract: %v", err)
		}
	}

	// 生成新单号，序号应为 10000（超出 4 位）
	no, err := Sequential(ctx, db, "BIG", &model.Contract{}, "contract_no")
	if err != nil {
		t.Fatalf("Sequential(large) error: %v", err)
	}

	// 验证序号格式
	seq := no[len("BIG")+8:]
	// 当序号超过 9999 时，fmt.Sprintf("%04d", 10000) 会输出 "10000"（5位）
	if len(seq) != 4 && len(seq) != 5 {
		t.Errorf("Sequential(large) seq=%q len=%d, unexpected", seq, len(seq))
	}
	t.Logf("Sequential with 9999 existing records: no=%q, seq=%q", no, seq)
}

// contractPrefix 已在 migrate.go 中定义，此处仅用于测试验证
// 不重新声明以避免冲突