package project

// 工序顺序严格按照文档要求：采购→质检（来料）→生产→质检（成品）→出库→物流→安装→验收→签收→资产
// 共10个工序节点，每个节点切换时必须携带上游节点的业务主键
var stageOrder = map[string]int{
	"procurement":      1,  // 步骤1：采购下单 - 生成采购订单ID，状态：待到货
	"quality_incoming": 2,  // 步骤2：质量检验（来料） - 携带采购订单ID，检验通过生成检验报告ID
	"production":       3,  // 步骤3：生产制造 - 携带检验报告ID（合格才可领料），生成生产批次号
	"quality_final":    4,  // 步骤4：质量检验（成品） - 携带生产批次号，生成成品检验报告
	"outbound":         5,  // 步骤5：出库备运 - 携带成品检验合格报告ID，锁定仓库货位
	"shipping":         6,  // 步骤6：物流发货 - 携带出库单ID，生成物流追踪号，扣减真实库存
	"installation":     7,  // 步骤7：安装调试 - 携带物流单号，生成安装日志
	"acceptance":       8,  // 步骤8：验收上线 - 携带安装报告ID，生成验收凭证
	"delivery-receipt": 9,  // 步骤9：签收入库（终库） - 携带验收ID，正式入库
	"assets":           10, // 步骤10：资产管理 - 携带签收入库ID，自动触发资产卡片生成
}

// 工序流转规则：定义每个工序可以推进到哪些下一工序
// 严格按照文档要求，检验不合格时禁止进入下一工序
// 支持三种流程线：standard（标准10步）、direct-ship（直发，跳过生产和成品检）、service-only（纯服务，从安装开始）
var stageTransitions = map[string][]string{
	"procurement":      {"quality_incoming"},
	"quality_incoming": {"production", "outbound", "rejected"}, // 标准→生产，直发→出库，检验不合格→阻断
	"production":       {"quality_final"},
	"quality_final":    {"outbound", "rejected"}, // 检验合格→出库，检验不合格→阻断
	"outbound":         {"shipping"},
	"shipping":         {"installation"},
	"installation":     {"acceptance"},
	"acceptance":       {"delivery-receipt"},
	"delivery-receipt": {"assets"},
	"assets":           {}, // 最终状态，无后续工序
	"rejected":         {}, // 阻断状态，需处理后才能继续
}

// flowLineStartStage 每种流程线的起始工序
var flowLineStartStage = map[string]string{
	"standard":     "procurement",
	"direct-ship":  "procurement",
	"service-only": "installation",
}

// CanAdvanceStage 检查工序是否可以推进到下一工序
func CanAdvanceStage(from, to string) bool {
	allowed, ok := stageTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// GetNextStage 获取当前工序的默认下一工序（检验合格时）
func GetNextStage(current string) string {
	allowed := stageTransitions[current]
	if len(allowed) == 0 {
		return ""
	}
	// 返回第一个非rejected的工序
	for _, s := range allowed {
		if s != "rejected" {
			return s
		}
	}
	return ""
}

func ComputeProjectStage(batches []string) string {
	if len(batches) == 0 {
		return "procurement"
	}
	maxOrder := 0
	stage := "procurement"
	for _, s := range batches {
		if s == "" {
			continue
		}
		o := stageOrder[s]
		if o >= maxOrder {
			maxOrder = o
			stage = s
		}
	}
	return stage
}

func DeriveProjectStatus(stage string) string {
	order := stageOrder[stage]
	if order == 0 {
		order = 1
	}
	if order >= stageOrder["assets"] {
		return "completed"
	}
	if order >= stageOrder["shipping"] {
		return "delivering"
	}
	if order > stageOrder["procurement"] {
		return "executing"
	}
	return "planning"
}

func SyncProjectStage(status *string, currentStage *string, activeBatchStages []string) {
	stage := ComputeProjectStage(activeBatchStages)
	*currentStage = stage
	*status = DeriveProjectStatus(stage)
}

// StageProgress 按九步工序估算流程完成百分比
func StageProgress(stage string) int {
	order := stageOrder[stage]
	if order == 0 {
		return 0
	}
	return int(float64(order) / float64(len(stageOrder)) * 100)
}
