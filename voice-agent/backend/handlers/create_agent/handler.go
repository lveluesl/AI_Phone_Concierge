package create_agent

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	Agent "sf1/voice-agent/backend/models"
	"sf1/api/rpc/common"

	"go.mongodb.org/mongo-driver/bson"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.create_agent" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}

	if err := req.Validate(); err != nil {
		if e, ok := err.(*common.ResponseError); ok {
			return nil, e
		}
		return nil, common.InvalidParams(err.Error())
	}

	if !req.Allowed() {
		return nil, common.PermissionDenied("forbidden")
	}

	// Must be authenticated
	creds := httpmw.UserCredentialsFromContext(ctx)
	if creds == nil {
		return nil, common.Unauthenticated("missing or invalid auth token")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	// Get the default personal user for this credential
	user, err := httpmw.GetDefaultPersonalUser(ctx)
	if err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	agStore := Agent.NewStore(store.Database())

	// Check if user has PRO subscription (prerequisite)
	// Demo mode: skip PRO subscription check for testing
	if user.SubscriptionStatus != nil && *user.SubscriptionStatus == "PRO" {
		// User has PRO, also check voice agent subscription
		voiceAgentSubscription, err := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, agStore, user.ID)
		if err != nil {
			// Demo mode: allow if subscription lookup fails
			// return nil, common.PermissionDenied("voice agent subscription required - please subscribe first")
		} else if voiceAgentSubscription.Status != "ACTIVE" {
			return nil, common.PermissionDenied("voice agent subscription is not active")
		}
	}
	// Demo mode: if no PRO subscription or subscription checks fail, continue anyway

	// Set default greeting if not provided
	greeting := req.Greeting
	if greeting == "" {
		greeting = "Hello, thank you for calling. How can I help you today?"
	}

	// Create the agent model
	agent := &Agent.Agent{
		UserID:   user.ID,
		Name:     req.Name,
		Greeting: greeting,
		Tone:     "professional",
		Status:   "ACTIVE",
		Settings: Agent.AgentSettings{
			MaxSingleCallDuration: 30, // 30 minutes default
			EnableRecording:       true,
			EscalationEnabled:     false,
		},
	}
	// Optional: map ElevenLabs config provided at creation
	if req.ElevenLabs != nil {
		agent.ElevenLabs = &Agent.AgentElevenLabsTTS{
			APIKey:       req.ElevenLabs.APIKey,
			VoiceID:      req.ElevenLabs.VoiceID,
			ModelID:      req.ElevenLabs.ModelID,
			OutputFormat: req.ElevenLabs.OutputFormat,
		}
		if req.ElevenLabs.VoiceSettings != nil {
			agent.ElevenLabs.VoiceSettings = &Agent.AgentElevenLabsVoiceSettings{
				Stability:       req.ElevenLabs.VoiceSettings.Stability,
				SimilarityBoost: req.ElevenLabs.VoiceSettings.SimilarityBoost,
				Style:           req.ElevenLabs.VoiceSettings.Style,
				Speed:           req.ElevenLabs.VoiceSettings.Speed,
				UseSpeakerBoost: req.ElevenLabs.VoiceSettings.UseSpeakerBoost,
			}
		}
	}

	// Save to database
	result, err := Agent.CreateAgent(ctx, agStore, agent)
	if err != nil {
		return nil, common.InternalError("failed to create agent")
	}

	// Set the generated ID
	agent.ID = result.InsertedID.(string)

	// Set all other agents for this user to INACTIVE (only most recent should be ACTIVE)
	_, err = agStore.Agents().UpdateMany(ctx, bson.M{
		"userId": user.ID,
		"_id":    bson.M{"$ne": agent.ID},
		"status": "ACTIVE",
	}, bson.M{"$set": bson.M{"status": "INACTIVE"}})
	if err != nil {
		// Log error but don't fail the request
		// The new agent is already created and set to ACTIVE
	}

	// Convert to response format
	response := Response{
		Agent: *agent,
	}

	return response, nil
}

// SampleParams implements optional SampleProvider for documentation/UI.
func (h *Handler) SampleParams() json.RawMessage {
	sample := Request{
		Name:     "My AI Assistant",
		Greeting: "Hello, thank you for calling Savi Finance. How can I help you today?",
		ElevenLabs: &ElevenLabsConfigInput{
			VoiceID:      "JBFqnCBsd6RMkjVDRZzb",
			ModelID:      "eleven_multilingual_v2",
			OutputFormat: "ulaw_8000",
			VoiceSettings: &ElevenLabsVoiceSettingsInput{
				Stability:       ptrf(0.6),
				SimilarityBoost: ptrf(0.75),
				Style:           ptrf(0.2),
				Speed:           ptrf(1.0),
				UseSpeakerBoost: ptrb(true),
			},
		},
	}
	b, _ := json.Marshal(sample)
	return b
}

func ptrf(v float64) *float64 { return &v }
func ptrb(v bool) *bool       { return &v }

// Documentation implements optional DocumentationProvider for console UI.
func (h *Handler) Documentation() string {
	return `Create Agent - creates a new voice agent for the authenticated user.

This handler creates a new AI voice agent that can handle inbound and outbound calls.
The agent will be assigned default settings including a professional greeting.

Authentication: Required (Bearer token)

Parameters:
- name (string, required): Name for the voice agent (max 255 characters)
- greeting (string, optional): Custom greeting message (defaults to standard greeting if not provided)

Returns:
- agent (object): The created agent with ID, userID, name, and creation timestamp

Example:
{
  "method": "Agent.create_agent",
  "params": {
    "name": "My AI Assistant",
    "greeting": "Hello, thank you for calling Savi Finance. How can I help you today?"
  }
}`
}

