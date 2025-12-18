package create_Agent_subscription

import (
	"context"
	"encoding/json"
	"fmt"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"

	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.create_subscription" }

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

	// Check if user already has an active voice agent subscription
	existingSubscription, err := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, agStore, user.ID)
	if err == nil && existingSubscription != nil {
		return nil, common.InvalidParams("voice agent subscription already active")
	}
	if err != nil && err != mongo.ErrNoDocuments {
		return nil, common.InternalError("failed to check existing subscription")
	}

	// Create Stripe checkout session
	stripeClient, err := NewStripeClient()
	if err != nil {
		return nil, common.InternalError(fmt.Sprintf("failed to create Stripe client: %v", err))
	}

	// Default to monthly if not specified
	planType := req.PlanType
	if planType == "" {
		planType = "monthly"
	}

	session, err := stripeClient.CreateVoiceAgentCheckoutSession(ctx, user.ID, user.Email, planType)
	if err != nil {
		return nil, common.InternalError(fmt.Sprintf("failed to create checkout session: %v", err))
	}

	// Convert to response format
	response := Response{
		CheckoutURL: session.URL,
		SessionID:   session.ID,
	}

	return response, nil
}

// SampleParams implements optional SampleProvider for documentation/UI.
func (h *Handler) SampleParams() json.RawMessage {
	sample := Request{}
	b, _ := json.Marshal(sample)
	return b
}

// Documentation implements optional DocumentationProvider for console UI.
func (h *Handler) Documentation() string {
	return `Create Voice Agent Subscription - creates a Stripe checkout session for voice agent subscription.

This handler creates a Stripe checkout session for the voice agent subscription ($0.25/month base + $0.02/minute usage).

Prerequisites:
- User must not already have an active voice agent subscription

Authentication: Required (Bearer token)

Parameters: None

Returns:
- checkoutUrl (string): URL to redirect the user to complete payment
- sessionId (string): Stripe checkout session ID for tracking

Example:
{
  "method": "Agent.create_subscription",
  "params": {}
}

Workflow:
1. Backend creates Stripe checkout session
2. Frontend redirects user to checkoutUrl
3. User completes payment on Stripe
4. Stripe webhook activates voice agent subscription
5. User can now create voice agents`
}
