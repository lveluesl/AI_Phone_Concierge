package models

import "time"

type Amount struct {
    Value    float64 `bson:"value" json:"value"`
    Currency string  `bson:"currency" json:"currency"`
}

type ExtractedEntities struct {
    Names   []string `bson:"names" json:"names"`
    Dates   []string `bson:"dates" json:"dates"`
    Amounts []Amount `bson:"amounts" json:"amounts"`
}

type CallSummary struct {
    ID        string            `bson:"_id" json:"id"`
    CallID    string            `bson:"callId" json:"callId"`
    AgentID   string            `bson:"agentId" json:"agentId"`
    Text      string            `bson:"text" json:"text"`
    Confidence float64          `bson:"confidence" json:"confidence"`
    Summary   ExtractedEntities `bson:"summary" json:"summary"`
    CreatedAt time.Time         `bson:"createdAt" json:"createdAt"`
}


type AiMessageRole string

const (
	AiMessageRoleSystem AiMessageRole = "SYSTEM" // internal system or instruction
	AiMessageRoleCALLER   AiMessageRole = "CALLER"   // outside caller/human, not USER
	AiMessageRoleUSER     AiMessageRole = "USER"     // business user
	AiMessageRoleAI     AiMessageRole = "AGENT"     // AI assistant voice agent
)

// AiTextMessage represents a single text payload in the conversation memory.
type AiTextMessage struct {
	Text string `bson:"text" json:"text"`
}

// AiMessageContentWrapper wraps various possible message contents (currently only text).
type AiMessageContentWrapper struct {
	Text *AiTextMessage `bson:"text,omitempty" json:"text,omitempty"`
}

// AiChatMessage represents one message in the voice agent’s memory context
// used to build prompt history for LLM summarization and response generation.
type AiChatMessage struct {
	ID        string                  `bson:"_id,omitempty" json:"id,omitempty"`
	Role      AiMessageRole           `bson:"role" json:"role"`
	Content   AiMessageContentWrapper `bson:"content" json:"content"`
	CreatedAt time.Time               `bson:"createdAt" json:"createdAt"`
}
