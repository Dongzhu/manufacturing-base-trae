package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
)

// ===== M7: 合同归档 + 电子档案 =====
// 依据 GB/T 18894-2016《电子文件归档与电子档案管理规范》
// 四性: 真实性/完整性/可用性/安全性
// SM2 数字签名: 依据 GB/T 39786-2021

// ArchiveContract 归档合同
// POST /contracts/:id/archive
func (h *ContractHandler) ArchiveContract(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	var req struct {
		FondCode        string `json:"fond_code"`         // 全宗号
		CategoryCode    string `json:"category_code"`     // 分类号
		RetentionPeriod int    `json:"retention_period"`  // 保管期限（年）
		ArchiveFormat   string `json:"archive_format"`    // ofd/pdf/xml
	}
	_ = c.ShouldBindJSON(&req)

	archive, err := h.svc.Archive(c.Request.Context(), contractsvc.ArchiveInput{
		ContractID:      id,
		FondCode:        req.FondCode,
		CategoryCode:    req.CategoryCode,
		RetentionPeriod: req.RetentionPeriod,
		ArchiveFormat:   req.ArchiveFormat,
		UserID:          model.ID(userID),
	})
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, archive)
}

// GetContractArchive 获取合同归档详情
// GET /contracts/:id/archive
func (h *ContractHandler) GetContractArchive(c *gin.Context) {
	id := paramModelID(c)
	archive, err := h.svc.GetArchive(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, archive)
}

// ListArchives 列出归档记录
// GET /contracts/archives?year=&fond_code=
func (h *ContractHandler) ListArchives(c *gin.Context) {
	year, _ := strconv.Atoi(c.DefaultQuery("year", "0"))
	fondCode := c.Query("fond_code")
	archives, err := h.svc.ListArchives(c.Request.Context(), year, fondCode)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, archives)
}

// DestroyArchive 销毁归档（超过保管期限后）
// POST /contracts/archives/:archive_id/destroy
func (h *ContractHandler) DestroyArchive(c *gin.Context) {
	archiveID := paramModelIDNamed(c, "archive_id")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请填写销毁原因")
		return
	}

	archive, err := h.svc.DestroyArchive(c.Request.Context(), archiveID, req.Reason, model.ID(userID))
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, archive)
}

// GetArchiveStats 归档统计
// GET /contracts/archives/stats
func (h *ContractHandler) GetArchiveStats(c *gin.Context) {
	stats, err := h.svc.GetArchiveStats(c.Request.Context())
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, stats)
}
