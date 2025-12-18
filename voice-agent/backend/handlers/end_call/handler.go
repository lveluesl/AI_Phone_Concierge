package end_call

import (
	"context"
	"fmt"
	"encoding/json"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)


type Handler struct{}

func (h *Handler) Method() string { return "Agent.end_call" }

func (h *Handler) Documentation() string { return "End a call record (webhook entrypoint)." }

// Handler marks a call as completed and sets the end timestamp.
func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams(fmt.Sprintf("invalid params: %v", err))
	}
	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}
	agStore := Agent.NewStore(store.Database())

	if req.CallID == "" {
		return nil, common.InternalError("missing callId")
	}

	if err := Agent.EndCall(ctx, agStore, req.CallID); err != nil {
		return nil, common.InternalError(err.Error())
	}

	return &Response{OK: true}, nil
}
