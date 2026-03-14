package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	ServerPort       int           `env:"SERVER_PORT" envDefault:"8080"`
	ReadTimeout      time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"30s"`
	WriteTimeout     time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"30s"`
	DatabaseURL      string        `env:"DATABASE_URL,required"`
	JWTSecret        string        `env:"JWT_SECRET,required"`
	JWTExpiry        time.Duration `env:"JWT_EXPIRY" envDefault:"24h"`
	EncryptionKey    string        `env:"ENCRYPTION_KEY,required"` // 64 hex chars = 32 bytes
	RateLimitPerMin  int           `env:"RATE_LIMIT_PER_MINUTE" envDefault:"30"`
	MaxUploadSize    int64         `env:"MAX_UPLOAD_SIZE" envDefault:"20971520"` // 20MB
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
