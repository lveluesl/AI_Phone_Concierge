package deepgram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client handles communication with Deepgram API
type Client struct {
	APIKey      string
	ProjectID   string
	APIEndpoint string
	HTTPClient  *http.Client
}

// EphemeralKeyRequest represents the request to create an ephemeral key
type EphemeralKeyRequest struct {
	Scopes               []string `json:"scopes"`
	TimeToLiveInSeconds  int      `json:"time_to_live_in_seconds"`
	Comment              string   `json:"comment"`
}

// EphemeralKeyResponse represents the response from creating an ephemeral key
type EphemeralKeyResponse struct {
	Key string `json:"key"`
}

// TranscriptionRequest represents a request to transcribe audio
type TranscriptionRequest struct {
	AudioData []byte
	Format    string // e.g., "wav", "mp3", "m4a"
}

// TranscriptionResponse represents the response from transcription
type TranscriptionResponse struct {
	Results struct {
		Channels []struct {
			Alternatives []struct {
				Transcript string  `json:"transcript"`
				Confidence float64 `json:"confidence"`
			} `json:"alternatives"`
		} `json:"channels"`
	} `json:"results"`
}

// NewClient creates a new Deepgram client
func NewClient(apiKey, projectID, apiEndpoint string) *Client {
	return &Client{
		APIKey:     apiKey,
		ProjectID:  projectID,
		APIEndpoint: apiEndpoint,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// CreateEphemeralKey creates an ephemeral key for Deepgram API access
func (c *Client) CreateEphemeralKey(scopes []string, ttl int, comment string) (*EphemeralKeyResponse, error) {
	reqBody := EphemeralKeyRequest{
		Scopes:              scopes,
		TimeToLiveInSeconds: ttl,
		Comment:             comment,
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	
	url := fmt.Sprintf("%s/projects/%s/keys", c.APIEndpoint, c.ProjectID)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("Authorization", "Token "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}
	
	var keyResp EphemeralKeyResponse
	if err := json.NewDecoder(resp.Body).Decode(&keyResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &keyResp, nil
}

// TranscribeAudio transcribes audio data using Deepgram's REST API
func (c *Client) TranscribeAudio(req *TranscriptionRequest) (*TranscriptionResponse, error) {
	url := fmt.Sprintf("%s/listen", c.APIEndpoint)
	
	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(req.AudioData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	httpReq.Header.Set("Authorization", "Token "+c.APIKey)
	httpReq.Header.Set("Content-Type", fmt.Sprintf("audio/%s", req.Format))
	
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("transcription failed with status %d: %s", resp.StatusCode, string(body))
	}
	
	var transResp TranscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&transResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &transResp, nil
}