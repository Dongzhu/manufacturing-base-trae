package document

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/docno"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("文件不存在")

type Service struct {
	db      *gorm.DB
	storage *storagesvc.Service
}

func NewService(db *gorm.DB, storage *storagesvc.Service) *Service {
	return &Service{db: db, storage: storage}
}

type UploadInput struct {
	OriginalName string
	MimeType     string
	EntityType   string
	EntityID     model.ID
	Category     string
	IsBackup     bool
	UserID       model.ID
	Reader       io.Reader
}

func (s *Service) Upload(ctx context.Context, in UploadInput) (*model.DocumentFile, error) {
	saved, err := s.storage.Save(storagesvc.SaveInput{
		OriginalName: in.OriginalName,
		MimeType:     in.MimeType,
		EntityType:   in.EntityType,
		EntityID:     in.EntityID,
		Category:     in.Category,
		Reader:       in.Reader,
	})
	if err != nil {
		return nil, err
	}

	fileNo, err := docno.DocumentFile(ctx, s.db)
	if err != nil {
		return nil, err
	}
	doc := model.DocumentFile{
		ID:             model.NewUUID(),
		DocumentFileNo: fileNo,
		OriginalName:    in.OriginalName,
		StoragePath:  saved.StoragePath,
		MimeType:     in.MimeType,
		FileSize:     saved.FileSize,
		Checksum:     saved.Checksum,
		EntityType:   in.EntityType,
		EntityID:     in.EntityID,
		FileCategory: in.Category,
		IsBackup:     in.IsBackup,
		UploadedBy:   &in.UserID,
	}
	if err := s.db.WithContext(ctx).Create(&doc).Error; err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) ListByEntity(ctx context.Context, entityType string, entityID model.ID) ([]model.DocumentFile, error) {
	var files []model.DocumentFile
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at DESC").
		Find(&files).Error
	return files, err
}

func (s *Service) Get(ctx context.Context, id model.ID) (*model.DocumentFile, error) {
	var doc model.DocumentFile
	if err := s.db.WithContext(ctx).First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Open(ctx context.Context, id model.ID) (*model.DocumentFile, io.ReadCloser, error) {
	doc, err := s.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	f, err := s.storage.Open(doc.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("打开文件失败: %w", err)
	}
	return doc, f, nil
}
