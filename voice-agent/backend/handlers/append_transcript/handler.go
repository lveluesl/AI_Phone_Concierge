package append_transcript

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"sf1/api/httpmw"
	"sf1/api/models"
	Agent "sf1/voice-agent/backend/models"
	"sf1/api/rpc/common"
)

// Handler implements the AppendTranscript RPC method
type Handler struct{}

// Method returns the RPC method name
func (h *Handler) Method() string {
	return "VoiceAgent.AppendTranscript"
}

// Handle processes the AppendTranscript RPC request
func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	// Parse request
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid request: " + err.Error())
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, common.InvalidParams(err.Error())
	}

	// Get store from context
	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not found in context")
	}

	// Wrap store for voice agent operations
	agStore := Agent.NewStore(store.Database())

	item := &Agent.TranscriptItem{
		CallID:   req.CallID,
		Speaker:  req.Speaker,
		Text:     req.Text,
		Final:    req.Final,
		TurnType: req.TurnType,
		TsMs:     req.TsMs,
	}

	itemID, err := Agent.AppendTranscriptItem(ctx, agStore, item)
	if err != nil {
		log.Printf("[AppendTranscript] failed to append item for call %s: %v", req.CallID, err)
		return nil, common.InternalError(err.Error())
	}
	
	log.Printf("[AppendTranscript] ✅ saved %s transcript for call %s: %q", req.Speaker, req.CallID, req.Text)

	return Response{
		TranscriptItemID: itemID,
		TranscriptID:     item.TranscriptID,
		Success:          true,
	}, nil
}

// SampleParams provides example parameters for the RPC console
func (h *Handler) SampleParams() json.RawMessage {
	sample := Request{
		CallID:   "CA1234567890abcdef",
		Speaker:  Agent.SpeakerCaller,
		Text:     "What is my account balance?",
		Final:    true,
		TurnType: "TRANSCRIPT",
	}
	b, _ := json.Marshal(sample)
	return b
}

// Documentation provides documentation for the RPC console
func (h *Handler) Documentation() string {
	return `Appends a transcript item to a call's transcript.

This endpoint creates a new transcript item and associates it with a call's transcript.
If the transcript doesn't exist for the call, it will be created automatically.

Parameters:
- callId (required): The Twilio call SID or internal call ID
- speaker (required): Who is speaking - "CALLER", "AGENT", or "SYSTEM"
- text (required): The transcript content
- tsMs (optional): Timestamp in milliseconds (defaults to current time)
- final (optional): Whether this is a final transcript (defaults to false)
- turnType (optional): Type of turn - "TRANSCRIPT", "FAQ", or "NOTE" (defaults to "TRANSCRIPT")

Returns:
- transcriptItemId: ID of the created transcript item
- transcriptId: ID of the parent transcript
- success: Boolean indicating success

Example use cases:
1. Manually add transcripts from external sources
2. Add system messages or notes to call transcripts
3. Backfill transcripts from historical data
4. Add FAQ responses that were triggered during a call`
}

// HandleDirect provides a direct method call interface for internal use (bypasses JSON/HTTP)
func (h *Handler) HandleDirect(ctx context.Context, store *models.Store, callID string, speaker Agent.SpeakerType, text string, tsMs int64, final bool, turnType string) Response {
	// Validate inputs
	if callID == "" {
		log.Printf("[AppendTranscript] callID is required")
		return Response{Success: false}
	}
	if text == "" {
		log.Printf("[AppendTranscript] text is required")
		return Response{Success: false}
	}
	if speaker == "" {
		log.Printf("[AppendTranscript] speaker is required")
		return Response{Success: false}
	}

	// Wrap store for voice agent operations
	agStore := Agent.NewStore(store.Database())

	// Ensure transcript exists for this call
	transcriptID, err := Agent.EnsureTranscript(ctx, agStore, callID)
	if err != nil {
		log.Printf("[AppendTranscript] failed to ensure transcript for call %s: %v", callID, err)
		return Response{Success: false}
	}

	// Set defaults
	if tsMs == 0 {
		tsMs = time.Now().UnixMilli()
	}
	if turnType == "" {
		turnType = "TRANSCRIPT"
	}

	// Create transcript item
	item := &Agent.TranscriptItem{
		TranscriptID: transcriptID,
		TsMs:         tsMs,
		Speaker:      speaker,
		Text:         text,
		Final:        final,
		TurnType:     turnType,
	}

	// Append to database using the model function
	itemID, err := Agent.AppendTranscriptItem(ctx, agStore, item)
	if err != nil {
		log.Printf("[AppendTranscript] failed to append item for call %s: %v", callID, err)
		return Response{Success: false}
	}

	return Response{
		TranscriptItemID: itemID,
		TranscriptID:     transcriptID,
		Success:          true,
	}
}

