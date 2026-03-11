package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server ServerConfig
	DB     DBConfig
	Redis  RedisConfig
	App    AppConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int32
	MinConns int32
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type AppConfig struct {
	APIKey         string
	RateLimitRPS   int
	RateLimitBurst int
	LogLevel       string
}

func (c *DBConfig) DSN() string {
	return "postgres://" + c.User + ":" + c.Password +
		"@" + c.Host + ":" + c.Port +
		"/" + c.DBName + "?sslmode=" + c.SSLMode
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: env("SERVER_PORT", "8080"),
			Mode: env("SERVER_MODE", "debug"),
		},
		DB: DBConfig{
			Host:     env("DB_HOST", "localhost"),
			Port:     env("DB_PORT", "5432"),
			User:     env("DB_USER", "postgres"),
			Password: env("DB_PASSWORD", "postgres"),
			DBName:   env("DB_NAME", "digital_wallet"),
			SSLMode:  env("DB_SSL_MODE", "disable"),
			MaxConns: int32(envInt("DB_MAX_CONNS", 25)),
			MinConns: int32(envInt("DB_MIN_CONNS", 5)),
		},
		Redis: RedisConfig{
			Host:     env("REDIS_HOST", "localhost"),
			Port:     env("REDIS_PORT", "6379"),
			Password: env("REDIS_PASSWORD", ""),
			DB:       envInt("REDIS_DB", 0),
		},
		App: AppConfig{
			APIKey:         env("API_KEY", "default-api-key"),
			RateLimitRPS:   envInt("RATE_LIMIT_RPS", 10),
			RateLimitBurst: envInt("RATE_LIMIT_BURST", 20),
			LogLevel:       env("LOG_LEVEL", "debug"),
		},
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
