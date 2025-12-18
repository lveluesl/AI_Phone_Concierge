package create_agent

import (
	"sf1/api/rpc/common"
	"strings"
)

func (r *Request) Validate() error {
	if r == nil {
		return common.InvalidParams("request cannot be nil")
	}

	// Validate name
	if strings.TrimSpace(r.Name) == "" {
		return common.InvalidParams("name is required")
	}
	if len(r.Name) > 255 {
		return common.InvalidParams("name too long: max 255 characters")
	}

	return nil
}

