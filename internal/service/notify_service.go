package service

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/yafet/xxnotify/internal/model"
	"github.com/yafet/xxnotify/internal/provider"
	"github.com/yafet/xxnotify/internal/repository"
)

type NotifyRequest struct {
	Title    string
	Message  string
	Priority string
	Channels []string // channel names; empty = all enabled
	Media    *provider.Media
}

type NotifyResult struct {
	Channel string `json:"channel"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"`
}

type NotifyService struct {
	channelRepo *repository.ChannelRepo
	logRepo     *repository.DeliveryLogRepo
	channelSvc  *ChannelService
	registry    *provider.Registry
}

func NewNotifyService(
	channelRepo *repository.ChannelRepo,
	logRepo *repository.DeliveryLogRepo,
	channelSvc *ChannelService,
	registry *provider.Registry,
) *NotifyService {
	return &NotifyService{
		channelRepo: channelRepo,
		logRepo:     logRepo,
		channelSvc:  channelSvc,
		registry:    registry,
	}
}

func (s *NotifyService) Send(ctx context.Context, userID uuid.UUID, req NotifyRequest) ([]NotifyResult, error) {
	channels, err := s.resolveChannels(ctx, userID, req.Channels)
	if err != nil {
		return nil, err
	}

	if len(channels) == 0 {
		return []NotifyResult{}, nil
	}

	// Read media into memory so multiple providers can consume it
	var mediaData []byte
	if req.Media != nil && req.Media.Reader != nil {
		mediaData, err = io.ReadAll(req.Media.Reader)
		if err != nil {
			return nil, err
		}
	}

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results []NotifyResult
	)

	for _, ch := range channels {
		wg.Add(1)
		go func(ch model.Channel) {
			defer wg.Done()
			result := s.sendToChannel(ctx, userID, ch, req, mediaData)
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(ch)
	}

	wg.Wait()
	return results, nil
}

func (s *NotifyService) sendToChannel(ctx context.Context, userID uuid.UUID, ch model.Channel, req NotifyRequest, mediaData []byte) NotifyResult {
	result := NotifyResult{
		Channel: ch.Name,
		Type:    ch.Type,
	}

	p, ok := s.registry.Get(ch.Type)
	if !ok {
		result.Status = "failed"
		result.Error = "unsupported channel type"
		s.recordLog(ctx, userID, ch, req, result)
		return result
	}

	config, err := s.channelSvc.DecryptConfig(&ch)
	if err != nil {
		result.Status = "failed"
		result.Error = "failed to decrypt channel config"
		slog.Error("decrypt channel config", "channel_id", ch.ID, "error", err)
		s.recordLog(ctx, userID, ch, req, result)
		return result
	}

	msg := provider.Message{
		Title:    req.Title,
		Content:  req.Message,
		Priority: req.Priority,
	}

	if req.Media != nil && len(mediaData) > 0 {
		msg.Media = &provider.Media{
			Filename:    req.Media.Filename,
			ContentType: req.Media.ContentType,
			Reader:      bytes.NewReader(mediaData),
			Size:        int64(len(mediaData)),
		}
	}

	sendResult := p.Send(ctx, config, msg)
	if sendResult.Success {
		result.Status = "success"
	} else {
		result.Status = "failed"
		result.Error = sendResult.Error
	}

	s.recordLog(ctx, userID, ch, req, result)
	return result
}

func (s *NotifyService) recordLog(ctx context.Context, userID uuid.UUID, ch model.Channel, req NotifyRequest, result NotifyResult) {
	log := &model.DeliveryLog{
		UserID:      userID,
		ChannelID:   ch.ID,
		ChannelType: ch.Type,
		Message:     req.Message,
		HasMedia:    req.Media != nil,
		Status:      result.Status,
	}
	if result.Error != "" {
		log.ErrorMsg = &result.Error
	}
	if err := s.logRepo.Create(ctx, log); err != nil {
		slog.Error("record delivery log", "error", err)
	}
}

func (s *NotifyService) resolveChannels(ctx context.Context, userID uuid.UUID, channelNames []string) ([]model.Channel, error) {
	if len(channelNames) == 0 {
		return s.channelRepo.GetEnabledByUser(ctx, userID)
	}

	var channels []model.Channel
	for _, name := range channelNames {
		ch, err := s.channelRepo.GetByName(ctx, name, userID)
		if err != nil {
			continue // skip channels that don't exist
		}
		if ch.IsEnabled {
			channels = append(channels, *ch)
		}
	}
	return channels, nil
}
