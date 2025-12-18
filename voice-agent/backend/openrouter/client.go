package openrouter

import (
    "bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client provides a minimal OpenRouter chat completions client.
type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
}

// NewClientFromEnv constructs a client using environment variables:
// OPEN_ROUTER_API_KEY (required) and OPEN_ROUTER_BASE_URL (optional; defaults to https://openrouter.ai/api/v1).
func NewClientFromEnv() (*Client, error) {
	apiKey := strings.TrimSpace(os.Getenv("OPEN_ROUTER_API_KEY"))
	if apiKey == "" {
		return nil, errors.New("missing OPEN_ROUTER_API_KEY")
	}
	baseURL := strings.TrimSpace(os.Getenv("OPEN_ROUTER_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://openrouter.ai/api/v1"
	}
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		apiKey:     apiKey,
		baseURL:    baseURL,
	}, nil
}

// ChatCompletionsCreate calls the OpenRouter chat completions API.
func (c *Client) ChatCompletionsCreate(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if c == nil {
		return nil, errors.New("nil client")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(c.baseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	// Optional but recommended headers
	httpReq.Header.Set("HTTP-Referer", "https://sf1.local")
	httpReq.Header.Set("X-Title", "sf1-api")

	// Log request details for debugging
	log.Printf("openrouter making request to %s with %d messages", url, len(req.Messages))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		log.Printf("openrouter http request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Read the response body for debugging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			log.Printf("openrouter non-2xx status %d, failed to read response body: %v", resp.StatusCode, readErr)
		} else {
			log.Printf("openrouter non-2xx status %d, response body: %s", resp.StatusCode, string(bodyBytes))
		}
		return nil, errors.New("openrouter non-2xx status")
	}
	var out ChatCompletionResponse
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&out); err != nil {
		log.Printf("openrouter failed to decode JSON response: %v", err)
		return nil, err
	}

	// Log successful response for debugging
	log.Printf("openrouter successful response: status=%d, choices=%d", resp.StatusCode, len(out.Choices))
	return &out, nil
}


// ChatCompletionsStream streams tokens incrementally via SSE.
func (c *Client) ChatCompletionsStream(ctx context.Context, req ChatCompletionRequest) (<-chan string, error) {
	body, _ := json.Marshal(req)
	url := strings.TrimRight(c.baseURL, "/") + "/chat/completions"
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}

	out := make(chan string)
	go func() {
		defer close(out)
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				break
			}
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data: "))
			if data == "" || data == "[DONE]" {
				break
			}

			var delta struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(data), &delta); err != nil {
				continue
			}
			if len(delta.Choices) > 0 {
				token := delta.Choices[0].Delta.Content
				if token != "" {
					out <- token
				}
			}
		}
	}()
	return out, nil
}
