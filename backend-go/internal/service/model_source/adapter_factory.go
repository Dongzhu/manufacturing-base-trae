package model_source

import (
	"fmt"
	"sort"
	"sync"
)

// Factory 适配器工厂：注册/获取/列出所有 SourceAdapter
type Factory struct {
	mu       sync.RWMutex
	adapters map[string]SourceAdapter
	order    []string
}

var defaultFactory = &Factory{adapters: make(map[string]SourceAdapter)}

// NewFactory 创建带初始化 map 的工厂（供测试或非默认实例使用）
func NewFactory() *Factory {
	return &Factory{adapters: make(map[string]SourceAdapter)}
}

// Default 返回默认工厂
func Default() *Factory { return defaultFactory }

// Register 注册适配器
func (f *Factory) Register(a SourceAdapter) error {
	if a == nil {
		return fmt.Errorf("adapter is nil")
	}
	name := a.Name()
	if name == "" {
		return fmt.Errorf("adapter name empty")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.adapters[name]; exists {
		return fmt.Errorf("adapter already registered: %s", name)
	}
	f.adapters[name] = a
	f.order = append(f.order, name)
	return nil
}

// MustRegister panic on error
func (f *Factory) MustRegister(a SourceAdapter) {
	if err := f.Register(a); err != nil {
		panic(err)
	}
}

// Get 获取已注册适配器
func (f *Factory) Get(name string) (SourceAdapter, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	a, ok := f.adapters[name]
	if !ok {
		return nil, fmt.Errorf("adapter not found: %s", name)
	}
	return a, nil
}

// ListNames 返回所有已注册适配器名称（按注册顺序）
func (f *Factory) ListNames() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]string, len(f.order))
	copy(out, f.order)
	return out
}

// ListWithHealth 列出所有适配器及健康状态（健康检查由 handler 调用 HealthCheck 自行补充）
func (f *Factory) ListWithHealth() []AdapterInfo {
	f.mu.RLock()
	defer f.mu.RUnlock()
	infos := make([]AdapterInfo, 0, len(f.order))
	for _, name := range f.order {
		infos = append(infos, AdapterInfo{Name: name})
	}
	sort.SliceStable(infos, func(i, j int) bool { return infos[i].Name < infos[j].Name })
	return infos
}

// AdapterInfo 适配器信息（用于前端展示）
type AdapterInfo struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Healthy     bool   `json:"healthy"`
	Note        string `json:"note,omitempty"`
}
