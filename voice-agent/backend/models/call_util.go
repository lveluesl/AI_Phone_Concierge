package models

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const DefaultOutboundMaxAttempts = 3

func CreateInboundCall(ctx context.Context, s *Store, c *Call) (string, error) {
	if c == nil {
		return "", errors.New("call is nil")
	}
	if c.ID == "" {
		c.ID = RandomID()
	}
	if c.AgentID == "" {
		return "", errors.New("agentId is required")
	}
	if c.Direction == "" {
		c.Direction = "IN"
	}
	if c.Status == "" {
		c.Status = "RINGING"
	}
	now := time.Now()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	_, err := s.Calls().InsertOne(ctx, c)
	return c.ID, err
}

func CreateOutboundCall(ctx context.Context, s *Store, c *Call) (string, error) {
	if c == nil {
		return "", errors.New("call is nil")
	}
	if c.ID == "" {
		c.ID = RandomID()
	}
	if c.AgentID == "" {
		return "", errors.New("agentId is required")
	}

	c.Direction = "OUT"
	if c.Status == "" {
		c.Status = "PENDING" // Outbound task just been created
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = DefaultOutboundMaxAttempts
	}
	if c.Attempts < 0 {
		c.Attempts = 0
	}
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now

	_, err := s.Calls().InsertOne(ctx, c)
	return c.ID, err
}

// UpdateCallStatus updates the status field, and optionally StartedAt/EndedAt/Duration.
// If status is COMPLETED and duration is set, it will also calculate and update billing.
func UpdateCallStatus(ctx context.Context, s *Store, id string, status string, startedAt, endedAt *time.Time, durationSec *int) error {
	if id == "" {
		return errors.New("id is required")
	}
	if status == "" {
		return errors.New("status is required")
	}

	// Get call to check if billing needs to be calculated
	call, err := GetCallByID(ctx, s, id)
	if err != nil {
		return fmt.Errorf("failed to get call: %w", err)
	}

	set := bson.M{
		"status":    status,
		"updatedAt": time.Now(),
	}
	if startedAt != nil {
		set["startedAt"] = startedAt
	}
	if endedAt != nil {
		set["endedAt"] = endedAt
	}
	if durationSec != nil {
		set["durationSec"] = durationSec
	}

	// If call is being marked as COMPLETED and we have duration, calculate billing
	if status == "COMPLETED" && call.BilledCost == nil {
		var durationSeconds int
		if durationSec != nil && *durationSec > 0 {
			durationSeconds = *durationSec
		} else if startedAt != nil && endedAt != nil {
			durationSeconds = int(endedAt.Sub(*startedAt).Seconds())
			set["durationSec"] = durationSeconds
		} else if call.DurationS != nil && *call.DurationS > 0 {
			durationSeconds = *call.DurationS
		}

		if durationSeconds > 0 {
			// Get user's subscription to determine usage rate
			usageRate := 0.02 // Default $0.02 per minute
			if call.UserID != "" {
				subscription, _ := GetActiveVoiceAgentSubscriptionByUserID(ctx, s, call.UserID)
				if subscription != nil {
					usageRate = subscription.UsageRate
				}
			}

			// Calculate billing: always use usageRate, ignore CostPerUnit
			billedMinutes, billedCost := CalculateBilling(durationSeconds, usageRate, nil)

			set["billedMinutes"] = billedMinutes
			set["billedCost"] = billedCost

			// Get month key (YYYY-MM format)
			var monthKey string
			if startedAt != nil {
				monthKey = startedAt.Format("2006-01")
			} else if call.StartedAt != nil {
				monthKey = call.StartedAt.Format("2006-01")
			} else {
				monthKey = call.CreatedAt.Format("2006-01")
			}

			// Update billing usage
			if call.UserID != "" && billedMinutes > 0 {
				if err := CreateOrUpdateBillingUsage(ctx, s, call.UserID, monthKey, billedMinutes, billedCost); err != nil {
					log.Printf("[voice_agent] ⚠️ failed to update billing usage for call %s: %v", id, err)
					// Don't fail the update if billing update fails
				} else {
					log.Printf("[voice_agent] ✅ updated billing usage: user=%s, month=%s, minutes=%d, cost=$%.2f", call.UserID, monthKey, billedMinutes, billedCost)
				}
			}
		}
	}

	_, err = s.Calls().UpdateByID(ctx, id, bson.M{"$set": set})
	return err
}

// GetCallByID retrieves a Call by its ID.
func GetCallByID(ctx context.Context, s *Store, id string) (*Call, error) {
	var out Call
	err := s.Calls().FindOne(ctx, bson.M{"_id": id}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCallsByAgent returns calls for the given agent, newest first.
func ListCallsByAgent(ctx context.Context, s *Store, agentID string, limit int64, afterID string) ([]Call, error) {
	filter := bson.M{"agentId": agentID}
	if afterID != "" {
		// Simple cursor by _id lexicographic; assumes RandomID() monotonic not guaranteed, but good enough as skeleton
		filter["_id"] = bson.M{"$lt": afterID}
	}
	opts := options.Find().SetSort(bson.M{"createdAt": -1})
	if limit > 0 {
		opts = opts.SetLimit(limit)
	}
	cur, err := s.Calls().Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []Call
	for cur.Next(ctx) {
		var c Call
		if err := cur.Decode(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, cur.Err()
}

// EndCall marks a call as completed, calculates billing, and updates billing usage.
func EndCall(ctx context.Context, s *Store, callID string) error {
	if callID == "" {
		return errors.New("callID is required")
	}
	if callID == "" {
		return errors.New("callID is required")
	}

	// Get call to calculate billing
	call, err := GetCallByID(ctx, s, callID)
	if err != nil {
		return fmt.Errorf("failed to get call: %w", err)
	}

	// Calculate duration if not already set
	var durationSeconds int
	if call.DurationS != nil && *call.DurationS > 0 {
		durationSeconds = *call.DurationS
	} else if call.StartedAt != nil && call.EndedAt != nil {
		durationSeconds = int(call.EndedAt.Sub(*call.StartedAt).Seconds())
	} else if call.StartedAt != nil {
		// Calculate from StartedAt to now
		now := time.Now()
		durationSeconds = int(now.Sub(*call.StartedAt).Seconds())
		call.EndedAt = &now
	} else {
		// No duration information, skip billing
		log.Printf("[voice_agent] ⚠️ call %s has no duration, skipping billing", callID)
		now := time.Now()
		update := bson.M{
			"$set": bson.M{
				"status":    "COMPLETED",
				"endedAt":   now,
				"updatedAt": now,
			},
		}
		_, err := s.Calls().UpdateOne(ctx, bson.M{"_id": callID}, update)
		return err
	}

	// Get user's subscription to determine usage rate
	usageRate := 0.02 // Default $0.02 per minute
	if call.UserID != "" {
		subscription, _ := GetActiveVoiceAgentSubscriptionByUserID(ctx, s, call.UserID)
		if subscription != nil {
			usageRate = subscription.UsageRate
		}
	}

	// Calculate billing: always use usageRate, ignore CostPerUnit
	billedMinutes, billedCost := CalculateBilling(durationSeconds, usageRate, nil)

	// Get month key (YYYY-MM format)
	var monthKey string
	if call.StartedAt != nil {
		monthKey = call.StartedAt.Format("2006-01")
	} else {
		monthKey = call.CreatedAt.Format("2006-01")
	}

	// Update call with billing information
	now := time.Now()
	if call.EndedAt == nil {
		call.EndedAt = &now
	}
	update := bson.M{
		"$set": bson.M{
			"status":        "COMPLETED",
			"endedAt":       call.EndedAt,
			"durationSec":   durationSeconds,
			"billedMinutes": billedMinutes,
			"billedCost":    billedCost,
			"updatedAt":     now,
		},
	}

	_, err = s.Calls().UpdateOne(ctx, bson.M{"_id": callID}, update)
	if err != nil {
		return fmt.Errorf("update call failed: %w", err)
	}

	// Update billing usage (only if we have a userID and valid billing)
	if call.UserID != "" && billedMinutes > 0 {
		if err := CreateOrUpdateBillingUsage(ctx, s, call.UserID, monthKey, billedMinutes, billedCost); err != nil {
			log.Printf("[voice_agent] ⚠️ failed to update billing usage for call %s: %v", callID, err)
			// Don't fail the call end operation if billing update fails
		} else {
			log.Printf("[voice_agent] ✅ updated billing usage: user=%s, month=%s, minutes=%d, cost=$%.2f", call.UserID, monthKey, billedMinutes, billedCost)
		}
	}

	log.Printf("[voice_agent] ✅ ended call %s (duration: %ds, billed: %d min, cost: $%.2f)", callID, durationSeconds, billedMinutes, billedCost)
	return nil
}

// CreateScheduledOutboundCall creates a scheduled outbound call record.
func CreateScheduledOutboundCall(ctx context.Context, s *Store, c *Call) (string, error) {
	if c == nil {
		return "", errors.New("call is nil")
	}
	if c.ID == "" {
		c.ID = RandomID()
	}
	if c.AgentID == "" {
		return "", errors.New("agentId is required")
	}
	if c.Direction == "" {
		c.Direction = "OUT"
	}
	if c.Status == "" {
		c.Status = "SCHEDULED"
	}
	if c.ScheduledAt == nil {
		return "", errors.New("scheduledAt is required")
	}
	now := time.Now()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	_, err := s.Calls().InsertOne(ctx, c)
	return c.ID, err
}
