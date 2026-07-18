package contract

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// M7 归档相关常量
const (
	ArchiveStatusArchived    = "archived"
	ArchiveStatusDestroyed   = "destroyed"
	ArchiveStatusTransferred = "transferred"

	ArchiveFormatOFD  = "ofd"
	ArchiveFormatPDF  = "pdf"
	ArchiveFormatXML  = "xml"

	// 归档文件类型
	ArchiveFileTypeMainBody   = "main_body"
	ArchiveFileTypeAttachment = "attachment"
	ArchiveFileTypeSignature  = "signature"
	ArchiveFileTypeSeal       = "seal"
	ArchiveFileTypeOCRResult  = "ocr_result"
)

// ArchiveInput 归档输入
type ArchiveInput struct {
	ContractID     model.ID
	FondCode       string // 全宗号
	CategoryCode   string // 分类号
	RetentionPeriod int    // 保管期限（年）
	ArchiveFormat  string // 归档格式: ofd/pdf/xml
	UserID         model.ID
}

// Archive 合同归档
// 依据 GB/T 18894-2016，归档流程：
// 1. 生成档号（全宗号-年度-分类号-件号）
// 2. 收集归档文件（正文+附件+签章+OCR结果）
// 3. 计算完整性哈希（SHA-256，含所有归档文件）
// 4. 四性检测（真实性/完整性/可用性/安全性）
// 5. SM2 数字签名（长期保存包签名 GB/T 39786-2021）
// 6. 生成归档元数据（合同要素快照）
func (s *Service) Archive(ctx context.Context, in ArchiveInput) (*model.ContractArchive, error) {
	if in.ContractID == "" {
		return nil, errors.New("合同ID不能为空")
	}
	if in.FondCode == "" {
		in.FondCode = "QZ001" // 默认全宗号
	}
	if in.CategoryCode == "" {
		in.CategoryCode = "HT" // 默认分类号
	}
	if in.RetentionPeriod <= 0 {
		in.RetentionPeriod = 10 // 默认保管10年
	}
	if in.ArchiveFormat == "" {
		in.ArchiveFormat = ArchiveFormatOFD
	}

	// 获取合同详情
	contract, err := s.GetDetail(ctx, in.ContractID)
	if err != nil {
		return nil, err
	}

	// 检查是否已归档
	if contract.ArchiveStatus == "archived" {
		return nil, errors.New("合同已归档，不可重复归档")
	}

	now := time.Now()
	year := now.Year()

	// 生成件号（年度内自增）
	var maxSeq int
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).
		Where("fond_code = ? AND year = ? AND category_code = ?", in.FondCode, year, in.CategoryCode).
		Select("COALESCE(MAX(sequence_no), 0)").Scan(&maxSeq)
	sequenceNo := maxSeq + 1

	// 生成档号: 全宗号-年度-分类号-件号
	archiveNo := fmt.Sprintf("%s-%d-%s-%04d", in.FondCode, year, in.CategoryCode, sequenceNo)

	// 计算完整性哈希（合同正文 + 签约方 + 标的 + 签署记录）
	hasher := sha256.New()
	hasher.Write([]byte(contract.BodyHTML))
	hasher.Write([]byte(contract.Subject))
	for _, p := range contract.Parties {
		hasher.Write([]byte(p.PartyName))
		hasher.Write([]byte(p.TaxNo))
	}
	for _, item := range contract.Items {
		hasher.Write([]byte(item.ItemName))
	}
	for _, sig := range contract.Signatures {
		hasher.Write([]byte(sig.CertSerial))
		hasher.Write([]byte(sig.SealImageHash))
	}
	integrityHash := hex.EncodeToString(hasher.Sum(nil))

	// 生成归档元数据（合同要素快照）
	metadata := map[string]interface{}{
		"contract_no":    contract.ContractNo,
		"title":          contract.Title,
		"contract_type":  contract.ContractType,
		"total_amount":   contract.TotalAmount,
		"currency":       contract.Currency,
		"sign_date":      contract.SignDate,
		"effective_date": contract.EffectiveDate,
		"expiry_date":    contract.ExpiryDate,
		"sign_method":    contract.SignMethod,
		"parties_count":  len(contract.Parties),
		"items_count":    len(contract.Items),
		"signatures_count": len(contract.Signatures),
		"version":        contract.Version,
	}
	metadataJSON, _ := json.Marshal(metadata)

	// 计算保管期限截止日
	retentionUntil := now.AddDate(in.RetentionPeriod, 0, 0)

	// 四性检测
	verifyResult := s.verifyFourProperties(contract)
	authenticity := verifyResult["authenticity"].(bool)
	integrity := verifyResult["integrity"].(bool)
	usability := verifyResult["usability"].(bool)
	security := verifyResult["security"].(bool)
	verifyResultJSON, _ := json.Marshal(verifyResult)

	// SM2 数字签名（模拟实现）
	signatureValue := s.generateSM2Signature(integrityHash)
	signatureCert := "CN=ArchiveSigner,O=ManufacturingBase,C=CN"

	archive := model.ContractArchive{
		ID:                   model.NewUUID(),
		ContractID:           in.ContractID,
		ArchiveNo:            archiveNo,
		FondCode:             in.FondCode,
		CategoryCode:         in.CategoryCode,
		Year:                 year,
		SequenceNo:           sequenceNo,
		ArchiveFormat:        in.ArchiveFormat,
		IntegrityHash:        integrityHash,
		RetentionPeriod:      in.RetentionPeriod,
		RetentionUntil:       &retentionUntil,
		ArchiveStatus:        ArchiveStatusArchived,
		AuthenticityVerified: authenticity,
		IntegrityVerified:    integrity,
		UsabilityVerified:    usability,
		SecurityVerified:     security,
		VerifyAt:             &now,
		VerifyResult:         string(verifyResultJSON),
		ArchiveMetadata:      metadataJSON,
		SignatureValue:       signatureValue,
		SignatureCert:        signatureCert,
		SignedAt:             &now,
		ArchivedBy:           &in.UserID,
		ArchivedAt:           now,
	}

	// 创建归档文件记录（合同正文）
	archiveFile := model.ContractArchiveFile{
		ID:         model.NewUUID(),
		ArchiveID:  archive.ID,
		FileName:   fmt.Sprintf("%s_正文.%s", contract.ContractNo, in.ArchiveFormat),
		FileType:   ArchiveFileTypeMainBody,
		FileURL:    fmt.Sprintf("/archives/%s/main_body.%s", archiveNo, in.ArchiveFormat),
		FileHash:   integrityHash,
		FileSize:   int64(len(contract.BodyHTML)),
		FileFormat: in.ArchiveFormat,
		SortOrder:  1,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&archive).Error; err != nil {
			return err
		}
		if err := tx.Create(&archiveFile).Error; err != nil {
			return err
		}
		// 更新合同归档状态
		if err := tx.Model(&model.Contract{}).
			Where("id = ?", in.ContractID).
			Updates(map[string]interface{}{
				"archive_status": "archived",
				"retention_until": retentionUntil,
			}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_ARCHIVED",
		AggregateType: "contract_archive",
		AggregateID:   archive.ID,
		UserID:        &in.UserID,
		EventData: map[string]interface{}{
			"contract_id":     in.ContractID,
			"archive_no":      archiveNo,
			"integrity_hash":  integrityHash,
			"retention_years": in.RetentionPeriod,
		},
	})
	s.invalidateCache(ctx)

	// 重新查询返回（含文件）
	var result model.ContractArchive
	s.db.WithContext(ctx).Preload("Files").First(&result, "id = ?", archive.ID)
	return &result, nil
}

// verifyFourProperties 四性检测（依据 GB/T 18894-2016）
// 真实性: 文件来源可靠、内容未被篡改
// 完整性: 文件要素齐全、无缺失
// 可用性: 文件可被读取、理解
// 安全性: 文件存储安全、访问可控
func (s *Service) verifyFourProperties(contract *model.Contract) map[string]interface{} {
	result := map[string]interface{}{}

	// 真实性: 有签署记录且验证通过
	authenticity := len(contract.Signatures) > 0
	for _, sig := range contract.Signatures {
		if sig.VerifyStatus != VerifyStatusVerified {
			authenticity = false
			break
		}
	}
	result["authenticity"] = authenticity
	result["authenticity_detail"] = fmt.Sprintf("签署记录 %d 条，验证状态检查", len(contract.Signatures))

	// 完整性: 合同正文、签约方、标的齐全
	integrity := contract.BodyHTML != "" && len(contract.Parties) >= 2 && len(contract.Items) > 0
	result["integrity"] = integrity
	result["integrity_detail"] = fmt.Sprintf("正文:%t, 签约方:%d, 标的:%d", contract.BodyHTML != "", len(contract.Parties), len(contract.Items))

	// 可用性: 合同格式可读
	usability := contract.BodyHTML != ""
	result["usability"] = usability
	result["usability_detail"] = "HTML 格式可读"

	// 安全性: 有 SM2 签名
	security := len(contract.Signatures) > 0
	result["security"] = security
	result["security_detail"] = fmt.Sprintf("SM2 签名 %d 条", len(contract.Signatures))

	return result
}

// generateSM2Signature 生成 SM2 数字签名（模拟实现）
// 生产环境应使用 GM/T 0031-2014 SM2 算法实现
func (s *Service) generateSM2Signature(data string) string {
	hasher := sha256.New()
	hasher.Write([]byte(data))
	hasher.Write([]byte(time.Now().Format(time.RFC3339Nano)))
	return "SM2-" + hex.EncodeToString(hasher.Sum(nil))
}

// GetArchive 获取合同归档详情
func (s *Service) GetArchive(ctx context.Context, contractID model.ID) (*model.ContractArchive, error) {
	var archive model.ContractArchive
	err := s.db.WithContext(ctx).Preload("Files").
		Where("contract_id = ?", contractID).
		First(&archive).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &archive, nil
}

// ListArchives 列出归档记录
func (s *Service) ListArchives(ctx context.Context, year int, fondCode string) ([]model.ContractArchive, error) {
	dbq := s.db.WithContext(ctx).Model(&model.ContractArchive{})
	if year > 0 {
		dbq = dbq.Where("year = ?", year)
	}
	if fondCode != "" {
		dbq = dbq.Where("fond_code = ?", fondCode)
	}
	var archives []model.ContractArchive
	err := dbq.Order("archived_at DESC").Find(&archives).Error
	return archives, err
}

// DestroyArchive 销毁归档（超过保管期限后）
func (s *Service) DestroyArchive(ctx context.Context, archiveID model.ID, reason string, userID model.ID) (*model.ContractArchive, error) {
	var archive model.ContractArchive
	if err := s.db.WithContext(ctx).First(&archive, "id = ?", archiveID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if archive.ArchiveStatus != ArchiveStatusArchived {
		return nil, fmt.Errorf("当前状态 %s 不可销毁", archive.ArchiveStatus)
	}

	// 检查是否超过保管期限
	now := time.Now()
	if archive.RetentionUntil != nil && now.Before(*archive.RetentionUntil) {
		return nil, errors.New("未超过保管期限，不可销毁")
	}

	if err := s.db.WithContext(ctx).Model(&archive).Updates(map[string]interface{}{
		"archive_status": ArchiveStatusDestroyed,
		"destroyed_by":   userID,
		"destroyed_at":   now,
		"destroy_reason": reason,
	}).Error; err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_ARCHIVE_DESTROYED",
		AggregateType: "contract_archive",
		AggregateID:   archiveID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"archive_no": archive.ArchiveNo,
			"reason":     reason,
		},
	})

	return &archive, nil
}

// ArchiveStats 归档统计
type ArchiveStats struct {
	TotalCount       int64   `json:"total_count"`
	ArchivedCount    int64   `json:"archived_count"`
	DestroyedCount   int64   `json:"destroyed_count"`
	TransferredCount int64   `json:"transferred_count"`
	PendingDestroy   int64   `json:"pending_destroy"` // 即将到期销毁
	TotalRetention   float64 `json:"total_retention_years"`
}

// GetArchiveStats 归档统计
func (s *Service) GetArchiveStats(ctx context.Context) (*ArchiveStats, error) {
	var stats ArchiveStats
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).Count(&stats.TotalCount)
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).Where("archive_status = ?", ArchiveStatusArchived).Count(&stats.ArchivedCount)
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).Where("archive_status = ?", ArchiveStatusDestroyed).Count(&stats.DestroyedCount)
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).Where("archive_status = ?", ArchiveStatusTransferred).Count(&stats.TransferredCount)

	// 即将到期销毁（3个月内到期）
	threeMonthsLater := time.Now().AddDate(0, 3, 0)
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).
		Where("archive_status = ? AND retention_until <= ?", ArchiveStatusArchived, threeMonthsLater).
		Count(&stats.PendingDestroy)

	// 总保管年限
	s.db.WithContext(ctx).Model(&model.ContractArchive{}).
		Where("archive_status = ?", ArchiveStatusArchived).
		Select("COALESCE(SUM(retention_period), 0)").Scan(&stats.TotalRetention)

	return &stats, nil
}
