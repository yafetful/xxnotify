package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yafet/xxnotify/internal/model"
)

type APIKeyRepo struct {
	db *pgxpool.Pool
}

func NewAPIKeyRepo(db *pgxpool.Pool) *APIKeyRepo {
	return &APIKeyRepo{db: db}
}

func (r *APIKeyRepo) Create(ctx context.Context, userID uuid.UUID, keyHash, keyPrefix, name string) (*model.APIKey, error) {
	k := &model.APIKey{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO api_keys (user_id, key_hash, key_prefix, name)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, key_hash, key_prefix, name, is_active, last_used, created_at`,
		userID, keyHash, keyPrefix, name,
	).Scan(&k.ID, &k.UserID, &k.KeyHash, &k.KeyPrefix, &k.Name, &k.IsActive, &k.LastUsed, &k.CreatedAt)
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *APIKeyRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.APIKey, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, key_prefix, name, is_active, last_used, created_at
		 FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []model.APIKey
	for rows.Next() {
		var k model.APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.KeyPrefix, &k.Name, &k.IsActive, &k.LastUsed, &k.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *APIKeyRepo) GetByHash(ctx context.Context, keyHash string) (*model.APIKey, error) {
	k := &model.APIKey{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, key_hash, key_prefix, name, is_active, last_used, created_at
		 FROM api_keys WHERE key_hash = $1 AND is_active = TRUE`,
		keyHash,
	).Scan(&k.ID, &k.UserID, &k.KeyHash, &k.KeyPrefix, &k.Name, &k.IsActive, &k.LastUsed, &k.CreatedAt)
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *APIKeyRepo) Deactivate(ctx context.Context, id, userID uuid.UUID) error {
	ct, err := r.db.Exec(ctx,
		`UPDATE api_keys SET is_active = FALSE WHERE id = $1 AND user_id = $2`,
		id, userID,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *APIKeyRepo) TouchLastUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE api_keys SET last_used = $1 WHERE id = $2`,
		time.Now(), id,
	)
	return err
}
