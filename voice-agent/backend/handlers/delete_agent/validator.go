package delete_agent

import (
	"sf1/api/rpc/common"
)

func (r *Request) Validate() error {
	if r.AgentID == "" {
		return common.InvalidParams("agentId is required")
	}
	return nil
}

