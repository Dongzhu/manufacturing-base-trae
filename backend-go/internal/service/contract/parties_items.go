package contract

import (
	"context"
	"errors"
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

// ===== M5: 合同签约方（多方签约） CRUD =====

// PartyInput 签约方输入
type PartyInput struct {
	PartyRole           string  `json:"party_role"`
	PartyType           string  `json:"party_type"`
	PartyName           string  `json:"party_name"`
	TaxNo               string  `json:"tax_no"`
	LegalRepresentative string  `json:"legal_representative"`
	Agent               string  `json:"agent"`
	AgentID             *model.ID `json:"agent_id"`
	ContactPhone        string  `json:"contact_phone"`
	ContactEmail        string  `json:"contact_email"`
	BankName            string  `json:"bank_name"`
	BankAccount         string  `json:"bank_account"`
	Address             string  `json:"address"`
	SignOrder           int     `json:"sign_order"`
}

// ListParties 列出合同签约方
func (s *Service) ListParties(ctx context.Context, contractID model.ID) ([]model.ContractParty, error) {
	var parties []model.ContractParty
	err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("sign_order ASC").Find(&parties).Error
	return parties, err
}

// AddParty 添加合同签约方
func (s *Service) AddParty(ctx context.Context, contractID model.ID, in PartyInput) (*model.ContractParty, error) {
	if in.PartyName == "" {
		return nil, errors.New("签约方名称不能为空")
	}
	if in.PartyRole == "" {
		return nil, errors.New("签约方角色不能为空")
	}
	if in.PartyType == "" {
		in.PartyType = "organization"
	}
	if in.SignOrder <= 0 {
		in.SignOrder = 1
	}

	party := model.ContractParty{
		ID:                  model.NewUUID(),
		ContractID:          contractID,
		PartyRole:           in.PartyRole,
		PartyType:           in.PartyType,
		PartyName:           in.PartyName,
		TaxNo:               in.TaxNo,
		LegalRepresentative: in.LegalRepresentative,
		Agent:               in.Agent,
		AgentID:             in.AgentID,
		ContactPhone:        in.ContactPhone,
		ContactEmail:        in.ContactEmail,
		BankName:            in.BankName,
		BankAccount:         in.BankAccount,
		Address:             in.Address,
		SignOrder:           in.SignOrder,
		SignStatus:          PartySignPending,
	}

	if err := s.db.WithContext(ctx).Create(&party).Error; err != nil {
		return nil, err
	}
	return &party, nil
}

// UpdateParty 更新合同签约方
func (s *Service) UpdateParty(ctx context.Context, contractID, partyID model.ID, in PartyInput) (*model.ContractParty, error) {
	var party model.ContractParty
	err := s.db.WithContext(ctx).Where("id = ? AND contract_id = ?", partyID, contractID).First(&party).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	updates := map[string]interface{}{
		"party_role":            in.PartyRole,
		"party_type":            in.PartyType,
		"party_name":            in.PartyName,
		"tax_no":                in.TaxNo,
		"legal_representative":  in.LegalRepresentative,
		"agent":                 in.Agent,
		"contact_phone":         in.ContactPhone,
		"contact_email":         in.ContactEmail,
		"bank_name":             in.BankName,
		"bank_account":          in.BankAccount,
		"address":               in.Address,
		"sign_order":            in.SignOrder,
	}
	if err := s.db.WithContext(ctx).Model(&party).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &party, nil
}

// DeleteParty 删除合同签约方
func (s *Service) DeleteParty(ctx context.Context, contractID, partyID model.ID) error {
	result := s.db.WithContext(ctx).Where("id = ? AND contract_id = ?", partyID, contractID).
		Delete(&model.ContractParty{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ===== M5: 合同标的清单 CRUD =====

// ItemInput 标的行输入
type ItemInput struct {
	ItemType  string  `json:"item_type"`
	ItemName  string  `json:"item_name"`
	SpecModel string  `json:"spec_model"`
	Unit      string  `json:"unit"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	TaxRate   float64 `json:"tax_rate"`
	Remark    string  `json:"remark"`
}

// ListItems 列出合同标的清单
func (s *Service) ListItems(ctx context.Context, contractID model.ID) ([]model.ContractItem, error) {
	var items []model.ContractItem
	err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("line_no ASC").Find(&items).Error
	return items, err
}

// AddItem 添加合同标的行
func (s *Service) AddItem(ctx context.Context, contractID model.ID, in ItemInput) (*model.ContractItem, error) {
	if in.ItemName == "" {
		return nil, errors.New("标的名称不能为空")
	}
	if in.ItemType == "" {
		in.ItemType = "goods"
	}

	// 计算行金额
	amount := round2(in.Quantity * in.UnitPrice)
	taxAmount := round2(amount * in.TaxRate)
	totalAmount := round2(amount + taxAmount)

	// 获取下一个行号
	var maxLineNo int
	s.db.WithContext(ctx).Model(&model.ContractItem{}).
		Where("contract_id = ?", contractID).
		Select("COALESCE(MAX(line_no), 0)").Scan(&maxLineNo)

	item := model.ContractItem{
		ID:          model.NewUUID(),
		ContractID:  contractID,
		LineNo:      maxLineNo + 1,
		ItemType:    in.ItemType,
		ItemName:    in.ItemName,
		SpecModel:   in.SpecModel,
		Unit:        in.Unit,
		Quantity:    in.Quantity,
		UnitPrice:   in.UnitPrice,
		Amount:      amount,
		TaxRate:     in.TaxRate,
		TaxAmount:   taxAmount,
		TotalAmount: totalAmount,
		Remark:      in.Remark,
	}

	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}

	// 重新计算合同总金额
	s.recalcContractAmount(ctx, contractID)
	return &item, nil
}

// UpdateItem 更新合同标的行
func (s *Service) UpdateItem(ctx context.Context, contractID, itemID model.ID, in ItemInput) (*model.ContractItem, error) {
	var item model.ContractItem
	err := s.db.WithContext(ctx).Where("id = ? AND contract_id = ?", itemID, contractID).First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	amount := round2(in.Quantity * in.UnitPrice)
	taxAmount := round2(amount * in.TaxRate)
	totalAmount := round2(amount + taxAmount)

	updates := map[string]interface{}{
		"item_type":    in.ItemType,
		"item_name":    in.ItemName,
		"spec_model":   in.SpecModel,
		"unit":         in.Unit,
		"quantity":     in.Quantity,
		"unit_price":   in.UnitPrice,
		"amount":       amount,
		"tax_rate":     in.TaxRate,
		"tax_amount":   taxAmount,
		"total_amount": totalAmount,
		"remark":       in.Remark,
	}
	if err := s.db.WithContext(ctx).Model(&item).Updates(updates).Error; err != nil {
		return nil, err
	}

	s.recalcContractAmount(ctx, contractID)
	return &item, nil
}

// DeleteItem 删除合同标的行
func (s *Service) DeleteItem(ctx context.Context, contractID, itemID model.ID) error {
	result := s.db.WithContext(ctx).Where("id = ? AND contract_id = ?", itemID, contractID).
		Delete(&model.ContractItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	s.recalcContractAmount(ctx, contractID)
	return nil
}

// recalcContractAmount 重新计算合同总金额
func (s *Service) recalcContractAmount(ctx context.Context, contractID model.ID) {
	var total float64
	s.db.WithContext(ctx).Model(&model.ContractItem{}).
		Where("contract_id = ?", contractID).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&total)
	s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("id = ?", contractID).
		Update("total_amount", round2(total))
}

// round2 保留两位小数
func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

// ===== M5: 合同正文编辑 =====

// UpdateBody 更新合同正文 HTML
func (s *Service) UpdateBody(ctx context.Context, contractID model.ID, bodyHTML string, subject string) (*model.Contract, error) {
	updates := map[string]interface{}{
		"body_html": bodyHTML,
	}
	if subject != "" {
		updates["subject"] = subject
	}
	if err := s.db.WithContext(ctx).Model(&model.Contract{}).
		Where("id = ?", contractID).Updates(updates).Error; err != nil {
		return nil, err
	}

	var contract model.Contract
	if err := s.db.WithContext(ctx).Preload("Parties").Preload("Items").
		First(&contract, "id = ?", contractID).Error; err != nil {
		return nil, err
	}
	return &contract, nil
}

// GetDetail 获取合同详情（含签约方、标的、签署记录）
func (s *Service) GetDetail(ctx context.Context, contractID model.ID) (*model.Contract, error) {
	var contract model.Contract
	err := s.db.WithContext(ctx).
		Preload("Parties").
		Preload("Items").
		Preload("Signatures").
		First(&contract, "id = ?", contractID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &contract, nil
}

// ListSignatures 列出合同签署记录
func (s *Service) ListSignatures(ctx context.Context, contractID model.ID) ([]model.ContractSignature, error) {
	var sigs []model.ContractSignature
	err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("sign_order ASC").Find(&sigs).Error
	if err != nil {
		return nil, fmt.Errorf("查询签署记录失败: %w", err)
	}
	return sigs, err
}
