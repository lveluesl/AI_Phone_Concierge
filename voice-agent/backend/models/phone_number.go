// SYNC REQUIRED: This file must stay in sync with packages/sba-db-models/src/lib/
//
// Any changes to this Go model must also include corresponding changes to the TypeScript model.
// GitHub Actions will automatically enforce this rule on pull requests.

package models

import "time"

// A provisioned phone number for an agent
type PhoneNumber struct {
	ID          string               `bson:"_id" json:"id"`
	AgentID     string               `bson:"agentId" json:"agentId"`
	PhoneNumber string               `bson:"phoneNumber" json:"phoneNumber"` // E164 format
	TwilioSid   string               `bson:"twilioSid" json:"twilioSid"`
	Status      string               `bson:"status" json:"status"` // ACTIVE, UNACTIVE
	Routing     RoutingSettings      `bson:"routing" json:"routing"`
	Provider    ProviderInfo         `bson:"provider" json:"provider"`
	CostPerUnit float64              `bson:"costPerUnit" json:"costPerUnit"`
	CreatedAt   time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time            `bson:"updatedAt" json:"updatedAt"`
}

// Define how calls are routed
type RoutingSettings struct {
	Mode      string  `bson:"mode" json:"mode"` // AI, HUMAN
	ForwardTo *string `bson:"forwardTo,omitempty" json:"forwardTo,omitempty"`
}

// Provider-specific information
type ProviderInfo struct {
	Name   string  `bson:"name" json:"name"` // twilio
	Sid    string  `bson:"sid" json:"sid"`
	Region *string `bson:"region,omitempty" json:"region,omitempty"`
}
