package provider

import (
	"context"
	"io"
)

// Message is the unified message structure passed to providers.
type Message struct {
	Title    string
	Content  string
	Priority string // "low", "normal", "high"
	Media    *Media
}

// Media holds an optional file attachment.
type Media struct {
	Filename    string
	ContentType string
	Reader      io.Reader
	Size        int64
}

// SendResult is the outcome of a single provider send attempt.
type SendResult struct {
	Success    bool
	Error      string
	DurationMs int64
}

// Provider is the interface every notification channel must implement.
type Provider interface {
	Type() string
	Send(ctx context.Context, config map[string]interface{}, msg Message) SendResult
	ValidateConfig(config map[string]interface{}) error
}

// Registry holds all registered providers.
type Registry struct {
	providers map[string]Provider
}

func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

func (r *Registry) Register(p Provider) {
	r.providers[p.Type()] = p
}

func (r *Registry) Get(channelType string) (Provider, bool) {
	p, ok := r.providers[channelType]
	return p, ok
}
