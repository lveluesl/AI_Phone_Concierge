package generate_ai_phone_response

import (
	"context"
	"encoding/json"
	"time"

	"sf1/api/httpmw"
	Agent "sf1/voice-agent/backend/models"
	"sf1/api/rpc/common"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.generate_ai_response" }

func (h *Handler) Documentation() string {
	return "Generate AI phone response or summary (delegated to Agent model layer)."
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams(err.Error())
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}
	agStore := Agent.NewStore(store.Database())

	start := time.Now()

	reply, summary, err := Agent.GenerateAIResponse(ctx, agStore, req.Operation, req.Text, req.Memory)
	if err != nil {
		return nil, common.InternalError(err.Error())
	}

	resp := Response{
		Message: Agent.AiChatMessage{
			Role: Agent.AiMessageRoleCALLER,
			Content: Agent.AiMessageContentWrapper{
				Text: &Agent.AiTextMessage{Text: req.Text},
			},
			CreatedAt: time.Now(),
		},
		Reply:            *reply,
		Summary:          summary,
		GenerationTimeMs: time.Since(start).Milliseconds(),
		UsedFallback:     false,
	}

	return resp, nil
}
