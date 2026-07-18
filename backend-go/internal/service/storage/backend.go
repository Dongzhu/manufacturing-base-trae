package storage

import (
	"io"

	"github.com/manufacturing-base/backend-go/internal/model"
)

// Backend 统一存储后端（本地磁盘 / MinIO）
type Backend interface {
	Save(in SaveInput) (*SavedFile, error)
	Open(storagePath string) (io.ReadCloser, error)
	Exists(storagePath string) bool
	Scheme() string
}

type SaveInput struct {
	OriginalName string
	MimeType     string
	EntityType   string
	EntityID     model.ID
	Category     string
	Reader       io.Reader
}

type SavedFile struct {
	StoragePath string
	FileSize    int64
	Checksum    string
}
