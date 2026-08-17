package config

import (
	"os"
	"testing"
)

func TestLoad_DefaultConfig(t *testing.T) {
	os.Unsetenv("GO_SERVER_PORT")
	os.Setenv("JWT_SECRET", "dev-secret-change-in-production-1234567890")
	os.Unsetenv("JWT_ACCESS_EXPIRE")
	os.Unsetenv("STORAGE_PATH")
	os.Unsetenv("DB_DSN")
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_PASSWORD")
	os.Unsetenv("DB_NAME")
	os.Unsetenv("REDIS_ADDR")
	os.Unsetenv("REDIS_PASSWORD")
	os.Unsetenv("PYTHON_OCR_URL")
	os.Unsetenv("MINIO_ENDPOINT")
	os.Unsetenv("MINIO_ACCESS_KEY")
	os.Unsetenv("MINIO_SECRET_KEY")
	os.Unsetenv("MINIO_BUCKET")
	os.Unsetenv("MINIO_USE_SSL")

	defer os.Unsetenv("JWT_SECRET")

	cfg := Load()

	if cfg.ServerPort != "15055" {
		t.Errorf("Load ServerPort=%q, want %q", cfg.ServerPort, "15055")
	}
	if cfg.JWTSecret != "dev-secret-change-in-production-1234567890" {
		t.Errorf("Load JWTSecret=%q, want default", cfg.JWTSecret)
	}
	if cfg.JWTExpire != "24h" {
		t.Errorf("Load JWTExpire=%q, want %q", cfg.JWTExpire, "24h")
	}
	if cfg.StoragePath != "./storage" {
		t.Errorf("Load StoragePath=%q, want %q", cfg.StoragePath, "./storage")
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("Load RedisAddr=%q, want %q", cfg.RedisAddr, "localhost:6379")
	}
	if cfg.PythonOCRURL != "http://localhost:8083" {
		t.Errorf("Load PythonOCRURL=%q, want %q", cfg.PythonOCRURL, "http://localhost:8083")
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	os.Setenv("GO_SERVER_PORT", "8080")
	os.Setenv("JWT_SECRET", "custom-secret-1234567890123456789012")
	os.Setenv("JWT_ACCESS_EXPIRE", "12h")
	os.Setenv("STORAGE_PATH", "/custom/storage")
	os.Unsetenv("DB_DSN")

	defer func() {
		os.Unsetenv("GO_SERVER_PORT")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("JWT_ACCESS_EXPIRE")
		os.Unsetenv("STORAGE_PATH")
	}()

	cfg := Load()

	if cfg.ServerPort != "8080" {
		t.Errorf("Load ServerPort=%q, want %q", cfg.ServerPort, "8080")
	}
	if cfg.JWTSecret != "custom-secret-1234567890123456789012" {
		t.Errorf("Load JWTSecret=%q, want %q", cfg.JWTSecret, "custom-secret-1234567890123456789012")
	}
	if cfg.JWTExpire != "12h" {
		t.Errorf("Load JWTExpire=%q, want %q", cfg.JWTExpire, "12h")
	}
	if cfg.StoragePath != "/custom/storage" {
		t.Errorf("Load StoragePath=%q, want %q", cfg.StoragePath, "/custom/storage")
	}
}

func TestEnvOr(t *testing.T) {
	cases := []struct {
		key      string
		fallback string
		want     string
	}{
		{"EXISTING_VAR", "fallback", "existing-value"},
		{"NONEXISTENT_VAR", "fallback", "fallback"},
	}

	os.Setenv("EXISTING_VAR", "existing-value")
	defer os.Unsetenv("EXISTING_VAR")

	for _, tc := range cases {
		result := envOr(tc.key, tc.fallback)
		if result != tc.want {
			t.Errorf("envOr(%q, %q) = %q, want %q", tc.key, tc.fallback, result, tc.want)
		}
	}
}

func TestMinIOConfig_Enabled(t *testing.T) {
	cases := []struct {
		name string
		cfg  MinIOConfig
		want bool
	}{
		{"all set", MinIOConfig{
			Endpoint:  "localhost:9000",
			AccessKey: "admin",
			SecretKey: "password",
			Bucket:    "test",
		}, true},
		{"missing endpoint", MinIOConfig{
			Endpoint:  "",
			AccessKey: "admin",
			SecretKey: "password",
			Bucket:    "test",
		}, false},
		{"missing access key", MinIOConfig{
			Endpoint:  "localhost:9000",
			AccessKey: "",
			SecretKey: "password",
			Bucket:    "test",
		}, false},
		{"missing secret key", MinIOConfig{
			Endpoint:  "localhost:9000",
			AccessKey: "admin",
			SecretKey: "",
			Bucket:    "test",
		}, false},
		{"missing bucket", MinIOConfig{
			Endpoint:  "localhost:9000",
			AccessKey: "admin",
			SecretKey: "password",
			Bucket:    "",
		}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.cfg.Enabled()
			if result != tc.want {
				t.Errorf("MinIOConfig.Enabled() = %v, want %v", result, tc.want)
			}
		})
	}
}

func TestLoad_MinIOConfig(t *testing.T) {
	os.Setenv("MINIO_ENDPOINT", "localhost:9000")
	os.Setenv("MINIO_ACCESS_KEY", "minioadmin")
	os.Setenv("MINIO_SECRET_KEY", "minioadmin")
	os.Setenv("MINIO_BUCKET", "mybucket")
	os.Setenv("MINIO_USE_SSL", "true")
	os.Unsetenv("DB_DSN")

	defer func() {
		os.Unsetenv("MINIO_ENDPOINT")
		os.Unsetenv("MINIO_ACCESS_KEY")
		os.Unsetenv("MINIO_SECRET_KEY")
		os.Unsetenv("MINIO_BUCKET")
		os.Unsetenv("MINIO_USE_SSL")
	}()

	cfg := Load()

	if cfg.MinIO.Endpoint != "localhost:9000" {
		t.Errorf("Load MinIO.Endpoint=%q, want %q", cfg.MinIO.Endpoint, "localhost:9000")
	}
	if cfg.MinIO.AccessKey != "minioadmin" {
		t.Errorf("Load MinIO.AccessKey=%q, want %q", cfg.MinIO.AccessKey, "minioadmin")
	}
	if cfg.MinIO.SecretKey != "minioadmin" {
		t.Errorf("Load MinIO.SecretKey=%q, want %q", cfg.MinIO.SecretKey, "minioadmin")
	}
	if cfg.MinIO.Bucket != "mybucket" {
		t.Errorf("Load MinIO.Bucket=%q, want %q", cfg.MinIO.Bucket, "mybucket")
	}
	if !cfg.MinIO.UseSSL {
		t.Error("Load MinIO.UseSSL=false, want true")
	}
	if !cfg.MinIO.Enabled() {
		t.Error("Load MinIO.Enabled()=false, want true")
	}
}

func TestLoad_MinIOConfig_DefaultBucket(t *testing.T) {
	os.Setenv("MINIO_ENDPOINT", "localhost:9000")
	os.Setenv("MINIO_ACCESS_KEY", "admin")
	os.Setenv("MINIO_SECRET_KEY", "password")
	os.Unsetenv("MINIO_BUCKET")
	os.Unsetenv("DB_DSN")

	defer func() {
		os.Unsetenv("MINIO_ENDPOINT")
		os.Unsetenv("MINIO_ACCESS_KEY")
		os.Unsetenv("MINIO_SECRET_KEY")
	}()

	cfg := Load()

	if cfg.MinIO.Bucket != "manufacturing" {
		t.Errorf("Load MinIO.Bucket=%q, want %q", cfg.MinIO.Bucket, "manufacturing")
	}
	if !cfg.MinIO.Enabled() {
		t.Error("Load MinIO.Enabled()=false, want true")
	}
}

func TestReadDSNFromEnvFile_NonExistent(t *testing.T) {
	result := readDSNFromEnvFile()
	if result != "" {
		t.Errorf("readDSNFromEnvFile() = %q, want empty string", result)
	}
}
