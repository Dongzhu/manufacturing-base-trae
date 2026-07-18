package template

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"strings"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/dberr"
	"gorm.io/gorm"
)

var (
	ErrNotFound       = errors.New("模板不存在")
	ErrInvalidStatus  = errors.New("非法的状态变更")
	ErrPresetLocked   = errors.New("预置模板不可修改")
	ErrVersionMissing = errors.New("目标版本不存在")
)

// 模板状态常量
const (
	StatusDraft     = "draft"
	StatusActive    = "active"
	StatusDeprecated = "deprecated"
	StatusArchived  = "archived"
)

// TemplateSource 版本表来源标识
const (
	SourceCustom  = "custom"
	SourceQuality = "quality"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type UpsertInput struct {
	TemplateCode string
	TemplateName string
	Description  string
	EntityType   string
	Category     string
	Tags         string
	TemplateType string
	Content      string
	DataMapping  map[string]interface{}
	IsDefault    bool
	Status       string
	CreatedBy    *model.ID
}

// ListFilter 列表过滤
type ListFilter struct {
	EntityType string
	Category   string
	Status     string
	Search     string
	Tags       string
}

func (s *Service) List(ctx context.Context, entityType string) ([]model.CustomTemplate, error) {
	return s.ListWithFilter(ctx, ListFilter{EntityType: entityType})
}

func (s *Service) ListWithFilter(ctx context.Context, f ListFilter) ([]model.CustomTemplate, error) {
	var items []model.CustomTemplate
	dbq := s.db.WithContext(ctx).Model(&model.CustomTemplate{})
	if f.EntityType != "" {
		dbq = dbq.Where("entity_type = ?", f.EntityType)
	}
	if f.Category != "" {
		dbq = dbq.Where("category = ?", f.Category)
	}
	if f.Status != "" {
		dbq = dbq.Where("status = ?", f.Status)
	}
	if f.Tags != "" {
		dbq = dbq.Where("tags LIKE ?", "%"+f.Tags+"%")
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		dbq = dbq.Where("template_code LIKE ? OR template_name LIKE ? OR description LIKE ?", like, like, like)
	}
	if err := dbq.Order("is_default DESC, template_name ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, id model.ID) (*model.CustomTemplate, error) {
	var t model.CustomTemplate
	if err := s.db.WithContext(ctx).First(&t, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (s *Service) GetDefault(ctx context.Context, entityType string) (*model.CustomTemplate, error) {
	var t model.CustomTemplate
	err := s.db.WithContext(ctx).
		Where("entity_type = ? AND is_default = ? AND status = ?", entityType, true, StatusActive).
		Order("version DESC").
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 降级:任意 is_default
			err = s.db.WithContext(ctx).
				Where("entity_type = ? AND is_default = ?", entityType, true).
				Order("version DESC").
				First(&t).Error
			if err != nil {
				return nil, ErrNotFound
			}
		} else {
			return nil, err
		}
	}
	return &t, nil
}

func (s *Service) Create(ctx context.Context, in UpsertInput) (*model.CustomTemplate, error) {
	if in.Status == "" {
		in.Status = StatusDraft
	}
	mappingBytes, _ := json.Marshal(in.DataMapping)
	t := model.CustomTemplate{
		ID:           model.NewUUID(),
		TemplateCode: in.TemplateCode,
		TemplateName: in.TemplateName,
		Description:  in.Description,
		EntityType:   in.EntityType,
		Category:     defaultStr(in.Category, "custom"),
		Tags:         in.Tags,
		TemplateType: in.TemplateType,
		Content:      in.Content,
		DataMapping:  mappingBytes,
		IsDefault:    in.IsDefault,
		Status:       in.Status,
		Version:      1,
		CreatedBy:    in.CreatedBy,
	}
	if in.IsDefault {
		// 同一 entity_type 只允许一个默认
		s.db.WithContext(ctx).Model(&model.CustomTemplate{}).
			Where("entity_type = ?", in.EntityType).
			Update("is_default", false)
	}
	if err := s.db.WithContext(ctx).Create(&t).Error; err != nil {
		return nil, err
	}
	// 写入初始版本快照
	_ = s.writeVersionSnapshot(ctx, &t, "create", "初始创建", in.CreatedBy)
	return &t, nil
}

func (s *Service) Update(ctx context.Context, id model.ID, in UpsertInput) (*model.CustomTemplate, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	mappingBytes, _ := json.Marshal(in.DataMapping)
	status := t.Status
	if in.Status != "" {
		status = in.Status
	}
	updates := map[string]interface{}{
		"template_name": in.TemplateName,
		"description":   in.Description,
		"category":      defaultStr(in.Category, t.Category),
		"tags":          in.Tags,
		"content":       in.Content,
		"data_mapping":  mappingBytes,
		"version":       t.Version + 1,
		"status":        status,
		"updated_at":    time.Now(),
	}
	if in.IsDefault {
		s.db.WithContext(ctx).Model(&model.CustomTemplate{}).
			Where("entity_type = ? AND id <> ?", t.EntityType, id).
			Update("is_default", false)
		updates["is_default"] = true
	}
	if err := s.db.WithContext(ctx).Model(t).Updates(updates).Error; err != nil {
		return nil, err
	}
	// 写版本快照
	updated, _ := s.Get(ctx, id)
	if updated != nil {
		_ = s.writeVersionSnapshot(ctx, updated, "update", "内容更新", in.CreatedBy)
	}
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id model.ID) error {
	res := s.db.WithContext(ctx).Delete(&model.CustomTemplate{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	// 同步删除版本快照
	dberr.LogWarn("template delete version snapshots",
		s.db.WithContext(ctx).Where("template_source = ? AND template_id = ?", SourceCustom, id).
			Delete(&model.TemplateVersion{}).Error)
	return res.Error
}

// Clone 克隆模板(深拷贝,生成新 code)
func (s *Service) Clone(ctx context.Context, id model.ID, newCode string, operator *model.ID) (*model.CustomTemplate, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if newCode == "" {
		newCode = t.TemplateCode + "_COPY_" + time.Now().Format("20060102150405")
	}
	cloneIn := UpsertInput{
		TemplateCode: newCode,
		TemplateName: t.TemplateName + " (副本)",
		Description:  t.Description,
		EntityType:   t.EntityType,
		Category:     t.Category,
		Tags:         t.Tags,
		TemplateType: t.TemplateType,
		Content:      t.Content,
		DataMapping:  map[string]interface{}{},
		IsDefault:    false,
		Status:       StatusDraft,
		CreatedBy:    operator,
	}
	// 解析 data_mapping
	if len(t.DataMapping) > 0 {
		_ = json.Unmarshal(t.DataMapping, &cloneIn.DataMapping)
	}
	return s.Create(ctx, cloneIn)
}

// Publish 状态变更:任意状态 → active
func (s *Service) Publish(ctx context.Context, id model.ID, operator *model.ID) (*model.CustomTemplate, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status == StatusActive {
		return t, nil // 幂等
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(t).Updates(map[string]interface{}{
		"status":            StatusActive,
		"last_published_at": &now,
		"last_published_by": operator,
		"updated_at":        now,
	}).Error; err != nil {
		return nil, err
	}
	updated, _ := s.Get(ctx, id)
	if updated != nil {
		_ = s.writeVersionSnapshot(ctx, updated, "publish", "发布为正式版本", operator)
	}
	return updated, nil
}

// Deprecate 状态变更:active → deprecated(已弃用,仍可查询但不可作为默认)
func (s *Service) Deprecate(ctx context.Context, id model.ID, operator *model.ID) (*model.CustomTemplate, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status == StatusDeprecated {
		return t, nil
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(t).Updates(map[string]interface{}{
		"status":     StatusDeprecated,
		"is_default": false,
		"updated_at": now,
	}).Error; err != nil {
		return nil, err
	}
	updated, _ := s.Get(ctx, id)
	if updated != nil {
		_ = s.writeVersionSnapshot(ctx, updated, "deprecate", "弃用模板", operator)
	}
	return updated, nil
}

// Archive 状态变更:任意状态 → archived(归档)
func (s *Service) Archive(ctx context.Context, id model.ID, operator *model.ID) (*model.CustomTemplate, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status == StatusArchived {
		return t, nil
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(t).Updates(map[string]interface{}{
		"status":     StatusArchived,
		"is_default": false,
		"updated_at": now,
	}).Error; err != nil {
		return nil, err
	}
	updated, _ := s.Get(ctx, id)
	if updated != nil {
		_ = s.writeVersionSnapshot(ctx, updated, "archive", "归档模板", operator)
	}
	return updated, nil
}

// ListVersions 列出模板的所有历史版本(倒序)
func (s *Service) ListVersions(ctx context.Context, templateID model.ID) ([]model.TemplateVersion, error) {
	var versions []model.TemplateVersion
	if err := s.db.WithContext(ctx).
		Where("template_source = ? AND template_id = ?", SourceCustom, templateID).
		Order("version_number DESC").
		Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

// GetVersion 获取指定版本号快照
func (s *Service) GetVersion(ctx context.Context, templateID model.ID, versionNumber int) (*model.TemplateVersion, error) {
	var v model.TemplateVersion
	if err := s.db.WithContext(ctx).
		Where("template_source = ? AND template_id = ? AND version_number = ?", SourceCustom, templateID, versionNumber).
		First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVersionMissing
		}
		return nil, err
	}
	return &v, nil
}

// RollbackToVersion 回滚到指定版本(根据快照恢复主表字段,生成新版本号记录)
func (s *Service) RollbackToVersion(ctx context.Context, templateID model.ID, versionNumber int, operator *model.ID) (*model.CustomTemplate, error) {
	v, err := s.GetVersion(ctx, templateID, versionNumber)
	if err != nil {
		return nil, err
	}
	var snap model.CustomTemplate
	if err := json.Unmarshal([]byte(v.Snapshot), &snap); err != nil {
		return nil, fmt.Errorf("快照解析失败: %w", err)
	}
	t, err := s.Get(ctx, templateID)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{
		"template_name": snap.TemplateName,
		"description":   snap.Description,
		"category":      snap.Category,
		"tags":          snap.Tags,
		"content":       snap.Content,
		"data_mapping":  snap.DataMapping,
		"version":       t.Version + 1,
		"status":        t.Status,
		"updated_at":    time.Now(),
	}
	if err := s.db.WithContext(ctx).Model(t).Updates(updates).Error; err != nil {
		return nil, err
	}
	rolled, _ := s.Get(ctx, templateID)
	if rolled != nil {
		summary := fmt.Sprintf("回滚到版本 v%d", versionNumber)
		_ = s.writeVersionSnapshot(ctx, rolled, "rollback", summary, operator)
	}
	return rolled, nil
}

// writeVersionSnapshot 内部:写入版本快照(每次创建/更新/发布/弃用/回滚时调用)
func (s *Service) writeVersionSnapshot(ctx context.Context, t *model.CustomTemplate, changeType, summary string, operator *model.ID) error {
	if t == nil {
		return nil
	}
	snapBytes, err := json.Marshal(t)
	if err != nil {
		return err
	}
	// 先把同 template 的所有版本 is_current = false
	if err := s.db.WithContext(ctx).Model(&model.TemplateVersion{}).
		Where("template_source = ? AND template_id = ?", SourceCustom, t.ID).
		Update("is_current", false).Error; err != nil {
		return err
	}
	v := &model.TemplateVersion{
		ID:             model.NewUUID(),
		TemplateSource: SourceCustom,
		TemplateID:     t.ID,
		VersionNumber:  t.Version,
		Snapshot:       string(snapBytes),
		ChangeSummary:  summary,
		ChangeType:     changeType,
		ChangedBy:      operator,
		ChangedAt:      time.Now(),
		IsCurrent:      true,
	}
	return s.db.WithContext(ctx).Create(v).Error
}

func (s *Service) Render(ctx context.Context, entityType string, data map[string]interface{}) (string, error) {
	tpl, err := s.GetDefault(ctx, entityType)
	if err != nil {
		return "", err
	}
	return RenderContent(tpl.Content, data)
}

// RenderAdvanced 支持 css_override / js_override 注入的高级渲染入口。
// overrides 可选键：
//   - css_override: 追加到 <head> 中的额外 CSS（原样嵌入 <style> 块
//   - js_override: 追加到 <body> 末尾的额外脚本
//   - html_template: 覆盖模板内容（可选）
//   - theme_color: 主题色,会注入到 <style>:root --primary
func (s *Service) RenderAdvanced(ctx context.Context, entityType string, data map[string]interface{}, overrides map[string]interface{}) (string, error) {
	content := ""
	if overrides != nil {
		if v, ok := overrides["html_template"].(string); ok && v != "" {
			content = v
		}
	}
	if content == "" {
		tpl, err := s.GetDefault(ctx, entityType)
		if err != nil {
			return "", err
		}
		content = tpl.Content
	}
	body, err := RenderContent(content, data)
	if err != nil {
		return "", err
	}
	if overrides == nil {
		return body, nil
	}
	css, _ := overrides["css_override"].(string)
	js, _ := overrides["js_override"].(string)
	themeColor, _ := overrides["theme_color"].(string)
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n")
	if themeColor != "" {
		sb.WriteString(fmt.Sprintf("<style>:root{--primary:%s}</style>\n", template.HTMLEscapeString(themeColor)))
	}
	if css != "" {
		sb.WriteString("<style>\n")
		sb.WriteString(sanitizeStyleOverride(css))
		sb.WriteString("\n</style>\n")
	}
	sb.WriteString("</head>\n<body>\n")
	sb.WriteString(body)
	if js != "" {
		sb.WriteString("\n<script>")
		sb.WriteString(sanitizeScriptOverride(js))
		sb.WriteString("</script>")
	}
	sb.WriteString("\n</body>\n</html>")
	return sb.String(), nil
}

// RenderContent 使用扩展 FuncMap 渲染模板内容
// 支持的自定义函数：
//   - now "2006-01-02" / now "..."（无参数时默认 RFC3339，单参数时为指定 layout）
//   - toJson v
//   - eq a b
//   - formatNumber n 格式化 （保留2位）
//   - foreach items template_text：items 为数组/items 遍历文本
//   - safeHTML s：直接输出未转义 HTML（内部安全标记）
// 注意：默认 Go html/template 会自动转义，safeHTML 仅当明确需要绕过转义使用
func RenderContent(content string, data map[string]interface{}) (string, error) {
	t := template.New("doc").Funcs(template.FuncMap{
		"now": func(args ...string) string {
			if len(args) > 0 {
				return time.Now().Format(args[0])
			}
			return time.Now().Format(time.RFC3339)
		},
		"toJson": func(v interface{}) string {
			b, err := json.Marshal(v)
			if err != nil {
				return fmt.Sprintf("\"error:%s\"", err.Error())
			}
			return string(b)
		},
		"eq": func(a, b interface{}) bool {
			return fmt.Sprint(a) == fmt.Sprint(b)
		},
		"formatNumber": func(v interface{}, decimals ...int) string {
			n, ok := toFloat(v)
			if !ok {
				return fmt.Sprint(v)
			}
			d := 2
			if len(decimals) > 0 {
				d = decimals[0]
			}
			return strconvFormatFloat(n, d)
		},
		"foreach": func(items interface{}, text string) string {
			arr, ok := items.([]interface{})
			if !ok {
				return ""
			}
			var sb strings.Builder
			for i, item := range arr {
				_ = i
				s, _ := json.Marshal(item)
				rendered := strings.ReplaceAll(text, "{{item}}", string(s))
				rendered = strings.ReplaceAll(rendered, "{{.item}}", string(s))
				sb.WriteString(rendered)
			}
			return sb.String()
		},
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		"upper": func(s string) string { return strings.ToUpper(s) },
		"lower": func(s string) string { return strings.ToLower(s) },
		"truncate": func(s string, n int) string {
			if n <= 0 || len(s) <= n {
				return s
			}
			return s[:n] + "..."
		},
	})
	parsed, err := t.Parse(content)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// sanitizeStyleOverride 净化用户注入的 CSS（去除 javascript:/expression 等危险模式）
func sanitizeStyleOverride(s string) string {
	out := s
	out = strings.ReplaceAll(out, "javascript:", "")
	out = strings.ReplaceAll(out, "expression(", "expr_blocked(")
	out = strings.ReplaceAll(out, "@import", "@blocked")
	out = strings.ReplaceAll(out, "behavior:", "behavior-blocked:")
	return out
}

// sanitizeScriptOverride 净化用户注入的脚本（不阻止 data: 危险协议，此处做简易净化）
func sanitizeScriptOverride(s string) string {
	out := s
	out = strings.ReplaceAll(out, "\x00", "")
	return out
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		var f float64
		if _, err := fmt.Sscanf(n, "%f", &f); err == nil {
			return f, true
		}
	}
	return 0, false
}

func strconvFormatFloat(n float64, decimals int) string {
	if decimals < 0 {
		decimals = 0
	}
	format := "%." + fmt.Sprintf("%d", decimals) + "f"
	return fmt.Sprintf(format, n)
}

func defaultStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// 保证 html 包被使用（保持 html.EscapeString 在某些安全场景下使用）
var _ = html.EscapeString
