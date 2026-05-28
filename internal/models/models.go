package models

import "time"

type APIKey struct {
	ID           string    `db:"id" json:"id"`
	KeyHash      string    `db:"key_hash" json:"-"`
	KeyPrefix    string    `db:"key_prefix" json:"key_prefix"`
	OrgName      string    `db:"org_name" json:"org_name"`
	KeyName      string    `db:"key_name" json:"key_name"`
	Plan         string    `db:"plan" json:"plan"`
	RPMLimit     int       `db:"rpm_limit" json:"rpm_limit"`
	DailyLimit   int       `db:"daily_limit" json:"daily_limit"`
	TotalRequests int64    `db:"total_requests" json:"total_requests"`
	TotalCostUSD float64   `db:"total_cost_usd" json:"total_cost_usd"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	LastUsedAt   *time.Time `db:"last_used_at" json:"last_used_at"`
}

type UsageLog struct {
	ID             string    `db:"id"`
	APIKeyID       string    `db:"api_key_id"`
	Provider       string    `db:"provider"`
	Model          string    `db:"model"`
	PromptTokens   int       `db:"prompt_tokens"`
	CompletionTokens int     `db:"completion_tokens"`
	TotalTokens    int       `db:"total_tokens"`
	CostUSD        float64   `db:"cost_usd"`
	LatencyMS      int       `db:"latency_ms"`
	CacheHit       bool      `db:"cache_hit"`
	StatusCode     int       `db:"status_code"`
	CreatedAt      time.Time `db:"created_at"`
}

type RoutePolicy struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Strategy    string    `db:"strategy"` // cost | latency | quality | round_robin | fallback
	Providers   []string  `db:"providers"`
	IsDefault   bool      `db:"is_default"`
	CreatedAt   time.Time `db:"created_at"`
}

// OpenAI-compatible request/response types

type ChatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type ChatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature *float64      `json:"temperature,omitempty"`
	MaxTokens   *int          `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	// AxonAI extensions
	XProvider string `json:"x-provider,omitempty"`
	XStrategy string `json:"x-strategy,omitempty"`
}

type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
	// AxonAI metadata
	AxonMeta *AxonMeta `json:"x-axon,omitempty"`
}

type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type AxonMeta struct {
	Provider  string  `json:"provider"`
	Model     string  `json:"model"`
	CacheHit  bool    `json:"cache_hit"`
	CostUSD   float64 `json:"cost_usd"`
	LatencyMS int     `json:"latency_ms"`
}

// ProviderInputCosts stores input cost per 1M tokens per provider:model
var ProviderInputCosts = map[string]float64{
	"openai:gpt-4o":            2.50,
	"openai:gpt-4o-mini":       0.15,
	"openai:gpt-4-turbo":       10.00,
	"anthropic:claude-3-5-sonnet-20241022": 3.00,
	"anthropic:claude-3-haiku-20240307":    0.25,
	"anthropic:claude-3-opus-20240229":     15.00,
	"bedrock:us.anthropic.claude-sonnet-4-5-20250929-v1:0": 3.00,
	"bedrock:amazon.titan-text-express-v1":                  0.80,
	"gemini:gemini-1.5-flash": 0.075,
	"gemini:gemini-1.5-pro":   3.50,
	"mistral:mistral-small":   0.20,
	"mistral:mistral-large":   2.00,
}
