package append_transcript

import "errors"

var (
	// ErrCallIDRequired is returned when callId is missing
	ErrCallIDRequired = errors.New("callId is required")

	// ErrTextRequired is returned when text is missing
	ErrTextRequired = errors.New("text is required")

	// ErrSpeakerRequired is returned when speaker is missing
	ErrSpeakerRequired = errors.New("speaker is required")

	// ErrInvalidSpeaker is returned when speaker is not a valid type
	ErrInvalidSpeaker = errors.New("speaker must be CALLER, AGENT, or SYSTEM")
)

