package check_pro_requirement

// Input for the Agent.check_pro_requirement method.
type Request struct {
	// No parameters needed - checks current user
}

// Output for the Agent.check_pro_requirement method.
type Response struct {
	HasProSubscription bool   `json:"hasProSubscription"`
	Message            string `json:"message"`
}

