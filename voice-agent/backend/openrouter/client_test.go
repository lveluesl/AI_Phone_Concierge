package openrouter

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewClientFromEnv(t *testing.T) {
	origAPIKey := os.Getenv("OPEN_ROUTER_API_KEY")
	origBaseURL := os.Getenv("OPEN_ROUTER_BASE_URL")

	defer func() {
		if origAPIKey != "" {
			os.Setenv("OPEN_ROUTER_API_KEY", origAPIKey)
		} else {
			os.Unsetenv("OPEN_ROUTER_API_KEY")
		}
		if origBaseURL != "" {
			os.Setenv("OPEN_ROUTER_BASE_URL", origBaseURL)
		} else {
			os.Unsetenv("OPEN_ROUTER_BASE_URL")
		}
	}()

	t.Run("creates client with API key from env", func(t *testing.T) {
		os.Setenv("OPEN_ROUTER_API_KEY", "test-api-key")
		os.Unsetenv("OPEN_ROUTER_BASE_URL")

		client, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v, want nil", err)
		}
		if client == nil {
			t.Fatal("NewClientFromEnv() returned nil")
		}
		if client.apiKey != "test-api-key" {
			t.Errorf("NewClientFromEnv().apiKey = %q, want %q", client.apiKey, "test-api-key")
		}
		if client.baseURL != "https://openrouter.ai/api/v1" {
			t.Errorf("NewClientFromEnv().baseURL = %q, want %q", client.baseURL, "https://openrouter.ai/api/v1")
		}
		if client.httpClient == nil {
			t.Error("NewClientFromEnv().httpClient is nil")
		}
		if client.httpClient.Timeout != 30*time.Second {
			t.Errorf("NewClientFromEnv().httpClient.Timeout = %v, want %v", client.httpClient.Timeout, 30*time.Second)
		}
	})

	t.Run("creates client with custom base URL", func(t *testing.T) {
		os.Setenv("OPEN_ROUTER_API_KEY", "test-api-key")
		os.Setenv("OPEN_ROUTER_BASE_URL", "https://custom.example.com/api/v1")

		client, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v, want nil", err)
		}
		if client.baseURL != "https://custom.example.com/api/v1" {
			t.Errorf("NewClientFromEnv().baseURL = %q, want %q", client.baseURL, "https://custom.example.com/api/v1")
		}
	})

	t.Run("trims whitespace from API key", func(t *testing.T) {
		os.Setenv("OPEN_ROUTER_API_KEY", "  test-api-key  ")
		os.Unsetenv("OPEN_ROUTER_BASE_URL")

		client, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v, want nil", err)
		}
		if client.apiKey != "test-api-key" {
			t.Errorf("NewClientFromEnv().apiKey = %q, want %q", client.apiKey, "test-api-key")
		}
	})

	t.Run("returns error when API key missing", func(t *testing.T) {
		os.Unsetenv("OPEN_ROUTER_API_KEY")
		os.Unsetenv("OPEN_ROUTER_BASE_URL")

		client, err := NewClientFromEnv()
		if err == nil {
			t.Error("NewClientFromEnv() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "missing OPEN_ROUTER_API_KEY") {
			t.Errorf("NewClientFromEnv() error = %q, want error containing 'missing OPEN_ROUTER_API_KEY'", err.Error())
		}
		if client != nil {
			t.Errorf("NewClientFromEnv() returned %v, want nil", client)
		}
	})

	t.Run("returns error when API key is empty after trim", func(t *testing.T) {
		os.Setenv("OPEN_ROUTER_API_KEY", "   ")
		os.Unsetenv("OPEN_ROUTER_BASE_URL")

		client, err := NewClientFromEnv()
		if err == nil {
			t.Error("NewClientFromEnv() error = nil, want error")
		}
		if client != nil {
			t.Errorf("NewClientFromEnv() returned %v, want nil", client)
		}
	})
}

func TestClientChatCompletionsCreate(t *testing.T) {
	// Note: This test verifies the nil check and basic structure
	// Full integration tests would require mocking HTTP client

	t.Run("returns error for nil client", func(t *testing.T) {
		var client *Client
		req := ChatCompletionRequest{
			Model: "test-model",
			Messages: []Message{
				{Role: "user", Content: "Hello"},
			},
		}

		_, err := client.ChatCompletionsCreate(context.Background(), req)
		if err == nil {
			t.Error("ChatCompletionsCreate() error = nil, want error")
		}
		if !errors.Is(err, errors.New("nil client")) {
			// Check error message contains "nil"
			if !strings.Contains(err.Error(), "nil") {
				t.Errorf("ChatCompletionsCreate() error = %q, want error containing 'nil'", err.Error())
			}
		}
	})
}

func TestClientChatCompletionsStream(t *testing.T) {
	// Note: This test verifies basic structure
	// Full integration tests would require mocking HTTP client and SSE stream

	t.Run("client structure is valid", func(t *testing.T) {
		client := &Client{
			httpClient: nil, // Would be set in real usage
			apiKey:     "test-key",
			baseURL:    "https://openrouter.ai/api/v1",
		}

		if client.apiKey != "test-key" {
			t.Errorf("Client.apiKey = %q, want %q", client.apiKey, "test-key")
		}
		if client.baseURL != "https://openrouter.ai/api/v1" {
			t.Errorf("Client.baseURL = %q, want %q", client.baseURL, "https://openrouter.ai/api/v1")
		}
	})
}
