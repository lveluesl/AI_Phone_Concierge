package end_call


type Request struct {
	CallID string `json:"callId"`
	Reason string `json:"reason,omitempty"`
}

type Response struct {
	OK bool `json:"ok"`
}