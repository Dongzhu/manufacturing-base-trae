package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
)

// ===== M5: 合同详情（含签约方/标的/签署记录） =====

func (h *ContractHandler) GetDetail(c *gin.Context) {
	id := paramModelID(c)
	ct, err := h.svc.GetDetail(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

// ===== M5: 合同正文编辑 =====

type updateContractBodyReq struct {
	BodyHTML string `json:"body_html"`
	Subject  string `json:"subject"`
}

func (h *ContractHandler) UpdateBody(c *gin.Context) {
	id := paramModelID(c)
	var req updateContractBodyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	ct, err := h.svc.UpdateBody(c.Request.Context(), id, req.BodyHTML, req.Subject)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

// ===== M5: 合同签约方 CRUD =====

func (h *ContractHandler) ListParties(c *gin.Context) {
	id := paramModelID(c)
	parties, err := h.svc.ListParties(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, parties)
}

func (h *ContractHandler) AddParty(c *gin.Context) {
	id := paramModelID(c)
	var req contractsvc.PartyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	party, err := h.svc.AddParty(c.Request.Context(), id, req)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, party)
}

func (h *ContractHandler) UpdateParty(c *gin.Context) {
	contractID := paramModelID(c)
	partyID := paramModelIDNamed(c, "party_id")
	var req contractsvc.PartyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	party, err := h.svc.UpdateParty(c.Request.Context(), contractID, partyID, req)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, party)
}

func (h *ContractHandler) DeleteParty(c *gin.Context) {
	contractID := paramModelID(c)
	partyID := paramModelIDNamed(c, "party_id")
	if err := h.svc.DeleteParty(c.Request.Context(), contractID, partyID); err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ===== M5: 合同标的清单 CRUD =====

func (h *ContractHandler) ListItems(c *gin.Context) {
	id := paramModelID(c)
	items, err := h.svc.ListItems(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, items)
}

func (h *ContractHandler) AddItem(c *gin.Context) {
	id := paramModelID(c)
	var req contractsvc.ItemInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	item, err := h.svc.AddItem(c.Request.Context(), id, req)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *ContractHandler) UpdateItem(c *gin.Context) {
	contractID := paramModelID(c)
	itemID := paramModelIDNamed(c, "item_id")
	var req contractsvc.ItemInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	item, err := h.svc.UpdateItem(c.Request.Context(), contractID, itemID, req)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, item)
}

func (h *ContractHandler) DeleteItem(c *gin.Context) {
	contractID := paramModelID(c)
	itemID := paramModelIDNamed(c, "item_id")
	if err := h.svc.DeleteItem(c.Request.Context(), contractID, itemID); err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ===== M5: 合同电子签署 =====

func (h *ContractHandler) StartSign(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ct, err := h.svc.StartSign(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

func (h *ContractHandler) GetSignStatus(c *gin.Context) {
	id := paramModelID(c)
	status, err := h.svc.GetSignStatus(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, status)
}

func (h *ContractHandler) FinishSign(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ct, err := h.svc.FinishSign(c.Request.Context(), id, model.ID(userID))
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

func (h *ContractHandler) ListSignatures(c *gin.Context) {
	id := paramModelID(c)
	sigs, err := h.svc.ListSignatures(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, sigs)
}

// ===== M5: 合同模板变量 =====

func (h *ContractHandler) ListTemplateVars(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	vars, err := h.svc.ListTemplateVars(c.Request.Context(), templateID)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, vars)
}

func (h *ContractHandler) AddTemplateVar(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	var req contractsvc.TemplateVarInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	v, err := h.svc.AddTemplateVar(c.Request.Context(), templateID, req)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, v)
}

func (h *ContractHandler) DeleteTemplateVar(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	varID := paramModelIDNamed(c, "var_id")
	if err := h.svc.DeleteTemplateVar(c.Request.Context(), templateID, varID); err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

type updateTemplateVarsReq struct {
	Vars []contractsvc.TemplateVarInput `json:"vars"`
}

func (h *ContractHandler) UpdateTemplateVars(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	var req updateTemplateVarsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.UpdateTemplateVars(c.Request.Context(), templateID, req.Vars); err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// ===== M5: 模板发布/废弃 =====

func (h *ContractHandler) PublishTemplate(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	tpl, err := h.svc.PublishTemplate(c.Request.Context(), templateID)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, tpl)
}

func (h *ContractHandler) DeprecateTemplate(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	tpl, err := h.svc.DeprecateTemplate(c.Request.Context(), templateID)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, tpl)
}

// ===== M5: 模板渲染 =====

func (h *ContractHandler) RenderTemplate(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	var req struct {
		Variables map[string]string `json:"variables"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	result, err := h.svc.RenderTemplate(c.Request.Context(), contractsvc.RenderInput{
		TemplateID: templateID,
		Variables:  req.Variables,
	})
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, result)
}

// ===== M5: 从模板创建合同 =====

func (h *ContractHandler) CreateFromTemplate(c *gin.Context) {
	templateID := paramModelIDNamed(c, "template_id")
	var req struct {
		Variables map[string]string `json:"variables"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	ct, err := h.svc.CreateFromTemplate(c.Request.Context(), templateID, req.Variables, model.ID(userID))
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, ct)
}

// ===== M5: 活跃模板列表 =====

func (h *ContractHandler) ListActiveTemplates(c *gin.Context) {
	contractType := c.Query("contract_type")
	templates, err := h.svc.ListActiveTemplates(c.Request.Context(), contractType)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, templates)
}

// 确保错误处理覆盖
var _ = errors.New
