package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/axonai/gateway/config"
	"github.com/axonai/gateway/internal/auth"
	"github.com/axonai/gateway/internal/cache"
	"github.com/axonai/gateway/internal/models"
	"github.com/axonai/gateway/internal/proxy"
	"github.com/axonai/gateway/internal/router"
)

type Handler struct {
	cfg     *config.Config
	proxy   *proxy.Manager
	router  *router.Router
	cache   *cache.SemanticCache
	auth    *auth.Service
}

func New(cfg *config.Config, pm *proxy.Manager, r *router.Router, c *cache.SemanticCache, a *auth.Service) *Handler {
	return &Handler{cfg: cfg, proxy: pm, router: r, cache: c, auth: a}
}

// ─── Health ───────────────────────────────────────────────────────────────────

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	providers := h.proxy.Available()
	status := "ready"
	code := http.StatusOK
	if len(providers) == 0 {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]any{
		"status":    status,
		"providers": providers,
	})
}

func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version": "v1.0.0",
		"product": "AxonAI Gateway",
		"vendor":  "AxonAI",
	})
}

// ─── Chat Completions (OpenAI-compatible) ────────────────────────────────────

func (h *Handler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Auth
	apiKey, err := h.extractAndValidateKey(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Parse request
	var req models.ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Extract routing hints from headers
	preferredProvider := r.Header.Get("x-provider")
	strategy := r.Header.Get("x-strategy")
	if preferredProvider == "" {
		preferredProvider = req.XProvider
	}
	if strategy == "" {
		strategy = req.XStrategy
	}

	// Semantic cache check (non-streaming only)
	if !req.Stream {
		if cached, ok := h.cache.Get(r.Context(), req.Messages); ok {
			var resp models.ChatCompletionResponse
			if err := json.Unmarshal(cached, &resp); err == nil {
				if resp.AxonMeta == nil {
					resp.AxonMeta = &models.AxonMeta{}
				}
				resp.AxonMeta.CacheHit = true
				resp.AxonMeta.LatencyMS = int(time.Since(start).Milliseconds())
				writeJSON(w, http.StatusOK, resp)
				return
			}
		}
	}

	// Route to provider
	provider, providerName, err := h.router.Route(&req, preferredProvider, strategy)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	// Normalize model ID
	if req.Model == "" {
		req.Model = defaultModelForProvider(providerName)
	}
	req.Model = router.NormalizeModel(providerName, req.Model)

	// Streaming
	if req.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		w.Header().Set("X-Axon-Provider", providerName)
		if err := provider.ChatStream(r.Context(), &req, w); err != nil {
			fmt.Fprintf(w, "data: {\"error\": \"%s\"}\n\n", err.Error())
		}
		return
	}

	// Non-streaming
	resp, err := provider.Chat(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("provider error: %s", err.Error()))
		return
	}

	latency := int(time.Since(start).Milliseconds())
	costUSD := estimateCost(providerName, req.Model, resp.Usage.PromptTokens, resp.Usage.CompletionTokens)

	resp.AxonMeta = &models.AxonMeta{
		Provider:  providerName,
		Model:     req.Model,
		CacheHit:  false,
		CostUSD:   costUSD,
		LatencyMS: latency,
	}

	// Store in cache
	if b, err := json.Marshal(resp); err == nil {
		h.cache.Set(r.Context(), req.Messages, b)
	}

	// Record usage asynchronously
	if h.auth != nil && apiKey != nil {
		go h.auth.RecordUsage(r.Context(), apiKey.ID, resp.Usage.TotalTokens, costUSD)
	}

	w.Header().Set("X-Axon-Provider", providerName)
	w.Header().Set("X-Axon-Latency-Ms", fmt.Sprintf("%d", latency))
	writeJSON(w, http.StatusOK, resp)
}

// ─── Admin: List providers ────────────────────────────────────────────────────

func (h *Handler) Providers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"available": h.proxy.Available(),
	})
}

// ─── Admin: Create API key ────────────────────────────────────────────────────

func (h *Handler) CreateKey(w http.ResponseWriter, r *http.Request) {
	masterKey := r.Header.Get("x-master-key")
	if masterKey != h.cfg.MasterKey || h.cfg.MasterKey == "" {
		writeError(w, http.StatusUnauthorized, "invalid master key")
		return
	}

	var body struct {
		OrgName string `json:"org_name"`
		KeyName string `json:"key_name"`
		Plan    string `json:"plan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	if h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	rawKey, keyMeta, err := h.auth.CreateKey(r.Context(), body.OrgName, body.KeyName, body.Plan)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"api_key":  rawKey,
		"metadata": keyMeta,
		"warning":  "Store this key securely — it will not be shown again.",
	})
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (h *Handler) extractAndValidateKey(r *http.Request) (*models.APIKey, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("missing Authorization header")
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return nil, fmt.Errorf("invalid Authorization format — use: Bearer axon_sk_...")
	}
	rawKey := strings.TrimSpace(parts[1])

	if h.auth == nil {
		// No DB configured — accept any key prefixed correctly (dev mode)
		if strings.HasPrefix(rawKey, "axon_sk_") {
			return &models.APIKey{ID: "dev", OrgName: "dev", Plan: "enterprise"}, nil
		}
		return nil, fmt.Errorf("invalid API key")
	}
	return h.auth.ValidateKey(r.Context(), rawKey)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{
		"error": map[string]string{
			"message": msg,
			"type":    "axon_error",
		},
	})
}

func defaultModelForProvider(provider string) string {
	defaults := map[string]string{
		"openai":    "gpt-4o-mini",
		"anthropic": "claude-3-5-sonnet-20241022",
		"gemini":    "gemini-1.5-flash",
		"bedrock":   "us.anthropic.claude-sonnet-4-5-20250929-v1:0",
		"mistral":   "mistral-small",
	}
	if m, ok := defaults[provider]; ok {
		return m
	}
	return "gpt-4o-mini"
}

func estimateCost(provider, model string, promptTokens, completionTokens int) float64 {
	costs := map[string]struct{ in, out float64 }{
		"openai:gpt-4o":                                  {2.50, 10.00},
		"openai:gpt-4o-mini":                             {0.15, 0.60},
		"anthropic:claude-3-5-sonnet-20241022":           {3.00, 15.00},
		"anthropic:claude-3-haiku-20240307":              {0.25, 1.25},
		"gemini:gemini-1.5-flash":                        {0.075, 0.30},
		"gemini:gemini-1.5-pro":                          {3.50, 10.50},
		"bedrock:us.anthropic.claude-sonnet-4-5-20250929-v1:0": {3.00, 15.00},
		"mistral:mistral-small":                          {0.20, 0.60},
	}
	key := provider + ":" + model
	if c, ok := costs[key]; ok {
		return (float64(promptTokens)*c.in + float64(completionTokens)*c.out) / 1_000_000
	}
	return 0
}
