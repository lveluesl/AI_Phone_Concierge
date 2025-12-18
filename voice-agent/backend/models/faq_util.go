package models

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UpsertFAQ inserts or updates an FAQ document.
func UpsertFAQ(ctx context.Context, s *Store, f *FAQ) (string, error) {
	if f == nil {
		return "", errors.New("faq is nil")
	}
	if f.AgentID == "" {
		return "", errors.New("agentId is required")
	}
	if f.Question == "" {
		return "", errors.New("question is required")
	}
	if f.Answer == "" {
		return "", errors.New("answer is required")
	}

	now := time.Now()
	f.UpdatedAt = now
	if f.ID == "" {
		f.ID = RandomID()
	}

	opts := options.Update().SetUpsert(true)
	_, err := s.FAQs().UpdateByID(ctx, f.ID, bson.M{"$set": f}, opts)
	return f.ID, err
}

// ListFAQsByAgent retrieves all FAQs associated with a given agent.
func ListFAQsByAgent(ctx context.Context, s *Store, agentID string) ([]FAQ, error) {
	cur, err := s.FAQs().Find(ctx, bson.M{"agentId": agentID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []FAQ
	for cur.Next(ctx) {
		var f FAQ
		if err := cur.Decode(&f); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, cur.Err()
}
