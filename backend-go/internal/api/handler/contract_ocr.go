package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	contractsvc "github.com/manufacturing-base/backend-go/internal/service/contract"
)

// ===== M6: 纸质合同扫描 + OCR 结构化 =====

// ScanUpload 纸质合同扫描上传
func (h *ContractHandler) ScanUpload(c *gin.Context) {
	id := paramModelID(c)
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传文件")
		return
	}

	content, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "文件打开失败")
		return
	}
	defer content.Close()

	buf := make([]byte, file.Size)
	if _, err := content.Read(buf); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "文件读取失败")
		return
	}

	result, err := h.svc.ScanUpload(c.Request.Context(), contractsvc.ScanUploadInput{
		ContractID: id,
		FileName:   file.Filename,
		MimeType:   file.Header.Get("Content-Type"),
		Content:    buf,
		UserID:     model.ID(userID),
	})
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, result)
}

// ListOCRResults 列出合同 OCR 结果
func (h *ContractHandler) ListOCRResults(c *gin.Context) {
	id := paramModelID(c)
	results, err := h.svc.ListOCRResults(c.Request.Context(), id)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, results)
}

// GetOCRResult 获取 OCR 结果详情
func (h *ContractHandler) GetOCRResult(c *gin.Context) {
	ocrID := paramModelIDNamed(c, "ocr_id")
	result, err := h.svc.GetOCRResult(c.Request.Context(), ocrID)
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, result)
}

// ApplyOCRResult 将 OCR 结构化结果应用到合同
func (h *ContractHandler) ApplyOCRResult(c *gin.Context) {
	ocrID := paramModelIDNamed(c, "ocr_id")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	contract, err := h.svc.ApplyOCRResult(c.Request.Context(), ocrID, model.ID(userID))
	if err != nil {
		writeContractErr(c, err)
		return
	}
	response.OK(c, contract)
}
