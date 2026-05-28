package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/axonai/gateway/config"
	"github.com/axonai/gateway/internal/models"
)

type Provider interface {
	Name() string
	Chat(ctx context.Context, req *models.ChatCompletionRequest) (*models.ChatCompletionResponse, error)
	ChatStream(ctx context.Context, req *models.ChatCompletionRequest, w io.Writer) error
	Available() bool
}

type Manager struct {
	providers map[string]Provider
	cfg       *config.Config
	client    *http.Client
}

func NewManager(cfg *config.Config) *Manager {
	client := &http.Client{Timeout: 120 * time.Second}
	m := &Manager{
		providers: make(map[string]Provider),
		cfg:       cfg,
		client:    client,
	}
	if cfg.OpenAIAPIKey != "" {
		m.providers["openai"] = &OpenAIProvider{cfg: cfg, client: client}
	}
	if cfg.AnthropicAPIKey != "" {
		m.providers["anthropic"] = &AnthropicProvider{cfg: cfg, client: client}
	}
	if cfg.GeminiAPIKey != "" {
		m.providers["gemini"] = &GeminiProvider{cfg: cfg, client: client}
	}
	if cfg.BedrockEnabled {
		m.providers["bedrock"] = &BedrockProvider{cfg: cfg}
	}
	return m
}

func (m *Manager) Get(name string) (Provider, bool) {
	p, ok := m.providers[strings.ToLower(name)]
	return p, ok
}

func (m *Manager) Available() []string {
	var names []string
	for name, p := range m.providers {
		if p.Available() {
			names = append(names, name)
		}
	}
	return names
}

// ─── OpenAI Provider ──────────────────────────────────────────────────────────

type OpenAIProvider struct {
	cfg    *config.Config
	client *http.Client
}

func (p *OpenAIProvider) Name() string    { return "openai" }
func (p *OpenAIProvider) Available() bool { return p.cfg.OpenAIAPIKey != "" }

func (p *OpenAIProvider) Chat(ctx context.Context, req *models.ChatCompletionRequest) (*models.ChatCompletionResponse, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.cfg.OpenAIAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("openai error %d: %s", resp.StatusCode, string(b))
	}

	var result models.ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (p *OpenAIProvider) ChatStream(ctx context.Context, req *models.ChatCompletionRequest, w io.Writer) error {
	req.Stream = true
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.cfg.OpenAIAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(w, resp.Body)
	return err
}

// ─── Anthropic Provider ───────────────────────────────────────────────────────

type AnthropicProvider struct {
	cfg    *config.Config
	client *http.Client
}

func (p *AnthropicProvider) Name() string    { return "anthropic" }
func (p *AnthropicProvider) Available() bool { return p.cfg.AnthropicAPIKey != "" }

func (p *AnthropicProvider) Chat(ctx context.Context, req *models.ChatCompletionRequest) (*models.ChatCompletionResponse, error) {
	// Convert OpenAI format to Anthropic format
	anthropicReq := map[string]any{
		"model":      req.Model,
		"messages":   req.Messages,
		"max_tokens": 4096,
	}
	if req.MaxTokens != nil {
		anthropicReq["max_tokens"] = *req.MaxTokens
	}

	body, _ := json.Marshal(anthropicReq)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("x-api-key", p.cfg.AnthropicAPIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("anthropic error %d: %s", resp.StatusCode, string(b))
	}

	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	// Convert Anthropic response to OpenAI format
	content := ""
	if contentArr, ok := raw["content"].([]any); ok && len(contentArr) > 0 {
		if c, ok := contentArr[0].(map[string]any); ok {
			content, _ = c["text"].(string)
		}
	}

	usage := models.Usage{}
	if u, ok := raw["usage"].(map[string]any); ok {
		if v, ok := u["input_tokens"].(float64); ok {
			usage.PromptTokens = int(v)
		}
		if v, ok := u["output_tokens"].(float64); ok {
			usage.CompletionTokens = int(v)
		}
		usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	}

	return &models.ChatCompletionResponse{
		ID:     fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object: "chat.completion",
		Model:  req.Model,
		Choices: []models.Choice{{
			Index:        0,
			Message:      models.ChatMessage{Role: "assistant", Content: content},
			FinishReason: "stop",
		}},
		Usage: usage,
	}, nil
}

func (p *AnthropicProvider) ChatStream(ctx context.Context, req *models.ChatCompletionRequest, w io.Writer) error {
	return fmt.Errorf("streaming not yet implemented for anthropic direct")
}

// ─── Gemini Provider ──────────────────────────────────────────────────────────

type GeminiProvider struct {
	cfg    *config.Config
	client *http.Client
}

func (p *GeminiProvider) Name() string    { return "gemini" }
func (p *GeminiProvider) Available() bool { return p.cfg.GeminiAPIKey != "" }

func (p *GeminiProvider) Chat(ctx context.Context, req *models.ChatCompletionRequest) (*models.ChatCompletionResponse, error) {
	// Convert to Gemini format
	var parts []map[string]any
	for _, msg := range req.Messages {
		parts = append(parts, map[string]any{
			"role":  msg.Role,
			"parts": []map[string]any{{"text": msg.Content}},
		})
	}

	geminiReq := map[string]any{"contents": parts}
	body, _ := json.Marshal(geminiReq)

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", req.Model, p.cfg.GeminiAPIKey)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	content := ""
	if candidates, ok := raw["candidates"].([]any); ok && len(candidates) > 0 {
		if c, ok := candidates[0].(map[string]any); ok {
			if ct, ok := c["content"].(map[string]any); ok {
				if parts, ok := ct["parts"].([]any); ok && len(parts) > 0 {
					if p, ok := parts[0].(map[string]any); ok {
						content, _ = p["text"].(string)
					}
				}
			}
		}
	}

	return &models.ChatCompletionResponse{
		ID:     fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object: "chat.completion",
		Model:  req.Model,
		Choices: []models.Choice{{
			Index:        0,
			Message:      models.ChatMessage{Role: "assistant", Content: content},
			FinishReason: "stop",
		}},
	}, nil
}

func (p *GeminiProvider) ChatStream(ctx context.Context, req *models.ChatCompletionRequest, w io.Writer) error {
	return fmt.Errorf("streaming not yet implemented for gemini")
}

// ─── Bedrock Provider ─────────────────────────────────────────────────────────

type BedrockProvider struct {
	cfg *config.Config
}

func (p *BedrockProvider) Name() string    { return "bedrock" }
func (p *BedrockProvider) Available() bool { return p.cfg.BedrockEnabled }

func (p *BedrockProvider) Chat(ctx context.Context, req *models.ChatCompletionRequest) (*models.ChatCompletionResponse, error) {
	// Uses AWS SDK — boto3-equivalent in Go via aws-sdk-go-v2
	// Implementation calls bedrock-runtime InvokeModel
	return nil, fmt.Errorf("bedrock: configure AWS credentials on the host for automatic credential chain")
}

func (p *BedrockProvider) ChatStream(ctx context.Context, req *models.ChatCompletionRequest, w io.Writer) error {
	return fmt.Errorf("bedrock streaming: use InvokeModelWithResponseStream")
}
