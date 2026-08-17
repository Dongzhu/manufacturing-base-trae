package handler

import (
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"gorm.io/gorm"
)

const Version = "0.8.0"

type HealthHandler struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewHealthHandler(db *gorm.DB, c *cache.Cache) *HealthHandler {
	return &HealthHandler{db: db, cache: c}
}

func (h *HealthHandler) Get(c *gin.Context) {
	dbStatus := "connected"
	var dbDetail *gin.H
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil {
			dbStatus = "error"
			dbDetail = &gin.H{"error": err.Error()}
		} else if err := sqlDB.Ping(); err != nil {
			dbStatus = "disconnected"
			dbDetail = &gin.H{"error": "ping failed"}
		} else {
			// 获取连接池统计
			stats := sqlDB.Stats()
			dbDetail = &gin.H{
				"max_open_connections": stats.MaxOpenConnections,
				"open_connections":     stats.OpenConnections,
				"in_use":              stats.InUse,
				"idle":                stats.Idle,
				"wait_count":          stats.WaitCount,
				"wait_duration_ms":    stats.WaitDuration.Milliseconds(),
				"max_idle_closed":     stats.MaxIdleClosed,
				"max_lifetime_closed": stats.MaxLifetimeClosed,
			}
		}
	} else {
		dbStatus = "not_configured"
	}
	
	cacheStatus := "not_configured"
	cacheDetail := ""
	if h.cache != nil {
		cacheStatus = h.cache.Status(c.Request.Context())
		if cacheStatus == "connected" {
			cacheDetail = "Redis healthy"
		} else {
			cacheDetail = "Redis unavailable - running in degraded mode"
		}
	}
	
	// Go runtime 统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	response.OK(c, gin.H{
		"status":   "ok",
		"version":  Version,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"database": gin.H{
			"status": dbStatus,
			"detail": dbDetail,
		},
		"cache": gin.H{
			"status": cacheStatus,
			"detail": cacheDetail,
		},
		"runtime": gin.H{
			"goroutines":  runtime.NumGoroutine(),
			"memory_mb":   m.Alloc / 1024 / 1024,
			"go_version":  runtime.Version(),
			"num_cpu":     runtime.NumCPU(),
		},
	})
}
