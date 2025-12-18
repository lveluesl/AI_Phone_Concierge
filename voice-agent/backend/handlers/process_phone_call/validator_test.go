package process_phone_call

import (
	"testing"
)

func TestValidateRequest_Basics(t *testing.T) {
	tests := []struct {
		name    string
		request *Request
		wantErr bool
	}{
		{
			name:    "nil request",
			request: nil,
			wantErr: true,
		},
		{
			name: "empty session ID",
			request: &Request{
				SessionID: "",
				AudioData: "dGVzdA==", // "test" in base64
			},
			wantErr: true,
		},
		{
			name: "empty audio data",
			request: &Request{
				SessionID: "test-session",
				AudioData: "",
			},
			wantErr: true,
		},
		{
			name: "invalid base64 audio data",
			request: &Request{
				SessionID: "test-session",
				AudioData: "invalid-base64!",
			},
			wantErr: true,
		},
		{
			name: "valid request",
			request: &Request{
				SessionID:   "test-session",
				AudioData:   "dGVzdA==", // "test" in base64
				PhoneNumber: "+1234567890",
			},
			wantErr: false,
		},
		{
			name: "valid request with default format",
			request: &Request{
				SessionID: "test-session",
				AudioData: "dGVzdA==", // "test" in base64
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRequest(tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			
			// Check that default format is set
			if tt.request != nil && !tt.wantErr && tt.request.AudioFormat == "" {
				if tt.request.AudioFormat != "wav" {
					t.Errorf("Expected default audio format to be 'wav', got '%s'", tt.request.AudioFormat)
				}
			}
		})
	}
}

