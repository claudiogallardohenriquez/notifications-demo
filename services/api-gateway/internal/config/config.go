package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port             string
	KeycloakURL      string
	KeycloakIssuer   string
	KeycloakRealm    string
	KeycloakClientID string
}

func Load() (Config, error) {
	cfg := Config{
		Port:             envOr("PORT", "8080"),
		KeycloakURL:      strings.TrimRight(envOr("KEYCLOAK_URL", "http://localhost:8081"), "/"),
		KeycloakRealm:    envOr("KEYCLOAK_REALM", "notifications-realm"),
		KeycloakClientID: envOr("KEYCLOAK_CLIENT_ID", "notifications-cli"),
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
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}
