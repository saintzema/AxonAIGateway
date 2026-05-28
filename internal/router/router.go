package router

import (
	"fmt"
	"strings"

	"github.com/axonai/gateway/internal/models"
	"github.com/axonai/gateway/internal/proxy"
)

type Strategy string

const (
	StrategyCost       Strategy = "cost"
	StrategyLatency    Strategy = "latency"
	StrategyQuality    Strategy = "quality"
	StrategyRoundRobin Strategy = "round_robin"
	StrategyFallback   Strategy = "fallback"
)

// CostIndex ranks providers from cheapest to most expensive for a given request.
// Lower index = cheaper.
var costRanking = []string{"gemini", "mistral", "bedrock", "openai", "anthropic"}
var qualityRanking = []string{"anthropic", "openai", "bedrock", "gemini", "mistral"}
var latencyRanking = []string{"openai", "gemini", "mistral", "bedrock", "anthropic"}

type Router struct {
	manager    *proxy.Manager
	rrIndex    int
}

func New(manager *proxy.Manager) *Router {
	return &Router{manager: manager}
}

// Route selects the best provider based on strategy and request headers.
func (r *Router) Route(req *models.ChatCompletionRequest, preferredProvider, strategy string) (proxy.Provider, string, error) {
	available := r.manager.Available()
	if len(available) == 0 {
		return nil, "", fmt.Errorf("no AI providers available — configure at least one provider API key")
	}

	// Explicit provider override via x-provider header
	if preferredProvider != "" {
		p, ok := r.manager.Get(preferredProvider)
		if ok && p.Available() {
			return p, preferredProvider, nil
		}
	}

	// Strategy-based routing
	strat := Strategy(strings.ToLower(strategy))
	if strat == "" {
		strat = StrategyCost
	}

	ranking := r.rankingForStrategy(strat)
	for _, name := range ranking {
		p, ok := r.manager.Get(name)
		if ok && p.Available() {
			return p, name, nil
		}
	}

	// Fallback: first available
	p, ok := r.manager.Get(available[0])
	if !ok {
		return nil, "", fmt.Errorf("routing failed: no suitable provider found")
	}
	return p, available[0], nil
}

func (r *Router) rankingForStrategy(s Strategy) []string {
	switch s {
	case StrategyQuality:
		return qualityRanking
	case StrategyLatency:
		return latencyRanking
	case StrategyFallback, StrategyCost:
		fallthrough
	default:
		return costRanking
	}
}

// NormalizeModel maps user-supplied model shortcuts to canonical provider model IDs.
func NormalizeModel(provider, model string) string {
	shortcuts := map[string]map[string]string{
		"openai": {
			"gpt4o":     "gpt-4o",
			"gpt4":      "gpt-4-turbo",
			"gpt4mini":  "gpt-4o-mini",
			"fast":      "gpt-4o-mini",
			"smart":     "gpt-4o",
		},
		"anthropic": {
			"sonnet":  "claude-3-5-sonnet-20241022",
			"haiku":   "claude-3-haiku-20240307",
			"opus":    "claude-3-opus-20240229",
			"fast":    "claude-3-haiku-20240307",
			"smart":   "claude-3-5-sonnet-20241022",
		},
		"bedrock": {
			"sonnet":  "us.anthropic.claude-sonnet-4-5-20250929-v1:0",
			"fast":    "amazon.titan-text-express-v1",
		},
		"gemini": {
			"flash":  "gemini-1.5-flash",
			"pro":    "gemini-1.5-pro",
			"fast":   "gemini-1.5-flash",
			"smart":  "gemini-1.5-pro",
		},
	}

	if providerMap, ok := shortcuts[strings.ToLower(provider)]; ok {
		if canonical, ok := providerMap[strings.ToLower(model)]; ok {
			return canonical
		}
	}
	return model
}
