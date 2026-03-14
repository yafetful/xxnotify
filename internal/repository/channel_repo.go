package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yafet/xxnotify/internal/model"
)

type ChannelRepo struct {
	db *pgxpool.Pool
}

func NewChannelRepo(db *pgxpool.Pool) *ChannelRepo {
	return &ChannelRepo{db: db}
}

func (r *ChannelRepo) Create(ctx context.Context, ch *model.Channel) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO channels (user_id, name, type, config_encrypted, is_enabled)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		ch.UserID, ch.Name, ch.Type, ch.ConfigEncrypted, ch.IsEnabled,
	).Scan(&ch.ID, &ch.CreatedAt, &ch.UpdatedAt)
}

func (r *ChannelRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Channel, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, type, config_encrypted, is_enabled, created_at, updated_at
		 FROM channels WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []model.Channel
	for rows.Next() {
		var ch model.Channel
		if err := rows.Scan(&ch.ID, &ch.UserID, &ch.Name, &ch.Type, &ch.ConfigEncrypted, &ch.IsEnabled, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *ChannelRepo) GetByID(ctx context.Context, id, userID uuid.UUID) (*model.Channel, error) {
	ch := &model.Channel{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, type, config_encrypted, is_enabled, created_at, updated_at
		 FROM channels WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&ch.ID, &ch.UserID, &ch.Name, &ch.Type, &ch.ConfigEncrypted, &ch.IsEnabled, &ch.CreatedAt, &ch.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return ch, nil
}

func (r *ChannelRepo) GetByName(ctx context.Context, name string, userID uuid.UUID) (*model.Channel, error) {
	ch := &model.Channel{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, type, config_encrypted, is_enabled, created_at, updated_at
		 FROM channels WHERE name = $1 AND user_id = $2`,
		name, userID,
	).Scan(&ch.ID, &ch.UserID, &ch.Name, &ch.Type, &ch.ConfigEncrypted, &ch.IsEnabled, &ch.CreatedAt, &ch.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return ch, nil
}

func (r *ChannelRepo) GetEnabledByUser(ctx context.Context, userID uuid.UUID) ([]model.Channel, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, type, config_encrypted, is_enabled, created_at, updated_at
		 FROM channels WHERE user_id = $1 AND is_enabled = TRUE ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []model.Channel
	for rows.Next() {
		var ch model.Channel
		if err := rows.Scan(&ch.ID, &ch.UserID, &ch.Name, &ch.Type, &ch.ConfigEncrypted, &ch.IsEnabled, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *ChannelRepo) Update(ctx context.Context, ch *model.Channel) error {
	ct, err := r.db.Exec(ctx,
		`UPDATE channels SET name = $1, type = $2, config_encrypted = $3, is_enabled = $4, updated_at = NOW()
		 WHERE id = $5 AND user_id = $6`,
		ch.Name, ch.Type, ch.ConfigEncrypted, ch.IsEnabled, ch.ID, ch.UserID,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ChannelRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	ct, err := r.db.Exec(ctx,
		`DELETE FROM channels WHERE id = $1 AND user_id = $2`,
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
