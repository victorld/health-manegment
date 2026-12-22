package config

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 应用配置，全部来自环境变量（可选 .env 文件）
type Config struct {
	Port                string
	DBPath              string
	UploadDir           string
	MaxUploadMB         int64
	InitAccountUsername string
	InitAccountPassword string
}

// Load 读取环境变量并生成配置
func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		DBPath:              getEnv("DB_PATH", "./data/health.db"),
		UploadDir:           getEnv("UPLOAD_DIR", "./data/uploads"),
		MaxUploadMB:         getEnvInt64("MAX_UPLOAD_MB", 20),
		InitAccountUsername: os.Getenv("INIT_ACCOUNT_USERNAME"),
		InitAccountPassword: os.Getenv("INIT_ACCOUNT_PASSWORD"),
	}
	if cfg.MaxUploadMB <= 0 {
		cfg.MaxUploadMB = 20
	}
	return cfg
}

// EnsureDirs 确保数据库目录与上传目录存在
func (c *Config) EnsureDirs() error {
	if err := os.MkdirAll(filepath.Dir(c.DBPath), 0o755); err != nil {
		return err
	}
	return os.MkdirAll(c.UploadDir, 0o755)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt64(key string, def int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
