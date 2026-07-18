package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	dataiosvc "github.com/manufacturing-base/backend-go/internal/service/dataio"
)

type DataIOHandler struct {
	svc *dataiosvc.Service
}

func NewDataIOHandler(svc *dataiosvc.Service) *DataIOHandler {
	return &DataIOHandler{svc: svc}
}

func (h *DataIOHandler) ListEntities(c *gin.Context) {
	response.OK(c, dataiosvc.Registry)
}

func (h *DataIOHandler) DownloadTemplate(c *gin.Context) {
	entity := c.Param("entity")
	data, fileName, contentType, err := h.svc.GenerateTemplate(entity)
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	c.Header("Content-Disposition", contentDisposition("attachment", fileName))
	c.Data(http.StatusOK, contentType, data)
}

func (h *DataIOHandler) Export(c *gin.Context) {
	entity := c.Param("entity")
	format := c.DefaultQuery("format", "csv")
	filter := dataiosvc.ParseExportFilter(c.Request.URL.Query())
	data, fileName, contentType, err := h.svc.Export(c.Request.Context(), entity, format, filter)
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	c.Header("Content-Disposition", contentDisposition("attachment", fileName))
	c.Data(http.StatusOK, contentType, data)
}

func (h *DataIOHandler) Import(c *gin.Context) {
	entity := c.Param("entity")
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
	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无法读取文件")
		return
	}
	defer f.Close()

	result, err := h.svc.Import(c.Request.Context(), entity, f, model.ID(userID))
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *DataIOHandler) BatchExport(c *gin.Context) {
	entity := c.Param("entity")
	format := c.DefaultQuery("format", "csv")
	filter := dataiosvc.ParseExportFilter(c.Request.URL.Query())
	data, fileName, contentType, err := h.svc.Export(c.Request.Context(), entity, format, filter)
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	c.Header("Content-Disposition", contentDisposition("attachment", fileName))
	c.Data(http.StatusOK, contentType, data)
}

func (h *DataIOHandler) BatchImport(c *gin.Context) {
	entity := c.Param("entity")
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
	f, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无法读取文件")
		return
	}
	defer f.Close()

	result, err := h.svc.BatchImport(c.Request.Context(), entity, f, model.ID(userID))
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *DataIOHandler) BatchOperate(c *gin.Context) {
	entity := c.Param("entity")
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}

	var req struct {
		Action string   `json:"action"`
		IDs    []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数错误")
		return
	}

	result, err := h.svc.BatchOperate(c.Request.Context(), entity, req.Action, req.IDs, model.ID(userID))
	if err != nil {
		writeDataIOErr(c, err)
		return
	}
	response.OK(c, result)
}

func writeDataIOErr(c *gin.Context, err error) {
	if errors.Is(err, dataiosvc.ErrUnsupported) {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, 500, err.Error())
}
