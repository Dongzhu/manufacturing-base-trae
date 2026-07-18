package handler

import (
	"fmt"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	sigsvc "github.com/manufacturing-base/backend-go/internal/service/signature"
)

type SignatureHandler struct {
	svc *sigsvc.Service
}

func NewSignatureHandler(svc *sigsvc.Service) *SignatureHandler {
	return &SignatureHandler{svc: svc}
}

// ========== Seal APIs ==========

func (h *SignatureHandler) ListSeals(c *gin.Context) {
	items, err := h.svc.ListSeals(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *SignatureHandler) GetSeal(c *gin.Context) {
	id := paramModelID(c)
	seal, err := h.svc.GetSeal(c.Request.Context(), id)
	if err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "印章不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, seal)
}

func (h *SignatureHandler) GetDefaultSeal(c *gin.Context) {
	seal, err := h.svc.GetDefaultSeal(c.Request.Context())
	if err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "未设置默认印章")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, seal)
}

type SealInput struct {
	SealName  string  `json:"seal_name" binding:"required"`
	SealType  string  `json:"seal_type"`
	IsDefault bool    `json:"is_default"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	PositionX int     `json:"position_x"`
	PositionY int     `json:"position_y"`
	Rotation  float64 `json:"rotation"`
	Opacity   float64 `json:"opacity"`
}

func (h *SignatureHandler) CreateSeal(c *gin.Context) {
	var input SealInput
	if err := c.ShouldBind(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数无效: "+err.Error())
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传印章图片")
		return
	}

	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "无法读取图片")
		return
	}
	defer f.Close()

	seal, err := h.svc.CreateSeal(c.Request.Context(), sigsvc.SealInput{
		SealName:  input.SealName,
		SealType:  input.SealType,
		IsDefault: input.IsDefault,
		Width:     input.Width,
		Height:    input.Height,
		PositionX: input.PositionX,
		PositionY: input.PositionY,
		Rotation:  input.Rotation,
		Opacity:   input.Opacity,
	}, f)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, seal)
}

func (h *SignatureHandler) UpdateSeal(c *gin.Context) {
	id := paramModelID(c)
	var input SealInput
	if err := c.ShouldBind(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数无效")
		return
	}

	var f multipart.File
	if file, err := c.FormFile("image"); err == nil {
		fp, _ := file.Open()
		if fp != nil {
			f = fp
			defer fp.Close()
		}
	}

	seal, err := h.svc.UpdateSeal(c.Request.Context(), id, sigsvc.SealInput{
		SealName:  input.SealName,
		SealType:  input.SealType,
		IsDefault: input.IsDefault,
		Width:     input.Width,
		Height:    input.Height,
		PositionX: input.PositionX,
		PositionY: input.PositionY,
		Rotation:  input.Rotation,
		Opacity:   input.Opacity,
	}, f)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, seal)
}

func (h *SignatureHandler) DeleteSeal(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteSeal(c.Request.Context(), id); err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "印章不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *SignatureHandler) SetDefaultSeal(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.SetDefaultSeal(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *SignatureHandler) GetSealImage(c *gin.Context) {
	id := paramModelID(c)
	data, err := h.svc.GetSealImageBase64(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, map[string]string{"base64": data})
}

// ========== Signature APIs ==========

func (h *SignatureHandler) ListSignatures(c *gin.Context) {
	items, err := h.svc.ListSignatures(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

func (h *SignatureHandler) GetSignature(c *gin.Context) {
	id := paramModelID(c)
	sig, err := h.svc.GetSignature(c.Request.Context(), id)
	if err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "签名不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, sig)
}

func (h *SignatureHandler) CreateSignature(c *gin.Context) {
	signatureName := c.PostForm("signature_name")
	signerName := c.PostForm("signer_name")
	if signatureName == "" || signerName == "" {
		response.Error(c, http.StatusBadRequest, 400, "signature_name和signer_name不能为空")
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传签名图片")
		return
	}

	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "无法读取图片")
		return
	}
	defer f.Close()

	input := sigsvc.SignatureInput{
		SignatureName: signatureName,
		SignerName:    signerName,
		SignerTitle:   c.PostForm("signer_title"),
		SignerID:      c.PostForm("signer_id"),
		IsDefault:     c.PostForm("is_default") == "true",
	}
	if w := c.PostForm("width"); w != "" {
		fmt.Sscanf(w, "%d", &input.Width)
	}
	if h := c.PostForm("height"); h != "" {
		fmt.Sscanf(h, "%d", &input.Height)
	}
	if x := c.PostForm("position_x"); x != "" {
		fmt.Sscanf(x, "%d", &input.PositionX)
	}
	if y := c.PostForm("position_y"); y != "" {
		fmt.Sscanf(y, "%d", &input.PositionY)
	}

	sig, err := h.svc.CreateSignature(c.Request.Context(), input, f)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, sig)
}

func (h *SignatureHandler) DeleteSignature(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeleteSignature(c.Request.Context(), id); err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "签名不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *SignatureHandler) SetDefaultSignature(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.SetDefaultSignature(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nil)
}

// ========== Position APIs ==========

func (h *SignatureHandler) ListPositions(c *gin.Context) {
	entityType := c.Query("entity_type")
	items, err := h.svc.ListPositions(c.Request.Context(), entityType)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, items)
}

type PositionInput struct {
	EntityType   string    `json:"entity_type" binding:"required"`
	DocumentType string    `json:"document_type"`
	SealID       *model.ID `json:"seal_id"`
	SignatureID  *model.ID `json:"signature_id"`
	PositionX    int       `json:"position_x"`
	PositionY    int       `json:"position_y"`
	PageNumber   int       `json:"page_number"`
	Sequence     int       `json:"sequence"`
	IsEnabled    bool      `json:"is_enabled"`
}

func (h *SignatureHandler) UpsertPosition(c *gin.Context) {
	var input PositionInput
	if err := c.ShouldBind(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数无效")
		return
	}
	pos, err := h.svc.UpsertPosition(c.Request.Context(), sigsvc.PositionInput{
		EntityType:   input.EntityType,
		DocumentType: input.DocumentType,
		SealID:       input.SealID,
		SignatureID:  input.SignatureID,
		PositionX:    input.PositionX,
		PositionY:    input.PositionY,
		PageNumber:   input.PageNumber,
		Sequence:     input.Sequence,
		IsEnabled:    input.IsEnabled,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, pos)
}

func (h *SignatureHandler) DeletePosition(c *gin.Context) {
	id := paramModelID(c)
	if err := h.svc.DeletePosition(c.Request.Context(), id); err != nil {
		if err == sigsvc.ErrNotFound {
			response.Error(c, http.StatusNotFound, 404, "位置配置不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, nil)
}
