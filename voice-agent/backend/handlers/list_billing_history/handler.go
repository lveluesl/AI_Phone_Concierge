package list_billing_history

import (
	"context"
	"encoding/json"
	"math"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_billing_history" }

type Request struct {
	Page  int `json:"page"`  // 1-based page number
	Limit int `json:"limit"` // items per page
}

type BillingEntry struct {
	Month     string  `json:"month"`     // "YYYY-MM" format
	Usage     int     `json:"usage"`     // total minutes used
	Cost      float64 `json:"cost"`      // total cost in USD
	PlanType  string  `json:"planType"`  // "PRO", "FREE", etc.
	CallCount int     `json:"callCount"` // number of calls
}

type Response struct {
	Items      []BillingEntry `json:"items"`
	Total      int            `json:"total"`      // total number of months
	Page       int            `json:"page"`       // current page
	Limit      int            `json:"limit"`      // items per page
	TotalPages int            `json:"totalPages"` // total number of pages
}

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}

	// Get user
	user, err := httpmw.GetDefaultPersonalUser(ctx)
	if err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	agStore := Agent.NewStore(store.Database())

	// Get user's subscription to determine plan type
	subscription, _ := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, agStore, user.ID)
	planType := "FREE"
	if subscription != nil && subscription.Status == "ACTIVE" {
		planType = "PRO"
	}

	// Try to get billing usage from aggregated table first (faster)
	billingUsages, err := Agent.ListBillingUsageByUser(ctx, agStore, user.ID)
	var entries []BillingEntry

	if err == nil && len(billingUsages) > 0 {
		// Use aggregated billing usage data
		for _, usage := range billingUsages {
			entries = append(entries, BillingEntry{
				Month:     usage.Month,
				Usage:     usage.TotalMinutes,
				Cost:      usage.TotalCost,
				PlanType:  planType,
				CallCount: usage.CallCount,
			})
		}
	} else {
		// Fallback: calculate from Call records (for backward compatibility or if aggregation is missing)
		// Get all calls for this user (across all agents)
		filter := bson.M{
			"userId": user.ID,
			"status": bson.M{"$ne": "SCHEDULED"}, // Exclude scheduled calls
			"$or": []bson.M{
				{"billedCost": bson.M{"$exists": true, "$ne": nil}}, // Has billing info
				{"durationSec": bson.M{"$exists": true, "$gt": 0}},  // Or has duration
			},
		}
		opts := options.Find().SetSort(bson.M{"createdAt": -1})
		cur, err := agStore.Calls().Find(ctx, filter, opts)
		if err != nil {
			return nil, common.InternalError("failed to query calls")
		}
		defer cur.Close(ctx)

		// Aggregate calls by month
		monthlyData := make(map[string]struct {
			usage     int     // minutes
			cost      float64 // USD
			callCount int
		})

		for cur.Next(ctx) {
			var call Agent.Call
			if err := cur.Decode(&call); err != nil {
				continue
			}

			// Prefer stored billing info, otherwise calculate
			var minutes int
			var cost float64

			if call.BilledMinutes != nil && call.BilledCost != nil {
				// Use stored billing info
				minutes = *call.BilledMinutes
				cost = *call.BilledCost
			} else if call.DurationS != nil && *call.DurationS > 0 {
				// Calculate from duration
				usageRate := 0.02 // Default
				if subscription != nil {
					usageRate = subscription.UsageRate
				}
				minutesFloat := float64(*call.DurationS) / 60.0
				minutes = int(math.Ceil(minutesFloat))
				if minutes < 1 {
					minutes = 1
				}
				cost = float64(minutes) * usageRate
				// Always use usageRate, ignore CostPerUnit to maintain consistent pricing
			} else {
				// Skip calls without billing info
				continue
			}

			// Get month key (YYYY-MM)
			var monthKey string
			if call.StartedAt != nil {
				monthKey = call.StartedAt.Format("2006-01")
			} else {
				monthKey = call.CreatedAt.Format("2006-01")
			}

			// Aggregate
			data := monthlyData[monthKey]
			data.usage += minutes
			data.cost += cost
			data.callCount++
			monthlyData[monthKey] = data
		}

		// Convert to sorted list
		for month, data := range monthlyData {
			entries = append(entries, BillingEntry{
				Month:     month,
				Usage:     data.usage,
				Cost:      data.cost,
				PlanType:  planType,
				CallCount: data.callCount,
			})
		}
	}

	// Sort by month descending (newest first)
	for i := 0; i < len(entries)-1; i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[i].Month < entries[j].Month {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}

	// Apply pagination
	total := len(entries)
	if req.Limit <= 0 {
		req.Limit = 12 // default: 12 months
	}
	if req.Page <= 0 {
		req.Page = 1
	}

	totalPages := (total + req.Limit - 1) / req.Limit
	start := (req.Page - 1) * req.Limit
	end := start + req.Limit
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	var paginatedEntries []BillingEntry
	if start < total {
		paginatedEntries = entries[start:end]
	}

	return Response{
		Items:      paginatedEntries,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

func (h *Handler) Documentation() string {
	return "List billing history grouped by month with usage, cost, and plan type"
}
