package create_scheduled_outbound_call

type Request struct {
	AgentID      string  `json:"agentId"`
	To           string  `json:"to"`          // Phone number to call
	ScheduledAt  string  `json:"scheduledAt"` // ISO 8601 datetime string
	Purpose      *string `json:"purpose,omitempty"`
	Instructions *string `json:"instructions,omitempty"`
	MaxDuration  *int    `json:"maxDuration,omitempty"` // Max duration in seconds
}

type Response struct {
	CallID string `json:"callId"`
	Status string `json:"status"`
}
