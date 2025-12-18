package provision_phone_number

import "time"

// Input for the Agent.provision_number method.
type Request struct {
	AgentID string `json:"agentId"`
}

// Output for the Agent.provision_number method.
type Response struct {
	PhoneNumber PhoneNumber `json:"phoneNumber"`
}

// The provisioned phone number.
type PhoneNumber struct {
	ID          string          `json:"id"`
	E164        string          `json:"e164"`
	Status      string          `json:"status"`
	Routing     RoutingSettings `json:"routing"`
	CreatedAt   time.Time       `json:"createdAt"`
}

// Define how calls are routed
type RoutingSettings struct {
	Mode      string  `json:"mode"`
	ForwardTo *string `json:"forwardTo,omitempty"`
}

