package get_agent

import (
    "context"
    "encoding/json"

    "sf1/api/httpmw"
    "sf1/api/rpc/common"
    Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.get_agent" }

type Request struct {
    AgentID string `json:"agentId"`
}

type Response struct {
    Agent *Agent.Agent `json:"agent"`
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
    agent, err := Agent.GetAgentByID(ctx, agStore, req.AgentID)
    if err != nil {
        return nil, common.InternalError("failed to get agent")
    }
    return Response{Agent: agent}, nil
}

func (h *Handler) Documentation() string { return "Get agent by id" }

