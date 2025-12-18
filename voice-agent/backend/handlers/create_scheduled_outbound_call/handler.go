package create_scheduled_outbound_call

import (
	"context"
	"encoding/json"
	"time"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.create_scheduled_outbound_call" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}

	// Validate required fields
	if req.AgentID == "" {
		return nil, common.InvalidParams("agentId is required")
	}
	if req.To == "" {
		return nil, common.InvalidParams("to (phone number) is required")
	}
	if req.ScheduledAt == "" {
		return nil, common.InvalidParams("scheduledAt is required")
	}

	// Parse scheduled time from ISO 8601 format
	scheduledTime, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		return nil, common.InvalidParams("invalid scheduledAt format, expected RFC3339")
	}

	// Validate scheduled time is in the future
	if scheduledTime.Before(time.Now()) {
		return nil, common.InvalidParams("scheduledAt must be in the future")
	}

	// Get store and user credentials
	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	creds := httpmw.UserCredentialsFromContext(ctx)
	if creds == nil {
		return nil, common.Unauthenticated("missing or invalid auth token")
	}

	// Get user ID
	user, err := httpmw.GetDefaultPersonalUser(ctx)
	if err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	// Create call record
	agStore := Agent.NewStore(store.Database())
	call := &Agent.Call{
		AgentID:     req.AgentID,
		Direction:   "OUT",
		To:          req.To,
		Status:      "SCHEDULED",
		ScheduledAt: &scheduledTime,
		UserID:      user.ID,
		CreatedBy:   user.ID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Set optional fields
	if req.Purpose != nil {
		call.Purpose = *req.Purpose
	}
	if req.Instructions != nil {
		call.Instructions = *req.Instructions
	}
	if req.MaxDuration != nil {
		call.MaxDuration = req.MaxDuration
	}

	// Save to database
	id, err := Agent.CreateScheduledOutboundCall(ctx, agStore, call)
	if err != nil {
		return nil, common.InternalError("failed to create scheduled call: " + err.Error())
	}

	return Response{CallID: id, Status: call.Status}, nil
}

func (h *Handler) Documentation() string {
	return "Create a scheduled outbound call."
}
