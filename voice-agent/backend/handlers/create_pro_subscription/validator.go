package create_pro_subscription

import "sf1/api/rpc/common"

func (r *Request) Validate() error {
	if r.PlanType != "monthly" && r.PlanType != "annual" {
		return common.InvalidParams("planType must be 'monthly' or 'annual'")
	}
	return nil
}
