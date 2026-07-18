package model_source

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// LocalAdapter 默认本地适配器
// 扫描 storage/model_library/ 目录下预置模型文件 + 同名 .meta.json sidecar
// Sidecar JSON 格式：
//
//	{
//	  "source_id": "local-sz-transformer-10kv",
//	  "title": "10kV 油浸式变压器",
//	  "description": "...",
//	  "manufacturer": "特变电工",
//	  "model_no": "S11-M-400",
//	  "format": "glb",
//	  "preview_url": "/static/models/.../preview.png",
//	  "file_size": 1234567,
//	  "category": "transformer",
//	  "industry": "power",
//	  "tags": ["10kV","高压","变压器"]
//	}
type LocalAdapter struct {
	rootDir     string
	index       map[string]*ImportedModel
	indexMu     sync.RWMutex
	lastScanned time.Time
}

const LocalAdapterName = "local"

// NewLocalAdapter 构造本地适配器
// rootDir 例如：./storage/model_library
func NewLocalAdapter(rootDir string) *LocalAdapter {
	a := &LocalAdapter{rootDir: rootDir, index: make(map[string]*ImportedModel)}
	_ = a.rebuildIndex()
	return a
}

func (a *LocalAdapter) Name() string { return LocalAdapterName }

func (a *LocalAdapter) HealthCheck(ctx context.Context) error {
	if _, err := os.Stat(a.rootDir); err != nil {
		return fmt.Errorf("local model root not accessible: %w", err)
	}
	return nil
}

func (a *LocalAdapter) Search(ctx context.Context, q SearchQuery) ([]SearchResult, int64, error) {
	a.indexMu.RLock()
	results := make([]*ImportedModel, 0, len(a.index))
	for _, m := range a.index {
		results = append(results, m)
	}
	a.indexMu.RUnlock()

	filtered := make([]SearchResult, 0, len(results))
	for _, m := range results {
		if q.Keyword != "" {
			kw := strings.ToLower(q.Keyword)
			hay := strings.ToLower(strings.Join([]string{m.Title, m.Description, m.Manufacturer, m.ModelNo}, " "))
			if !strings.Contains(hay, kw) {
				continue
			}
		}
		if q.Category != "" {
			cat, _ := m.Metadata["category"].(string)
			if !strings.EqualFold(cat, q.Category) {
				continue
			}
		}
		if q.Industry != "" {
			ind, _ := m.Metadata["industry"].(string)
			if !strings.EqualFold(ind, q.Industry) {
				continue
			}
		}
		if q.Manufacturer != "" && !strings.EqualFold(m.Manufacturer, q.Manufacturer) {
			continue
		}
		filtered = append(filtered, SearchResult{
			SourceID:     m.SourceID,
			SourceName:   a.Name(),
			Title:        m.Title,
			Description:  m.Description,
			Manufacturer: m.Manufacturer,
			ModelNo:      m.ModelNo,
			Format:       m.Format,
			PreviewURL:   m.PreviewURL,
			DownloadURL:  fmt.Sprintf("/api/v1/model-assets/local/%s/file", m.SourceID),
			FileSize:     m.FileSize,
			Score:        1.0,
			Metadata:     m.Metadata,
		})
	}
	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Title < filtered[j].Title })

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	total := int64(len(filtered))
	start := (page - 1) * pageSize
	if start > len(filtered) {
		return []SearchResult{}, total, nil
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total, nil
}

func (a *LocalAdapter) Import(ctx context.Context, sourceID string) (*ImportedModel, error) {
	a.indexMu.RLock()
	defer a.indexMu.RUnlock()
	m, ok := a.index[sourceID]
	if !ok {
		return nil, fmt.Errorf("本地模型不存在: %s", sourceID)
	}
	return m, nil
}

func (a *LocalAdapter) GetMetadata(ctx context.Context, sourceID string) (*ModelMetadata, error) {
	m, err := a.Import(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	return &ModelMetadata{
		Title:        m.Title,
		Description:  m.Description,
		Manufacturer: m.Manufacturer,
		ModelNo:      m.ModelNo,
		Format:       m.Format,
		FileSize:     m.FileSize,
		PreviewURL:   m.PreviewURL,
		Extra:        m.Metadata,
	}, nil
}

// rebuildIndex 扫描 rootDir 重建索引
func (a *LocalAdapter) rebuildIndex() error {
	a.indexMu.Lock()
	defer a.indexMu.Unlock()
	a.index = make(map[string]*ImportedModel)
	entries, err := os.ReadDir(a.rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			a.lastScanned = time.Now()
			return nil
		}
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !isSupportedFormat(ext) {
			continue
		}
		base := strings.TrimSuffix(name, ext)
		metaPath := filepath.Join(a.rootDir, base+".meta.json")
		im := &ImportedModel{
			SourceID:  base,
			Title:     base,
			Format:    strings.TrimPrefix(ext, "."),
			FileSize:  fileSizeOrZero(filepath.Join(a.rootDir, name)),
		}
		if data, err := os.ReadFile(metaPath); err == nil {
			var meta map[string]any
			if err := json.Unmarshal(data, &meta); err == nil {
				if v, ok := meta["title"].(string); ok {
					im.Title = v
				}
				if v, ok := meta["description"].(string); ok {
					im.Description = v
				}
				if v, ok := meta["manufacturer"].(string); ok {
					im.Manufacturer = v
				}
				if v, ok := meta["model_no"].(string); ok {
					im.ModelNo = v
				}
				if v, ok := meta["preview_url"].(string); ok {
					im.PreviewURL = v
				}
				im.Metadata = meta
			}
		}
		a.index[base] = im
	}
	a.lastScanned = time.Now()
	return nil
}

func isSupportedFormat(ext string) bool {
	switch ext {
	case ".glb", ".gltf", ".obj", ".fbx", ".step", ".stp", ".iges", ".igs":
		return true
	}
	return false
}

func fileSizeOrZero(p string) int64 {
	fi, err := os.Stat(p)
	if err != nil {
		return 0
	}
	return fi.Size()
}
