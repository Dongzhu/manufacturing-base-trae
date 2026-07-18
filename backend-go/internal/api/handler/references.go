package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	refsvc "github.com/manufacturing-base/backend-go/internal/service/references"
)

type ReferencesHandler struct {
	svc *refsvc.Service
}

func NewReferencesHandler(svc *refsvc.Service) *ReferencesHandler {
	return &ReferencesHandler{svc: svc}
}

func (h *ReferencesHandler) MaterialReferences(c *gin.Context) {
	id := paramModelID(c)
	result, err := h.svc.MaterialReferences(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, refsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ReferencesHandler) SupplierReferences(c *gin.Context) {
	id := paramModelID(c)
	result, err := h.svc.SupplierReferences(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, refsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}

func (h *ReferencesHandler) CustomerReferences(c *gin.Context) {
	id := paramModelID(c)
	result, err := h.svc.CustomerReferences(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, refsvc.ErrNotFound) {
			response.Error(c, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, result)
}
