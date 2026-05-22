package ai

import (
	"context"
	"fmt"
	"sync"
)

type ImagesAPI string

type ImagesModel struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	API      ImagesAPI         `json:"api"`
	Provider ProviderID        `json:"provider"`
	BaseURL  string            `json:"baseUrl,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Input    []Capability      `json:"input,omitempty"`
	Output   []Capability      `json:"output,omitempty"`
	Cost     Cost              `json:"cost"`
}

type ImagesContext struct {
	Input []ContentBlock `json:"input"`
}

type ImagesOptions struct {
	APIKey     string            `json:"-"`
	Headers    map[string]string `json:"headers,omitempty"`
	TimeoutMS  int               `json:"timeoutMs,omitempty"`
	MaxRetries int               `json:"maxRetries,omitempty"`
}

type AssistantImages struct {
	API          ImagesAPI        `json:"api"`
	Provider     ProviderID       `json:"provider"`
	Model        string           `json:"model"`
	Output       []ContentBlock   `json:"output"`
	StopReason   ImagesStopReason `json:"stopReason"`
	ErrorMessage string           `json:"errorMessage,omitempty"`
	Timestamp    int64            `json:"timestamp"`
	Usage        Usage            `json:"usage"`
	ResponseID   string           `json:"responseId,omitempty"`
}

type ImagesProvider interface {
	API() ImagesAPI
	Generate(ctx context.Context, model ImagesModel, input ImagesContext, options *ImagesOptions) (AssistantImages, error)
}

var imagesProviderRegistry = struct {
	sync.RWMutex
	providers map[ImagesAPI]ImagesProvider
}{providers: make(map[ImagesAPI]ImagesProvider)}

var imageModelRegistry = struct {
	sync.RWMutex
	providers map[ProviderID]map[string]ImagesModel
}{providers: make(map[ProviderID]map[string]ImagesModel)}

func RegisterImagesProvider(provider ImagesProvider) {
	imagesProviderRegistry.Lock()
	defer imagesProviderRegistry.Unlock()
	imagesProviderRegistry.providers[provider.API()] = provider
}

func GetImagesProvider(api ImagesAPI) (ImagesProvider, bool) {
	imagesProviderRegistry.RLock()
	defer imagesProviderRegistry.RUnlock()
	provider, ok := imagesProviderRegistry.providers[api]
	return provider, ok
}

func GenerateImages(ctx context.Context, model ImagesModel, input ImagesContext, options *ImagesOptions) (AssistantImages, error) {
	provider, ok := GetImagesProvider(model.API)
	if !ok {
		return AssistantImages{}, fmt.Errorf("no image provider registered for api %q", model.API)
	}
	return provider.Generate(ctx, model, input, options)
}

func RegisterImageModel(model ImagesModel) {
	imageModelRegistry.Lock()
	defer imageModelRegistry.Unlock()
	if _, ok := imageModelRegistry.providers[model.Provider]; !ok {
		imageModelRegistry.providers[model.Provider] = make(map[string]ImagesModel)
	}
	imageModelRegistry.providers[model.Provider][model.ID] = model
}

func GetImageModel(provider ProviderID, modelID string) (ImagesModel, bool) {
	imageModelRegistry.RLock()
	defer imageModelRegistry.RUnlock()
	models, ok := imageModelRegistry.providers[provider]
	if !ok {
		return ImagesModel{}, false
	}
	model, ok := models[modelID]
	return model, ok
}
