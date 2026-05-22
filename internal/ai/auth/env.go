package auth

import "os"

var providerEnvKeys = map[string][]string{
	"openai":       {"OPENAI_API_KEY"},
	"openai-codex": {"OPENAI_API_KEY"},
	"anthropic":    {"ANTHROPIC_API_KEY"},
	"openrouter":   {"OPENROUTER_API_KEY"},
}

func FindEnvKeys(provider string) []string {
	keys := providerEnvKeys[provider]
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		if os.Getenv(key) != "" {
			out = append(out, key)
		}
	}
	return out
}

func GetEnvAPIKey(provider string) string {
	for _, key := range providerEnvKeys[provider] {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}
