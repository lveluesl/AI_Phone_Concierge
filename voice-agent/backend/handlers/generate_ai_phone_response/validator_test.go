package generate_ai_phone_response

import (
	"testing"
	"time"

	Agent "sf1/voice-agent/backend/models"
)

func TestRequestValidate_Errors(t *testing.T) {
	cases := []Request{
		{SessionID: "", Text: "hello", Memory: []Agent.AiChatMessage{{Role: Agent.AiMessageRoleUSER, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hi"}}, CreatedAt: time.Now()}}},
		{SessionID: "sess", Text: "", Memory: []Agent.AiChatMessage{{Role: Agent.AiMessageRoleUSER, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hi"}}, CreatedAt: time.Now()}}},
		{SessionID: "sess", Text: "hello", Memory: []Agent.AiChatMessage{}, Operation: "summarize"}, // Memory required for summarize
		{SessionID: "sess", Text: "hello", Memory: []Agent.AiChatMessage{{Role: Agent.AiMessageRoleUSER, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hi"}}, CreatedAt: time.Now()}}, Operation: "invalid"}, // Invalid operation
	}
	for _, c := range cases {
		rr := c
		if err := rr.Validate(); err == nil {
			t.Fatalf("expected error for case: %+v", c)
		}
	}
}

func TestRequestValidate_Success(t *testing.T) {
	cases := []Request{
		{SessionID: "sess", Text: "hello", Memory: []Agent.AiChatMessage{}}, // Empty memory OK for chat
		{SessionID: "sess", Text: "hello", Memory: []Agent.AiChatMessage{}, Operation: "chat"}, // Explicit chat operation
		{SessionID: "sess", Text: "hello", Memory: []Agent.AiChatMessage{{Role: Agent.AiMessageRoleUSER, Content: Agent.AiMessageContentWrapper{Text: &Agent.AiTextMessage{Text: "Hi"}}, CreatedAt: time.Now()}}, Operation: "summarize"}, // Valid summarize
	}
	for _, c := range cases {
		rr := c
		if err := rr.Validate(); err != nil {
			t.Fatalf("unexpected error for case %+v: %v", c, err)
		}
	}
}