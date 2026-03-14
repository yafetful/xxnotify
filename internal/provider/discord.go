package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type DiscordProvider struct{}

func NewDiscordProvider() *DiscordProvider { return &DiscordProvider{} }

func (p *DiscordProvider) Type() string { return "discord" }

func (p *DiscordProvider) ValidateConfig(config map[string]interface{}) error {
	url, ok := config["webhook_url"].(string)
	if !ok || url == "" {
		return fmt.Errorf("webhook_url is required")
	}
	return nil
}

func (p *DiscordProvider) Send(ctx context.Context, config map[string]interface{}, msg Message) SendResult {
	start := time.Now()

	webhookURL := config["webhook_url"].(string)

	var err error
	if msg.Media != nil {
		err = p.sendWithMedia(ctx, webhookURL, msg)
	} else {
		err = p.sendText(ctx, webhookURL, msg)
	}

	duration := time.Since(start).Milliseconds()
	if err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: duration}
	}
	return SendResult{Success: true, DurationMs: duration}
}

func (p *DiscordProvider) sendText(ctx context.Context, webhookURL string, msg Message) error {
	content := msg.Content
	if msg.Title != "" {
		content = fmt.Sprintf("**%s**\n\n%s", msg.Title, content)
	}

	// Truncate to Discord's 2000 char limit
	if len(content) > 2000 {
		content = content[:1997] + "..."
	}

	payload := map[string]string{"content": content}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	return doDiscordRequest(req)
}

func (p *DiscordProvider) sendWithMedia(ctx context.Context, webhookURL string, msg Message) error {
	content := msg.Content
	if msg.Title != "" {
		content = fmt.Sprintf("**%s**\n\n%s", msg.Title, content)
	}
	if len(content) > 2000 {
		content = content[:1997] + "..."
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	// payload_json field
	payloadJSON, _ := json.Marshal(map[string]string{"content": content})
	w.WriteField("payload_json", string(payloadJSON))

	// file attachment
	fw, err := w.CreateFormFile("files[0]", msg.Media.Filename)
	if err != nil {
		return err
	}
	if _, err := io.Copy(fw, msg.Media.Reader); err != nil {
		return err
	}
	w.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	return doDiscordRequest(req)
}

func doDiscordRequest(req *http.Request) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Discord returns 204 No Content on success for webhooks
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("discord API error (status %d): %s", resp.StatusCode, string(body))
}
