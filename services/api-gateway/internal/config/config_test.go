package config

import "testing"

func TestLoadUsesNotificationsDemoDefaults(t *testing.T) {
	for key, value := range map[string]string{
		"PORT": "", "KEYCLOAK_URL": "", "KEYCLOAK_ISSUER": "",
		"KEYCLOAK_REALM": "", "KEYCLOAK_CLIENT_ID": "", "DATABASE_URL": "",
		"DATABASE_MAX_CONNS": "", "REDIS_ADDR": "", "REDIS_PASSWORD": "",
		"REDIS_DB": "", "CACHE_TTL": "",
	} {
		t.Setenv(key, value)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" || cfg.KeycloakRealm != "notifications-realm" || cfg.KeycloakClientID != "notifications-cli" {
		t.Fatalf("Load() returned unexpected defaults: %#v", cfg)
	}
	if cfg.KeycloakIssuer != "http://localhost:8081/realms/notifications-realm" {
		t.Fatalf("KeycloakIssuer = %q", cfg.KeycloakIssuer)
	}
	if cfg.DatabaseMaxConns != 8 || cfg.RedisAddr != "localhost:6379" || cfg.CacheTTL.String() != "5m0s" {
		t.Fatalf("unexpected persistence defaults: %#v", cfg)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, value := range []string{"abc", "0", "65536", "8080:8081"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("PORT", value)
			if _, err := Load(); err == nil {
				t.Fatalf("Load() accepted invalid PORT %q", value)
			}
		})
	}
}

func TestLoadRejectsUnsafeKeycloakURL(t *testing.T) {
	for _, value := range []string{"ftp://localhost:8081", "http://user:pass@localhost:8081", "http://localhost:8081?x=1"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("KEYCLOAK_URL", value)
			if _, err := Load(); err == nil {
				t.Fatalf("Load() accepted invalid KEYCLOAK_URL %q", value)
			}
		})
	}
}

func TestLoadRejectsInvalidPersistenceSettings(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "database URL", key: "DATABASE_URL", value: "http://localhost/db"},
		{name: "Redis address", key: "REDIS_ADDR", value: "localhost"},
		{name: "Redis port", key: "REDIS_ADDR", value: "localhost:70000"},
		{name: "Redis host", key: "REDIS_ADDR", value: ":6379"},
		{name: "Redis database", key: "REDIS_DB", value: "-1"},
		{name: "database pool size", key: "DATABASE_MAX_CONNS", value: "0"},
		{name: "cache TTL", key: "CACHE_TTL", value: "0s"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(test.key, test.value)
			if _, err := Load(); err == nil {
				t.Fatalf("Load() accepted invalid %s", test.key)
			}
		})
	}
}
