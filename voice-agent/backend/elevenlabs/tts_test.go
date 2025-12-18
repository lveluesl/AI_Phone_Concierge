package elevenlabs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	models "sf1/voice-agent/backend/models"
)

func newTestClient(baseURL string) *Client {
	hc := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{Proxy: nil},
	}
	return NewClient("k", WithBaseURL(baseURL+"/v1"), WithHTTPClient(hc))
}

// --- Client Unit Tests ---

func TestTextToSpeech_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method: %s", r.Method)
		}
		if r.URL.Path != "/v1/text-to-speech/voice123" {
			t.Fatalf("path: %s", r.URL.Path)
		}
		if r.Header.Get("xi-api-key") != "k" {
			t.Fatalf("missing api key")
		}
		var body map[string]any
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &body); err != nil {
			t.Fatalf("bad json: %v", err)
		}
		if body["text"] != "hello" {
			t.Fatalf("text: %v", body["text"])
		}
		w.WriteHeader(200)
		w.Write([]byte("AUDIO"))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	got, err := c.TextToSpeech(context.Background(), "voice123", TextToSpeechRequest{Text: "hello"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if string(got) != "AUDIO" {
		t.Fatalf("got: %s", string(got))
	}
}

func TestTextToSpeech_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", 400)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.TextToSpeech(context.Background(), "v", TextToSpeechRequest{Text: "x"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestTextToSpeech_Stream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(200)
		w.Write([]byte("STREAM"))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	rc, ctype, err := c.TextToSpeechStream(context.Background(), "v", TextToSpeechRequest{Text: "x"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer rc.Close()

	if ctype != "audio/mpeg" {
		t.Fatalf("ctype: %s", ctype)
	}
	b, _ := io.ReadAll(rc)
	if string(b) != "STREAM" {
		t.Fatalf("got: %s", string(b))
	}
}

// --- Provider Unit Tests ---

func TestProvider_Synthesize(t *testing.T) {
	called := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/text-to-speech/v/stream" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(200)
		w.Write([]byte("A"))
		called <- struct{}{}
	}))
	defer srv.Close()

	hc := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{Proxy: nil}}
	p := &Provider{client: NewClient("k", WithBaseURL(srv.URL+"/v1"), WithHTTPClient(hc)), voiceID: "v"}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rc, ctype, err := p.SynthesizeStream(ctx, "hi", "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer rc.Close()

	if ctype != "audio/mpeg" {
		t.Fatalf("ctype: %s", ctype)
	}
	b, _ := io.ReadAll(rc)
	if len(b) == 0 {
		t.Fatalf("empty audio")
	}

	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatalf("handler not called")
	}
}

func TestProvider_AgentConfigMapping(t *testing.T) {
	apiKey := "agent-key"
	stability := 0.7
	similarity := 0.8
	style := 0.3
	speed := 1.1
	useBoost := true

	cfg := &models.AgentElevenLabsTTS{
		APIKey:       &apiKey,
		VoiceID:      "voice-abc",
		ModelID:      "eleven_multilingual_v2",
		OutputFormat: "ulaw_8000",
		VoiceSettings: &models.AgentElevenLabsVoiceSettings{
			Stability:       &stability,
			SimilarityBoost: &similarity,
			Style:           &style,
			Speed:           &speed,
			UseSpeakerBoost: &useBoost,
		},
	}

	var capturedPath, capturedQuery, capturedAPIKey string
	var capturedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		capturedAPIKey = r.Header.Get("xi-api-key")
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &capturedBody)
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	defer srv.Close()

	hc := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}}
	p := &Provider{client: NewClient("platform-key", WithBaseURL(srv.URL+"/v1"), WithHTTPClient(hc)), voiceID: "fallback-voice"}
	p.agentCfg = cfg

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rc, _, err := p.SynthesizeStream(ctx, "hello", "")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	rc.Close()

	if capturedAPIKey != apiKey {
		t.Fatalf("expected BYOK header, got: %s", capturedAPIKey)
	}
	if capturedPath != "/v1/text-to-speech/voice-abc/stream" {
		t.Fatalf("path: %s", capturedPath)
	}
	if !strings.Contains(capturedQuery, "output_format=ulaw_8000") {
		t.Fatalf("query: %s", capturedQuery)
	}
	if capturedBody["text"] != "hello" {
		t.Fatalf("text: %v", capturedBody["text"])
	}
	if capturedBody["model_id"] != "eleven_multilingual_v2" {
		t.Fatalf("model_id: %v", capturedBody["model_id"])
	}

	vs, ok := capturedBody["voice_settings"].(map[string]any)
	if !ok {
		t.Fatalf("missing voice_settings")
	}
	if vs["stability"] != stability {
		t.Fatalf("stability: %v", vs["stability"])
	}
	if vs["similarity_boost"] != similarity {
		t.Fatalf("similarity_boost: %v", vs["similarity_boost"])
	}
	if vs["style"] != style {
		t.Fatalf("style: %v", vs["style"])
	}
	if vs["speed"] != speed {
		t.Fatalf("speed: %v", vs["speed"])
	}
	if vs["use_speaker_boost"] != useBoost {
		t.Fatalf("use_speaker_boost: %v", vs["use_speaker_boost"])
	}
}

// --- Optional Integration Test ---

func TestIntegration_ElevenLabs_Stream_SkipIfNoKey(t *testing.T) {
	if os.Getenv("ELEVENLABS_RUN_INTEGRATION") != "true" {
		t.Skip("integration disabled; set ELEVENLABS_RUN_INTEGRATION=true to enable")
	}
	key := os.Getenv("ELEVENLABS_API_KEY")
	if key == "" || key == "your_key" || key == "test" {
		t.Skip("ELEVENLABS_API_KEY not set or placeholder; skipping integration test")
	}
	voiceID := os.Getenv("ELEVENLABS_VOICE_ID")
	if voiceID == "" || voiceID == "your_voice_id" {
		t.Skip("ELEVENLABS_VOICE_ID not set or placeholder; skipping integration test")
	}

	c := NewClient(key)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rc, ctype, err := c.TextToSpeechStream(ctx, voiceID, TextToSpeechRequest{Text: "Hello from CI", ModelID: "eleven_multilingual_v2"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer rc.Close()

	if ctype == "" {
		t.Fatalf("missing content-type")
	}
	b, _ := io.ReadAll(rc)
	if len(b) == 0 {
		t.Fatalf("empty audio")
	}
}
