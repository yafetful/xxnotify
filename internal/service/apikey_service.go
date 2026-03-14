package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	"github.com/yafet/xxnotify/internal/crypto"
	"github.com/yafet/xxnotify/internal/model"
	"github.com/yafet/xxnotify/internal/repository"
)

type APIKeyService struct {
	repo *repository.APIKeyRepo
}

func NewAPIKeyService(repo *repository.APIKeyRepo) *APIKeyService {
	return &APIKeyService{repo: repo}
}

// Create generates a new API key. The raw key is returned only once.
func (s *APIKeyService) Create(ctx context.Context, userID uuid.UUID, name string) (rawKey string, key *model.APIKey, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("generate random bytes: %w", err)
	}

	rawKey = "xxn_" + hex.EncodeToString(raw)
	keyHash := crypto.HashSHA256(rawKey)
	keyPrefix := rawKey[:8]

	if name == "" {
		name = "default"
	}

	key, err = s.repo.Create(ctx, userID, keyHash, keyPrefix, name)
	if err != nil {
		return "", nil, err
	}
	return rawKey, key, nil
}

func (s *APIKeyService) List(ctx context.Context, userID uuid.UUID) ([]model.APIKey, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *APIKeyService) Revoke(ctx context.Context, keyID, userID uuid.UUID) error {
	return s.repo.Deactivate(ctx, keyID, userID)
}

// Rotate revokes the old key and creates a new one.
func (s *APIKeyService) Rotate(ctx context.Context, keyID, userID uuid.UUID, name string) (rawKey string, key *model.APIKey, err error) {
	if err := s.repo.Deactivate(ctx, keyID, userID); err != nil {
		return "", nil, err
	}
	return s.Create(ctx, userID, name)
}

// Authenticate validates an API key and returns the associated key record.
func (s *APIKeyService) Authenticate(ctx context.Context, rawKey string) (*model.APIKey, error) {
	keyHash := crypto.HashSHA256(rawKey)
	key, err := s.repo.GetByHash(ctx, keyHash)
	if err != nil {
		return nil, err
	}
	// Update last_used in background (best effort)
	go func() {
		_ = s.repo.TouchLastUsed(context.Background(), key.ID)
	}()
	return key, nil
}
