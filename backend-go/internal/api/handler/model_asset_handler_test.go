package handler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/model"
)

// glbStubBytes 一个最小的 GLB magic 头 + 4 字节版本
// 真实场景下 12 字节头 + JSON chunk + BIN chunk；本测试不关心内容完整性
func glbStubBytes() []byte {
	return append([]byte{0x67, 0x6C, 0x54, 0x46, 0x02, 0x00, 0x00, 0x00}, 0x00, 0x00, 0x00, 0x00)
}

// seedModelAssets 预置 N 条 model asset
func seedModelAssets(t *testing.T, h *ModelAssetHandler, n int) []model.ModelAsset {
	t.Helper()
	items := make([]model.ModelAsset, 0, n)
	for i := 0; i < n; i++ {
		fileID := model.NewUUID()
		entityID := model.NewUUID()
		mf := model.ModelFile{
			ID:             fileID,
			AssetID:        entityID,
			Version:        1,
			Format:         "glb",
			OriginalName:   "seed.glb",
			StoragePath:    "model_asset/" + entityID.String() + "/seed.glb",
			FileSize:       1024,
			ChecksumSHA256: sha256Hex("seed"),
		}
		if err := h.db.Create(&mf).Error; err != nil {
			t.Fatalf("seed file: %v", err)
		}
		asset := model.ModelAsset{
			ID:             entityID,
			AssetNo:        "MDL-TEST-000" + string(rune('1'+i)),
			Name:           "Test Asset " + string(rune('A'+i)),
			Category:       "transformer",
			Industry:       "power",
			Manufacturer:   "TestMfg",
			CurrentVersion: 1,
			CurrentFileID:  &fileID,
			Status:         "active",
		}
		if err := h.db.Create(&asset).Error; err != nil {
			t.Fatalf("seed asset: %v", err)
		}
		items = append(items, asset)
	}
	return items
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// setupModelAssetRouter 构造测试用 gin 引擎
func setupModelAssetRouter(t *testing.T) (*gin.Engine, *ModelAssetHandler) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, storage, sources, _ := newModelAssetTestEnv(t)
	h := NewModelAssetHandler(db, storage, sources)
	r := gin.New()
	// 注入测试用户ID，绕过 auth 中间件
	r.Use(testUserIDMiddleware("U-TEST"))
	r.GET("/api/v1/model-assets", h.List)
	r.GET("/api/v1/model-assets/:id", h.Get)
	r.POST("/api/v1/model-assets", h.Create)
	r.PUT("/api/v1/model-assets/:id", h.Update)
	r.DELETE("/api/v1/model-assets/:id", h.Delete)
	r.POST("/api/v1/model-assets/:id/versions", h.UploadVersion)
	return r, h
}

// TestModelAssetHandler_List_Normal 列表分页正常
func TestModelAssetHandler_List_Normal(t *testing.T) {
	r, h := setupModelAssetRouter(t)
	seedModelAssets(t, h, 3)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/model-assets?page=1&page_size=20", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			List  []model.ModelAsset `json:"list"`
			Total int64              `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Data.Total != 3 || len(body.Data.List) != 3 {
		t.Fatalf("expected 3 items, got total=%d list=%d", body.Data.Total, len(body.Data.List))
	}
}

// TestModelAssetHandler_Get_NotFound 不存在 ID 返回 404
func TestModelAssetHandler_Get_NotFound(t *testing.T) {
	r, _ := setupModelAssetRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/model-assets/"+model.NewUUID().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestModelAssetHandler_Create_FormatNotAllowed 上传 .exe 应被拒绝
func TestModelAssetHandler_Create_FormatNotAllowed(t *testing.T) {
	r, _ := setupModelAssetRouter(t)

	body, ct := buildMultipart(t, map[string]string{
		"name":     "Bad",
		"category": "transformer",
	}, "file", "evil.exe", []byte("not a model"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/model-assets", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestModelAssetHandler_Delete_Ok 删除无 binding 的资产
func TestModelAssetHandler_Delete_Ok(t *testing.T) {
	r, h := setupModelAssetRouter(t)
	items := seedModelAssets(t, h, 1)
	id := items[0].ID.String()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/model-assets/"+id, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			Deleted bool `json:"deleted"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !body.Data.Deleted {
		t.Fatal("expected deleted=true")
	}
	// 验证记录已被删除
	var c int64
	h.db.Model(&model.ModelAsset{}).Where("id = ?", id).Count(&c)
	if c != 0 {
		t.Fatalf("expected 0 records, got %d", c)
	}
}

// TestModelAssetHandler_Delete_HasBinding_Conflict 有活跃 binding 时返回 409
func TestModelAssetHandler_Delete_HasBinding_Conflict(t *testing.T) {
	r, h := setupModelAssetRouter(t)
	items := seedModelAssets(t, h, 1)
	asset := items[0]
	// 注入一个活跃 binding
	uid := model.NewUUID()
	binding := model.BOMItemModel{
		ID:           model.NewUUID(),
		BOMItemID:    model.NewID("BOMITEM-TEST-1"),
		ModelAssetID: asset.ID,
		Version:      1,
		IsActive:     true,
		BoundBy:      &uid,
	}
	if err := h.db.Create(&binding).Error; err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/model-assets/"+asset.ID.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", w.Code, w.Body.String())
	}
}

// TestModelAssetHandler_Update_IncrementsLockVersion Update 后 lock_version +1
func TestModelAssetHandler_Update_IncrementsLockVersion(t *testing.T) {
	r, h := setupModelAssetRouter(t)
	items := seedModelAssets(t, h, 1)
	asset := items[0]

	// 读取初始 lock_version
	var before model.ModelAsset
	if err := h.db.First(&before, "id = ?", asset.ID).Error; err != nil {
		t.Fatalf("read before: %v", err)
	}

	newName := "Updated Name"
	body, _ := json.Marshal(map[string]string{"name": newName})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/model-assets/"+asset.ID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}

	var after model.ModelAsset
	if err := h.db.First(&after, "id = ?", asset.ID).Error; err != nil {
		t.Fatalf("read after: %v", err)
	}
	if after.Name != newName {
		t.Fatalf("name not updated: got %q", after.Name)
	}
	if after.LockVersion != before.LockVersion+1 {
		t.Fatalf("expected lock_version %d, got %d", before.LockVersion+1, after.LockVersion)
	}
}
