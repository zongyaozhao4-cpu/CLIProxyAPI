package executor

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v6/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/auth"
)

func TestNewMiniMaxExecutor(t *testing.T) {
	cfg := &config.Config{}
	e := NewMiniMaxExecutor(cfg)
	if e == nil {
		t.Fatal("NewMiniMaxExecutor returned nil")
	}
	if e.Identifier() != "minimax" {
		t.Fatalf("Identifier() = %q, want %q", e.Identifier(), "minimax")
	}
}

func TestMiniMaxExecutor_DefaultBaseURL(t *testing.T) {
	cfg := &config.Config{}
	e := NewMiniMaxExecutor(cfg)

	// Auth with no base_url should resolve to the default MiniMax URL.
	auth := &cliproxyauth.Auth{
		Attributes: map[string]string{
			"api_key": "test-key",
		},
	}

	// Simulate what Execute does: inject default base_url when missing.
	baseURL := auth.Attributes["base_url"]
	if baseURL == "" {
		baseURL = config.MiniMaxDefaultBaseURL
	}
	if baseURL != "https://api.minimax.io/v1" {
		t.Fatalf("default base URL = %q, want %q", baseURL, "https://api.minimax.io/v1")
	}

	// Executor should be non-nil.
	if e == nil {
		t.Fatal("executor is nil")
	}
}

func TestMiniMaxExecutor_CustomBaseURL(t *testing.T) {
	cfg := &config.Config{}
	e := NewMiniMaxExecutor(cfg)

	auth := &cliproxyauth.Auth{
		Attributes: map[string]string{
			"api_key":  "test-key",
			"base_url": "https://custom.minimax.io/v1",
		},
	}

	baseURL := auth.Attributes["base_url"]
	if baseURL == "" {
		baseURL = config.MiniMaxDefaultBaseURL
	}
	if baseURL != "https://custom.minimax.io/v1" {
		t.Fatalf("custom base URL = %q, want %q", baseURL, "https://custom.minimax.io/v1")
	}

	if e == nil {
		t.Fatal("executor is nil")
	}
}
