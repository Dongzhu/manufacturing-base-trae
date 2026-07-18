package settings

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/manufacturing-base/backend-go/internal/model"
	"gorm.io/gorm"
)

type SettingDef struct {
	Key         string
	Default     string
	Label       string
	Category    string
	ValueType   string
	Description string
}

var Registry = []SettingDef{
	// 编号规则
	{Key: "numbering.po_prefix", Default: "PO", Label: "采购单号前缀", Category: "numbering", ValueType: "string", Description: "采购订单编号前缀"},
	{Key: "numbering.so_prefix", Default: "SO", Label: "销售单号前缀", Category: "numbering", ValueType: "string", Description: "销售订单编号前缀"},
	{Key: "numbering.mo_prefix", Default: "MO", Label: "生产工单前缀", Category: "numbering", ValueType: "string", Description: "生产工单编号前缀"},
	{Key: "numbering.sh_prefix", Default: "SH", Label: "发货单号前缀", Category: "numbering", ValueType: "string", Description: "物流发货单编号前缀"},
	{Key: "numbering.pi_prefix", Default: "PI", Label: "采购发票前缀", Category: "numbering", ValueType: "string", Description: "采购发票编号前缀"},
	{Key: "numbering.si_prefix", Default: "SI", Label: "销售发票前缀", Category: "numbering", ValueType: "string", Description: "销售发票编号前缀"},
	{Key: "numbering.co_prefix", Default: "CO", Label: "合同编号前缀", Category: "numbering", ValueType: "string", Description: "合同编号前缀"},
	{Key: "numbering.pr_prefix", Default: "PR", Label: "项目编号前缀", Category: "numbering", ValueType: "string", Description: "项目编号前缀"},
	{Key: "numbering.ba_prefix", Default: "BA", Label: "批次编号前缀", Category: "numbering", ValueType: "string", Description: "批次编号前缀"},
	{Key: "numbering.qr_prefix", Default: "QR", Label: "质检报告前缀", Category: "numbering", ValueType: "string", Description: "质检报告编号前缀"},
	// 通知策略
	{Key: "notification.email_enabled", Default: "false", Label: "启用邮件通知", Category: "notification", ValueType: "boolean", Description: "开启后系统事件将尝试发送邮件"},
	{Key: "notification.email_recipient", Default: "admin@manufacturing.local", Label: "通知邮箱", Category: "notification", ValueType: "string", Description: "接收系统通知的邮箱地址"},
	// 集成配置
	{Key: "integration.webhook_url", Default: "", Label: "Webhook 地址", Category: "integration", ValueType: "string", Description: "可选：业务事件推送 URL"},
	// 模板定制功能开关
	{Key: "template.custom_enabled", Default: "true", Label: "启用自定义模板", Category: "template", ValueType: "boolean", Description: "允许用户创建和编辑自定义报告模板"},
	{Key: "template.field_config_enabled", Default: "true", Label: "启用字段配置", Category: "template", ValueType: "boolean", Description: "允许在模板中配置展示字段"},
	{Key: "template.layout_editor_enabled", Default: "false", Label: "启用拖拽布局", Category: "template", ValueType: "boolean", Description: "启用组件拖拽布局编辑器"},
	{Key: "template.code_level_enabled", Default: "true", Label: "允许代码级定制", Category: "template", ValueType: "boolean", Description: "允许编辑HTML模板源码"},
	// 电子签章功能开关
	{Key: "signature.enabled", Default: "false", Label: "启用电子签章", Category: "signature", ValueType: "boolean", Description: "开启后报告将支持电子签章功能"},
	{Key: "signature.seal_required", Default: "false", Label: "强制盖章", Category: "signature", ValueType: "boolean", Description: "开启后报告必须包含电子印章"},
	{Key: "signature.signature_required", Default: "false", Label: "强制签名", Category: "signature", ValueType: "boolean", Description: "开启后报告必须包含电子签名"},
	{Key: "signature.auto_position", Default: "false", Label: "自动定位签章", Category: "signature", ValueType: "boolean", Description: "自动将签章放置在页面右下角"},
	// 仪表盘配置
	{Key: "dashboard.refresh_interval", Default: "30", Label: "驾驶舱自动刷新间隔(秒)", Category: "dashboard", ValueType: "number", Description: "智能驾驶舱数据自动刷新的间隔时间，单位秒（0表示关闭自动刷新）"},
	{Key: "dashboard.show_pipeline", Default: "true", Label: "显示工序管道", Category: "dashboard", ValueType: "boolean", Description: "在驾驶舱显示各环节在办量管道"},
	{Key: "dashboard.show_suggestions", Default: "true", Label: "显示智能建议", Category: "dashboard", ValueType: "boolean", Description: "在驾驶舱显示基于待办的智能建议"},
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) EnsureDefaults(ctx context.Context) error {
	legacy := usesLegacyKeyValueColumns(ctx, s.db)
	for _, def := range Registry {
		var count int64
		var err error
		if legacy {
			err = s.db.WithContext(ctx).Raw(
				"SELECT COUNT(*) FROM system_settings WHERE `key` = ?", def.Key,
			).Scan(&count).Error
		} else {
			err = s.db.WithContext(ctx).Model(&model.SystemSetting{}).Where("setting_key = ?", def.Key).Count(&count).Error
		}
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		id := model.NewUUID()
		if legacy {
			err = s.db.WithContext(ctx).Exec(
				"INSERT INTO system_settings (id, `key`, `value`, label, category, value_type, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
				id, def.Key, def.Default, def.Label, def.Category, def.ValueType, def.Description,
			).Error
		} else {
			err = s.db.WithContext(ctx).Create(&model.SystemSetting{
				ID: id, SettingKey: def.Key, SettingValue: def.Default,
				Label: def.Label, Category: def.Category, ValueType: def.ValueType, Description: def.Description,
			}).Error
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context) ([]model.SystemSetting, error) {
	if err := s.EnsureDefaults(ctx); err != nil {
		return nil, err
	}
	if usesLegacyKeyValueColumns(ctx, s.db) {
		return s.listLegacy(ctx)
	}
	var items []model.SystemSetting
	err := s.db.WithContext(ctx).Order("category ASC, setting_key ASC").Find(&items).Error
	return items, err
}

func (s *Service) listLegacy(ctx context.Context) ([]model.SystemSetting, error) {
	type row struct {
		ID          model.ID
		Key         string `gorm:"column:key"`
		Value       string `gorm:"column:value"`
		Label       string
		Category    string
		ValueType   string
		Description string
	}
	var rows []row
	if err := s.db.WithContext(ctx).Raw(
		"SELECT id, `key`, `value`, label, category, value_type, description FROM system_settings ORDER BY category ASC, `key` ASC",
	).Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]model.SystemSetting, len(rows))
	for i, r := range rows {
		items[i] = model.SystemSetting{
			ID: r.ID, SettingKey: r.Key, SettingValue: r.Value,
			Label: r.Label, Category: r.Category, ValueType: r.ValueType, Description: r.Description,
		}
	}
	return items, nil
}

func (s *Service) UpdateBatch(ctx context.Context, values map[string]string) ([]model.SystemSetting, error) {
	if len(values) == 0 {
		return s.List(ctx)
	}
	allowed := make(map[string]SettingDef, len(Registry))
	for _, def := range Registry {
		allowed[def.Key] = def
	}
	legacy := usesLegacyKeyValueColumns(ctx, s.db)
	for key, val := range values {
		def, ok := allowed[key]
		if !ok {
			return nil, errors.New("未知参数: " + key)
		}
		if def.ValueType == "boolean" {
			v := strings.ToLower(strings.TrimSpace(val))
			if v != "true" && v != "false" {
				return nil, errors.New("参数 " + key + " 须为 true/false")
			}
			val = v
		}
		if def.ValueType == "number" {
			v := strings.TrimSpace(val)
			if v == "" {
				return nil, errors.New("参数 " + key + " 须为数字")
			}
			n := 0
			if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
				return nil, errors.New("参数 " + key + " 须为有效数字")
			}
			if n < 0 {
				return nil, errors.New("参数 " + key + " 须为非负数")
			}
			val = v
		}
		var err error
		if legacy {
			err = s.db.WithContext(ctx).Exec(
				"UPDATE system_settings SET `value` = ? WHERE `key` = ?", val, key,
			).Error
		} else {
			err = s.db.WithContext(ctx).Model(&model.SystemSetting{}).
				Where("setting_key = ?", key).
				Update("setting_value", val).Error
		}
		if err != nil {
			return nil, err
		}
	}
	return s.List(ctx)
}
