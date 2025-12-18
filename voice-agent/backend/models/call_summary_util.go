package models

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"


	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"sf1/shared/openrouter"
)

// CallSummaries returns the call_summaries collection.
func (s *Store) CallSummaries() *mongo.Collection {
	return s.Collection("call_summaries")
}

// InsertCallSummary inserts a CallSummary into the collection.
func InsertCallSummary(ctx context.Context, s *Store, summary *CallSummary) (string, error) {
	if summary == nil {
		return "", mongo.ErrNilDocument
	}
	if summary.ID == "" {
		summary.ID = RandomID()
	}
	if summary.CreatedAt.IsZero() {
		summary.CreatedAt = time.Now()
	}
	log.Printf("Inserting CallSummary: %+v", summary)
	_, err := s.CallSummaries().InsertOne(ctx, summary)
	return summary.ID, err
}

// GetCallSummaryByCallID retrieves a CallSummary by call ID.
func GetCallSummaryByCallID(ctx context.Context, s *Store, callID string) (*CallSummary, error) {
	var summary CallSummary
	err := s.CallSummaries().FindOne(ctx, bson.M{"callId": callID}).Decode(&summary)
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

// SummarizeCall summarizes all transcript items into a CallSummary via LLM.
func SummarizeCall(ctx context.Context, s *Store, callID string) (string, error) {
	if callID == "" {
		return "", errors.New("callID is required")
	}

	log.Printf("[voice_agent] starting summarization for call %s", callID)

	t, err := GetTranscriptByCallID(ctx, s, callID)
	if err != nil {
		log.Printf("[voice_agent] failed to get transcript for call %s: %v", callID, err)
		return "", fmt.Errorf("get transcript failed: %w", err)
	}

	log.Printf("[voice_agent] found transcript %s for call %s", t.ID, callID)

	var (
		items []*TranscriptItem
		retry int
	)
	for {
		items, err = ListTranscriptItems(ctx, s, t.ID, 0)
		if err != nil {
		log.Printf("[voice_agent] failed to list transcript items for transcript %s: %v", t.ID, err)
			return "", fmt.Errorf("list transcript items failed: %w", err)
		}
		if len(items) > 0 || retry >= 3 {
			break
		}
		retry++
		time.Sleep(300 * time.Millisecond)
	}
	if len(items) == 0 {
		log.Printf("[voice_agent] no transcript items found for transcript %s", t.ID)
		return "", errors.New("no transcript items found")
	}

	log.Printf("[voice_agent] found %d transcript items for call %s", len(items), callID)

	// ✅ use local AiChatMessage instead of models
	var memory []AiChatMessage
	for _, it := range items {
		role := AiMessageRoleUSER
		switch it.Speaker {
		case SpeakerAgent:
			role = AiMessageRoleAI
		case SpeakerSystem:
			role = AiMessageRoleSystem
		case SpeakerCaller:
			role = AiMessageRoleCALLER
		}
		memory = append(memory, AiChatMessage{
			Role:    role,
			Content: AiMessageContentWrapper{Text: &AiTextMessage{Text: it.Text}},
		})
	}

	log.Printf("[voice_agent] calling LLM for summarization with %d messages", len(memory))
	_, summary, err := GenerateAIResponse(ctx, s, "summarize", "", memory)
	if err != nil {
		log.Printf("[voice_agent] AI summarization failed for call %s: %v", callID, err)
		return "", fmt.Errorf("AI summarization failed: %w", err)
	}
	if summary == nil {
		log.Printf("[voice_agent] AI returned no summary for call %s", callID)
		return "", errors.New("AI returned no summary")
	}

	if summary.ID == "" {
		summary.ID = RandomID()
	}
	summary.CallID = callID
	summary.CreatedAt = time.Now()

	log.Printf("[voice_agent] ✅ saving summary for call %s", callID)
	_, err = InsertCallSummary(ctx, s, summary)
	if err != nil {
		return "", fmt.Errorf("insert call summary failed: %w", err)
	}

	if _, err := s.Calls().UpdateOne(ctx, bson.M{"_id": callID}, bson.M{"$set": bson.M{
		"summaryId": summary.ID,
		"updatedAt": time.Now(),
	}}); err != nil {
		return "", fmt.Errorf("update call summaryId failed: %w", err)
	}

	return summary.ID, nil
}

// GenerateAIResponse runs an LLM call for chat or summarize mode.
// mode = "chat" | "summarize"
func GenerateAIResponse(ctx context.Context, s *Store, mode string, reqText string, memory []AiChatMessage) (*AiChatMessage, *CallSummary, error) {
	if mode == "" {
		mode = "chat"
	}

	switch mode {
	case "chat":
		replyText, err := generateWithLLM(ctx, s, reqText, memory)
		if err != nil {
			return nil, nil, fmt.Errorf("LLM chat generation failed: %w", err)
		}
		reply := &AiChatMessage{
			ID:        RandomID(),
			Role:      AiMessageRoleAI,
			Content:   AiMessageContentWrapper{Text: &AiTextMessage{Text: replyText}},
			CreatedAt: time.Now().UTC(),
		}
		return reply, nil, nil

	case "summarize":
		summaryText, err := generateSummaryWithLLM(ctx, s, memory)
		if err != nil {
			return nil, nil, fmt.Errorf("LLM summary generation failed: %w", err)
		}
		summary := parseSummary(summaryText, "", "")
		return nil, summary, nil

	default:
		return nil, nil, fmt.Errorf("invalid operation: %s", mode)
	}
}

// ---------------- Internal helpers ----------------

// generateWithLLM handles normal conversational generation
func generateWithLLM(ctx context.Context, s *Store, text string, memory []AiChatMessage) (string, error) {
	client, err := openrouter.NewClientFromEnv()
	if err != nil {
		return "", err
	}

	messages := buildMessages(text, memory)
	resp, err := client.ChatCompletionsCreate(ctx, openrouter.ChatCompletionRequest{
		Model:       defaultModel(),
		Messages:    messages,
		Temperature: 0.7,
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("no choices returned from LLM")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

// generateSummaryWithLLM handles summarization generation
func generateSummaryWithLLM(ctx context.Context, s *Store, memory []AiChatMessage) (string, error) {
	client, err := openrouter.NewClientFromEnv()
	if err != nil {
		return "", err
	}
	messages := buildSummaryMessages(memory)
	resp, err := client.ChatCompletionsCreate(ctx, openrouter.ChatCompletionRequest{
		Model:       defaultModel(),
		Messages:    messages,
		Temperature: 0.3,
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("no choices returned from LLM")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

// buildMessages constructs chat history for chat mode
func buildMessages(text string, memory []AiChatMessage) []openrouter.Message {
	systemPrompt := "You are a helpful phone assistant. Keep responses concise and natural for speech."
	messages := []openrouter.Message{{Role: "system", Content: systemPrompt}}

	for _, msg := range memory {
		role := "user"
		switch msg.Role {
		case AiMessageRoleAI:
			role = "assistant"
		case AiMessageRoleSystem:
			role = "system"
		case AiMessageRoleCALLER:
			role = "caller"
		}
		content := ""
		if msg.Content.Text != nil {
			content = msg.Content.Text.Text
		}
		messages = append(messages, openrouter.Message{Role: role, Content: content})
	}

	messages = append(messages, openrouter.Message{Role: "user", Content: text})
	return messages
}

// buildSummaryMessages constructs input for summarize mode
func buildSummaryMessages(memory []AiChatMessage) []openrouter.Message {
	summaryPrompt := "You are a helpful assistant summarizing phone call transcripts. Output concise JSON summary."
	conversation := formatConversationForSummary(memory)
	return []openrouter.Message{
		{Role: "system", Content: summaryPrompt},
		{Role: "user", Content: "Please summarize this conversation:\n\n" + conversation},
	}
}

// formatConversationForSummary turns messages into readable transcript
func formatConversationForSummary(memory []AiChatMessage) string {
	var sb strings.Builder
	for i, msg := range memory {
		role := string(msg.Role)
		if msg.Content.Text != nil {
			sb.WriteString(fmt.Sprintf("[Turn %d] %s: %s\n", i+1, role, msg.Content.Text.Text))
		}
	}
	return sb.String()
}

// parseSummary builds a CallSummary struct from LLM output
func parseSummary(content string, callID, agentID string) *CallSummary {
	log.Printf("[voice_agent] parsing summary: %s", content)
	summary := &CallSummary{
		ID:         RandomID(),
		CallID:     callID,
		AgentID:    agentID,
		Text:       content,
		Confidence: 1.0,
		CreatedAt:  time.Now(),
		Summary:    ExtractedEntities{},
	}
	var structured struct {
		MainTopics    []string `json:"mainTopics"`
		KeyDecisions  []string `json:"keyDecisions"`
		FollowUpItems []string `json:"followUpItems"`
		FullSummary   string   `json:"fullSummary"`
	}
	if err := json.Unmarshal([]byte(content), &structured); err == nil {
		if structured.FullSummary != "" {
			summary.Text = structured.FullSummary
		}
	}
	return summary
}

func randomMessageID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return hex.EncodeToString(b)
}

func defaultModel() string { return "google/gemini-2.5-flash" }
