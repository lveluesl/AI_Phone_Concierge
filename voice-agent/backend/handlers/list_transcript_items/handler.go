package list_transcript_items

import (
    "context"
    "encoding/json"
    "log"

    "sf1/api/httpmw"
    "sf1/api/rpc/common"
    Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_transcript_items" }

type Request struct {
    CallID string `json:"callId"`
    Limit  int64  `json:"limit,omitempty"`
}

type Item struct {
    ID           string `json:"id"`
    TranscriptID string `json:"transcriptId"`
    TsMs         int64  `json:"tsMs"`
    Speaker      string `json:"speaker"`
    Text         string `json:"text"`
    Final        bool   `json:"final"`
    TurnType     string `json:"turnType"`
}

type Response struct { Items []Item `json:"items"` }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
    var req Request
    if err := json.Unmarshal(params, &req); err != nil {
        return nil, common.InvalidParams("invalid params")
    }
    if req.CallID == "" { return nil, common.InvalidParams("callId is required") }

    store := httpmw.StoreFromContext(ctx)
    if store == nil { return nil, common.InternalError("store not available") }

    agStore := Agent.NewStore(store.Database())
    t, err := Agent.GetTranscriptByCallID(ctx, agStore, req.CallID)
    if err != nil { 
        // No transcript found for this call - return empty array
        log.Printf("[list_transcript_items] no transcript found for callId=%s: %v", req.CallID, err)
        return Response{Items: []Item{}}, nil 
    }
    
    log.Printf("[list_transcript_items] found transcript id=%s for callId=%s", t.ID, req.CallID)

    items, err := Agent.ListTranscriptItems(ctx, agStore, t.ID, req.Limit)
    if err != nil {
        log.Printf("[list_transcript_items] failed to list items for transcriptId=%s: %v", t.ID, err)
        return Response{Items: []Item{}}, nil 
    }
    
    log.Printf("[list_transcript_items] found %d items for transcriptId=%s", len(items), t.ID)

    // Ensure we never return nil
    out := make([]Item, 0, len(items))
    for _, it := range items {
        out = append(out, Item{
            ID: it.ID, TranscriptID: it.TranscriptID, TsMs: it.TsMs,
            Speaker: string(it.Speaker), Text: it.Text, Final: it.Final, TurnType: it.TurnType,
        })
    }
    
    // Always return an array, even if empty
    if out == nil {
        out = []Item{}
    }
    
    return Response{Items: out}, nil
}

func (h *Handler) Documentation() string { return "List transcript items by callId for display in frontend" }
