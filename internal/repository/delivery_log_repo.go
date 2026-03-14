package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yafet/xxnotify/internal/model"
)

type DeliveryLogRepo struct {
	db *pgxpool.Pool
}

func NewDeliveryLogRepo(db *pgxpool.Pool) *DeliveryLogRepo {
	return &DeliveryLogRepo{db: db}
}

func (r *DeliveryLogRepo) Create(ctx context.Context, log *model.DeliveryLog) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO delivery_logs (user_id, channel_id, channel_type, message, has_media, status, error_msg, duration_ms)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, created_at`,
		log.UserID, log.ChannelID, log.ChannelType, log.Message, log.HasMedia, log.Status, log.ErrorMsg, log.DurationMs,
	).Scan(&log.ID, &log.CreatedAt)
}

func (r *DeliveryLogRepo) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]model.DeliveryLog, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, channel_id, channel_type, message, has_media, status, error_msg, duration_ms, created_at
		 FROM delivery_logs WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.DeliveryLog
	for rows.Next() {
		var l model.DeliveryLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.ChannelID, &l.ChannelType, &l.Message, &l.HasMedia, &l.Status, &l.ErrorMsg, &l.DurationMs, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
