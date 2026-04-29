package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	InfluxDB InfluxDBConfig
	MinIO    MinIOConfig
	JWT      JWTConfig
	Log      LogConfig
	Stream   StreamConfig
}

type ServerConfig struct {
	Host         string
	Port         int
	Mode         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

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

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

type InfluxDBConfig struct {
	Host   string
	Port   int
	Token  string
	Org    string
	Bucket string
}

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Secure    bool
}

type JWTConfig struct {
	Secret        string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
	Issuer        string
}

type LogConfig struct {
	Level      string
	Path       string
	MaxSize    int
	MaxAge     int
	MaxBackups int
}

type StreamConfig struct {
	BaseURL string
}

func Load() *Config {
	cfg := &Config{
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
			Password:     getEnv("DB_PASSWORD", ""),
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
			Token:  getEnv("INFLUX_TOKEN", ""),
			Org:    getEnv("INFLUX_ORG", "eagleeye"),
			Bucket: getEnv("INFLUX_BUCKET", "eagleeye"),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", ""),
			SecretKey: getEnv("MINIO_SECRET_KEY", ""),
			Bucket:    getEnv("MINIO_BUCKET", "eagleeye"),
			Secure:    getEnvBool("MINIO_SECURE", false),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", ""),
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
		Stream: StreamConfig{
			BaseURL: getEnv("STREAM_BASE_URL", "localhost:8002"),
		},
	}

	cfg.validate()

	return cfg
}

func (c *Config) validate() {
	if c.JWT.Secret == "" {
		panic("JWT_SECRET must be set in environment variables")
	}
	if c.Database.Password == "" {
		fmt.Println("[WARN] DB_PASSWORD is empty, please set it in environment variables")
	}
	if c.MinIO.AccessKey == "" {
		fmt.Println("[WARN] MINIO_ACCESS_KEY is empty, please set it in environment variables")
	}
	if c.MinIO.SecretKey == "" {
		fmt.Println("[WARN] MINIO_SECRET_KEY is empty, please set it in environment variables")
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
