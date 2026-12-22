package auth

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/Nerzal/gocloak/v13"
)

type principalKey struct{}

type Principal struct {
	Subject string
	Claims  map[string]interface{}
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}

func ContextWithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// KeycloakAuthMiddleware validates access tokens locally with Keycloak's cached JWKS.
func KeycloakAuthMiddleware(client *gocloak.GoCloak, realm, clientID, expectedIssuer string, additionalClientIDs ...string) func(http.Handler) http.Handler {
	expectedIssuer = strings.TrimRight(expectedIssuer, "/")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if client == nil || realm == "" || clientID == "" {
				writeJSONError(w, http.StatusServiceUnavailable, "AUTH_CONFIG_ERROR", "La autenticación no está configurada")
				return
			}

			// Bearer scheme names are case-insensitive. Reject missing or extra fields.
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) > 16*1024 {
				writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Falta un token Bearer válido")
				return
			}
			bearerToken := parts[1]

			// DecodeAccessToken verifies the JWT signature using this realm's JWKS.
			// gocloak caches those keys, so a warm cache allows validation without
			// a Keycloak round-trip until the cache expires (10 minutes by default).
			validationCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			decodedToken, claims, err := client.DecodeAccessToken(validationCtx, bearerToken, realm)
			if err != nil || decodedToken == nil || !decodedToken.Valid || claims == nil {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El token no es válido")
				return
			}

			claimsMap := map[string]interface{}(*claims)
			now := time.Now()
			expiration, ok := numericDate(claimsMap["exp"])
			if !ok || !now.Before(expiration) {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El token ha expirado o no contiene exp válido")
				return
			}
			if notBefore, exists := claimsMap["nbf"]; exists {
				notBeforeTime, valid := numericDate(notBefore)
				if !valid || now.Before(notBeforeTime) {
					writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El token todavía no es válido")
					return
				}
			}

			issuer, _ := claimsMap["iss"].(string)
			if issuer == "" || strings.TrimRight(issuer, "/") != expectedIssuer {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Issuer no válido")
				return
			}
			tokenType, _ := claimsMap["typ"].(string)
			if tokenType != "Bearer" {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El JWT no es un access token Bearer")
				return
			}
			matchesClient := claimMatchesClient(claimsMap, clientID)
			for _, allowedID := range additionalClientIDs {
				if allowedID != "" && claimMatchesClient(claimsMap, allowedID) {
					matchesClient = true
				}
			}
			if !matchesClient {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El token no corresponde al cliente")
				return
			}

			subject, _ := claimsMap["sub"].(string)
			if subject == "" {
				writeJSONError(w, http.StatusUnauthorized, "INVALID_TOKEN", "El token no contiene subject")
				return
			}

			principal := Principal{Subject: subject, Claims: claimsMap}
			ctx := ContextWithPrincipal(r.Context(), principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func numericDate(value interface{}) (time.Time, bool) {
	switch number := value.(type) {
	case float64:
		return unixDate(number)
	case float32:
		return unixDate(float64(number))
	case int64:
		return time.Unix(number, 0), true
	case int:
		return time.Unix(int64(number), 0), true
	case json.Number:
		decimal, err := number.Float64()
		if err != nil {
			return time.Time{}, false
		}
		return unixDate(decimal)
	default:
		return time.Time{}, false
	}
}

func unixDate(seconds float64) (time.Time, bool) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds >= math.Exp2(63) || seconds < -math.Exp2(63) {
		return time.Time{}, false
	}
	wholeSeconds, fractionalSeconds := math.Modf(seconds)
	nanoseconds := int64(fractionalSeconds * float64(time.Second))
	return time.Unix(int64(wholeSeconds), nanoseconds), true
}

func claimMatchesClient(claims map[string]interface{}, clientID string) bool {
	if authorizedParty, ok := claims["azp"].(string); ok && authorizedParty == clientID {
		return true
	}

	switch audience := claims["aud"].(type) {
	case string:
		return audience == clientID
	case []string:
		for _, value := range audience {
			if value == clientID {
				return true
			}
		}
	case []interface{}:
		for _, value := range audience {
			if audienceValue, ok := value.(string); ok && audienceValue == clientID {
				return true
			}
		}
	}
	return false
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}
