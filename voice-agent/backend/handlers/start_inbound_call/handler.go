package start_inbound_call

import (
    "context"
    "encoding/json"

    "sf1/api/httpmw"
    "sf1/api/rpc/common"
    Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.start_inbound_call" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
    var req Request
    if err := json.Unmarshal(params, &req); err != nil {
        return nil, common.InvalidParams("invalid params")
    }
    if req.AgentID == "" || req.From == "" {
        return nil, common.InvalidParams("agentId and from are required")
    }
    store := httpmw.StoreFromContext(ctx)
    if store == nil { return nil, common.InternalError("store not available") }
    call := &Agent.Call{AgentID: req.AgentID, Direction: "IN", From: req.From, To: req.To, Status: "RINGING"}
    
	agStore := Agent.NewStore(store.Database())
    id, err := Agent.CreateInboundCall(ctx, agStore, call)
    if err != nil { return nil, common.InternalError("failed to create call") }
    return Response{CallID: id, Status: call.Status}, nil
}

func (h *Handler) Documentation() string { return "Start an inbound call record (webhook entrypoint)." }
