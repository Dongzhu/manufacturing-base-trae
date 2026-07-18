# 07 数据库迁移规范

## 1. 文件命名

```
database/migrations/
├── 000001_init.up.sql
├── 000001_init.down.sql
├── 000002_xxx.up.sql
├── 000002_xxx.down.sql
...
└── 000035_business_template_binding.up.sql  (当前最新)
└── 000035_business_template_binding.down.sql
```

- 编号: 6 位递增
- 命名: `<scope>_<short>.up.sql` / `.down.sql`
- `.up.sql` 与 `.down.sql` 必须成对

## 2. 编写规范

### 2.1 Up

- 一个迁移只做一件事
- 表/列名小写 snake_case
- 必须有主键、时间戳、必要索引
- 软删除字段 `deleted_at DATETIME NULL`
- 默认字符集 `utf8mb4` + `utf8mb4_unicode_ci`
- 引擎 `InnoDB`

### 2.2 Down

- 必须能回滚所有 Up 中的操作
- 删表 / 删列 / 删索引
- 保留数据用 `RENAME` 而非 `DROP`

## 3. 模板

```sql
-- 000036_xxx.up.sql
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS xxx (
  id VARCHAR(36) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  -- ...
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_xxx (xxx)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

SET FOREIGN_KEY_CHECKS = 1;
```

## 4. 运行迁移

### 4.1 本地

```bash
make migrate
# 或
cd backend-go && go run ./cmd/migrate up
```

### 4.2 CI

```yaml
# .github/workflows/ci.yml
- name: Migrate DB
  run: ./scripts/ci-setup-db.sh
```

### 4.3 生产

1. 在 staging 跑通
2. 备份当前生产库
3. 升级前 30 分钟内执行
4. 监控慢查询与错误日志

## 5. 迁移工具 (Go)

`backend-go/cmd/migrate/main.go`:

- 读 `database/migrations/*.up.sql` 升序
- 已执行的记录存 `migration_history` 表
- 支持 `up` / `down` / `status`

## 6. 种子数据

`database/seed_data/`:

- `000016_navigation_config_seed.sql`
- `025_quality_preset_templates_seed.sql`
- `035_report_template_preset_seed.sql`
- `100_power_grid_projects_seed.sql`
- `ci_e2e_seed.sql`

仅在初始化 / 测试环境运行,生产不允许。

## 7. 不可逆变更

对于不可逆的 schema 变更 (如改列类型),推荐:

1. 新增临时列
2. 写迁移脚本拷贝数据
3. 切换读取到新列
4. 下一版本删旧列

不推荐直接 `ALTER TABLE ... MODIFY COLUMN` 在大表上(锁表)。
