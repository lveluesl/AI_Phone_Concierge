package get_call_summary

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

type Request struct {
	CallID string `json:"callId"`
}

type Response struct {
	Summary *Agent.CallSummary `json:"summary,omitempty"`
}

func (h *Handler) Method() string { return "Agent.get_call_summary" }

func (h *Handler) Documentation() string {
	return "Get call summary by callId. Returns null if no summary exists."
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}
	if req.CallID == "" {
		return nil, common.InvalidParams("callId is required")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	agStore := Agent.NewStore(store.Database())
	summary, err := Agent.GetCallSummaryByCallID(ctx, agStore, req.CallID)
	if err != nil {
		// Return empty response if summary not found
		return Response{Summary: nil}, nil
	}

	return Response{Summary: summary}, nil
}
