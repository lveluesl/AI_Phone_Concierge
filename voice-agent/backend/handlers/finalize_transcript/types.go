package finalize_transcript


type Request struct {
	CallID string `json:"callId"`
}

type Response struct {
	OK           bool   `json:"ok"`
	TranscriptID string `json:"transcriptId"`
	SummaryID    string `json:"summaryId,omitempty"`
}