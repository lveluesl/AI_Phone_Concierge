package models

import "time"

// BillingUsage represents monthly aggregated billing usage for a user.
type BillingUsage struct {
	ID           string    `bson:"_id" json:"id"`
	UserID       string    `bson:"userId" json:"userId"`
	Month        string    `bson:"month" json:"month"`               // "YYYY-MM" format
	TotalMinutes int       `bson:"totalMinutes" json:"totalMinutes"` // Total billed minutes
	TotalCost    float64   `bson:"totalCost" json:"totalCost"`       // Total cost in USD
	CallCount    int       `bson:"callCount" json:"callCount"`       // Number of calls
	CreatedAt    time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time `bson:"updatedAt" json:"updatedAt"`
}
