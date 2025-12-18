package list_calls

import (
    "context"
    "encoding/json"

    "sf1/api/httpmw"
    "sf1/api/rpc/common"
    Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_calls" }

type Request struct {
    AgentID string `json:"agentId"`
    First   int64  `json:"first"`
    After   string `json:"after"`
}

type Response struct {
    Items []Agent.Call `json:"items"`
    Next  string        `json:"nextCursor,omitempty"`
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
    var req Request
    if err := json.Unmarshal(params, &req); err != nil {
        return nil, common.InvalidParams("invalid params")
    }
    if req.AgentID == "" { return nil, common.InvalidParams("agentId is required") }
    if req.First <= 0 { req.First = 25 }
    store := httpmw.StoreFromContext(ctx)
    if store == nil { return nil, common.InternalError("store not available") }

    agStore := Agent.NewStore(store.Database())
    calls, err := Agent.ListCallsByAgent(ctx, agStore, req.AgentID, req.First, req.After)
    if err != nil { return nil, common.InternalError("failed to list calls") }
    
    // Ensure we always return an array, never null
    if calls == nil {
        calls = []Agent.Call{}
    }
    
    next := ""
    if len(calls) == int(req.First) {
        next = calls[len(calls)-1].ID
    }
    return Response{Items: calls, Next: next}, nil
}

func (h *Handler) Documentation() string { return "List calls for an agent" }
