package append_transcript

import (
	Agent "sf1/voice-agent/backend/models"
)

// Request defines the parameters for appending a transcript item
type Request struct {
	// CallID is the Twilio call SID or internal call ID
	CallID string `json:"callId"`

	// Speaker identifies who is speaking
	Speaker Agent.SpeakerType `json:"speaker"`

	// Text is the transcript content
	Text string `json:"text"`

	// TsMs is the timestamp in milliseconds (optional, defaults to now)
	TsMs int64 `json:"tsMs,omitempty"`

	// Final indicates if this is a final transcript (defaults to true)
	Final bool `json:"final"`

	// TurnType specifies the type of turn (defaults to "TRANSCRIPT")
	TurnType string `json:"turnType,omitempty"`
}

// Validate checks if the request has required fields
func (r *Request) Validate() error {
	if r.CallID == "" {
		return ErrCallIDRequired
	}
	if r.Text == "" {
		return ErrTextRequired
	}
	if r.Speaker == "" {
		return ErrSpeakerRequired
	}
	// Validate speaker type
	if r.Speaker != Agent.SpeakerCaller && r.Speaker != Agent.SpeakerAgent && r.Speaker != Agent.SpeakerSystem {
		return ErrInvalidSpeaker
	}
	return nil
}

// Response is returned after successfully appending a transcript item
type Response struct {
	// TranscriptItemID is the ID of the created transcript item
	TranscriptItemID string `json:"transcriptItemId"`

	// TranscriptID is the ID of the parent transcript
	TranscriptID string `json:"transcriptId"`

	// Success indicates if the operation succeeded
	Success bool `json:"success"`
}

