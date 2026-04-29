package config

import (
	"os"
	"strconv"
	"time"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	InfluxDB InfluxDBConfig
	MinIO    MinIOConfig
	JWT      JWTConfig
	Log      LogConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host         string
	Port         int
	Mode         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host         string
	Port         int
	Username     string
	Password     string
	Database     string
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  time.Duration
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

// InfluxDBConfig InfluxDB配置
type InfluxDBConfig struct {
	Host     string
	Port     int
	Token    string
	Org      string
	Bucket   string
}

// MinIOConfig MinIO配置
type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Secure    bool
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret         string
	AccessExpire   time.Duration
	RefreshExpire  time.Duration
	Issuer         string
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string
	Path       string
	MaxSize    int
	MaxAge     int
	MaxBackups int
}

// Load 加载配置
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnvInt("SERVER_PORT", 8001),
			Mode:         getEnv("SERVER_MODE", "release"),
			ReadTimeout:  getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		},
		Database: DatabaseConfig{
			Host:         getEnv("DB_HOST", "localhost"),
			Port:         getEnvInt("DB_PORT", 5432),
			Username:     getEnv("DB_USER", "eagleeye"),
			Password:     getEnv("DB_PASSWORD", "eagleeye123"),
			Database:     getEnv("DB_NAME", "eagleeye"),
			MaxOpenConns: getEnvInt("DB_MAX_OPEN", 100),
			MaxIdleConns: getEnvInt("DB_MAX_IDLE", 10),
			MaxLifetime:  getEnvDuration("DB_MAX_LIFETIME", time.Hour),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
			PoolSize: getEnvInt("REDIS_POOL_SIZE", 100),
		},
		InfluxDB: InfluxDBConfig{
			Host:   getEnv("INFLUX_HOST", "localhost"),
			Port:   getEnvInt("INFLUX_PORT", 8086),
			Token:  getEnv("INFLUX_TOKEN", "eagleeye-token"),
			Org:    getEnv("INFLUX_ORG", "eagleeye"),
			Bucket: getEnv("INFLUX_BUCKET", "eagleeye"),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", "eagleeye"),
			SecretKey: getEnv("MINIO_SECRET_KEY", "eagleeye123"),
			Bucket:    getEnv("MINIO_BUCKET", "eagleeye"),
			Secure:    getEnvBool("MINIO_SECURE", false),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "eagleeye-secret-key-change-in-production"),
			AccessExpire:  getEnvDuration("JWT_ACCESS_EXPIRE", 2*time.Hour),
			RefreshExpire: getEnvDuration("JWT_REFRESH_EXPIRE", 7*24*time.Hour),
			Issuer:        getEnv("JWT_ISSUER", "eagleeye"),
		},
		Log: LogConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Path:       getEnv("LOG_PATH", "./logs"),
			MaxSize:    getEnvInt("LOG_MAX_SIZE", 100),
			MaxAge:     getEnvInt("LOG_MAX_AGE", 30),
			MaxBackups: getEnvInt("LOG_MAX_BACKUPS", 10),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
