package models_test

import (
	"context"
	"sf1/voice-agent/backend/models"
	"testing"

	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestFAQ_Upsert(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("upsert", func(mt *mtest.T) {
		s := models.NewStore(mt.Client.Database("test"))
		mt.AddMockResponses(mtest.CreateSuccessResponse())
		id, err := models.UpsertFAQ(context.Background(), s, &models.FAQ{AgentID: "a1", Question: "q?", Answer: "a"})
		if err != nil || id == "" {
			t.Fatalf("UpsertFAQ failed: %v, id=%s", err, id)
		}
	})
}
