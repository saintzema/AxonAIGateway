package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Server
	Port     string
	Env      string
	LogLevel string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Auth
	MasterKey string

	// Providers
	OpenAIAPIKey    string
	AnthropicAPIKey string
	GeminiAPIKey    string
	MistralAPIKey   string

	// AWS Bedrock
	AWSRegion          string
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	BedrockEnabled     bool

	// Cache
	SemanticCacheEnabled    bool
	SemanticCacheTTLSeconds int
	SemanticSimilarityScore float64

	// Rate limiting
	RateLimitEnabled bool
	RateLimitRPM     int

	// FinOps
	CostTrackingEnabled bool
}

func Load() *Config {
	return &Config{
		Port:     getEnv("PORT", "8080"),
		Env:      getEnv("AXON_ENV", "production"),
		LogLevel: getEnv("LOG_LEVEL", "info"),

		DatabaseURL: getEnv("DATABASE_URL", ""),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),
		MasterKey:   getEnv("AXON_MASTER_KEY", ""),

		OpenAIAPIKey:    getEnv("AXON_OPENAI_API_KEY", ""),
		AnthropicAPIKey: getEnv("AXON_ANTHROPIC_API_KEY", ""),
		GeminiAPIKey:    getEnv("AXON_GEMINI_API_KEY", ""),
		MistralAPIKey:   getEnv("AXON_MISTRAL_API_KEY", ""),

		AWSRegion:          getEnv("AWS_REGION", "us-east-1"),
		AWSAccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		BedrockEnabled:     getEnvBool("AXON_BEDROCK_ENABLED", true),

		SemanticCacheEnabled:    getEnvBool("AXON_CACHE_ENABLED", true),
		SemanticCacheTTLSeconds: getEnvInt("AXON_CACHE_TTL_SECONDS", 3600),
		SemanticSimilarityScore: getEnvFloat("AXON_CACHE_SIMILARITY", 0.92),

		RateLimitEnabled: getEnvBool("AXON_RATE_LIMIT_ENABLED", true),
		RateLimitRPM:     getEnvInt("AXON_RATE_LIMIT_RPM", 1000),

		CostTrackingEnabled: getEnvBool("AXON_COST_TRACKING_ENABLED", true),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func getEnvFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}
