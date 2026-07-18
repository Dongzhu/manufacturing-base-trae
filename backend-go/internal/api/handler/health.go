package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"gorm.io/gorm"
)

const Version = "0.7.2"

type HealthHandler struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewHealthHandler(db *gorm.DB, c *cache.Cache) *HealthHandler {
	return &HealthHandler{db: db, cache: c}
}

func (h *HealthHandler) Get(c *gin.Context) {
	dbStatus := "connected"
	if h.db != nil {
		if sqlDB, err := h.db.DB(); err != nil || sqlDB.Ping() != nil {
			dbStatus = "disconnected"
		}
	} else {
		dbStatus = "not_configured"
	}
	cacheStatus := "not_configured"
	if h.cache != nil {
		cacheStatus = h.cache.Status(c.Request.Context())
	}
	response.OK(c, gin.H{
		"status":   "ok",
		"version":  Version,
		"database": dbStatus,
		"cache":    cacheStatus,
	})
}
