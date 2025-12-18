package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"sf1/api/httpmw"
	"sf1/api/models"
	mongoutil "sf1/api/mongo"
	"sf1/api/rpc"
	"sf1/rpcz"
	"sf1/voice-agent/backend/config"
	"sf1/voice-agent/backend/openrouter"

	// Voice agent packages
	"sf1/voice-agent/backend/deepgram"
	"sf1/voice-agent/backend/elevenlabs"
	Agent "sf1/voice-agent/backend/models"
	"sf1/voice-agent/backend/sessions"
	twilio "sf1/voice-agent/backend/twilio"

	// Voice agent RPC handlers
	vaAppendTranscript "sf1/voice-agent/backend/handlers/append_transcript"
	vaCheckPro "sf1/voice-agent/backend/handlers/check_pro_requirement"
	vaCreateAgent "sf1/voice-agent/backend/handlers/create_agent"
	vaCreateProSubscription "sf1/voice-agent/backend/handlers/create_pro_subscription"
	vaCreateScheduledOutbound "sf1/voice-agent/backend/handlers/create_scheduled_outbound_call"
	vaCreateSubscription "sf1/voice-agent/backend/handlers/create_voice_agent_subscription"
	vaDeleteAgent "sf1/voice-agent/backend/handlers/delete_agent"
	vaDeleteCallSummary "sf1/voice-agent/backend/handlers/delete_call_summary"
	vaEndCall "sf1/voice-agent/backend/handlers/end_call"
	vaFinalizeTranscript "sf1/voice-agent/backend/handlers/finalize_transcript"
	vaGenerateAI "sf1/voice-agent/backend/handlers/generate_ai_phone_response"
	vaGetAgent "sf1/voice-agent/backend/handlers/get_agent"
	vaGetCall "sf1/voice-agent/backend/handlers/get_call"
	vaGetCallSummary "sf1/voice-agent/backend/handlers/get_call_summary"
	vaListAgents "sf1/voice-agent/backend/handlers/list_agents"
	vaListBillingCallDetails "sf1/voice-agent/backend/handlers/list_billing_call_details"
	vaListBillingHistory "sf1/voice-agent/backend/handlers/list_billing_history"
	vaListCalls "sf1/voice-agent/backend/handlers/list_calls"
	vaListFAQs "sf1/voice-agent/backend/handlers/list_faqs"
	vaListTranscriptItems "sf1/voice-agent/backend/handlers/list_transcript_items"
	vaProcessCall "sf1/voice-agent/backend/handlers/process_phone_call"
	vaProvisionNumber "sf1/voice-agent/backend/handlers/provision_phone_number"
	vaStartInbound "sf1/voice-agent/backend/handlers/start_inbound_call"
	stripe_webhook "sf1/voice-agent/backend/handlers/stripe_webhook"
	vaSummarizeCall "sf1/voice-agent/backend/handlers/summarize_call"
	vaUpdateAgent "sf1/voice-agent/backend/handlers/update_agent"
	vaUpsertFAQ "sf1/voice-agent/backend/handlers/upsert_faq"

	// Authentication handlers (needed for Register page)
	"sf1/api/rpc/handlers/login_by_email_verification"
	"sf1/api/rpc/handlers/send_login_code_email"

	"go.mongodb.org/mongo-driver/bson"
)

// corsMiddleware adds CORS headers to allow frontend access
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from frontend dev server
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// --- Initialize Mongo ---
	_ = os.Setenv("TZ", "UTC")
	mongoURI, err := config.GetMongoURI()
	if err != nil {
		log.Fatalf("Mongo URI not set or invalid: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, connErr := mongoutil.Connect(ctx, mongoURI)
	if connErr != nil {
		log.Fatalf("Mongo connection failed: %v", connErr)
	}
	defer mongoClient.Disconnect(context.Background())

	dbName := config.GetMongoDatabaseName(mongoURI)
	log.Printf("connected to Mongo; using database: %s", dbName)

	// Create server-level context for background workers (outbound queue, etc.)
	// This context lives for the lifetime of the server, not individual requests
	serverCtx, serverCancel := context.WithCancel(context.Background())
	defer serverCancel()

	store := models.NewStore(mongoClient.Database(dbName))
	srv := rpc.NewServer().WithStore(store)

	// Register authentication handlers (for Register page)
	srv.Register(&send_login_code_email.Handler{})
	srv.Register(&login_by_email_verification.Handler{})

	// Register voice agent handlers
	srv.Register(&vaCheckPro.Handler{})
	srv.Register(&vaCreateSubscription.Handler{})
	srv.Register(&vaCreateProSubscription.Handler{})
	srv.Register(&vaCreateAgent.Handler{})
	srv.Register(&vaCreateScheduledOutbound.Handler{})
	srv.Register(&vaUpdateAgent.Handler{})
	srv.Register(&vaDeleteAgent.Handler{})
	srv.Register(&vaProvisionNumber.Handler{})
	srv.Register(&vaGetAgent.Handler{})
	srv.Register(&vaListAgents.Handler{})
	srv.Register(&vaListBillingHistory.Handler{})
	srv.Register(&vaListBillingCallDetails.Handler{})
	srv.Register(&vaListFAQs.Handler{})
	srv.Register(&vaGetCall.Handler{})
	srv.Register(&vaGetCallSummary.Handler{})
	srv.Register(&vaDeleteCallSummary.Handler{})
	srv.Register(&vaListCalls.Handler{})
	srv.Register(&vaListTranscriptItems.Handler{})
	srv.Register(&vaAppendTranscript.Handler{})
	srv.Register(&vaUpsertFAQ.Handler{})
	srv.Register(&vaStartInbound.Handler{})
	srv.Register(&vaEndCall.Handler{})
	srv.Register(&vaFinalizeTranscript.Handler{})
	srv.Register(&vaSummarizeCall.Handler{})
	srv.Register(&vaProcessCall.Handler{})
	srv.Register(&vaGenerateAI.Handler{})

	// Set global stores for twilio and sessions packages
	agentStore := Agent.NewStore(store.Database())
	twilio.GlobalStore = agentStore
	sessions.GlobalStore = agentStore
	twilio.DefaultGreeting = "Hello, this is your financial assistant. What can I do for you today?"

	mux := http.NewServeMux()
	mux.Handle("/rpc", srv.Handler())
	mux.HandleFunc("/ws/twilio", twilio.WS)

	// --- Agent Creation Endpoint ---
	mux.HandleFunc("/agent/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			UserID   string `json:"userId"`
			Name     string `json:"name"`
			Greeting string `json:"greeting"`
			Tone     string `json:"tone"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		agStore := Agent.NewStore(store.Database())
		agent := &Agent.Agent{
			UserID:   req.UserID,
			Name:     req.Name,
			Greeting: req.Greeting,
			Tone:     req.Tone,
			Status:   "ACTIVE",
			Settings: Agent.AgentSettings{
				MaxSingleCallDuration: 15,
				EnableRecording:       false,
				EscalationEnabled:     false,
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		res, err := Agent.CreateAgent(r.Context(), agStore, agent)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to create agent: %v", err), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"ok":       true,
			"agentID":  agent.ID,
			"inserted": res.InsertedID,
		})
	})

	// --- Stripe Webhook for Voice Agent Subscriptions ---
	mux.Handle("/webhook/stripe/voice-agent", httpmw.WithStore(store)(http.HandlerFunc(stripe_webhook.HandleStripeWebhook)))

	// --- Twilio Inbound Webhook ---
	mux.HandleFunc("/webhook/twilio/voice/inbound", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		_ = r.ParseForm()
		from := r.Form.Get("From")
		to := r.Form.Get("To")
		callSid := r.Form.Get("CallSid")

		// =============== QUEUE CONTROL ===============
		// If this call is already in the queue
		if twilio.QueuePosition(callSid) >= 0 {
			// not its turn yet
			if !twilio.CanStartCall() {
				pos := twilio.QueuePosition(callSid) + 1

				w.Header().Set("Content-Type", "text/xml")
				fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <Say voice="alice">
        Please hold. An agent will be with you shortly.
        You are currently number %d in the queue.
    </Say>
    <Pause length="30"/>
    <Redirect method="POST">/webhook/twilio/voice/inbound</Redirect>
</Response>`, pos)
				return
			}

			// its now able to start
			twilio.NotifyCallStarted()
			goto CONNECT_STREAM
		}

		// Not in queue yet
		if !twilio.CanStartCall() {
			twilio.EnqueueInbound(callSid)

			pos := twilio.QueuePosition(callSid) + 1

			w.Header().Set("Content-Type", "text/xml")
			fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <Say voice="alice">
        Please hold. An agent will be with you shortly.
        You are currently number %d in the queue.
    </Say>
    <Pause length="30"/>
    <Redirect method="POST">/webhook/twilio/voice/inbound</Redirect>
</Response>`, pos)
			return
		}

		twilio.NotifyCallStarted()

	CONNECT_STREAM:

		agStore := Agent.NewStore(store.Database())
		var agent *Agent.Agent

		// Find the most recently created phone number record for this number
		// Query all phone numbers with this number, sort by createdAt descending
		var phoneNumbers []Agent.PhoneNumber
		cur, err := agStore.PhoneNumbers().Find(r.Context(), bson.M{"phoneNumber": to})
		if err == nil {
			for cur.Next(r.Context()) {
				var pn Agent.PhoneNumber
				if err := cur.Decode(&pn); err == nil {
					phoneNumbers = append(phoneNumbers, pn)
				}
			}
		}
		cur.Close(r.Context())

		// Find the most recent phone number by sorting in code
		if len(phoneNumbers) > 0 {
			// Sort by CreatedAt descending to get most recent
			mostRecent := phoneNumbers[0]
			for _, pn := range phoneNumbers {
				if pn.CreatedAt.After(mostRecent.CreatedAt) {
					mostRecent = pn
				}
			}

			// Get the agent for the most recent phone number
			agent, err = Agent.GetAgentByID(r.Context(), agStore, mostRecent.AgentID)
			if err != nil {
				log.Printf("[inbound] found phone but failed to load agent: %v", err)
				agent = nil
			} else {
				log.Printf("[inbound] ✅ found MOST RECENT agent by phone: %s (greeting: %s)", agent.Name, agent.Greeting)
			}
		}

		// Fallback: if no phone number found, search for most recent active agent
		if agent == nil {
			log.Printf("[inbound] phone number %s not found in DB or no ACTIVE agent found, searching for most recent active agent", to)
			var activeAgents []Agent.Agent
			cur, err := agStore.Agents().Find(r.Context(), bson.M{"status": "ACTIVE"})
			if err == nil {
				for cur.Next(r.Context()) {
					var a Agent.Agent
					if err := cur.Decode(&a); err == nil {
						activeAgents = append(activeAgents, a)
					}
				}
			}
			cur.Close(r.Context())

			// Find most recent active agent
			if len(activeAgents) > 0 {
				mostRecent := activeAgents[0]
				for _, a := range activeAgents {
					if a.CreatedAt.After(mostRecent.CreatedAt) {
						mostRecent = a
					}
				}
				agent = &mostRecent
				log.Printf("[inbound] ✅ using most recent active agent: %s (ID: %s)", agent.Name, agent.ID)
			} else {
				log.Printf("[inbound] ⚠️ no ACTIVE agents found, will create default agent")
			}
		}

		if agent == nil {
			log.Println("[inbound] no agent found; creating default agent")
			def := &Agent.Agent{
				UserID:   "system",
				Name:     "Default Savi Agent",
				Greeting: "Hello! This is your AI voice assistant.",
				Tone:     "friendly",
				Status:   "ACTIVE",
				Settings: Agent.AgentSettings{
					MaxSingleCallDuration: 15,
					EnableRecording:       false,
					EscalationEnabled:     false,
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			if _, err := Agent.CreateAgent(r.Context(), agStore, def); err == nil {
				agent = def
			}
		}

		var callID string
		if agent != nil {
			c := &Agent.Call{AgentID: agent.ID, Direction: "IN", From: from, To: to, Status: "IN_PROGRESS", TwilioCallSid: callSid}
			if id, err := Agent.CreateInboundCall(r.Context(), agStore, c); err == nil {
				callID = id
				_, _ = Agent.EnsureTranscript(r.Context(), agStore, id)
			}
		}

		base := strings.TrimRight(config.GetTwilioWebhookBaseURL(), "/")
		wss := strings.Replace(base, "https://", "wss://", 1)
		wsURL := wss + "/ws/twilio"

		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<Response><Connect><Stream url="%s">
<Parameter name="callSid" value="%s"/>
<Parameter name="agentId" value="%s"/>
<Parameter name="callId" value="%s"/>
</Stream></Connect></Response>`, wsURL, callSid, agent.ID, callID)
	})

	// --- Start Outbound Call via HTTP ---
	mux.HandleFunc("/call/outbound/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}

		var req struct {
			AgentID      string   `json:"agentId"`
			To           string   `json:"to"`
			Instructions string   `json:"instructions"`
			Files        []string `json:"files"`
			MaxAttempts  int      `json:"maxAttempts"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", 400)
			return
		}

		agStore := Agent.NewStore(store.Database())
		maxAttempts := req.MaxAttempts
		if maxAttempts <= 0 {
			maxAttempts = Agent.DefaultOutboundMaxAttempts
		}

		// 1) --- Create outbound DB record ---
		call := &Agent.Call{
			AgentID:      req.AgentID,
			Direction:    "OUT",
			To:           req.To,
			Status:       "PENDING",
			Instructions: req.Instructions,
			MaxAttempts:  maxAttempts,
			Attempts:     0,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		callID, err := Agent.CreateOutboundCall(r.Context(), agStore, call)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to create outbound call: %v", err), 500)
			return
		}

		// 2) --- Push into Outbound Scheduler Queue ---
		// Use serverCtx instead of r.Context() so queue workers don't shut down
		// when the HTTP request completes
		scheduler := twilio.GetGlobalOutboundScheduler(agStore)
		scheduler.Enqueue(serverCtx, twilio.OutboundTask{
			AgentID:      req.AgentID,
			To:           req.To,
			CallID:       callID,
			Instructions: req.Instructions,
			MaxAttempts:  maxAttempts,
		})

		// respond immediately
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":     true,
			"callId": callID,
			"queued": true,
		})
	})

	// --- Twilio Outbound Webhook ---
	mux.HandleFunc("/webhook/twilio/voice/outbound", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		_ = r.ParseForm()
		callSid := r.Form.Get("CallSid")
		from := r.Form.Get("From")
		to := r.Form.Get("To")
		callStatus := r.Form.Get("CallStatus")
		callbackEvent := r.Form.Get("CallStatusCallbackEvent")
		answeredBy := r.Form.Get("AnsweredBy")
		callDuration := r.Form.Get("CallDuration")

		agStore := Agent.NewStore(store.Database())

		// Check if this is a status callback (not initial call setup)
		isStatusCallback := callbackEvent != "" || callDuration != ""
		if isStatusCallback {
			// This is a status callback from Twilio
			log.Printf("[outbound][status] received status callback: callSid=%s, event=%s, status=%s, answeredBy=%s, duration=%s", callSid, callbackEvent, callStatus, answeredBy, callDuration)

			// Find call by TwilioCallSid
			var call *Agent.Call
			err := agStore.Calls().FindOne(r.Context(), bson.M{"twilioCallSid": callSid}).Decode(&call)
			if err != nil {
				log.Printf("[outbound][status] call not found for callSid=%s: %v", callSid, err)
				w.WriteHeader(http.StatusOK)
				return
			}

			// Check if this is an outbound call that should be retried
			if call.Direction == "OUT" && call.AgentID != "" {
				// Don't retry if call is already COMPLETED successfully (with longer duration)
				// Only retry if status is not COMPLETED or if it's a very short call
				shouldRetry := false
				retryReason := ""

				// Parse call duration
				var duration int
				if callDuration != "" {
					_, _ = fmt.Sscanf(callDuration, "%d", &duration)
				}

				// If answeredBy is "human", definitely don't retry - check this first
				if answeredBy == "human" {
					log.Printf("[outbound][status] call %s answered by human (duration=%ds), no retry needed", call.ID, duration)
					shouldRetry = false
				} else {
					// Check for voicemail - Twilio AMD returns various machine detection values:
					// machine_start, machine_end_beep, machine_end_silence, machine_end_other, or just "machine"
					if answeredBy == "machine" || 
						answeredBy == "machine_start" || 
						answeredBy == "machine_end_beep" || 
						answeredBy == "machine_end_silence" || 
						answeredBy == "machine_end_other" {
						shouldRetry = true
						retryReason = fmt.Sprintf("voicemail (answeredBy=%s)", answeredBy)
						log.Printf("[outbound][status] detected voicemail for call %s (callSid=%s, answeredBy=%s)", call.ID, callSid, answeredBy)
					}

					// Check for voicemail when AnsweredBy is empty/None but duration suggests voicemail
					// Note: Even with AMD enabled, answeredBy can be empty or "None" in some cases
					// Voicemail typically lasts 10-60 seconds (greeting + beep), but no actual conversation
					if callStatus == "completed" && (answeredBy == "" || answeredBy == "None") && duration > 0 {
						// If duration is between 5-60 seconds and answeredBy is empty/None, likely voicemail
						// This handles cases where AMD doesn't detect voicemail properly or returns "None"
						if duration >= 5 && duration <= 60 {
							shouldRetry = true
							retryReason = fmt.Sprintf("possible_voicemail (answeredBy=%s, duration=%ds)", answeredBy, duration)
							log.Printf("[outbound][status] detected possible voicemail for call %s (callSid=%s, duration=%ds, answeredBy=%s)", call.ID, callSid, duration, answeredBy)
						} else if duration > 60 {
							// Longer calls (>60s) with empty/None answeredBy might be actual conversations
							// But we should be cautious - if AMD is enabled and returns empty/None for long calls,
							// it might still be voicemail. However, to avoid false positives, we'll assume success.
							log.Printf("[outbound][status] call %s completed (duration=%ds, answeredBy=%s), assuming successful (may be false positive)", call.ID, duration, answeredBy)
						}
					}
				}

				// Check for early hangup (completed with very short duration, e.g., < 5 seconds)
				if callStatus == "completed" && callDuration != "" {
					// If call completed in less than 5 seconds, likely user hung up immediately
					if duration > 0 && duration < 5 {
						shouldRetry = true
						retryReason = fmt.Sprintf("early_hangup (duration=%ds)", duration)
						log.Printf("[outbound][status] detected early hangup for call %s (callSid=%s, duration=%ds)", call.ID, callSid, duration)
					} else if duration >= 5 && answeredBy != "" && answeredBy != "machine" {
						// Call completed with reasonable duration and was answered by human, don't retry
						log.Printf("[outbound][status] call %s completed successfully (duration=%ds, answeredBy=%s), no retry needed", call.ID, duration, answeredBy)
					}
				}

				// Also check for no-answer status
				if callStatus == "no-answer" {
					shouldRetry = true
					retryReason = "no-answer"
					log.Printf("[outbound][status] detected no-answer for call %s (callSid=%s)", call.ID, callSid)
				}

				// Also check for failed, busy, or canceled status
				if callStatus == "failed" || callStatus == "busy" || callStatus == "canceled" {
					shouldRetry = true
					retryReason = callStatus
					log.Printf("[outbound][status] detected %s status for call %s (callSid=%s)", callStatus, call.ID, callSid)
				}

				// Trigger retry if needed
				if shouldRetry {
					maxAttempts := call.MaxAttempts
					if maxAttempts <= 0 {
						maxAttempts = Agent.DefaultOutboundMaxAttempts
					}

					// Only retry if we haven't exceeded max attempts and call is not already COMPLETED
					// Check if call status is already COMPLETED to avoid retrying successful calls
					if call.Status != "COMPLETED" && call.Attempts < maxAttempts {
						log.Printf("[outbound][status] triggering retry for call %s: reason=%s, current attempts=%d/%d", call.ID, retryReason, call.Attempts, maxAttempts)

						// Get the scheduler and enqueue a retry
						scheduler := twilio.GetGlobalOutboundScheduler(agStore)
						scheduler.Enqueue(serverCtx, twilio.OutboundTask{
							AgentID:      call.AgentID,
							To:           call.To,
							CallID:       call.ID,
							Instructions: call.Instructions,
							Attempts:     call.Attempts,
							MaxAttempts:  maxAttempts,
						})

						// Update call status to PENDING for retry
						_, _ = agStore.Calls().UpdateByID(r.Context(), call.ID, bson.M{"$set": bson.M{
							"status":    "PENDING",
							"updatedAt":  time.Now(),
						}})
					} else {
						if call.Status == "COMPLETED" {
							log.Printf("[outbound][status] call %s already completed successfully, skipping retry (reason=%s)", call.ID, retryReason)
						} else {
							log.Printf("[outbound][status] max attempts reached for call %s: attempts=%d/%d, reason=%s", call.ID, call.Attempts, maxAttempts, retryReason)
						}
					}
				}
			}

			// Return 200 OK for status callbacks (Twilio expects this)
			w.WriteHeader(http.StatusOK)
			return
		}

		// This is the initial call setup (not a status callback)
		// Find call by TwilioCallSid
		var call *Agent.Call
		err := agStore.Calls().FindOne(r.Context(), bson.M{"twilioCallSid": callSid}).Decode(&call)
		if err != nil {
			call = nil
		}
		if call == nil {
			// Fallback: create placeholder
			call = &Agent.Call{
				AgentID:       "",
				Direction:     "OUT",
				From:          from,
				To:            to,
				Status:        "IN_PROGRESS",
				TwilioCallSid: callSid,
			}
			call.ID = Agent.RandomID()
			agStore.Calls().InsertOne(r.Context(), call)
		}

		callID := call.ID

		_, _ = Agent.EnsureTranscript(r.Context(), agStore, callID)

		// Build stream websocket URL
		base := strings.TrimRight(config.GetTwilioWebhookBaseURL(), "/")
		wss := strings.Replace(base, "https://", "wss://", 1)
		wsURL := wss + "/ws/twilio"

		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
	<Response><Connect><Stream url="%s">
		<Parameter name="callSid" value="%s"/>
		<Parameter name="agentId" value="%s"/>
		<Parameter name="callId" value="%s"/>
	</Stream></Connect></Response>`, wsURL, callSid, call.AgentID, callID)
	})

	// --- /voice/tts ---
	mux.HandleFunc("/voice/tts", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		agentID := strings.TrimSpace(q.Get("agentId"))
		callID := strings.TrimSpace(q.Get("callId"))
		text := strings.TrimSpace(q.Get("text"))
		if agentID == "" {
			http.Error(w, "missing agentId", 400)
			return
		}
		agStore := Agent.NewStore(store.Database())
		agent, err := Agent.GetAgentByID(r.Context(), agStore, agentID)
		if err != nil {
			http.Error(w, "agent not found", 404)
			return
		}
		if text == "" {
			text = agent.Greeting
		}
		p := elevenlabs.NewProvider(config.GetElevenLabsAPIKey(), config.GetElevenLabsVoiceID(), elevenlabs.WithAgentConfig(agent.ElevenLabs))
		rc, ctype, err := p.SynthesizeStream(r.Context(), text, "")
		if err != nil {
			http.Error(w, fmt.Sprintf("tts error: %v", err), 502)
			return
		}
		defer rc.Close()
		if ctype == "" {
			ctype = "audio/mpeg"
		}
		w.Header().Set("Content-Type", ctype)
		if callID != "" {
			if tid, err := Agent.EnsureTranscript(r.Context(), agStore, callID); err == nil {
				_, _ = Agent.AppendTranscriptItem(r.Context(), agStore, &Agent.TranscriptItem{
					TranscriptID: tid,
					TsMs:         time.Now().UnixMilli(),
					Speaker:      Agent.SpeakerAgent,
					Text:         text,
					Final:        true,
					TurnType:     "TRANSCRIPT",
				})
			}
		}
		_, _ = io.Copy(w, rc)
	})

	mux.HandleFunc("/voice/llm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		client, err := openrouter.NewClientFromEnv()
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to create openrouter client: %v", err), 500)
			return
		}

		stream, err := client.ChatCompletionsStream(r.Context(), openrouter.ChatCompletionRequest{
			Model: defaultLLMModel(),
			Messages: []openrouter.Message{
				{Role: "system", Content: "You are a financial phone assistant."},
				{Role: "user", Content: req.Text},
			},
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to start llm stream: %v", err), 500)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)

		for token := range stream {
			fmt.Fprintf(w, "data: %s\n\n", token)
			flusher.Flush()
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
	})

	// --- LLM Health Check ---
	mux.HandleFunc("/healthz/llm", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		client, err := openrouter.NewClientFromEnv()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"ok":false,"err":%q}`, err.Error()), 503)
			return
		}
		resp, err := client.ChatCompletionsCreate(ctx, openrouter.ChatCompletionRequest{
			Model:    defaultLLMModel(),
			Messages: []openrouter.Message{{Role: "user", Content: "ping"}},
		})
		if err != nil || len(resp.Choices) == 0 {
			http.Error(w, fmt.Sprintf(`{"ok":false,"err":%q}`, fmt.Sprintf("%v", err)), 503)
			return
		}
		w.Header().Set("content-type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	// --- rpcz & healthz ---
	mux.HandleFunc("/rpcz", func(w http.ResponseWriter, r *http.Request) {
		rpcz.NewHandler(func() map[string]rpcz.MethodInfo {
			methods := srv.Methods()
			result := make(map[string]rpcz.MethodInfo)
			for name, info := range methods {
				result[name] = rpcz.MethodInfo{SampleParams: info.SampleParams, Documentation: info.Documentation}
			}
			return result
		}).ServeHTTP(w, r)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
		defer cancel()
		if err := mongoClient.Underlying().Ping(ctx, nil); err != nil {
			http.Error(w, "unhealthy: mongo", 503)
			return
		}
		w.Write([]byte("ok"))
	})

	// --- Startup Self-Check ---
	go func() {
		log.Println("[startup] running connectivity self-checks...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client, err := openrouter.NewClientFromEnv()
		if err != nil {
			log.Printf("[check][llm] ❌ %v", err)
		} else {
			resp, err := client.ChatCompletionsCreate(ctx, openrouter.ChatCompletionRequest{
				Model:    defaultLLMModel(),
				Messages: []openrouter.Message{{Role: "user", Content: "ping"}},
			})
			if err != nil || len(resp.Choices) == 0 {
				log.Printf("[check][llm] ❌ %v", err)
			} else {
				log.Println("[check][llm] ✅ ok")
			}
		}

		key := os.Getenv("DEEPGRAM_API_KEY")
		if key == "" {
			log.Println("[check][deepgram] ❌ missing DEEPGRAM_API_KEY")
		} else if _, err := deepgram.NewManager(key); err != nil {
			log.Printf("[check][deepgram] ❌ %v", err)
		} else {
			log.Println("[check][deepgram] ✅ ok")
		}

		p := elevenlabs.NewProvider(
			os.Getenv("ELEVENLABS_API_KEY"),
			os.Getenv("ELEVENLABS_DEFAULT_VOICE_ID"),
			elevenlabs.WithOutputFormat("ulaw_8000"),
		)
		rc, _, err := p.SynthesizeStream(ctx, "hello world", "")
		if err != nil {
			log.Printf("[check][elevenlabs] ❌ %v", err)
		} else {
			rc.Close()
			log.Println("[check][elevenlabs] ✅ ok")
		}
	}()

	// --- Run Server ---
	port := os.Getenv("PORT")
	if port == "" {
		port = "27284"
	}

	addr := ":" + port

	// Wrap mux with CORS middleware to allow frontend access
	corsHandler := corsMiddleware(mux)

	server := &http.Server{
		Addr:              addr,
		Handler:           corsHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	// Cancel server context to stop background workers (outbound queue, etc.)
	log.Println("shutting down server...")
	serverCancel()

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
	log.Println("server stopped")
}

// --- Helper functions for LLM ---
func defaultLLMModel() string {
	if m := os.Getenv("LLM_MODEL"); m != "" {
		return m
	}
	return "google/gemini-2.5-flash"
}

func generateChatReply(ctx context.Context, client *openrouter.Client, memory []models.AiChatMessage, text string) (string, error) {
	msgs := []openrouter.Message{{Role: "system", Content: "You are a friendly AI phone assistant. Keep responses short and natural."}}
	for _, m := range memory {
		role := "user"
		if m.Role == models.AiMessageRoleAI {
			role = "assistant"
		}
		if m.Content.Text != nil && m.Content.Text.Text != "" {
			msgs = append(msgs, openrouter.Message{Role: role, Content: m.Content.Text.Text})
		}
	}
	msgs = append(msgs, openrouter.Message{Role: "user", Content: text})

	stream, err := client.ChatCompletionsStream(ctx, openrouter.ChatCompletionRequest{
		Model:       defaultLLMModel(),
		Messages:    msgs,
		Temperature: 0.7,
	})
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for token := range stream {
		sb.WriteString(token)
	}
	return strings.TrimSpace(sb.String()), nil
}

func generateSummary(ctx context.Context, client *openrouter.Client, memory []models.AiChatMessage) (string, error) {
	var sb strings.Builder
	for i, m := range memory {
		role := "User"
		if m.Role == models.AiMessageRoleAI {
			role = "Agent"
		}
		if m.Content.Text != nil {
			sb.WriteString(fmt.Sprintf("[%d] %s: %s\n", i+1, role, m.Content.Text.Text))
		}
	}
	msgs := []openrouter.Message{
		{Role: "system", Content: "Summarize the following phone conversation in JSON with mainTopics, keyDecisions, followUpItems, fullSummary."},
		{Role: "user", Content: sb.String()},
	}
	resp, err := client.ChatCompletionsCreate(ctx, openrouter.ChatCompletionRequest{
		Model:       defaultLLMModel(),
		Messages:    msgs,
		Temperature: 0.3,
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no summary")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}
