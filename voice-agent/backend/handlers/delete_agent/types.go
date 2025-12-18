package delete_agent

type Request struct {
	AgentID string `json:"agentId"`
}

type Response struct {
	Success bool `json:"success"`
}

