package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	docsvc "github.com/manufacturing-base/backend-go/internal/service/document"
	ocrsvc "github.com/manufacturing-base/backend-go/internal/service/ocr"
)

type FilesHandler struct {
	doc *docsvc.Service
	ocr *ocrsvc.Service
}

func NewFilesHandler(doc *docsvc.Service, ocr *ocrsvc.Service) *FilesHandler {
	return &FilesHandler{doc: doc, ocr: ocr}
}

func (h *FilesHandler) Upload(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	entityType := c.PostForm("entity_type")
	entityIDStr := c.PostForm("entity_id")
	category := c.DefaultPostForm("category", "attachment")
	entityID := model.ID(entityIDStr)
	if entityID.IsEmpty() || entityType == "" {
		response.Error(c, http.StatusBadRequest, 400, "entity_type 和 entity_id 必填")
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传文件")
		return
	}
	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无法读取文件")
		return
	}
	defer f.Close()

	mime := file.Header.Get("Content-Type")
	if mime == "" {
		mime = "application/octet-stream"
	}
	doc, err := h.doc.Upload(c.Request.Context(), docsvc.UploadInput{
		OriginalName: file.Filename,
		MimeType:     mime,
		EntityType:   entityType,
		EntityID:     entityID,
		Category:     category,
		IsBackup:     true,
		UserID:       model.ID(userID),
		Reader:       f,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, doc)
}

func (h *FilesHandler) List(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")
	entityID := model.ID(entityIDStr)
	if entityID.IsEmpty() || entityType == "" {
		response.Error(c, http.StatusBadRequest, 400, "参数无效")
		return
	}
	files, err := h.doc.ListByEntity(c.Request.Context(), entityType, entityID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, files)
}

func (h *FilesHandler) Download(c *gin.Context) {
	id := paramModelID(c)
	doc, reader, err := h.doc.Open(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, docsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	defer reader.Close()
	c.Header("Content-Disposition", contentDisposition("inline", doc.OriginalName))
	c.DataFromReader(http.StatusOK, doc.FileSize, doc.MimeType, reader, nil)
}

func (h *FilesHandler) OCRExtract(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传报告文件")
		return
	}
	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无法读取文件")
		return
	}
	defer f.Close()

	mime := file.Header.Get("Content-Type")
	result, err := h.ocr.ExtractReader(file.Filename, mime, f)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.OK(c, result)
}
