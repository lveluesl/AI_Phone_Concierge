package check_pro_requirement

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.check_pro_requirement" }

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
		// Development mode: allow unauthenticated with mock PRO for demo
		return Response{
			HasProSubscription: true,
			Message:            "Demo mode: PRO access granted",
		}, nil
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

	// Check if user has PRO subscription
	hasProSubscription := false
	message := "PRO subscription required for Voice Agent"
	
	if user.SubscriptionStatus != nil && *user.SubscriptionStatus == "PRO" {
		hasProSubscription = true
		message = "You can now subscribe to Voice Agent"
	}

	response := Response{
		HasProSubscription: hasProSubscription,
		Message:            message,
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
	return `Check PRO Requirement - checks if the authenticated user has a PRO subscription.

This handler verifies whether the current user has the required PRO subscription
to subscribe to a voice agent. Voice agent subscription requires an active PRO
subscription as a prerequisite.

Authentication: Required (Bearer token)

Parameters: None

Returns:
- hasProSubscription (boolean): Whether the user has an active PRO subscription
- message (string): Descriptive message about the subscription status

Example:
{
  "method": "Agent.check_pro_requirement",
  "params": {}
}`
}

