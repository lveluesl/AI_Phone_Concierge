package models

import "time"

type SpeakerType string

const (
    SpeakerCaller SpeakerType = "CALLER"
    SpeakerAgent  SpeakerType = "AGENT"
    SpeakerSystem SpeakerType = "SYSTEM"
)

type Transcript struct {
    ID        string    `bson:"_id" json:"id"`
    CallID    string    `bson:"callId" json:"callId"`
    CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
    TurnCount int       `bson:"turnCount,omitempty" json:"turnCount,omitempty"`
}

type TranscriptItem struct {
    ID           string      `bson:"_id" json:"id"`
    CallID       string      `bson:"callId" json:"callId,omitempty"`
    TranscriptID string      `bson:"transcriptId" json:"transcriptId"`
    CreatedAt    time.Time   `bson:"createdAt" json:"createdAt"`
    TsMs         int64       `bson:"tsMs" json:"tsMs"`
    Speaker      SpeakerType `bson:"speaker" json:"speaker"`
    Text         string      `bson:"text" json:"text"`
    Final        bool        `bson:"final" json:"final"`
    TurnType     string      `bson:"turnType" json:"turnType"` // TRANSCRIPT|FAQ|NOTE
}
