package finalize_transcript

import (
	"context"
	"encoding/json"
	"fmt"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

// Handler implements the RPC endpoint "Agent.finalize_transcript".
type Handler struct{}

func (h *Handler) Method() string { return "Agent.finalize_transcript" }

func (h *Handler) Documentation() string {
	return "Finalize a transcript for a completed call."
}

// Handle finalizes a call transcript and triggers summarize_call RPC.
func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	// Retrieve store from context.
	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}
	agStore := Agent.NewStore(store.Database())
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams(fmt.Sprintf("invalid params: %v", err))
	}

	// Validate input.
	if req.CallID == "" {
		return nil, common.InternalError("missing callId")
	}

	// ✅ Delegate to model layer
	tid, err := Agent.FinalizeTranscript(ctx, agStore, req.CallID)
	if err != nil {
		return nil, common.InternalError(err.Error())
	}

	return &Response{
		OK:           true,
		TranscriptID: tid,
	}, nil
}
