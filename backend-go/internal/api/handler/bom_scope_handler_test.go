package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
)

// TestBOMLockHandler_NotFound 验证不存在的 bomId 返回 404
func TestBOMLockHandler_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, _ := newProdSvcForTest(t)
	h := NewProductionHandler(svc)
	r := gin.New()
	r.GET("/bom-scope/:bomId/lock", h.GetBOMLock)

	req := httptest.NewRequest(http.MethodGet, "/bom-scope/MISSING/lock", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestBOMConflictHandler_NoConflict 验证版本一致时返回 200 + conflict:false
func TestBOMConflictHandler_NoConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	_, bom := seedBOMFixture(t, db)

	h := NewProductionHandler(svc)
	r := gin.New()
	r.POST("/bom-scope/:bomId/conflict/check", h.CheckBOMConflict)

	body, _ := json.Marshal(map[string]interface{}{
		"expected_version": 0,
	})
	req := httptest.NewRequest(http.MethodPost, "/bom-scope/"+bom.ID.String()+"/conflict/check", jsonBody(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			Conflict bool `json:"conflict"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Data.Conflict {
		t.Fatal("expected conflict=false")
	}
}

// TestBOMConflictHandler_Conflict 验证版本过期时返回 409
func TestBOMConflictHandler_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	_, bom := seedBOMFixture(t, db)
	if err := db.Model(&bom).Update("lock_version", 5).Error; err != nil {
		t.Fatalf("seed lock: %v", err)
	}

	h := NewProductionHandler(svc)
	r := gin.New()
	r.POST("/bom-scope/:bomId/conflict/check", h.CheckBOMConflict)

	body, _ := json.Marshal(map[string]interface{}{
		"expected_version": 1,
	})
	req := httptest.NewRequest(http.MethodPost, "/bom-scope/"+bom.ID.String()+"/conflict/check", jsonBody(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestUndoBOMEdit_Empty 验证空栈时返回 400
func TestUndoBOMEdit_Empty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	_, bom := seedBOMFixture(t, db)

	h := NewProductionHandler(svc)
	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.POST("/bom-scope/:bomId/undo", h.UndoBOMEdit)

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/"+bom.ID.String()+"/undo", jsonBody([]byte("{}")))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestUndoStackHandler 验证 GetUndoStack 返回快照
func TestUndoStackHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	_, bom := seedBOMFixture(t, db)

	svc.GetUndo().Push(prodsvc.UndoOp{
		BOMID:      bom.ID.String(),
		UserID:     "U-TEST",
		EntityType: prodsvc.UndoEntityBOMItem,
		EntityID:   "I1",
		Action:     prodsvc.UndoOpUpdate,
	})

	h := NewProductionHandler(svc)
	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.GET("/bom-scope/:bomId/undo-stack", h.GetUndoStack)

	req := httptest.NewRequest(http.MethodGet, "/bom-scope/"+bom.ID.String()+"/undo-stack?include_ops=true&limit=5", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			UndoCount int  `json:"undo_count"`
			CanUndo   bool `json:"can_undo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Data.UndoCount != 1 {
		t.Fatalf("expected undo_count=1, got %d", resp.Data.UndoCount)
	}
	if !resp.Data.CanUndo {
		t.Fatal("expected can_undo=true")
	}
}

// TestRedoBOMEdit_Empty 验证空 redo 栈时返回 400
func TestRedoBOMEdit_Empty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	_, bom := seedBOMFixture(t, db)

	h := NewProductionHandler(svc)
	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.POST("/bom-scope/:bomId/redo", h.RedoBOMEdit)

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/"+bom.ID.String()+"/redo", jsonBody([]byte("{}")))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestSaveProductBOMAsTemplate_MissingFields 验证缺少 name/code 时返回 400
func TestSaveProductBOMAsTemplate_MissingFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, db := newProdSvcForTest(t)
	product, _ := seedBOMFixture(t, db)

	h := NewProductionHandler(svc)
	r := gin.New()
	r.Use(testUserIDMiddleware("U-TEST"))
	r.POST("/bom-scope/product/:productId/:bomId/save-as-template", h.SaveProductBOMAsTemplate)

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/product/"+product.ID.String()+"/MISSING/save-as-template", jsonBody([]byte(`{}`)))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}
