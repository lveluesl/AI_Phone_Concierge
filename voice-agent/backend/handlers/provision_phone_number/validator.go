package provision_phone_number

import (
	"sf1/api/rpc/common"
	"strings"
)

func (r *Request) Validate() error {
	if r == nil {
		return common.InvalidParams("request cannot be nil")
	}

	// Validate agentId
	if strings.TrimSpace(r.AgentID) == "" {
		return common.InvalidParams("agentId is required")
	}

	return nil
}

