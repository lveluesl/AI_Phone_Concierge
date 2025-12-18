package upsert_faq

import (
	"context"
	"encoding/json"
	"time"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.upsert_faq" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}
	if req.AgentID == "" || req.Question == "" || req.Answer == "" {
		return nil, common.InvalidParams("agentId, question and answer are required")
	}

	if httpmw.UserCredentialsFromContext(ctx) == nil {
		return nil, common.Unauthenticated("missing or invalid auth token")
	}
	// Ensure user has access (reuse GetDefaultPersonalUser ensures auth context loads user)
	if _, err := httpmw.GetDefaultPersonalUser(ctx); err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	f := &Agent.FAQ{
		AgentID:  req.AgentID,
		Question: req.Question,
		Variants: req.Variants,
		Answer:   req.Answer,
	}
	if req.ID != nil && *req.ID != "" {
		f.ID = *req.ID
	}

	agStore := Agent.NewStore(store.Database())
	id, err := Agent.UpsertFAQ(ctx, agStore, f)
	if err != nil {
		return nil, common.InternalError("failed to upsert faq")
	}
	return Response{FAQID: id, UpdatedAt: time.Now().Format(time.RFC3339)}, nil
}

func (h *Handler) SampleParams() json.RawMessage {
	b, _ := json.Marshal(Request{AgentID: "a1", Question: "hours?", Variants: []string{"when open"}, Answer: "9-5"})
	return b
}

func (h *Handler) Documentation() string { return "Create or update a FAQ for an agent." }
