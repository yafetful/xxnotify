package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/yafet/xxnotify/internal/config"
	"github.com/yafet/xxnotify/internal/crypto"
	"github.com/yafet/xxnotify/internal/handler"
	"github.com/yafet/xxnotify/internal/middleware"
	"github.com/yafet/xxnotify/internal/provider"
	"github.com/yafet/xxnotify/internal/repository"
	"github.com/yafet/xxnotify/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	encKey, err := crypto.ParseHexKey(cfg.EncryptionKey)
	if err != nil {
		slog.Error("parse encryption key", "error", err)
		os.Exit(1)
	}

	// Database
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	apikeyRepo := repository.NewAPIKeyRepo(pool)
	channelRepo := repository.NewChannelRepo(pool)
	logRepo := repository.NewDeliveryLogRepo(pool)
	bindRepo := repository.NewPendingBindingRepo(pool)

	// Provider registry
	registry := provider.NewRegistry()
	registry.Register(provider.NewTelegramProvider())
	registry.Register(provider.NewSlackProvider())
	registry.Register(provider.NewDiscordProvider())
	registry.Register(provider.NewEmailProvider())

	// Services
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	apikeySvc := service.NewAPIKeyService(apikeyRepo)
	channelSvc := service.NewChannelService(channelRepo, bindRepo, registry, encKey)
	notifySvc := service.NewNotifyService(channelRepo, logRepo, channelSvc, registry)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	apikeyHandler := handler.NewAPIKeyHandler(apikeySvc)
	channelHandler := handler.NewChannelHandler(channelSvc)
	notifyHandler := handler.NewNotifyHandler(notifySvc, logRepo)

	// Middleware
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitPerMin)

	// Echo
	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(echomw.Logger())
	e.Use(echomw.BodyLimit(fmt.Sprintf("%dM", cfg.MaxUploadSize/(1024*1024))))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	api := e.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	// JWT-protected routes (management)
	mgmt := api.Group("")
	mgmt.Use(middleware.JWTAuth(authSvc))

	mgmt.POST("/keys", apikeyHandler.Create)
	mgmt.GET("/keys", apikeyHandler.List)
	mgmt.DELETE("/keys/:id", apikeyHandler.Revoke)
	mgmt.POST("/keys/:id/rotate", apikeyHandler.Rotate)

	mgmt.POST("/channels", channelHandler.Create)
	mgmt.GET("/channels", channelHandler.List)
	mgmt.GET("/channels/:id", channelHandler.Get)
	mgmt.PUT("/channels/:id", channelHandler.Update)
	mgmt.DELETE("/channels/:id", channelHandler.Delete)

	// Telegram webhook (public, called by Telegram servers)
	tgWebhookHandler := handler.NewTelegramWebhookHandler(channelSvc)
	e.POST("/webhook/telegram", tgWebhookHandler.Handle)

	// API Key-protected routes (notification)
	notify := api.Group("/notify")
	notify.Use(middleware.APIKeyAuth(apikeySvc))
	notify.Use(rateLimiter.Middleware())

	notify.POST("", notifyHandler.Send)
	notify.GET("/logs", notifyHandler.Logs)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.ServerPort)
	slog.Info("starting server", "addr", addr)
	if err := e.Start(addr); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
