package document

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	dir := t.TempDir()
	storage := storagesvc.NewLocalOnlyService(dir)
	return NewService(db, storage), db
}

func TestUpload_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()
	userID := model.NewUUID()

	content := []byte("hello document content")
	doc, err := svc.Upload(ctx, UploadInput{
		OriginalName: "report.txt",
		MimeType:     "text/plain",
		EntityType:   "project",
		EntityID:     entityID,
		Category:     "report",
		IsBackup:     true,
		UserID:       userID,
		Reader:       bytes.NewReader(content),
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if doc.ID == "" {
		t.Error("ID empty")
	}
	if !strings.HasPrefix(doc.DocumentFileNo, "DOC") {
		t.Errorf("DocumentFileNo prefix = %q, want DOC prefix", doc.DocumentFileNo)
	}
	if doc.OriginalName != "report.txt" {
		t.Errorf("OriginalName = %q", doc.OriginalName)
	}
	if doc.MimeType != "text/plain" {
		t.Errorf("MimeType = %q", doc.MimeType)
	}
	if doc.FileSize != int64(len(content)) {
		t.Errorf("FileSize = %d, want %d", doc.FileSize, len(content))
	}
	if doc.Checksum == "" {
		t.Error("Checksum empty")
	}
	if doc.EntityType != "project" {
		t.Errorf("EntityType = %q", doc.EntityType)
	}
	if doc.EntityID != entityID {
		t.Errorf("EntityID mismatch")
	}
	if doc.FileCategory != "report" {
		t.Errorf("FileCategory = %q", doc.FileCategory)
	}
	if doc.IsBackup != true {
		t.Errorf("IsBackup = %v", doc.IsBackup)
	}
	if doc.UploadedBy == nil || *doc.UploadedBy != userID {
		t.Errorf("UploadedBy mismatch")
	}
	if doc.StoragePath == "" {
		t.Error("StoragePath empty")
	}
}

func TestUpload_DefaultCategory(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	doc, err := svc.Upload(ctx, UploadInput{
		OriginalName: "f.txt",
		MimeType:     "text/plain",
		EntityType:   "task",
		EntityID:     model.NewUUID(),
		Category:     "",
		Reader:       strings.NewReader("data"),
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if doc.FileCategory != "attachment" {
		t.Errorf("default FileCategory = %q, want attachment", doc.FileCategory)
	}
}

func TestListByEntity(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()

	for i := 0; i < 3; i++ {
		if _, err := svc.Upload(ctx, UploadInput{
			OriginalName: "file.txt",
			MimeType:     "text/plain",
			EntityType:   "project",
			EntityID:     entityID,
			Reader:       strings.NewReader("content"),
		}); err != nil {
			t.Fatalf("Upload %d: %v", i, err)
		}
	}

	// Different entity - should not be returned
	if _, err := svc.Upload(ctx, UploadInput{
		OriginalName: "other.txt",
		MimeType:     "text/plain",
		EntityType:   "project",
		EntityID:     model.NewUUID(),
		Reader:       strings.NewReader("content"),
	}); err != nil {
		t.Fatalf("Upload other: %v", err)
	}

	files, err := svc.ListByEntity(ctx, "project", entityID)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(files) != 3 {
		t.Errorf("len(files) = %d, want 3", len(files))
	}
}

func TestListByEntity_Empty(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	files, err := svc.ListByEntity(ctx, "project", model.NewUUID())
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("len(files) = %d, want 0", len(files))
	}
}

func TestGet_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()

	uploaded, err := svc.Upload(ctx, UploadInput{
		OriginalName: "get.txt",
		MimeType:     "text/plain",
		EntityType:   "project",
		EntityID:     entityID,
		Reader:       strings.NewReader("content"),
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	doc, err := svc.Get(ctx, uploaded.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if doc.ID != uploaded.ID {
		t.Errorf("ID = %q, want %q", doc.ID, uploaded.ID)
	}
	if doc.OriginalName != "get.txt" {
		t.Errorf("OriginalName = %q", doc.OriginalName)
	}
}

func TestGet_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, err := svc.Get(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestOpen_Success(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	entityID := model.NewUUID()

	content := "openable content"
	uploaded, err := svc.Upload(ctx, UploadInput{
		OriginalName: "open.txt",
		MimeType:     "text/plain",
		EntityType:   "project",
		EntityID:     entityID,
		Reader:       strings.NewReader(content),
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	doc, rc, err := svc.Open(ctx, uploaded.ID)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	if doc.ID != uploaded.ID {
		t.Errorf("doc ID mismatch")
	}
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(body) != content {
		t.Errorf("body = %q, want %q", string(body), content)
	}
}

func TestOpen_NotFound(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	_, _, err := svc.Open(ctx, model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
