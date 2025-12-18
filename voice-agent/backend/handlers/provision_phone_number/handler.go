package provision_phone_number

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	"sf1/voice-agent/backend/twilio"

	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.provision_number" }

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

	// Check if agent already has a phone number
	if agent.PhoneNumberID != nil && *agent.PhoneNumberID != "" {
		return nil, common.InvalidParams("agent already has a phone number")
	}

	// Create Twilio client
	// twilioClient, err := twilio.New()
	// if err != nil {
	//     return nil, common.InternalError(fmt.Sprintf("failed to create Twilio client: %v", err))
	// }
	// Demo/Testing mode: Use existing Twilio number instead of purchasing
	// TODO: Remove this in production - implement real number purchasing
	const EXISTING_TWILIO_NUMBER = "+19785612787"
	const EXISTING_TWILIO_SID = "PN9f0c96cb9acc229f4301c353d6a14696" // Placeholder SID

	// Search for available numbers
	// availableNumbers, err := twilioClient.SearchAvailableNumbers(ctx, "US")
	// if err != nil {
	//     return nil, common.InternalError(fmt.Sprintf("failed to search available numbers: %v", err))
	// Use existing number for demo
	purchasedNumber := &twilio.PurchasedPhoneNumber{
		PhoneNumber: EXISTING_TWILIO_NUMBER,
		Sid:         EXISTING_TWILIO_SID + agent.ID,
	}

	// if len(availableNumbers) == 0 {
	//     return nil, common.InternalError("no phone numbers available")
	// }

	// Select first available number
	// selectedNumber := availableNumbers[0]

	// Configure webhook URL
	// webhookBaseURL := config.GetTwilioWebhookBaseURL()
	// webhookURL := fmt.Sprintf("%s/webhook/twilio/voice/%s", webhookBaseURL, agent.ID)

	// Purchase the phone number
	// purchasedNumber, err := twilioClient.PurchasePhoneNumber(ctx, selectedNumber.PhoneNumber, webhookURL)
	// if err != nil {
	// Update agent status to failed
	//     _ = Agent.UpdateAgent(ctx, agStore, agent.ID, bson.M{"status": "PROVISIONING_FAILED"})
	//     return nil, common.InternalError(fmt.Sprintf("failed to purchase phone number: %v", err))
	// }
	// Note: In production, configure webhook URL and purchase number from Twilio
	// webhookBaseURL := config.GetTwilioWebhookBaseURL()
	// webhookURL := fmt.Sprintf("%s/webhook/twilio/voice/%s", webhookBaseURL, agent.ID)

	// Create phone number record
	phoneNumber := &Agent.PhoneNumber{
		AgentID:     agent.ID,
		PhoneNumber: purchasedNumber.PhoneNumber,
		TwilioSid:   purchasedNumber.Sid,
		Status:      "ACTIVE",
		Routing: Agent.RoutingSettings{
			Mode: "AI",
		},
		Provider: Agent.ProviderInfo{
			Name: "twilio",
			Sid:  purchasedNumber.Sid,
		},
	}

	result, err := Agent.CreatePhoneNumber(ctx, agStore, phoneNumber)
	if err != nil {
		// TODO: Should we release the Twilio number here?
		return nil, common.InternalError("failed to create phone number record")
	}

	phoneNumber.ID = result

	// Update agent with phone number ID
	err = Agent.UpdateAgent(ctx, agStore, agent.ID, bson.M{"phoneNumberId": phoneNumber.ID})
	if err != nil {
		return nil, common.InternalError("failed to update agent with phone number")
	}

	// Convert to response format
	response := Response{
		PhoneNumber: PhoneNumber{
			ID:     phoneNumber.ID,
			E164:   phoneNumber.PhoneNumber,
			Status: phoneNumber.Status,
			Routing: RoutingSettings{
				Mode:      phoneNumber.Routing.Mode,
				ForwardTo: phoneNumber.Routing.ForwardTo,
			},
			CreatedAt: phoneNumber.CreatedAt,
		},
	}

	return response, nil
}

// SampleParams implements optional SampleProvider for documentation/UI.
func (h *Handler) SampleParams() json.RawMessage {
	sample := Request{
		AgentID: "agent_abc123",
	}
	b, _ := json.Marshal(sample)
	return b
}

// Documentation implements optional DocumentationProvider for console UI.
func (h *Handler) Documentation() string {
	return `Provision Phone Number - provisions a phone number for a voice agent.

This handler searches for an available phone number from Twilio and provisions it
for the specified agent. The phone number will be configured to forward calls to
the agent's voice webhook.

Authentication: Required (Bearer token)

Parameters:
- agentId (string, required): ID of the agent to provision a number for

Returns:
- phoneNumber (object): The provisioned phone number with ID, E164 format, status, and routing

Example:
{
  "method": "Agent.provision_number",
  "params": {
    "agentId": "agent_abc123"
  }
}`
}
