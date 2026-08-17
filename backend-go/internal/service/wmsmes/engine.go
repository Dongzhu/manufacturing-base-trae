package wmsmes

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/manufacturing-base/backend-go/internal/model"
)

var (
	ErrSNNotFound         = errors.New("SN不存在")
	ErrOperationNotFound  = errors.New("工序未配置")
	ErrSkipStation        = errors.New("不允许跳站，请先完成前序工序")
	ErrSNStatusMismatch   = errors.New("SN当前状态不允许此操作")
	ErrMaterialMismatch   = errors.New("物料不匹配，请核对后重试")
	ErrFeederMismatch     = errors.New("料站/Feeder不匹配")
	ErrAlreadyPassed      = errors.New("该工序已过站")
	ErrDefectLocked       = errors.New("该产品存在未关闭的不良，请先走返修流程")
	ErrTestResultRequired = errors.New("测试结果不能为空")
	ErrWorkstationInvalid = errors.New("工位无效或未激活")

	snGenMu sync.Mutex
	lastSNTime int64
	snSequence int
)

// AdapterContext 适配器运行时上下文
type AdapterContext struct {
	mu              sync.RWMutex
	industryTpl     *model.IndustryTemplate
	operations      map[string]*model.AdapterOperation
	operationSeq    map[int]*model.AdapterOperation
	defectCodes     map[string]*model.DefectCode
	loaded          bool
	loadedAt        time.Time
}

// Engine WMS/MES引擎
type Engine struct {
	db         *gorm.DB
	adapterCtx *AdapterContext
}

// NewEngine 创建WMS/MES引擎
func NewEngine(db *gorm.DB) *Engine {
	return &Engine{
		db: db,
		adapterCtx: &AdapterContext{
			operations:   make(map[string]*model.AdapterOperation),
			operationSeq: make(map[int]*model.AdapterOperation),
			defectCodes:  make(map[string]*model.DefectCode),
		},
	}
}

// LoadAdapter 加载适配器配置（电子制造行业模板）
func (e *Engine) LoadAdapter() error {
	e.adapterCtx.mu.Lock()
	defer e.adapterCtx.mu.Unlock()

	// 加载行业模板
	var tpl model.IndustryTemplate
	if err := e.db.Where("template_code = ? AND is_active = true", "electronics").First(&tpl).Error; err != nil {
		return fmt.Errorf("加载行业模板失败(请先执行数据库迁移): %w", err)
	}

	// 加载该模板下所有启用的工序
	var ops []model.AdapterOperation
	if err := e.db.Where("adapter_id = ? AND adapter_type = 'industry' AND is_active = true", tpl.ID).
		Order("sequence_no ASC").Find(&ops).Error; err != nil {
		return fmt.Errorf("加载工序配置失败: %w", err)
	}

	// 加载不良代码
	var defects []model.DefectCode
	if err := e.db.Where("is_active = true").Find(&defects).Error; err != nil {
		return fmt.Errorf("加载不良代码失败: %w", err)
	}

	e.adapterCtx.industryTpl = &tpl
	e.adapterCtx.operations = make(map[string]*model.AdapterOperation)
	e.adapterCtx.operationSeq = make(map[int]*model.AdapterOperation)
	e.adapterCtx.defectCodes = make(map[string]*model.DefectCode)

	for i := range ops {
		op := &ops[i]
		e.adapterCtx.operations[op.OperationCode] = op
		e.adapterCtx.operationSeq[op.SequenceNo] = op
	}

	for i := range defects {
		d := &defects[i]
		e.adapterCtx.defectCodes[d.DefectCode] = d
	}

	e.adapterCtx.loaded = true
	e.adapterCtx.loadedAt = time.Now()
	return nil
}

// IsLoaded 适配器是否已加载
func (e *Engine) IsLoaded() bool {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()
	return e.adapterCtx.loaded
}

// GetOperation 获取工序配置
func (e *Engine) GetOperation(opCode string) (*model.AdapterOperation, bool) {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()
	op, ok := e.adapterCtx.operations[opCode]
	return op, ok
}

// GetOperationsBySequence 获取所有工序按顺序排列
func (e *Engine) GetOperationsBySequence() []*model.AdapterOperation {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()

	result := make([]*model.AdapterOperation, 0, len(e.adapterCtx.operationSeq))
	for _, op := range e.adapterCtx.operationSeq {
		if op.IsRequired && op.OperationCode != "OP-RWK" {
			result = append(result, op)
		}
	}
	return result
}

// ValidateDefectCode 校验不良代码
func (e *Engine) ValidateDefectCode(code string) bool {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()
	_, ok := e.adapterCtx.defectCodes[code]
	return ok
}

// =====================================================
// SN管理
// =====================================================

// GenerateSNRequest 生成SN请求
type GenerateSNRequest struct {
	ProductID         string `json:"product_id" binding:"required"`
	ProductCode       string `json:"product_code" binding:"required"`
	ProductName       string `json:"product_name,omitempty"`
	BOMID             string `json:"bom_id,omitempty"`
	ProductionOrderID string `json:"production_order_id,omitempty"`
	ProductionOrderNo string `json:"production_order_no,omitempty"`
	BatchID           string `json:"batch_id,omitempty"`
	BatchNo           string `json:"batch_no,omitempty"`
	ProjectID         string `json:"project_id,omitempty"`
	ProjectCode       string `json:"project_code,omitempty"`
	LineCode          string `json:"line_code,omitempty"`
	Quantity          int    `json:"quantity" binding:"required,min=1,max=10000"`
}

// GenerateSNResponse 批量生成SN响应
type GenerateSNResponse struct {
	SNs      []string `json:"sns"`
	FirstSN  string   `json:"first_sn"`
	LastSN   string   `json:"last_sn"`
	Quantity int      `json:"quantity"`
}

// GenerateSNs 批量生成序列号
func (e *Engine) GenerateSNs(req *GenerateSNRequest) (*GenerateSNResponse, error) {
	if req.Quantity <= 0 || req.Quantity > 10000 {
		return nil, errors.New("生成数量必须在1-10000之间")
	}

	sns := make([]string, 0, req.Quantity)
	snList := make([]model.SerialNumber, 0, req.Quantity)
	now := time.Now()

	for i := 0; i < req.Quantity; i++ {
		snNo, err := generateSNCode(req.ProductCode)
		if err != nil {
			return nil, fmt.Errorf("生成SN失败: %w", err)
		}

		sn := model.SerialNumber{
			ID:                  uuid.New().String(),
			SNNo:                snNo,
			SNRule:              "electronics-standard",
			ProductID:           req.ProductID,
			ProductCode:         req.ProductCode,
			ProductName:         req.ProductName,
			BOMID:               req.BOMID,
			ProductionOrderID:   req.ProductionOrderID,
			ProductionOrderNo:   req.ProductionOrderNo,
			BatchID:             req.BatchID,
			BatchNo:             req.BatchNo,
			ProjectID:           req.ProjectID,
			ProjectCode:         req.ProjectCode,
			CurrentStatus:       model.SNStatusCreated,
			CurrentOperationSeq: 0,
			LineCode:            req.LineCode,
			FirstPassYield:      true,
			ReworkCount:         0,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		snList = append(snList, sn)
		sns = append(sns, snNo)
	}

	if err := e.db.CreateInBatches(&snList, 100).Error; err != nil {
		return nil, fmt.Errorf("批量保存SN失败: %w", err)
	}

	return &GenerateSNResponse{
		SNs:      sns,
		FirstSN:  sns[0],
		LastSN:   sns[len(sns)-1],
		Quantity: len(sns),
	}, nil
}

// GetSNByNo 根据SN号查询
func (e *Engine) GetSNByNo(snNo string) (*model.SerialNumber, error) {
	var sn model.SerialNumber
	if err := e.db.Where("sn_no = ? AND deleted_at IS NULL", snNo).First(&sn).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSNNotFound
		}
		return nil, err
	}
	return &sn, nil
}

// ListSNs 分页查询SN列表
func (e *Engine) ListSNs(page, pageSize int, snNo, status, productCode, orderNo, batchNo string) ([]model.SerialNumber, int64, error) {
	var sns []model.SerialNumber
	var total int64

	q := e.db.Model(&model.SerialNumber{}).Where("deleted_at IS NULL")
	if snNo != "" {
		q = q.Where("sn_no LIKE ?", "%"+snNo+"%")
	}
	if status != "" {
		q = q.Where("current_status = ?", status)
	}
	if productCode != "" {
		q = q.Where("product_code LIKE ?", "%"+productCode+"%")
	}
	if orderNo != "" {
		q = q.Where("production_order_no = ?", orderNo)
	}
	if batchNo != "" {
		q = q.Where("batch_no = ?", batchNo)
	}

	q.Count(&total)
	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&sns).Error; err != nil {
		return nil, 0, err
	}
	return sns, total, nil
}

// GetSNTrace 获取SN追溯链路
func (e *Engine) GetSNTrace(snNo string) (map[string]interface{}, error) {
	sn, err := e.GetSNByNo(snNo)
	if err != nil {
		return nil, err
	}

	var passRecords []model.SNPassingRecord
	e.db.Where("sn_no = ?", snNo).Order("operation_seq ASC, created_at ASC").Find(&passRecords)

	var testLogs []model.TestLog
	e.db.Where("sn_no = ?", snNo).Order("start_time ASC").Find(&testLogs)

	var feedingRecords []model.MaterialFeedingRecord
	if sn.ProductionOrderID != "" {
		e.db.Where("production_order_id = ?", sn.ProductionOrderID).Order("created_at ASC").Find(&feedingRecords)
	}

	return map[string]interface{}{
		"sn":               sn,
		"passing_records":  passRecords,
		"test_logs":        testLogs,
		"material_records": feedingRecords,
	}, nil
}

// =====================================================
// SN扫码过站核心逻辑
// =====================================================

// ScanPassRequest 扫码过站请求
type ScanPassRequest struct {
	SNNo            string                 `json:"sn_no" binding:"required"`
	Workstation     string                 `json:"workstation" binding:"required"`
	OperationCode   string                 `json:"operation_code"`
	OperatorID      string                 `json:"operator_id,omitempty"`
	OperatorName    string                 `json:"operator_name,omitempty"`
	PassStatus      string                 `json:"pass_status"`
	DefectCodes     []string               `json:"defect_codes,omitempty"`
	DefectDesc      string                 `json:"defect_description,omitempty"`
	TestData        map[string]interface{} `json:"test_data,omitempty"`
	EquipmentID     string                 `json:"equipment_id,omitempty"`
	EquipmentName   string                 `json:"equipment_name,omitempty"`
	EquipmentParams map[string]interface{} `json:"equipment_params,omitempty"`
	Remark          string                 `json:"remark,omitempty"`
	ForcePass       bool                   `json:"force_pass"`
}

// ScanPassResponse 过站响应
type ScanPassResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	SNNo          string `json:"sn_no"`
	Operation     string `json:"operation"`
	NextOperation string `json:"next_operation,omitempty"`
	PassID        string `json:"pass_id,omitempty"`
}

// ScanPass SN扫码过站
func (e *Engine) ScanPass(req *ScanPassRequest) (*ScanPassResponse, error) {
	if !e.IsLoaded() {
		return nil, errors.New("适配器配置未加载，请先初始化引擎")
	}

	passStatus := req.PassStatus
	if passStatus == "" {
		passStatus = model.PassStatusPass
	}

	sn, err := e.GetSNByNo(req.SNNo)
	if err != nil {
		return nil, err
	}

	var ws model.Workstation
	if err := e.db.Where("station_code = ? AND status = 'active' AND deleted_at IS NULL", req.Workstation).First(&ws).Error; err != nil {
		return nil, ErrWorkstationInvalid
	}

	opCode := req.OperationCode
	if opCode == "" {
		opCode = ws.OperationCode
	}
	if opCode == "" {
		return nil, ErrOperationNotFound
	}

	opConfig, ok := e.GetOperation(opCode)
	if !ok {
		return nil, fmt.Errorf("工序配置不存在: %s", opCode)
	}

	if !req.ForcePass && opConfig.OperationCode != "OP-RWK" {
		if err := e.validateOperationSequence(sn, opConfig); err != nil {
			return nil, err
		}
	}

	if !req.ForcePass && passStatus == model.PassStatusPass {
		if err := e.checkUnclosedDefect(sn.SNNo); err != nil {
			return nil, err
		}
	}

	if passStatus == model.PassStatusFail || passStatus == model.PassStatusRework {
		for _, code := range req.DefectCodes {
			if !e.ValidateDefectCode(code) {
				return nil, fmt.Errorf("不良代码无效: %s", code)
			}
		}
	}

	tx := e.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	now := time.Now()
	passRecord := model.SNPassingRecord{
		ID:                uuid.New().String(),
		SNID:              sn.ID,
		SNNo:              sn.SNNo,
		ProductionOrderID: sn.ProductionOrderID,
		ProductionOrderNo: sn.ProductionOrderNo,
		OperationSeq:      opConfig.SequenceNo,
		OperationCode:     opConfig.OperationCode,
		OperationName:     opConfig.OperationName,
		LineCode:          ws.LineCode,
		Workstation:       req.Workstation,
		EquipmentID:       req.EquipmentID,
		EquipmentName:     req.EquipmentName,
		OperatorID:        req.OperatorID,
		OperatorName:      req.OperatorName,
		PassStatus:        passStatus,
		EndTime:           &now,
		InputQty:          1,
		OutputQty:         1,
		DefectQty:         0,
		DefectCodes:       stringSliceToJSONArray(req.DefectCodes),
		DefectDescription: req.DefectDesc,
		TestData:          model.JSONMap(req.TestData),
		EquipmentParams:   model.JSONMap(req.EquipmentParams),
		Remark:            req.Remark,
		CreatedAt:         now,
	}

	if passStatus == model.PassStatusFail || passStatus == model.PassStatusRework || passStatus == model.PassStatusScrap {
		passRecord.DefectQty = 1
		passRecord.OutputQty = 0
	}

	if err := tx.Create(&passRecord).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("保存过站记录失败: %w", err)
	}

	updates := map[string]interface{}{
		"current_operation_seq":  opConfig.SequenceNo,
		"current_operation_code": opConfig.OperationCode,
		"current_workstation":    req.Workstation,
		"line_code":              ws.LineCode,
		"updated_at":             now,
	}

	switch passStatus {
	case model.PassStatusPass:
		updates["current_status"] = e.getNextStatus(sn.CurrentStatus, opConfig)
		nextOp := e.getNextOperation(opConfig.SequenceNo)
		if nextOp == nil && (opConfig.OperationType == "packaging" || opConfig.OperationCode == "OP-130") {
			updates["current_status"] = model.SNStatusPackaged
		}
	case model.PassStatusFail, model.PassStatusRework:
		updates["current_status"] = model.SNStatusRework
		updates["first_pass_yield"] = false
		updates["rework_count"] = gorm.Expr("rework_count + 1")
	case model.PassStatusScrap:
		updates["current_status"] = model.SNStatusScrapped
	}

	if sn.ManufacturingDate == nil && opConfig.SequenceNo >= 40 {
		updates["manufacturing_date"] = now
	}

	if err := tx.Model(&model.SerialNumber{}).Where("id = ?", sn.ID).Updates(updates).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新SN状态失败: %w", err)
	}

	// 记录追溯事件（使用现有TraceabilityEvent简化结构）
	eventData, _ := json.Marshal(map[string]interface{}{
		"operation":   opCode,
		"workstation": req.Workstation,
		"result":      passStatus,
	})
	traceEvent := model.TraceabilityEvent{
		ID:            model.ID(uuid.New().String()),
		EventID:       model.ID(uuid.New().String()),
		EventType:     "sn_station_pass",
		AggregateType: "serial_number",
		AggregateID:   sn.ID,
		EventData:     eventData,
		OccurredAt:    now,
	}
	if req.OperatorID != "" {
		uid := model.ID(req.OperatorID)
		traceEvent.UserID = &uid
	}
	if err := tx.Create(&traceEvent).Error; err != nil {
		// 追溯事件失败不回滚主流程
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	nextOp := e.getNextOperation(opConfig.SequenceNo)
	nextOpName := ""
	if nextOp != nil {
		nextOpName = nextOp.OperationName
	}

	msg := fmt.Sprintf("SN %s 工序 %s(%s) 过站成功", req.SNNo, opConfig.OperationName, opConfig.OperationCode)
	if passStatus != model.PassStatusPass {
		msg = fmt.Sprintf("SN %s 工序 %s 记录为 %s", req.SNNo, opConfig.OperationName, passStatus)
	}

	return &ScanPassResponse{
		Success:       true,
		Message:       msg,
		SNNo:          req.SNNo,
		Operation:     fmt.Sprintf("%s(%s)", opConfig.OperationName, opConfig.OperationCode),
		NextOperation: nextOpName,
		PassID:        passRecord.ID,
	}, nil
}

// GetStationPassRecords 查询过站记录
func (e *Engine) GetStationPassRecords(snNo, orderNo, workstation, passStatus string, page, pageSize int) ([]model.SNPassingRecord, int64, error) {
	var records []model.SNPassingRecord
	var total int64

	q := e.db.Model(&model.SNPassingRecord{})
	if snNo != "" {
		q = q.Where("sn_no = ?", snNo)
	}
	if orderNo != "" {
		q = q.Where("production_order_no = ?", orderNo)
	}
	if workstation != "" {
		q = q.Where("workstation = ?", workstation)
	}
	if passStatus != "" {
		q = q.Where("pass_status = ?", passStatus)
	}

	q.Count(&total)
	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// =====================================================
// 产线与工位管理
// =====================================================

// ListProductionLines 查询产线列表
func (e *Engine) ListProductionLines() ([]model.ProductionLine, error) {
	var lines []model.ProductionLine
	if err := e.db.Where("deleted_at IS NULL").Order("line_code").Find(&lines).Error; err != nil {
		return nil, err
	}
	return lines, nil
}

// ListWorkstations 查询工位列表
func (e *Engine) ListWorkstations(lineCode string) ([]model.Workstation, error) {
	var stations []model.Workstation
	q := e.db.Where("deleted_at IS NULL")
	if lineCode != "" {
		q = q.Where("line_code = ?", lineCode)
	}
	if err := q.Order("line_code, sequence_no").Find(&stations).Error; err != nil {
		return nil, err
	}
	return stations, nil
}

// DashboardStats 产线看板统计
type DashboardStats struct {
	TodayInput    int64 `json:"today_input"`
	TodayOutput   int64 `json:"today_output"`
	TodayDefect   int64 `json:"today_defect"`
	FirstPassYield float64 `json:"first_pass_yield"`
	InProgressSNs int64 `json:"in_progress_sns"`
	StatusBreakdown map[string]int64 `json:"status_breakdown"`
	StationOutput map[string]int64 `json:"station_output"`
}

// GetDashboardStats 获取实时看板统计
func (e *Engine) GetDashboardStats(lineCode string) (*DashboardStats, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	stats := &DashboardStats{
		StatusBreakdown: make(map[string]int64),
		StationOutput:   make(map[string]int64),
	}

	// 今日投入：首工序过站数
	firstOp := e.getFirstRequiredOperation()
	if firstOp != nil {
		e.db.Model(&model.SNPassingRecord{}).
			Where("operation_code = ? AND created_at >= ? AND pass_status = ?", firstOp.OperationCode, todayStart, model.PassStatusPass).
			Count(&stats.TodayInput)
	}

	// 今日产出：包装工序过站数
	e.db.Model(&model.SNPassingRecord{}).
		Where("operation_code IN ('OP-130','OP-140') AND created_at >= ? AND pass_status = ?", todayStart, model.PassStatusPass).
		Count(&stats.TodayOutput)

	// 今日不良
	e.db.Model(&model.SNPassingRecord{}).
		Where("pass_status IN ('fail','rework','scrap') AND created_at >= ?", todayStart).
		Count(&stats.TodayDefect)

	// 直通率
	if stats.TodayInput > 0 {
		stats.FirstPassYield = float64(stats.TodayInput-stats.TodayDefect) / float64(stats.TodayInput) * 100
	}

	// 在制SN数
	q := e.db.Model(&model.SerialNumber{}).Where("deleted_at IS NULL AND current_status IN ?",
		[]string{model.SNStatusInProduction, model.SNStatusTesting, model.SNStatusRework})
	if lineCode != "" {
		q = q.Where("line_code = ?", lineCode)
	}
	q.Count(&stats.InProgressSNs)

	// SN状态分布
	var statusRows []struct {
		Status string
		Count  int64
	}
	e.db.Model(&model.SerialNumber{}).
		Where("deleted_at IS NULL").
		Select("current_status as status, count(*) as count").
		Group("current_status").
		Scan(&statusRows)
	for _, r := range statusRows {
		stats.StatusBreakdown[r.Status] = r.Count
	}

	// 各工位产出
	var stationRows []struct {
		Station string
		Count   int64
	}
	sq := e.db.Model(&model.SNPassingRecord{}).
		Where("pass_status = 'pass' AND created_at >= ?", todayStart)
	if lineCode != "" {
		sq = sq.Where("line_code = ?", lineCode)
	}
	sq.Select("workstation as station, count(*) as count").
		Group("workstation").
		Scan(&stationRows)
	for _, r := range stationRows {
		stats.StationOutput[r.Station] = r.Count
	}

	return stats, nil
}

// =====================================================
// 内部辅助方法
// =====================================================

func (e *Engine) validateOperationSequence(sn *model.SerialNumber, targetOp *model.AdapterOperation) error {
	if targetOp.OperationCode == "OP-RWK" {
		return nil
	}

	if sn.CurrentOperationSeq == 0 {
		firstOp := e.getFirstRequiredOperation()
		if firstOp != nil && targetOp.SequenceNo != firstOp.SequenceNo {
			return fmt.Errorf("%w: SN当前在初始状态，应从工序 %s(%s) 开始", ErrSkipStation, firstOp.OperationName, firstOp.OperationCode)
		}
		return nil
	}

	var count int64
	e.db.Model(&model.SNPassingRecord{}).
		Where("sn_id = ? AND operation_code = ? AND pass_status = ?", sn.ID, targetOp.OperationCode, model.PassStatusPass).
		Count(&count)
	if count > 0 && targetOp.OperationType != "test" && targetOp.OperationType != "inspection" {
		return ErrAlreadyPassed
	}

	requiredOps := jsonArrayToStringSlice(targetOp.RequiredPreviousOps)
	if len(requiredOps) == 0 {
		prevOps := e.getImmediatePrevOp(targetOp.SequenceNo)
		if prevOps != nil {
			requiredOps = []string{prevOps.OperationCode}
		}
	}

	if len(requiredOps) > 0 {
		var passedOps []string
		e.db.Model(&model.SNPassingRecord{}).
			Where("sn_id = ? AND pass_status = ? AND operation_code IN ?", sn.ID, model.PassStatusPass, requiredOps).
			Pluck("operation_code", &passedOps)

		passedMap := make(map[string]bool)
		for _, op := range passedOps {
			passedMap[op] = true
		}

		for _, reqOp := range requiredOps {
			if !passedMap[reqOp] {
				op, ok := e.GetOperation(reqOp)
				opName := reqOp
				if ok {
					opName = fmt.Sprintf("%s(%s)", op.OperationName, op.OperationCode)
				}
				return fmt.Errorf("%w: 请先完成 [%s] 工序", ErrSkipStation, opName)
			}
		}
	}

	return nil
}

func (e *Engine) checkUnclosedDefect(snNo string) error {
	var failCount int64
	var passAfterFail int64

	e.db.Model(&model.SNPassingRecord{}).Where("sn_no = ? AND pass_status IN (?)", snNo, []string{model.PassStatusFail, model.PassStatusRework}).Count(&failCount)
	if failCount == 0 {
		return nil
	}

	var latestFail struct{ CreatedAt time.Time }
	e.db.Model(&model.SNPassingRecord{}).
		Where("sn_no = ? AND pass_status IN (?)", snNo, []string{model.PassStatusFail, model.PassStatusRework}).
		Order("created_at DESC").Limit(1).Find(&latestFail)

	e.db.Model(&model.SNPassingRecord{}).
		Where("sn_no = ? AND pass_status = ? AND created_at > ?", snNo, model.PassStatusPass, latestFail.CreatedAt).
		Count(&passAfterFail)

	if passAfterFail == 0 {
		return ErrDefectLocked
	}
	return nil
}

func (e *Engine) getFirstRequiredOperation() *model.AdapterOperation {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()

	minSeq := -1
	var firstOp *model.AdapterOperation
	for _, op := range e.adapterCtx.operations {
		if !op.IsRequired || op.OperationCode == "OP-RWK" {
			continue
		}
		if minSeq == -1 || op.SequenceNo < minSeq {
			minSeq = op.SequenceNo
			firstOp = op
		}
	}
	return firstOp
}

func (e *Engine) getLastRequiredOperation() *model.AdapterOperation {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()

	maxSeq := -1
	var lastOp *model.AdapterOperation
	for _, op := range e.adapterCtx.operations {
		if !op.IsRequired || op.OperationCode == "OP-RWK" {
			continue
		}
		if maxSeq == -1 || op.SequenceNo > maxSeq {
			maxSeq = op.SequenceNo
			lastOp = op
		}
	}
	return lastOp
}

func (e *Engine) getNextOperation(currentSeq int) *model.AdapterOperation {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()

	nextSeq := -1
	var nextOp *model.AdapterOperation
	for _, op := range e.adapterCtx.operations {
		if !op.IsRequired || op.OperationCode == "OP-RWK" {
			continue
		}
		if op.SequenceNo > currentSeq {
			if nextSeq == -1 || op.SequenceNo < nextSeq {
				nextSeq = op.SequenceNo
				nextOp = op
			}
		}
	}
	return nextOp
}

func (e *Engine) getImmediatePrevOp(seq int) *model.AdapterOperation {
	e.adapterCtx.mu.RLock()
	defer e.adapterCtx.mu.RUnlock()

	prevSeq := -1
	var prevOp *model.AdapterOperation
	for _, op := range e.adapterCtx.operations {
		if !op.IsRequired || op.OperationCode == "OP-RWK" {
			continue
		}
		if op.SequenceNo < seq {
			if prevSeq == -1 || op.SequenceNo > prevSeq {
				prevSeq = op.SequenceNo
				prevOp = op
			}
		}
	}
	return prevOp
}

func (e *Engine) getNextStatus(currentStatus string, op *model.AdapterOperation) string {
	switch op.OperationType {
	case "test", "inspection":
		return model.SNStatusTesting
	case "packaging":
		return model.SNStatusPackaged
	default:
		if currentStatus == model.SNStatusCreated || currentStatus == model.SNStatusPackaged {
			return model.SNStatusInProduction
		}
		return currentStatus
	}
}

func generateSNCode(productCode string) (string, error) {
	snGenMu.Lock()
	defer snGenMu.Unlock()

	prefix := "SN"
	if len(productCode) > 0 {
		if len(productCode) > 4 {
			productCode = productCode[len(productCode)-4:]
		}
		prefix = prefix + productCode
	}
	now := time.Now()
	nano := now.UnixNano()
	if nano == lastSNTime {
		snSequence++
		if snSequence > 999 {
			snSequence = 0
			for nano == lastSNTime {
				time.Sleep(time.Microsecond)
				now = time.Now()
				nano = now.UnixNano()
			}
		}
	} else {
		lastSNTime = nano
		snSequence = rand.Intn(100)
	}
	sn := fmt.Sprintf("%s%s%03d%03d", prefix, now.Format("060102"), nano%1000, snSequence)
	return sn, nil
}

func stringSliceToJSONArray(ss []string) model.JSONArray {
	arr := make(model.JSONArray, len(ss))
	for i, s := range ss {
		arr[i] = s
	}
	return arr
}

func jsonArrayToStringSlice(arr model.JSONArray) []string {
	result := make([]string, 0, len(arr))
	for _, v := range arr {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

// =====================================================
// 测试日志管理
// =====================================================

type CreateTestLogRequest struct {
	TestType           string                 `json:"test_type" binding:"required"`
	SNNo               string                 `json:"sn_no,omitempty"`
	ProductionOrderID  string                 `json:"production_order_id,omitempty"`
	BatchID            string                 `json:"batch_id,omitempty"`
	MaterialID         string                 `json:"material_id,omitempty"`
	MaterialBatchNo    string                 `json:"material_batch_no,omitempty"`
	Workstation        string                 `json:"workstation" binding:"required"`
	EquipmentID        string                 `json:"equipment_id,omitempty"`
	EquipmentName      string                 `json:"equipment_name,omitempty"`
	TestProgram        string                 `json:"test_program,omitempty"`
	TestProgramVersion string                 `json:"test_program_version,omitempty"`
	OperatorID         string                 `json:"operator_id,omitempty"`
	OperatorName       string                 `json:"operator_name,omitempty"`
	TestResult         string                 `json:"test_result" binding:"required"`
	TotalItems         int                    `json:"total_items,omitempty"`
	PassItems          int                    `json:"pass_items,omitempty"`
	FailItems          int                    `json:"fail_items,omitempty"`
	FailItemDetails    []interface{}          `json:"fail_item_details,omitempty"`
	TestValues         map[string]interface{} `json:"test_values,omitempty"`
	TestDataFileURL    string                 `json:"test_data_file_url,omitempty"`
	TestScreenshotURL  string                 `json:"test_screenshot_url,omitempty"`
	DefectCodes        []string               `json:"defect_codes,omitempty"`
	Remark             string                 `json:"remark,omitempty"`
	DurationSeconds    int                    `json:"duration_seconds,omitempty"`
}

func (e *Engine) CreateTestLog(req *CreateTestLogRequest) (*model.TestLog, error) {
	now := time.Now()
	endTime := now
	if req.DurationSeconds > 0 {
		startTime := now.Add(-time.Duration(req.DurationSeconds) * time.Second)
		now = startTime
	}

	log := model.TestLog{
		ID:                 uuid.New().String(),
		TestNo:             fmt.Sprintf("TST%s%06d", now.Format("0601021504"), now.UnixNano()%100000),
		TestType:           req.TestType,
		SNID:               "",
		SNNo:               req.SNNo,
		ProductionOrderID:  req.ProductionOrderID,
		BatchID:            req.BatchID,
		MaterialID:         req.MaterialID,
		MaterialBatchNo:    req.MaterialBatchNo,
		Workstation:        req.Workstation,
		EquipmentID:        req.EquipmentID,
		EquipmentName:      req.EquipmentName,
		TestProgram:        req.TestProgram,
		TestProgramVersion: req.TestProgramVersion,
		OperatorID:         req.OperatorID,
		OperatorName:       req.OperatorName,
		StartTime:          now,
		EndTime:            &endTime,
		DurationSeconds:    req.DurationSeconds,
		TestResult:         req.TestResult,
		TotalItems:         req.TotalItems,
		PassItems:          req.PassItems,
		FailItems:          req.FailItems,
		FailItemDetails:    model.JSONArray(req.FailItemDetails),
		TestValues:         model.JSONMap(req.TestValues),
		TestDataFileURL:    req.TestDataFileURL,
		TestScreenshotURL:  req.TestScreenshotURL,
		DefectCodes:        stringSliceToJSONArray(req.DefectCodes),
		Remark:             req.Remark,
		FirstTest:          true,
		ReworkRound:        0,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if req.SNNo != "" {
		var sn model.SerialNumber
		if err := e.db.Where("sn_no = ? AND deleted_at IS NULL", req.SNNo).First(&sn).Error; err == nil {
			log.SNID = sn.ID
			var prevFailCount int64
			e.db.Model(&model.TestLog{}).Where("sn_no = ? AND test_result = ?", req.SNNo, model.TestResultFail).Count(&prevFailCount)
			if prevFailCount > 0 {
				log.FirstTest = false
				log.ReworkRound = int(prevFailCount)
			}
		}
	}

	if err := e.db.Create(&log).Error; err != nil {
		return nil, fmt.Errorf("保存测试日志失败: %w", err)
	}
	return &log, nil
}

func (e *Engine) ListTestLogs(page, pageSize int, testType, snNo, workstation, testResult string) ([]model.TestLog, int64, error) {
	var logs []model.TestLog
	var total int64

	q := e.db.Model(&model.TestLog{})
	if testType != "" {
		q = q.Where("test_type = ?", testType)
	}
	if snNo != "" {
		q = q.Where("sn_no = ?", snNo)
	}
	if workstation != "" {
		q = q.Where("workstation = ?", workstation)
	}
	if testResult != "" {
		q = q.Where("test_result = ?", testResult)
	}

	q.Count(&total)
	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

func (e *Engine) GetTestLog(id string) (*model.TestLog, error) {
	var log model.TestLog
	if err := e.db.Where("id = ?", id).First(&log).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

// =====================================================
// 料站表管理 (Feeder)
// =====================================================

type FeederConfigRequest struct {
	BOMID               string   `json:"bom_id" binding:"required"`
	ProductionLineID    string   `json:"production_line_id" binding:"required"`
	StationCode         string   `json:"station_code" binding:"required"`
	FeederSlot          string   `json:"feeder_slot" binding:"required"`
	FeederID            string   `json:"feeder_id,omitempty"`
	MaterialID          string   `json:"material_id" binding:"required"`
	MaterialCode        string   `json:"material_code" binding:"required"`
	MaterialName        string   `json:"material_name,omitempty"`
	MaterialSpec        string   `json:"material_spec,omitempty"`
	BOMItemID           string   `json:"bom_item_id,omitempty"`
	QuantityPerPanel    float64  `json:"quantity_per_panel"`
	PanelSize           int      `json:"panel_size"`
	AlternativeMaterials []string `json:"alternative_materials,omitempty"`
	FeedType            string   `json:"feed_type"`
	IsKeyMaterial       bool     `json:"is_key_material"`
	ScanRequired        bool     `json:"scan_required"`
	Remark              string   `json:"remark,omitempty"`
}

func (e *Engine) UpsertFeederConfig(req *FeederConfigRequest) (*model.BOMFeederConfig, error) {
	var existing model.BOMFeederConfig
	err := e.db.Where("bom_id = ? AND production_line_id = ? AND station_code = ? AND feeder_slot = ? AND deleted_at IS NULL",
		req.BOMID, req.ProductionLineID, req.StationCode, req.FeederSlot).First(&existing).Error

	now := time.Now()
	if err == nil {
		existing.MaterialID = req.MaterialID
		existing.MaterialCode = req.MaterialCode
		existing.MaterialName = req.MaterialName
		existing.MaterialSpec = req.MaterialSpec
		existing.BOMItemID = req.BOMItemID
		existing.QuantityPerPanel = req.QuantityPerPanel
		existing.PanelSize = req.PanelSize
		existing.AlternativeMaterials = stringSliceToJSONArray(req.AlternativeMaterials)
		existing.FeedType = req.FeedType
		existing.IsKeyMaterial = req.IsKeyMaterial
		existing.ScanRequired = req.ScanRequired
		existing.Remark = req.Remark
		existing.FeederID = req.FeederID
		existing.UpdatedAt = now
		if err := e.db.Save(&existing).Error; err != nil {
			return nil, fmt.Errorf("更新料站配置失败: %w", err)
		}
		return &existing, nil
	}

	cfg := model.BOMFeederConfig{
		ID:                   uuid.New().String(),
		BOMID:                req.BOMID,
		ProductionLineID:     req.ProductionLineID,
		StationCode:          req.StationCode,
		FeederSlot:           req.FeederSlot,
		FeederID:             req.FeederID,
		MaterialID:           req.MaterialID,
		MaterialCode:         req.MaterialCode,
		MaterialName:         req.MaterialName,
		MaterialSpec:         req.MaterialSpec,
		BOMItemID:            req.BOMItemID,
		QuantityPerPanel:     req.QuantityPerPanel,
		PanelSize:            req.PanelSize,
		AlternativeMaterials: stringSliceToJSONArray(req.AlternativeMaterials),
		FeedType:             req.FeedType,
		IsKeyMaterial:        req.IsKeyMaterial,
		ScanRequired:         req.ScanRequired,
		Remark:               req.Remark,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if cfg.QuantityPerPanel == 0 {
		cfg.QuantityPerPanel = 1
	}
	if cfg.PanelSize == 0 {
		cfg.PanelSize = 1
	}
	if cfg.FeedType == "" {
		cfg.FeedType = "tape"
	}
	cfg.ScanRequired = true

	if err := e.db.Create(&cfg).Error; err != nil {
		return nil, fmt.Errorf("创建料站配置失败: %w", err)
	}
	return &cfg, nil
}

func (e *Engine) ListFeederConfigs(bomID, lineID, stationCode string) ([]model.BOMFeederConfig, error) {
	var configs []model.BOMFeederConfig
	q := e.db.Where("deleted_at IS NULL")
	if bomID != "" {
		q = q.Where("bom_id = ?", bomID)
	}
	if lineID != "" {
		q = q.Where("production_line_id = ?", lineID)
	}
	if stationCode != "" {
		q = q.Where("station_code = ?", stationCode)
	}
	if err := q.Order("station_code, feeder_slot").Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

func (e *Engine) VerifyFeeding(bomID, lineCode, stationCode, feederSlot, materialCode, materialBatchNo string) (bool, string, error) {
	var cfg model.BOMFeederConfig
	err := e.db.Where("bom_id = ? AND production_line_id = ? AND station_code = ? AND feeder_slot = ? AND deleted_at IS NULL",
		bomID, lineCode, stationCode, feederSlot).First(&cfg).Error
	if err != nil {
		return false, "料站配置不存在", nil
	}

	if cfg.MaterialCode != materialCode {
		return false, fmt.Sprintf("物料不匹配: 料站 %s 要求 %s，实际扫描 %s", feederSlot, cfg.MaterialCode, materialCode), nil
	}

	altMaterials := jsonArrayToStringSlice(cfg.AlternativeMaterials)
	materialMatch := cfg.MaterialCode == materialCode
	for _, alt := range altMaterials {
		if alt == materialCode {
			materialMatch = true
			break
		}
	}
	if !materialMatch {
		return false, fmt.Sprintf("物料校验失败: %s 不在允许列表中", materialCode), nil
	}

	return true, "物料校验通过", nil
}

// =====================================================
// 物料上料/换料记录
// =====================================================

type MaterialFeedingRequest struct {
	ProductionOrderID string  `json:"production_order_id" binding:"required"`
	ProductionOrderNo string  `json:"production_order_no,omitempty"`
	BOMID             string  `json:"bom_id" binding:"required"`
	LineCode          string  `json:"line_code" binding:"required"`
	StationCode       string  `json:"station_code" binding:"required"`
	FeederSlot        string  `json:"feeder_slot" binding:"required"`
	FeederID          string  `json:"feeder_id,omitempty"`
	MaterialID        string  `json:"material_id" binding:"required"`
	MaterialCode      string  `json:"material_code" binding:"required"`
	MaterialBatchNo   string  `json:"material_batch_no" binding:"required"`
	MaterialLotNo     string  `json:"material_lot_no,omitempty"`
	QuantityLoaded    float64 `json:"quantity_loaded,omitempty"`
	OperatorID        string  `json:"operator_id,omitempty"`
	OperatorName      string  `json:"operator_name,omitempty"`
	FeedType          string  `json:"feed_type" binding:"required"`
	MaterialSN        string  `json:"material_sn,omitempty"`
	Remark            string  `json:"remark,omitempty"`
}

func (e *Engine) RecordMaterialFeeding(req *MaterialFeedingRequest) (*model.MaterialFeedingRecord, error) {
	pass, msg, err := e.VerifyFeeding(req.BOMID, req.LineCode, req.StationCode, req.FeederSlot, req.MaterialCode, req.MaterialBatchNo)
	if err != nil {
		return nil, err
	}

	verifyResult := model.VerifyPass
	verifyMsg := "校验通过"
	if !pass {
		verifyResult = model.VerifyFail
		verifyMsg = msg
	}

	now := time.Now()
	record := model.MaterialFeedingRecord{
		ID:                uuid.New().String(),
		FeedNo:            fmt.Sprintf("FD%s%06d", now.Format("0601021504"), now.UnixNano()%100000),
		ProductionOrderID: req.ProductionOrderID,
		ProductionOrderNo: req.ProductionOrderNo,
		BOMID:             req.BOMID,
		LineCode:          req.LineCode,
		StationCode:       req.StationCode,
		FeederSlot:        req.FeederSlot,
		FeederID:          req.FeederID,
		MaterialID:        req.MaterialID,
		MaterialCode:      req.MaterialCode,
		MaterialBatchNo:   req.MaterialBatchNo,
		MaterialLotNo:     req.MaterialLotNo,
		QuantityLoaded:    req.QuantityLoaded,
		QuantityRemaining: req.QuantityLoaded,
		OperatorID:        req.OperatorID,
		OperatorName:      req.OperatorName,
		FeedType:          req.FeedType,
		VerifyResult:      verifyResult,
		VerifyMessage:     verifyMsg,
		MaterialSN:        req.MaterialSN,
		StartTime:         &now,
		EndTime:           &now,
		Remark:            req.Remark,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := e.db.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("保存上料记录失败: %w", err)
	}
	return &record, nil
}

func (e *Engine) ListFeedingRecords(page, pageSize int, orderNo, lineCode, stationCode, materialCode string) ([]model.MaterialFeedingRecord, int64, error) {
	var records []model.MaterialFeedingRecord
	var total int64

	q := e.db.Model(&model.MaterialFeedingRecord{})
	if orderNo != "" {
		q = q.Where("production_order_no = ?", orderNo)
	}
	if lineCode != "" {
		q = q.Where("line_code = ?", lineCode)
	}
	if stationCode != "" {
		q = q.Where("station_code = ?", stationCode)
	}
	if materialCode != "" {
		q = q.Where("material_code = ?", materialCode)
	}

	q.Count(&total)
	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// =====================================================
// 设备数据采集
// =====================================================

type EquipmentRecordRequest struct {
	EquipmentID        string                 `json:"equipment_id" binding:"required"`
	EquipmentName      string                 `json:"equipment_name,omitempty"`
	EquipmentType      string                 `json:"equipment_type,omitempty"`
	ProductionLineID   string                 `json:"production_line_id,omitempty"`
	Workstation        string                 `json:"workstation,omitempty"`
	ProductionOrderID  string                 `json:"production_order_id,omitempty"`
	SNNo               string                 `json:"sn_no,omitempty"`
	Status             string                 `json:"status" binding:"required"`
	RunningDurationSec int                    `json:"running_duration_seconds,omitempty"`
	AlarmCode          string                 `json:"alarm_code,omitempty"`
	AlarmMessage       string                 `json:"alarm_message,omitempty"`
	Params             map[string]interface{} `json:"params,omitempty"`
	Counters           map[string]interface{} `json:"counters,omitempty"`
	OEEData            map[string]interface{} `json:"oee_data,omitempty"`
}

func (e *Engine) RecordEquipmentData(req *EquipmentRecordRequest) (*model.EquipmentRecord, error) {
	now := time.Now()
	record := model.EquipmentRecord{
		ID:                 uuid.New().String(),
		EquipmentID:        req.EquipmentID,
		EquipmentName:      req.EquipmentName,
		EquipmentType:      req.EquipmentType,
		ProductionLineID:   req.ProductionLineID,
		Workstation:        req.Workstation,
		ProductionOrderID:  req.ProductionOrderID,
		SNNo:               req.SNNo,
		Status:             req.Status,
		RunningDurationSec: req.RunningDurationSec,
		AlarmCode:          req.AlarmCode,
		AlarmMessage:       req.AlarmMessage,
		Params:             model.JSONMap(req.Params),
		Counters:           model.JSONMap(req.Counters),
		OEEData:            model.JSONMap(req.OEEData),
		CollectedAt:        now,
		CreatedAt:          now,
	}

	if req.Status == model.EquipmentStatusAlarm || req.Status == model.EquipmentStatusRunning {
		record.StatusChangeTime = &now
	}

	if err := e.db.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("保存设备数据失败: %w", err)
	}
	return &record, nil
}

func (e *Engine) ListEquipmentRecords(page, pageSize int, equipmentID, status, workstation string, startTime, endTime *time.Time) ([]model.EquipmentRecord, int64, error) {
	var records []model.EquipmentRecord
	var total int64

	q := e.db.Model(&model.EquipmentRecord{})
	if equipmentID != "" {
		q = q.Where("equipment_id = ?", equipmentID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if workstation != "" {
		q = q.Where("workstation = ?", workstation)
	}
	if startTime != nil {
		q = q.Where("collected_at >= ?", *startTime)
	}
	if endTime != nil {
		q = q.Where("collected_at <= ?", *endTime)
	}

	q.Count(&total)
	offset := (page - 1) * pageSize
	if err := q.Order("collected_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (e *Engine) GetEquipmentLatestStatus(equipmentID string) (*model.EquipmentRecord, error) {
	var record model.EquipmentRecord
	if err := e.db.Where("equipment_id = ?", equipmentID).Order("collected_at DESC").First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// =====================================================
// 不良代码管理
// =====================================================

func (e *Engine) ListDefectCodes(opCode, defectType string) ([]model.DefectCode, error) {
	var defects []model.DefectCode
	q := e.db.Where("is_active = true")
	if opCode != "" {
		q = q.Where("operation_code = ?", opCode)
	}
	if defectType != "" {
		q = q.Where("defect_type = ?", defectType)
	}
	if err := q.Order("defect_code").Find(&defects).Error; err != nil {
		return nil, err
	}
	return defects, nil
}

// =====================================================
// 生产统计报表
// =====================================================

type ProductionDailyStats struct {
	Date             string  `json:"date"`
	LineCode         string  `json:"line_code"`
	InputCount       int64   `json:"input_count"`
	OutputCount      int64   `json:"output_count"`
	DefectCount      int64   `json:"defect_count"`
	FirstPassYield   float64 `json:"first_pass_yield"`
	ReworkCount      int64   `json:"rework_count"`
	ScrapCount       int64   `json:"scrap_count"`
	EquipmentAlarmCount int64 `json:"equipment_alarm_count"`
}

func (e *Engine) GetProductionStats(lineCode string, days int) ([]ProductionDailyStats, error) {
	if days <= 0 {
		days = 7
	}

	var results []ProductionDailyStats
	now := time.Now()

	// 一次性预聚合 SN 过站记录（按日期、操作类型、状态分组），避免对每天重复查询
	type snAggRow struct {
		Day         time.Time
		OperationCode string
		PassStatus  string
		Count       int64
	}
	var snAgg []snAggRow
	snStart := now.AddDate(0, 0, -days+1)
	snStart = time.Date(snStart.Year(), snStart.Month(), snStart.Day(), 0, 0, 0, 0, snStart.Location())
	snEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())

	snBase := e.db.Model(&model.SNPassingRecord{}).
		Select("DATE(created_at) as day, operation_code, pass_status, COUNT(*) as count").
		Where("created_at >= ? AND created_at <= ?", snStart, snEnd).
		Group("DATE(created_at), operation_code, pass_status")
	if lineCode != "" {
		snBase = snBase.Where("line_code = ?", lineCode)
	}
	if err := snBase.Scan(&snAgg).Error; err != nil {
		return nil, err
	}

	// SN 过站记录按"日期+操作类型"分组缓存：方便后续 O(1) 查询
	type snDayOpKey struct {
		Day           time.Time
		OperationCode string
	}
	snByDayOp := make(map[snDayOpKey][]snAggRow)
	for _, r := range snAgg {
		snByDayOp[snDayOpKey{Day: r.Day, OperationCode: r.OperationCode}] = append(
			snByDayOp[snDayOpKey{Day: r.Day, OperationCode: r.OperationCode}], r)
	}

	// 一次性预聚合生产工单（按 created_at 聚合），用于 SN 过站为空时回退
	// 注：生产工单的 start_date 经常是计划日期，可能与实际开工日不一致；用 created_at 更贴近"近期生产统计"的真实业务语义
	type poAggRow struct {
		Day         time.Time
		PlannedQty  int64
		ActualQty   int64
		Status      string
	}
	var poAgg []poAggRow
	poBase := e.db.Model(&model.ProductionOrder{}).
		Select("DATE(created_at) as day, SUM(planned_qty) as planned_qty, SUM(actual_qty) as actual_qty, status").
		Where("created_at IS NOT NULL AND created_at >= ? AND created_at <= ?", snStart, snEnd).
		Group("DATE(created_at), status")
	// 注：production_orders 表在生产环境中可能没有 line_code 字段，因此暂不按产线过滤
	_ = poBase.Scan(&poAgg).Error // 允许回退失败不影响主流程

	// 一次性预聚合质检记录（按日期分组）
	type qiAggRow struct {
		Day         time.Time
		Result      string
		DefectCount int64
	}
	var qiAgg []qiAggRow
	// 注：production_orders 没有 line_code 字段，暂不按产线过滤质检记录
	qiBase := e.db.Model(&model.QualityInspection{}).
		Select("DATE(inspection_date) as day, result, SUM(COALESCE(defect_count,0)) as defect_count").
		Where("inspection_date IS NOT NULL AND inspection_date >= ? AND inspection_date <= ?", snStart, snEnd).
		Group("DATE(inspection_date), result")
	_ = qiBase.Scan(&qiAgg).Error

	// 一次性预聚合设备报警
	type alarmAggRow struct {
		Day   time.Time
		Count int64
	}
	var alarmAgg []alarmAggRow
	alarmBase := e.db.Model(&model.EquipmentRecord{}).
		Select("DATE(collected_at) as day, COUNT(*) as count").
		Where("status = ? AND collected_at >= ? AND collected_at <= ?", model.EquipmentStatusAlarm, snStart, snEnd).
		Group("DATE(collected_at)")
	// 注：equipment_records 通过 workstations 关联 line_code（若产线过滤生效）
	if lineCode != "" {
		alarmBase = alarmBase.Where("workstation IN (SELECT workstation FROM workstations WHERE line_code = ?)", lineCode)
	}
	_ = alarmBase.Scan(&alarmAgg).Error

	// 查询首末工序编码（用于按工序编码匹配"投入/产出"）
	firstOp := e.getFirstRequiredOperation()
	lastOp := e.getLastRequiredOperation()

	// 判断是否使用 SN 过站记录：当总记录数 > 0 时认为 SN 链路已启用
	useSN := len(snAgg) > 0

	for i := days - 1; i >= 0; i-- {
		dayStart := time.Date(now.Year(), now.Month(), now.Day()-i, 0, 0, 0, 0, now.Location())

		stat := ProductionDailyStats{
			Date:     dayStart.Format("2006-01-02"),
			LineCode: lineCode,
		}

		if useSN {
			// 真实过站数据：按首末工序统计
			if firstOp != nil {
				for _, r := range snByDayOp[snDayOpKey{Day: dayStart, OperationCode: firstOp.OperationCode}] {
					if r.PassStatus == model.PassStatusPass {
						stat.InputCount += r.Count
					}
				}
			} else {
				// 无工序配置时，按所有 pass 记录汇总
				for _, r := range snAgg {
					if !r.Day.Equal(dayStart) {
						continue
					}
					if r.PassStatus == model.PassStatusPass {
						stat.InputCount += r.Count
					}
				}
			}
			if lastOp != nil {
				for _, r := range snByDayOp[snDayOpKey{Day: dayStart, OperationCode: lastOp.OperationCode}] {
					if r.PassStatus == model.PassStatusPass {
						stat.OutputCount += r.Count
					}
				}
			} else if firstOp == nil {
				for _, r := range snAgg {
					if !r.Day.Equal(dayStart) {
						continue
					}
					if r.PassStatus == model.PassStatusPass {
						stat.OutputCount += r.Count
					}
				}
			}

			// 不良 / 返修 / 报废
			for _, r := range snAgg {
				if !r.Day.Equal(dayStart) {
					continue
				}
				switch r.PassStatus {
				case model.PassStatusFail:
					stat.DefectCount += r.Count
				case model.PassStatusRework:
					stat.ReworkCount += r.Count
					stat.DefectCount += r.Count
				case model.PassStatusScrap:
					stat.ScrapCount += r.Count
				}
			}
		}

		// 回退方案：当 SN 过站数据为空时，从生产工单的实际量统计投入/产出
		if !useSN || (stat.InputCount == 0 && stat.OutputCount == 0) {
			for _, r := range poAgg {
				if !r.Day.Equal(dayStart) {
					continue
				}
				stat.InputCount += r.PlannedQty
				stat.OutputCount += r.ActualQty
			}
		}

		// 不良 / 返修 / 报废的二级回退：从质检记录统计
		if !useSN && stat.DefectCount == 0 {
			for _, r := range qiAgg {
				if !r.Day.Equal(dayStart) {
					continue
				}
				if r.Result == "fail" || r.Result == "failed" {
					stat.DefectCount += r.DefectCount
				}
			}
		}

		if stat.InputCount > 0 {
			stat.FirstPassYield = float64(stat.InputCount-stat.DefectCount) / float64(stat.InputCount) * 100
		}

		// 设备报警：直接取预聚合结果
		for _, r := range alarmAgg {
			if r.Day.Equal(dayStart) {
				stat.EquipmentAlarmCount += r.Count
			}
		}

		results = append(results, stat)
	}

	return results, nil
}
