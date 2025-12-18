package get_call

import (
    "context"
    "encoding/json"

    "sf1/api/httpmw"
    "sf1/api/rpc/common"
    Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.get_call" }

type Request struct { CallID string `json:"callId"` }

type CallWithSummary struct {
	Agent.Call
	SummaryText string `json:"summaryText,omitempty"`
}

type Response struct { Call CallWithSummary `json:"call"` }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
    var req Request
    if err := json.Unmarshal(params, &req); err != nil {
        return nil, common.InvalidParams("invalid params")
    }
    if req.CallID == "" { return nil, common.InvalidParams("callId is required") }
    store := httpmw.StoreFromContext(ctx)
    if store == nil { return nil, common.InternalError("store not available") }
    
	agStore := Agent.NewStore(store.Database())
    call, err := Agent.GetCallByID(ctx, agStore, req.CallID)
    if err != nil { return nil, common.InternalError("failed to get call") }
    
    // Load summary if it exists
    callWithSummary := CallWithSummary{Call: *call}
    if call.SummaryID != nil && *call.SummaryID != "" {
        summary, err := Agent.GetCallSummaryByCallID(ctx, agStore, req.CallID)
        if err == nil && summary != nil {
            callWithSummary.SummaryText = summary.Text
        }
    }
    
    return Response{Call: callWithSummary}, nil
}

func (h *Handler) Documentation() string { return "Get call by id" }
