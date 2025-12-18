package elevenlabs

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

// Client is a minimal ElevenLabs REST client focused on TTS.
type Client struct {
    http      *http.Client
    apiKey    string
    baseURL   string
    userAgent string
}

type Option func(*Client)

func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = u } }
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }
func WithUserAgent(ua string) Option { return func(c *Client) { c.userAgent = ua } }

// NewClient creates a new minimal ElevenLabs client.
func NewClient(apiKey string, opts ...Option) *Client {
    c := &Client{
        http:    &http.Client{Timeout: 30 * time.Second},
        apiKey:  apiKey,
        baseURL: "https://api.elevenlabs.io/v1",
    }
    for _, o := range opts { o(c) }
    return c
}

// TextToSpeechRequest is a subset of the ElevenLabs TTS request body.
type TextToSpeechRequest struct {
    Text          string         `json:"text"`
    ModelID       string         `json:"model_id,omitempty"`
    VoiceSettings *VoiceSettings `json:"voice_settings,omitempty"`
    // OutputFormat controls the audio format via query parameter, e.g., "mp3_44100_128" or "ulaw_8000".
    OutputFormat  string         `json:"-"`
}

// VoiceSettings matches ElevenLabs voice_settings schema per official docs.
type VoiceSettings struct {
    Stability       *float64 `json:"stability,omitempty"`
    UseSpeakerBoost *bool    `json:"use_speaker_boost,omitempty"`
    SimilarityBoost *float64 `json:"similarity_boost,omitempty"`
    Style           *float64 `json:"style,omitempty"`
    Speed           *float64 `json:"speed,omitempty"`
}

// TextToSpeech calls POST /v1/text-to-speech/:voice_id and returns audio bytes.
func (c *Client) TextToSpeech(ctx context.Context, voiceID string, req TextToSpeechRequest) ([]byte, error) {
    if c.apiKey == "" { return nil, fmt.Errorf("elevenlabs: missing API key") }
    if voiceID == "" { return nil, fmt.Errorf("elevenlabs: voiceID is required") }
    b, err := json.Marshal(req)
    if err != nil { return nil, err }
    url := fmt.Sprintf("%s/text-to-speech/%s", c.baseURL, voiceID)
    if req.OutputFormat != "" { url = url + fmt.Sprintf("?output_format=%s", req.OutputFormat) }
    httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
    if err != nil { return nil, err }
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("xi-api-key", c.apiKey)
    if c.userAgent != "" { httpReq.Header.Set("User-Agent", c.userAgent) }

    resp, err := c.http.Do(httpReq)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("elevenlabs: http %d: %s", resp.StatusCode, string(body))
    }
    return io.ReadAll(resp.Body)
}

// TextToSpeechStream returns the response Body as a reader along with content type.
// Supports ElevenLabs streaming endpoint and proper Accept header / model_id handling.
func (c *Client) TextToSpeechStream(ctx context.Context, voiceID string, req TextToSpeechRequest) (io.ReadCloser, string, error) {
	if c.apiKey == "" {
		return nil, "", fmt.Errorf("elevenlabs: missing API key")
	}
	if voiceID == "" {
		return nil, "", fmt.Errorf("elevenlabs: voiceID is required")
	}

	// ✅ ensure model_id is set (ElevenLabs requires one)
	if req.ModelID == "" {
		req.ModelID = "eleven_turbo_v2"
	}

	// build URL with output_format query param
	url := fmt.Sprintf("%s/text-to-speech/%s/stream", c.baseURL, voiceID)
	if req.OutputFormat != "" {
		url = url + fmt.Sprintf("?output_format=%s", req.OutputFormat)
	}

	// marshal body
	b, err := json.Marshal(req)
	if err != nil {
		return nil, "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, "", err
	}

	// ✅ essential headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("xi-api-key", c.apiKey)

	httpReq.Header.Set("Accept", "audio/mulaw;rate=8000")


	if c.userAgent != "" {
		httpReq.Header.Set("User-Agent", c.userAgent)
	}

	// send request
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, "", fmt.Errorf("elevenlabs: http %d: %s", resp.StatusCode, string(body))
	}

	return resp.Body, resp.Header.Get("Content-Type"), nil
}
