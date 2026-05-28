package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/axonai/gateway/internal/models"
)

const keyPrefix = "axon_sk_"

type Service struct {
	db *sql.DB
}

func New(db *sql.DB) *Service {
	return &Service{db: db}
}

// CreateKey generates a new API key and stores its hash.
func (s *Service) CreateKey(ctx context.Context, orgName, keyName, plan string) (string, *models.APIKey, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	rawKey := keyPrefix + hex.EncodeToString(raw)
	hash := hashKey(rawKey)
	prefix := rawKey[:len(keyPrefix)+8]

	rpmLimit, dailyLimit := limitsForPlan(plan)

	key := &models.APIKey{
		ID:         newID(),
		KeyHash:    hash,
		KeyPrefix:  prefix,
		OrgName:    orgName,
		KeyName:    keyName,
		Plan:       plan,
		RPMLimit:   rpmLimit,
		DailyLimit: dailyLimit,
		IsActive:   true,
		CreatedAt:  time.Now(),
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO api_keys (id, key_hash, key_prefix, org_name, key_name, plan, rpm_limit, daily_limit, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		key.ID, key.KeyHash, key.KeyPrefix, key.OrgName, key.KeyName,
		key.Plan, key.RPMLimit, key.DailyLimit, key.IsActive, key.CreatedAt,
	)
	if err != nil {
		return "", nil, fmt.Errorf("failed to store API key: %w", err)
	}

	return rawKey, key, nil
}

// ValidateKey checks an incoming key against stored hashes.
func (s *Service) ValidateKey(ctx context.Context, rawKey string) (*models.APIKey, error) {
	if !strings.HasPrefix(rawKey, keyPrefix) {
		return nil, fmt.Errorf("invalid key format")
	}
	hash := hashKey(rawKey)
	row := s.db.QueryRowContext(ctx, `
		SELECT id, key_hash, key_prefix, org_name, key_name, plan, rpm_limit, daily_limit,
		       total_requests, total_cost_usd, is_active, created_at, last_used_at
		FROM api_keys WHERE key_hash = $1`, hash)

	var key models.APIKey
	err := row.Scan(
		&key.ID, &key.KeyHash, &key.KeyPrefix, &key.OrgName, &key.KeyName,
		&key.Plan, &key.RPMLimit, &key.DailyLimit, &key.TotalRequests,
		&key.TotalCostUSD, &key.IsActive, &key.CreatedAt, &key.LastUsedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("API key not found")
	}
	if err != nil {
		return nil, err
	}
	if !key.IsActive {
		return nil, fmt.Errorf("API key is disabled")
	}
	return &key, nil
}

// RecordUsage updates usage counters after a successful request.
func (s *Service) RecordUsage(ctx context.Context, keyID string, tokens int, costUSD float64) error {
	now := time.Now()
	_, err := s.db.ExecContext(ctx, `
		UPDATE api_keys
		SET total_requests = total_requests + 1,
		    total_cost_usd = total_cost_usd + $1,
		    last_used_at   = $2
		WHERE id = $3`, costUSD, now, keyID)
	return err
}

func hashKey(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func limitsForPlan(plan string) (rpm, daily int) {
	switch strings.ToLower(plan) {
	case "starter":
		return 60, 1000
	case "business":
		return 300, 10000
	case "enterprise":
		return 1000, 100000
	default:
		return 30, 500
	}
}
