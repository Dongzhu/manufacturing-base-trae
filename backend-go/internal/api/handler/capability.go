package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/domain/capability"
)

type CapabilityHandler struct{}

func NewCapabilityHandler() *CapabilityHandler {
	return &CapabilityHandler{}
}

func (h *CapabilityHandler) ListEntities(c *gin.Context) {
	response.OK(c, capability.Registry)
}

func (h *CapabilityHandler) GetEntity(c *gin.Context) {
	key := c.Param("key")
	if ent, ok := capability.Get(key); ok {
		response.OK(c, ent)
		return
	}
	response.Error(c, http.StatusNotFound, 404, "未知实体类型")
}
