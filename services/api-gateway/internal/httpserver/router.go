package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Nerzal/gocloak/v13"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/auth"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/config"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/gen"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/trace"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	openapimiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewRouter(cfg config.Config, logger *slog.Logger, api gen.StrictServerInterface) (http.Handler, error) {
	spec, err := gen.GetSwagger()
	if err != nil {
		return nil, err
	}
	// The spec documents localhost:8080 for clients. Runtime validation must
	// accept the actual Host when PORT or reverse-proxy configuration differs.
	spec.Servers = nil

	router := chi.NewRouter()
	router.Use(traceIDMiddleware)
	router.Use(requestLogger(logger))
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	apiRouter := chi.NewRouter()
	keycloak := gocloak.NewClient(cfg.KeycloakURL)
	apiRouter.Use(auth.KeycloakAuthMiddleware(keycloak, cfg.KeycloakRealm, cfg.KeycloakClientID, cfg.KeycloakIssuer, cfg.KeycloakWebClientID))
	apiRouter.Use(maxRequestBodySize(1 << 20))
	apiRouter.Use(openapimiddleware.OapiRequestValidatorWithOptions(spec, &openapimiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
				if input.SecuritySchemeName != "bearerAuth" {
					return errors.New("unsupported security scheme")
				}
				principal, ok := auth.PrincipalFromContext(ctx)
				if !ok || principal.Subject == "" {
					return errors.New("authenticated principal is missing")
				}
				return nil
			},
		},
		ErrorHandlerWithOpts: func(_ context.Context, err error, w http.ResponseWriter, _ *http.Request, opts openapimiddleware.ErrorHandlerOpts) {
			status := opts.StatusCode
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				status = http.StatusRequestEntityTooLarge
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": http.StatusText(status), "message": "La solicitud no cumple con el contrato o supera el tamaño permitido"})
		},
	}))
	apiRouter.Mount("/", gen.Handler(gen.NewStrictHandler(api, nil)))
	router.Mount("/", apiRouter)
	return router, nil
}

func maxRequestBodySize(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func traceIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := strings.TrimSpace(r.Header.Get("X-Trace-ID"))
		if traceID == "" || len(traceID) > 128 {
			traceID = newTraceID()
		}
		w.Header().Set("X-Trace-ID", traceID)
		r = r.WithContext(trace.WithID(r.Context(), traceID))
		next.ServeHTTP(w, r)
	})
}

func newTraceID() string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err == nil {
		return hex.EncodeToString(id[:])
	}
	// Fallback only if the operating system random source is unavailable.
	return time.Now().UTC().Format("20060102T150405.000000000Z07:00")
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rw, r)
			traceID := trace.IDFromContext(r.Context())
			logger.Info("http request", "method", r.Method, "path", r.URL.Path, "status", rw.status, "duration_ms", time.Since(started).Milliseconds(), "trace_id", traceID)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(data []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
