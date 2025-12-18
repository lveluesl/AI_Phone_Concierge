package list_agents

import (
	"encoding/json"
	Agent "sf1/voice-agent/backend/models"
)

type Request struct {
	// No parameters needed
}

// AgentWithPhone extends Agent with phone number information
// This struct embeds Agent fields and adds phoneNumber
type AgentWithPhone struct {
	Agent.Agent
	PhoneNumber *string `json:"phoneNumber,omitempty"` // E164 format
}

// MarshalJSON custom marshaling to flatten the structure
func (a AgentWithPhone) MarshalJSON() ([]byte, error) {
	// Marshal the embedded Agent first
	agentBytes, err := json.Marshal(a.Agent)
	if err != nil {
		return nil, err
	}
	
	// Parse it as a map
	var result map[string]interface{}
	if err := json.Unmarshal(agentBytes, &result); err != nil {
		return nil, err
	}
	
	// Add phoneNumber if present
	if a.PhoneNumber != nil {
		result["phoneNumber"] = *a.PhoneNumber
	}
	
	return json.Marshal(result)
}

type Response struct {
	Agents []AgentWithPhone `json:"agents"`
}

