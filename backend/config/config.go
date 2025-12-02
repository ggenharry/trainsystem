package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v2"
)

// MinIOConfig MinIO配置结构体
type MinIOConfig struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	UseSSL    bool   `yaml:"use_ssl"`
}

// Config 系统配置结构体
type Config struct {
	Environment string      `yaml:"environment"`
	DatabaseURL string      `yaml:"database_url"`
	JWTSecret   string      `yaml:"jwt_secret"`
	ServerPort  string      `yaml:"server_port"`
	RedisURL    string      `yaml:"redis_url"`
	MinIO       MinIOConfig `yaml:"minio"`
}

// loadFromYAML 从YAML文件加载配置
func loadFromYAML(configPath string) (*Config, error) {
	// 如果配置文件不存在，返回默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return getDefaultConfig(), nil
	}

	// 读取配置文件内容
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析YAML配置
	config := &Config{}
	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return config, nil
}

// getDefaultConfig 获取默认配置
func getDefaultConfig() *Config {
	return &Config{
		Environment: "development",
		DatabaseURL: "host=localhost user=postgres password=postgres dbname=residency_training port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		JWTSecret:   "your-secret-key",
		ServerPort:  "8080",
		RedisURL:    "localhost:6379",
		MinIO: MinIOConfig{
			Endpoint:  "localhost:9000",
			AccessKey: "minioadmin",
			SecretKey: "minioadmin",
			UseSSL:    false,
		},
	}
}

// LoadConfig 加载配置
// 配置加载优先级：环境变量 > YAML配置文件 > 默认配置
func LoadConfig() (*Config, error) {
	// 获取配置文件路径
	configPath := filepath.Join("config", "config.yaml")

	// 尝试从当前工作目录的上级目录查找配置文件
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = filepath.Join("..", configPath)
	}

	// 从YAML文件加载配置
	config, err := loadFromYAML(configPath)
	if err != nil {
		// 如果从文件加载失败，使用默认配置
		config = getDefaultConfig()
	}

	// 注意：环境变量的优先级高于YAML配置文件
	// 使用环境变量覆盖配置项
	config.Environment = getEnv("ENVIRONMENT", config.Environment)
	config.DatabaseURL = getEnv("DATABASE_URL", config.DatabaseURL)
	config.JWTSecret = getEnv("JWT_SECRET", config.JWTSecret)
	config.ServerPort = getEnv("SERVER_PORT", config.ServerPort)
	config.RedisURL = getEnv("REDIS_URL", config.RedisURL)
	config.MinIO.Endpoint = getEnv("MINIO_ENDPOINT", config.MinIO.Endpoint)
	config.MinIO.AccessKey = getEnv("MINIO_ACCESS_KEY", config.MinIO.AccessKey)
	config.MinIO.SecretKey = getEnv("MINIO_SECRET_KEY", config.MinIO.SecretKey)
	if val := os.Getenv("MINIO_USE_SSL"); val != "" {
		if useSSL, err := strconv.ParseBool(val); err == nil {
			config.MinIO.UseSSL = useSSL
		}
	}

	return config, nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
