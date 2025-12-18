package list_billing_call_details

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_billing_call_details" }

type Request struct {
	Page  int    `json:"page"`  // 1-based page number
	Limit int    `json:"limit"` // items per page
	Month string `json:"month"` // Optional: filter by month in "YYYY-MM" format, empty means all months
}

type CallDetail struct {
	CallID      string  `json:"callId"`
	Direction   string  `json:"direction"`   // "IN" or "OUT"
	PhoneNumber string  `json:"phoneNumber"` // from or to
	StartedAt   string  `json:"startedAt"`   // ISO 8601 datetime string
	DurationSec int     `json:"durationSec"` // actual duration in seconds
	DurationMin int     `json:"durationMin"` // rounded up minutes for billing
	Cost        float64 `json:"cost"`        // cost in USD ($0.02 per minute, rounded up)
	Status      string  `json:"status"`      // call status
}

type MonthSummary struct {
	Month      string  `json:"month"`      // "YYYY-MM" format
	CallCount  int     `json:"callCount"`  // number of calls in this month
	TotalUsage int     `json:"totalUsage"` // total minutes in this month
	TotalCost  float64 `json:"totalCost"`  // total cost in this month
}

type Response struct {
	Items        []CallDetail   `json:"items"`
	Total        int            `json:"total"`        // total number of calls
	Page         int            `json:"page"`         // current page
	Limit        int            `json:"limit"`        // items per page
	TotalPages   int            `json:"totalPages"`   // total number of pages
	TotalCost    float64        `json:"totalCost"`    // total cost across all calls (or selected month)
	TotalUsage   int            `json:"totalUsage"`   // total minutes across all calls (or selected month)
	MonthSummary *MonthSummary  `json:"monthSummary"` // summary for selected month (if month filter is used)
	AllMonths    []MonthSummary `json:"allMonths"`    // summary for all months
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

	// Get user's subscription to determine usage rate
	subscription, _ := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, agStore, user.ID)
	usageRate := 0.02 // $0.02 per minute (default)
	if subscription != nil {
		usageRate = subscription.UsageRate
	}

	// Get all agents for this user first (same as VoiceAgentMain)
	agents, err := Agent.GetAgentsByUserID(ctx, agStore, user.ID)
	if err != nil {
		return nil, common.InternalError("failed to get agents")
	}

	// Build filter: get calls for all user's agents OR calls with userId set
	// This matches how VoiceAgentMain loads calls - it gets all calls for all agents
	var agentIDs []string
	for _, agent := range agents {
		agentIDs = append(agentIDs, agent.ID)
	}

	var filter bson.M
	if len(agentIDs) > 0 {
		filter = bson.M{
			"$or": []bson.M{
				{"agentId": bson.M{"$in": agentIDs}}, // Calls for user's agents
				{"userId": user.ID},                  // Calls with userId set (for backward compatibility)
			},
		}
	} else {
		// Fallback: if no agents, just query by userId
		filter = bson.M{"userId": user.ID}
	}

	opts := options.Find().SetSort(bson.M{"createdAt": -1})
	cur, err := agStore.Calls().Find(ctx, filter, opts)
	if err != nil {
		return nil, common.InternalError("failed to query calls")
	}
	defer cur.Close(ctx)

	// Process all calls to build detail list and monthly summaries
	var allDetails []CallDetail
	var totalCost float64
	var totalUsage int
	var totalCallsFound int

	// Monthly data for summaries
	monthlyData := make(map[string]struct {
		callCount  int
		totalUsage int
		totalCost  float64
	})

	for cur.Next(ctx) {
		totalCallsFound++
		var call Agent.Call
		if err := cur.Decode(&call); err != nil {
			continue
		}

		// Prefer stored billing info, otherwise calculate from duration
		var durationSeconds int
		var minutes int
		var cost float64

		// Check if billing info is already stored
		if call.BilledMinutes != nil && call.BilledCost != nil {
			// Use stored billing info
			minutes = *call.BilledMinutes
			cost = *call.BilledCost
			// Get duration for display
			if call.DurationS != nil && *call.DurationS > 0 {
				durationSeconds = *call.DurationS
			} else if call.StartedAt != nil && call.EndedAt != nil {
				durationSeconds = int(call.EndedAt.Sub(*call.StartedAt).Seconds())
			} else {
				// Estimate from billed minutes
				durationSeconds = minutes * 60
			}
		} else {
			// Calculate from duration (fallback for old records)
			if call.DurationS != nil && *call.DurationS > 0 {
				durationSeconds = *call.DurationS
			} else if call.StartedAt != nil && call.EndedAt != nil {
				durationSeconds = int(call.EndedAt.Sub(*call.StartedAt).Seconds())
			} else {
				// Skip calls without any duration information
				continue
			}

			if durationSeconds <= 0 {
				continue
			}

			// Calculate rounded-up minutes for billing (minimum 1 minute)
			minutesFloat := float64(durationSeconds) / 60.0
			minutes = int(math.Ceil(minutesFloat))
			if minutes < 1 {
				minutes = 1 // minimum 1 minute
			}

			// Calculate cost: $0.02 per minute (rounded up)
			// Always use usageRate, ignore CostPerUnit to maintain consistent pricing
			cost = float64(minutes) * usageRate
		}

		// Get month key (YYYY-MM) - use StartedAt if available, otherwise CreatedAt
		var monthKey string
		if call.StartedAt != nil {
			monthKey = call.StartedAt.Format("2006-01")
		} else {
			monthKey = call.CreatedAt.Format("2006-01")
		}

		// Get phone number (from for inbound, to for outbound)
		phoneNumber := call.From
		if call.Direction == "OUT" {
			phoneNumber = call.To
		}

		// Get started time
		startedAtStr := ""
		if call.StartedAt != nil {
			startedAtStr = call.StartedAt.Format(time.RFC3339)
		} else {
			startedAtStr = call.CreatedAt.Format(time.RFC3339)
		}

		detail := CallDetail{
			CallID:      call.ID,
			Direction:   call.Direction,
			PhoneNumber: phoneNumber,
			StartedAt:   startedAtStr,
			DurationSec: durationSeconds,
			DurationMin: minutes,
			Cost:        cost,
			Status:      call.Status,
		}

		// Filter by month if specified
		if req.Month == "" || monthKey == req.Month {
			allDetails = append(allDetails, detail)
			totalCost += cost
			totalUsage += minutes
		}

		// Aggregate monthly data
		monthData := monthlyData[monthKey]
		monthData.callCount++
		monthData.totalUsage += minutes
		monthData.totalCost += cost
		monthlyData[monthKey] = monthData
	}

	// Build monthly summaries
	var allMonths []MonthSummary
	for month, data := range monthlyData {
		allMonths = append(allMonths, MonthSummary{
			Month:      month,
			CallCount:  data.callCount,
			TotalUsage: data.totalUsage,
			TotalCost:  data.totalCost,
		})
	}
	// Sort months descending (newest first)
	for i := 0; i < len(allMonths)-1; i++ {
		for j := i + 1; j < len(allMonths); j++ {
			if allMonths[i].Month < allMonths[j].Month {
				allMonths[i], allMonths[j] = allMonths[j], allMonths[i]
			}
		}
	}

	// Get month summary if month filter is specified
	var monthSummary *MonthSummary
	if req.Month != "" {
		if monthData, ok := monthlyData[req.Month]; ok {
			monthSummary = &MonthSummary{
				Month:      req.Month,
				CallCount:  monthData.callCount,
				TotalUsage: monthData.totalUsage,
				TotalCost:  monthData.totalCost,
			}
		}
	}

	// Apply pagination
	total := len(allDetails)
	if req.Limit <= 0 {
		req.Limit = 50 // default: 50 items per page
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

	var paginatedDetails []CallDetail
	if start < total {
		paginatedDetails = allDetails[start:end]
	}

	return Response{
		Items:        paginatedDetails,
		Total:        total,
		Page:         req.Page,
		Limit:        req.Limit,
		TotalPages:   totalPages,
		TotalCost:    totalCost,
		TotalUsage:   totalUsage,
		MonthSummary: monthSummary,
		AllMonths:    allMonths,
	}, nil
}

func (h *Handler) Documentation() string {
	return "List detailed billing call history with individual call records showing time, duration, and cost"
}
