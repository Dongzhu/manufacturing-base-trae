package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	projsvc "github.com/manufacturing-base/backend-go/internal/service/project"
)

type ProjectHandler struct {
	svc *projsvc.Service
}

func NewProjectHandler(svc *projsvc.Service) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

func (h *ProjectHandler) ListProjects(c *gin.Context) {
	q := pageFromCtx(c)
	result, err := h.svc.ListProjects(c.Request.Context(), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ProjectHandler) GetProjectTree(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	nodes, err := h.svc.GetProjectTree(c.Request.Context(), projsvc.TreeQuery{
		Search: c.Query("q"),
		Status: c.Query("status"),
		Limit:  limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nodes)
}

func (h *ProjectHandler) SearchScope(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	hits, err := h.svc.SearchScope(c.Request.Context(), c.Query("q"), limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, hits)
}

func (h *ProjectHandler) GetProject(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	p, err := h.svc.GetProject(c.Request.Context(), id)
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, p)
}

type createProjectReq struct {
	Code            string  `json:"code" binding:"required"`
	Name            string  `json:"name" binding:"required"`
	Customer        string  `json:"customer" binding:"required"`
	FlowLineID      string  `json:"flow_line_id"`
	Remark          string  `json:"remark"`
	ParentProjectID *string `json:"parent_project_id"`
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req createProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var parentID *model.ID
	if req.ParentProjectID != nil && *req.ParentProjectID != "" {
		id := model.NewID(*req.ParentProjectID)
		parentID = &id
	}
	p, err := h.svc.CreateProject(c.Request.Context(), projsvc.CreateProjectInput{
		Code: req.Code, Name: req.Name, Customer: req.Customer,
		FlowLineID: req.FlowLineID, Remark: req.Remark,
		ParentProjectID: parentID, UserID: model.ID(userID),
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, p)
}

type updateProjectReq struct {
	Name            *string `json:"name"`
	Customer        *string `json:"customer"`
	FlowLineID      *string `json:"flow_line_id"`
	Remark          *string `json:"remark"`
	CurrentStage    *string `json:"current_stage"`
	ParentProjectID *string `json:"parent_project_id"`
	ClearParent     bool    `json:"clear_parent"`
}

func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req updateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	var parentID *model.ID
	if req.ParentProjectID != nil && *req.ParentProjectID != "" {
		pid := model.NewID(*req.ParentProjectID)
		parentID = &pid
	}
	p, err := h.svc.UpdateProject(c.Request.Context(), id, projsvc.UpdateProjectInput{
		Name: req.Name, Customer: req.Customer, FlowLineID: req.FlowLineID,
		Remark: req.Remark, CurrentStage: req.CurrentStage,
		ParentProjectID: parentID, ClearParent: req.ClearParent,
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteProject(c.Request.Context(), id); err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProjectHandler) ListProjectRelations(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	rels, err := h.svc.ListProjectRelations(c.Request.Context(), id)
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, rels)
}

type addRelationReq struct {
	TargetProjectID string `json:"target_project_id" binding:"required"`
	RelationType    string `json:"relation_type"`
	Remark          string `json:"remark"`
}

func (h *ProjectHandler) AddProjectRelation(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req addRelationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	rel, err := h.svc.AddProjectRelation(c.Request.Context(), id, projsvc.AddRelationInput{
		TargetProjectID: model.NewID(req.TargetProjectID),
		RelationType:    req.RelationType,
		Remark:          req.Remark,
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, rel)
}

func (h *ProjectHandler) DeleteProjectRelation(c *gin.Context) {
	projectID := paramModelID(c)
	relID := paramModelIDNamed(c, "relId")
	if projectID.IsEmpty() || relID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteProjectRelation(c.Request.Context(), projectID, relID); err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

func (h *ProjectHandler) ListBatches(c *gin.Context) {
	q := pageFromCtx(c)
	result, err := h.svc.ListBatches(c.Request.Context(), q, c.Query("project_id"), c.Query("lifecycle"))
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *ProjectHandler) GetBatch(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	b, err := h.svc.GetBatch(c.Request.Context(), id)
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, b)
}

type createBatchReq struct {
	ProjectID    string  `json:"project_id" binding:"required"`
	LotNo        string  `json:"lot_no" binding:"required"`
	MaterialName string  `json:"material_name" binding:"required"`
	MaterialID   *string `json:"material_id"`
	Quantity     float64 `json:"quantity" binding:"required"`
	Unit         string  `json:"unit"`
	FlowLineID   string  `json:"flow_line_id"`
	CurrentStage string  `json:"current_stage"`
	Remark       string  `json:"remark"`
}

func (h *ProjectHandler) CreateBatch(c *gin.Context) {
	var req createBatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	var materialID *model.ID
	if req.MaterialID != nil && *req.MaterialID != "" {
		id := model.NewID(*req.MaterialID)
		materialID = &id
	}
	b, err := h.svc.CreateBatch(c.Request.Context(), projsvc.CreateBatchInput{
		ProjectID: model.NewID(req.ProjectID), LotNo: req.LotNo, MaterialName: req.MaterialName,
		MaterialID: materialID, Quantity: req.Quantity, Unit: req.Unit,
		FlowLineID: req.FlowLineID, CurrentStage: req.CurrentStage, Remark: req.Remark,
		UserID: model.ID(userID),
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, b)
}

type updateBatchReq struct {
	LotNo        *string  `json:"lot_no"`
	MaterialName *string  `json:"material_name"`
	Quantity     *float64 `json:"quantity"`
	FlowLineID   *string  `json:"flow_line_id"`
	CurrentStage *string  `json:"current_stage"`
	Remark       *string  `json:"remark"`
}

func (h *ProjectHandler) UpdateBatch(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req updateBatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	b, err := h.svc.UpdateBatch(c.Request.Context(), id, projsvc.UpdateBatchInput{
		LotNo: req.LotNo, Quantity: req.Quantity,
		FlowLineID: req.FlowLineID, CurrentStage: req.CurrentStage, Remark: req.Remark,
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, b)
}

func (h *ProjectHandler) DeleteBatch(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteBatch(c.Request.Context(), id); err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

type advanceBatchReq struct {
	Stage string `json:"stage" binding:"required"`
}

func (h *ProjectHandler) AdvanceBatch(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req advanceBatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	b, err := h.svc.AdvanceBatchStage(c.Request.Context(), id, req.Stage, model.ID(userID))
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, b)
}

type splitPartReq struct {
	Quantity     float64 `json:"quantity" binding:"required"`
	LotNo        string  `json:"lot_no"`
	FlowLineID   string  `json:"flow_line_id"`
	CurrentStage string  `json:"current_stage"`
}

type splitBatchReq struct {
	Splits []splitPartReq `json:"splits" binding:"required,min=2"`
}

func (h *ProjectHandler) SplitBatch(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req splitBatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	parts := make([]projsvc.SplitPart, len(req.Splits))
	for i, sp := range req.Splits {
		parts[i] = projsvc.SplitPart{
			Quantity: sp.Quantity, LotNo: sp.LotNo,
			FlowLineID: sp.FlowLineID, CurrentStage: sp.CurrentStage,
		}
	}
	result, err := h.svc.SplitBatch(c.Request.Context(), id, parts, model.ID(userID))
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, result)
}

type mergeBatchesReq struct {
	SourceBatchIDs  []string `json:"source_batch_ids" binding:"required,min=1"`
	TargetProjectID string   `json:"target_project_id" binding:"required"`
	LotNo           string   `json:"lot_no" binding:"required"`
	MaterialName    string   `json:"material_name"`
	FlowLineID      string   `json:"flow_line_id"`
	CurrentStage    string   `json:"current_stage"`
	Remark          string   `json:"remark"`
}

func (h *ProjectHandler) MergeBatches(c *gin.Context) {
	var req mergeBatchesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	result, err := h.svc.MergeBatches(c.Request.Context(), projsvc.MergeInput{
		SourceBatchIDs: modelIDsFromStrings(req.SourceBatchIDs),
		TargetProjectID: model.NewID(req.TargetProjectID),
		LotNo: req.LotNo, MaterialName: req.MaterialName, FlowLineID: req.FlowLineID,
		CurrentStage: req.CurrentStage, Remark: req.Remark, UserID: model.ID(userID),
	})
	if err != nil {
		writeProjectErr(c, err)
		return
	}
	response.OK(c, result)
}

func writeProjectErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, projsvc.ErrNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, projsvc.ErrConflict):
		response.Error(c, http.StatusConflict, 409, err.Error())
	case errors.Is(err, projsvc.ErrInvalidState), errors.Is(err, projsvc.ErrInvalidInput):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}
