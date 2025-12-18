package create_agent

import (
    Agent "sf1/voice-agent/backend/models"
)

type Request struct {
    Name     string `json:"name"`
    Greeting string `json:"greeting"`
    // Optional per-agent TTS configuration (ElevenLabs)
    ElevenLabs *ElevenLabsConfigInput `json:"elevenLabs,omitempty"`
}

type Response struct {
    Agent Agent.Agent `json:"agent"`
}

// ElevenLabsConfigInput mirrors the subset of AgentElevenLabsTTS we allow clients to set via RPC.
type ElevenLabsConfigInput struct {
    APIKey       *string                         `json:"apiKey,omitempty"`
    VoiceID      string                          `json:"voiceId,omitempty"`
    ModelID      string                          `json:"modelId,omitempty"`
    OutputFormat string                          `json:"outputFormat,omitempty"`
    VoiceSettings *ElevenLabsVoiceSettingsInput  `json:"voiceSettings,omitempty"`
}

type ElevenLabsVoiceSettingsInput struct {
    Stability       *float64 `json:"stability,omitempty"`
    SimilarityBoost *float64 `json:"similarityBoost,omitempty"`
    Style           *float64 `json:"style,omitempty"`
    Speed           *float64 `json:"speed,omitempty"`
    UseSpeakerBoost *bool    `json:"useSpeakerBoost,omitempty"`
}

// buildAgentFromRequest creates a Agent.Agent from the incoming request and user id.
func buildAgentFromRequest(userID string, req Request) *Agent.Agent {
    a := &Agent.Agent{
        UserID:              userID,
        Name:                req.Name,
        Greeting:            req.Greeting,
        Status:              "ACTIVE",
        Settings:            Agent.AgentSettings{MaxSingleCallDuration: 30},
    }
    if req.ElevenLabs != nil {
        a.ElevenLabs = &Agent.AgentElevenLabsTTS{
            APIKey:       req.ElevenLabs.APIKey,
            VoiceID:      req.ElevenLabs.VoiceID,
            ModelID:      req.ElevenLabs.ModelID,
            OutputFormat: req.ElevenLabs.OutputFormat,
        }
        if req.ElevenLabs.VoiceSettings != nil {
            a.ElevenLabs.VoiceSettings = &Agent.AgentElevenLabsVoiceSettings{
                Stability:       req.ElevenLabs.VoiceSettings.Stability,
                SimilarityBoost: req.ElevenLabs.VoiceSettings.SimilarityBoost,
                Style:           req.ElevenLabs.VoiceSettings.Style,
                Speed:           req.ElevenLabs.VoiceSettings.Speed,
                UseSpeakerBoost: req.ElevenLabs.VoiceSettings.UseSpeakerBoost,
            }
        }
    }
    return a
}


