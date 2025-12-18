package create_Agent_subscription

// Input for the Agent.create_subscription method.
type Request struct {
	PlanType string `json:"planType"` // "monthly" or "annual"
}

// Output for the Agent.create_subscription method.
type Response struct {
	CheckoutURL string `json:"checkoutUrl"`
	SessionID   string `json:"sessionId"`
}
