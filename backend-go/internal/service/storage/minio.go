package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOBackend struct {
	client *minio.Client
	bucket string
}

func NewMinIOBackend(cfg config.MinIOConfig) (*MinIOBackend, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, err
	}
	b := &MinIOBackend{client: client, bucket: cfg.Bucket}
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("创建 bucket 失败: %w", err)
		}
	}
	return b, nil
}

func (m *MinIOBackend) Scheme() string { return "minio" }

func (m *MinIOBackend) objectKey(in SaveInput) string {
	fileID := uuid.New()
	ext := filepath.Ext(in.OriginalName)
	return fmt.Sprintf("%s/%s/%s%s", in.EntityType, in.EntityID.String(), fileID.String(), ext)
}

func (m *MinIOBackend) Save(in SaveInput) (*SavedFile, error) {
	if in.Category == "" {
		in.Category = "attachment"
	}
	key := m.objectKey(in)
	hasher := sha256.New()
	reader := io.TeeReader(in.Reader, hasher)

	ctx := context.Background()
	info, err := m.client.PutObject(ctx, m.bucket, key, reader, -1, minio.PutObjectOptions{
		ContentType: in.MimeType,
		UserMetadata: map[string]string{
			"original-name": in.OriginalName,
			"entity-type":   in.EntityType,
			"category":      in.Category,
		},
	})
	if err != nil {
		return nil, err
	}
	return &SavedFile{
		StoragePath: "minio://" + m.bucket + "/" + key,
		FileSize:    info.Size,
		Checksum:    hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func (m *MinIOBackend) parsePath(storagePath string) (bucket, key string, err error) {
	if !strings.HasPrefix(storagePath, "minio://") {
		return "", "", fmt.Errorf("非 MinIO 路径: %s", storagePath)
	}
	rest := strings.TrimPrefix(storagePath, "minio://")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("MinIO 路径格式错误")
	}
	return parts[0], parts[1], nil
}

func (m *MinIOBackend) Open(storagePath string) (io.ReadCloser, error) {
	bucket, key, err := m.parsePath(storagePath)
	if err != nil {
		return nil, err
	}
	obj, err := m.client.GetObject(context.Background(), bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

func (m *MinIOBackend) Exists(storagePath string) bool {
	bucket, key, err := m.parsePath(storagePath)
	if err != nil {
		return false
	}
	_, err = m.client.StatObject(context.Background(), bucket, key, minio.StatObjectOptions{})
	return err == nil
}
