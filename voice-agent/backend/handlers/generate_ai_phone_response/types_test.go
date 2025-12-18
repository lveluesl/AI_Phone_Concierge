package generate_ai_phone_response

import (
	"testing"
	"time"

	Agent "sf1/voice-agent/backend/models"
)

func TestRequestValidation_Success(t *testing.T) {
	r := Request{
		SessionID: "session_123",
		Text:      "Hello",
		Memory: []Agent.AiChatMessage{
			{Role: Agent.AiMessageRoleUSER, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hi"}}, CreatedAt: time.Now()},
			{Role: Agent.AiMessageRoleAI, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hello! How can I assist you today?"}}, CreatedAt: time.Now()},
		},
		StreamResponse: false,
	}
	if err := r.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}