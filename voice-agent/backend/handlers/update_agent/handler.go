package update_agent

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.update_agent" }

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

	// Find agent and verify ownership
	agent, err := Agent.GetAgentByID(ctx, agStore, req.AgentID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, common.InvalidParams("agent not found")
		}
		return nil, common.InternalError("failed to get agent")
	}

	if agent.UserID != user.ID {
		return nil, common.PermissionDenied("agent does not belong to user")
	}

	// Build update document
	update := bson.M{}
	if req.Greeting != nil {
		update["greeting"] = *req.Greeting
	}

	// Handle Settings updates
	if req.Settings != nil {
		if req.Settings.MaxSingleCallDuration != nil {
			update["settings.maxSingleCallDuration"] = *req.Settings.MaxSingleCallDuration
		}
	}

	// Handle ElevenLabs config updates
	if req.ElevenLabs != nil {
		if agent.ElevenLabs == nil {
			agent.ElevenLabs = &Agent.AgentElevenLabsTTS{}
		}
		if req.ElevenLabs.VoiceID != nil {
			update["elevenLabs.voiceId"] = *req.ElevenLabs.VoiceID
		}
	}

	if len(update) == 0 {
		return nil, common.InvalidParams("no fields to update")
	}

	// Update the agent
	if err := Agent.UpdateAgent(ctx, agStore, req.AgentID, update); err != nil {
		return nil, common.InternalError("failed to update agent")
	}

	// Fetch updated agent
	updatedAgent, err := Agent.GetAgentByID(ctx, agStore, req.AgentID)
	if err != nil {
		return nil, common.InternalError("failed to get updated agent")
	}

	return Response{Agent: *updatedAgent}, nil
}

func (h *Handler) Documentation() string {
	return `Update Agent - updates fields of an existing voice agent.

Authentication: Required (Bearer token)

Parameters:
- agentId (string, required): ID of the agent to update
- greeting (string, optional): New greeting message
- elevenLabs.voiceId (string, optional): ElevenLabs voice ID to use

Returns:
- agent (object): The updated agent object

Example:
{
  "method": "Agent.update_agent",
  "params": {
    "agentId": "agent123",
    "greeting": "Hello! Thank you for calling. How can I help you?",
    "elevenLabs": {
      "voiceId": "JBFqnCBsd6RMkjVDRZzb"
    }
  }
}`
}

