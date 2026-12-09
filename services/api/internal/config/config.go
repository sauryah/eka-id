package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const defaultDevJWTSecret = "eka_jwt_dev_super_secret_signing_key_32bytes_minimum_length_2026"

type Config struct {
	Environment               string
	LogLevel                  string
	ServerPort                string
	ServerHost                string
	CorsAllowedOrigins        string
	DBHost                    string
	DBPort                    string
	DBUser                    string
	DBPassword                string
	DBName                    string
	DBSSLMode                 string
	RedisHost                 string
	RedisPort                 string
	RedisPassword             string
	RedisDB                   int
	MeiliHost                 string
	MeiliPort                 string
	MeiliMasterKey            string
	JWTSecret                 string
	JWTExpirationHours        int
	RefreshTokenExpirationDay int
	VerifyURLPrefix           string
	DataPath                  string
	MockOTPCode               string
	TrustedProxies            string
}

func Load() *Config {
	return &Config{
		Environment:               getEnv("ENVIRONMENT", "development"),
		LogLevel:                  getEnv("LOG_LEVEL", "info"),
		ServerPort:                getEnv("SERVER_PORT", "8080"),
		ServerHost:                getEnv("SERVER_HOST", "0.0.0.0"),
		CorsAllowedOrigins:        getEnv("CORS_ALLOWED_ORIGINS", "*"),
		DBHost:                    getEnv("DB_HOST", "localhost"),
		DBPort:                    getEnv("DB_PORT", "5434"),
		DBUser:                    getEnv("DB_USER", "eka_admin"),
		DBPassword:                getEnv("DB_PASSWORD", "eka_secure_dev_pass_2026"),
		DBName:                    getEnv("DB_NAME", "eka_id"),
		DBSSLMode:                 getEnv("DB_SSL_MODE", "disable"),
		RedisHost:                 getEnv("REDIS_HOST", "localhost"),
		RedisPort:                 getEnv("REDIS_PORT", "6380"),
		RedisPassword:             getEnv("REDIS_PASSWORD", ""),
		RedisDB:                   getEnvInt("REDIS_DB", 0),
		MeiliHost:                 getEnv("MEILI_HOST", "localhost"),
		MeiliPort:                 getEnv("MEILI_PORT", "7701"),
		MeiliMasterKey:            getEnv("MEILI_MASTER_KEY", "eka_meili_dev_master_key_2026_32bytes"),
		JWTSecret:                 getEnv("JWT_SECRET", defaultDevJWTSecret),
		JWTExpirationHours:        getEnvInt("JWT_EXPIRATION_HOURS", 24),
		RefreshTokenExpirationDay: getEnvInt("REFRESH_TOKEN_EXPIRATION_DAYS", 7),
		VerifyURLPrefix:           getEnv("VERIFY_URL_PREFIX", "http://localhost:3000/verify"),
		DataPath:                  getEnv("DATA_PATH", "./data/eka_database.json"),
		MockOTPCode:               getEnv("MOCK_OTP_CODE", "123456"),
		TrustedProxies:            getEnv("TRUSTED_PROXIES", "127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"),
	}
}

// IsProduction returns true when running in production mode.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.Environment), "production")
}

// Validate checks security-critical configuration invariants.
func (c *Config) Validate() error {
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 bytes long")
	}
	if c.IsProduction() {
		if c.JWTSecret == defaultDevJWTSecret {
			return fmt.Errorf("JWT_SECRET must be overridden in production")
		}
		if strings.TrimSpace(c.CorsAllowedOrigins) == "*" || strings.TrimSpace(c.CorsAllowedOrigins) == "" {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS must be explicitly restricted in production")
		}
	}
	return nil
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}
