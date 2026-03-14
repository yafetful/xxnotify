package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yafet/xxnotify/internal/crypto"
	"github.com/yafet/xxnotify/internal/model"
	"github.com/yafet/xxnotify/internal/provider"
	"github.com/yafet/xxnotify/internal/repository"
)

var (
	ErrUnsupportedChannel = errors.New("unsupported channel type")
	ErrChannelPending     = errors.New("channel is pending binding")
)

type ChannelService struct {
	repo       *repository.ChannelRepo
	bindRepo   *repository.PendingBindingRepo
	registry   *provider.Registry
	encKey     []byte
}

func NewChannelService(repo *repository.ChannelRepo, bindRepo *repository.PendingBindingRepo, registry *provider.Registry, encKey []byte) *ChannelService {
	return &ChannelService{repo: repo, bindRepo: bindRepo, registry: registry, encKey: encKey}
}

// CreateTelegramChannel creates a Telegram channel with pending binding.
// Returns the channel and a verification code for the user to send to the bot.
func (s *ChannelService) CreateTelegramChannel(ctx context.Context, userID uuid.UUID, name, botToken string) (*model.Channel, string, error) {
	// Store channel with bot_token only, no chat_id yet, disabled until bound
	config := map[string]interface{}{
		"bot_token": botToken,
		"chat_id":   "", // will be filled after binding
	}
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, "", err
	}
	encrypted, err := crypto.Encrypt(configJSON, s.encKey)
	if err != nil {
		return nil, "", fmt.Errorf("encrypt config: %w", err)
	}

	ch := &model.Channel{
		UserID:          userID,
		Name:            name,
		Type:            "telegram",
		ConfigEncrypted: encrypted,
		IsEnabled:       false, // disabled until binding completes
	}
	if err := s.repo.Create(ctx, ch); err != nil {
		return nil, "", err
	}

	// Generate verification code
	code, err := generateCode()
	if err != nil {
		return nil, "", err
	}

	pb := &model.PendingBinding{
		ChannelID: ch.ID,
		UserID:    userID,
		BotToken:  botToken,
		Code:      code,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := s.bindRepo.Create(ctx, pb); err != nil {
		return nil, "", err
	}

	return ch, code, nil
}

// CompleteTelegramBinding is called when the user sends the code to the bot.
// It updates the channel config with the chat_id and enables the channel.
func (s *ChannelService) CompleteTelegramBinding(ctx context.Context, code string, chatID int64) (*model.PendingBinding, error) {
	pb, err := s.bindRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	// Update channel config with the chat_id
	ch, err := s.repo.GetByID(ctx, pb.ChannelID, pb.UserID)
	if err != nil {
		return nil, err
	}

	config, err := s.DecryptConfig(ch)
	if err != nil {
		return nil, err
	}

	config["chat_id"] = fmt.Sprintf("%d", chatID)

	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	encrypted, err := crypto.Encrypt(configJSON, s.encKey)
	if err != nil {
		return nil, err
	}

	ch.ConfigEncrypted = encrypted
	ch.IsEnabled = true
	if err := s.repo.Update(ctx, ch); err != nil {
		return nil, err
	}

	// Clean up pending binding
	_ = s.bindRepo.Delete(ctx, pb.ID)

	return pb, nil
}

func (s *ChannelService) Create(ctx context.Context, userID uuid.UUID, name, chType string, config map[string]interface{}) (*model.Channel, error) {
	p, ok := s.registry.Get(chType)
	if !ok {
		return nil, ErrUnsupportedChannel
	}
	if err := p.ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	encrypted, err := crypto.Encrypt(configJSON, s.encKey)
	if err != nil {
		return nil, fmt.Errorf("encrypt config: %w", err)
	}

	ch := &model.Channel{
		UserID:          userID,
		Name:            name,
		Type:            chType,
		ConfigEncrypted: encrypted,
		IsEnabled:       true,
	}
	if err := s.repo.Create(ctx, ch); err != nil {
		return nil, err
	}
	return ch, nil
}

func (s *ChannelService) List(ctx context.Context, userID uuid.UUID) ([]model.Channel, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *ChannelService) Get(ctx context.Context, id, userID uuid.UUID) (*model.Channel, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *ChannelService) Update(ctx context.Context, id, userID uuid.UUID, name, chType string, config map[string]interface{}, isEnabled bool) error {
	if chType != "" {
		p, ok := s.registry.Get(chType)
		if !ok {
			return ErrUnsupportedChannel
		}
		if err := p.ValidateConfig(config); err != nil {
			return fmt.Errorf("invalid config: %w", err)
		}
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}
	encrypted, err := crypto.Encrypt(configJSON, s.encKey)
	if err != nil {
		return fmt.Errorf("encrypt config: %w", err)
	}

	ch := &model.Channel{
		ID:              id,
		UserID:          userID,
		Name:            name,
		Type:            chType,
		ConfigEncrypted: encrypted,
		IsEnabled:       isEnabled,
	}
	return s.repo.Update(ctx, ch)
}

func (s *ChannelService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	_ = s.bindRepo.DeleteByChannel(ctx, id)
	return s.repo.Delete(ctx, id, userID)
}

func (s *ChannelService) DecryptConfig(ch *model.Channel) (map[string]interface{}, error) {
	plaintext, err := crypto.Decrypt(ch.ConfigEncrypted, s.encKey)
	if err != nil {
		return nil, err
	}
	var config map[string]interface{}
	if err := json.Unmarshal(plaintext, &config); err != nil {
		return nil, err
	}
	return config, nil
}

func generateCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "xxn-" + hex.EncodeToString(b), nil
}
