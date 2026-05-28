package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/axonai/gateway/api/handlers"
	"github.com/axonai/gateway/config"
	"github.com/axonai/gateway/internal/auth"
	"github.com/axonai/gateway/internal/cache"
	"github.com/axonai/gateway/internal/proxy"
	"github.com/axonai/gateway/internal/router"
)

func main() {
	cfg := config.Load()

	log.Printf("AxonAI Gateway v1.0.0 starting on port %s", cfg.Port)

	// Database (optional — required for API key management)
	var db *sql.DB
	var authSvc *auth.Service
	if cfg.DatabaseURL != "" {
		var err error
		db, err = sql.Open("postgres", cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to open database: %v", err)
		}
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)

		if err := db.Ping(); err != nil {
			log.Printf("WARNING: database not reachable: %v — API key management disabled", err)
		} else {
			log.Println("Database connected")
			if err := runMigrations(db); err != nil {
				log.Fatalf("migrations failed: %v", err)
			}
			authSvc = auth.New(db)
		}
	} else {
		log.Println("WARNING: DATABASE_URL not set — running without API key persistence (dev mode)")
	}

	// Redis cache
	semanticCache, err := cache.New(cfg.RedisURL, cfg.SemanticCacheTTLSeconds, cfg.SemanticCacheEnabled)
	if err != nil {
		log.Printf("WARNING: semantic cache unavailable: %v", err)
		semanticCache, _ = cache.New("", 0, false)
	} else {
		log.Println("Semantic cache connected")
	}

	// Provider proxy manager
	proxyMgr := proxy.NewManager(cfg)
	available := proxyMgr.Available()
	if len(available) == 0 {
		log.Println("WARNING: no AI providers configured — set at least one provider API key")
	} else {
		log.Printf("Available providers: %v", available)
	}

	// Router
	rtr := router.New(proxyMgr)

	// HTTP handlers
	h := handlers.New(cfg, proxyMgr, rtr, semanticCache, authSvc)

	mux := http.NewServeMux()

	// OpenAI-compatible endpoints
	mux.HandleFunc("POST /v1/chat/completions", h.ChatCompletions)

	// Health & observability
	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("GET /readyz", h.Readyz)
	mux.HandleFunc("GET /version", h.Version)
	mux.HandleFunc("GET /v1/providers", h.Providers)

	// Admin — API key management
	mux.HandleFunc("POST /v1/keys", h.CreateKey)

	// Metrics (Prometheus format)
	mux.HandleFunc("GET /metrics", metricsHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      loggingMiddleware(corsMiddleware(mux)),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("AxonAI Gateway ready → http://0.0.0.0:%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func runMigrations(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS api_keys (
			id            TEXT PRIMARY KEY,
			key_hash      TEXT UNIQUE NOT NULL,
			key_prefix    TEXT NOT NULL,
			org_name      TEXT NOT NULL,
			key_name      TEXT NOT NULL,
			plan          TEXT NOT NULL DEFAULT 'starter',
			rpm_limit     INT  NOT NULL DEFAULT 60,
			daily_limit   INT  NOT NULL DEFAULT 1000,
			total_requests BIGINT NOT NULL DEFAULT 0,
			total_cost_usd NUMERIC(12,6) NOT NULL DEFAULT 0,
			is_active     BOOLEAN NOT NULL DEFAULT TRUE,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			last_used_at  TIMESTAMPTZ
		);

		CREATE TABLE IF NOT EXISTS usage_logs (
			id                TEXT PRIMARY KEY,
			api_key_id        TEXT REFERENCES api_keys(id),
			provider          TEXT NOT NULL,
			model             TEXT NOT NULL,
			prompt_tokens     INT  NOT NULL DEFAULT 0,
			completion_tokens INT  NOT NULL DEFAULT 0,
			total_tokens      INT  NOT NULL DEFAULT 0,
			cost_usd          NUMERIC(12,6) NOT NULL DEFAULT 0,
			latency_ms        INT  NOT NULL DEFAULT 0,
			cache_hit         BOOLEAN NOT NULL DEFAULT FALSE,
			status_code       INT  NOT NULL DEFAULT 200,
			created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_usage_logs_api_key_id ON usage_logs(api_key_id);
		CREATE INDEX IF NOT EXISTS idx_usage_logs_created_at ON usage_logs(created_at);
	`)
	return err
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		log.Printf("%s %s %d %dms", r.Method, r.URL.Path, rw.status, time.Since(start).Milliseconds())
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, x-provider, x-strategy, x-master-key")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP axon_requests_total Total requests processed\n")
	fmt.Fprintf(w, "# TYPE axon_requests_total counter\n")
	fmt.Fprintf(w, "axon_requests_total 0\n")
	fmt.Fprintf(w, "# HELP axon_cache_hits_total Total semantic cache hits\n")
	fmt.Fprintf(w, "# TYPE axon_cache_hits_total counter\n")
	fmt.Fprintf(w, "axon_cache_hits_total 0\n")
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func init() {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.Ldate | log.Ltime | log.LUTC)
}
