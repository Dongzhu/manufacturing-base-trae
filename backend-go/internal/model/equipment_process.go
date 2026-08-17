package model

import (
	"time"

	"gorm.io/gorm"
)

// Equipment 设备主数据 — 工厂生产设备的元信息、维护记录、OEE 统计的基础表
type Equipment struct {
	ID             ID      `gorm:"type:varchar(36);primaryKey" json:"id"`
	EquipmentCode  string  `gorm:"size:50;uniqueIndex;not null" json:"equipment_code"`
	Name           string  `gorm:"size:200;not null" json:"name"`
	EquipmentType  string  `gorm:"size:30;default:general" json:"equipment_type"`
	Manufacturer   string  `gorm:"size:100" json:"manufacturer,omitempty"`
	Model          string  `gorm:"size:100" json:"model,omitempty"`
	SerialNumber   string  `gorm:"size:100" json:"serial_number,omitempty"`
	ProductionLine string  `gorm:"size:50;index" json:"production_line,omitempty"`
	Workstation    string  `gorm:"size:50" json:"workstation,omitempty"`
	Workshop       string  `gorm:"size:100" json:"workshop,omitempty"`
	Location       string  `gorm:"size:200" json:"location,omitempty"`
	// 状态:idle-空闲 / running-运行 / maintenance-维护 / fault-故障 / scrapped-报废
	Status         string  `gorm:"size:20;not null;default:idle;index" json:"status"`
	// OEE 综合效率指标 (Availability * Performance * Quality)
	OEEScore       float64 `gorm:"type:decimal(5,2);default:0" json:"oee_score"`
	// 累计运行时长(小时)
	TotalRunHours  float64 `gorm:"type:decimal(12,2);default:0" json:"total_run_hours"`
	// 上次维护时间
	LastMaintenanceAt *time.Time `json:"last_maintenance_at,omitempty"`
	// 下次计划维护时间
	NextMaintenanceAt *time.Time `json:"next_maintenance_at,omitempty"`
	// 购置日期
	PurchaseDate   *time.Time `json:"purchase_date,omitempty"`
	// 购置金额
	PurchaseAmount float64    `gorm:"type:decimal(15,2);default:0" json:"purchase_amount"`
	// 责任人
	OwnerID        *ID        `gorm:"type:varchar(36)" json:"owner_id,omitempty"`
	// 设备参数 JSON 字符串 (功率/精度/产能)
	Parameters     string     `gorm:"type:json" json:"parameters,omitempty"`
	// 备注
	Remark         string     `gorm:"type:text" json:"remark,omitempty"`
	CreatedBy      *ID        `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	Base
}

func (Equipment) TableName() string { return "equipment" }

// EquipmentMaintenanceLog 设备维护/维修日志
type EquipmentMaintenanceLog struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EquipmentID   ID        `gorm:"type:varchar(36);not null;index" json:"equipment_id"`
	Equipment     *Equipment `gorm:"foreignKey:EquipmentID" json:"equipment,omitempty"`
	// 类型: preventive-预防性维护 / corrective-故障维修 / inspection-点检 / cleaning-清洁
	MaintenanceType string     `gorm:"size:30;not null" json:"maintenance_type"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	Description    string     `gorm:"type:text" json:"description,omitempty"`
	// 开始时间
	StartedAt     time.Time  `json:"started_at"`
	// 完成时间
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	// 维护期间设备状态
	Status        string     `gorm:"size:20;not null;default:in_progress" json:"status"`
	// 维护人员
	OperatorID    *ID        `gorm:"type:varchar(36)" json:"operator_id,omitempty"`
	OperatorName  string     `gorm:"size:100" json:"operator_name,omitempty"`
	// 备件消耗(可选 JSON)
	PartsUsed     string     `gorm:"type:json" json:"parts_used,omitempty"`
	// 维护成本
	Cost          float64    `gorm:"type:decimal(15,2);default:0" json:"cost"`
	Remark        string     `gorm:"type:text" json:"remark,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (EquipmentMaintenanceLog) TableName() string { return "equipment_maintenance_logs" }

// Process 工艺(主数据) — 描述某类加工动作的工序步骤
// 例如:机加工/焊接/喷涂/装配/调试/老化测试
type Process struct {
	ID            ID     `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProcessCode   string `gorm:"size:50;uniqueIndex;not null" json:"process_code"`
	Name          string `gorm:"size:200;not null" json:"name"`
	Category      string `gorm:"size:50;default:general" json:"category"` // machining/welding/assembly/coating/testing/inspection
	// 标准工时(分钟/件)
	StandardMinutes float64 `gorm:"type:decimal(8,2);default:0" json:"standard_minutes"`
	// 准备工时(分钟)
	SetupMinutes    float64 `gorm:"type:decimal(8,2);default:0" json:"setup_minutes"`
	// 适用设备类型
	EquipmentType   string  `gorm:"size:50" json:"equipment_type,omitempty"`
	// 质量要求说明
	QualityRequirement string `gorm:"type:text" json:"quality_requirement,omitempty"`
	// 工艺参数 JSON (温度/压力/速度等)
	Parameters string `gorm:"type:json" json:"parameters,omitempty"`
	// 关联质量模板
	QualityTemplateID *ID  `gorm:"type:varchar(36)" json:"quality_template_id,omitempty"`
	// 检验要求
	InspectionRequired bool `gorm:"default:true" json:"inspection_required"`
	// 是否关键工序(影响OEE/良率的关键路径)
	IsCritical bool `gorm:"default:false" json:"is_critical"`
	// 状态:active-启用 / deprecated-停用
	Status   string  `gorm:"size:20;not null;default:active;index" json:"status"`
	Version  string  `gorm:"size:20;default:1.0" json:"version"`
	Remark   string  `gorm:"type:text" json:"remark,omitempty"`
	CreatedBy *ID  `gorm:"type:varchar(36)" json:"created_by,omitempty"`
	Base
}

func (Process) TableName() string { return "processes" }

// ProcessStep 生产订单/工单 的工序步骤(运行时实例,引用 Process 主数据)
type ProcessStep struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProcessID    ID        `gorm:"type:varchar(36);not null;index" json:"process_id"`
	Process      *Process  `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	// 关联对象(工单/批次/物料项)
	RefType      string    `gorm:"size:30;not null;index" json:"ref_type"`     // production_order/bom_item/goods_batch
	RefID        ID        `gorm:"type:varchar(36);not null;index" json:"ref_id"`
	// 步骤序号
	StepNo       int       `gorm:"not null" json:"step_no"`
	// 步骤名称(可覆盖 process.name)
	StepName     string    `gorm:"size:200" json:"step_name,omitempty"`
	// 计划数量
	PlannedQty   float64   `gorm:"type:decimal(12,3);default:0" json:"planned_qty"`
	// 完成数量
	CompletedQty float64   `gorm:"type:decimal(12,3);default:0" json:"completed_qty"`
	// 状态:pending/in_progress/completed/skipped/failed
	Status       string    `gorm:"size:20;not null;default:pending;index" json:"status"`
	// 责任人/班组
	OwnerID      *ID       `gorm:"type:varchar(36)" json:"owner_id,omitempty"`
	// 计划开始/结束
	PlannedStart *time.Time `json:"planned_start,omitempty"`
	PlannedEnd   *time.Time `json:"planned_end,omitempty"`
	// 实际开始/结束
	ActualStart  *time.Time `json:"actual_start,omitempty"`
	ActualEnd    *time.Time `json:"actual_end,omitempty"`
	// 设备 ID (可选)
	EquipmentID  *ID        `gorm:"type:varchar(36)" json:"equipment_id,omitempty"`
	// 备注
	Remark       string     `gorm:"type:text" json:"remark,omitempty"`
	Base
}

func (ProcessStep) TableName() string { return "process_steps" }

// EquipmentStatusHistory 设备状态变更历史(用于审计与OEE计算)
type EquipmentStatusHistory struct {
	ID          ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	EquipmentID ID        `gorm:"type:varchar(36);not null;index" json:"equipment_id"`
	Equipment   *Equipment `gorm:"foreignKey:EquipmentID" json:"equipment,omitempty"`
	// old/new 状态
	OldStatus   string    `gorm:"size:20" json:"old_status,omitempty"`
	NewStatus   string    `gorm:"size:20;not null" json:"new_status"`
	// 原因
	Reason      string    `gorm:"size:200" json:"reason,omitempty"`
	// 操作人
	OperatorID  *ID       `gorm:"type:varchar(36)" json:"operator_id,omitempty"`
	// 关联对象(可选)
	RefType     string    `gorm:"size:30" json:"ref_type,omitempty"`
	RefID       *ID       `gorm:"type:varchar(36)" json:"ref_id,omitempty"`
	ChangedAt   time.Time `gorm:"not null;index" json:"changed_at"`
}

func (EquipmentStatusHistory) TableName() string { return "equipment_status_history" }

// OAuthProvider OAuth2.0 / SSO 第三方登录提供者配置
type OAuthProvider struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProviderCode string    `gorm:"size:50;uniqueIndex;not null" json:"provider_code"` // wechat/feishu/dingtalk/github/google/cas/azure
	ProviderName string    `gorm:"size:100;not null" json:"provider_name"`
	// OAuth 类型: oauth2 / saml2 / cas
	AuthType     string    `gorm:"size:20;not null;default:oauth2" json:"auth_type"`
	ClientID     string    `gorm:"size:200" json:"client_id,omitempty"`
	ClientSecret string    `gorm:"size:500" json:"-"` // 不序列化
	AuthorizeURL string    `gorm:"size:500" json:"authorize_url"`
	TokenURL     string    `gorm:"size:500" json:"token_url"`
	UserInfoURL  string    `gorm:"size:500" json:"user_info_url"`
	RedirectURL  string    `gorm:"size:500" json:"redirect_url"`
	Scopes       string    `gorm:"size:500" json:"scopes,omitempty"`
	// 用户信息字段映射(JSON),如 {"username":"login","email":"email","display_name":"name"}
	FieldMapping string    `gorm:"type:json" json:"field_mapping,omitempty"`
	// 是否启用
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	// 是否允许注册新用户
	AutoRegister bool      `gorm:"default:false" json:"auto_register"`
	// 默认角色
	DefaultRoleID *ID      `gorm:"type:varchar(36)" json:"default_role_id,omitempty"`
	Remark        string    `gorm:"type:text" json:"remark,omitempty"`
	Base
}

func (OAuthProvider) TableName() string { return "oauth_providers" }

// OAuthBinding 用户与第三方账号绑定关系
type OAuthBinding struct {
	ID           ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID       ID        `gorm:"type:varchar(36);not null;index" json:"user_id"`
	ProviderCode string    `gorm:"size:50;not null;index:idx_oauth_provider_union,priority:1" json:"provider_code"`
	// 第三方唯一标识(open_id/union_id/sub)
	ExternalID   string    `gorm:"size:200;not null;index:idx_oauth_provider_union,priority:2" json:"external_id"`
	// 第三方账号信息(昵称/邮箱/头像等)
	ExternalUserInfo string `gorm:"type:json" json:"external_user_info,omitempty"`
	AccessToken  string    `gorm:"size:500" json:"-"`
	RefreshToken string    `gorm:"size:500" json:"-"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (OAuthBinding) TableName() string { return "oauth_bindings" }

// SSOConfig 单点登录配置(企业级 IdP 元数据)
type SSOConfig struct {
	ID            ID        `gorm:"type:varchar(36);primaryKey" json:"id"`
	ConfigName    string    `gorm:"size:100;uniqueIndex;not null" json:"config_name"`
	// saml2 / cas / oauth2
	Protocol      string    `gorm:"size:20;not null" json:"protocol"`
	EntityID      string    `gorm:"size:500" json:"entity_id"`
	SSOURL        string    `gorm:"size:500" json:"sso_url"` // SAML SSO endpoint / CAS login
	SLOURL        string    `gorm:"size:500" json:"slo_url"` // 单点登出
	X509Cert      string    `gorm:"type:text" json:"-"`      // IdP 公钥证书
	MetadataXML   string    `gorm:"type:text" json:"-"`      // IdP 元数据 XML
	// 用户属性映射
	AttributeMapping string `gorm:"type:json" json:"attribute_mapping,omitempty"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	Remark        string    `gorm:"type:text" json:"remark,omitempty"`
	Base
}

func (SSOConfig) TableName() string { return "sso_configs" }

// BeforeSave hooks
func (e *Equipment) BeforeSave(tx *gorm.DB) error {
	if e.Status == "" {
		e.Status = "idle"
	}
	return nil
}

func (p *Process) BeforeSave(tx *gorm.DB) error {
	if p.Category == "" {
		p.Category = "general"
	}
	if p.Status == "" {
		p.Status = "active"
	}
	if p.Version == "" {
		p.Version = "1.0"
	}
	return nil
}

func (ps *ProcessStep) BeforeSave(tx *gorm.DB) error {
	if ps.Status == "" {
		ps.Status = "pending"
	}
	return nil
}