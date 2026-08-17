package model

import (
	"time"
)

type Customer struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	Code         string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"size:200;not null" json:"name"`
	ContactName  string    `gorm:"size:100" json:"contact_name"`
	ContactPhone string    `gorm:"size:50" json:"contact_phone"`
	ContactEmail string    `gorm:"size:100" json:"contact_email"`
	Address      string    `json:"address"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Customer) TableName() string { return "customers" }

type SalesOrder struct {
	ID            ID               `gorm:"type:varchar(36);primaryKey" json:"id"`
	SalesOrderNo  string           `gorm:"column:sales_order_no;size:50;uniqueIndex;not null" json:"order_no"`
	CustomerID    ID               `gorm:"type:varchar(36);not null" json:"customer_id"`
	Customer      *Customer        `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	ProjectID     *ID              `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID       *ID              `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CorrelationID ID               `gorm:"type:varchar(36);not null" json:"correlation_id"`
	Status        string           `gorm:"size:20;not null;default:draft" json:"status"`
	TotalAmount   float64          `gorm:"type:decimal(15,2);default:0" json:"total_amount"`
	Currency      string           `gorm:"size:3;default:CNY" json:"currency"`
	Remark        string           `json:"remark"`
	Items         []SalesOrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	CreatedBy     *ID              `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

func (SalesOrder) TableName() string { return "sales_orders" }

type SalesOrderItem struct {
	ID        ID       `gorm:"type:varchar(36);primaryKey" json:"id"`
	OrderID   ID       `gorm:"type:varchar(36);not null" json:"order_id"`
	ProductID ID       `gorm:"type:varchar(36);not null" json:"product_id"`
	Product   *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity  int      `gorm:"not null" json:"quantity"`
	UnitPrice float64  `gorm:"type:decimal(15,2);not null" json:"unit_price"`
	Amount    float64  `gorm:"type:decimal(15,2);not null" json:"amount"`
}

func (SalesOrderItem) TableName() string { return "sales_order_items" }

type Shipment struct {
	ID               ID                `gorm:"type:varchar(36);primaryKey" json:"id"`
	ShipmentNo       string            `gorm:"size:50;uniqueIndex;not null" json:"shipment_no"`
	SalesOrderID     *ID               `gorm:"type:varchar(36)" json:"sales_order_id"`
	SalesOrder       *SalesOrder       `gorm:"foreignKey:SalesOrderID" json:"sales_order,omitempty"`
	CorrelationID    ID                `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ProjectID        *ID               `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	ProjectName      string            `gorm:"-" json:"project_name,omitempty"`
	BatchID          *ID               `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	Carrier          string            `gorm:"size:100" json:"carrier"`
	TrackingNo       string            `gorm:"size:100" json:"tracking_no"`
	Status           string            `gorm:"size:20;not null;default:created" json:"status"`
	ShippingDate     *time.Time        `json:"shipping_date"`
	EstimatedArrival *time.Time        `json:"estimated_arrival"`
	ActualArrival    *time.Time        `json:"actual_arrival"`
	DeliveryProofURL string            `json:"delivery_proof_url"`
	Remark           string            `gorm:"type:text" json:"remark,omitempty"`
	Tracks           []ShipmentTrack   `gorm:"foreignKey:ShipmentID" json:"tracks,omitempty"`
	Receipts         []DeliveryReceipt `gorm:"foreignKey:ShipmentID" json:"receipts,omitempty"`
	CreatedBy        *ID               `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

func (Shipment) TableName() string { return "shipments" }

type ShipmentTrack struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ShipmentID  ID        `gorm:"type:varchar(36);not null" json:"shipment_id"`
	Status      string    `gorm:"size:50;not null" json:"status"`
	Location    string    `gorm:"size:200" json:"location"`
	Description string    `json:"description"`
	TrackedAt   time.Time `json:"tracked_at"`
}

func (ShipmentTrack) TableName() string { return "shipment_tracks" }

type DeliveryConfirmation struct {
	ID         ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ShipmentID ID        `gorm:"type:varchar(36);not null" json:"shipment_id"`
	SignerName string    `gorm:"size:100" json:"signer_name"`
	SignedAt   time.Time `json:"signed_at"`
	Remark     string    `json:"remark"`
	CreatedAt  time.Time `json:"created_at"`
}

func (DeliveryConfirmation) TableName() string { return "delivery_confirmations" }

// DeliveryReceipt 签收回单。用于承接制造交付中的 POD（Proof of Delivery）闭环：
// 发货单送达 -> 客户签收/异常签收 -> 形成回单 -> 触发安装/验收/开票后续节点。
type DeliveryReceipt struct {
	ID                ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ReceiptNo         string    `gorm:"size:50;uniqueIndex;not null" json:"receipt_no"`
	ShipmentID        ID        `gorm:"type:varchar(36);not null" json:"shipment_id"`
	Shipment          *Shipment `gorm:"foreignKey:ShipmentID" json:"shipment,omitempty"`
	SalesOrderID      *ID       `gorm:"type:varchar(36)" json:"sales_order_id,omitempty"`
	CustomerID        *ID       `gorm:"type:varchar(36)" json:"customer_id,omitempty"`
	Customer          *Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	CorrelationID     ID        `gorm:"type:varchar(36);not null" json:"correlation_id"`
	ProjectID         *ID       `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID           *ID       `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	Status            string    `gorm:"size:20;not null;default:pending" json:"status"`
	SignMethod        string    `gorm:"size:30;not null;default:manual" json:"sign_method"`
	SignerName        string    `gorm:"size:100;not null" json:"signer_name"`
	SignerPhone       string    `gorm:"size:50" json:"signer_phone,omitempty"`
	SignerRole        string    `gorm:"size:100" json:"signer_role,omitempty"`
	SignedAt          time.Time `json:"signed_at"`
	ReceivedQuantity  float64   `gorm:"type:decimal(15,4);default:0" json:"received_quantity"`
	ExceptionQuantity float64   `gorm:"type:decimal(15,4);default:0" json:"exception_quantity"`
	PackageCount      int       `gorm:"default:0" json:"package_count"`
	CargoCondition    string    `gorm:"size:30;default:intact" json:"cargo_condition"`
	ExceptionReason   string    `gorm:"size:500" json:"exception_reason,omitempty"`
	SignLocation      string    `gorm:"size:200" json:"sign_location,omitempty"`
	ProofURL          string    `gorm:"size:500" json:"proof_url,omitempty"`
	AttachmentURL     string    `gorm:"size:500" json:"attachment_url,omitempty"`
	Remark            string    `json:"remark,omitempty"`
	CreatedBy         *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (DeliveryReceipt) TableName() string { return "delivery_receipts" }

type Invoice struct {
	ID          ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceNo   string `gorm:"size:50;uniqueIndex;not null" json:"invoice_no"`
	InvoiceType string `gorm:"size:20;not null;default:sales" json:"invoice_type"`
	// 数电票扩展字段（依据 000028 迁移）
	InvoiceCode      string  `gorm:"size:20" json:"invoice_code,omitempty"`
	InvoiceKind      string  `gorm:"size:20;not null;default:digital_normal" json:"invoice_kind"`
	InvoiceDirection string  `gorm:"size:10;not null;default:sales" json:"invoice_direction"`
	SourcePlatform   string  `gorm:"size:50" json:"source_platform,omitempty"`
	Period           string  `gorm:"size:7" json:"period,omitempty"`
	ExchangeRate     float64 `gorm:"type:decimal(18,8)" json:"exchange_rate,omitempty"`
	AmountExclTax    float64 `gorm:"type:decimal(15,2);not null;default:0" json:"amount_excl_tax"`
	// 购买方信息
	BuyerName         string `gorm:"size:200" json:"buyer_name,omitempty"`
	BuyerTaxNo        string `gorm:"size:30" json:"buyer_tax_no,omitempty"`
	BuyerAddressPhone string `gorm:"size:200" json:"buyer_address_phone,omitempty"`
	BuyerBankAccount  string `gorm:"size:200" json:"buyer_bank_account,omitempty"`
	// 销售方信息
	SellerName         string `gorm:"size:200" json:"seller_name,omitempty"`
	SellerTaxNo        string `gorm:"size:30" json:"seller_tax_no,omitempty"`
	SellerAddressPhone string `gorm:"size:200" json:"seller_address_phone,omitempty"`
	SellerBankAccount  string `gorm:"size:200" json:"seller_bank_account,omitempty"`
	// 票面人员
	Payee    string `gorm:"size:50" json:"payee,omitempty"`
	Reviewer string `gorm:"size:50" json:"reviewer,omitempty"`
	Drawer   string `gorm:"size:50" json:"drawer,omitempty"`
	// 触发源
	SourceType string `gorm:"size:30" json:"source_type,omitempty"`
	SourceID   string `gorm:"size:20" json:"source_id,omitempty"`
	// 红字发票关联
	RedLetterNo       string `gorm:"size:30" json:"red_letter_no,omitempty"`
	OriginalInvoiceID *ID    `gorm:"type:varchar(36)" json:"original_invoice_id,omitempty"`
	IsRed             int    `gorm:"not null;default:0" json:"is_red"`
	// 验真
	VerifyStatus string     `gorm:"size:20" json:"verify_status,omitempty"`
	VerifyAt     *time.Time `json:"verify_at,omitempty"`
	// 关联
	ReferenceType string    `gorm:"size:30;not null" json:"reference_type"`
	ReferenceID   ID        `gorm:"type:varchar(36)" json:"reference_id"`
	CorrelationID *ID       `gorm:"type:varchar(36)" json:"correlation_id"`
	ProjectID     *ID       `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	ProjectName   string    `gorm:"-" json:"project_name,omitempty"`
	BatchID       *ID       `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CustomerID    *ID       `gorm:"type:varchar(36)" json:"customer_id"`
	Customer      *Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	// 子表
	Items       []InvoiceItem       `gorm:"foreignKey:InvoiceID" json:"items,omitempty"`
	RedLetter   *InvoiceRedLetter   `gorm:"foreignKey:RedInvoiceID" json:"red_letter,omitempty"`
	Attachments []InvoiceAttachment `gorm:"foreignKey:InvoiceID" json:"attachments,omitempty"`
	// 金额与状态
	TotalAmount float64    `gorm:"type:decimal(15,2);not null" json:"total_amount"`
	TaxRate     float64    `gorm:"type:decimal(5,4);default:0.13" json:"tax_rate"`
	TaxAmount   float64    `gorm:"type:decimal(15,2);default:0" json:"tax_amount"`
	Currency    string     `gorm:"size:3;default:CNY" json:"currency"`
	Status      string     `gorm:"size:20;not null;default:draft" json:"status"`
	Remark      string     `gorm:"size:500" json:"remark,omitempty"`
	IssueDate   *time.Time `json:"issue_date"`
	DueDate     *time.Time `json:"due_date"`
	CreatedBy   *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Invoice) TableName() string { return "invoices" }

// InvoiceItem 发票明细行
type InvoiceItem struct {
	ID                    ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID             ID        `gorm:"type:varchar(36);not null" json:"invoice_id"`
	LineNo                int       `gorm:"not null" json:"line_no"`
	GoodsName             string    `gorm:"size:200;not null" json:"goods_name"`
	SpecModel             string    `gorm:"size:100" json:"spec_model,omitempty"`
	Unit                  string    `gorm:"size:20" json:"unit,omitempty"`
	Quantity              float64   `gorm:"type:decimal(15,4);not null" json:"quantity"`
	UnitPrice             float64   `gorm:"type:decimal(15,6);not null" json:"unit_price"`
	Amount                float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	TaxRate               float64   `gorm:"type:decimal(5,4);not null" json:"tax_rate"`
	TaxAmount             float64   `gorm:"type:decimal(15,2);not null" json:"tax_amount"`
	TaxClassificationCode string    `gorm:"size:20" json:"tax_classification_code,omitempty"`
	DiscountFlag          int       `gorm:"default:0" json:"discount_flag"`
	DiscountAmount        float64   `gorm:"type:decimal(15,2)" json:"discount_amount,omitempty"`
	ZeroTaxFlag           string    `gorm:"size:20" json:"zero_tax_flag,omitempty"`
	MaterialID            *ID       `gorm:"type:varchar(36)" json:"material_id,omitempty"`
	ProductID             *ID       `gorm:"type:varchar(36)" json:"product_id,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
}

func (InvoiceItem) TableName() string { return "invoice_items" }

// InvoiceRedLetter 红字发票信息表
type InvoiceRedLetter struct {
	ID                ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	InfoNo            string     `gorm:"size:30;uniqueIndex;not null" json:"info_no"`
	OriginalInvoiceID ID         `gorm:"type:varchar(36);not null" json:"original_invoice_id"`
	Reason            string     `gorm:"size:30;not null" json:"reason"`
	ApplyType         string     `gorm:"size:10;not null" json:"apply_type"`
	ApplyOrganization string     `gorm:"size:20" json:"apply_organization,omitempty"`
	TotalAmount       float64    `gorm:"type:decimal(15,2);not null" json:"total_amount"`
	TaxAmount         float64    `gorm:"type:decimal(15,2);not null" json:"tax_amount"`
	Status            string     `gorm:"size:20;not null;default:draft" json:"status"`
	SubmittedAt       *time.Time `json:"submitted_at,omitempty"`
	RedInvoiceID      *ID        `gorm:"type:varchar(36)" json:"red_invoice_id,omitempty"`
	CreatedBy         *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (InvoiceRedLetter) TableName() string { return "invoice_red_letters" }

// InvoiceVerification 发票验真记录
type InvoiceVerification struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID     ID        `gorm:"type:varchar(36);not null" json:"invoice_id"`
	VerifyChannel string    `gorm:"size:30;not null" json:"verify_channel"`
	VerifyAt      time.Time `gorm:"not null" json:"verify_at"`
	VerifyResult  string    `gorm:"size:20;not null" json:"verify_result"`
	PlatformData  string    `gorm:"type:json" json:"platform_data,omitempty"`
	OperatorID    *ID       `gorm:"type:varchar(36)" json:"operator_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func (InvoiceVerification) TableName() string { return "invoice_verifications" }

// InvoiceAttachment 发票附件（OFD/PDF/XML/扫描件）
type InvoiceAttachment struct {
	ID                ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID         ID         `gorm:"type:varchar(36);not null" json:"invoice_id"`
	FileKind          string     `gorm:"size:20;not null" json:"file_kind"`
	FileURL           string     `gorm:"size:500;not null" json:"file_url"`
	FileHash          string     `gorm:"size:128;not null" json:"file_hash"`
	SignatureCertNo   string     `gorm:"size:100" json:"signature_cert_no,omitempty"`
	SignedAt          *time.Time `json:"signed_at,omitempty"`
	IsLongTermArchive int        `gorm:"not null;default:0" json:"is_long_term_archive"`
	ArchiveAt         *time.Time `json:"archive_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

func (InvoiceAttachment) TableName() string { return "invoice_attachments" }

// InvoiceCertification 进项发票勾选认证记录
// 依据增值税发票综合服务平台勾选认证流程
type InvoiceCertification struct {
	ID               ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID        ID         `gorm:"type:varchar(36);not null" json:"invoice_id"`
	CertNo           string     `gorm:"size:30;uniqueIndex;not null" json:"cert_no"`
	SelectStatus     string     `gorm:"size:20;not null;default:pending" json:"select_status"`
	SelectedAt       *time.Time `json:"selected_at,omitempty"`
	SelectedBy       *ID        `gorm:"type:varchar(36)" json:"selected_by,omitempty"`
	CertifyPeriod    string     `gorm:"size:7" json:"certify_period,omitempty"`
	CertifiedAt      *time.Time `json:"certified_at,omitempty"`
	CertifiedBy      *ID        `gorm:"type:varchar(36)" json:"certified_by,omitempty"`
	CertifyResult    string     `gorm:"size:20" json:"certify_result,omitempty"`
	CertifyRemark    string     `gorm:"size:500" json:"certify_remark,omitempty"`
	DeductibleAmount float64    `gorm:"type:decimal(15,2)" json:"deductible_amount,omitempty"`
	PlatformSerial   string     `gorm:"size:50" json:"platform_serial,omitempty"`
	PlatformResponse string     `gorm:"type:json" json:"platform_response,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (InvoiceCertification) TableName() string { return "invoice_certifications" }

// InvoiceOCRResult 进项发票 OCR 识别结果
type InvoiceOCRResult struct {
	ID             ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID      ID         `gorm:"type:varchar(36);not null" json:"invoice_id"`
	OCRSource      string     `gorm:"size:20;not null" json:"ocr_source"`
	FileURL        string     `gorm:"size:500" json:"file_url,omitempty"`
	RawText        string     `gorm:"type:text" json:"raw_text,omitempty"`
	StructuredData string     `gorm:"type:json" json:"structured_data,omitempty"`
	Confidence     float64    `gorm:"type:decimal(5,2)" json:"confidence,omitempty"`
	OCRStatus      string     `gorm:"size:20;not null;default:pending" json:"ocr_status"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (InvoiceOCRResult) TableName() string { return "invoice_ocr_results" }

// CustomsPaymentCertificate 海关进口增值税专用缴款书
// 依据《海关进口环节增值税管理办法》，进口货物凭此抵扣进项税额
type CustomsPaymentCertificate struct {
	ID                   ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	InvoiceID            ID         `gorm:"type:varchar(36);not null" json:"invoice_id"`
	PaymentNo            string     `gorm:"size:30;uniqueIndex;not null" json:"payment_no"`
	CustomsDeclarationNo string     `gorm:"size:30" json:"customs_declaration_no,omitempty"`
	IssueDate            *time.Time `json:"issue_date,omitempty"`
	ImportPort           string     `gorm:"size:100" json:"import_port,omitempty"`
	CustomsCode          string     `gorm:"size:10" json:"customs_code,omitempty"`
	GoodsName            string     `gorm:"size:500" json:"goods_name,omitempty"`
	GoodsCode            string     `gorm:"size:20" json:"goods_code,omitempty"`
	OriginCountry        string     `gorm:"size:50" json:"origin_country,omitempty"`
	DutiableValue        float64    `gorm:"type:decimal(15,2);not null;default:0" json:"dutiable_value"`
	OriginalCurrency     string     `gorm:"size:3" json:"original_currency,omitempty"`
	OriginalAmount       float64    `gorm:"type:decimal(15,2)" json:"original_amount,omitempty"`
	ExchangeRate         float64    `gorm:"type:decimal(18,8)" json:"exchange_rate,omitempty"`
	CustomsDuty          float64    `gorm:"type:decimal(15,2);default:0" json:"customs_duty"`
	ImportVAT            float64    `gorm:"type:decimal(15,2);not null;default:0" json:"import_vat"`
	ImportConsumptionTax float64    `gorm:"type:decimal(15,2)" json:"import_consumption_tax,omitempty"`
	DeductibleStatus     string     `gorm:"size:20;default:pending" json:"deductible_status"`
	DeductibleAmount     float64    `gorm:"type:decimal(15,2)" json:"deductible_amount,omitempty"`
	CertifiedPeriod      string     `gorm:"size:7" json:"certified_period,omitempty"`
	CertifiedAt          *time.Time `json:"certified_at,omitempty"`
	ProjectID            *ID        `gorm:"type:varchar(36);index" json:"project_id,omitempty"`
	CorrelationID        *ID        `gorm:"type:varchar(36);index" json:"correlation_id,omitempty"`
	CreatedBy            *ID        `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func (CustomsPaymentCertificate) TableName() string { return "customs_payment_certificates" }

type Payment struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	PaymentNo     string    `gorm:"size:50;uniqueIndex;not null" json:"payment_no"`
	InvoiceID     ID        `gorm:"type:varchar(36);not null" json:"invoice_id"`
	Invoice       *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	Amount        float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	PaymentMethod string    `gorm:"size:30;default:bank_transfer" json:"payment_method"`
	PaidAt        time.Time `json:"paid_at"`
	Remark        string    `json:"remark"`
	CreatedBy     *ID       `gorm:"type:varchar(36)" json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

func (Payment) TableName() string { return "payments" }

// ========== 收付款单据（资金核算） ==========
// 符合《企业会计准则》资金管理模块规范
// direction: receivable=收款 / payable=付款
// fund_type: imprest=备付金 / guarantee=保证金 / goods=货款

type CashReceiptDirection string
type CashReceiptFundType string
type CashReceiptStatus string

const (
	CashReceivable CashReceiptDirection = "receivable"
	CashPayable    CashReceiptDirection = "payable"

	FundImprest   CashReceiptFundType = "imprest"
	FundGuarantee CashReceiptFundType = "guarantee"
	FundGoods     CashReceiptFundType = "goods"

	CashDraft      CashReceiptStatus = "draft"
	CashSubmitted  CashReceiptStatus = "submitted"
	CashApproved   CashReceiptStatus = "approved"
	CashRejected   CashReceiptStatus = "rejected"
	CashPosted     CashReceiptStatus = "posted"
	CashReconciled CashReceiptStatus = "reconciled"
	CashVoid       CashReceiptStatus = "void"
)

// CashReceipt 收付款单据（资金核算主表）
type CashReceipt struct {
	ID                 ID                  `gorm:"type:varchar(36);primaryKey" json:"id"`
	ReceiptNo          string              `gorm:"size:50;uniqueIndex;not null" json:"receipt_no"`
	Direction          CashReceiptDirection `gorm:"size:15;not null" json:"direction"`
	FundType           CashReceiptFundType  `gorm:"size:20;not null" json:"fund_type"`

	CounterpartyID    *ID      `gorm:"type:varchar(36)" json:"counterparty_id,omitempty"`
	CounterpartyName  string   `gorm:"size:200;not null" json:"counterparty_name"`
	CounterpartyType  string   `gorm:"size:20" json:"counterparty_type,omitempty"`

	Amount            float64  `gorm:"type:decimal(15,2);not null;default:0" json:"amount"`
	Currency          string   `gorm:"size:3;default:CNY" json:"currency"`
	ExchangeRate      *float64 `gorm:"type:decimal(18,8)" json:"exchange_rate,omitempty"`
	AmountBase        *float64 `gorm:"type:decimal(15,2)" json:"amount_base,omitempty"`

	PaymentMethod     string   `gorm:"size:30;default:bank_transfer" json:"payment_method"`
	BankAccount       string   `gorm:"size:50" json:"bank_account,omitempty"`
	CounterBankAccount string  `gorm:"size:50" json:"counter_bank_account,omitempty"`
	TransactionNo     string   `gorm:"size:100" json:"transaction_no,omitempty"`
	ReceiptDate       string   `gorm:"type:date;not null" json:"receipt_date"`

	DebitAccount      string   `gorm:"size:30" json:"debit_account,omitempty"`
	CreditAccount     string   `gorm:"size:30" json:"credit_account,omitempty"`
	VoucherNo         string   `gorm:"size:50" json:"voucher_no,omitempty"`
	PostedAt          *time.Time `json:"posted_at,omitempty"`

	DepartmentID      *ID      `gorm:"type:varchar(36)" json:"department_id,omitempty"`
	ProjectID         *ID      `gorm:"type:varchar(36)" json:"project_id,omitempty"`
	BatchID           *ID      `gorm:"type:varchar(36)" json:"batch_id,omitempty"`
	CorrelationID     *ID      `gorm:"type:varchar(36)" json:"correlation_id,omitempty"`

	ReferenceType     string   `gorm:"size:30" json:"reference_type,omitempty"`
	ReferenceID       *ID      `gorm:"type:varchar(36)" json:"reference_id,omitempty"`

	Status            CashReceiptStatus `gorm:"size:20;not null;default:draft" json:"status"`
	ApproverID        *ID      `gorm:"type:varchar(36)" json:"approver_id,omitempty"`
	ApprovedAt        *time.Time `json:"approved_at,omitempty"`
	ApprovalRemark    string   `gorm:"size:500" json:"approval_remark,omitempty"`

	Summary           string   `gorm:"size:200" json:"summary,omitempty"`
	Remark            string   `gorm:"size:500" json:"remark,omitempty"`

	AttachmentURL     string   `gorm:"size:500" json:"attachment_url,omitempty"`

	CreatedBy         *ID      `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	VoidedAt          *time.Time `json:"voided_at,omitempty"`
	VoidedBy          *ID      `gorm:"type:varchar(36)" json:"voided_by,omitempty"`

	WriteOffs []CashReceiptWriteOff `gorm:"foreignKey:ReceiptID" json:"write_offs,omitempty"`
}

func (CashReceipt) TableName() string { return "cash_receipts" }

// CashReceiptWriteOff 核销记录
type CashReceiptWriteOff struct {
	ID              ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ReceiptID       ID        `gorm:"type:varchar(36);not null" json:"receipt_id"`
	InvoiceID       *ID       `gorm:"type:varchar(36)" json:"invoice_id,omitempty"`
	ReferenceType   string    `gorm:"size:30" json:"reference_type,omitempty"`
	ReferenceID     *ID       `gorm:"type:varchar(36)" json:"reference_id,omitempty"`
	WriteOffAmount  float64   `gorm:"type:decimal(15,2);not null;default:0" json:"write_off_amount"`
	WriteOffDate    string    `gorm:"type:date;not null" json:"write_off_date"`
	Remark          string    `gorm:"size:500" json:"remark,omitempty"`
	CreatedBy       *ID       `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CashReceiptWriteOff) TableName() string { return "cash_receipt_write_offs" }

// CashReceiptSummary 资金汇总统计（按期间+方向+资金性质）
type CashReceiptSummary struct {
	ID               string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	Period           string    `gorm:"size:7;not null" json:"period"`
	Direction        CashReceiptDirection `gorm:"size:15;not null" json:"direction"`
	FundType         CashReceiptFundType  `gorm:"size:20;not null" json:"fund_type"`
	TotalCount       int       `gorm:"not null;default:0" json:"total_count"`
	TotalAmount      float64   `gorm:"type:decimal(15,2);not null;default:0" json:"total_amount"`
	ReconciledAmount float64   `gorm:"type:decimal(15,2);not null;default:0" json:"reconciled_amount"`
	PendingAmount    float64   `gorm:"type:decimal(15,2);not null;default:0" json:"pending_amount"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (CashReceiptSummary) TableName() string { return "cash_receipt_summaries" }

// GoodsSettlement 货品结算
type GoodsSettlement struct {
	ID             ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	SettlementNo   string     `gorm:"size:50;uniqueIndex;not null" json:"settlement_no"`
	GoodsName      string     `gorm:"size:200;not null" json:"goods_name"`
	Amount         float64    `gorm:"type:decimal(15,2);not null;default:0" json:"amount"`
	Status         string     `gorm:"size:20;not null;default:draft" json:"status"` // draft/settled/cancelled
	SettlementDate *time.Time `json:"settlement_date,omitempty"`
	ProjectID      *ID        `gorm:"type:varchar(36);index" json:"project_id,omitempty"`
	BatchID        *ID        `gorm:"type:varchar(36);index" json:"batch_id,omitempty"`
	CorrelationID  *ID        `gorm:"type:varchar(36);index" json:"correlation_id,omitempty"`
	Remark         string     `gorm:"size:500" json:"remark,omitempty"`
	CreatedBy      *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (GoodsSettlement) TableName() string { return "goods_settlements" }

// ProjectSettlement 项目结算
type ProjectSettlement struct {
	ID             ID         `gorm:"type:varchar(36);primaryKey" json:"id"`
	SettlementNo   string     `gorm:"size:50;uniqueIndex;not null" json:"settlement_no"`
	ProjectName    string     `gorm:"size:200;not null" json:"project_name"`
	ProjectID      *ID        `gorm:"type:varchar(36);index" json:"project_id,omitempty"`
	Amount         float64    `gorm:"type:decimal(15,2);not null;default:0" json:"amount"`
	Status         string     `gorm:"size:20;not null;default:draft" json:"status"`
	SettlementDate *time.Time `json:"settlement_date,omitempty"`
	CorrelationID  *ID        `gorm:"type:varchar(36);index" json:"correlation_id,omitempty"`
	Remark         string     `gorm:"size:500" json:"remark,omitempty"`
	CreatedBy      *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (ProjectSettlement) TableName() string { return "project_settlements" }
