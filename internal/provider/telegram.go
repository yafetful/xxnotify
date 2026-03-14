package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type TelegramProvider struct{}

func NewTelegramProvider() *TelegramProvider { return &TelegramProvider{} }

func (p *TelegramProvider) Type() string { return "telegram" }

func (p *TelegramProvider) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["bot_token"].(string); !ok {
		return fmt.Errorf("bot_token is required")
	}
	if _, ok := config["chat_id"].(string); !ok {
		// chat_id can also be a number from JSON
		if _, ok := config["chat_id"].(float64); !ok {
			return fmt.Errorf("chat_id is required")
		}
	}
	return nil
}

func (p *TelegramProvider) Send(ctx context.Context, config map[string]interface{}, msg Message) SendResult {
	start := time.Now()

	botToken := config["bot_token"].(string)
	chatID := fmt.Sprintf("%v", config["chat_id"])

	var err error
	if msg.Media != nil {
		err = p.sendWithMedia(ctx, botToken, chatID, msg)
	} else {
		err = p.sendText(ctx, botToken, chatID, msg)
	}

	duration := time.Since(start).Milliseconds()
	if err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: duration}
	}
	return SendResult{Success: true, DurationMs: duration}
}

func (p *TelegramProvider) sendText(ctx context.Context, botToken, chatID string, msg Message) error {
	text := msg.Content
	if msg.Title != "" {
		text = fmt.Sprintf("*%s*\n\n%s", escapeMarkdown(msg.Title), text)
	}

	payload := map[string]interface{}{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}
	body, _ := json.Marshal(payload)

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	return doTelegramRequest(req)
}

func (p *TelegramProvider) sendWithMedia(ctx context.Context, botToken, chatID string, msg Message) error {
	isImage := strings.HasPrefix(msg.Media.ContentType, "image/")

	var endpoint string
	var fileField string
	if isImage {
		endpoint = "sendPhoto"
		fileField = "photo"
	} else {
		endpoint = "sendDocument"
		fileField = "document"
	}

	caption := msg.Content
	if msg.Title != "" {
		caption = fmt.Sprintf("*%s*\n\n%s", escapeMarkdown(msg.Title), caption)
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	w.WriteField("chat_id", chatID)
	if caption != "" {
		w.WriteField("caption", caption)
		w.WriteField("parse_mode", "Markdown")
	}

	fw, err := w.CreateFormFile(fileField, msg.Media.Filename)
	if err != nil {
		return err
	}
	if _, err := io.Copy(fw, msg.Media.Reader); err != nil {
		return err
	}
	w.Close()

	url := fmt.Sprintf("https://api.telegram.org/bot%s/%s", botToken, endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	return doTelegramRequest(req)
}

func doTelegramRequest(req *http.Request) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error (status %d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func escapeMarkdown(s string) string {
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"`", "\\`",
	)
	return replacer.Replace(s)
}
