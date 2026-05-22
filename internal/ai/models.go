package ai

import "sync"

var modelRegistry = struct {
	sync.RWMutex
	providers map[ProviderID]map[string]Model
}{providers: make(map[ProviderID]map[string]Model)}

func RegisterModel(model Model) {
	modelRegistry.Lock()
	defer modelRegistry.Unlock()
	if _, ok := modelRegistry.providers[model.Provider]; !ok {
		modelRegistry.providers[model.Provider] = make(map[string]Model)
	}
	modelRegistry.providers[model.Provider][model.ID] = model
}

func GetModel(provider ProviderID, modelID string) (Model, bool) {
	modelRegistry.RLock()
	defer modelRegistry.RUnlock()
	models, ok := modelRegistry.providers[provider]
	if !ok {
		return Model{}, false
	}
	model, ok := models[modelID]
	return model, ok
}

func GetModels(provider ProviderID) []Model {
	modelRegistry.RLock()
	defer modelRegistry.RUnlock()
	models := modelRegistry.providers[provider]
	result := make([]Model, 0, len(models))
	for _, model := range models {
		result = append(result, model)
	}
	return result
}

func GetProviders() []ProviderID {
	modelRegistry.RLock()
	defer modelRegistry.RUnlock()
	providers := make([]ProviderID, 0, len(modelRegistry.providers))
	for provider := range modelRegistry.providers {
		providers = append(providers, provider)
	}
	return providers
}

func ModelsEqual(a, b Model) bool {
	return a.Provider == b.Provider && a.ID == b.ID
}

func GetSupportedThinkingLevels(model Model) []ModelThinkingLevel {
	levels := []ModelThinkingLevel{ModelThinkingOff}
	for _, level := range []ModelThinkingLevel{ModelThinkingMinimal, ModelThinkingLow, ModelThinkingMedium, ModelThinkingHigh, ModelThinkingXHigh} {
		if _, ok := model.Reasoning[level]; ok {
			levels = append(levels, level)
		}
	}
	return levels
}

func ClampThinkingLevel(model Model, level ModelThinkingLevel) ModelThinkingLevel {
	if level == ModelThinkingOff {
		return level
	}
	if model.Reasoning == nil {
		return ModelThinkingOff
	}
	if _, ok := model.Reasoning[level]; ok {
		return level
	}
	for _, candidate := range []ModelThinkingLevel{ModelThinkingHigh, ModelThinkingMedium, ModelThinkingLow, ModelThinkingMinimal} {
		if _, ok := model.Reasoning[candidate]; ok {
			return candidate
		}
	}
	return ModelThinkingOff
}

func CalculateCost(model Model, usage Usage) Cost {
	return Cost{
		Input:      float64(usage.Input) * model.Cost.Input / 1_000_000,
		Output:     float64(usage.Output) * model.Cost.Output / 1_000_000,
		CacheRead:  float64(usage.CacheRead) * model.Cost.CacheRead / 1_000_000,
		CacheWrite: float64(usage.CacheWrite) * model.Cost.CacheWrite / 1_000_000,
		Total: float64(usage.Input)*model.Cost.Input/1_000_000 +
			float64(usage.Output)*model.Cost.Output/1_000_000 +
			float64(usage.CacheRead)*model.Cost.CacheRead/1_000_000 +
			float64(usage.CacheWrite)*model.Cost.CacheWrite/1_000_000,
	}
}
