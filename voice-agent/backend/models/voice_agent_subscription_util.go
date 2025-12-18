package models

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Insert a new voice agent subscription into the database
func CreateVoiceAgentSubscription(ctx context.Context, s *Store, subscription *VoiceAgentSubscription) (*mongo.InsertOneResult, error) {
	// Set ID if not set
	if subscription.ID == "" {
		subscription.ID = RandomID()
	}
	
	// Set timestamps
	now := time.Now()
	subscription.CreatedAt = now
	subscription.UpdatedAt = now
	
	return s.Collection("voice_agent_subscriptions").InsertOne(ctx, subscription)
}

// Retrieve active voice agent subscription by user ID
func GetActiveVoiceAgentSubscriptionByUserID(ctx context.Context, s *Store, userID string) (*VoiceAgentSubscription, error) {
	var subscription VoiceAgentSubscription
	err := s.Collection("voice_agent_subscriptions").FindOne(ctx, bson.M{
		"userId": userID,
		"status": "ACTIVE",
	}).Decode(&subscription)
	if err != nil {
		return nil, err
	}
	return &subscription, nil
}

// Update a voice agent subscription in the database
func UpdateVoiceAgentSubscription(ctx context.Context, s *Store, id string, update bson.M) error {
	update["updatedAt"] = time.Now()
	_, err := s.Collection("voice_agent_subscriptions").UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	return err
}

// Update voice agent subscription by user ID
func UpdateVoiceAgentSubscriptionByUserID(ctx context.Context, s *Store, userID string, update bson.M) error {
	update["updatedAt"] = time.Now()
	_, err := s.Collection("voice_agent_subscriptions").UpdateOne(ctx, bson.M{"userId": userID}, bson.M{"$set": update})
	return err
}

