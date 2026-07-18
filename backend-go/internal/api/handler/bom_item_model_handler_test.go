package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

// TestUpdateTransform_Success 验证 position/rotation/scale/color_override 都被正确写入
func TestUpdateTransform_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewBOMItemModelHandler(testutil.NewTestDB(t))
	bom := model.BOM{ID: model.NewUUID(), BomNo: "BOM-T-2", Version: "1.0", IsActive: true}
	if err := h.db.Create(&bom).Error; err != nil {
		t.Fatalf("seed bom: %v", err)
	}
	seedItem := model.BOMItem{ID: model.NewUUID(), BOMID: bom.ID, MaterialID: model.NewUUID(), ItemNo: "IT1", ItemType: "part", MakeOrBuy: "buy"}
	if err := h.db.Create(&seedItem).Error; err != nil {
		t.Fatalf("seed item: %v", err)
	}
	asset := model.ModelAsset{ID: model.NewUUID(), AssetNo: "M1", Name: "m", Category: "c", Industry: "i", CurrentVersion: 1, Status: "active"}
	if err := h.db.Create(&asset).Error; err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	seedBinding := model.BOMItemModel{ID: model.NewUUID(), BOMItemID: seedItem.ID, ModelAssetID: asset.ID, Version: 1, IsActive: true}
	if err := h.db.Create(&seedBinding).Error; err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.PUT("/api/v1/bom-items/:itemId/model/transform", h.UpdateTransform)

	payload := map[string]any{
		"position":       []float64{1.5, -2.0, 0.3},
		"rotation":       []float64{0.1, 0.2, 0.3},
		"scale":          []float64{1.0, 1.0, 1.0},
		"color_override": "#ffaa00",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/bom-items/"+seedItem.ID.String()+"/model/transform", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got model.BOMItemModel
	if err := h.db.First(&got, "bom_item_id = ? AND is_active = TRUE", seedItem.ID).Error; err != nil {
		t.Fatalf("query: %v", err)
	}
	if got.Position == nil || got.Rotation == nil || got.Scale == nil {
		t.Fatalf("transform fields not set: %+v", got)
	}
	if got.ColorOverride != "#ffaa00" {
		t.Fatalf("color_override = %q, want %q", got.ColorOverride, "#ffaa00")
	}
	if got.LockVersion <= seedBinding.LockVersion {
		t.Fatalf("lock_version not incremented: got=%d before=%d", got.LockVersion, seedBinding.LockVersion)
	}
}

// TestUpdateTransform_NotFound 当没有激活绑定时返回 404
func TestUpdateTransform_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewBOMItemModelHandler(testutil.NewTestDB(t))
	bom := model.BOM{ID: model.NewUUID(), BomNo: "BOM-X", Version: "1.0", IsActive: true}
	if err := h.db.Create(&bom).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}
	orphan := model.BOMItem{ID: model.NewUUID(), BOMID: bom.ID, MaterialID: model.NewUUID(), ItemNo: "O1", ItemType: "part", MakeOrBuy: "buy"}
	if err := h.db.Create(&orphan).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.PUT("/api/v1/bom-items/:itemId/model/transform", h.UpdateTransform)

	payload := map[string]any{"position": []float64{0, 0, 0}}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/bom-items/"+orphan.ID.String()+"/model/transform", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestUpdateTransform_InvalidLength 验证错误长度的 position 数组返回 400
func TestUpdateTransform_InvalidLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewBOMItemModelHandler(testutil.NewTestDB(t))
	bom := model.BOM{ID: model.NewUUID(), BomNo: "BOM-Y", Version: "1.0", IsActive: true}
	if err := h.db.Create(&bom).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}
	item := model.BOMItem{ID: model.NewUUID(), BOMID: bom.ID, MaterialID: model.NewUUID(), ItemNo: "Y1", ItemType: "part", MakeOrBuy: "buy"}
	if err := h.db.Create(&item).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}
	asset := model.ModelAsset{ID: model.NewUUID(), AssetNo: "M2", Name: "m2", Category: "c", Industry: "i", CurrentVersion: 1, Status: "active"}
	if err := h.db.Create(&asset).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := h.db.Create(&model.BOMItemModel{ID: model.NewUUID(), BOMItemID: item.ID, ModelAssetID: asset.ID, Version: 1, IsActive: true}).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.PUT("/api/v1/bom-items/:itemId/model/transform", h.UpdateTransform)

	payload := map[string]any{"position": []float64{1, 2}} // 长度错误
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/bom-items/"+item.ID.String()+"/model/transform", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}
