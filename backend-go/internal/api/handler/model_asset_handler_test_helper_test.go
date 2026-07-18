package handler

import (
	"bytes"
	"mime/multipart"
	"path/filepath"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/service/model_source"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// newModelAssetTestEnv 构造 model asset handler 集成测试环境
// 返回: db / storage / sources / tempDir(自动清理)
func newModelAssetTestEnv(t *testing.T) (*gorm.DB, *storagesvc.Service, *model_source.Factory, string) {
	t.Helper()
	db := testutil.NewTestDB(t)
	tempDir := t.TempDir()
	storage := storagesvc.NewLocalOnlyService(tempDir)
	// 使用独立 Factory（非 Default 单例），避免测试间互相覆盖
	factory := model_source.NewFactory()
	if err := factory.Register(model_source.NewLocalAdapter(filepath.Join(tempDir, "model_library"))); err != nil {
		t.Fatalf("register local adapter: %v", err)
	}
	return db, storage, factory, tempDir
}

// buildMultipart 构造 multipart/form-data 请求体
func buildMultipart(t *testing.T, fields map[string]string, fileField, fileName string, fileBytes []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	if fileName != "" {
		fw, err := mw.CreateFormFile(fileField, fileName)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write(fileBytes); err != nil {
			t.Fatalf("write file bytes: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	return body, mw.FormDataContentType()
}
