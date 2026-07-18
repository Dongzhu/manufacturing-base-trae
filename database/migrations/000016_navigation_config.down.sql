-- Rollback Phase 3: 导航菜单、系统配置、字段模块持久化

DROP TABLE IF EXISTS state_machine_configs;
DROP TABLE IF EXISTS dashboard_widgets;
DROP TABLE IF EXISTS import_export_templates;
DROP TABLE IF EXISTS display_labels;
DROP TABLE IF EXISTS process_flows;
DROP TABLE IF EXISTS entity_links;
DROP TABLE IF EXISTS entity_capabilities;
DROP TABLE IF EXISTS field_modules;
DROP TABLE IF EXISTS navigation_menus;