package auth

import (
	"context"
	"sync"
)

type Credentials struct {
	Refresh string         `json:"refresh"`
	Access  string         `json:"access"`
	Expires int64          `json:"expires"`
	Extra   map[string]any `json:"extra,omitempty"`
}

type AuthInfo struct {
	URL          string `json:"url"`
	Instructions string `json:"instructions,omitempty"`
}

type Prompt struct {
	Message     string `json:"message"`
	Placeholder string `json:"placeholder,omitempty"`
	AllowEmpty  bool   `json:"allowEmpty,omitempty"`
}

type SelectOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type SelectPrompt struct {
	Message string         `json:"message"`
	Options []SelectOption `json:"options"`
}

type LoginCallbacks struct {
	OnAuth            func(AuthInfo)
	OnPrompt          func(Prompt) (string, error)
	OnProgress        func(string)
	OnManualCodeInput func() (string, error)
	OnSelect          func(SelectPrompt) (string, error)
}

type Provider interface {
	ID() string
	Name() string
	Login(ctx context.Context, callbacks LoginCallbacks) (Credentials, error)
	RefreshToken(ctx context.Context, credentials Credentials) (Credentials, error)
	APIKey(credentials Credentials) string
}

var registry = struct {
	sync.RWMutex
	providers map[string]Provider
}{providers: make(map[string]Provider)}

func RegisterProvider(provider Provider) {
	registry.Lock()
	defer registry.Unlock()
	registry.providers[provider.ID()] = provider
}

func GetProvider(id string) (Provider, bool) {
	registry.RLock()
	defer registry.RUnlock()
	provider, ok := registry.providers[id]
	return provider, ok
}

func ListProviders() []Provider {
	registry.RLock()
	defer registry.RUnlock()
	providers := make([]Provider, 0, len(registry.providers))
	for _, provider := range registry.providers {
		providers = append(providers, provider)
	}
	return providers
}
