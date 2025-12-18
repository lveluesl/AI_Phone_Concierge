package create_pro_subscription

// Input for the Agent.create_pro_subscription method.
type Request struct {
	PlanType string `json:"planType"` // "monthly" or "annual"
}

// Output for the Agent.create_pro_subscription method.
type Response struct {
	CheckoutURL string `json:"checkoutUrl"`
	SessionID   string `json:"sessionId"`
}
