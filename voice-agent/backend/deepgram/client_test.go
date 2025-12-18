package deepgram

import (
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name         string
		apiKey       string
		projectID    string
		apiEndpoint  string
		wantKey      string
		wantProject  string
		wantEndpoint string
	}{
		{
			name:         "creates client with all fields",
			apiKey:       "test-key",
			projectID:    "test-project",
			apiEndpoint:  "https://api.example.com/v1",
			wantKey:      "test-key",
			wantProject:  "test-project",
			wantEndpoint: "https://api.example.com/v1",
		},
		{
			name:         "creates client with empty strings",
			apiKey:       "",
			projectID:    "",
			apiEndpoint:  "",
			wantKey:      "",
			wantProject:  "",
			wantEndpoint: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.apiKey, tt.projectID, tt.apiEndpoint)
			if client == nil {
				t.Fatal("NewClient() returned nil")
			}
			if client.APIKey != tt.wantKey {
				t.Errorf("NewClient().APIKey = %q, want %q", client.APIKey, tt.wantKey)
			}
			if client.ProjectID != tt.wantProject {
				t.Errorf("NewClient().ProjectID = %q, want %q", client.ProjectID, tt.wantProject)
			}
			if client.APIEndpoint != tt.wantEndpoint {
				t.Errorf("NewClient().APIEndpoint = %q, want %q", client.APIEndpoint, tt.wantEndpoint)
			}
			if client.HTTPClient == nil {
				t.Error("NewClient().HTTPClient is nil")
			}
			if client.HTTPClient.Timeout != 30*time.Second {
				t.Errorf("NewClient().HTTPClient.Timeout = %v, want %v", client.HTTPClient.Timeout, 30*time.Second)
			}
		})
	}
}

func TestTranscriptionRequest(t *testing.T) {
	req := &TranscriptionRequest{
		AudioData: []byte("test audio data"),
		Format:    "wav",
	}

	if len(req.AudioData) == 0 {
		t.Error("TranscriptionRequest.AudioData is empty")
	}
	if req.Format != "wav" {
		t.Errorf("TranscriptionRequest.Format = %q, want %q", req.Format, "wav")
	}
}

func TestEphemeralKeyRequest(t *testing.T) {
	req := EphemeralKeyRequest{
		Scopes:              []string{"scope1", "scope2"},
		TimeToLiveInSeconds: 3600,
		Comment:             "test comment",
	}

	if len(req.Scopes) != 2 {
		t.Errorf("EphemeralKeyRequest.Scopes length = %d, want %d", len(req.Scopes), 2)
	}
	if req.TimeToLiveInSeconds != 3600 {
		t.Errorf("EphemeralKeyRequest.TimeToLiveInSeconds = %d, want %d", req.TimeToLiveInSeconds, 3600)
	}
	if req.Comment != "test comment" {
		t.Errorf("EphemeralKeyRequest.Comment = %q, want %q", req.Comment, "test comment")
	}
}

func TestClientHTTPClient(t *testing.T) {
	client := NewClient("key", "project", "https://api.example.com")
	if client.HTTPClient == nil {
		t.Fatal("HTTPClient is nil")
	}
	
	// Verify timeout is set correctly
	if client.HTTPClient.Timeout != 30*time.Second {
		t.Errorf("HTTPClient.Timeout = %v, want %v", client.HTTPClient.Timeout, 30*time.Second)
	}
}
