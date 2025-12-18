package models

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// CreatePhoneNumber inserts a new PhoneNumber document.
func CreatePhoneNumber(ctx context.Context, s *Store, pn *PhoneNumber) (string, error) {
	if pn == nil {
		return "", errors.New("phoneNumber is nil")
	}
	if pn.ID == "" {
		pn.ID = RandomID()
	}
	if pn.AgentID == "" {
		return "", errors.New("agentId is required")
	}
	if pn.PhoneNumber == "" {
		return "", errors.New("phoneNumber is required")
	}
	now := time.Now()
	if pn.CreatedAt.IsZero() {
		pn.CreatedAt = now
	}
	pn.UpdatedAt = now
	_, err := s.PhoneNumbers().InsertOne(ctx, pn)
	return pn.ID, err
}

// GetPhoneNumberByID retrieves a PhoneNumber by its ID.
func GetPhoneNumberByID(ctx context.Context, s *Store, id string) (*PhoneNumber, error) {
	var out PhoneNumber
	err := s.PhoneNumbers().FindOne(ctx, bson.M{"_id": id}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPhoneNumberByNumber retrieves a PhoneNumber by its phone number string.
func GetPhoneNumberByNumber(ctx context.Context, s *Store, phoneNumber string) (*PhoneNumber, error) {
	var out PhoneNumber
	err := s.PhoneNumbers().FindOne(ctx, bson.M{"phoneNumber": phoneNumber}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPhoneNumberByAgentID retrieves a PhoneNumber by agent ID (returns first match).
func GetPhoneNumberByAgentID(ctx context.Context, s *Store, agentID string) (*PhoneNumber, error) {
	var out PhoneNumber
	err := s.PhoneNumbers().FindOne(ctx, bson.M{"agentId": agentID}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPhoneNumbersByAgent returns phone numbers for a given agent.
func ListPhoneNumbersByAgent(ctx context.Context, s *Store, agentID string) ([]PhoneNumber, error) {
	cur, err := s.PhoneNumbers().Find(ctx, bson.M{"agentId": agentID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []PhoneNumber
	for cur.Next(ctx) {
		var pn PhoneNumber
		if err := cur.Decode(&pn); err != nil {
			return nil, err
		}
		out = append(out, pn)
	}
	return out, cur.Err()
}

// UpdatePhoneNumber updates a PhoneNumber document.
func UpdatePhoneNumber(ctx context.Context, s *Store, id string, update bson.M) error {
	update["updatedAt"] = time.Now()
	_, err := s.PhoneNumbers().UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

// DeletePhoneNumber deletes a PhoneNumber by ID.
func DeletePhoneNumber(ctx context.Context, s *Store, id string) error {
	_, err := s.PhoneNumbers().DeleteOne(ctx, bson.M{"_id": id})
	return err
}
