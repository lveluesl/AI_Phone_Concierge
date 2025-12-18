package create_pro_subscription

import (
	"context"
	"encoding/json"
	"fmt"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.create_pro_subscription" }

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

	// Check if user already has PRO subscription
	if user.SubscriptionStatus != nil && *user.SubscriptionStatus == "PRO" {
		return nil, common.InvalidParams("user already has PRO subscription")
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

	session, err := stripeClient.CreateProCheckoutSession(ctx, user.ID, user.Email, planType)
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
	return `Create PRO Subscription - creates a Stripe checkout session for PRO subscription.

This handler creates a Stripe checkout session for the PRO subscription.

Prerequisites:
- User must not already have an active PRO subscription

Authentication: Required (Bearer token)

Parameters: None

Returns:
- checkoutUrl (string): URL to redirect the user to complete payment
- sessionId (string): Stripe checkout session ID for tracking

Example:
{
  "method": "Agent.create_pro_subscription",
  "params": {}
}

Workflow:
1. Backend creates Stripe checkout session
2. Frontend redirects user to checkoutUrl
3. User completes payment on Stripe
4. Stripe webhook updates user subscription status
5. User can now subscribe to Voice Agent features`
}
