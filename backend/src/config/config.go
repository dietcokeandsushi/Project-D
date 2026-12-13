package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every setting the API needs. Values come from .env,
// then .env.local, then real OS environment variables (OS wins).
type Config struct {
	AppName         string
	AppEnv          string
	APIPrefix       string
	Host            string
	Port            string
	MongoURI        string
	MongoDBName     string
	JWTSecret       string
	JWTIssuer       string
	JWTTTL          time.Duration
	CORSOrigins     []string
	DefaultPageSize int
	MaxPageSize     int
	BcryptCost      int
	UploadDir       string
}

// Load reads the env files and fails fast when a required value is missing.
func Load() (*Config, error) {
	mergeEnvFiles(".env", ".env.local")

	cfg := &Config{
		AppName:         getString("APP_NAME", "Vehicle Assist API"),
		AppEnv:          getString("APP_ENV", "development"),
		APIPrefix:       getString("API_PREFIX", "/api/v1"),
		Host:            getString("APP_HOST", "127.0.0.1"),
		Port:            getString("APP_PORT", "8080"),
		MongoURI:        getString("MONGODB_URI", ""),
		MongoDBName:     getString("MONGODB_DB", "vehicle_assist"),
		JWTSecret:       getString("JWT_SECRET", ""),
		JWTIssuer:       getString("JWT_ISSUER", "vehicle-assist"),
		JWTTTL:          time.Duration(getInt("JWT_TTL_HOURS", 24)) * time.Hour,
		CORSOrigins:     splitList(getString("CORS_ORIGINS", "")),
		DefaultPageSize: getInt("DEFAULT_PAGE_SIZE", 20),
		MaxPageSize:     getInt("MAX_PAGE_SIZE", 100),
		BcryptCost:      getInt("BCRYPT_COST", 12),
		UploadDir:       getString("UPLOAD_DIR", "./uploads"),
	}

	if strings.TrimSpace(cfg.MongoURI) == "" {
		return nil, fmt.Errorf("MONGODB_URI is empty: put your MongoDB Atlas connection string in backend/.env.local")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if cfg.DefaultPageSize < 1 || cfg.MaxPageSize < cfg.DefaultPageSize {
		return nil, fmt.Errorf("pagination settings are invalid: check DEFAULT_PAGE_SIZE and MAX_PAGE_SIZE")
	}
	if len(cfg.CORSOrigins) == 0 {
		return nil, fmt.Errorf("CORS_ORIGINS must list at least one origin")
	}
	return cfg, nil
}

// mergeEnvFiles loads files in order, so a later file overrides an earlier one.
// Real OS environment variables always keep their value.
func mergeEnvFiles(paths ...string) {
	fromOS := map[string]bool{}
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		fromOS[name] = true
	}

	merged := map[string]string{}
	for _, path := range paths {
		values, err := godotenv.Read(path)
		if err != nil {
			continue
		}
		for key, value := range values {
			merged[key] = value
		}
	}

	for key, value := range merged {
		if fromOS[key] {
			continue
		}
		os.Setenv(key, value)
	}
}

func getString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitList(value string) []string {
	result := []string{}
	for _, part := range strings.Split(value, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
