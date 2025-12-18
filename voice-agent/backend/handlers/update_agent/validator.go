package update_agent

import (
	"sf1/api/rpc/common"
)

func (r *Request) Validate() error {
	if r == nil {
		return common.InvalidParams("request cannot be nil")
	}

	if r.AgentID == "" {
		return common.InvalidParams("agentId is required")
	}

	return nil
}

