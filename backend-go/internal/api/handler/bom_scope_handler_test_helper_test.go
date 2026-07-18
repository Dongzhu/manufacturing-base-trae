package handler

import (
	"bytes"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/model"
	prodsvc "github.com/manufacturing-base/backend-go/internal/service/production"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newProdSvcForTest 创建带 SQLite 测试库的 production.Service
func newProdSvcForTest(t *testing.T) (*prodsvc.Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceDB := testutil.NewTestDB(t)
	traceSvc := trace.NewService(traceDB)
	return prodsvc.NewService(db, traceSvc, nil, nil, nil), db
}

// seedBOMFixture 写入最小化的 Product + BOM，返回两对象
func seedBOMFixture(t *testing.T, db *gorm.DB) (model.Product, model.BOM) {
	t.Helper()
	product := model.Product{
		ID:   model.NewUUID(),
		Code: "PROD-" + model.NewUUID().String()[:8],
		Name: "test-product",
		Unit: "pcs",
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	bom := model.BOM{
		ID:        model.NewUUID(),
		ProductID: &product.ID,
		BomNo:     "BOM-" + model.NewUUID().String()[:8],
		Version:   "1.0",
		Status:    "draft",
	}
	if err := db.Create(&bom).Error; err != nil {
		t.Fatalf("seed bom: %v", err)
	}
	return product, bom
}

// jsonBody 把字节切片转成 io.Reader
func jsonBody(b []byte) *bytes.Reader {
	return bytes.NewReader(b)
}

// testUserIDMiddleware 在测试中注入固定 userID，免去 JWT 流程
func testUserIDMiddleware(userID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID)
		c.Set(middleware.ContextUsernameKey, "test-user")
		c.Next()
	}
}
