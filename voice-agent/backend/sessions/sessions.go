package sessions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"sf1/voice-agent/backend/deepgram"
	"sf1/voice-agent/backend/elevenlabs"
	Agent "sf1/voice-agent/backend/models"

	"github.com/gorilla/websocket"
)

type AgentMessage struct {
	Role    string
	Content string
}

type Session struct {
	CallSid   string
	CallID    string
	AgentID   string
	TwilioWS  *websocket.Conn
	StreamSid string
	DG        *deepgram.Conn

	mu            sync.Mutex
	state         string
	cancelAgentCh chan struct{}
	lastReply     time.Time

	ttsLock       sync.Mutex
	agentSpeaking bool
	agentLock     sync.Mutex

	closed         bool
	latestUserText string
	Direction      string
	Instructions   string

	Memory []AgentMessage
}

var (
	mu        sync.Mutex
	all       = map[string]*Session{}
	dgManager *deepgram.Manager

	// GlobalStore is set from twilio package to allow DB access
	GlobalStore *Agent.Store
)

const transcriptWriteTimeout = 5 * time.Second

func appendTranscript(callSid, callID string, speaker Agent.SpeakerType, text string, final bool) {
	if callID == "" {
		log.Printf("[transcript] warning: missing callID for %s", callSid)
		return
	}
	if GlobalStore == nil {
		log.Printf("[transcript] warning: GlobalStore not initialized for %s", callSid)
		return
	}
	dbCtx, cancel := context.WithTimeout(context.Background(), transcriptWriteTimeout)
	defer cancel()
	if _, err := Agent.AppendTranscriptItem(dbCtx, GlobalStore, &Agent.TranscriptItem{
		CallID:  callID,
		Speaker: speaker,
		Text:    text,
		Final:   final,
	}); err != nil {
		log.Printf("[transcript] failed to append %s turn for %s: %v", speaker, callSid, err)
	}
}

// ========== Session Lifecycle ==========
func ensureDGManager() (*deepgram.Manager, error) {
	if dgManager != nil {
		return dgManager, nil
	}
	key := os.Getenv("DEEPGRAM_API_KEY")
	if key == "" {
		return nil, io.EOF
	}
	mgr, err := deepgram.NewManager(key)
	if err != nil {
		return nil, err
	}
	dgManager = mgr
	return mgr, nil
}

func Ensure(callSid string) *Session {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := all[callSid]; ok {
		return s
	}
	s := &Session{CallSid: callSid, state: "idle"}
	all[callSid] = s
	return s
}

func Get(callSid string) *Session {
	mu.Lock()
	defer mu.Unlock()
	return all[callSid]
}

func Delete(callSid string) {
	mu.Lock()
	delete(all, callSid)
	mu.Unlock()
}

func (s *Session) isActive() bool {
	s.mu.Lock()
	active := !s.closed && s.TwilioWS != nil && s.StreamSid != ""
	s.mu.Unlock()
	return active
}

func (s *Session) AttachTwilio(conn *websocket.Conn, streamSid string) {
	s.mu.Lock()
	s.TwilioWS = conn
	s.StreamSid = streamSid
	s.mu.Unlock()
}

func (s *Session) AttachCallID(callID string) {
	s.mu.Lock()
	s.CallID = callID
	s.mu.Unlock()
}

func (s *Session) AttachAgentID(agentID string) {
	s.mu.Lock()
	s.AgentID = agentID
	s.mu.Unlock()
}

func (s *Session) EnsureDeepgram() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.DG != nil {
		return nil
	}
	mgr, err := ensureDGManager()
	if err != nil {
		return err
	}
	dg, err := mgr.Ensure(s.CallSid)
	if err != nil {
		return err
	}
	s.DG = dg
	return nil
}

func (s *Session) Close() {
	s.mu.Lock()
	if s.cancelAgentCh != nil {
		close(s.cancelAgentCh)
		s.cancelAgentCh = nil
	}
	s.closed = true
	s.closed = true
	if s.DG != nil {
		_ = s.DG.Close()
		s.DG = nil
	}
	if s.TwilioWS != nil {
		_ = s.TwilioWS.Close()
		s.TwilioWS = nil
	}
	s.state = "closing"
	s.mu.Unlock()

	if dgManager != nil {
		dgManager.Close(s.CallSid)
	}
}

// ========== Streaming Voice Pipeline ==========

// from Twilio → Deepgram
func (s *Session) OnCallerMediaFrame(b64Payload string) {
	if err := s.EnsureDeepgram(); err != nil {
		log.Printf("[Deepgram] ensure failed: %v", err)
		return
	}
	if s.DG == nil {
		return
	}
	if err := s.DG.SendMuLawBase64(b64Payload); err != nil {
		log.Printf("[Deepgram] send frame error: %v", err)
	}
}

// from Deepgram → LLM
func (s *Session) OnSttTranscript(ctx context.Context, tr *deepgram.Transcript) {
	if tr == nil || len(tr.Channel.Alternatives) == 0 {
		return
	}
	text := strings.TrimSpace(tr.Channel.Alternatives[0].Transcript)
	if text == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = text

	if s.cancelAgentCh != nil {
		close(s.cancelAgentCh)
		s.cancelAgentCh = nil
	}

	ch := make(chan struct{})
	s.cancelAgentCh = ch

	go func(latestText string, done <-chan struct{}) {
		select {
		case <-done:
			return
		case <-time.After(2 * time.Second):
		}
		if !s.isActive() {
			return
		}

		log.Printf("[session][%s] user done speaking: %q", s.CallSid, latestText)
		go func(callSid, callID, text string) {
			if callID == "" {
				log.Printf("[transcript] warning: missing callID for %s", callSid)
				return
			}
			_, err := Agent.AppendTranscriptItem(ctx, GlobalStore, &Agent.TranscriptItem{
				CallID:  callID,
				Speaker: Agent.SpeakerCaller,
				Text:    text,
				Final:   false,
			})
			if err != nil {
				log.Printf("[transcript] failed to append caller transcript: %v", err)
			}
		}(s.CallSid, s.CallID, latestText)
		go s.replyTurn(ctx, latestText)
	}(text, ch)

}
func (s *Session) InitializePrompt() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Avoid duplicate initialization
	if len(s.Memory) > 0 && s.Memory[0].Role == "system" {
		return
	}

	// Build base system prompt — inbound/outbound version
	now := time.Now()
	utcMinus5 := now.UTC().Add(-5 * time.Hour)
	base := fmt.Sprintf(
		"You are a concise, friendly financial assistant speaking clearly to callers.\n\n"+
			"Today is %s, %s. Current time is %s (UTC-5).\n"+
			"Please reference this UTC-5 time when scheduling or discussing deadlines.\n\n"+
			"Guidelines:\n"+
			"- Always verify and clarify information.\n"+
			"- Never accept invalid dates.\n"+
			"- If caller gives something unclear, ask politely.",
		now.Format("January 2, 2006"),
		now.Format("Monday"),
		utcMinus5.Format("3:04 PM"),
	)

	// Mark inbound/outbound
	if s.Direction == "OUT" {
		base += "\n\nThis is an outbound call. Follow the user's instructions to drive the conversation proactively."
		// Include specific instructions if provided
		if s.Instructions != "" {
			base += fmt.Sprintf("\n\nYour specific instructions for this call are:\n\"%s\"\n\nKeep these instructions in mind throughout the conversation and work towards accomplishing them.", s.Instructions)
		}
	} else {
		base += "\n\nThis is an inbound call. Let the caller speak first unless it's a greeting."
	}

	// Inject into memory ONCE
	s.Memory = append(s.Memory, AgentMessage{
		Role:    "system",
		Content: base,
	})
}

func (s *Session) GenerateOutboundOpening(ctx context.Context) {
	s.mu.Lock()
	instruction := s.Instructions
	s.mu.Unlock()

	if instruction == "" {
		log.Printf("[outbound] no instruction, skip opening")
		return
	}

	// ---- 1) Build LLM-specific prompt (Note: This is different from replyTurn logic) ----
	now := time.Now()
	systemPrompt := fmt.Sprintf(
		"You are a concise and friendly financial assistant.\n"+
			"Today is %s (%s), current time is %s.\n"+
			"You are making an outbound phone call.\n"+
			"Your task is to generate ONLY the first sentence you will say to the callee.\n"+
			"It must be natural, very short, and based on the caller's instruction.\n"+
			"Do NOT ask questions unless the instruction explicitly requires it.\n"+
			"Do NOT mention you received instructions.\n"+
			"Do NOT add disclaimers.\n"+
			"Speak as if you are already connected and ready.\n",
		now.Format("January 2, 2006"),
		now.Format("Monday"),
		now.Format("3:04 PM MST"),
	)

	// The instruction given to the AI: we tell the LLM to use this to write the opening sentence
	userPrompt := fmt.Sprintf("The user's instruction is:\n\"%s\"\n\nGenerate the first sentence you will speak to the callee.", instruction)

	req := map[string]any{
		"model":       defaultLLMModel(),
		"temperature": 0.6,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "system", "content": userPrompt},
		},
	}

	apiKey := strings.TrimSpace(os.Getenv("OPEN_ROUTER_API_KEY"))
	baseURL := strings.TrimSpace(os.Getenv("OPEN_ROUTER_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://openrouter.ai/api/v1"
	}

	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		log.Printf("[outbound] LLM request error: %v", err)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		log.Printf("[outbound] LLM error: %v", err)
		return
	}
	defer resp.Body.Close()

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		log.Printf("[outbound] decode error: %v", err)
		return
	}
	if len(out.Choices) == 0 {
		log.Printf("[outbound] LLM returned empty choices")
		return
	}

	opening := strings.TrimSpace(out.Choices[0].Message.Content)
	// Avoid multiple sentences, keep only the first one
	if idx := strings.Index(opening, "."); idx > 0 {
		opening = opening[:idx+1]
	}

	log.Printf("[outbound] generated opening: %q", opening)

	// write opening to memory
	s.mu.Lock()
	s.Memory = append(s.Memory, AgentMessage{
		Role:    "user",
		Content: fmt.Sprintf("The user's instruction is: %s", instruction),
	})
	s.Memory = append(s.Memory, AgentMessage{Role: "assistant", Content: opening})
	if len(s.Memory) > 100 {
		s.Memory = s.Memory[len(s.Memory)-100:]
	}
	s.mu.Unlock()

	go s.playSegment(ctx, opening)
}

// ========== Core: OpenRouter (stream) → ElevenLabs → Twilio ==========

func (s *Session) replyTurn(ctx context.Context, userText string) {
	// Skip if userText is empty or just whitespace
	userText = strings.TrimSpace(userText)
	if userText == "" {
		log.Printf("[replyTurn] skipping empty userText for call %s", s.CallSid)
		return
	}

	s.mu.Lock()
	s.Memory = append(s.Memory, AgentMessage{Role: "caller", Content: userText})
	if len(s.Memory) > 100 {
		s.Memory = s.Memory[len(s.Memory)-100:]
	}
	s.mu.Unlock()

	if !s.isActive() {
		log.Printf("[replyTurn] session inactive; skip LLM for %s", s.CallSid)
		return
	}

	s.mu.Lock()
	if userText == s.latestUserText && time.Since(s.lastReply) < 2*time.Second {
		s.mu.Unlock()
		log.Printf("[replyTurn] duplicate suppressed (same text, close in time window)")
		return
	}
	s.latestUserText = userText
	s.lastReply = time.Now()
	s.mu.Unlock()

	s.agentLock.Lock()
	s.agentSpeaking = true
	s.agentLock.Unlock()

	defer func() {
		s.agentLock.Lock()
		s.agentSpeaking = false
		s.agentLock.Unlock()
	}()

	log.Printf("[session][%s] caller: %s", s.CallSid, userText)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	apiKey := strings.TrimSpace(os.Getenv("OPEN_ROUTER_API_KEY"))
	if apiKey == "" {
		log.Printf("[OpenRouter] missing OPEN_ROUTER_API_KEY")
		return
	}
	baseURL := strings.TrimSpace(os.Getenv("OPEN_ROUTER_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://openrouter.ai/api/v1"
	}

	s.mu.Lock()
	messages := []map[string]string{}
	for _, m := range s.Memory {
		// Skip messages with empty content
		if m.Content == "" {
			log.Printf("[OpenRouter] skipping message with empty content (role=%s)", m.Role)
			continue
		}

		// Map roles to OpenRouter-compatible roles
		role := m.Role
		if role == "caller" {
			role = "user"
		} else if role == "agent" || role == "assistant" {
			role = "assistant"
		} else if role != "system" && role != "user" && role != "assistant" {
			log.Printf("[OpenRouter] warning: unknown role %q, defaulting to 'user'", role)
			role = "user"
		}

		messages = append(messages, map[string]string{
			"role":    role,
			"content": m.Content,
		})
	}
	s.mu.Unlock()

	// Validate we have at least one message
	if len(messages) == 0 {
		log.Printf("[OpenRouter] ❌ no valid messages to send (all messages had empty content or invalid roles)")
		return
	}

	log.Printf("[OpenRouter] building prompt with %d messages", len(messages))

	// Debug: log first and last message structure
	if len(messages) > 0 {
		firstMsg, _ := json.Marshal(messages[0])
		lastMsg, _ := json.Marshal(messages[len(messages)-1])
		log.Printf("[OpenRouter][debug] first message: %s", string(firstMsg))
		log.Printf("[OpenRouter][debug] last message: %s", string(lastMsg))
	}

	reqBody := map[string]any{
		"model":       defaultLLMModel(),
		"messages":    messages,
		"temperature": 0.7,
		"stream":      true,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("[OpenRouter] ❌ failed to marshal request body: %v", err)
		return
	}
	log.Printf("[OpenRouter][debug] request body size: %d bytes", len(body))
	url := strings.TrimRight(baseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		log.Printf("[OpenRouter] request build error: %v", err)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	client := &http.Client{Timeout: 0}
	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("[OpenRouter] stream connect error: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Printf("[OpenRouter][debug] status=%d", resp.StatusCode)
		b, _ := io.ReadAll(resp.Body)
		log.Printf("[OpenRouter][debug] raw body: %s", string(b))
		log.Printf("[OpenRouter] non-200: %s", string(b))
		return
	}

	reader := bufio.NewReader(resp.Body)
	var buf strings.Builder
	lastTokenTime := time.Now()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	timeout := 800 * time.Millisecond

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			line, err := reader.ReadString('\n')

			if err != nil {
				if err != io.EOF {
					log.Printf("[OpenRouter][stream read error]: %v", err)
				}
				return
			}

			line = strings.TrimSpace(line)
			if line == "" || !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var delta struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(data), &delta); err != nil {
				continue
			}

			if len(delta.Choices) > 0 {
				chunk := delta.Choices[0].Delta.Content
				if chunk != "" {
					buf.WriteString(chunk)
					lastTokenTime = time.Now()
				}
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case <-done:
			seg := strings.TrimSpace(buf.String())
			if seg != "" {
				s.mu.Lock()
				s.Memory = append(s.Memory, AgentMessage{Role: "assistant", Content: seg})
				s.mu.Unlock()
			} else {
				seg = "Okay, I'm here."
			}

			appendTranscript(s.CallSid, s.CallID, Agent.SpeakerAgent, seg, true)

			log.Printf("[OpenRouter] final segment (forced): %q", seg)
			go s.playSegment(ctx, seg)

			log.Printf("[OpenRouter] stream done for call %s", s.CallSid)
			return

		case <-ticker.C:
			if time.Since(lastTokenTime) > timeout && buf.Len() > 0 {
				seg := strings.TrimSpace(buf.String())
				if seg != "" {
					s.mu.Lock()
					s.Memory = append(s.Memory, AgentMessage{Role: "assistant", Content: seg})
					s.mu.Unlock()
				}
				if len(seg) > 2 {
					log.Printf("[OpenRouter] timeout segment: %q", seg)

					go func(callSid, callID, text string) {
						if callID == "" {
							log.Printf("[transcript] warning: missing callID for %s", callSid)
							return
						}
						_, err := Agent.AppendTranscriptItem(ctx, GlobalStore, &Agent.TranscriptItem{
							CallID:  callID,
							Speaker: Agent.SpeakerAgent,
							Text:    text,
							Final:   true,
						})
						if err != nil {
							log.Printf("[transcript] failed to append agent transcript: %v", err)
						}
					}(s.CallSid, s.CallID, seg)

					go s.playSegment(ctx, seg)
					buf.Reset()
				}
				lastTokenTime = time.Now()
			}
		}
	}
}

func defaultLLMModel() string {
	if m := os.Getenv("LLM_MODEL"); m != "" {
		return m
	}
	return "google/gemini-2.5-flash"
}

// ========== Text-to-Speech (ElevenLabs) + Twilio Playback ==========
func (s *Session) playSegment(ctx context.Context, text string) {
	if text == "" {
		return
	}

	if !s.isActive() {
		log.Printf("[TTS] session inactive; skip")
		return
	}

	s.agentLock.Lock()
	s.agentSpeaking = true
	s.agentLock.Unlock()

	defer func() {
		s.agentLock.Lock()
		s.agentSpeaking = false
		s.agentLock.Unlock()
	}()

	s.ttsLock.Lock()
	defer s.ttsLock.Unlock()

	ttsCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Load agent's ElevenLabs config if available
	var agentCfg *Agent.AgentElevenLabsTTS
	if s.AgentID != "" && GlobalStore != nil {
		if agent, err := Agent.GetAgentByID(ctx, GlobalStore, s.AgentID); err == nil && agent.ElevenLabs != nil {
			agentCfg = agent.ElevenLabs
			log.Printf("[TTS] using agent %s voice config: voiceId=%s", s.AgentID, agentCfg.VoiceID)
		}
	}

	provider := elevenlabs.NewProvider(
		os.Getenv("ELEVENLABS_API_KEY"),
		os.Getenv("ELEVENLABS_DEFAULT_VOICE_ID"),
		elevenlabs.WithOutputFormat("ulaw_8000"),
		elevenlabs.WithAgentConfig(agentCfg),
	)

	log.Printf("[TTS] ▶ generating audio for: %q", text)
	rc, _, err := provider.SynthesizeStream(ttsCtx, text, "")
	if err != nil {
		log.Printf("[TTS] error: %v", err)
		return
	}
	defer rc.Close()

	raw, err := io.ReadAll(rc)
	if err != nil {
		log.Printf("[TTS] read error: %v", err)
		return
	}
	if len(raw) == 0 {
		log.Printf("[TTS] empty audio for text: %q", text)
		return
	}

	s.mu.Lock()
	if s.TwilioWS == nil || s.StreamSid == "" {
		s.mu.Unlock()
		log.Printf("[TTS] no active Twilio stream, skipping playback")
		return
	}
	ws := s.TwilioWS
	streamSid := s.StreamSid
	s.mu.Unlock()

	const frameBytes = 160
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	frameCount := 0
	start := time.Now()

	for off := 0; off+frameBytes <= len(raw); off += frameBytes {
		select {
		case <-ttsCtx.Done():
			log.Printf("[TTS] playback canceled: %v", ttsCtx.Err())
			return
		case <-ticker.C:
			frame := raw[off : off+frameBytes]
			payload := base64.StdEncoding.EncodeToString(frame)
			msg := map[string]any{
				"event":     "media",
				"streamSid": streamSid,
				"media":     map[string]string{"payload": payload},
			}
			b, _ := json.Marshal(msg)
			if err := ws.WriteMessage(websocket.TextMessage, b); err != nil {
				log.Printf("[TTS] websocket write error: %v", err)
				return
			}

			frameCount++
		}
	}

	duration := time.Since(start).Seconds()
	log.Printf("[TTS] ✅ segment played: %q (frames=%d, duration≈%.2fs)", text, frameCount, duration)
}

func (s *Session) RunPostprocess(callID, _ string) {
	if callID == "" {
		return
	}
	log.Printf("[postprocess] starting local postprocess for %s", callID)
	time.Sleep(2 * time.Second)

	ctx := context.Background()

	if err := Agent.EndCall(ctx, GlobalStore, callID); err != nil {
		log.Printf("[end_call] failed for %s: %v", callID, err)
	} else {
		log.Printf("[end_call] ✅ ok for %s", callID)
	}
	transcriptID, err := Agent.FinalizeTranscript(ctx, GlobalStore, callID)
	if err != nil {
		log.Printf("[finalize_transcript] failed for %s: %v", callID, err)
	} else {
		log.Printf("[finalize_transcript] ✅ ok for %s", transcriptID)
	}

	summaryID, err := Agent.SummarizeCall(ctx, GlobalStore, callID)
	if err != nil {
		log.Printf("[summarize_call] failed for %s: %v", callID, err)
	} else {
		log.Printf("[summarize_call] ✅ summary: %s", summaryID)
	}
}
