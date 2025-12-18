package models

import (
    "context"
    "errors"
    "sort"
    "time"
    "fmt"
    "log"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

// AppendTranscriptItem inserts a transcript item and returns its ID.
func AppendTranscriptItem(ctx context.Context, s *Store, item *TranscriptItem) (string, error) {
    if item == nil {
        return "", errors.New("item is nil")
    }

    if item.TranscriptID == "" && item.CallID != "" {
        tid, err := EnsureTranscript(ctx, s, item.CallID)
        if err != nil {
            return "", fmt.Errorf("failed to ensure transcript for call %s: %w", item.CallID, err)
        }
        item.TranscriptID = tid
    } else if item.TranscriptID == "" {
        return "", errors.New("missing both TranscriptID and CallID")
    }

    if item.ID == "" {
        item.ID = RandomID()
    }
    if item.CreatedAt.IsZero() {
        item.CreatedAt = time.Now()
    }
    if item.TurnType == "" {
        item.TurnType = "TRANSCRIPT"
    }
    if item.TsMs == 0 {
        item.TsMs = time.Now().UnixMilli()
    }

    _, err := s.TranscriptItems().InsertOne(ctx, item)
    if err != nil {
        return "", fmt.Errorf("insert transcript item failed: %w", err)
    }

    log.Printf("[voice_agent] ✅ appended %s: %q (callID=%s, transcriptID=%s)",
        item.Speaker, item.Text, item.CallID, item.TranscriptID)

    return item.ID, nil
}


// EnsureTranscript creates a transcript header for a call if not exists and returns its ID.
func EnsureTranscript(ctx context.Context, s *Store, callID string) (string, error) {
    if callID == "" { return "", errors.New("callId is required") }
    // Try to find existing transcript
    var t Transcript
    err := s.Transcripts().FindOne(ctx, bson.M{"callId": callID}).Decode(&t)
    if err == nil {
        return t.ID, nil
    }
    if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
        return "", err
    }
    // Create new transcript
    t = Transcript{ ID: RandomID(), CallID: callID, CreatedAt: time.Now(), TurnCount: 0 }
    if _, err := s.Transcripts().InsertOne(ctx, &t); err != nil { return "", err }
    // Also backfill call field
    _, _ = s.Calls().UpdateOne(ctx, bson.M{"_id": callID}, bson.M{"$set": bson.M{"transcriptId": t.ID, "hasTranscript": true, "updatedAt": time.Now()}})
    return t.ID, nil
}

// GetTranscriptByCallID returns the transcript header by call id, if exists.
func GetTranscriptByCallID(ctx context.Context, s *Store, callID string) (*Transcript, error) {
    if callID == "" { return nil, errors.New("callId is required") }
    var t Transcript
    err := s.Transcripts().FindOne(ctx, bson.M{"callId": callID}).Decode(&t)
    if err != nil { return nil, err }
    return &t, nil
}

// ListTranscriptItems returns transcript items by transcript id ordered by tsMs ascending.
func ListTranscriptItems(ctx context.Context, s *Store, transcriptID string, limit int64) ([]*TranscriptItem, error) {
    if transcriptID == "" { return nil, errors.New("transcriptId is required") }
    cur, err := s.TranscriptItems().Find(ctx, bson.M{"transcriptId": transcriptID})
    if err != nil { return nil, err }
    defer cur.Close(ctx)
    var out []*TranscriptItem
    for cur.Next(ctx) {
        var it TranscriptItem
        if err := cur.Decode(&it); err != nil { return nil, err }
        out = append(out, &it)
    }
    // Optional: sort by TsMs if not guaranteed by index
    if len(out) > 1 {
        sort.Slice(out, func(i, j int) bool { return out[i].TsMs < out[j].TsMs })
    }
    if limit > 0 && int64(len(out)) > limit {
        out = out[:limit]
    }
    return out, cur.Err()
}

// FinalizeTranscript marks a transcript as ended and updates timestamps.
func FinalizeTranscript(ctx context.Context, s *Store, callID string) (string, error) {
    if callID == "" {
        return "", errors.New("callID is required")
    }

    t, err := GetTranscriptByCallID(ctx, s, callID)
    if err != nil {
        return "", fmt.Errorf("get transcript failed: %w", err)
    }

    _, err = s.Transcripts().UpdateOne(ctx,
        bson.M{"_id": t.ID},
        bson.M{"$set": bson.M{
            "endedAt":   time.Now(),
            "updatedAt": time.Now(),
        }},
    )
    if err != nil {
        return "", fmt.Errorf("update transcript failed: %w", err)
    }

    log.Printf("[voice_agent] ✅ finalized transcript for call %s", callID)
    return t.ID, nil
}