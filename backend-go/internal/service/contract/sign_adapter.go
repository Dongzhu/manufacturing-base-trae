package contract

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// SignServiceAdapter 电子签署服务商适配器接口
// 依据《电子签名法》第十三条（可靠电子签名四要件），
// 抽象第三方签署服务商能力：创建签署流程、查询签署状态、下载签后文件、验证签章。
// 实现优先级: e签宝 / 法大大 / CFCA / 自建（基于 GM/T 0031-2014 + 时间戳服务器）
type SignServiceAdapter interface {
	// CreateSignFlow 创建签署流程
	// contractID: 合同ID
	// bodyHTML: 合同正文 HTML
	// parties: 签署方列表（按 sign_order 排序）
	// 返回 signFlowID（第三方签署流程ID）
	CreateSignFlow(contractID model.ID, bodyHTML string, parties []SignParty) (signFlowID string, err error)

	// GetSignStatus 查询签署状态
	// 返回签署状态和已签署方信息
	GetSignStatus(signFlowID string) (*SignFlowStatus, error)

	// DownloadSignedFile 下载签署完成后的文件
	// 返回签后 OFD/PDF 文件内容和文件类型
	DownloadSignedFile(signFlowID string) (content []byte, fileType string, err error)

	// VerifySeal 验证签章
	// 返回验证结果（证书序列号、证书主体、印章哈希、时间戳）
	VerifySeal(signFlowID string, partyID model.ID) (*SealVerifyResult, error)
}

// SignParty 签署方信息（传给签署服务商）
type SignParty struct {
	PartyID    model.ID `json:"party_id"`
	SignRole   string   `json:"sign_role"`    // buyer/seller/supplier/agent
	PartyName  string   `json:"party_name"`   // 名称
	PartyType  string   `json:"party_type"`   // organization/individual
	TaxNo      string   `json:"tax_no"`       // 统一社会信用代码
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
	SignOrder  int      `json:"sign_order"`   // 签署顺序
}

// SignFlowStatus 签署流程状态
type SignFlowStatus struct {
	FlowID       string         `json:"flow_id"`
	FlowStatus   string         `json:"flow_status"` // created/signing/completed/failed/canceled
	Parties      []SignPartyStatus `json:"parties"`
	CreatedAt    time.Time      `json:"created_at"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
}

// SignPartyStatus 签署方状态
type SignPartyStatus struct {
	PartyID    model.ID  `json:"party_id"`
	SignStatus string    `json:"sign_status"` // pending/signing/signed/rejected
	SignedAt   *time.Time `json:"signed_at,omitempty"`
}

// SealVerifyResult 签章验证结果
type SealVerifyResult struct {
	CertSerial    string     `json:"cert_serial"`     // CA 证书序列号
	CertSubject   string     `json:"cert_subject"`    // 证书主体 DN
	SealImageHash string     `json:"seal_image_hash"` // 印章图像哈希（SHA-256）
	SignedAt      time.Time  `json:"signed_at"`       // 签署时间（CA 时间戳）
	TsaToken      string     `json:"tsa_token"`       // 时间戳 TSA Token
	VerifyResult  string     `json:"verify_result"`   // 验证结果描述
	IsValid       bool       `json:"is_valid"`
}

// ===== 自建签署服务适配器（Mock 实现） =====
// 基于 GM/T 0031-2014 SM2 电子印章规范的模拟实现。
// 生产环境应替换为 e签宝/法大大/CFCA 等第三方服务对接。
// 该实现满足电子签名法第十三条四要件的模拟验证：
// 1. 专有：生成唯一 cert_serial
// 2. 控制：记录 sign_flow_id
// 3. 签名防改：计算 seal_image_hash
// 4. 内容防改：生成 tsa_token 时间戳

type SelfBuiltSignAdapter struct{}

func NewSelfBuiltSignAdapter() *SelfBuiltSignAdapter {
	return &SelfBuiltSignAdapter{}
}

func (a *SelfBuiltSignAdapter) CreateSignFlow(contractID model.ID, bodyHTML string, parties []SignParty) (string, error) {
	if len(parties) == 0 {
		return "", fmt.Errorf("签署方列表不能为空")
	}
	// 模拟生成签署流程ID
	hasher := sha256.New()
	hasher.Write([]byte(string(contractID)))
	hasher.Write([]byte(bodyHTML))
	hasher.Write([]byte(time.Now().Format(time.RFC3339Nano)))
	flowID := "SF-" + hex.EncodeToString(hasher.Sum(nil))[:24]
	return flowID, nil
}

func (a *SelfBuiltSignAdapter) GetSignStatus(signFlowID string) (*SignFlowStatus, error) {
	// 模拟实现：返回签署中状态
	now := time.Now()
	return &SignFlowStatus{
		FlowID:     signFlowID,
		FlowStatus: "signing",
		Parties:    []SignPartyStatus{},
		CreatedAt:  now,
	}, nil
}

func (a *SelfBuiltSignAdapter) DownloadSignedFile(signFlowID string) ([]byte, string, error) {
	// 模拟实现：返回合同 HTML 作为签后文件
	content := []byte(fmt.Sprintf("<!-- Signed document for flow %s -->\n<html><body>签署完成</body></html>", signFlowID))
	return content, "html", nil
}

func (a *SelfBuiltSignAdapter) VerifySeal(signFlowID string, partyID model.ID) (*SealVerifyResult, error) {
	// 模拟实现：生成证书序列号和印章哈希
	hasher := sha256.New()
	hasher.Write([]byte(string(partyID)))
	hasher.Write([]byte(signFlowID))
	sealHash := hex.EncodeToString(hasher.Sum(nil))

	certHasher := sha256.New()
	certHasher.Write([]byte(string(partyID)))
	certSerial := "SM2-" + hex.EncodeToString(certHasher.Sum(nil))[:16]

	now := time.Now()
	return &SealVerifyResult{
		CertSerial:    certSerial,
		CertSubject:   fmt.Sprintf("CN=%s,O=ManufacturingBase,C=CN", string(partyID)),
		SealImageHash: sealHash,
		SignedAt:      now,
		TsaToken:      fmt.Sprintf("TSA-%d-%s", now.Unix(), signFlowID),
		VerifyResult:  "SM2 签名验证通过，时间戳有效",
		IsValid:       true,
	}, nil
}
