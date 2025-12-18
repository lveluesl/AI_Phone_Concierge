package generate_ai_phone_response

import (
	"testing"
)

func TestHandler_Method(t *testing.T) {
	h := &Handler{}
	if got := h.Method(); got != "Agent.generate_ai_response" {
		t.Errorf("Method() = %v, want Agent.generate_ai_response", got)
	}
}

func TestHandler_Documentation(t *testing.T) {
	h := &Handler{}
	doc := h.Documentation()
	if doc == "" {
		t.Error("Documentation() returned empty string")
	}
}