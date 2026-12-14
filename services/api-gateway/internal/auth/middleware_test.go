package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Nerzal/gocloak/v13"
)

func TestKeycloakAuthMiddlewareRejectsMissingBearerToken(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	})
	middleware := KeycloakAuthMiddleware(gocloak.NewClient("http://127.0.0.1:1"), "notifications-realm", "notifications-cli", "http://localhost:8081/realms/notifications-realm")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", nil)

	middleware(next).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if nextCalled {
		t.Fatal("next handler was called without a bearer token")
	}
}

func TestKeycloakAuthMiddlewareRejectsMalformedToken(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	})
	middleware := KeycloakAuthMiddleware(gocloak.NewClient("http://127.0.0.1:1"), "notifications-realm", "notifications-cli", "http://localhost:8081/realms/notifications-realm")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", nil)
	request.Header.Set("Authorization", "Bearer not-a-jwt")

	middleware(next).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if nextCalled {
		t.Fatal("next handler was called with a malformed token")
	}
}

func TestKeycloakAuthMiddlewareRejectsMissingConfiguration(t *testing.T) {
	middleware := KeycloakAuthMiddleware(nil, "notifications-realm", "notifications-cli", "http://localhost:8081/realms/notifications-realm")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil)

	middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestNumericDateParsesFractionalUnixSeconds(t *testing.T) {
	got, ok := numericDate(float64(1_700_000_000.5))
	if !ok {
		t.Fatal("numericDate rejected a valid fractional timestamp")
	}
	want := time.Unix(1_700_000_000, 500_000_000)
	if !got.Equal(want) {
		t.Fatalf("numericDate = %s, want %s", got, want)
	}
}

func TestClaimMatchesClient(t *testing.T) {
	tests := []struct {
		name   string
		claims map[string]interface{}
		want   bool
	}{
		{name: "authorized party", claims: map[string]interface{}{"azp": "notifications-cli"}, want: true},
		{name: "audience string", claims: map[string]interface{}{"aud": "notifications-cli"}, want: true},
		{name: "audience list", claims: map[string]interface{}{"aud": []interface{}{"account", "notifications-cli"}}, want: true},
		{name: "different client", claims: map[string]interface{}{"azp": "another-client", "aud": []interface{}{"account"}}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := claimMatchesClient(test.claims, "notifications-cli"); got != test.want {
				t.Fatalf("claimMatchesClient() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestContextWithPrincipalRoundTrip(t *testing.T) {
	want := Principal{Subject: "user-123", Claims: map[string]interface{}{"scope": "profile"}}
	ctx := ContextWithPrincipal(context.Background(), want)
	got, ok := PrincipalFromContext(ctx)
	if !ok || got.Subject != want.Subject {
		t.Fatalf("PrincipalFromContext() = %#v, %t", got, ok)
	}
	if got.Claims["scope"] != "profile" {
		t.Fatalf("principal claims = %#v, want scope profile", got.Claims)
	}
}

func TestWriteJSONError(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeJSONError(recorder, http.StatusUnauthorized, "INVALID_TOKEN", "invalid token")

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	var body map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body["code"] != "INVALID_TOKEN" {
		t.Fatalf("error code = %q, want INVALID_TOKEN", body["code"])
	}
}
