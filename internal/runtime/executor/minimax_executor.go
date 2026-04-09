package executor

import (
	"context"
	"net/http"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v6/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/util"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/executor"
)

// MiniMaxExecutor is a stateless executor for the MiniMax API using OpenAI-compatible chat completions.
// MiniMax API endpoint: https://api.minimax.io/v1
type MiniMaxExecutor struct {
	OpenAICompatExecutor
}

// NewMiniMaxExecutor creates a new MiniMax executor.
func NewMiniMaxExecutor(cfg *config.Config) *MiniMaxExecutor {
	return &MiniMaxExecutor{
		OpenAICompatExecutor: OpenAICompatExecutor{
			provider: "minimax",
			cfg:      cfg,
		},
	}
}

// Identifier returns the executor identifier.
func (e *MiniMaxExecutor) Identifier() string { return "minimax" }

// PrepareRequest injects MiniMax credentials into the outgoing HTTP request.
func (e *MiniMaxExecutor) PrepareRequest(req *http.Request, auth *cliproxyauth.Auth) error {
	if req == nil {
		return nil
	}
	var apiKey string
	var attrs map[string]string
	if auth != nil && auth.Attributes != nil {
		apiKey = strings.TrimSpace(auth.Attributes["api_key"])
		attrs = auth.Attributes
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	util.ApplyCustomHeadersFromAttrs(req, attrs)
	return nil
}

// Execute performs a chat completion request to MiniMax.
// It injects the default base URL when none is configured, then delegates to OpenAICompatExecutor.
func (e *MiniMaxExecutor) Execute(ctx context.Context, auth *cliproxyauth.Auth, req cliproxyexecutor.Request, opts cliproxyexecutor.Options) (cliproxyexecutor.Response, error) {
	if auth != nil && auth.Attributes != nil {
		if strings.TrimSpace(auth.Attributes["base_url"]) == "" {
			// Clone attributes to avoid mutating the shared auth object.
			cloned := make(map[string]string, len(auth.Attributes)+1)
			for k, v := range auth.Attributes {
				cloned[k] = v
			}
			cloned["base_url"] = config.MiniMaxDefaultBaseURL
			auth = &cliproxyauth.Auth{
				ID:         auth.ID,
				Provider:   auth.Provider,
				Label:      auth.Label,
				Prefix:     auth.Prefix,
				Status:     auth.Status,
				ProxyURL:   auth.ProxyURL,
				Attributes: cloned,
				CreatedAt:  auth.CreatedAt,
				UpdatedAt:  auth.UpdatedAt,
			}
		}
	}
	return e.OpenAICompatExecutor.Execute(ctx, auth, req, opts)
}
