package delete_agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	"sf1/voice-agent/backend/config"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.delete_agent" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}

	if err := req.Validate(); err != nil {
		if e, ok := err.(*common.ResponseError); ok {
			return nil, e
		}
		return nil, common.InvalidParams(err.Error())
	}

	if !req.Allowed() {
		return nil, common.PermissionDenied("forbidden")
	}

	// Must be authenticated
	creds := httpmw.UserCredentialsFromContext(ctx)
	if creds == nil {
		return nil, common.Unauthenticated("missing or invalid auth token")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	// Get the default personal user for this credential
	user, err := httpmw.GetDefaultPersonalUser(ctx)
	if err != nil {
		return nil, common.Unauthenticated("no personal user access found")
	}

	agStore := Agent.NewStore(store.Database())

	// Find agent and verify ownership
	agent, err := Agent.GetAgentByID(ctx, agStore, req.AgentID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, common.InvalidParams("agent not found")
		}
		return nil, common.InternalError("failed to get agent")
	}

	if agent.UserID != user.ID {
		return nil, common.PermissionDenied("agent does not belong to user")
	}

	// Get all remaining agents for this user BEFORE deleting (excluding the one we're about to delete)
	allAgents, err := Agent.ListAgents(ctx, agStore, bson.M{
		"userId": user.ID,
		"_id":    bson.M{"$ne": req.AgentID}, // Exclude the agent we're about to delete
	})
	if err != nil {
		return nil, common.InternalError("failed to list agents")
	}

	// Find the most recent remaining agent
	var mostRecentAgent *Agent.Agent
	for i := range allAgents {
		if mostRecentAgent == nil || allAgents[i].CreatedAt.After(mostRecentAgent.CreatedAt) {
			mostRecentAgent = &allAgents[i]
		}
	}

	// If there's a most recent remaining agent, set it to ACTIVE BEFORE deleting
	// This ensures there's always an ACTIVE agent available for incoming calls
	if mostRecentAgent != nil {
		if err := Agent.UpdateAgent(ctx, agStore, mostRecentAgent.ID, bson.M{"status": "ACTIVE"}); err != nil {
			return nil, common.InternalError("failed to activate most recent agent")
		}
		// Set all other agents to INACTIVE
		_, err = agStore.Agents().UpdateMany(ctx, bson.M{
			"userId": user.ID,
			"_id":    bson.M{"$nin": []string{mostRecentAgent.ID, req.AgentID}},
		}, bson.M{"$set": bson.M{"status": "INACTIVE"}})
		if err != nil {
			// Log error but don't fail the request
		}

		// Update phone numbers that point to the deleted agent to point to the new active agent
		_, err = agStore.PhoneNumbers().UpdateMany(ctx, bson.M{
			"agentId": req.AgentID,
		}, bson.M{"$set": bson.M{"agentId": mostRecentAgent.ID}})
		if err != nil {
			// Log error but don't fail the request
		}
	}

	// Actually delete the agent from the database
	if err := Agent.DeleteAgent(ctx, agStore, req.AgentID); err != nil {
		return nil, common.InternalError("failed to delete agent")
	}

	// Check if user has any active agents now
	activeAgents, err := Agent.ListAgents(ctx, agStore, bson.M{
		"userId": user.ID,
		"status":  "ACTIVE",
	})
	if err != nil {
		return nil, common.InternalError("failed to check active agents")
	}

	// If no active agents remain, cancel the voice agent subscription
	if len(activeAgents) == 0 {
		subscription, err := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, agStore, user.ID)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, common.InternalError("failed to check subscription")
		}

		if subscription != nil && subscription.Status == "ACTIVE" {
			// Cancel Stripe subscription if it exists
			if subscription.StripeSubscriptionID != nil && *subscription.StripeSubscriptionID != "" {
				if err := cancelStripeSubscription(ctx, *subscription.StripeSubscriptionID); err != nil {
					// Log error but don't fail the request - we'll still mark subscription as cancelled
					// The subscription status will be updated via webhook or manual intervention
				}
			}

			// Update subscription status to CANCELLED
			if err := Agent.UpdateVoiceAgentSubscription(ctx, agStore, subscription.ID, bson.M{"status": "CANCELLED"}); err != nil {
				return nil, common.InternalError("failed to cancel subscription")
			}
		}
	}

	return Response{Success: true}, nil
}

// cancelStripeSubscription cancels a Stripe subscription
func cancelStripeSubscription(ctx context.Context, subscriptionID string) error {
	secretKey, err := config.GetStripeSecretKey()
	if err != nil {
		return fmt.Errorf("failed to get Stripe secret key: %w", err)
	}

	// Delete the subscription immediately (cancels it)
	req, err := http.NewRequestWithContext(ctx, "DELETE", fmt.Sprintf("https://api.stripe.com/v1/subscriptions/%s", subscriptionID), nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(secretKey, "")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("stripe API error: %s, body: %s", resp.Status, string(body))
	}

	return nil
}

func (h *Handler) Documentation() string {
	return `Delete Agent - permanently deletes a voice agent from the database and activates the most recent remaining agent.

Authentication: Required (Bearer token)

Parameters:
- agentId (string, required): ID of the agent to delete

Returns:
- success (boolean): Whether the deletion was successful

The agent is permanently removed from the database. If there are other agents, the most recent remaining agent will be set to ACTIVE. If no agents remain, the voice agent subscription will be cancelled.

Example:
{
  "method": "Agent.delete_agent",
  "params": {
    "agentId": "agent123"
  }
}`
}

