package generate_ai_phone_response

import (
	"sf1/api/rpc/common"
	"strings"
)

func (r *Request) Validate() error {
	if strings.TrimSpace(r.SessionID) == "" {
		return common.InvalidParams("sessionId is required")
	}
	if strings.TrimSpace(r.Text) == "" {
		return common.InvalidParams("text is required")
	}

	operation := strings.ToLower(strings.TrimSpace(r.Operation))
	if operation == "" {
		operation = "chat"
	}
	if operation != "chat" && operation != "summarize" {
		return common.InvalidParams("operation must be 'chat' or 'summarize'")
	}

	if operation == "summarize" && len(r.Memory) == 0 {
		return common.InvalidParams("memory is required for summarize operation")
	}

	return nil
}
