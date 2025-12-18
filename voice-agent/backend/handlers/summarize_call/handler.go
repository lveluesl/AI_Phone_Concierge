package summarize_call

import (
       "context"
       "fmt"
	"encoding/json"

       "sf1/api/models"
       Agent "sf1/voice-agent/backend/models"
       "sf1/api/rpc/common"
       "sf1/api/httpmw"
)

type Handler struct {
	Store *models.Store
}

type Request struct {
	CallID string `json:"callId"`
}

type Response struct {
	SummaryID string `json:"summaryId,omitempty"`
}

func (h *Handler) Method() string { return "Agent.summarize_call" }

func (h *Handler) Documentation() string { return "Summarize a call transcript using LLM and save the summary." }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
       store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}
       var req Request
       if err := json.Unmarshal(params, &req); err != nil {
	       return nil, common.InvalidParams(fmt.Sprintf("invalid params: %v", err))
       }
       if req.CallID == "" {
	       return nil, common.InvalidParams("missing callId")
       }
       agStore := Agent.NewStore(store.Database())

       summaryID, err := Agent.SummarizeCall(ctx, agStore, req.CallID)
	if err != nil {
		return nil, common.InternalError(err.Error())
	}

	return &Response{SummaryID: summaryID}, nil
}
