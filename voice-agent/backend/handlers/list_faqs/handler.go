package list_faqs

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_faqs" }

type Request struct {
	AgentID string `json:"agentId"`
}

type Response struct {
	Items []Agent.FAQ `json:"items"`
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}
	if req.AgentID == "" {
		return nil, common.InvalidParams("agentId is required")
	}
	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	agStore := Agent.NewStore(store.Database())
	faqs, err := Agent.ListFAQsByAgent(ctx, agStore, req.AgentID)
	if err != nil {
		return nil, common.InternalError("failed to list faqs")
	}
	return Response{Items: faqs}, nil
}

func (h *Handler) Documentation() string {
	return "List FAQs for an agent"
}
