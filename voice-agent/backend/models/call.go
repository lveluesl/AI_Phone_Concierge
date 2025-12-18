package models

import "time"

// Call represents an inbound or outbound call handled by an Agent.
type Call struct {
	ID            string     `bson:"_id" json:"id"`
	TwilioCallSid string     `bson:"twilioCallSid" json:"twilioCallSid"`
	AgentID       string     `bson:"agentId" json:"agentId"`
	UserID        string     `bson:"userId" json:"userId"`
	CreatedBy     string     `bson:"createdBy" json:"createdBy"`
	CreatedAt     time.Time  `bson:"createdAt" json:"createdAt"`
	Purpose       string     `bson:"purpose,omitempty" json:"purpose,omitempty"`
	Instructions  string     `bson:"instructions,omitempty" json:"instructions,omitempty"`
	ScheduledAt   *time.Time `bson:"scheduledAt,omitempty" json:"scheduledAt,omitempty"`
	MaxDuration   *int       `bson:"maxDuration,omitempty" json:"maxDuration,omitempty"` // Max duration in seconds for scheduled calls
	Attempts      int        `bson:"attempts,omitempty" json:"attempts,omitempty"`       // Number of attempts made for outbound calls
	MaxAttempts   int        `bson:"maxAttempts,omitempty" json:"maxAttempts,omitempty"` // Maximum number of attempts for outbound calls
	CostPerUnit   float64    `bson:"costPerUnit,omitempty" json:"costPerUnit,omitempty"`

	Status string `bson:"status" json:"status"` // SCHEDULED|RINGING|IN_PROGRESS|COMPLETED|FAILED

	Direction string     `bson:"direction" json:"direction"` // IN|OUT
	From      string     `bson:"from,omitempty" json:"from,omitempty"`
	To        string     `bson:"to,omitempty" json:"to,omitempty"`
	StartedAt *time.Time `bson:"startedAt,omitempty" json:"startedAt,omitempty"`
	EndedAt   *time.Time `bson:"endedAt,omitempty" json:"endedAt,omitempty"`
	DurationS *int       `bson:"durationSec,omitempty" json:"durationSec,omitempty"`

	// Billing fields (calculated when call ends)
	BilledMinutes *int     `bson:"billedMinutes,omitempty" json:"billedMinutes,omitempty"` // Billed minutes (rounded up, minimum 1)
	BilledCost    *float64 `bson:"billedCost,omitempty" json:"billedCost,omitempty"`       // Billed cost in USD

	Consent      *string `bson:"consent,omitempty" json:"consent,omitempty"` // GRANTED|DENIED|UNKNOWN
	RecordingURL *string `bson:"recordingUrl,omitempty" json:"recordingUrl,omitempty"`

	SummaryID     *string   `bson:"summaryId,omitempty" json:"summaryId,omitempty"`
	HasTranscript bool      `bson:"hasTranscript,omitempty" json:"hasTranscript,omitempty"`
	TranscriptID  *string   `bson:"transcriptId,omitempty" json:"transcriptId,omitempty"`
	UpdatedAt     time.Time `bson:"updatedAt" json:"updatedAt"`
}
