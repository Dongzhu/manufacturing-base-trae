package db

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func getLogLevel() logger.LogLevel {
	level := os.Getenv("DB_LOG_LEVEL")
	switch level {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}

func getSlowThreshold() time.Duration {
	threshold := os.Getenv("DB_SLOW_THRESHOLD")
	if threshold == "" {
		return 200 * time.Millisecond
	}
	d, err := time.ParseDuration(threshold)
	if err != nil {
		return 200 * time.Millisecond
	}
	return d
}

// getMaxOpenConns 从环境变量 DB_MAX_OPEN_CONNS 读取最大打开连接数,默认 25
func getMaxOpenConns() int {
	return getEnvInt("DB_MAX_OPEN_CONNS", 25)
}

// getMaxIdleConns 从环境变量 DB_MAX_IDLE_CONNS 读取最大空闲连接数,默认 10
func getMaxIdleConns() int {
	return getEnvInt("DB_MAX_IDLE_CONNS", 10)
}

// getConnMaxLifetime 从环境变量 DB_CONN_MAX_LIFETIME 读取连接最大生命周期(秒),默认 3600 秒(1小时)
func getConnMaxLifetime() time.Duration {
	seconds := getEnvInt("DB_CONN_MAX_LIFETIME", 3600)
	return time.Duration(seconds) * time.Second
}

// getEnvInt 读取环境变量为整数,若未设置或解析失败则返回默认值
func getEnvInt(key string, defaultVal int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		log.Printf("db: 环境变量 %s 值 %q 无效,使用默认值 %d", key, raw, defaultVal)
		return defaultVal
	}
	return val
}

func Connect(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("DB_DSN 未配置")
	}

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             getSlowThreshold(),
			LogLevel:                  getLogLevel(),
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(getMaxOpenConns())
	sqlDB.SetMaxIdleConns(getMaxIdleConns())
	sqlDB.SetConnMaxLifetime(getConnMaxLifetime())
	return db, nil
}

func MustConnect(dsn string) *gorm.DB {
	db, err := Connect(dsn)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	return db
}
