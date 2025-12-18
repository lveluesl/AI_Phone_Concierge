package twilio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sf1/voice-agent/backend/config"
	Agent "sf1/voice-agent/backend/models"

	"go.mongodb.org/mongo-driver/bson"
)

// ---------------------------------------------
//  Twilio CallResponse
// ---------------------------------------------

type CallResponse struct {
	Sid       string `json:"sid"`
	Status    string `json:"status"`
	To        string `json:"to"`
	From      string `json:"from"`
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`
	Duration  string `json:"duration,omitempty"`
	Price     string `json:"price,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	ErrorMsg  string `json:"error_message,omitempty"`
}

// ---------------------------------------------
//  Add Call() method onto existing Client
// ---------------------------------------------

func (c *Client) Call(ctx context.Context, form url.Values) (*CallResponse, error) {
	// Build Twilio REST API URL
	base := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s", c.accountSID)
	req, err := http.NewRequestWithContext(ctx, "POST", base+"/Calls.json", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.accountSID, c.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	log.Printf("[twilio][call] POST to Twilio API: To=%s, From=%s", form.Get("To"), form.Get("From"))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("[twilio][call] ❌ HTTP request failed: %v", err)
		return nil, fmt.Errorf("twilio API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("[twilio][call] ❌ Twilio API error (%d): %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("twilio API error (%d): %s", resp.StatusCode, string(body))
	}

	var tw CallResponse
	if err := json.Unmarshal(body, &tw); err != nil {
		log.Printf("[twilio][call] ❌ Failed to parse response: %v, body: %s", err, string(body))
		return nil, fmt.Errorf("failed to parse twilio response: %w", err)
	}

	// Verify Twilio accepted the call
	if tw.Sid == "" {
		log.Printf("[twilio][call] ❌ Twilio response missing CallSid: %+v", tw)
		return nil, fmt.Errorf("twilio response missing CallSid")
	}

	// Check for error codes in response
	if tw.ErrorCode != "" || tw.ErrorMsg != "" {
		log.Printf("[twilio][call] ❌ Twilio returned error: code=%s, msg=%s, sid=%s", tw.ErrorCode, tw.ErrorMsg, tw.Sid)
		return &tw, fmt.Errorf("twilio call error: code=%s, message=%s", tw.ErrorCode, tw.ErrorMsg)
	}

	// Check call status - if it's already failed, that's an error
	if tw.Status == "failed" || tw.Status == "busy" || tw.Status == "no-answer" || tw.Status == "canceled" {
		log.Printf("[twilio][call] ⚠️  Twilio call status indicates failure: status=%s, sid=%s", tw.Status, tw.Sid)
		// Still return the response, but log the warning
	}

	log.Printf("[twilio][call] ✅ Call accepted by Twilio: sid=%s, status=%s, to=%s, from=%s", tw.Sid, tw.Status, tw.To, tw.From)

	return &tw, nil
}

// ---------------------------------------------
//  OutboundService – clean high-level API
// ---------------------------------------------

type OutboundService struct {
	store  *Agent.Store
	client *Client
}

func NewOutboundService(store *Agent.Store) (*OutboundService, error) {
	cli, err := New() // ← reuse client.go/Client.New()
	if err != nil {
		return nil, err
	}
	return &OutboundService{store: store, client: cli}, nil
}

// High-level outbound dial
func (s *OutboundService) DialOutboundCall(ctx context.Context, agentID, to, callID string, attempt int) (*CallResponse, error) {
	if attempt <= 0 {
		attempt = 1
	}
	log.Printf("[outbound] starting dial: agentID=%s, to=%s, callID=%s, attempt=%d", agentID, to, callID, attempt)

	// 1) find agent's Twilio number
	from, err := Agent.GetPhoneNumberByAgentID(ctx, s.store, agentID)
	if err != nil {
		log.Printf("[outbound] ❌ agent %s has no twilio number: %v", agentID, err)
		return nil, fmt.Errorf("agent has no twilio number: %w", err)
	}
	phoneNumber := from.PhoneNumber
	log.Printf("[outbound] using phone number: %s for agent %s", phoneNumber, agentID)

	webhook := config.GetTwilioWebhookBaseURL() + "/webhook/twilio/voice/outbound"

	// Validate webhook URL - Twilio cannot reach localhost
	if strings.Contains(webhook, "localhost") || strings.Contains(webhook, "127.0.0.1") {
		err := fmt.Errorf("webhook URL cannot be localhost: %s (use ngrok for local testing)", webhook)
		log.Printf("[outbound] ❌ %v", err)
		return nil, err
	}

	// Validate webhook URL format
	if !strings.HasPrefix(webhook, "http://") && !strings.HasPrefix(webhook, "https://") {
		err := fmt.Errorf("invalid webhook URL format: %s (must start with http:// or https://)", webhook)
		log.Printf("[outbound] ❌ %v", err)
		return nil, err
	}

	log.Printf("[outbound] webhook URL validated: %s", webhook)

	// 2) Twilio REST POST args
	form := url.Values{}
	form.Set("To", to)
	form.Set("From", phoneNumber)
	form.Set("Url", webhook)
	form.Set("StatusCallback", webhook)
	// Enable Answering Machine Detection (AMD) to get accurate AnsweredBy values
	form.Set("MachineDetection", "Enable")
	form.Set("MachineDetectionTimeout", "10") // Wait up to 10 seconds for detection

	log.Printf("[outbound] calling Twilio API: from=%s, to=%s, webhook=%s", phoneNumber, to, webhook)

	// 3) place real outbound call
	twResp, err := s.client.Call(ctx, form)
	if err != nil {
		log.Printf("[outbound] ❌ Twilio API call failed: %v", err)
		// Update DB with FAILED status
		_, updateErr := s.store.Calls().UpdateByID(
			ctx,
			callID,
			bson.M{"$set": bson.M{
				"status":    "FAILED",
				"attempts":  attempt,
				"updatedAt": time.Now(),
			}},
		)
		if updateErr != nil {
			log.Printf("[outbound] ⚠️  failed to update call status in DB: %v", updateErr)
		}
		return nil, fmt.Errorf("failed to dial outbound call: %w", err)
	}

	// Verify Twilio response
	if twResp.Sid == "" {
		err := fmt.Errorf("twilio response missing CallSid")
		log.Printf("[outbound] ❌ %v", err)
		// Update DB with FAILED status
		_, _ = s.store.Calls().UpdateByID(
			ctx,
			callID,
			bson.M{"$set": bson.M{
				"status":    "FAILED",
				"attempts":  attempt,
				"updatedAt": time.Now(),
			}},
		)
		return nil, err
	}

	// Check if Twilio returned an error in the response
	if twResp.ErrorCode != "" || twResp.ErrorMsg != "" {
		log.Printf("[outbound] ⚠️  Twilio returned error in response: code=%s, msg=%s", twResp.ErrorCode, twResp.ErrorMsg)
		// Still update with the SID, but mark as failed
		_, _ = s.store.Calls().UpdateByID(
			ctx,
			callID,
			bson.M{"$set": bson.M{
				"twilioCallSid": twResp.Sid,
				"status":        "FAILED",
				"attempts":      attempt,
				"updatedAt":     time.Now(),
			}},
		)
		return twResp, fmt.Errorf("twilio call error: code=%s, message=%s", twResp.ErrorCode, twResp.ErrorMsg)
	}

	log.Printf("[outbound] ✅ Call successfully initiated: sid=%s, status=%s", twResp.Sid, twResp.Status)

	// 4) update DB with outbound SID and status
	_, err = s.store.Calls().UpdateByID(
		ctx,
		callID,
		bson.M{"$set": bson.M{
			"twilioCallSid": twResp.Sid,
			"status":        "CALLING",
			"attempts":      attempt,
			"updatedAt":     time.Now(),
		}},
	)
	if err != nil {
		log.Printf("[outbound] ⚠️  failed to update call in DB: %v (but call was initiated)", err)
		// Don't fail the whole operation if DB update fails - call was already initiated
	} else {
		log.Printf("[outbound] ✅ Call record updated in DB: callID=%s, twilioSid=%s", callID, twResp.Sid)
	}

	return twResp, nil
}
