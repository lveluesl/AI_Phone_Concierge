package models

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// BillingUsages returns the billing_usages collection.
func (s *Store) BillingUsages() *mongo.Collection {
	return s.Collection("billing_usages")
}

// CalculateBilling calculates billed minutes and cost for a call.
// Returns (billedMinutes, cost, error)
func CalculateBilling(durationSeconds int, usageRate float64, costPerUnit *float64) (int, float64) {
	if durationSeconds <= 0 {
		return 0, 0.0
	}

	// Round up to nearest minute (minimum 1 minute)
	minutesFloat := float64(durationSeconds) / 60.0
	billedMinutes := int(math.Ceil(minutesFloat))
	if billedMinutes < 1 {
		billedMinutes = 1 // minimum 1 minute
	}

	// Calculate cost: always use usageRate (default $0.02 per minute)
	// CostPerUnit is ignored to maintain consistent pricing
	cost := float64(billedMinutes) * usageRate

	return billedMinutes, cost
}

// CreateOrUpdateBillingUsage creates or updates a monthly billing usage record.
// Uses MongoDB's $inc operator to atomically increment values.
func CreateOrUpdateBillingUsage(ctx context.Context, s *Store, userID string, month string, billedMinutes int, cost float64) error {
	if userID == "" {
		return fmt.Errorf("userId is required")
	}
	if month == "" {
		return fmt.Errorf("month is required (YYYY-MM format)")
	}
	if billedMinutes <= 0 {
		return fmt.Errorf("billedMinutes must be > 0")
	}

	// Create unique ID for this user+month combination
	usageID := fmt.Sprintf("%s_%s", userID, month)

	now := time.Now()
	filter := bson.M{"_id": usageID}
	update := bson.M{
		"$setOnInsert": bson.M{
			"_id":       usageID,
			"userId":    userID,
			"month":     month,
			"createdAt": now,
		},
		"$inc": bson.M{
			"totalMinutes": billedMinutes,
			"totalCost":    cost,
			"callCount":    1,
		},
		"$set": bson.M{
			"updatedAt": now,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := s.BillingUsages().UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return fmt.Errorf("failed to update billing usage: %w", err)
	}

	return nil
}

// GetBillingUsageByUserAndMonth retrieves billing usage for a specific user and month.
func GetBillingUsageByUserAndMonth(ctx context.Context, s *Store, userID string, month string) (*BillingUsage, error) {
	usageID := fmt.Sprintf("%s_%s", userID, month)
	var usage BillingUsage
	err := s.BillingUsages().FindOne(ctx, bson.M{"_id": usageID}).Decode(&usage)
	if err != nil {
		return nil, err
	}
	return &usage, nil
}

// ListBillingUsageByUser retrieves all billing usage records for a user, sorted by month descending.
func ListBillingUsageByUser(ctx context.Context, s *Store, userID string) ([]BillingUsage, error) {
	filter := bson.M{"userId": userID}
	opts := options.Find().SetSort(bson.M{"month": -1}) // Newest first
	cur, err := s.BillingUsages().Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var usages []BillingUsage
	for cur.Next(ctx) {
		var usage BillingUsage
		if err := cur.Decode(&usage); err != nil {
			continue
		}
		usages = append(usages, usage)
	}
	return usages, cur.Err()
}
