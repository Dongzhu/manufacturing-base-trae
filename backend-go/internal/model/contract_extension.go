package model

import (
	"time"
)

// ContractTemplate 合同模板
type ContractTemplate struct {
	ID                ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateCode      string    `gorm:"size:50;uniqueIndex;not null" json:"template_code"`
	TemplateName      string    `gorm:"size:100;not null" json:"template_name"`
	ContractType      string    `gorm:"size:30;not null" json:"contract_type"` // purchase, sales, service, other
	TemplateContent   string    `gorm:"type:text;not null" json:"template_content"`
	TemplateVars      []byte    `gorm:"type:json" json:"template_vars"`
	ClauseLibrary     []byte    `gorm:"type:json" json:"clause_library"`
	IsActive          bool      `gorm:"default:true" json:"is_active"`
	IsDefault         bool      `gorm:"default:false" json:"is_default"`
	Version           int       `gorm:"default:1" json:"version"`
	CreatedBy         *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	LegalReviewStatus string    `gorm:"size:20;default:pending" json:"legal_review_status"` // pending, approved, rejected
	LegalReviewBy     *ID       `gorm:"type:varchar(36)" json:"legal_review_by,omitempty"`
	LegalReviewAt     *time.Time `json:"legal_review_at,omitempty"`
	Remark            string    `json:"remark"`
	// M5 扩展字段
	BodyHTML string `gorm:"type:longtext" json:"body_html,omitempty"` // 模板正文 HTML（含变量占位符）
	BodyOFD  string `gorm:"size:500" json:"body_ofd,omitempty"`       // 模板 OFD 版式文件路径
	Status   string `gorm:"size:20;not null;default:draft" json:"status"` // draft/active/deprecated
	// 关联变量
	Vars []ContractTemplateVar `gorm:"foreignKey:TemplateID" json:"vars,omitempty"`
}

func (ContractTemplate) TableName() string { return "contract_templates" }

// ContractVersion 合同版本历史
type ContractVersion struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID    ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	Contract      *Contract `gorm:"foreignKey:ContractID" json:"contract,omitempty"`
	VersionNumber int       `gorm:"not null" json:"version_number"`
	VersionContent string   `gorm:"type:text;not null" json:"version_content"`
	ChangeSummary string    `json:"change_summary"`
	ChangeType    string    `gorm:"size:20;not null" json:"change_type"` // create, edit, approve, sign
	ChangedBy     ID        `gorm:"type:varchar(36);not null" json:"changed_by"`
	ChangedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"changed_at"`
	IsCurrent     bool      `gorm:"default:false" json:"is_current"`
	Metadata      []byte    `gorm:"type:json" json:"metadata"`
}

func (ContractVersion) TableName() string { return "contract_versions" }

// ContractChangeTrack 合同修改追踪
type ContractChangeTrack struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID     ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	Contract       *Contract `gorm:"foreignKey:ContractID" json:"contract,omitempty"`
	VersionID      *ID       `gorm:"type:varchar(36)" json:"version_id,omitempty"`
	Version        *ContractVersion `gorm:"foreignKey:VersionID" json:"version,omitempty"`
	FieldName      string    `gorm:"size:100;not null" json:"field_name"`
	OldValue       string    `json:"old_value"`
	NewValue       string    `json:"new_value"`
	ChangeReason   string    `json:"change_reason"`
	ChangedBy      ID        `gorm:"type:varchar(36);not null" json:"changed_by"`
	ChangedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"changed_at"`
	ApprovalStatus string    `gorm:"size:20;default:pending" json:"approval_status"` // pending, approved, rejected
	ApprovedBy     *ID       `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
}

func (ContractChangeTrack) TableName() string { return "contract_change_tracks" }

// ContractOriginal 合同原件处理
type ContractOriginal struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID      ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	Contract        *Contract `gorm:"foreignKey:ContractID" json:"contract,omitempty"`
	OriginalFileID  *ID       `gorm:"type:varchar(36)" json:"original_file_id,omitempty"`
	OriginalFile    *DocumentFile `gorm:"foreignKey:OriginalFileID" json:"original_file,omitempty"`
	OCRStatus       string    `gorm:"size:20;default:pending" json:"ocr_status"` // pending, processing, completed, failed
	OCRResult       []byte    `gorm:"type:json" json:"ocr_result"`
	OCRConfidence   float64   `gorm:"type:decimal(5,2)" json:"ocr_confidence"`
	ScanQuality     string    `gorm:"size:20" json:"scan_quality"` // high, medium, low
	IsSigned        bool      `gorm:"default:false" json:"is_signed"`
	SignStatus      string    `gorm:"size:20" json:"sign_status"` // unsigned, partial, complete
	ArchiveStatus   string    `gorm:"size:20;default:active" json:"archive_status"` // active, archived, destroyed
	ArchiveLocation string    `gorm:"size:200" json:"archive_location"`
	RetentionPeriod int       `json:"retention_period"` // 保留期限（年）
	CreatedBy       *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	ArchivedBy      *ID       `gorm:"type:varchar(36)" json:"archived_by,omitempty"`
	ArchivedAt      *time.Time `json:"archived_at,omitempty"`
}

func (ContractOriginal) TableName() string { return "contract_originals" }

// ContractClauseLibrary 合同条款库
type ContractClauseLibrary struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ClauseCode    string    `gorm:"size:50;uniqueIndex;not null" json:"clause_code"`
	ClauseName    string    `gorm:"size:100;not null" json:"clause_name"`
	ClauseCategory string   `gorm:"size:50;not null" json:"clause_category"` // payment, delivery, quality, liability, termination
	ClauseContent string    `gorm:"type:text;not null" json:"clause_content"`
	ClauseVars    []byte    `gorm:"type:json" json:"clause_vars"`
	IsMandatory   bool      `gorm:"default:false" json:"is_mandatory"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	LegalApproved bool      `gorm:"default:false" json:"legal_approved"`
	ApprovedBy    *ID       `gorm:"type:varchar(36)" json:"approved_by,omitempty"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	CreatedBy     *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	UsageCount    int       `gorm:"default:0" json:"usage_count"`
}

func (ContractClauseLibrary) TableName() string { return "contract_clause_library" }

// ContractApprovalFlow 合同审批流程
type ContractApprovalFlow struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID   ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	Contract     *Contract `gorm:"foreignKey:ContractID" json:"contract,omitempty"`
	FlowType     string    `gorm:"size:30;not null" json:"flow_type"` // internal, external, legal
	CurrentStep  int       `gorm:"default:1" json:"current_step"`
	TotalSteps   int       `gorm:"not null" json:"total_steps"`
	FlowStatus   string    `gorm:"size:20;default:pending" json:"flow_status"` // pending, processing, completed, rejected
	FlowConfig   []byte    `gorm:"type:json" json:"flow_config"`
	CreatedBy    *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

func (ContractApprovalFlow) TableName() string { return "contract_approval_flows" }

// ContractApprovalStep 合同审批步骤
type ContractApprovalStep struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	FlowID         ID        `gorm:"type:varchar(36);not null" json:"flow_id"`
	Flow           *ContractApprovalFlow `gorm:"foreignKey:FlowID" json:"flow,omitempty"`
	StepNumber     int       `gorm:"not null" json:"step_number"`
	StepName       string    `gorm:"size:100;not null" json:"step_name"`
	ApproverType   string    `gorm:"size:30;not null" json:"approver_type"` // user, role, department
	ApproverID     *ID       `gorm:"type:varchar(36)" json:"approver_id,omitempty"`
	ApprovalAction string    `gorm:"size:20" json:"approval_action"` // approve, reject, delegate
	ApprovalComment string   `json:"approval_comment"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	IsRequired     bool      `gorm:"default:true" json:"is_required"`
	Deadline       *time.Time `json:"deadline,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func (ContractApprovalStep) TableName() string { return "contract_approval_steps" }

// ContractRelatedDocument 合同关联文档
type ContractRelatedDocument struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID     ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	Contract       *Contract `gorm:"foreignKey:ContractID" json:"contract,omitempty"`
	DocumentType   string    `gorm:"size:30;not null" json:"document_type"` // attachment, reference, supplementary
	DocumentFileID *ID       `gorm:"type:varchar(36)" json:"document_file_id,omitempty"`
	DocumentFile   *DocumentFile `gorm:"foreignKey:DocumentFileID" json:"document_file,omitempty"`
	DocumentName   string    `gorm:"size:200" json:"document_name"`
	DocumentDesc   string    `json:"document_desc"`
	IsRequired     bool      `gorm:"default:false" json:"is_required"`
	UploadBy       *ID       `gorm:"type:varchar(36)" json:"upload_by,omitempty"`
	UploadAt       time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"upload_at"`
}

func (ContractRelatedDocument) TableName() string { return "contract_related_documents" }

// ===== M5: 合同模板变量字典 =====

// ContractTemplateVar 合同模板变量字典
// 三类变量: system.xxx（系统变量）/ entity.xxx（实体变量）/ custom.xxx（自定义变量）
type ContractTemplateVar struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	TemplateID  ID        `gorm:"type:varchar(36);not null" json:"template_id"`
	VarKey      string    `gorm:"size:100;not null" json:"var_key"`       // 如 system.company.name
	VarLabel    string    `gorm:"size:100;not null" json:"var_label"`     // 变量显示名
	VarType     string    `gorm:"size:20;not null;default:string" json:"var_type"` // string/number/date/select/text
	VarOptions  []byte    `gorm:"type:json" json:"var_options,omitempty"`  // select 类型的选项
	DefaultValue string   `json:"default_value,omitempty"`
	Required    bool      `gorm:"not null;default:false" json:"required"`
	VarGroup    string    `gorm:"size:30;not null;default:other" json:"var_group"` // 主体/标的/价款/履约/违约/争议/其他
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ContractTemplateVar) TableName() string { return "contract_template_vars" }

// ===== M5: 合同签约方（多方签约） =====

// ContractParty 合同签约方
// 依据《民法典》第四百七十条，合同应包含当事人名称/住所、标的、数量、质量、价款、履行期限/地点/方式、
// 违约责任、争议解决方法。
type ContractParty struct {
	ID                 ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID         ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	PartyRole          string    `gorm:"size:30;not null" json:"party_role"`           // buyer/seller/supplier/buyer_agent/seller_agent/third_party
	PartyType          string    `gorm:"size:20;not null;default:organization" json:"party_type"` // organization/individual
	PartyName          string    `gorm:"size:200;not null" json:"party_name"`
	TaxNo              string    `gorm:"size:30" json:"tax_no,omitempty"`              // 统一社会信用代码/身份证号
	LegalRepresentative string   `gorm:"size:50" json:"legal_representative,omitempty"` // 法定代表人
	Agent              string    `gorm:"size:50" json:"agent,omitempty"`               // 授权代理人
	AgentID            *ID       `gorm:"type:varchar(36)" json:"agent_id,omitempty"`
	ContactPhone       string    `gorm:"size:30" json:"contact_phone,omitempty"`
	ContactEmail       string    `gorm:"size:100" json:"contact_email,omitempty"`
	BankName           string    `gorm:"size:100" json:"bank_name,omitempty"`
	BankAccount        string    `gorm:"size:50" json:"bank_account,omitempty"`
	Address            string    `gorm:"size:300" json:"address,omitempty"`
	SignOrder          int       `gorm:"not null;default:1" json:"sign_order"`
	SignStatus         string    `gorm:"size:20;not null;default:pending" json:"sign_status"` // pending/signing/signed/rejected
	SignedAt           *time.Time `json:"signed_at,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (ContractParty) TableName() string { return "contract_parties" }

// ===== M5: 合同标的清单 =====

// ContractItem 合同标的清单
type ContractItem struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID  ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	LineNo      int       `gorm:"not null;default:1" json:"line_no"`
	ItemType    string    `gorm:"size:20;not null;default:goods" json:"item_type"` // goods/service/workload/labor/device
	ItemName    string    `gorm:"size:200;not null" json:"item_name"`
	SpecModel   string    `gorm:"size:200" json:"spec_model,omitempty"`
	Unit        string    `gorm:"size:20" json:"unit,omitempty"`
	Quantity    float64   `gorm:"type:decimal(15,4);not null;default:0" json:"quantity"`
	UnitPrice   float64   `gorm:"type:decimal(15,4);not null;default:0" json:"unit_price"`
	Amount      float64   `gorm:"type:decimal(15,2);not null;default:0" json:"amount"`
	TaxRate     float64   `gorm:"type:decimal(5,4);not null;default:0" json:"tax_rate"`
	TaxAmount   float64   `gorm:"type:decimal(15,2);not null;default:0" json:"tax_amount"`
	TotalAmount float64   `gorm:"type:decimal(15,2);not null;default:0" json:"total_amount"`
	Remark      string    `json:"remark,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ContractItem) TableName() string { return "contract_items" }

// ===== M5: 合同签署记录（电子签名合规） =====

// ContractSignature 合同签署记录
// 依据《电子签名法》第十三条（可靠电子签名四要件）：
// 1. 专有（cert_serial 证书序列号唯一标识签署人）
// 2. 控制（sign_service 第三方签署服务商验证签署人身份）
// 3. 签名防改（seal_image_hash 印章图像哈希 + SM2 数字签名）
// 4. 内容防改（tsa_token 时间戳 + signed_at CA 时间戳）
type ContractSignature struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID    ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	PartyID       *ID       `gorm:"type:varchar(36)" json:"party_id,omitempty"`
	SignRole      string    `gorm:"size:30;not null" json:"sign_role"`             // buyer/seller/supplier/agent
	SignMethod    string    `gorm:"size:30;not null;default:electronic_reliable" json:"sign_method"` // electronic_reliable/electronic_simple/paper
	SignService   string    `gorm:"size:50" json:"sign_service,omitempty"`         // esign/fadada/cfca/self_built
	SignFlowID    string    `gorm:"size:100" json:"sign_flow_id,omitempty"`        // 第三方签署流程ID
	CertSerial    string    `gorm:"size:100" json:"cert_serial,omitempty"`         // CA 证书序列号
	CertSubject   string    `gorm:"size:300" json:"cert_subject,omitempty"`        // 证书主体 DN
	SignImageURL  string    `gorm:"size:500" json:"sign_image_url,omitempty"`      // 签章图片URL
	SealImageHash string    `gorm:"size:64" json:"seal_image_hash,omitempty"`      // 印章图像哈希（SHA-256）
	SignedAt      *time.Time `json:"signed_at,omitempty"`                          // 签署时间（CA 时间戳）
	TsaToken      string    `json:"tsa_token,omitempty"`                           // 时间戳 TSA Token
	VerifyStatus  string    `gorm:"size:20;not null;default:pending" json:"verify_status"` // pending/verified/invalid/revoked
	VerifyAt      *time.Time `json:"verify_at,omitempty"`
	VerifyResult  string    `json:"verify_result,omitempty"`
	SignOrder     int       `gorm:"not null;default:1" json:"sign_order"`
	SignStatus    string    `gorm:"size:20;not null;default:pending" json:"sign_status"` // pending/signing/signed/failed
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (ContractSignature) TableName() string { return "contract_signatures" }

// ===== M6: 合同 OCR 结构化结果 =====

// ContractOCRResult 合同 OCR 结构化结果
// 依据 GB/T 18894-2016 电子文件归档管理，纸质合同扫描件需 OCR 识别并结构化抽取关键字段
type ContractOCRResult struct {
	ID             ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID     ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	OriginalID     *ID       `gorm:"type:varchar(36)" json:"original_id,omitempty"`
	FileURL        string    `gorm:"size:500" json:"file_url,omitempty"`
	FileHash       string    `gorm:"size:64" json:"file_hash,omitempty"`
	OCRSource      string    `gorm:"size:30;not null;default:python" json:"ocr_source"` // python/tencent/aliyun/baidu
	RawText        string    `gorm:"type:longtext" json:"raw_text,omitempty"`
	StructuredData []byte    `gorm:"type:json" json:"structured_data,omitempty"`
	Confidence     float64   `gorm:"type:decimal(5,2);not null;default:0" json:"confidence"`
	OCRStatus      string    `gorm:"size:20;not null;default:pending" json:"ocr_status"` // pending/processing/completed/failed
	ErrorMessage   string    `json:"error_message,omitempty"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
	CreatedBy      *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ContractOCRResult) TableName() string { return "contract_ocr_results" }

// ===== M7: 合同归档 + 电子档案 =====

// ContractArchive 合同归档元数据
// 依据 GB/T 18894-2016《电子文件归档与电子档案管理规范》
// 四性: 真实性(authenticity)/完整性(integrity)/可用性(usability)/安全性(security)
type ContractArchive struct {
	ID                 ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ContractID         ID        `gorm:"type:varchar(36);not null" json:"contract_id"`
	ArchiveNo          string    `gorm:"size:50;uniqueIndex;not null" json:"archive_no"`           // 档号
	FondCode           string    `gorm:"size:30;not null" json:"fond_code"`                        // 全宗号
	CategoryCode       string    `gorm:"size:30;not null" json:"category_code"`                    // 分类号
	Year               int       `gorm:"not null" json:"year"`                                      // 归档年度
	SequenceNo         int       `gorm:"not null" json:"sequence_no"`                               // 件号
	ArchiveFormat      string    `gorm:"size:20;not null;default:ofd" json:"archive_format"`       // ofd/pdf/xml
	ArchiveFileURL     string    `gorm:"size:500" json:"archive_file_url,omitempty"`
	IntegrityHash      string    `gorm:"size:64;not null" json:"integrity_hash"`                    // 完整性哈希 SHA-256
	RetentionPeriod    int       `gorm:"not null;default:10" json:"retention_period"`               // 保管期限（年）
	RetentionUntil     *time.Time `json:"retention_until,omitempty"`
	ArchiveStatus      string    `gorm:"size:20;not null;default:archived" json:"archive_status"`   // archived/destroyed/transferred
	// 四性检测
	AuthenticityVerified bool      `gorm:"not null;default:false" json:"authenticity_verified"`
	IntegrityVerified    bool      `gorm:"not null;default:false" json:"integrity_verified"`
	UsabilityVerified    bool      `gorm:"not null;default:false" json:"usability_verified"`
	SecurityVerified     bool      `gorm:"not null;default:false" json:"security_verified"`
	VerifyAt             *time.Time `json:"verify_at,omitempty"`
	VerifyResult         string    `json:"verify_result,omitempty"`
	// 元数据
	ArchiveMetadata    []byte    `gorm:"type:json" json:"archive_metadata,omitempty"`
	// SM2 数字签名（长期保存包签名 GB/T 39786-2021）
	SignatureValue     string    `json:"signature_value,omitempty"`
	SignatureCert      string    `gorm:"size:300" json:"signature_cert,omitempty"`
	SignedAt           *time.Time `json:"signed_at,omitempty"`
	ArchivedBy         *ID       `gorm:"type:varchar(36)" json:"archived_by,omitempty"`
	ArchivedAt         time.Time `json:"archived_at"`
	DestroyedBy        *ID       `gorm:"type:varchar(36)" json:"destroyed_by,omitempty"`
	DestroyedAt        *time.Time `json:"destroyed_at,omitempty"`
	DestroyReason      string    `json:"destroy_reason,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	// 关联
	Files              []ContractArchiveFile `gorm:"foreignKey:ArchiveID" json:"files,omitempty"`
}

func (ContractArchive) TableName() string { return "contract_archives" }

// ContractArchiveFile 合同归档附件（归档包内文件清单）
type ContractArchiveFile struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ArchiveID   ID        `gorm:"type:varchar(36);not null" json:"archive_id"`
	FileName    string    `gorm:"size:200;not null" json:"file_name"`
	FileType    string    `gorm:"size:30;not null" json:"file_type"` // main_body/attachment/signature/seal/ocr_result
	FileURL     string    `gorm:"size:500;not null" json:"file_url"`
	FileHash    string    `gorm:"size:64;not null" json:"file_hash"`
	FileSize    int64     `gorm:"not null;default:0" json:"file_size"`
	FileFormat  string    `gorm:"size:20;not null" json:"file_format"` // ofd/pdf/xml/html/png
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ContractArchiveFile) TableName() string { return "contract_archive_files" }