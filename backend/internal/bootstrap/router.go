package bootstrap

import (
	"database/sql"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/frontend"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/customers"
	"github.com/natrontech/spesr/backend/internal/expenses"
	"github.com/natrontech/spesr/backend/internal/expensetypes"
	"github.com/natrontech/spesr/backend/internal/export"
	"github.com/natrontech/spesr/backend/internal/extraction"
	"github.com/natrontech/spesr/backend/internal/httpserver"
	"github.com/natrontech/spesr/backend/internal/rates"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

// OpenAPI returns the spec of the API, for generating the frontend's types
func OpenAPI() *huma.OpenAPI {
	// Registering routes reads neither the configuration nor the database
	api, _ := newRouter(&config.Config{}, nil, nil, nil)
	return api.OpenAPI()
}

func newRouter(cfg *config.Config, db *sql.DB, receiptService *receipts.Service, customerService *customers.Service) (huma.API, http.Handler) {
	mux := http.NewServeMux()
	api := httpserver.NewAPI(mux)

	authn := auth.New(cfg, db)
	types := expensetypes.New(db)
	expenseService := expenses.New(db, types)
	authn.RegisterRoutes(api)
	customerService.RegisterRoutes(api, authn)
	types.RegisterRoutes(api, authn)
	receiptService.RegisterRoutes(api, authn)
	expenseService.RegisterRoutes(api, authn)
	extraction.New(cfg, receiptService, types).RegisterRoutes(api, authn)
	rates.New(cfg.RatesURL).RegisterRoutes(api, authn)
	export.New(expenseService, receiptService).RegisterRoutes(api, authn)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	// The SPA catches everything the API did not match
	if spa := frontend.Handler(); spa != nil {
		mux.Handle("/", spa)
	}
	return api, logRequests(securityHeaders(cfg, mux))
}

// securityHeaders limits what the page may load and talk to, since scripts on it can read the user's tokens
func securityHeaders(cfg *config.Config, next http.Handler) http.Handler {
	// Config already checked that the authority is an absolute URL
	authority, _ := url.Parse(cfg.EntraAuthority)
	// SvelteKit sets script-src itself in a meta tag, because it knows the hash of its inline start script
	// There is no default-src here, since that would apply to scripts as well and block the inline one
	policy := strings.Join([]string{
		"connect-src 'self' blob: " + authority.Scheme + "://" + authority.Host + " " + cfg.GraphURL,
		"img-src 'self' blob: data:",
		"font-src 'self'",
		"style-src 'self' 'unsafe-inline'",
		"worker-src 'self'",
		"frame-src 'none'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Unwrap lets Huma set deadlines on the underlying connection
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// logRequests logs API requests, skipping static assets and health checks to keep the log readable
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		level := slog.LevelDebug
		if rec.status >= 400 {
			level = slog.LevelInfo
		}
		slog.Log(r.Context(), level, "HTTP request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
		)
	})
}
