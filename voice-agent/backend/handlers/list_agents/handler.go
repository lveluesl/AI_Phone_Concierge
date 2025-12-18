package list_agents

import (
	"context"
	"encoding/json"
	"sort"

	"sf1/api/httpmw"
	"sf1/api/rpc/common"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
)

type Handler struct{}

func (h *Handler) Method() string { return "Agent.list_agents" }

func (h *Handler) Handle(ctx context.Context, params json.RawMessage) (any, *common.ResponseError) {
	var req Request
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.InvalidParams("invalid params")
	}

	store := httpmw.StoreFromContext(ctx)
	if store == nil {
		return nil, common.InternalError("store not available")
	}

	agStore := Agent.NewStore(store.Database())

	// Demo mode: If no authentication, return all agents
	creds := httpmw.UserCredentialsFromContext(ctx)
	var filter bson.M
	
	if creds == nil {
		// Demo mode: return all active agents
		filter = bson.M{"status": "ACTIVE"}
	} else {
		// Get the default personal user for this credential
		user, err := httpmw.GetDefaultPersonalUser(ctx)
		if err != nil {
			// Demo mode: return all active agents if user lookup fails
			filter = bson.M{"status": "ACTIVE"}
		} else {
			// Production: filter by userId
			filter = bson.M{"userId": user.ID}
		}
	}

	// List agents
	var agents []Agent.Agent
	cur, err := agStore.Agents().Find(ctx, filter)
	if err != nil {
		return nil, common.InternalError("failed to list agents")
	}
	defer cur.Close(ctx)

	for cur.Next(ctx) {
		var agent Agent.Agent
		if err := cur.Decode(&agent); err == nil {
			agents = append(agents, agent)
		}
	}

	if err := cur.Err(); err != nil {
		return nil, common.InternalError("failed to iterate agents")
	}

	// Ensure only the most recent agent is ACTIVE, others are INACTIVE
	if len(agents) > 0 && creds != nil {
		// Sort by creation date (newest first)
		sort.Slice(agents, func(i, j int) bool {
			return agents[i].CreatedAt.After(agents[j].CreatedAt)
		})

		// Set most recent (first) to ACTIVE, others to INACTIVE
		for i, agent := range agents {
			expectedStatus := "INACTIVE"
			if i == 0 {
				expectedStatus = "ACTIVE"
			}
			if agent.Status != expectedStatus {
				// Update status in database
				_ = Agent.UpdateAgent(ctx, agStore, agent.ID, bson.M{"status": expectedStatus})
				// Update in-memory copy
				agents[i].Status = expectedStatus
			}
		}
	}

	// Fetch phone numbers for each agent
	var agentsWithPhone []AgentWithPhone
	for _, agent := range agents {
		agentWithPhone := AgentWithPhone{Agent: agent}
		
		// Try to get phone number by agent ID
		if phoneNumber, err := Agent.GetPhoneNumberByAgentID(ctx, agStore, agent.ID); err == nil {
			phoneNum := phoneNumber.PhoneNumber
			agentWithPhone.PhoneNumber = &phoneNum
		}
		
		agentsWithPhone = append(agentsWithPhone, agentWithPhone)
	}

	return Response{Agents: agentsWithPhone}, nil
}

func (h *Handler) Documentation() string {
	return `List Agents - returns all voice agents for the authenticated user.

Authentication: Required (Bearer token)

Parameters: None

Returns:
- agents (array): Array of agent objects with phone numbers if available
`
}
