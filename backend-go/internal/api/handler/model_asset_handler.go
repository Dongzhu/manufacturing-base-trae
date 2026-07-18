package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	modelsrc "github.com/manufacturing-base/backend-go/internal/service/model_source"
	storagesvc "github.com/manufacturing-base/backend-go/internal/service/storage"
	"gorm.io/gorm"
)

// 允许的 3D 模型格式白名单
var modelLibraryFormats = map[string]string{
	".glb":  "model/gltf-binary",
	".gltf": "model/gltf+json",
	".obj":  "model/obj",
	".fbx":  "application/octet-stream",
	".step": "application/step",
	".stp":  "application/step",
	".iges": "application/iges",
	".igs":  "application/iges",
}

const modelAssetMaxUploadBytes = 200 * 1024 * 1024 // 200MB

// ModelAssetHandler 模型资产 CRUD + 上传/下载
type ModelAssetHandler struct {
	db      *gorm.DB
	storage *storagesvc.Service
	sources *modelsrc.Factory
}

// NewModelAssetHandler 构造
func NewModelAssetHandler(db *gorm.DB, storage *storagesvc.Service, sources *modelsrc.Factory) *ModelAssetHandler {
	return &ModelAssetHandler{db: db, storage: storage, sources: sources}
}

// List 模型资产列表
func (h *ModelAssetHandler) List(c *gin.Context) {
	page, pageSize := parsePagination(c)
	q := h.db.WithContext(c.Request.Context()).Model(&model.ModelAsset{})
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR asset_no LIKE ? OR manufacturer LIKE ? OR model_no LIKE ?", like, like, like, like)
	}
	if cat := c.Query("category"); cat != "" {
		q = q.Where("category = ?", cat)
	}
	if ind := c.Query("industry"); ind != "" {
		q = q.Where("industry = ?", ind)
	}
	if mfg := c.Query("manufacturer"); mfg != "" {
		q = q.Where("manufacturer = ?", mfg)
	}
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	if src := c.Query("source_type"); src != "" {
		q = q.Where("source_type = ?", src)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var items []model.ModelAsset
	if err := q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"list": items, "total": total, "page": page, "page_size": pageSize})
}

// Get 单个资产详情
func (h *ModelAssetHandler) Get(c *gin.Context) {
	id := paramModelID(c)
	var asset model.ModelAsset
	if err := h.db.WithContext(c.Request.Context()).First(&asset, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, 404, "模型资产不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var files []model.ModelFile
	h.db.WithContext(c.Request.Context()).Where("asset_id = ?", id).Order("version DESC").Find(&files)
	var versions []model.ModelVersion
	h.db.WithContext(c.Request.Context()).Where("asset_id = ?", id).Order("version DESC").Find(&versions)
	var bindCount int64
	h.db.WithContext(c.Request.Context()).Model(&model.BOMItemModel{}).Where("model_asset_id = ? AND is_active = TRUE", id).Count(&bindCount)
	response.OK(c, gin.H{
		"asset":      asset,
		"files":      files,
		"versions":   versions,
		"bind_count": bindCount,
	})
}

// Create 上传并创建模型资产（multipart）
func (h *ModelAssetHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, modelAssetMaxUploadBytes+1024*1024)
	userIDStr, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	userID := model.ID(userIDStr)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传文件")
		return
	}
	if fileHeader.Size > modelAssetMaxUploadBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, 413, "文件超过 200MB 限制")
		return
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	mime, ok := modelLibraryFormats[ext]
	if !ok {
		response.Error(c, http.StatusBadRequest, 400, "不支持的格式: "+ext+"（仅支持 glb/gltf/obj/fbx/step/stp/iges/igs）")
		return
	}
	name := strings.TrimSpace(c.PostForm("name"))
	category := strings.TrimSpace(c.PostForm("category"))
	if name == "" || category == "" {
		response.Error(c, http.StatusBadRequest, 400, "name 和 category 必填")
		return
	}
	industry := c.DefaultPostForm("industry", "power")
	manufacturer := c.PostForm("manufacturer")
	modelNo := c.PostForm("model_no")
	specParams := c.PostForm("spec_params")
	tags := c.PostForm("tags")
	sourceType := c.DefaultPostForm("source_type", "local")

	// 1) 计算 SHA-256
	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无法读取文件")
		return
	}
	hasher := sha256.New()
	_, err = io.Copy(hasher, f)
	f.Close()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "计算校验和失败: "+err.Error())
		return
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// 2) 持久化（事务）
	var createdAsset model.ModelAsset
	err = h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		// 2.1 生成 asset_no
		assetNo, err := model.NewModelAssetID(c.Request.Context(), tx)
		if err != nil {
			return fmt.Errorf("生成资产编号失败: %w", err)
		}
		entityID := model.NewUUID()
		// 2.2 检查 SHA-256 是否已存在
		var existingFile model.ModelFile
		dupErr := tx.Where("checksum_sha256 = ? AND format = ?", checksum, strings.TrimPrefix(ext, ".")).First(&existingFile).Error
		var fileID model.ID
		if dupErr == nil {
			fileID = existingFile.ID
			tx.Model(&existingFile).Update("ref_count", gorm.Expr("ref_count + 1"))
		} else {
			f2, err := fileHeader.Open()
			if err != nil {
				return err
			}
			defer f2.Close()
			saved, err := h.storage.Save(storagesvc.SaveInput{
				OriginalName: fileHeader.Filename,
				MimeType:     mime,
				EntityType:   "model_asset",
				EntityID:     entityID,
				Category:     "model_3d",
				Reader:       f2,
			})
			if err != nil {
				return fmt.Errorf("保存文件失败: %w", err)
			}
			mf := model.ModelFile{
				ID:             model.NewUUID(),
				AssetID:        entityID,
				Version:        1,
				Format:         strings.TrimPrefix(ext, "."),
				OriginalName:   fileHeader.Filename,
				StoragePath:    saved.StoragePath,
				FileSize:       saved.FileSize,
				MimeType:       mime,
				ChecksumSHA256: checksum,
				RefCount:       1,
				UploadedBy:     &userID,
			}
			if err := tx.Create(&mf).Error; err != nil {
				return err
			}
			fileID = mf.ID
		}
		// 2.3 创建资产
		var specBytes []byte
		if specParams != "" {
			if !json.Valid([]byte(specParams)) {
				return errors.New("spec_params 不是合法 JSON")
			}
			specBytes = []byte(specParams)
		}
		var tagBytes []byte
		if tags != "" {
			if !json.Valid([]byte(tags)) {
				return errors.New("tags 不是合法 JSON")
			}
			tagBytes = []byte(tags)
		}
		uid := userID
		createdAsset = model.ModelAsset{
			ID:             entityID,
			AssetNo:        assetNo,
			Name:           name,
			Category:       category,
			Industry:       industry,
			Manufacturer:   manufacturer,
			ModelNo:        modelNo,
			SpecParams:     specBytes,
			Tags:           tagBytes,
			SourceType:     sourceType,
			CurrentVersion: 1,
			CurrentFileID:  &fileID,
			Status:         "active",
			CreatedBy:      &uid,
		}
		if err := tx.Create(&createdAsset).Error; err != nil {
			return err
		}
		// 2.4 创建版本快照
		mv := model.ModelVersion{
			ID:         model.NewUUID(),
			AssetID:    createdAsset.ID,
			Version:    1,
			FileID:     fileID,
			ChangeNote: "初始版本",
			CreatedBy:  &uid,
		}
		if err := tx.Create(&mv).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, createdAsset)
}

// Update 修改资产元数据
func (h *ModelAssetHandler) Update(c *gin.Context) {
	id := paramModelID(c)
	var input struct {
		Name         *string `json:"name"`
		Description  *string `json:"description"`
		Category     *string `json:"category"`
		Industry     *string `json:"industry"`
		Manufacturer *string `json:"manufacturer"`
		ModelNo      *string `json:"model_no"`
		SpecParams   *string `json:"spec_params"`
		Tags         *string `json:"tags"`
		Status       *string `json:"status"`
		IsPublic     *bool   `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	updates := map[string]any{"lock_version": gorm.Expr("lock_version + 1")}
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.Category != nil {
		updates["category"] = *input.Category
	}
	if input.Industry != nil {
		updates["industry"] = *input.Industry
	}
	if input.Manufacturer != nil {
		updates["manufacturer"] = *input.Manufacturer
	}
	if input.ModelNo != nil {
		updates["model_no"] = *input.ModelNo
	}
	if input.SpecParams != nil {
		if !json.Valid([]byte(*input.SpecParams)) {
			response.Error(c, http.StatusBadRequest, 400, "spec_params 不是合法 JSON")
			return
		}
		updates["spec_params"] = *input.SpecParams
	}
	if input.Tags != nil {
		if !json.Valid([]byte(*input.Tags)) {
			response.Error(c, http.StatusBadRequest, 400, "tags 不是合法 JSON")
			return
		}
		updates["tags"] = *input.Tags
	}
	if input.Status != nil {
		updates["status"] = *input.Status
	}
	if input.IsPublic != nil {
		updates["is_public"] = *input.IsPublic
	}
	if err := h.db.WithContext(c.Request.Context()).Model(&model.ModelAsset{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	var asset model.ModelAsset
	h.db.WithContext(c.Request.Context()).First(&asset, "id = ?", id)
	response.OK(c, asset)
}

// Delete 删除资产
func (h *ModelAssetHandler) Delete(c *gin.Context) {
	id := paramModelID(c)
	var bindCount int64
	h.db.WithContext(c.Request.Context()).Model(&model.BOMItemModel{}).Where("model_asset_id = ? AND is_active = TRUE", id).Count(&bindCount)
	if bindCount > 0 {
		response.Error(c, http.StatusConflict, 409, fmt.Sprintf("该资产有 %d 个活跃绑定，请先解绑后再删除", bindCount))
		return
	}
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var files []model.ModelFile
		if err := tx.Where("asset_id = ?", id).Find(&files).Error; err != nil {
			return err
		}
		for _, f := range files {
			if err := tx.Model(&model.ModelFile{}).Where("id = ?", f.ID).Update("ref_count", gorm.Expr("ref_count - 1")).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("asset_id = ?", id).Delete(&model.ModelVersion{}).Error; err != nil {
			return err
		}
		if err := tx.Where("asset_id = ?", id).Delete(&model.ModelFile{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", id).Delete(&model.ModelAsset{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// UploadVersion 上传新版本
func (h *ModelAssetHandler) UploadVersion(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, modelAssetMaxUploadBytes+1024*1024)
	id := paramModelID(c)
	userIDStr, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	userID := model.ID(userIDStr)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请上传文件")
		return
	}
	if fileHeader.Size > modelAssetMaxUploadBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, 413, "文件超过 200MB 限制")
		return
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	mime, ok := modelLibraryFormats[ext]
	if !ok {
		response.Error(c, http.StatusBadRequest, 400, "不支持的格式: "+ext)
		return
	}
	changeNote := c.PostForm("change_note")
	var createdVersion model.ModelVersion
	err = h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var asset model.ModelAsset
		if err := tx.First(&asset, "id = ?", id).Error; err != nil {
			return err
		}
		newVersion := asset.CurrentVersion + 1
		f, err := fileHeader.Open()
		if err != nil {
			return err
		}
		hasher := sha256.New()
		io.Copy(hasher, f)
		f.Close()
		checksum := hex.EncodeToString(hasher.Sum(nil))
		f2, err := fileHeader.Open()
		if err != nil {
			return err
		}
		defer f2.Close()
		saved, err := h.storage.Save(storagesvc.SaveInput{
			OriginalName: fileHeader.Filename,
			MimeType:     mime,
			EntityType:   "model_asset",
			EntityID:     id,
			Category:     "model_3d",
			Reader:       f2,
		})
		if err != nil {
			return fmt.Errorf("保存文件失败: %w", err)
		}
		mf := model.ModelFile{
			ID:             model.NewUUID(),
			AssetID:        id,
			Version:        newVersion,
			Format:         strings.TrimPrefix(ext, "."),
			OriginalName:   fileHeader.Filename,
			StoragePath:    saved.StoragePath,
			FileSize:       saved.FileSize,
			MimeType:       mime,
			ChecksumSHA256: checksum,
			RefCount:       1,
			UploadedBy:     &userID,
		}
		if err := tx.Create(&mf).Error; err != nil {
			return err
		}
		uid := userID
		createdVersion = model.ModelVersion{
			ID:         model.NewUUID(),
			AssetID:    id,
			Version:    newVersion,
			FileID:     mf.ID,
			ChangeNote: changeNote,
			CreatedBy:  &uid,
		}
		if err := tx.Create(&createdVersion).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.ModelAsset{}).Where("id = ?", id).Updates(map[string]any{
			"current_version": newVersion,
			"current_file_id": mf.ID,
			"lock_version":    gorm.Expr("lock_version + 1"),
		}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, createdVersion)
}

// DownloadFile 下载模型文件
func (h *ModelAssetHandler) DownloadFile(c *gin.Context) {
	id := paramModelID(c)
	var asset model.ModelAsset
	if err := h.db.WithContext(c.Request.Context()).First(&asset, "id = ?", id).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "模型资产不存在")
		return
	}
	if asset.CurrentFileID == nil {
		response.Error(c, http.StatusNotFound, 404, "资产未关联文件")
		return
	}
	var file model.ModelFile
	if err := h.db.WithContext(c.Request.Context()).First(&file, "id = ?", asset.CurrentFileID).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "物理文件不存在")
		return
	}
	reader, err := h.storage.Open(file.StoragePath)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "打开文件失败: "+err.Error())
		return
	}
	defer reader.Close()
	c.Header("Content-Disposition", contentDisposition("inline", file.OriginalName))
	c.DataFromReader(http.StatusOK, file.FileSize, file.MimeType, reader, nil)
}

// Preview 返回预览图
func (h *ModelAssetHandler) Preview(c *gin.Context) {
	id := paramModelID(c)
	var file model.ModelFile
	if err := h.db.WithContext(c.Request.Context()).Where("asset_id = ? AND preview_path IS NOT NULL AND preview_path <> ''", id).Order("version DESC").First(&file).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "未设置预览图")
		return
	}
	reader, err := h.storage.Open(file.PreviewPath)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "打开预览图失败: "+err.Error())
		return
	}
	defer reader.Close()
	c.DataFromReader(http.StatusOK, file.FileSize, "image/png", reader, nil)
}

// ListSources 列出已注册的所有模型来源
func (h *ModelAssetHandler) ListSources(c *gin.Context) {
	names := h.sources.ListNames()
	items := make([]gin.H, 0, len(names))
	for _, n := range names {
		items = append(items, gin.H{"name": n, "display": strings.ToUpper(n)})
	}
	response.OK(c, gin.H{"sources": items})
}

// SearchSources 在指定适配器中搜索模型
func (h *ModelAssetHandler) SearchSources(c *gin.Context) {
	var input struct {
		Source string               `json:"source"`
		Query  modelsrc.SearchQuery `json:"query"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效: "+err.Error())
		return
	}
	if input.Source == "" {
		input.Source = modelsrc.LocalAdapterName
	}
	adapter, err := h.sources.Get(input.Source)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	results, total, err := adapter.Search(c.Request.Context(), input.Query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	page, pageSize := parsePagination(c)
	response.OK(c, gin.H{"list": results, "total": total, "page": page, "page_size": pageSize})
}

// HealthSources 健康检查所有适配器
func (h *ModelAssetHandler) HealthSources(c *gin.Context) {
	type item struct {
		Name    string `json:"name"`
		Healthy bool   `json:"healthy"`
		Error   string `json:"error,omitempty"`
	}
	names := h.sources.ListNames()
	out := make([]item, 0, len(names))
	for _, n := range names {
		a, err := h.sources.Get(n)
		if err != nil {
			out = append(out, item{Name: n, Healthy: false, Error: err.Error()})
			continue
		}
		if err := a.HealthCheck(c.Request.Context()); err != nil {
			out = append(out, item{Name: n, Healthy: false, Error: err.Error()})
			continue
		}
		out = append(out, item{Name: n, Healthy: true})
	}
	response.OK(c, gin.H{"sources": out})
}

// DownloadLocalFile 本地预置模型下载
func (h *ModelAssetHandler) DownloadLocalFile(c *gin.Context) {
	sourceID := c.Param("sourceId")
	adapter, err := h.sources.Get(modelsrc.LocalAdapterName)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	m, err := adapter.Import(c.Request.Context(), sourceID)
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, err.Error())
		return
	}
	rootDir := "./storage/model_library"
	path := filepath.Join(rootDir, sourceID+"."+m.Format)
	c.Header("Content-Disposition", contentDisposition("inline", sourceID+"."+m.Format))
	c.File(path)
}
