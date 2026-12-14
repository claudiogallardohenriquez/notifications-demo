package config

import "testing"

func TestLoadUsesNotificationsDemoDefaults(t *testing.T) {
	for key, value := range map[string]string{
		"PORT": "", "KEYCLOAK_URL": "", "KEYCLOAK_ISSUER": "",
		"KEYCLOAK_REALM": "", "KEYCLOAK_CLIENT_ID": "",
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
