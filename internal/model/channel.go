package model

import (
	"time"

	"github.com/google/uuid"
)

type Channel struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	Name            string    `json:"name"`
	Type            string    `json:"type"`
	ConfigEncrypted []byte    `json:"-"`
	IsEnabled       bool      `json:"is_enabled"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
