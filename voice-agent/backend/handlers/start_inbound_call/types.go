package start_inbound_call

type Request struct {
    AgentID string `json:"agentId"`
    From    string `json:"from"`
    To      string `json:"to"`
}

type Response struct {
    CallID string `json:"callId"`
    Status string `json:"status"`
}
