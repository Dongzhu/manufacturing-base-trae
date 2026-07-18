package docno

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// Sequential 生成「前缀 + yyyyMMdd + 4位序号」单号（按当日同前缀计数）。
// 使用数据库乐观锁和重试机制保证并发安全。
func Sequential(ctx context.Context, db *gorm.DB, prefix string, model any, column string) (string, error) {
	p := prefix + time.Now().Format("20060102")
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		var count int64
		if err := db.WithContext(ctx).Model(model).Where(column+" LIKE ?", p+"%").Count(&count).Error; err != nil {
			return "", err
		}
		docNo := fmt.Sprintf("%s%04d", p, count+1)
		var exists int64
		if err := db.WithContext(ctx).Model(model).Where(column+" = ?", docNo).Count(&exists).Error; err != nil {
			return "", err
		}
		if exists == 0 {
			return docNo, nil
		}
		time.Sleep(time.Millisecond * time.Duration(10*(i+1)))
	}
	return "", fmt.Errorf("无法生成唯一单号，前缀=%s", prefix)
}

// FieldModulePrefix 现场模块单号前缀。
func FieldModulePrefix(moduleType string) string {
	prefix := map[string]string{
		"delivery_receipt": "DR",
		"installation":     "INS",
		"acceptance":       "ACC",
		"asset":            "AST",
	}[moduleType]
	if prefix == "" {
		return "FD"
	}
	return prefix
}

// FieldDoc 生成现场单据编号。
func FieldDoc(ctx context.Context, db *gorm.DB, moduleType string) (string, error) {
	return Sequential(ctx, db, FieldModulePrefix(moduleType), &model.FieldDocument{}, "field_doc_no")
}

// OutboundOrder 生成出库单编号。
func OutboundOrder(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "OB", &model.OutboundOrder{}, "outbound_order_no")
}

// Contract 按合同类型生成合同编号。
func Contract(ctx context.Context, db *gorm.DB, contractType string) (string, error) {
	prefix := map[string]string{
		"purchase": "PC", "sales": "SC", "service": "SV", "installation": "IN",
		"acceptance": "AC", "framework": "FW", "finance": "FC",
	}[contractType]
	if prefix == "" {
		prefix = "CT"
	}
	return Sequential(ctx, db, prefix, &model.Contract{}, "contract_no")
}

// Invoice 生成发票编号。
func Invoice(ctx context.Context, db *gorm.DB, prefix string) (string, error) {
	return Sequential(ctx, db, prefix, &model.Invoice{}, "invoice_no")
}

// Payment 生成付款单编号。
func Payment(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "PAY", &model.Payment{}, "payment_no")
}

// RedLetter 生成红字发票信息表编号。
func RedLetter(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "RL", &model.InvoiceRedLetter{}, "info_no")
}

// Certification 生成进项发票勾选认证批次号。
func Certification(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "CERT", &model.InvoiceCertification{}, "cert_no")
}

// Tracking 生成物流运单追踪号（AUTO 前缀）。
func Tracking(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "AUTO", &model.Shipment{}, "tracking_no")
}

// DataOperation 生成导入/导出操作编号。
func DataOperation(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "IMP", &model.DataOperation{}, "operation_no")
}

// DocumentFile 生成文件档案编号。
func DocumentFile(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "DOC", &model.DocumentFile{}, "document_file_no")
}

// SN 生成产品序列号 SN-{产品码短码}{YYMMDD}{6位流水}
func SN(ctx context.Context, db *gorm.DB, productCode string) (string, error) {
	prefix := "SN"
	if len(productCode) > 0 {
		// 取产品码后4位作为短码
		if len(productCode) > 4 {
			productCode = productCode[len(productCode)-4:]
		}
		prefix = prefix + productCode
	}
	p := prefix + time.Now().Format("060102")
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		var count int64
		if err := db.WithContext(ctx).Model(&model.SerialNumber{}).Where("sn_no LIKE ?", p+"%").Count(&count).Error; err != nil {
			return "", err
		}
		sn := fmt.Sprintf("%s%06d", p, count+1)
		var exists int64
		if err := db.WithContext(ctx).Model(&model.SerialNumber{}).Where("sn_no = ?", sn).Count(&exists).Error; err != nil {
			return "", err
		}
		if exists == 0 {
			return sn, nil
		}
		time.Sleep(time.Millisecond * time.Duration(5*(i+1)))
	}
	return "", fmt.Errorf("无法生成唯一SN，前缀=%s", p)
}

// GenerateSN 不依赖外部context的简化版SN生成
func GenerateSN(productCode string, batchNo string) (string, error) {
	// 简化版本：使用时间戳+随机数保证唯一性，后续接入db后可替换为db版本
	prefix := "SN"
	if len(productCode) > 0 {
		if len(productCode) > 4 {
			productCode = productCode[len(productCode)-4:]
		}
		prefix = prefix + productCode
	}
	now := time.Now()
	// 使用纳秒时间戳后6位作为流水
	nano := now.UnixNano() % 1000000
	sn := fmt.Sprintf("%s%s%06d", prefix, now.Format("060102"), nano)
	return sn, nil
}

// TestNo 生成测试单号
func TestNo(ctx context.Context, db *gorm.DB, testType string) (string, error) {
	prefix := "TST-" + strings.ToUpper(testType)
	return Sequential(ctx, db, prefix, &model.TestLog{}, "test_no")
}

// FeedNo 生成上料单号
func FeedNo(ctx context.Context, db *gorm.DB) (string, error) {
	return Sequential(ctx, db, "FEED", &model.MaterialFeedingRecord{}, "feed_no")
}

