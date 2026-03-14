package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/wneessen/go-mail"
)

type EmailProvider struct{}

func NewEmailProvider() *EmailProvider { return &EmailProvider{} }

func (p *EmailProvider) Type() string { return "email" }

func (p *EmailProvider) ValidateConfig(config map[string]interface{}) error {
	required := []string{"smtp_host", "username", "password", "from"}
	for _, key := range required {
		if v, ok := config[key].(string); !ok || v == "" {
			return fmt.Errorf("%s is required", key)
		}
	}
	if _, ok := config["smtp_port"]; !ok {
		return fmt.Errorf("smtp_port is required")
	}
	to, ok := config["to"]
	if !ok {
		return fmt.Errorf("to is required")
	}
	switch v := to.(type) {
	case []interface{}:
		if len(v) == 0 {
			return fmt.Errorf("to must have at least one recipient")
		}
	case string:
		if v == "" {
			return fmt.Errorf("to must have at least one recipient")
		}
	default:
		return fmt.Errorf("to must be a string or array of strings")
	}
	return nil
}

func (p *EmailProvider) Send(ctx context.Context, config map[string]interface{}, msg Message) SendResult {
	start := time.Now()

	smtpHost := config["smtp_host"].(string)
	smtpPort := int(config["smtp_port"].(float64))
	username := config["username"].(string)
	password := config["password"].(string)
	from := config["from"].(string)
	recipients := parseRecipients(config["to"])

	subject := msg.Title
	if subject == "" {
		subject = "Notification from xxnotify"
	}

	m := mail.NewMsg()
	if err := m.From(from); err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}
	if err := m.To(recipients...); err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}
	m.Subject(subject)
	m.SetBodyString(mail.TypeTextPlain, msg.Content)

	if msg.Media != nil {
		m.AttachReader(msg.Media.Filename, msg.Media.Reader)
	}

	c, err := mail.NewClient(smtpHost,
		mail.WithPort(smtpPort),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(username),
		mail.WithPassword(password),
		mail.WithTLSPortPolicy(mail.TLSOpportunistic),
	)
	if err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}

	if err := c.DialAndSendWithContext(ctx, m); err != nil {
		return SendResult{Success: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}

	return SendResult{Success: true, DurationMs: time.Since(start).Milliseconds()}
}

func parseRecipients(to interface{}) []string {
	switch v := to.(type) {
	case []interface{}:
		var recipients []string
		for _, r := range v {
			if s, ok := r.(string); ok {
				recipients = append(recipients, s)
			}
		}
		return recipients
	case string:
		return []string{v}
	default:
		return nil
	}
}
