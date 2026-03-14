package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yafet/xxnotify/internal/model"
)

type PendingBindingRepo struct {
	db *pgxpool.Pool
}

func NewPendingBindingRepo(db *pgxpool.Pool) *PendingBindingRepo {
	return &PendingBindingRepo{db: db}
}

func (r *PendingBindingRepo) Create(ctx context.Context, pb *model.PendingBinding) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO pending_bindings (channel_id, user_id, bot_token, code, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		pb.ChannelID, pb.UserID, pb.BotToken, pb.Code, pb.ExpiresAt,
	).Scan(&pb.ID, &pb.CreatedAt)
}

func (r *PendingBindingRepo) GetByCode(ctx context.Context, code string) (*model.PendingBinding, error) {
	pb := &model.PendingBinding{}
	err := r.db.QueryRow(ctx,
		`SELECT id, channel_id, user_id, bot_token, code, expires_at, created_at
		 FROM pending_bindings WHERE code = $1 AND expires_at > $2`,
		code, time.Now(),
	).Scan(&pb.ID, &pb.ChannelID, &pb.UserID, &pb.BotToken, &pb.Code, &pb.ExpiresAt, &pb.CreatedAt)
	if err != nil {
		return nil, err
	}
	return pb, nil
}

func (r *PendingBindingRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM pending_bindings WHERE id = $1`, id)
	return err
}

func (r *PendingBindingRepo) DeleteByChannel(ctx context.Context, channelID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM pending_bindings WHERE channel_id = $1`, channelID)
	return err
}
