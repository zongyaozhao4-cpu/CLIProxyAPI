package config

import "strings"

const MiniMaxDefaultBaseURL = "https://api.minimax.io/v1"

// MiniMaxKey represents the configuration for MiniMax API keys.
// MiniMax provides an OpenAI-compatible API endpoint.
type MiniMaxKey struct {
	// APIKey is the MiniMax API key (MINIMAX_API_KEY).
	APIKey string `yaml:"api-key" json:"api-key"`

	// Priority controls selection preference when multiple credentials match.
	// Higher values are preferred; defaults to 0.
	Priority int `yaml:"priority,omitempty" json:"priority,omitempty"`

	// Prefix optionally namespaces model aliases for this credential (e.g., "teamA/MiniMax-M2.7").
	Prefix string `yaml:"prefix,omitempty" json:"prefix,omitempty"`

	// BaseURL optionally overrides the MiniMax API endpoint.
	// Defaults to https://api.minimax.io/v1 when empty.
	BaseURL string `yaml:"base-url,omitempty" json:"base-url,omitempty"`

	// ProxyURL optionally overrides the global proxy for this API key.
	ProxyURL string `yaml:"proxy-url,omitempty" json:"proxy-url,omitempty"`

	// Headers optionally adds extra HTTP headers for requests sent with this key.
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`

	// ExcludedModels lists model IDs that should be excluded for this credential.
	ExcludedModels []string `yaml:"excluded-models,omitempty" json:"excluded-models,omitempty"`
}

func (k MiniMaxKey) GetAPIKey() string  { return k.APIKey }
func (k MiniMaxKey) GetBaseURL() string { return k.BaseURL }

// SanitizeMiniMaxKeys deduplicates and normalizes MiniMax API key credentials.
func (cfg *Config) SanitizeMiniMaxKeys() {
	if cfg == nil {
		return
	}

	seen := make(map[string]struct{}, len(cfg.MiniMaxAPIKey))
	out := cfg.MiniMaxAPIKey[:0]
	for i := range cfg.MiniMaxAPIKey {
		entry := cfg.MiniMaxAPIKey[i]
		entry.APIKey = strings.TrimSpace(entry.APIKey)
		if entry.APIKey == "" {
			continue
		}
		entry.Prefix = normalizeModelPrefix(entry.Prefix)
		entry.BaseURL = strings.TrimSpace(entry.BaseURL)
		entry.ProxyURL = strings.TrimSpace(entry.ProxyURL)
		entry.Headers = NormalizeHeaders(entry.Headers)
		entry.ExcludedModels = NormalizeExcludedModels(entry.ExcludedModels)

		// Use API key + base URL as uniqueness key
		uniqueKey := entry.APIKey + "|" + entry.BaseURL
		if _, exists := seen[uniqueKey]; exists {
			continue
		}
		seen[uniqueKey] = struct{}{}
		out = append(out, entry)
	}
	cfg.MiniMaxAPIKey = out
}
