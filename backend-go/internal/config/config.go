package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

func (m MinIOConfig) Enabled() bool {
	return m.Endpoint != "" && m.AccessKey != "" && m.SecretKey != "" && m.Bucket != ""
}

type Config struct {
	ServerPort         string
	DBDSN              string
	JWTSecret          string
	JWTExpire          string
	JWTRefreshExpire   string
	StoragePath        string
	RedisAddr          string
	RedisPassword      string
	MinIO              MinIOConfig
	PythonOCRURL       string
	RateLimitMax       int
	RateLimitWindow    time.Duration
	ModelConverterPath string
}

func Load() Config {
	port := os.Getenv("GO_SERVER_PORT")
	if port == "" {
		port = "15055"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("config: JWT_SECRET 环境变量未设置，拒绝启动。请在 .env 中配置 32 字符以上的随机字符串")
	}
	if len(secret) < 16 {
		log.Fatalf("config: JWT_SECRET 长度仅 %d 字符，不满足最低 16 字符安全要求，拒绝启动", len(secret))
	}
	expire := os.Getenv("JWT_ACCESS_EXPIRE")
	if expire == "" {
		expire = "24h"
	}
	refreshExpire := os.Getenv("JWT_REFRESH_EXPIRE")
	if refreshExpire == "" {
		refreshExpire = "168h"
	}
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./storage"
	}
	dsn := readDSNFromEnvFile()
	if dsn == "" {
		dsn = os.Getenv("DB_DSN")
	}
	if dsn == "" {
		host := envOr("DB_HOST", "localhost")
		portNum := envOr("DB_PORT", "3306")
		user := envOr("DB_USER", "root")
		pass := os.Getenv("DB_PASSWORD")
		if pass == "" {
			log.Fatal("config: DB_PASSWORD 环境变量未设置，拒绝启动。请在 .env 中配置数据库密码")
		}
		name := envOr("DB_NAME", "manufacturing")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			user, pass, host, portNum, name)
	}
	useSSL, _ := strconv.ParseBool(os.Getenv("MINIO_USE_SSL"))
	rateLimitMax, _ := strconv.Atoi(os.Getenv("RATE_LIMIT_MAX"))
	if rateLimitMax <= 0 {
		rateLimitMax = 300
	}
	rateLimitWindow, err := time.ParseDuration(envOr("RATE_LIMIT_WINDOW", "1m"))
	if err != nil || rateLimitWindow <= 0 {
		rateLimitWindow = time.Minute
	}
	return Config{
		ServerPort:       port,
		DBDSN:            dsn,
		JWTSecret:        secret,
		JWTExpire:        expire,
		JWTRefreshExpire: refreshExpire,
		StoragePath:      storagePath,
		RedisAddr:        envOr("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		PythonOCRURL:     envOr("PYTHON_OCR_URL", "http://localhost:8083"),
		RateLimitMax:     rateLimitMax,
		RateLimitWindow:  rateLimitWindow,
		MinIO: MinIOConfig{
			Endpoint:  os.Getenv("MINIO_ENDPOINT"),
			AccessKey: os.Getenv("MINIO_ACCESS_KEY"),
			SecretKey: os.Getenv("MINIO_SECRET_KEY"),
			Bucket:    envOr("MINIO_BUCKET", "manufacturing"),
			UseSSL:    useSSL,
		},
		ModelConverterPath: os.Getenv("MODEL_CONVERTER_PATH"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func readDSNFromEnvFile() string {
	wd, _ := os.Getwd()
	for _, p := range []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "..", ".env"),
		".env", "../.env",
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "DB_DSN=") {
				return strings.Trim(strings.TrimPrefix(line, "DB_DSN="), `"'`)
			}
		}
	}
	return ""
}
