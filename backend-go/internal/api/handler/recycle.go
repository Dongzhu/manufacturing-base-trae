package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

type RecycleHandler struct {
	db *gorm.DB
}

func NewRecycleHandler(db *gorm.DB) *RecycleHandler {
	return &RecycleHandler{db: db}
}

type RestoreRequest struct {
	ID     string `json:"id" binding:"required"`
	Entity string `json:"entity" binding:"required"`
}

type RestoreResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type RecycleItem struct {
	ID        string     `json:"id"`
	Entity    string     `json:"entity"`
	DocNo     string     `json:"doc_no"`
	Name      string     `json:"name"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func deletedAtToPtr(da gorm.DeletedAt) *time.Time {
	if da.Valid {
		t := da.Time
		return &t
	}
	return nil
}

func (h *RecycleHandler) ListDeleted(c *gin.Context) {
	entity := c.Query("entity")

	var items []RecycleItem

	switch entity {
	case "purchase_orders":
		var orders []model.PurchaseOrder
		if err := h.db.Unscoped().Where("deleted_at IS NOT NULL").Find(&orders).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		for _, o := range orders {
			items = append(items, RecycleItem{
				ID:        o.ID.String(),
				Entity:    "purchase_orders",
				DocNo:     o.PurchaseOrderNo,
				Name:      "",
				DeletedAt: deletedAtToPtr(o.DeletedAt),
			})
		}
	case "production_orders":
		var orders []model.ProductionOrder
		if err := h.db.Unscoped().Where("deleted_at IS NOT NULL").Find(&orders).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		for _, o := range orders {
			items = append(items, RecycleItem{
				ID:        o.ID.String(),
				Entity:    "production_orders",
				DocNo:     o.ProductionOrderNo,
				Name:      "",
				DeletedAt: deletedAtToPtr(o.DeletedAt),
			})
		}
	case "suppliers":
		var suppliers []model.Supplier
		if err := h.db.Unscoped().Where("deleted_at IS NOT NULL").Find(&suppliers).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		for _, s := range suppliers {
			items = append(items, RecycleItem{
				ID:        s.ID.String(),
				Entity:    "suppliers",
				DocNo:     s.Code,
				Name:      s.Name,
				DeletedAt: deletedAtToPtr(s.DeletedAt),
			})
		}
	case "materials":
		var materials []model.Material
		if err := h.db.Unscoped().Where("deleted_at IS NOT NULL").Find(&materials).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		for _, m := range materials {
			items = append(items, RecycleItem{
				ID:        m.ID.String(),
				Entity:    "materials",
				DocNo:     m.Code,
				Name:      m.Name,
				DeletedAt: deletedAtToPtr(m.DeletedAt),
			})
		}
	case "products":
		var products []model.Product
		if err := h.db.Unscoped().Where("deleted_at IS NOT NULL").Find(&products).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, err.Error())
			return
		}
		for _, p := range products {
			items = append(items, RecycleItem{
				ID:        p.ID.String(),
				Entity:    "products",
				DocNo:     p.Code,
				Name:      p.Name,
				DeletedAt: deletedAtToPtr(p.DeletedAt),
			})
		}
	default:
		response.Error(c, http.StatusBadRequest, 400, "不支持的实体类型")
		return
	}

	response.OK(c, items)
}

func (h *RecycleHandler) Restore(c *gin.Context) {
	var req RestoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}

	id := model.NewID(req.ID)
	result := RestoreResult{}

	switch req.Entity {
	case "purchase_orders":
		if err := h.db.Unscoped().Model(&model.PurchaseOrder{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
			result.Success = false
			result.Message = err.Error()
		} else {
			result.Success = true
			result.Message = "恢复成功"
		}
	case "production_orders":
		if err := h.db.Unscoped().Model(&model.ProductionOrder{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
			result.Success = false
			result.Message = err.Error()
		} else {
			result.Success = true
			result.Message = "恢复成功"
		}
	case "suppliers":
		if err := h.db.Unscoped().Model(&model.Supplier{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
			result.Success = false
			result.Message = err.Error()
		} else {
			result.Success = true
			result.Message = "恢复成功"
		}
	case "materials":
		if err := h.db.Unscoped().Model(&model.Material{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
			result.Success = false
			result.Message = err.Error()
		} else {
			result.Success = true
			result.Message = "恢复成功"
		}
	case "products":
		if err := h.db.Unscoped().Model(&model.Product{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
			result.Success = false
			result.Message = err.Error()
		} else {
			result.Success = true
			result.Message = "恢复成功"
		}
	default:
		response.Error(c, http.StatusBadRequest, 400, "不支持的实体类型")
		return
	}

	response.OK(c, result)
}