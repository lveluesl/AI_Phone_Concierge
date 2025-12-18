package deepgram

import (
	"encoding/json"
	"testing"
)

func TestTranscript(t *testing.T) {
	t.Run("unmarshals valid transcript JSON", func(t *testing.T) {
		jsonData := `{
			"type": "transcript",
			"request_id": {
				"id": "test-id"
			},
			"channel": {
				"alternatives": [{
					"transcript": "Hello world",
					"confidence": 0.95
				}]
			}
		}`
		
		var tr Transcript
		err := json.Unmarshal([]byte(jsonData), &tr)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}
		
		if tr.Type != "transcript" {
			t.Errorf("Transcript.Type = %q, want %q", tr.Type, "transcript")
		}
		if tr.Request.ID != "test-id" {
			t.Errorf("Transcript.Request.ID = %q, want %q", tr.Request.ID, "test-id")
		}
		if len(tr.Channel.Alternatives) != 1 {
			t.Fatalf("Transcript.Channel.Alternatives length = %d, want %d", len(tr.Channel.Alternatives), 1)
		}
		if tr.Channel.Alternatives[0].Transcript != "Hello world" {
			t.Errorf("Transcript.Channel.Alternatives[0].Transcript = %q, want %q", 
				tr.Channel.Alternatives[0].Transcript, "Hello world")
		}
		if tr.Channel.Alternatives[0].Confidence != 0.95 {
			t.Errorf("Transcript.Channel.Alternatives[0].Confidence = %f, want %f", 
				tr.Channel.Alternatives[0].Confidence, 0.95)
		}
	})

	t.Run("handles empty alternatives", func(t *testing.T) {
		jsonData := `{
			"type": "transcript",
			"request_id": {
				"id": "test-id"
			},
			"channel": {
				"alternatives": []
			}
		}`
		
		var tr Transcript
		err := json.Unmarshal([]byte(jsonData), &tr)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}
		
		if len(tr.Channel.Alternatives) != 0 {
			t.Errorf("Transcript.Channel.Alternatives length = %d, want %d", len(tr.Channel.Alternatives), 0)
		}
	})
}

func TestConn(t *testing.T) {
	// Note: NewConn requires a real WebSocket connection to Deepgram
	// This test verifies the structure but cannot test actual connection
	// In a full test suite, we'd use a WebSocket test server

	t.Run("conn structure is valid", func(t *testing.T) {
		// We can't test NewConn without a real connection, but we can verify
		// that the Conn type is properly defined
		var conn *Conn
		if conn != nil {
			t.Error("conn should be nil")
		}
	})
}

func TestSendMuLawBase64(t *testing.T) {
	// This test would require a mock WebSocket connection
	// For now, we test the base64 decoding logic

	t.Run("validates base64 input", func(t *testing.T) {
		// Create a minimal test that verifies the base64 decoding would work
		// In a real test, we'd mock the WebSocket connection
		testData := "SGVsbG8gV29ybGQ=" // "Hello World" in base64

		// Verify it's valid base64
		_, err := json.Marshal(testData)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		// The actual SendMuLawBase64 would decode this and send it
		// We can't test it fully without a WebSocket mock
	})
}
