package update_agent

import (
	Agent "sf1/voice-agent/backend/models"
)

type Request struct {
	AgentID   string                  `json:"agentId"`
	Greeting  *string                 `json:"greeting,omitempty"`
	Settings  *SettingsInput          `json:"settings,omitempty"`
	ElevenLabs *ElevenLabsConfigInput `json:"elevenLabs,omitempty"`
}

type SettingsInput struct {
	MaxSingleCallDuration *int `json:"maxSingleCallDuration,omitempty"`
}

type ElevenLabsConfigInput struct {
	VoiceID  *string `json:"voiceId,omitempty"`
}

type Response struct {
	Agent Agent.Agent `json:"agent"`
}

