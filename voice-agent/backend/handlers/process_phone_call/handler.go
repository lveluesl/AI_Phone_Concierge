package process_phone_call

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"sf1/voice-agent/backend/config"
	"sf1/voice-agent/backend/deepgram"
	"sf1/api/httpmw"
	"sf1/api/models"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"
)

type Handler struct{}

func (h *Handler) Method() string { return "process_phone_call" }

type Request struct {
	SessionID   string `json:"sessionId"`
	AudioData   string `json:"audioData"` // Base64 encoded audio
	PhoneNumber string `json:"phoneNumber,omitempty"`
	AudioFormat string `json:"audioFormat,omitempty"` // e.g., "wav", "mp3", "m4a"
	CallID      string `json:"callId,omitempty"` // Optional: when provided, persist transcription as CALLER transcript item under this call
}

type Response struct {
	Success       bool             `json:"success"`
	Transcription string           `json:"transcription,omitempty"`
	ChatResponse  *models.AiChatMessage `json:"chatResponse,omitempty"`
	Error         string           `json:"error,omitempty"`
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}
	if err := req.Validate(); err != nil {
		if e, ok := err.(*common.ResponseError); ok {
			return nil, e
		}
		return nil, common.InvalidParams(err.Error())
	}

	// Must be authenticated
	creds := httpmw.UserCredentialsFromContext(ctx)
	if creds == nil {
		return nil, common.Unauthenticated("missing or invalid auth token")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	// Get authenticated user
	user, err := httpmw.GetDefaultPersonalUser(ctx)
	if err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	// Decode audio data
	audioData, err := base64.StdEncoding.DecodeString(req.AudioData)
	if err != nil {
		log.Printf("Failed to decode audio data: %v", err)
		return &Response{
			Success: false,
			Error:   "Failed to decode audio data",
		}, nil
	}

	// Initialize Deepgram client
	client := deepgram.NewClient(
		config.GetDeepgramAPIKey(),
		config.GetDeepgramProjectID(),
		config.GetDeepgramAPIEndpoint(),
	)

	// Transcribe audio
	transcriptionReq := &deepgram.TranscriptionRequest{
		AudioData: audioData,
		Format:    req.AudioFormat,
	}

	transcriptionResp, err := client.TranscribeAudio(transcriptionReq)
	if err != nil {
		log.Printf("Failed to transcribe audio: %v", err)
		return &Response{
			Success: false,
			Error:   fmt.Sprintf("Failed to transcribe audio: %v", err),
		}, nil
	}

	var transcription string
	if len(transcriptionResp.Results.Channels) > 0 && len(transcriptionResp.Results.Channels[0].Alternatives) > 0 {
		transcription = transcriptionResp.Results.Channels[0].Alternatives[0].Transcript
	}

	if transcription == "" {
		return &Response{
			Success:     true,
			Transcription: "",
			Error:       "No speech detected or transcribed",
		}, nil
	}
	agStore := Agent.NewStore(store.Database())

	// If a CallID is provided, append a TranscriptItem as CALLER
	if req.CallID != "" {
		if tid, err := Agent.EnsureTranscript(ctx, agStore, req.CallID); err == nil {
			_, _ = Agent.AppendTranscriptItem(ctx, agStore, &Agent.TranscriptItem{
				TranscriptID: tid,
				CreatedAt:    time.Now(),
				TsMs:         time.Now().UnixMilli(),
				Speaker:      Agent.SpeakerCaller,
				Text:         transcription,
				Final:        true,
				TurnType:     "TRANSCRIPT",
			})
		}
	}

	// Get the chat session
	session, err := store.GetAiChatSessionByID(ctx, req.SessionID)
	if err != nil {
		log.Printf("Failed to get chat session %s: %v", req.SessionID, err)
		return &Response{
			Success: false,
			Error:   "Failed to get chat session",
		}, nil
	}

	// Verify session ownership
	if session.UserID != user.ID {
		return nil, common.PermissionDenied("session not owned by user")
	}

	// Create AI message from transcription
	aiMessage := models.AiChatMessage{
		ID:        randomID(),
		Role:      models.AiMessageRoleUSER,
		Content:   models.AiMessageContentWrapper{Text: &models.AiTextMessage{Text: transcription}},
		CreatedAt: time.Now(),
	}

	// Add message to session
	session.Messages = append(session.Messages, aiMessage)

	// Save the session
	if err := store.UpdateAiChatSession(ctx, req.SessionID, map[string]interface{}{
		"messages": session.Messages,
		"updatedAt": time.Now(),
	}); err != nil {
		log.Printf("Failed to save chat session %s: %v", req.SessionID, err)
		return &Response{
			Success: false,
			Error:   "Failed to save chat session",
		}, nil
	}

	log.Printf("Phone call processed successfully for session %s", req.SessionID)

	return &Response{
		Success:       true,
		Transcription: transcription,
		ChatResponse:  &aiMessage,
	}, nil
}

func (req *Request) Validate() error {
	if req.SessionID == "" {
		return common.InvalidParams("sessionId is required")
	}
	if req.AudioData == "" {
		return common.InvalidParams("audioData is required")
	}
	if req.AudioFormat != "" && !isValidAudioFormat(req.AudioFormat) {
		return common.InvalidParams("invalid audioFormat")
	}
	return nil
}

func isValidAudioFormat(format string) bool {
	switch format {
	case "wav", "mp3", "m4a", "flac", "ogg":
		return true
	default:
		return false
	}
}

func randomID() string {
	// Simple random ID generator - in production you'd want something more robust
	return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}

func (h *Handler) SampleParams() json.RawMessage {
	sample := Request{
		SessionID:   "ai_chat_session_sampleid",
		AudioData:   base64.StdEncoding.EncodeToString([]byte("sample audio data")),
		PhoneNumber: "+15551234567",
		AudioFormat: "wav",
	}
	b, _ := json.Marshal(sample)
	return b
}

func (h *Handler) Documentation() string {
	return `Processes inbound phone call audio, transcribes it using Deepgram, and integrates with the AI chat system.

Authentication: Required (Bearer token)

Parameters:
- sessionId (string, required): AI chat session ID
- audioData (string, required): Base64 encoded audio data
- phoneNumber (string, optional): Phone number of caller
- audioFormat (string, optional): Audio format (wav, mp3, m4a, flac, ogg)

Returns:
- success (boolean): Whether processing succeeded
- transcription (string): Transcribed text from audio
- chatResponse (object, optional): AI chat message object
- error (string, optional): Error message if failed

Example:
{
  "method": "process_phone_call",
  "params": {
    "sessionId": "ai_chat_session_123",
    "audioData": "UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQAAAAA=",
    "phoneNumber": "+15551234567",
    "audioFormat": "wav"
  }
}`
}