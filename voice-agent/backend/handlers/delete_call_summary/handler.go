package delete_call_summary

import (
	"context"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
)

type Handler struct{}

type Request struct {
	CallID string `json:"callId"`
}

type Response struct {
	Success bool `json:"success"`
}

func (h *Handler) Method() string { return "Agent.delete_call_summary" }

func (h *Handler) Documentation() string {
	return "Delete call summary by callId. Allows users to clear existing summaries."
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

	// Delete all summaries for this call ID
	_, err := agStore.CallSummaries().DeleteMany(ctx, bson.M{"callId": req.CallID})
	if err != nil {
		return nil, common.InternalError("failed to delete call summary")
	}

	return Response{Success: true}, nil
}
