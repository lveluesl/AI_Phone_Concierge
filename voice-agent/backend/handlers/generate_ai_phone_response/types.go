package generate_ai_phone_response

import (
	Agent "sf1/voice-agent/backend/models"
)

// Request mirrors GenerateAiPhoneResponseParams
type Request struct {
	// Call Session ID
	SessionID string `json:"sessionId"`

	// User Transcription
	Text string `json:"text"`

	// Contextual Information (conversation history)
	Memory []Agent.AiChatMessage `json:"memory,omitempty"`

	// Optional streaming flag (not implemented yet)
	StreamResponse   bool `json:"streamResponse,omitempty"`
	MaxResponseTimeMs int  `json:"maxResponseTimeMs,omitempty"`

	// Operation type: "chat" (default) or "summarize"
	Operation string `json:"operation,omitempty"`
}

// Response is returned to the client.
type Response struct {
	Message Agent.AiChatMessage `json:"message"` // echo of the caller message
	Reply   Agent.AiChatMessage `json:"reply"`   // generated response

	// Generation Time
	GenerationTimeMs int64 `json:"generationTimeMs"`

	// To determine if fallback response was used
	UsedFallback bool `json:"usedFallback"`

	// Summary data (only present when operation is "summarize")
	Summary *Agent.CallSummary `json:"summary,omitempty"`
}
