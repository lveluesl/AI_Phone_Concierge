// SYNC REQUIRED: This file must stay in sync with packages/sba-db-models/src/lib/
//
// Any changes to this Go model must also include corresponding changes to the TypeScript model.
// GitHub Actions will automatically enforce this rule on pull requests.

package models

import "time"

// A user's voice agent subscription (separate from PRO subscription)
type VoiceAgentSubscription struct {
	ID                       string    `bson:"_id" json:"id"`
	UserID                   string    `bson:"userId" json:"userId"`
	StripeSubscriptionID     *string   `bson:"stripeSubscriptionId,omitempty" json:"stripeSubscriptionId,omitempty"`
	RevenueCatSubscriptionID *string   `bson:"revenueCatSubscriptionId,omitempty" json:"revenueCatSubscriptionId,omitempty"`
	Status                   string    `bson:"status" json:"status"`                 // ACTIVE, CANCELLED, EXPIRED
	BaseMonthlyFee           float64   `bson:"baseMonthlyFee" json:"baseMonthlyFee"` // $0.25
	UsageRate                float64   `bson:"usageRate" json:"usageRate"`           // $0.02 per minute
	CreatedAt                time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt                time.Time `bson:"updatedAt" json:"updatedAt"`
}
