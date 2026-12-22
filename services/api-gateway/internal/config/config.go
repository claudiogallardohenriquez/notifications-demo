package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                string
	KeycloakURL         string
	KeycloakIssuer      string
	KeycloakRealm       string
	KeycloakClientID    string
	KeycloakWebClientID string
	DatabaseURL         string
	DatabaseMaxConns    int32
	RedisAddr           string
	RedisPassword       string
	RedisDB             int
	CacheTTL            time.Duration
	CacheTimeout        time.Duration
	PreferencesAddr     string
	PreferencesTimeout  time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Port:                envOr("PORT", "8080"),
		PreferencesAddr:     envOr("PREFERENCES_ADDR", "localhost:50051"),
		KeycloakURL:         strings.TrimRight(envOr("KEYCLOAK_URL", "http://localhost:8081"), "/"),
		KeycloakRealm:       envOr("KEYCLOAK_REALM", "notifications-realm"),
		KeycloakClientID:    envOr("KEYCLOAK_CLIENT_ID", "notifications-cli"),
		KeycloakWebClientID: envOr("KEYCLOAK_WEB_CLIENT_ID", "notifications-web"),
		DatabaseURL:         envOr("DATABASE_URL", "postgres://notif:notifications-dev-password@localhost:5432/notifications?sslmode=disable"),
		RedisAddr:           envOr("REDIS_ADDR", "localhost:6379"),
		RedisPassword:       os.Getenv("REDIS_PASSWORD"),
	}
	if strings.TrimSpace(cfg.Port) == "" || strings.Contains(cfg.Port, ":") {
		return Config{}, fmt.Errorf("PORT must be a port number without a colon")
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
	}
	u, err := url.ParseRequestURI(cfg.KeycloakURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Config{}, fmt.Errorf("KEYCLOAK_URL must be an absolute HTTP or HTTPS URL without credentials, query, or fragment")
	}
	if strings.TrimSpace(cfg.KeycloakRealm) == "" || strings.TrimSpace(cfg.KeycloakClientID) == "" {
		return Config{}, fmt.Errorf("KEYCLOAK_REALM and KEYCLOAK_CLIENT_ID are required")
	}
	cfg.KeycloakIssuer = strings.TrimRight(envOr("KEYCLOAK_ISSUER", cfg.KeycloakURL+"/realms/"+cfg.KeycloakRealm), "/")
	issuerURL, err := url.ParseRequestURI(cfg.KeycloakIssuer)
	if err != nil || (issuerURL.Scheme != "http" && issuerURL.Scheme != "https") || issuerURL.Host == "" || issuerURL.User != nil || issuerURL.RawQuery != "" || issuerURL.Fragment != "" {
		return Config{}, fmt.Errorf("KEYCLOAK_ISSUER must be an absolute HTTP or HTTPS URL")
	}
	databaseURL, err := url.ParseRequestURI(cfg.DatabaseURL)
	if err != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") || databaseURL.Host == "" || databaseURL.Path == "" || databaseURL.Fragment != "" {
		return Config{}, fmt.Errorf("DATABASE_URL must be a PostgreSQL connection URL")
	}
	redisHost, redisPortString, err := net.SplitHostPort(cfg.RedisAddr)
	redisPort, portErr := strconv.Atoi(redisPortString)
	if err != nil || strings.TrimSpace(redisHost) == "" || portErr != nil || redisPort < 1 || redisPort > 65535 {
		return Config{}, fmt.Errorf("REDIS_ADDR must be a host:port address")
	}
	redisDB, err := strconv.Atoi(envOr("REDIS_DB", "0"))
	if err != nil || redisDB < 0 {
		return Config{}, fmt.Errorf("REDIS_DB must be a non-negative integer")
	}
	databaseMaxConns, err := strconv.Atoi(envOr("DATABASE_MAX_CONNS", "8"))
	if err != nil || databaseMaxConns < 1 || databaseMaxConns > 100 {
		return Config{}, fmt.Errorf("DATABASE_MAX_CONNS must be between 1 and 100")
	}
	cacheTTL, err := time.ParseDuration(envOr("CACHE_TTL", "5m"))
	if err != nil || cacheTTL <= 0 {
		return Config{}, fmt.Errorf("CACHE_TTL must be a positive duration")
	}
	cacheTimeout, err := time.ParseDuration(envOr("CACHE_TIMEOUT", "100ms"))
	if err != nil || cacheTimeout <= 0 {
		return Config{}, fmt.Errorf("CACHE_TIMEOUT must be a positive duration")
	}
	preferencesTimeout, err := time.ParseDuration(envOr("PREFERENCES_TIMEOUT", "2s"))
	if err != nil || preferencesTimeout <= 0 {
		return Config{}, fmt.Errorf("PREFERENCES_TIMEOUT must be a positive duration")
	}
	cfg.PreferencesTimeout = preferencesTimeout
	cfg.CacheTimeout = cacheTimeout
	cfg.RedisDB = redisDB
	cfg.DatabaseMaxConns = int32(databaseMaxConns)
	cfg.CacheTTL = cacheTTL
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}
