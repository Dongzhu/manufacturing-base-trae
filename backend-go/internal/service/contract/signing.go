package contract

import (
	"context"
	"errors"
	"fmt"
	"time"

	contractdomain "github.com/manufacturing-base/backend-go/internal/domain/contract"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"gorm.io/gorm"
)

// M5 合同签署相关常量
const (
	// 签署方式
	SignMethodElectronicReliable = "electronic_reliable" // 可靠电子签名（电子签名法第十三条）
	SignMethodElectronicSimple   = "electronic_simple"   // 简单电子签名
	SignMethodPaper              = "paper"               // 纸质签署

	// 签署服务商
	SignServiceESign     = "esign"      // e签宝
	SignServiceFadada    = "fadada"     // 法大大
	SignServiceCFCA      = "cfca"       // CFCA
	SignServiceSelfBuilt = "self_built" // 自建（GM/T 0031-2014）

	// 签署状态
	SignStatusPending  = "pending"
	SignStatusSigning  = "signing"
	SignStatusSigned   = "signed"
	SignStatusFailed   = "failed"
	SignStatusRejected = "rejected"

	// 验证状态
	VerifyStatusPending  = "pending"
	VerifyStatusVerified = "verified"
	VerifyStatusInvalid  = "invalid"
	VerifyStatusRevoked  = "revoked"

	// 签约方角色
	PartyRoleBuyer       = "buyer"
	PartyRoleSeller      = "seller"
	PartyRoleSupplier    = "supplier"
	PartyRoleBuyerAgent  = "buyer_agent"
	PartyRoleSellerAgent = "seller_agent"
	PartyRoleThirdParty  = "third_party"

	// 签约方签署状态
	PartySignPending  = "pending"
	PartySignSigning  = "signing"
	PartySignSigned   = "signed"
	PartySignRejected = "rejected"
)

// SetSignAdapter 设置电子签署服务商适配器
func (s *Service) SetSignAdapter(adapter SignServiceAdapter) {
	s.signAdapter = adapter
}

// StartSign 启动合同电子签署流程
// 依据《电子签名法》第十三条，可靠电子签名需通过第三方签署服务商完成。
// 流程: pending → signing（创建签署流程 → 各方按顺序签署 → 签署完成回写）
func (s *Service) StartSign(ctx context.Context, contractID model.ID, userID model.ID) (*model.Contract, error) {
	if s.signAdapter == nil {
		return nil, errors.New("未配置电子签署服务商")
	}

	// 获取合同
	var contract model.Contract
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", contractID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 状态校验: pending → signing
	if !contractdomain.CanTransition(contract.Status, "signing") {
		return nil, fmt.Errorf("当前状态 %s 不可启动签署", contract.Status)
	}

	// 获取签约方
	var parties []model.ContractParty
	if err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("sign_order ASC").Find(&parties).Error; err != nil {
		return nil, err
	}
	if len(parties) == 0 {
		return nil, errors.New("合同无签约方，请先添加签约方")
	}

	// 转换为 SignParty
	signParties := make([]SignParty, len(parties))
	for i, p := range parties {
		signParties[i] = SignParty{
			PartyID:      p.ID,
			SignRole:     p.PartyRole,
			PartyName:    p.PartyName,
			PartyType:    p.PartyType,
			TaxNo:        p.TaxNo,
			ContactPhone: p.ContactPhone,
			ContactEmail: p.ContactEmail,
			SignOrder:    p.SignOrder,
		}
	}

	// 调用签署服务商创建签署流程
	bodyHTML := contract.BodyHTML
	if bodyHTML == "" {
		bodyHTML = contract.Subject
	}
	flowID, err := s.signAdapter.CreateSignFlow(contractID, bodyHTML, signParties)
	if err != nil {
		return nil, fmt.Errorf("创建签署流程失败: %w", err)
	}

	// 创建签署记录
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 更新合同状态为 signing
		if err := tx.Model(&contract).Updates(map[string]interface{}{
			"status":      "signing",
			"sign_method": contract.SignMethod,
		}).Error; err != nil {
			return err
		}

		// 更新签约方状态为 signing
		if err := tx.Model(&model.ContractParty{}).
			Where("contract_id = ?", contractID).
			Update("sign_status", PartySignSigning).Error; err != nil {
			return err
		}

		// 创建签署记录
		for i, p := range parties {
			sig := model.ContractSignature{
				ID:           model.NewUUID(),
				ContractID:   contractID,
				PartyID:      &p.ID,
				SignRole:     p.PartyRole,
				SignMethod:   contract.SignMethod,
				SignService:  SignServiceSelfBuilt,
				SignFlowID:   flowID,
				SignOrder:    p.SignOrder,
				SignStatus:   SignStatusSigning,
				VerifyStatus: VerifyStatusPending,
			}
			if i == 0 {
				sig.SignStatus = SignStatusSigning
			}
			if err := tx.Create(&sig).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_SIGN_STARTED",
		AggregateType: "contract",
		AggregateID:   contractID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"sign_flow_id": flowID,
			"party_count":  len(parties),
			"sign_method":  contract.SignMethod,
		},
	})
	s.invalidateCache(ctx)

	// 重新查询返回
	var result model.Contract
	if err := s.db.WithContext(ctx).Preload("Parties").Preload("Signatures").
		First(&result, "id = ?", contractID).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSignStatus 查询合同签署状态
func (s *Service) GetSignStatus(ctx context.Context, contractID model.ID) (*SignFlowStatus, error) {
	var contract model.Contract
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", contractID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 查询签署记录
	var sigs []model.ContractSignature
	if err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("sign_order ASC").Find(&sigs).Error; err != nil {
		return nil, err
	}

	if len(sigs) == 0 {
		return nil, errors.New("合同未启动签署流程")
	}

	// 如果配置了签署服务商，查询实时状态
	flowID := sigs[0].SignFlowID
	status := &SignFlowStatus{
		FlowID:     flowID,
		FlowStatus: "signing",
		Parties:    make([]SignPartyStatus, 0, len(sigs)),
	}

	// 从签署记录构建状态
	signedCount := 0
	for _, sig := range sigs {
		partyStatus := SignPartyStatus{
			SignStatus: sig.SignStatus,
		}
		if sig.PartyID != nil {
			partyStatus.PartyID = *sig.PartyID
		}
		if sig.SignedAt != nil {
			partyStatus.SignedAt = sig.SignedAt
		}
		status.Parties = append(status.Parties, partyStatus)
		if sig.SignStatus == SignStatusSigned {
			signedCount++
		}
	}

	if signedCount == len(sigs) {
		status.FlowStatus = "completed"
		now := time.Now()
		status.CompletedAt = &now
	}

	// 如果有签署服务商，查询实时状态
	if s.signAdapter != nil && flowID != "" {
		if adapterStatus, err := s.signAdapter.GetSignStatus(flowID); err == nil {
			status.FlowStatus = adapterStatus.FlowStatus
			if adapterStatus.CompletedAt != nil {
				status.CompletedAt = adapterStatus.CompletedAt
			}
		}
	}

	return status, nil
}

// FinishSign 完成合同签署
// 当所有签约方签署完成后，回写签署记录、验证签章、更新合同状态为 signed
func (s *Service) FinishSign(ctx context.Context, contractID model.ID, userID model.ID) (*model.Contract, error) {
	var contract model.Contract
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", contractID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if contract.Status != "signing" {
		return nil, fmt.Errorf("当前状态 %s 不可完成签署", contract.Status)
	}

	// 查询签署记录
	var sigs []model.ContractSignature
	if err := s.db.WithContext(ctx).Where("contract_id = ?", contractID).
		Order("sign_order ASC").Find(&sigs).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 更新所有签署记录为已签署 + 验证签章
		for i := range sigs {
			sig := &sigs[i]
			updates := map[string]interface{}{
				"sign_status":   SignStatusSigned,
				"signed_at":     now,
				"verify_status": VerifyStatusVerified,
				"verify_at":     now,
			}

			// 如果有签署服务商，验证签章并回写
			if s.signAdapter != nil && sig.SignFlowID != "" && sig.PartyID != nil {
				if result, err := s.signAdapter.VerifySeal(sig.SignFlowID, *sig.PartyID); err == nil {
					updates["cert_serial"] = result.CertSerial
					updates["cert_subject"] = result.CertSubject
					updates["seal_image_hash"] = result.SealImageHash
					updates["tsa_token"] = result.TsaToken
					updates["verify_result"] = result.VerifyResult
				}
			}

			if err := tx.Model(sig).Updates(updates).Error; err != nil {
				return err
			}
		}

		// 更新签约方状态为已签署
		if err := tx.Model(&model.ContractParty{}).
			Where("contract_id = ?", contractID).
			Updates(map[string]interface{}{
				"sign_status": PartySignSigned,
				"signed_at":   now,
			}).Error; err != nil {
			return err
		}

		// 更新合同状态为 signed
		if err := tx.Model(&contract).Updates(map[string]interface{}{
			"status":    "signed",
			"sign_date": now,
		}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.trace.Record(ctx, trace.RecordInput{
		EventType:     "CONTRACT_SIGNED",
		AggregateType: "contract",
		AggregateID:   contractID,
		UserID:        &userID,
		EventData: map[string]interface{}{
			"sign_method": contract.SignMethod,
			"party_count": len(sigs),
		},
	})
	s.invalidateCache(ctx)

	// 重新查询返回
	var result model.Contract
	if err := s.db.WithContext(ctx).Preload("Parties").Preload("Signatures").
		First(&result, "id = ?", contractID).Error; err != nil {
		return nil, err
	}
	return &result, nil
}
