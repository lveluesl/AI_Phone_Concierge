package models

import "time"

// FAQ represents agent-specific question-answer pairs.
type FAQ struct {
	ID        string    `bson:"_id" json:"id"`
	AgentID   string    `bson:"agentId" json:"agentId"`
	Question  string    `bson:"question" json:"question"`
	Variants  []string  `bson:"variants" json:"variants"`
	Answer    string    `bson:"answer" json:"answer"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
	// Optional semantic index reference
	EmbeddingVectorID *string `bson:"embeddingVectorId,omitempty" json:"embeddingVectorId,omitempty"`
}
