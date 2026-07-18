package dsn

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// Load 返回 DB DSN。仓库 .env 中的 DB_DSN 优先（避免 shell 环境变量指向旧库）。
func Load() string {
	for _, p := range envPaths() {
		if v := readDSNFromFile(p); v != "" {
			_ = os.Setenv("DB_DSN", v)
			return v
		}
	}
	for _, p := range envPaths() {
		_ = godotenv.Overload(p)
	}
	if d := os.Getenv("DB_DSN"); d != "" {
		return d
	}
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	portNum := os.Getenv("DB_PORT")
	if portNum == "" {
		portNum = "3306"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "root"
	}
	pass := os.Getenv("DB_PASSWORD")
	if pass == "" {
		pass = "CHANGE_ME_REQUIRED"
	}
	name := os.Getenv("DB_NAME")
	if name == "" {
		name = "manufacturing-new"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, portNum, name)
}

func envPaths() []string {
	wd, _ := os.Getwd()
	return []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "..", ".env"),
		filepath.Join(wd, "..", "..", ".env"),
		".env", "../.env", "../../.env",
	}
}

func readDSNFromFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || !strings.HasPrefix(line, "DB_DSN=") {
			continue
		}
		v := strings.TrimSpace(strings.TrimPrefix(line, "DB_DSN="))
		return strings.Trim(v, `"'`)
	}
	return ""
}

// Server 返回无库名的 DSN，用于 CREATE DATABASE。
func Server(dsn string) string {
	slash := strings.LastIndex(dsn, "/")
	if slash < 0 {
		return dsn
	}
	q := strings.Index(dsn[slash:], "?")
	if q < 0 {
		return dsn[:slash+1]
	}
	return dsn[:slash+1] + dsn[slash+q:]
}

// DBName 从 DSN 解析库名。
func DBName(dsn string) string {
	slash := strings.LastIndex(dsn, "/")
	if slash < 0 {
		return ""
	}
	rest := dsn[slash+1:]
	if q := strings.Index(rest, "?"); q >= 0 {
		return rest[:q]
	}
	return rest
}

// MustDBName 解析库名,失败则 panic。
func MustDBName(dsn string) string {
	name := DBName(dsn)
	if name == "" {
		panic(fmt.Sprintf("无法从 DSN 解析库名: %s", dsn))
	}
	return name
}

// LoadSandbox 加载 BOM 安全沙箱库 DSN(独立 MySQL 库 manufacturing_sandbox)。
// 解析顺序:与 Load 一致,优先 .env 的 BOM_SANDBOX_DSN,否则从主 DSN 派生。
func LoadSandbox() string {
	for _, p := range envPaths() {
		if v := readSandboxDSNFromFile(p); v != "" {
			_ = os.Setenv("BOM_SANDBOX_DSN", v)
			return v
		}
	}
	for _, p := range envPaths() {
		_ = godotenv.Overload(p)
	}
	if d := os.Getenv("BOM_SANDBOX_DSN"); d != "" {
		return d
	}
	mainDSN := Load()
	name := DBName(mainDSN)
	if name == "" {
		return ""
	}
	return strings.Replace(mainDSN, "/"+name+"?", "/manufacturing_sandbox?", 1)
}

func readSandboxDSNFromFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || !strings.HasPrefix(line, "BOM_SANDBOX_DSN=") {
			continue
		}
		v := strings.TrimSpace(strings.TrimPrefix(line, "BOM_SANDBOX_DSN="))
		return strings.Trim(v, `"'`)
	}
	return ""
}
