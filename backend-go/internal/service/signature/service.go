package signature

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("签章不存在")
	ErrInvalidImage = errors.New("无效的图片文件")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// ========== Seal 印章管理 ==========

type SealInput struct {
	SealName  string
	SealType  string // company/personal/department
	IsDefault bool
	Width     int
	Height    int
	PositionX int
	PositionY int
	Rotation  float64
	Opacity   float64
	CreatedBy *model.ID
}

func (s *Service) ListSeals(ctx context.Context) ([]model.Seal, error) {
	var items []model.Seal
	err := s.db.WithContext(ctx).Order("is_default DESC, created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) GetSeal(ctx context.Context, id model.ID) (*model.Seal, error) {
	var seal model.Seal
	if err := s.db.WithContext(ctx).First(&seal, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &seal, nil
}

func (s *Service) GetDefaultSeal(ctx context.Context) (*model.Seal, error) {
	var seal model.Seal
	err := s.db.WithContext(ctx).Where("is_default = ? AND is_active = ?", true, true).First(&seal).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &seal, nil
}

func (s *Service) CreateSeal(ctx context.Context, input SealInput, file multipart.File) (*model.Seal, error) {
	// 读取图片数据
	imageData, err := io.ReadAll(file)
	if err != nil || len(imageData) == 0 {
		return nil, ErrInvalidImage
	}

	// 验证PNG格式
	if _, err := png.Decode(bytes.NewReader(imageData)); err != nil {
		return nil, ErrInvalidImage
	}

	// 获取图片尺寸
	cfg, _, err := image.DecodeConfig(bytes.NewReader(imageData))
	if err == nil {
		if input.Width == 0 {
			input.Width = cfg.Width
		}
		if input.Height == 0 {
			input.Height = cfg.Height
		}
	}

	seal := &model.Seal{
		ID:        model.NewUUID(),
		SealName:  input.SealName,
		SealType:  input.SealType,
		ImageData: imageData,
		MimeType:  "image/png",
		FileSize:  int64(len(imageData)),
		IsDefault: input.IsDefault,
		IsActive:  true,
		Width:     input.Width,
		Height:    input.Height,
		PositionX: input.PositionX,
		PositionY: input.PositionY,
		Rotation:  input.Rotation,
		Opacity:   input.Opacity,
		CreatedBy: input.CreatedBy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 如果设为默认，先取消其他默认
	if input.IsDefault {
		s.db.WithContext(ctx).Model(&model.Seal{}).Where("1=1").Update("is_default", false)
	}

	if err := s.db.WithContext(ctx).Create(seal).Error; err != nil {
		return nil, err
	}
	return seal, nil
}

func (s *Service) UpdateSeal(ctx context.Context, id model.ID, input SealInput, file multipart.File) (*model.Seal, error) {
	seal, err := s.GetSeal(ctx, id)
	if err != nil {
		return nil, err
	}

	seal.SealName = input.SealName
	seal.SealType = input.SealType
	seal.Width = input.Width
	seal.Height = input.Height
	seal.PositionX = input.PositionX
	seal.PositionY = input.PositionY
	seal.Rotation = input.Rotation
	seal.Opacity = input.Opacity
	seal.UpdatedAt = time.Now()

	if input.IsDefault {
		s.db.WithContext(ctx).Model(&model.Seal{}).Where("id != ?", id).Update("is_default", false)
	}
	seal.IsDefault = input.IsDefault

	if file != nil {
		imageData, err := io.ReadAll(file)
		if err == nil && len(imageData) > 0 {
			seal.ImageData = imageData
			seal.FileSize = int64(len(imageData))
		}
	}

	if err := s.db.WithContext(ctx).Save(seal).Error; err != nil {
		return nil, err
	}
	return seal, nil
}

func (s *Service) DeleteSeal(ctx context.Context, id model.ID) error {
	result := s.db.WithContext(ctx).Delete(&model.Seal{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return result.Error
}

func (s *Service) SetDefaultSeal(ctx context.Context, id model.ID) error {
	// 取消所有默认
	s.db.WithContext(ctx).Model(&model.Seal{}).Where("1=1").Update("is_default", false)
	// 设置新的默认
	result := s.db.WithContext(ctx).Model(&model.Seal{}).Where("id = ?", id).Update("is_default", true)
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ========== Signature 签名管理 ==========

type SignatureInput struct {
	SignatureName string
	SignerName    string
	SignerTitle   string
	SignerID      string
	IsDefault     bool
	Width         int
	Height        int
	PositionX     int
	PositionY     int
	CreatedBy     *model.ID
}

func (s *Service) ListSignatures(ctx context.Context) ([]model.Signature, error) {
	var items []model.Signature
	err := s.db.WithContext(ctx).Order("is_default DESC, created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) GetSignature(ctx context.Context, id model.ID) (*model.Signature, error) {
	var sig model.Signature
	if err := s.db.WithContext(ctx).First(&sig, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sig, nil
}

func (s *Service) GetDefaultSignature(ctx context.Context) (*model.Signature, error) {
	var sig model.Signature
	err := s.db.WithContext(ctx).Where("is_default = ? AND is_active = ?", true, true).First(&sig).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sig, nil
}

func (s *Service) CreateSignature(ctx context.Context, input SignatureInput, file multipart.File) (*model.Signature, error) {
	imageData, err := io.ReadAll(file)
	if err != nil || len(imageData) == 0 {
		return nil, ErrInvalidImage
	}

	// 验证PNG格式
	if _, err := png.Decode(bytes.NewReader(imageData)); err != nil {
		return nil, ErrInvalidImage
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(imageData))
	if err == nil {
		if input.Width == 0 {
			input.Width = cfg.Width
		}
		if input.Height == 0 {
			input.Height = cfg.Height
		}
	}

	sig := &model.Signature{
		ID:            model.NewUUID(),
		SignatureName: input.SignatureName,
		SignerName:    input.SignerName,
		SignerTitle:   input.SignerTitle,
		SignerID:      input.SignerID,
		ImageData:     imageData,
		MimeType:      "image/png",
		FileSize:      int64(len(imageData)),
		IsDefault:     input.IsDefault,
		IsActive:      true,
		Width:         input.Width,
		Height:        input.Height,
		PositionX:     input.PositionX,
		PositionY:     input.PositionY,
		CreatedBy:     input.CreatedBy,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if input.IsDefault {
		s.db.WithContext(ctx).Model(&model.Signature{}).Where("1=1").Update("is_default", false)
	}

	if err := s.db.WithContext(ctx).Create(sig).Error; err != nil {
		return nil, err
	}
	return sig, nil
}

func (s *Service) DeleteSignature(ctx context.Context, id model.ID) error {
	result := s.db.WithContext(ctx).Delete(&model.Signature{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return result.Error
}

func (s *Service) SetDefaultSignature(ctx context.Context, id model.ID) error {
	s.db.WithContext(ctx).Model(&model.Signature{}).Where("1=1").Update("is_default", false)
	result := s.db.WithContext(ctx).Model(&model.Signature{}).Where("id = ?", id).Update("is_default", true)
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ========== SignaturePosition 签章位置配置 ==========

type PositionInput struct {
	EntityType   string
	DocumentType string
	SealID      *model.ID
	SignatureID *model.ID
	PositionX    int
	PositionY    int
	PageNumber   int
	Sequence     int
	IsEnabled    bool
}

func (s *Service) ListPositions(ctx context.Context, entityType string) ([]model.SignaturePosition, error) {
	var items []model.SignaturePosition
	q := s.db.WithContext(ctx).Model(&model.SignaturePosition{})
	if entityType != "" {
		q = q.Where("entity_type = ?", entityType)
	}
	err := q.Order("sequence ASC").Find(&items).Error
	return items, err
}

func (s *Service) UpsertPosition(ctx context.Context, input PositionInput) (*model.SignaturePosition, error) {
	var pos model.SignaturePosition
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND document_type = ? AND sequence = ?", input.EntityType, input.DocumentType, input.Sequence).
		First(&pos).Error

	isNew := errors.Is(err, gorm.ErrRecordNotFound)
	if err != nil && !isNew {
		return nil, err
	}

	if isNew {
		pos = model.SignaturePosition{
			ID:           model.NewUUID(),
			EntityType:   input.EntityType,
			DocumentType: input.DocumentType,
			Sequence:     input.Sequence,
			CreatedAt:    time.Now(),
		}
	}

	pos.SealID = input.SealID
	pos.SignatureID = input.SignatureID
	pos.PositionX = input.PositionX
	pos.PositionY = input.PositionY
	pos.PageNumber = input.PageNumber
	pos.IsEnabled = input.IsEnabled
	pos.UpdatedAt = time.Now()

	if isNew {
		if err := s.db.WithContext(ctx).Create(&pos).Error; err != nil {
			return nil, err
		}
	} else {
		if err := s.db.WithContext(ctx).Save(&pos).Error; err != nil {
			return nil, err
		}
	}
	return &pos, nil
}

func (s *Service) DeletePosition(ctx context.Context, id model.ID) error {
	result := s.db.WithContext(ctx).Delete(&model.SignaturePosition{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return result.Error
}

// ========== Render 签章渲染 ==========

// GetSealImageBase64 获取印章图片的Base64编码
func (s *Service) GetSealImageBase64(ctx context.Context, id model.ID) (string, error) {
	seal, err := s.GetSeal(ctx, id)
	if err != nil {
		return "", err
	}
	if len(seal.ImageData) == 0 {
		return "", errors.New("印章图片为空")
	}
	return base64.StdEncoding.EncodeToString(seal.ImageData), nil
}

// GetSignatureImageBase64 获取签名图片的Base64编码
func (s *Service) GetSignatureImageBase64(ctx context.Context, id model.ID) (string, error) {
	sig, err := s.GetSignature(ctx, id)
	if err != nil {
		return "", err
	}
	if len(sig.ImageData) == 0 {
		return "", errors.New("签名图片为空")
	}
	return base64.StdEncoding.EncodeToString(sig.ImageData), nil
}

// BuildSealHTML 生成印章HTML（用于嵌入报告）
func (s *Service) BuildSealHTML(seal *model.Seal) string {
	if seal == nil || len(seal.ImageData) == 0 {
		return ""
	}
	data := base64.StdEncoding.EncodeToString(seal.ImageData)
	style := fmt.Sprintf(
		"position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;opacity:%.2f;",
		seal.PositionX, seal.PositionY, seal.Width, seal.Height, seal.Opacity,
	)
	if seal.Rotation != 0 {
		style += fmt.Sprintf("transform:rotate(%.2fdeg);transform-origin:center;", seal.Rotation)
	}
	return fmt.Sprintf(
		`<img src="data:%s;base64,%s" style="%s" />`,
		seal.MimeType, data, style,
	)
}

// BuildSignatureHTML 生成签名HTML（用于嵌入报告）
func (s *Service) BuildSignatureHTML(sig *model.Signature) string {
	if sig == nil || len(sig.ImageData) == 0 {
		return ""
	}
	data := base64.StdEncoding.EncodeToString(sig.ImageData)
	return fmt.Sprintf(
		`<img src="data:%s;base64,%s" style="position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;" />`,
		sig.MimeType, data, sig.PositionX, sig.PositionY, sig.Width, sig.Height,
	)
}

// ========== Helper ==========

func GetFileExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	return strings.TrimPrefix(ext, ".")
}
