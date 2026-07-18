package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/service/wmsmes"
)

type WMSMESHandler struct {
	engine *wmsmes.Engine
}

func NewWMSMESHandler(engine *wmsmes.Engine) *WMSMESHandler {
	return &WMSMESHandler{engine: engine}
}

// InitAdapter 初始化适配器
func (h *WMSMESHandler) InitAdapter(c *gin.Context) {
	if err := h.engine.LoadAdapter(); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	ops := h.engine.GetOperationsBySequence()
	response.OK(c, gin.H{
		"message":        "适配器加载成功",
		"operation_count": len(ops),
		"operations":     ops,
	})
}

// ListOperations 获取所有工序配置
func (h *WMSMESHandler) ListOperations(c *gin.Context) {
	ops := h.engine.GetOperationsBySequence()
	response.OK(c, ops)
}

// GenerateSNs 批量生成SN
func (h *WMSMESHandler) GenerateSNs(c *gin.Context) {
	var req wmsmes.GenerateSNRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.engine.GenerateSNs(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}

// GetSN 获取SN详情
func (h *WMSMESHandler) GetSN(c *gin.Context) {
	snNo := c.Param("sn")
	sn, err := h.engine.GetSNByNo(snNo)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, sn)
}

// ListSNs 获取SN列表
func (h *WMSMESHandler) ListSNs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	status := c.Query("status")
	snNo := c.Query("sn_no")
	productCode := c.Query("product_code")
	orderNo := c.Query("production_order_no")
	batchNo := c.Query("batch_no")

	sns, total, err := h.engine.ListSNs(page, pageSize, snNo, status, productCode, orderNo, batchNo)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     sns,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetSNTrace 获取SN追溯
func (h *WMSMESHandler) GetSNTrace(c *gin.Context) {
	snNo := c.Param("sn")
	trace, err := h.engine.GetSNTrace(snNo)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, trace)
}

// ScanPass 扫码过站
func (h *WMSMESHandler) ScanPass(c *gin.Context) {
	var req wmsmes.ScanPassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.engine.ScanPass(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}

// GetPassRecords 获取过站记录
func (h *WMSMESHandler) GetPassRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	snNo := c.Query("sn_no")
	orderNo := c.Query("production_order_no")
	workstation := c.Query("workstation")
	passStatus := c.Query("pass_status")

	records, total, err := h.engine.GetStationPassRecords(snNo, orderNo, workstation, passStatus, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListProductionLines 获取产线列表
func (h *WMSMESHandler) ListProductionLines(c *gin.Context) {
	lines, err := h.engine.ListProductionLines()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, lines)
}

// ListWorkstations 获取工位列表
func (h *WMSMESHandler) ListWorkstations(c *gin.Context) {
	lineCode := c.Query("line_code")
	stations, err := h.engine.ListWorkstations(lineCode)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stations)
}

// GetDashboardStats 获取看板统计
func (h *WMSMESHandler) GetDashboardStats(c *gin.Context) {
	lineCode := c.Query("line_code")
	stats, err := h.engine.GetDashboardStats(lineCode)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}

// =====================================================
// 测试日志 API
// =====================================================

// CreateTestLog 创建测试日志
func (h *WMSMESHandler) CreateTestLog(c *gin.Context) {
	var req wmsmes.CreateTestLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	log, err := h.engine.CreateTestLog(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, log)
}

// ListTestLogs 获取测试日志列表
func (h *WMSMESHandler) ListTestLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	testType := c.Query("test_type")
	snNo := c.Query("sn_no")
	workstation := c.Query("workstation")
	testResult := c.Query("test_result")

	logs, total, err := h.engine.ListTestLogs(page, pageSize, testType, snNo, workstation, testResult)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetTestLog 获取测试日志详情
func (h *WMSMESHandler) GetTestLog(c *gin.Context) {
	id := c.Param("id")
	log, err := h.engine.GetTestLog(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, log)
}

// =====================================================
// 料站表 (Feeder) API
// =====================================================

// UpsertFeederConfig 创建/更新料站配置
func (h *WMSMESHandler) UpsertFeederConfig(c *gin.Context) {
	var req wmsmes.FeederConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	cfg, err := h.engine.UpsertFeederConfig(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, cfg)
}

// ListFeederConfigs 获取料站配置列表
func (h *WMSMESHandler) ListFeederConfigs(c *gin.Context) {
	bomID := c.Query("bom_id")
	lineID := c.Query("production_line_id")
	stationCode := c.Query("station_code")
	configs, err := h.engine.ListFeederConfigs(bomID, lineID, stationCode)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, configs)
}

// VerifyFeeding 物料校验(防错料)
func (h *WMSMESHandler) VerifyFeeding(c *gin.Context) {
	bomID := c.Query("bom_id")
	lineCode := c.Query("line_code")
	stationCode := c.Query("station_code")
	feederSlot := c.Query("feeder_slot")
	materialCode := c.Query("material_code")
	materialBatchNo := c.Query("material_batch_no")
	pass, msg, err := h.engine.VerifyFeeding(bomID, lineCode, stationCode, feederSlot, materialCode, materialBatchNo)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"pass":    pass,
		"message": msg,
	})
}

// =====================================================
// 物料上料/换料记录 API
// =====================================================

// RecordFeeding 记录上料/换料
func (h *WMSMESHandler) RecordFeeding(c *gin.Context) {
	var req wmsmes.MaterialFeedingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	record, err := h.engine.RecordMaterialFeeding(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, record)
}

// ListFeedingRecords 获取上料记录列表
func (h *WMSMESHandler) ListFeedingRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	orderNo := c.Query("production_order_no")
	lineCode := c.Query("line_code")
	stationCode := c.Query("station_code")
	materialCode := c.Query("material_code")

	records, total, err := h.engine.ListFeedingRecords(page, pageSize, orderNo, lineCode, stationCode, materialCode)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// =====================================================
// 设备数据采集 API
// =====================================================

// RecordEquipmentData 采集设备数据
func (h *WMSMESHandler) RecordEquipmentData(c *gin.Context) {
	var req wmsmes.EquipmentRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	record, err := h.engine.RecordEquipmentData(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, record)
}

// ListEquipmentRecords 获取设备数据记录
func (h *WMSMESHandler) ListEquipmentRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	equipmentID := c.Query("equipment_id")
	status := c.Query("status")
	workstation := c.Query("workstation")

	var startTime, endTime *time.Time
	if st := c.Query("start_time"); st != "" {
		if t, err := time.Parse(time.RFC3339, st); err == nil {
			startTime = &t
		}
	}
	if et := c.Query("end_time"); et != "" {
		if t, err := time.Parse(time.RFC3339, et); err == nil {
			endTime = &t
		}
	}

	records, total, err := h.engine.ListEquipmentRecords(page, pageSize, equipmentID, status, workstation, startTime, endTime)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"items":     records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetEquipmentStatus 获取设备最新状态
func (h *WMSMESHandler) GetEquipmentStatus(c *gin.Context) {
	equipmentID := c.Param("equipmentId")
	record, err := h.engine.GetEquipmentLatestStatus(equipmentID)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	response.OK(c, record)
}

// =====================================================
// 不良代码 API
// =====================================================

// ListDefectCodes 获取不良代码列表
func (h *WMSMESHandler) ListDefectCodes(c *gin.Context) {
	opCode := c.Query("operation_code")
	defectType := c.Query("defect_type")
	defects, err := h.engine.ListDefectCodes(opCode, defectType)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, defects)
}

// =====================================================
// 生产统计报表 API
// =====================================================

// GetProductionStats 获取生产统计
func (h *WMSMESHandler) GetProductionStats(c *gin.Context) {
	lineCode := c.Query("line_code")
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	stats, err := h.engine.GetProductionStats(lineCode, days)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, stats)
}
