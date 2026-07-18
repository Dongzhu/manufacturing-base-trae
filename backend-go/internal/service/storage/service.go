package storage

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/config"
)

type Service struct {
	backend Backend
	local   *LocalBackend
}

func NewService(cfg config.Config) (*Service, error) {
	local := NewLocalBackend(cfg.StoragePath)
	if cfg.MinIO.Enabled() {
		mb, err := NewMinIOBackend(cfg.MinIO)
		if err != nil {
			return nil, fmt.Errorf("MinIO 初始化失败，回退本地存储: %w", err)
		}
		return &Service{backend: mb, local: local}, nil
	}
	return &Service{backend: local, local: local}, nil
}

func (s *Service) Save(in SaveInput) (*SavedFile, error) {
	return s.backend.Save(in)
}

func (s *Service) Open(storagePath string) (io.ReadCloser, error) {
	if s.backend.Scheme() == "local" {
		return s.local.Open(storagePath)
	}
	if s.backend.Exists(storagePath) {
		return s.backend.Open(storagePath)
	}
	// 兼容历史本地路径
	if s.local.Exists(storagePath) {
		return s.local.Open(storagePath)
	}
	return s.backend.Open(storagePath)
}

func (s *Service) FullPath(storagePath string) string {
	if strings.HasPrefix(storagePath, "minio://") {
		return storagePath
	}
	return s.local.FullPath(storagePath)
}

func (s *Service) Exists(storagePath string) bool {
	return s.backend.Exists(storagePath) || s.local.Exists(storagePath)
}

func (s *Service) Scheme() string { return s.backend.Scheme() }

func GenerateFileNo(prefix string) string {
	return fmt.Sprintf("%s%s%04d", prefix, time.Now().Format("20060102"), time.Now().UnixNano()%10000)
}

func NewLocalOnlyService(basePath string) *Service {
	local := NewLocalBackend(basePath)
	return &Service{backend: local, local: local}
}
