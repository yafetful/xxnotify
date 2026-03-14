package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type SlackProvider struct{}

func NewSlackProvider() *SlackProvider { return &SlackProvider{} }

func (p *SlackProvider) Type() string { return "slack" }

func (p *SlackProvider) ValidateConfig(config map[string]interface{}) error {
	url, ok := config["webhook_url"].(string)
	if !ok || url == "" {
		return fmt.Errorf("webhook_url is required")
	}
	return nil
}

func (p *SlackProvider) Send(ctx context.Context, config map[string]interface{}, msg Message) SendResult {
	start := time.Now()

	webhookURL := config["webhook_url"].(string)

	text := msg.Content
	if msg.Title != "" {
		text = fmt.Sprintf("*%s*\n\n%s", msg.Title, text)
	}

	// Slack webhooks don't support file uploads.
	if msg.Media != nil {
		text += fmt.Sprintf("\n\n_[Attachment: %s — file delivery is not supported via Slack webhook]_", msg.Media.Filename)
	}

	payload := map[string]string{"text": text}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		duration := time.Since(start).Milliseconds()
		return SendResult{Success: false, Error: err.Error(), DurationMs: duration}
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	duration := time.Since(start).Milliseconds()
	if err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: duration}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return SendResult{Success: false, Error: fmt.Sprintf("slack error (status %d): %s", resp.StatusCode, string(respBody)), DurationMs: duration}
	}

	return SendResult{Success: true, DurationMs: duration}
}
