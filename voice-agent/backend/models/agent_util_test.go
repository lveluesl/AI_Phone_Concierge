package models_test

import (
	"context"
	"sf1/voice-agent/backend/models"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestAgent_CreateAndGet(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("create and get", func(mt *mtest.T) {
		s := models.NewStore(mt.Client.Database("test"))
		mt.AddMockResponses(mtest.CreateSuccessResponse())
		_, err := models.CreateAgent(context.Background(), s, &models.Agent{UserID: "u1", Name: "agent1"})
		if err != nil {
			t.Fatalf("CreateAgent failed: %v", err)
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.agents", mtest.FirstBatch, bson.D{{Key: "_id", Value: "id1"}}))
		got, err := models.GetAgentByID(context.Background(), s, "id1")
		if err != nil {
			t.Fatalf("GetAgentByID failed: %v", err)
		}
		if got == nil || got.ID != "id1" {
			t.Fatalf("unexpected: %+v", got)
		}
	})
}
