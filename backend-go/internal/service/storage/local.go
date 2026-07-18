package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type LocalBackend struct {
	basePath string
}

func NewLocalBackend(basePath string) *LocalBackend {
	if basePath == "" {
		basePath = "./storage"
	}
	_ = os.MkdirAll(basePath, 0o755)
	return &LocalBackend{basePath: basePath}
}

func (s *LocalBackend) Scheme() string { return "local" }

func (s *LocalBackend) Save(in SaveInput) (*SavedFile, error) {
	if in.Category == "" {
		in.Category = "attachment"
	}
	dir := filepath.Join(s.basePath, in.EntityType, in.EntityID.String())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	fileID := uuid.New()
	ext := filepath.Ext(in.OriginalName)
	storageName := fmt.Sprintf("%s%s", fileID.String(), ext)
	fullPath := filepath.Join(dir, storageName)

	f, err := os.Create(fullPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(f, hasher), in.Reader)
	if err != nil {
		os.Remove(fullPath)
		return nil, err
	}
	relPath := filepath.ToSlash(filepath.Join(in.EntityType, in.EntityID.String(), storageName))
	return &SavedFile{
		StoragePath: relPath,
		FileSize:    written,
		Checksum:    hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func (s *LocalBackend) Open(storagePath string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(s.basePath, filepath.FromSlash(storagePath)))
}

func (s *LocalBackend) Exists(storagePath string) bool {
	_, err := os.Stat(filepath.Join(s.basePath, filepath.FromSlash(storagePath)))
	return err == nil
}

func (s *LocalBackend) FullPath(storagePath string) string {
	return filepath.Join(s.basePath, filepath.FromSlash(storagePath))
}
