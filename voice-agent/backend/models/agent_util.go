package models
import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateAgent inserts a new Agent document and ensures required defaults.
func CreateAgent(ctx context.Context, s *Store, a *Agent) (*mongo.InsertOneResult, error) {
	if a == nil {
		return nil, errors.New("agent is nil")
	}
	if a.ID == "" {
		a.ID = RandomID()
	}
	if a.UserID == "" {
		return nil, errors.New("userId is required")
	}
	if a.Name == "" {
		return nil, errors.New("name is required")
	}
	if a.Status == "" {
		a.Status = "ACTIVE"
	}

	now := time.Now()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	if a.UpdatedAt.IsZero() {
		a.UpdatedAt = now
	}

	return s.Agents().InsertOne(ctx, a)
}

// GetAgentByID retrieves an agent by its ID.
func GetAgentByID(ctx context.Context, s *Store, id string) (*Agent, error) {
	var out Agent
	err := s.Agents().FindOne(ctx, bson.M{"_id": id}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAgentsByUserID retrieves all agents for a specific user.
func GetAgentsByUserID(ctx context.Context, s *Store, userID string) ([]*Agent, error) {
	cursor, err := s.Agents().Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var agents []*Agent
	if err := cursor.All(ctx, &agents); err != nil {
		return nil, err
	}
	return agents, nil
}

// UpdateAgent updates fields of an existing agent.
func UpdateAgent(ctx context.Context, s *Store, id string, update bson.M) error {
	update["updatedAt"] = time.Now()
	_, err := s.Agents().UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

// DeleteAgent removes an agent by ID.
func DeleteAgent(ctx context.Context, s *Store, id string) error {
	_, err := s.Agents().DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// ListAgents returns all agents matching a filter, with optional query options.
func ListAgents(ctx context.Context, s *Store, filter bson.M, opts ...*options.FindOptions) ([]Agent, error) {
	cur, err := s.Agents().Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []Agent
	for cur.Next(ctx) {
		var a Agent
		if err := cur.Decode(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, cur.Err()
}
