
package models

import "time"

// An AI voice agent 
type Agent struct {
	ID                string               `bson:"_id" json:"id"`
	UserID            string               `bson:"userId" json:"userId"`
	Name              string               `bson:"name" json:"name"`
	Greeting          string               `bson:"greeting" json:"greeting"`
	AgentURL          *string              `bson:"agentUrl,omitempty" json:"agentUrl,omitempty"`
	TwilioCallbackURL *string              `bson:"twilioCallBackUrl,omitempty" json:"twilioCallBackUrl,omitempty"`
	Tone              string               `bson:"tone,omitempty" json:"tone,omitempty"` // professional, casual, friendly
	PhoneNumberID     *string              `bson:"phoneNumberId,omitempty" json:"phoneNumberId,omitempty"`
	Status            string               `bson:"status" json:"status"`                 // ACTIVE, INACTIVE, FAILED
	Settings          AgentSettings        `bson:"settings" json:"settings"`
	ElevenLabs        *AgentElevenLabsTTS  `bson:"elevenLabs,omitempty" json:"elevenLabs,omitempty"`
	CreatedAt         time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time            `bson:"updatedAt" json:"updatedAt"`
}

// Configuration for the agent
type AgentSettings struct {
	MaxSingleCallDuration int     `bson:"maxSingleCallDuration" json:"maxSingleCallDuration"` // in minutes
	EnableRecording       bool    `bson:"enableRecording" json:"enableRecording"`
	EscalationEnabled     bool    `bson:"escalationEnabled" json:"escalationEnabled"`
	EscalationNumber      *string `bson:"escalationNumber,omitempty" json:"escalationNumber,omitempty"`
}

// AgentElevenLabsTTS stores ElevenLabs-specific TTS configuration for an agent.
// API keys are sensitive; prefer using a platform-level key, and only allow per-agent override when Bring-Your-Own-Key is enabled.
type AgentElevenLabsTTS struct {
	// Optional per-agent override. If nil, fall back to platform/org key from config/env.
	APIKey        *string                      `bson:"apiKey,omitempty" json:"apiKey,omitempty"`
	VoiceID       string                       `bson:"voiceId,omitempty" json:"voiceId,omitempty"`
	ModelID       string                       `bson:"modelId,omitempty" json:"modelId,omitempty"`
	OutputFormat  string                       `bson:"outputFormat,omitempty" json:"outputFormat,omitempty"` // e.g. mp3_44100_128 or ulaw_8000
	VoiceSettings *AgentElevenLabsVoiceSettings `bson:"voiceSettings,omitempty" json:"voiceSettings,omitempty"`
}

// AgentElevenLabsVoiceSettings mirrors ElevenLabs voice_settings to allow per-agent tuning.
// See https://docs.elevenlabs.io/api-reference/text-to-speech
type AgentElevenLabsVoiceSettings struct {
	Stability       *float64 `bson:"stability,omitempty" json:"stability,omitempty"`             // 0..1
	SimilarityBoost *float64 `bson:"similarityBoost,omitempty" json:"similarityBoost,omitempty"` // 0..1
	Style           *float64 `bson:"style,omitempty" json:"style,omitempty"`                     // 0..1 (style exaggeration)
	Speed           *float64 `bson:"speed,omitempty" json:"speed,omitempty"`                     // defaults to 1.0
	UseSpeakerBoost *bool    `bson:"useSpeakerBoost,omitempty" json:"useSpeakerBoost,omitempty"`
}
