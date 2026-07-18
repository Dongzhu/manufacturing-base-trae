package contract

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// M6 OCR 相关常量
const (
	OCRStatusPending    = "pending"
	OCRStatusProcessing = "processing"
	OCRStatusCompleted  = "completed"
	OCRStatusFailed     = "failed"

	OCRSourcePython  = "python"
	OCRSourceTencent = "tencent"
	OCRSourceAliyun  = "aliyun"
	OCRSourceBaidu   = "baidu"
)

// SetOCRService 注入 OCR 服务
func (s *Service) SetOCRService(ocrSvc *ocr.Service) {
	s.ocrSvc = ocrSvc
}

// ScanUploadInput 扫描上传输入
type ScanUploadInput struct {
	ContractID model.ID
	FileName   string
	MimeType   string
	Content    []byte
	UserID     model.ID
}

// ScanUpload 纸质合同扫描上传 + OCR 识别
// 依据 GB/T 18894-2016，扫描件需 OCR 识别并结构化抽取关键字段
func (s *Service) ScanUpload(ctx context.Context, in ScanUploadInput) (*model.ContractOCRResult, error) {
	if in.ContractID == "" {
		return nil, errors.New("合同ID不能为空")
	}
	if len(in.Content) == 0 {
		return nil, errors.New("文件内容不能为空")
	}

	// 计算文件哈希
	hasher := sha256.New()
	hasher.Write(in.Content)
	fileHash := hex.EncodeToString(hasher.Sum(nil))

	// 创建 OCR 结果记录
	result := model.ContractOCRResult{
		ID:         model.NewUUID(),
		ContractID: in.ContractID,
		FileHash:   fileHash,
		OCRSource:  OCRSourcePython,
		OCRStatus:  OCRStatusPending,
		CreatedBy:  &in.UserID,
	}

	if err := s.db.WithContext(ctx).Create(&result).Error; err != nil {
		return nil, err
	}

	// 同步执行 OCR（生产环境可改为异步队列）
	go s.processContractOCR(result.ID, in.FileName, in.MimeType, in.Content, in.UserID)

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_SCAN_UPLOADED",
		AggregateType: "contract",
		AggregateID:   in.ContractID,
		UserID:        &in.UserID,
		EventData: map[string]interface{}{
			"file_name":  in.FileName,
			"file_hash":  fileHash,
			"file_size":  len(in.Content),
			"ocr_result_id": result.ID,
		},
	})

	return &result, nil
}

// processContractOCR 处理合同 OCR 识别
func (s *Service) processContractOCR(resultID model.ID, fileName, mimeType string, content []byte, userID model.ID) {
	ctx := context.Background()

	// 更新状态为处理中
	s.db.WithContext(ctx).Model(&model.ContractOCRResult{}).
		Where("id = ?", resultID).
		Update("ocr_status", OCRStatusProcessing)

	// 调用 OCR 服务
	if s.ocrSvc == nil {
		s.markOCRFailed(ctx, resultID, "OCR 服务未配置")
		return
	}

	extractResult, err := s.ocrSvc.Extract(fileName, mimeType, content)
	if err != nil {
		s.markOCRFailed(ctx, resultID, fmt.Sprintf("OCR 识别失败: %v", err))
		return
	}

	// 结构化抽取合同字段
	structured := extractContractFields(extractResult)
	structuredJSON, _ := json.Marshal(structured)

	now := time.Now()
	s.db.WithContext(ctx).Model(&model.ContractOCRResult{}).
		Where("id = ?", resultID).
		Updates(map[string]interface{}{
			"ocr_status":      OCRStatusCompleted,
			"raw_text":        extractResult.RawText,
			"structured_data": structuredJSON,
			"confidence":      extractResult.Confidence * 100,
			"processed_at":    now,
		})

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_OCR_COMPLETED",
		AggregateType: "contract_ocr",
		AggregateID:   resultID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"confidence":       extractResult.Confidence,
			"structured_fields": len(structured.Parties) + len(structured.Items),
		},
	})
}

func (s *Service) markOCRFailed(ctx context.Context, resultID model.ID, errMsg string) {
	s.db.WithContext(ctx).Model(&model.ContractOCRResult{}).
		Where("id = ?", resultID).
		Updates(map[string]interface{}{
			"ocr_status":    OCRStatusFailed,
			"error_message": errMsg,
			"processed_at":  time.Now(),
		})
}

// ContractStructuredFields 合同结构化抽取结果
type ContractStructuredFields struct {
	Title          string              `json:"title,omitempty"`           // 合同标题
	ContractType   string              `json:"contract_type,omitempty"`   // 合同类型
	ContractNo     string              `json:"contract_no,omitempty"`     // 合同编号
	SignDate       string              `json:"sign_date,omitempty"`       // 签署日期
	EffectiveDate  string              `json:"effective_date,omitempty"`  // 生效日期
	ExpiryDate     string              `json:"expiry_date,omitempty"`     // 到期日期
	TotalAmount    float64             `json:"total_amount,omitempty"`    // 合同总金额
	Currency       string              `json:"currency,omitempty"`        // 币种
	SigningLocation string             `json:"signing_location,omitempty"` // 签署地点
	Parties        []ExtractedParty    `json:"parties,omitempty"`         // 签约方
	Items          []ExtractedItem     `json:"items,omitempty"`           // 标的清单
	PaymentTerms   string              `json:"payment_terms,omitempty"`   // 付款条款
	BreachClause   string              `json:"breach_clause,omitempty"`   // 违约条款
	DisputeClause  string              `json:"dispute_clause,omitempty"`  // 争议解决
}

// ExtractedParty 抽取的签约方
type ExtractedParty struct {
	Role         string `json:"role,omitempty"`          // 买方/卖方/甲方/乙方
	Name         string `json:"name,omitempty"`          // 名称
	TaxNo        string `json:"tax_no,omitempty"`        // 统一社会信用代码
	LegalRep     string `json:"legal_rep,omitempty"`     // 法定代表人
	Address      string `json:"address,omitempty"`       // 地址
	Phone        string `json:"phone,omitempty"`         // 电话
	BankName     string `json:"bank_name,omitempty"`     // 开户行
	BankAccount  string `json:"bank_account,omitempty"`  // 银行账号
}

// ExtractedItem 抽取的标的行
type ExtractedItem struct {
	Name       string  `json:"name,omitempty"`
	Spec       string  `json:"spec,omitempty"`
	Quantity   float64 `json:"quantity,omitempty"`
	Unit       string  `json:"unit,omitempty"`
	UnitPrice  float64 `json:"unit_price,omitempty"`
	Amount     float64 `json:"amount,omitempty"`
}

// extractContractFields 从 OCR 结果中抽取合同结构化字段
// 依据《民法典》第四百七十条合同八要素：当事人、标的、数量、质量、价款、履行期限/地点/方式、违约责任、争议解决
func extractContractFields(result *ocr.ExtractResult) ContractStructuredFields {
	var fields ContractStructuredFields

	// 从 LayoutHints 提取键值对
	hints := make(map[string]string)
	for _, h := range result.LayoutHints {
		key := strings.TrimSpace(h.Label)
		val := strings.TrimSpace(h.Value)
		if key != "" && val != "" {
			hints[normalizeContractLabel(key)] = val
		}
	}

	rawText := result.RawText

	// 提取合同标题
	fields.Title = firstNonEmpty(hints["合同名称"], hints["标题"], hints["title"])

	// 提取合同编号
	fields.ContractNo = firstNonEmpty(hints["合同编号"], hints["编号"], hints["contract_no"])

	// 提取合同类型
	fields.ContractType = detectContractType(rawText)

	// 提取日期
	fields.SignDate = extractDate(rawText, []string{"签订日期", "签署日期", "签订时间", "签署时间"})
	fields.EffectiveDate = extractDate(rawText, []string{"生效日期", "生效时间", "合同生效"})
	fields.ExpiryDate = extractDate(rawText, []string{"到期日期", "终止日期", "合同期限", "有效期至"})

	// 提取金额
	fields.TotalAmount = extractAmount(rawText, []string{"合同金额", "总金额", "总价", "合计金额", "价税合计"})
	fields.Currency = detectCurrency(rawText)

	// 提取签署地点
	fields.SigningLocation = firstNonEmpty(hints["签订地点"], hints["签署地点"])

	// 提取签约方
	fields.Parties = extractParties(rawText, hints)

	// 提取标的清单
	fields.Items = extractItems(rawText)

	// 提取条款
	fields.PaymentTerms = extractClause(rawText, []string{"付款方式", "支付方式", "付款条款", "结算方式"})
	fields.BreachClause = extractClause(rawText, []string{"违约责任", "违约条款"})
	fields.DisputeClause = extractClause(rawText, []string{"争议解决", "争议处理", "管辖法院"})

	return fields
}

// normalizeContractLabel 规范化标签
func normalizeContractLabel(label string) string {
	label = strings.TrimSpace(label)
	label = strings.Trim(label, "：:：*")
	label = strings.TrimSpace(label)
	return strings.ToLower(label)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// detectContractType 检测合同类型
func detectContractType(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(text, "采购") || strings.Contains(text, "购销"):
		return "purchase"
	case strings.Contains(text, "销售") || strings.Contains(text, "买卖"):
		return "sales"
	case strings.Contains(text, "服务"):
		return "service"
	case strings.Contains(text, "安装"):
		return "installation"
	case strings.Contains(text, "验收"):
		return "acceptance"
	case strings.Contains(text, "框架"):
		return "framework"
	case strings.Contains(lower, "finance") || strings.Contains(text, "财务"):
		return "finance"
	default:
		return ""
	}
}

// extractDate 提取日期
func extractDate(text string, keywords []string) string {
	for _, kw := range keywords {
		// 匹配 "关键词：YYYY年MM月DD日" 或 "关键词: YYYY-MM-DD"
		patterns := []string{
			kw + `[：:\s]*(\d{4}年\d{1,2}月\d{1,2}日)`,
			kw + `[：:\s]*(\d{4}-\d{1,2}-\d{1,2})`,
			kw + `[：:\s]*(\d{4}/\d{1,2}/\d{1,2})`,
		}
		for _, p := range patterns {
			re := regexp.MustCompile(p)
			if m := re.FindStringSubmatch(text); len(m) > 1 {
				return m[1]
			}
		}
	}
	return ""
}

// extractAmount 提取金额
func extractAmount(text string, keywords []string) float64 {
	for _, kw := range keywords {
		// 匹配 "关键词：XXXXX元" 或 "关键词: XXXXX"
		patterns := []string{
			kw + `[：:\s]*[¥￥]?\s*([\d,]+\.?\d*)\s*元?`,
			kw + `[：:\s]*[¥￥]?\s*([\d,]+\.?\d*)`,
		}
		for _, p := range patterns {
			re := regexp.MustCompile(p)
			if m := re.FindStringSubmatch(text); len(m) > 1 {
				numStr := strings.ReplaceAll(m[1], ",", "")
				if amount, err := strconv.ParseFloat(numStr, 64); err == nil {
					return amount
				}
			}
		}
	}
	return 0
}

// detectCurrency 检测币种
func detectCurrency(text string) string {
	if strings.Contains(text, "人民币") || strings.Contains(text, "￥") || strings.Contains(text, "¥") || strings.Contains(text, "RMB") {
		return "CNY"
	}
	if strings.Contains(text, "美元") || strings.Contains(text, "$") || strings.Contains(text, "USD") {
		return "USD"
	}
	if strings.Contains(text, "欧元") || strings.Contains(text, "€") || strings.Contains(text, "EUR") {
		return "EUR"
	}
	return "CNY"
}

// extractParties 提取签约方
func extractParties(text string, hints map[string]string) []ExtractedParty {
	var parties []ExtractedParty

	// 甲方/乙方
	buyerName := firstNonEmpty(hints["甲方"], hints["买方"], hints["需方"])
	sellerName := firstNonEmpty(hints["乙方"], hints["卖方"], hints["供方"])

	if buyerName != "" {
		party := ExtractedParty{Role: "buyer", Name: buyerName}
		party.TaxNo = firstNonEmpty(hints["甲方统一社会信用代码"], hints["买方税号"])
		party.LegalRep = firstNonEmpty(hints["甲方法定代表人"], hints["买方法定代表人"])
		party.Address = firstNonEmpty(hints["甲方地址"], hints["买方地址"])
		party.BankName = firstNonEmpty(hints["甲方开户行"], hints["买方开户行"])
		party.BankAccount = firstNonEmpty(hints["甲方账号"], hints["买方账号"])
		parties = append(parties, party)
	}

	if sellerName != "" {
		party := ExtractedParty{Role: "seller", Name: sellerName}
		party.TaxNo = firstNonEmpty(hints["乙方统一社会信用代码"], hints["卖方税号"])
		party.LegalRep = firstNonEmpty(hints["乙方法定代表人"], hints["卖方法定代表人"])
		party.Address = firstNonEmpty(hints["乙方地址"], hints["卖方地址"])
		party.BankName = firstNonEmpty(hints["乙方开户行"], hints["卖方开户行"])
		party.BankAccount = firstNonEmpty(hints["乙方账号"], hints["卖方账号"])
		parties = append(parties, party)
	}

	// 如果 hints 没有提取到，尝试从正文中提取
	if len(parties) == 0 {
		// 匹配 "甲方：XXX公司" 格式
		re := regexp.MustCompile(`(甲|乙|买|卖|需|供)方[：:]\s*([^\n，,。.]+)`)
		matches := re.FindAllStringSubmatch(text, -1)
		for _, m := range matches {
			role := "buyer"
			if strings.Contains(m[1], "乙") || strings.Contains(m[1], "卖") || strings.Contains(m[1], "供") {
				role = "seller"
			}
			parties = append(parties, ExtractedParty{
				Role: role,
				Name: strings.TrimSpace(m[2]),
			})
		}
	}

	return parties
}

// extractItems 提取标的清单
func extractItems(text string) []ExtractedItem {
	var items []ExtractedItem

	// 匹配表格行格式 "名称 规格 数量 单位 单价 金额"
	// 或 "1. 货物名称 数量 单价"
	lineRe := regexp.MustCompile(`(?m)^\s*\d+[\.、]\s*(.+)`)
	lines := lineRe.FindAllStringSubmatch(text, -1)

	for _, line := range lines {
		content := strings.TrimSpace(line[1])
		if content == "" {
			continue
		}
		// 简单分割提取
		parts := strings.Fields(content)
		if len(parts) >= 2 {
			item := ExtractedItem{Name: parts[0]}
			// 尝试提取数量和金额
			for _, p := range parts[1:] {
				p = strings.TrimRight(p, "，,。.；;")
				if num, err := strconv.ParseFloat(strings.ReplaceAll(p, ",", ""), 64); err == nil {
					if item.Quantity == 0 {
						item.Quantity = num
					} else if item.UnitPrice == 0 {
						item.UnitPrice = num
					} else if item.Amount == 0 {
						item.Amount = num
					}
				} else if item.Unit == "" && len(p) <= 3 {
					item.Unit = p
				}
			}
			items = append(items, item)
		}
	}

	return items
}

// extractClause 提取条款
func extractClause(text string, keywords []string) string {
	for _, kw := range keywords {
		// 匹配 "关键词：内容" 直到下一个条款或换行
		idx := strings.Index(text, kw)
		if idx < 0 {
			continue
		}
		// 从关键词后开始提取
		rest := text[idx+len(kw):]
		rest = strings.TrimLeft(rest, "：:：\n\r ")

		// 提取到下一个句号或换行
		endIdx := strings.IndexAny(rest, "。\n\r")
		if endIdx > 0 {
			return strings.TrimSpace(rest[:endIdx])
		}
		if len(rest) > 200 {
			return strings.TrimSpace(rest[:200])
		}
		return strings.TrimSpace(rest)
	}
	return ""
}

// ListOCRResults 列出合同 OCR 结果
func (s *Service) ListOCRResults(ctx context.Context, contractID model.ID) ([]model.ContractOCRResult, error) {
	var results []model.ContractOCRResult
	err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("created_at DESC").Find(&results).Error
	return results, err
}

// GetOCRResult 获取 OCR 结果详情
func (s *Service) GetOCRResult(ctx context.Context, id model.ID) (*model.ContractOCRResult, error) {
	var result model.ContractOCRResult
	err := s.db.WithContext(ctx).First(&result, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &result, nil
}

// ApplyOCRResult 将 OCR 结构化结果应用到合同
// 将抽取的签约方、标的、日期、金额等字段写入合同
func (s *Service) ApplyOCRResult(ctx context.Context, ocrID model.ID, userID model.ID) (*model.Contract, error) {
	var ocrResult model.ContractOCRResult
	if err := s.db.WithContext(ctx).First(&ocrResult, "id = ?", ocrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if ocrResult.OCRStatus != OCRStatusCompleted {
		return nil, errors.New("OCR 结果未完成，无法应用")
	}

	// 解析结构化数据
	var fields ContractStructuredFields
	if err := json.Unmarshal(ocrResult.StructuredData, &fields); err != nil {
		return nil, fmt.Errorf("解析结构化数据失败: %w", err)
	}

	// 获取合同
	var contract model.Contract
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", ocrResult.ContractID).Error; err != nil {
		return nil, err
	}

	// 应用抽取的字段到合同
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{}
		if fields.Title != "" && contract.Title == "" {
			updates["title"] = fields.Title
		}
		if fields.ContractNo != "" && contract.ContractNo == "" {
			updates["contract_no"] = fields.ContractNo
		}
		if fields.ContractType != "" && contract.ContractType == "" {
			updates["contract_type"] = fields.ContractType
		}
		if fields.TotalAmount > 0 {
			updates["total_amount"] = fields.TotalAmount
		}
		if fields.Currency != "" {
			updates["currency"] = fields.Currency
		}
		if fields.SigningLocation != "" {
			updates["signing_location"] = fields.SigningLocation
		}
		if fields.SignDate != "" {
			if t, err := parseDate(fields.SignDate); err == nil {
				updates["sign_date"] = t
			}
		}
		if fields.EffectiveDate != "" {
			if t, err := parseDate(fields.EffectiveDate); err == nil {
				updates["effective_date"] = t
			}
		}
		if fields.ExpiryDate != "" {
			if t, err := parseDate(fields.ExpiryDate); err == nil {
				updates["expiry_date"] = t
			}
		}

		if len(updates) > 0 {
			if err := tx.Model(&contract).Updates(updates).Error; err != nil {
				return err
			}
		}

		// 应用签约方
		for _, p := range fields.Parties {
			party := model.ContractParty{
				ID:         model.NewUUID(),
				ContractID: contract.ID,
				PartyRole:  p.Role,
				PartyType:  "organization",
				PartyName:  p.Name,
				TaxNo:      p.TaxNo,
				LegalRepresentative: p.LegalRep,
				Address:    p.Address,
				BankName:   p.BankName,
				BankAccount: p.BankAccount,
				SignOrder:  1,
				SignStatus: PartySignPending,
			}
			if err := tx.Create(&party).Error; err != nil {
				return err
			}
		}

		// 应用标的清单
		for i, item := range fields.Items {
			ci := model.ContractItem{
				ID:         model.NewUUID(),
				ContractID: contract.ID,
				LineNo:     i + 1,
				ItemType:   "goods",
				ItemName:   item.Name,
				SpecModel:  item.Spec,
				Unit:       item.Unit,
				Quantity:   item.Quantity,
				UnitPrice:  item.UnitPrice,
				Amount:     round2(item.Quantity * item.UnitPrice),
				TotalAmount: round2(item.Amount),
			}
			if err := tx.Create(&ci).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_OCR_APPLIED",
		AggregateType: "contract",
		AggregateID:   contract.ID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"ocr_result_id": ocrID,
			"parties_count": len(fields.Parties),
			"items_count":   len(fields.Items),
		},
	})
	s.invalidateCache(ctx)

	return s.GetDetail(ctx, contract.ID)
}

// parseDate 解析多种日期格式
func parseDate(s string) (time.Time, error) {
	formats := []string{
		"2006年01月02日",
		"2006-01-02",
		"2006/01/02",
		"2006.01.02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析日期: %s", s)
}
