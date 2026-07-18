// Package model_source 提供 3D 模型来源适配层
// 通过 SourceAdapter 接口接入本地默认实现与第三方平台（TraceParts/3DContentCentral）
package model_source

import (
	"context"
	"errors"
)

// ErrNotImplemented 适配器未实现
var ErrNotImplemented = errors.New("适配器未实现")

// SearchQuery 适配器搜索参数
type SearchQuery struct {
	Keyword     string   `json:"keyword"`
	Category    string   `json:"category"`
	Industry    string   `json:"industry"`
	Manufacturer string  `json:"manufacturer"`
	Formats     []string `json:"formats"` // glb/gltf/obj/fbx/step/iges
	Page        int      `json:"page"`
	PageSize    int      `json:"page_size"`
}

// SearchResult 适配器搜索结果
type SearchResult struct {
	SourceID     string  `json:"source_id"`     // 第三方平台原始 ID
	SourceName   string  `json:"source_name"`   // 来源名称
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Manufacturer string  `json:"manufacturer"`
	ModelNo      string  `json:"model_no"`
	Format       string  `json:"format"`
	PreviewURL   string  `json:"preview_url"`
	DownloadURL  string  `json:"download_url"`
	FileSize     int64   `json:"file_size"`
	Score        float64 `json:"score"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// ImportedModel 导入的模型元数据（适配器 Import 阶段返回）
type ImportedModel struct {
	SourceID     string  `json:"source_id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Manufacturer string  `json:"manufacturer"`
	ModelNo      string  `json:"model_no"`
	Format       string  `json:"format"`
	DownloadURL  string  `json:"download_url"`
	FileSize     int64   `json:"file_size"`
	PreviewURL   string  `json:"preview_url"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// ModelMetadata 模型的元数据
type ModelMetadata struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Manufacturer string  `json:"manufacturer"`
	ModelNo      string  `json:"model_no"`
	Format       string  `json:"format"`
	FileSize     int64   `json:"file_size"`
	PreviewURL   string  `json:"preview_url"`
	Extra        map[string]any `json:"extra,omitempty"`
}

// SourceAdapter 第三方 3D 模型平台适配器接口
// 所有第三方平台（TraceParts/3DContentCentral 等）实现此接口
// 适配器在搜索后不直接下载文件，而是返回 DownloadURL，
// 由前端或后端下载任务异步拉取并落到 storage 服务
type SourceAdapter interface {
	// Name 适配器名称
	Name() string
	// Search 搜索模型
	Search(ctx context.Context, q SearchQuery) ([]SearchResult, int64, error)
	// Import 获取导入元数据（用于二次确认）
	Import(ctx context.Context, sourceID string) (*ImportedModel, error)
	// GetMetadata 获取详细元数据
	GetMetadata(ctx context.Context, sourceID string) (*ModelMetadata, error)
	// HealthCheck 健康检查
	HealthCheck(ctx context.Context) error
}
