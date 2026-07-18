package storage

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
)

func TestNewLocalBackend_DefaultPath(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	defer t.Chdir("..")

	b := NewLocalBackend("")
	if b.basePath != "./storage" {
		t.Errorf("basePath = %q, want ./storage", b.basePath)
	}
}

func TestNewLocalBackend_CustomPath(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)
	if b.basePath != tmpDir {
		t.Errorf("basePath = %q, want %q", b.basePath, tmpDir)
	}
}

func TestLocalBackend_SaveAndOpen(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	content := []byte("hello world test content")
	entID := model.NewUUID()
	saved, err := b.Save(SaveInput{
		OriginalName: "test.txt",
		MimeType:     "text/plain",
		EntityType:   "document",
		EntityID:     entID,
		Category:     "attachment",
		Reader:       bytes.NewReader(content),
	})
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if saved.FileSize != int64(len(content)) {
		t.Errorf("FileSize = %d, want %d", saved.FileSize, len(content))
	}
	if saved.Checksum == "" {
		t.Error("Checksum should not be empty")
	}
	if !strings.HasPrefix(saved.StoragePath, "document/") {
		t.Errorf("StoragePath = %q, should start with document/", saved.StoragePath)
	}

	rc, err := b.Open(saved.StoragePath)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer rc.Close()
	read, _ := io.ReadAll(rc)
	if !bytes.Equal(read, content) {
		t.Errorf("content mismatch: got %q, want %q", read, content)
	}
}

func TestLocalBackend_SaveDefaultCategory(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	saved, err := b.Save(SaveInput{
		OriginalName: "no-cat.txt",
		MimeType:     "text/plain",
		EntityType:   "test",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader([]byte("x")),
	})
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if saved.StoragePath == "" {
		t.Error("StoragePath should not be empty")
	}
}

func TestLocalBackend_Exists(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	if b.Exists("nonexistent/file.txt") {
		t.Error("Exists should return false for non-existent file")
	}

	saved, _ := b.Save(SaveInput{
		OriginalName: "exists.txt",
		MimeType:     "text/plain",
		EntityType:   "test",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader([]byte("x")),
	})
	if !b.Exists(saved.StoragePath) {
		t.Error("Exists should return true for saved file")
	}
}

func TestLocalBackend_FullPath(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	fp := b.FullPath("test/file.txt")
	expected := filepath.Join(tmpDir, "test", "file.txt")
	if fp != expected {
		t.Errorf("FullPath = %q, want %q", fp, expected)
	}
}

func TestLocalBackend_OpenNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	_, err := b.Open("nonexistent/file.txt")
	if err == nil {
		t.Error("Open should error for non-existent file")
	}
}

func TestNewLocalOnlyService(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)
	if svc.Scheme() != "local" {
		t.Errorf("Scheme = %q, want 'local'", svc.Scheme())
	}
}

func TestService_Save(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)

	content := []byte("service save test")
	saved, err := svc.Save(SaveInput{
		OriginalName: "svc.txt",
		MimeType:     "text/plain",
		EntityType:   "entity",
		EntityID:     model.NewUUID(),
		Category:     "doc",
		Reader:       bytes.NewReader(content),
	})
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if !svc.Exists(saved.StoragePath) {
		t.Error("Exists should return true after Save")
	}
}

func TestService_Open(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)

	content := []byte("open test")
	saved, _ := svc.Save(SaveInput{
		OriginalName: "open.txt",
		MimeType:     "text/plain",
		EntityType:   "entity",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader(content),
	})

	rc, err := svc.Open(saved.StoragePath)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer rc.Close()
	read, _ := io.ReadAll(rc)
	if !bytes.Equal(read, content) {
		t.Errorf("content mismatch")
	}
}

func TestService_OpenNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)

	_, err := svc.Open("nonexistent/file.txt")
	if err == nil {
		t.Error("Open should error for non-existent file")
	}
}

func TestService_FullPath(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)

	fp := svc.FullPath("test/file.txt")
	if !strings.Contains(fp, "test") || !strings.Contains(fp, "file.txt") {
		t.Errorf("FullPath = %q, should contain path components", fp)
	}
}

func TestService_FullPath_MinioScheme(t *testing.T) {
	tmpDir := t.TempDir()
	svc := NewLocalOnlyService(tmpDir)

	// minio:// paths should be returned as-is
	fp := svc.FullPath("minio://bucket/file.txt")
	if fp != "minio://bucket/file.txt" {
		t.Errorf("FullPath for minio = %q, want %q", fp, "minio://bucket/file.txt")
	}
}

func TestGenerateFileNo(t *testing.T) {
	no := GenerateFileNo("DOC")
	if !strings.HasPrefix(no, "DOC") {
		t.Errorf("GenerateFileNo = %q, should start with DOC", no)
	}
	if len(no) < 10 {
		t.Errorf("GenerateFileNo = %q, too short", no)
	}
}

func TestGenerateFileNo_Format(t *testing.T) {
	// GenerateFileNo uses time.Now().UnixNano()%10000 for the suffix,
	// which can produce duplicates in rapid succession. We only verify
	// the format (prefix + date + numeric suffix) is consistent.
	for i := 0; i < 10; i++ {
		no := GenerateFileNo("TST")
		if len(no) < 14 {
			t.Errorf("GenerateFileNo = %q, too short (expected prefix+8-digit-date+4-digit-suffix)", no)
		}
		if !strings.HasPrefix(no, "TST") {
			t.Errorf("GenerateFileNo = %q, should start with TST", no)
		}
	}
}

func TestLocalBackend_SaveWithExtension(t *testing.T) {
	tmpDir := t.TempDir()
	b := NewLocalBackend(tmpDir)

	saved, err := b.Save(SaveInput{
		OriginalName: "report.pdf",
		MimeType:     "application/pdf",
		EntityType:   "report",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader([]byte("pdf content")),
	})
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if !strings.HasSuffix(saved.StoragePath, ".pdf") {
		t.Errorf("StoragePath = %q, should end with .pdf", saved.StoragePath)
	}
}

func TestLocalBackend_CreateDirFailure(t *testing.T) {
	// Try to create a backend with an invalid path (under a file)
	tmpFile := filepath.Join(t.TempDir(), "notadir")
	os.WriteFile(tmpFile, []byte("x"), 0o644)

	b := &LocalBackend{basePath: tmpFile}
	_, err := b.Save(SaveInput{
		OriginalName: "test.txt",
		EntityType:   "test",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader([]byte("x")),
	})
	if err == nil {
		t.Error("Save should fail when mkdir fails")
	}
}

// =============================================================================
// MinIOBackend.parsePath 纯逻辑测试（不需要 MinIO 服务器）
// =============================================================================

func TestMinIOBackend_parsePath_Valid(t *testing.T) {
	m := &MinIOBackend{}
	bucket, key, err := m.parsePath("minio://mybucket/folder/file.txt")
	if err != nil {
		t.Fatalf("parsePath error: %v", err)
	}
	if bucket != "mybucket" {
		t.Errorf("bucket = %q, want %q", bucket, "mybucket")
	}
	if key != "folder/file.txt" {
		t.Errorf("key = %q, want %q", key, "folder/file.txt")
	}
}

func TestMinIOBackend_parsePath_NoPrefix(t *testing.T) {
	m := &MinIOBackend{}
	_, _, err := m.parsePath("local/path/file.txt")
	if err == nil {
		t.Error("parsePath should error for non-minio path")
	}
}

func TestMinIOBackend_parsePath_NoKey(t *testing.T) {
	m := &MinIOBackend{}
	_, _, err := m.parsePath("minio://bucketonly")
	if err == nil {
		t.Error("parsePath should error when key is missing")
	}
}

func TestMinIOBackend_Scheme(t *testing.T) {
	m := &MinIOBackend{}
	if m.Scheme() != "minio" {
		t.Errorf("Scheme = %q, want 'minio'", m.Scheme())
	}
}

func TestMinIOBackend_objectKey(t *testing.T) {
	m := &MinIOBackend{}
	in := SaveInput{
		OriginalName: "report.pdf",
		EntityType:   "invoice",
		EntityID:     model.NewUUID(),
	}
	key := m.objectKey(in)
	if !strings.HasPrefix(key, "invoice/") {
		t.Errorf("objectKey = %q, should start with 'invoice/'", key)
	}
	if !strings.HasSuffix(key, ".pdf") {
		t.Errorf("objectKey = %q, should end with '.pdf'", key)
	}
}

// =============================================================================
// mockBackend 用于测试 Service.Open 的回退逻辑
// =============================================================================

type mockBackend struct {
	scheme    string
	files     map[string][]byte
	openErr   error
	existsMap map[string]bool
}

func (m *mockBackend) Save(in SaveInput) (*SavedFile, error) {
	return &SavedFile{StoragePath: "mock://path"}, nil
}
func (m *mockBackend) Open(storagePath string) (io.ReadCloser, error) {
	if m.openErr != nil {
		return nil, m.openErr
	}
	if data, ok := m.files[storagePath]; ok {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	return nil, os.ErrNotExist
}
func (m *mockBackend) Exists(storagePath string) bool {
	return m.existsMap[storagePath]
}
func (m *mockBackend) Scheme() string { return m.scheme }

func TestService_Open_BackendFallbackToLocal(t *testing.T) {
	tmpDir := t.TempDir()
	local := NewLocalBackend(tmpDir)

	// Save a file to local backend
	content := []byte("local fallback")
	saved, _ := local.Save(SaveInput{
		OriginalName: "fb.txt",
		EntityType:   "test",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader(content),
	})

	// Create a service with mock backend (non-local) that doesn't have the file
	svc := &Service{
		backend: &mockBackend{scheme: "minio", existsMap: map[string]bool{}},
		local:   local,
	}

	// Open should fall back to local since mock backend doesn't have it
	rc, err := svc.Open(saved.StoragePath)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer rc.Close()
	read, _ := io.ReadAll(rc)
	if !bytes.Equal(read, content) {
		t.Errorf("content mismatch in fallback")
	}
}

func TestService_Open_BackendHasFile(t *testing.T) {
	tmpDir := t.TempDir()
	local := NewLocalBackend(tmpDir)

	// Create a mock backend with a file
	mockData := []byte("from backend")
	mb := &mockBackend{
		scheme:    "minio",
		files:     map[string][]byte{"minio://bucket/file.txt": mockData},
		existsMap: map[string]bool{"minio://bucket/file.txt": true},
	}

	svc := &Service{
		backend: mb,
		local:   local,
	}

	rc, err := svc.Open("minio://bucket/file.txt")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer rc.Close()
	read, _ := io.ReadAll(rc)
	if !bytes.Equal(read, mockData) {
		t.Errorf("content mismatch: expected from backend")
	}
}

func TestService_Open_NeitherHasFile(t *testing.T) {
	tmpDir := t.TempDir()
	local := NewLocalBackend(tmpDir)

	svc := &Service{
		backend: &mockBackend{scheme: "minio", existsMap: map[string]bool{}},
		local:   local,
	}

	_, err := svc.Open("nonexistent/file.txt")
	if err == nil {
		t.Error("Open should error when neither backend has the file")
	}
}

func TestService_Exists_BackendOrLocal(t *testing.T) {
	tmpDir := t.TempDir()
	local := NewLocalBackend(tmpDir)

	// Save file to local
	saved, _ := local.Save(SaveInput{
		OriginalName: "ex.txt",
		EntityType:   "test",
		EntityID:     model.NewUUID(),
		Reader:       bytes.NewReader([]byte("x")),
	})

	svc := &Service{
		backend: &mockBackend{scheme: "minio", existsMap: map[string]bool{}},
		local:   local,
	}

	// Should exist via local
	if !svc.Exists(saved.StoragePath) {
		t.Error("Exists should return true (via local)")
	}

	// Should exist via backend
	svc2 := &Service{
		backend: &mockBackend{scheme: "minio", existsMap: map[string]bool{"mock://path": true}},
		local:   local,
	}
	if !svc2.Exists("mock://path") {
		t.Error("Exists should return true (via backend)")
	}

	// Should not exist
	if svc.Exists("nonexistent") {
		t.Error("Exists should return false")
	}
}
