package model

import (
	"time"

	"github.com/google/uuid"
)

type DeliveryLog struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	ChannelID   uuid.UUID `json:"channel_id"`
	ChannelType string    `json:"channel_type"`
	Message     string    `json:"message"`
	HasMedia    bool      `json:"has_media"`
	Status      string    `json:"status"`
	ErrorMsg    *string   `json:"error_msg,omitempty"`
	DurationMs  *int      `json:"duration_ms,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
