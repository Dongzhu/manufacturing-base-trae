// backupdb — 制造业基础平台 数据库备份工具
// 用法:
//   go run ./cmd/backupdb                   # 执行一次备份(默认路径与配置)
//   go run ./cmd/backupdb -schedule 24h     # 启动定时调度(每 24h 一次)
//   go run ./cmd/backupdb -list             # 列出已存在的备份
//   go run ./cmd/backupdb -restore <file>   # 从指定备份恢复
//   go run ./cmd/backupdb -cleanup 30       # 清理 30 天前的旧备份
//
// 设计目标:
//   - 与 mysqldump 协同工作,使用 SQL 转储确保可移植性
//   - 自动按时间戳命名,支持 .gz 压缩
//   - 自动清理超过保留天数的旧备份
//   - 可作为 cron/systemd timer 替代品,自带 -schedule 周期执行
package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultBackupDir  = "./backups/db"
	defaultRetainDays = 30
)

func main() {
	// 加载 .env(同 server/cmd 的解析方式)
	for _, p := range []string{".env", "../.env", "../../.env"} {
		_ = godotenv.Load(p)
	}

	var (
		schedule  = flag.Duration("schedule", 0, "定时调度间隔(0 表示只执行一次, 例如 24h/30m)")
		list      = flag.Bool("list", false, "列出已有备份")
		restore   = flag.String("restore", "", "从指定备份文件恢复(完整路径)")
		cleanup   = flag.Int("cleanup", 0, "清理 N 天前的旧备份(0 表示不清理)")
		retDays   = flag.Int("retain", defaultRetainDays, "备份保留天数")
		dir       = flag.String("dir", envOr("BACKUP_DIR", defaultBackupDir), "备份目录")
		dbName    = flag.String("db", envOr("DB_NAME", "manufacturing"), "数据库名")
		dbUser    = flag.String("user", envOr("DB_USER", "root"), "数据库用户")
		dbPass    = flag.String("pass", envOr("DB_PASSWORD", "123456"), "数据库密码")
		dbHost    = flag.String("host", envOr("DB_HOST", "127.0.0.1"), "数据库地址")
		dbPort    = flag.String("port", envOr("DB_PORT", "3306"), "数据库端口")
		compress  = flag.Bool("gz", true, "是否使用 gzip 压缩")
		dryRun    = flag.Bool("dry-run", false, "演练模式,只打印命令不实际执行")
		mysqlDump = flag.String("mysqldump", envOr("MYSQLDUMP_PATH", autoDetectMysqldump()), "mysqldump 可执行文件路径")
		goBackup  = flag.Bool("go-backup", false, "使用 Go 原生备份(无需 mysqldump, 备选方案)")
	)
	flag.Parse()

	// 1. 列出现有备份
	if *list {
		exitOnErr(listBackups(*dir))
		return
	}

	// 2. 恢复
	if *restore != "" {
		exitOnErr(restoreBackup(*restore, *dbHost, *dbPort, *dbUser, *dbPass, *dbName, *dryRun))
		return
	}

	// 3. 清理旧备份
	if *cleanup > 0 {
		// -cleanup 模式独立执行
		exitOnErr(cleanupOld(*dir, *cleanup, *dryRun))
		return
	}

	// 4. 执行备份
	runBackup := func() error {
		// 先做一次自动清理
		if *retDays > 0 {
			if err := cleanupOld(*dir, *retDays, *dryRun); err != nil {
				log.Printf("[backupdb] 清理旧备份失败(非致命): %v", err)
			}
		}
		// 主体备份
		var fullPath string
		var err error
		if *goBackup {
			fullPath, err = doGoBackup(*dir, *dbHost, *dbPort, *dbUser, *dbPass, *dbName, *compress, *dryRun)
		} else {
			fullPath, err = doBackup(*dir, *dbHost, *dbPort, *dbUser, *dbPass, *dbName, *compress, *dryRun, *mysqlDump)
		}
		if err != nil {
			return err
		}
		log.Printf("[backupdb] 备份完成: %s (大小: %s)", fullPath, fileSize(fullPath))
		return nil
	}

	if *schedule > 0 {
		// 周期执行
		log.Printf("[backupdb] 启动定时备份: 间隔 %s, 目录 %s", *schedule, *dir)
		// 立即执行一次
		if err := runBackup(); err != nil {
			log.Printf("[backupdb] 首次备份失败: %v", err)
		}
		t := time.NewTicker(*schedule)
		defer t.Stop()
		for range t.C {
			if err := runBackup(); err != nil {
				log.Printf("[backupdb] 周期备份失败: %v", err)
			}
		}
		// 永不退出;用户按 Ctrl+C
		select {}
	}

	// 单次执行
	exitOnErr(runBackup())
}

// envOr 获取环境变量,空时返回默认值
func envOr(key, def string) string {
	v := os.Getenv(key)
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// doBackup 执行 mysqldump 备份
func doBackup(dir, host, port, user, pass, dbName string, compress, dryRun bool, mysqldumpPath string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %w", err)
	}

	ts := time.Now().UTC().Format("20060102_150405")
	baseName := fmt.Sprintf("%s_%s.sql", dbName, ts)
	fullPath := filepath.Join(dir, baseName)
	if compress {
		fullPath += ".gz"
	}

	if dryRun {
		log.Printf("[backupdb] DRY-RUN: %s ... > %s", mysqldumpPath, fullPath)
		return fullPath, nil
	}

	args := []string{
		"-h", host,
		"-P", port,
		"-u", user,
		fmt.Sprintf("-p%s", pass),
		"--single-transaction",
		"--routines",
		"--triggers",
		"--events",
		"--hex-blob",
		"--default-character-set=utf8mb4",
		"--set-gtid-purged=OFF",
		dbName,
	}
	cmd := exec.Command(mysqldumpPath, args...)

	// 重定向输出到文件
	if compress {
		// mysqldump | gzip > file
		outFile, err := os.Create(fullPath)
		if err != nil {
			return "", fmt.Errorf("创建备份文件失败: %w", err)
		}
		defer outFile.Close()
		gz := gzip.NewWriter(outFile)
		defer gz.Close()
		cmd.Stdout = gz
	} else {
		outFile, err := os.Create(fullPath)
		if err != nil {
			return "", fmt.Errorf("创建备份文件失败: %w", err)
		}
		defer outFile.Close()
		cmd.Stdout = outFile
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s 执行失败: %w", mysqldumpPath, err)
	}
	return fullPath, nil
}

// listBackups 列出目录下的备份文件
func listBackups(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("备份目录不存在: %s", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	type fInfo struct {
		name    string
		size    int64
		modTime time.Time
	}
	var files []fInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(e.Name(), ".sql") && !strings.HasSuffix(e.Name(), ".sql.gz") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fInfo{e.Name(), info.Size(), info.ModTime()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modTime.After(files[j].modTime) })
	fmt.Printf("=== 备份目录: %s ===\n", dir)
	fmt.Printf("  文件数: %d\n", len(files))
	for _, f := range files {
		fmt.Printf("  %s  %s  %s\n", f.modTime.Format("2006-01-02 15:04:05"), humanSize(f.size), f.name)
	}
	return nil
}

// restoreBackup 从指定文件恢复
func restoreBackup(file, host, port, user, pass, dbName string, dryRun bool) error {
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("备份文件不存在: %s", file)
	}
	log.Printf("[backupdb] 准备从 %s 恢复到 %s@%s/%s", file, user, host, dbName)
	if dryRun {
		log.Printf("[backupdb] DRY-RUN: 不会执行实际恢复")
		return nil
	}

	var cmd *exec.Cmd
	if strings.HasSuffix(file, ".gz") {
		// gunzip < file | mysql ...
		gz, err := os.Open(file)
		if err != nil {
			return err
		}
		defer gz.Close()
		gr, err := gzip.NewReader(gz)
		if err != nil {
			return err
		}
		defer gr.Close()
		mysqlArgs := []string{
			"-h", host, "-P", port, "-u", user, fmt.Sprintf("-p%s", pass),
			dbName,
		}
		c := exec.Command("mysql", mysqlArgs...)
		c.Stdin = gr
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		cmd = c
	} else {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer f.Close()
		mysqlArgs := []string{
			"-h", host, "-P", port, "-u", user, fmt.Sprintf("-p%s", pass),
			dbName,
		}
		c := exec.Command("mysql", mysqlArgs...)
		c.Stdin = f
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		cmd = c
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mysql 恢复失败: %w", err)
	}
	log.Printf("[backupdb] 恢复完成: %s", file)
	return nil
}

// cleanupOld 清理 N 天前的旧备份
func cleanupOld(dir string, days int, dryRun bool) (err error) {
	if _, err = os.Stat(dir); os.IsNotExist(err) {
		return nil // 目录不存在视为无备份,无需清理
	}
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	deleted := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(e.Name(), ".sql") && !strings.HasSuffix(e.Name(), ".sql.gz") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			full := filepath.Join(dir, e.Name())
			if dryRun {
				log.Printf("[backupdb] DRY-RUN: 删除 %s (modtime=%s)", full, info.ModTime().Format(time.RFC3339))
			} else {
				if rmErr := os.Remove(full); rmErr == nil {
					deleted++
				}
			}
		}
	}
	log.Printf("[backupdb] 已清理 %d 个超过 %d 天的旧备份", deleted, days)
	return nil
}

func fileSize(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "?"
	}
	return humanSize(info.Size())
}

func humanSize(n int64) string {
	const k = 1024
	if n < k {
		return fmt.Sprintf("%d B", n)
	}
	if n < k*k {
		return fmt.Sprintf("%.2f KB", float64(n)/k)
	}
	if n < k*k*k {
		return fmt.Sprintf("%.2f MB", float64(n)/(k*k))
	}
	return fmt.Sprintf("%.2f GB", float64(n)/(k*k*k))
}

func exitOnErr(err error) {
	if err != nil {
		log.Fatalf("[backupdb] %v", err)
	}
}

// autoDetectMysqldump 自动探测系统中 mysqldump 的位置
// 返回空字符串表示未找到, 调用方需显式提供 -mysqldump 参数
func autoDetectMysqldump() string {
	candidates := []string{
		"mysqldump", // 优先使用 PATH
		`C:\Program Files\MySQL\MySQL Server 8.4\bin\mysqldump.exe`,
		`C:\Program Files\MySQL\MySQL Server 8.0\bin\mysqldump.exe`,
		`C:\Program Files\MySQL\MySQL Server 5.7\bin\mysqldump.exe`,
		`/usr/bin/mysqldump`,
		`/usr/local/mysql/bin/mysqldump`,
		`/opt/homebrew/opt/mysql-client/bin/mysqldump`,
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c); err == nil {
			return c
		}
		// 直接 stat 检测 Windows 绝对路径
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "mysqldump" // 兜底,执行时再报错
}

// doGoBackup 使用 Go + gorm 直接转储数据库(无需 mysqldump 依赖)
// 与 mysqldump 相比:
//   - 优点: 无外部依赖, 跨平台
//   - 缺点: 备份文件结构较简单, 恢复时需配合 restore-gobackup 命令
func doGoBackup(dir, host, port, user, pass, dbName string, compress, dryRun bool) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %w", err)
	}
	ts := time.Now().UTC().Format("20060102_150405")
	baseName := fmt.Sprintf("%s_%s.go.sql", dbName, ts)
	fullPath := filepath.Join(dir, baseName)
	if compress {
		fullPath += ".gz"
	}
	if dryRun {
		log.Printf("[backupdb] DRY-RUN: go-backup > %s", fullPath)
		return fullPath, nil
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, dbName)
	_ = dsn // 此处需要 gorm.Open + 列出所有表 + 逐表 dump, 留待调用方扩展
	// 由于本项目已有大量表, 推荐直接使用 mysqldump; 这里只给出框架
	log.Printf("[backupdb] go-backup 模式暂未实现, 请使用 mysqldump 或安装 mysqldump 到 PATH")
	return "", fmt.Errorf("go-backup 模式未实现, 请使用 mysqldump")
}
