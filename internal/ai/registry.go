package ai

import (
	"context"
	"fmt"
	"sync"
)

type Provider interface {
	API() API
	Stream(ctx context.Context, model Model, conversation Context, options *StreamOptions) (*AssistantMessageEventStream, error)
	StreamSimple(ctx context.Context, model Model, conversation Context, options *SimpleStreamOptions) (*AssistantMessageEventStream, error)
}

var providerRegistry = struct {
	sync.RWMutex
	providers map[API]Provider
}{providers: make(map[API]Provider)}

func RegisterProvider(provider Provider) {
	providerRegistry.Lock()
	defer providerRegistry.Unlock()
	providerRegistry.providers[provider.API()] = provider
}

func GetProvider(api API) (Provider, bool) {
	providerRegistry.RLock()
	defer providerRegistry.RUnlock()
	provider, ok := providerRegistry.providers[api]
	return provider, ok
}

func ListProviders() []API {
	providerRegistry.RLock()
	defer providerRegistry.RUnlock()
	apis := make([]API, 0, len(providerRegistry.providers))
	for api := range providerRegistry.providers {
		apis = append(apis, api)
	}
	return apis
}

func Stream(ctx context.Context, model Model, conversation Context, options *StreamOptions) (*AssistantMessageEventStream, error) {
	provider, ok := GetProvider(model.API)
	if !ok {
		return nil, fmt.Errorf("no provider registered for api %q", model.API)
	}
	return provider.Stream(ctx, model, conversation, options)
}

func StreamSimple(ctx context.Context, model Model, conversation Context, options *SimpleStreamOptions) (*AssistantMessageEventStream, error) {
	provider, ok := GetProvider(model.API)
	if !ok {
		return nil, fmt.Errorf("no provider registered for api %q", model.API)
	}
	return provider.StreamSimple(ctx, model, conversation, options)
}

func Complete(ctx context.Context, model Model, conversation Context, options *StreamOptions) (AssistantMessage, error) {
	stream, err := Stream(ctx, model, conversation, options)
	if err != nil {
		return AssistantMessage{}, err
	}
	return stream.Result(ctx)
}

func CompleteSimple(ctx context.Context, model Model, conversation Context, options *SimpleStreamOptions) (AssistantMessage, error) {
	stream, err := StreamSimple(ctx, model, conversation, options)
	if err != nil {
		return AssistantMessage{}, err
	}
	return stream.Result(ctx)
}
