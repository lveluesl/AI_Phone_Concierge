package twilio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"sf1/voice-agent/backend/elevenlabs"
	Agent "sf1/voice-agent/backend/models"
	"sf1/voice-agent/backend/sessions"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  64 << 10,
	WriteBufferSize: 64 << 10,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type msg struct {
	Event     string `json:"event"`
	StreamSid string `json:"streamSid,omitempty"`
	Media     *struct {
		Payload string `json:"payload"`
	} `json:"media,omitempty"`
	Start *struct {
		StreamSid   string `json:"streamSid"`
		MediaFormat struct {
			Encoding   string `json:"encoding"`
			SampleRate int    `json:"sampleRate"`
			Channels   int    `json:"channels"`
		} `json:"mediaFormat"`
		CustomParameters map[string]string `json:"customParameters"`
	} `json:"start,omitempty"`
}

func DownsamplePCM16_16k_to_8k(pcm16 []byte) []byte {
	// 16-bit little-endian mono. 16k -> 8k by dropping every other sample.
	if len(pcm16) < 2 {
		return nil
	}
	out := make([]byte, 0, len(pcm16)/2)
	for i := 0; i+3 < len(pcm16); i += 4 { // take one 16-bit sample, skip the next
		out = append(out, pcm16[i], pcm16[i+1])
	}
	return out
}

func PCM16ToULaw(pcmLE []byte) []byte {
	// pcmLE: 8kHz, 16-bit little-endian mono
	n := len(pcmLE) / 2
	out := make([]byte, n)
	for i, j := 0, 0; i+1 < len(pcmLE); i, j = i+2, j+1 {
		// little-endian -> int16
		s := int16(int(pcmLE[i]) | int(pcmLE[i+1])<<8)
		out[j] = linearToULaw(s)
	}
	return out
}

func linearToULaw(sample int16) byte {
	const (
		bias = 0x84
		clip = 32635
	)

	// Work in `int` for bit ops; track sign as byte
	s := int(sample)
	sign := 0
	if s < 0 {
		sign = 0x80
		s = -s
		if s < 0 { // handle -32768
			s = 32767
		}
	}
	if s > clip {
		s = clip
	}
	s += bias

	// Determine exponent (segment)
	var exp int
	switch {
	case s >= 0x4000:
		exp = 7
	case s >= 0x2000:
		exp = 6
	case s >= 0x1000:
		exp = 5
	case s >= 0x0800:
		exp = 4
	case s >= 0x0400:
		exp = 3
	case s >= 0x0200:
		exp = 2
	case s >= 0x0100:
		exp = 1
	default:
		exp = 0
	}

	mantissa := (s >> (exp + 3)) & 0x0F
	ulaw := byte(^uint8(sign | (exp << 4) | mantissa))
	return ulaw
}

// DefaultGreeting will be overridden from main.go via env
var DefaultGreeting = "Hi, this is Savi. How can I help you?"

// GlobalStore is set from main.go to allow DB access
var GlobalStore *Agent.Store

func WS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "upgrade failed", 500)
		return
	}
	defer conn.Close()

	playCtx, playCancel := context.WithCancel(context.Background())
	defer playCancel()

	transcriptCtx, transcriptCancel := context.WithCancel(context.Background())
	defer transcriptCancel()

	var callSid, streamSid, agentID, callID string
	var s *sessions.Session

	log.Println("[twilio][ws] WebSocket connection established")

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			log.Printf("[twilio][ws] connection closed: %v", err)
			if callSid != "" {
				if s := sessions.Get(callSid); s != nil {
					s.Close()
					sessions.Delete(callSid)
				}
			}
			return
		}

		var m msg
		if err := json.Unmarshal(data, &m); err != nil {
			log.Printf("[twilio][ws] bad JSON: %v", err)
			continue
		}

		switch m.Event {

		case "start":
			log.Printf("[twilio][ws] received START event raw=%s", string(data))
			streamSid = m.Start.StreamSid
			callSid = m.Start.CustomParameters["callSid"]
			agentID = m.Start.CustomParameters["agentId"]
			callID = m.Start.CustomParameters["callId"]

			log.Printf("[twilio][start] callSid=%s, streamSid=%s, agentId=%s, callId=%s, fmt=%s",
				callSid, streamSid, agentID, callID, m.Start.MediaFormat)

			s = sessions.Ensure(callSid)
			s.AttachTwilio(conn, streamSid)
			s.AttachCallID(callID)
			s.AttachAgentID(agentID)
			var isOutbound = false

			if GlobalStore != nil && agentID != "" {
				agStore := GlobalStore

				call, _ := Agent.GetCallByID(playCtx, agStore, callID)

				isOutbound = call != nil && call.Direction == "OUT"

				if isOutbound {
					s.Direction = "OUT"
					s.Instructions = call.Instructions
				}

				if err := s.EnsureDeepgram(); err != nil {
					log.Printf("[twilio][deepgram] open error: %v", err)
				} else {
					log.Println("[twilio][deepgram] ✅ connected")
				}

				go func(transcriptCtx context.Context) {
					for {
						if s.DG == nil {
							time.Sleep(100 * time.Millisecond)
							continue
						}
						tr, err := s.DG.ReadTranscript()
						if err != nil {
							log.Printf("[deepgram][transcript] closed: %v", err)
							return
						}
						select {
						case <-transcriptCtx.Done():
							log.Printf("[deepgram][transcript] stopped for callSid=%s", callSid)
							return
						default:
							s.OnSttTranscript(transcriptCtx, tr)
						}
					}
				}(transcriptCtx)
			}
			if s.Direction != "OUT" {
				s.Direction = "IN"
			}
			s.InitializePrompt()
			playGreeting(playCtx, conn, streamSid, agentID, callID, isOutbound)
			time.Sleep(500 * time.Millisecond)
			go s.GenerateOutboundOpening(playCtx)

		case "media":
			if callSid == "" || m.Media == nil {
				continue
			}
			if s := sessions.Get(callSid); s != nil {
				s.OnCallerMediaFrame(m.Media.Payload)
			}

		case "stop":
			log.Printf("[twilio][stop] stream=%s callSid=%s", streamSid, callSid)
			NotifyCallEnded()

			next := DequeueInbound()
			if next != "" {
				log.Printf("[queue] next call ready: %s", next)
				// Twilio will immediately re-request inbound webhook (because redirect in queue is looping)
			}

			// Update call status to COMPLETED
			if GlobalStore != nil && callID != "" {
				ctx := context.Background()
				agStore := GlobalStore
				endTime := time.Now()
				if call, err := Agent.GetCallByID(ctx, agStore, callID); err == nil {
					var duration int
					if call.CreatedAt.IsZero() {
						duration = 0
					} else {
						duration = int(endTime.Sub(call.CreatedAt).Seconds())
					}
					_ = Agent.UpdateCallStatus(ctx, agStore, callID, "COMPLETED", nil, &endTime, &duration)
					log.Printf("[twilio][stop] ✅ updated call %s to COMPLETED (duration: %ds)", callID, duration)
				}
			}

			port := os.Getenv("PORT")
			if port == "" {
				port = "27284"
			}
			rpcURL := fmt.Sprintf("http://localhost:%s", port)
			log.Printf("[twilio][stop] starting postprocess for callID=%s", callID)
			go s.RunPostprocess(callID, rpcURL)

			playCancel()
			transcriptCancel()
			if callSid != "" {
				if s := sessions.Get(callSid); s != nil {
					s.Close()
					sessions.Delete(callSid)
				}
			}
			return
		}
	}
}

func playGreeting(ctx context.Context, conn *websocket.Conn, streamSid, agentID string, callID string, isOutbound bool) {
	log.Printf("[twilio][greeting] preparing greeting for agent=%s", agentID)

	var greeting string
	var agentCfg *Agent.AgentElevenLabsTTS
	if GlobalStore != nil && agentID != "" {
		agStore := GlobalStore
		if agent, err := Agent.GetAgentByID(ctx, agStore, agentID); err == nil {
			// Only use agent if it's ACTIVE
			if agent.Status == "ACTIVE" {
				if agent.Greeting != "" {
					greeting = agent.Greeting
					log.Printf("[twilio][greeting] loaded from DB: %q", greeting)
				} else {
					log.Printf("[twilio][greeting] agent.Greeting empty, using default")
				}
				if agent.ElevenLabs != nil {
					agentCfg = agent.ElevenLabs
					log.Printf("[twilio][greeting] using agent voice config: voiceId=%s", agentCfg.VoiceID)
				}
			} else {
				log.Printf("[twilio][greeting] agent %s is not ACTIVE (status: %s), using default greeting", agentID, agent.Status)
				// Fallback: find most recent ACTIVE agent
				var activeAgents []Agent.Agent
				cur, err := agStore.Agents().Find(ctx, bson.M{"status": "ACTIVE"})
				if err == nil {
					for cur.Next(ctx) {
						var a Agent.Agent
						if err := cur.Decode(&a); err == nil {
							activeAgents = append(activeAgents, a)
						}
					}
					cur.Close(ctx)

					// Find most recent active agent
					if len(activeAgents) > 0 {
						mostRecent := activeAgents[0]
						for _, a := range activeAgents {
							if a.CreatedAt.After(mostRecent.CreatedAt) {
								mostRecent = a
							}
						}
						if mostRecent.Greeting != "" {
							greeting = mostRecent.Greeting
							log.Printf("[twilio][greeting] using most recent ACTIVE agent greeting: %q", greeting)
						}
						if mostRecent.ElevenLabs != nil {
							agentCfg = mostRecent.ElevenLabs
							log.Printf("[twilio][greeting] using most recent ACTIVE agent voice config: voiceId=%s", agentCfg.VoiceID)
						}
					}
				}
			}
			// ----- determine greeting -----
			if isOutbound {
				greeting = fmt.Sprintf(
					"Hi, this is the financial assistant calling on behalf of %s",
					agent.Name,
				)
			}

		} else if err != nil {
			log.Printf("[twilio][greeting] DB lookup error: %v", err)
		}
	} else {
		log.Printf("[twilio][greeting] no GlobalStore or agentId, using default")
	}
	log.Printf("[twilio][greeting] final text = %q", greeting)

	p := elevenlabs.NewProvider(
		os.Getenv("ELEVENLABS_API_KEY"),
		os.Getenv("ELEVENLABS_DEFAULT_VOICE_ID"),
		elevenlabs.WithOutputFormat("ulaw_8000"),
		elevenlabs.WithAgentConfig(agentCfg),
	)
	log.Println("[twilio][greeting] 🔈 requesting ElevenLabs streaming synthesis...")

	rc, _, err := p.SynthesizeStream(ctx, greeting, "")
	if err != nil {
		log.Printf("[twilio][greeting] ❌ TTS failed: %v", err)
		return
	}
	defer rc.Close()

	log.Println("[twilio][greeting] ✅ ElevenLabs stream opened (begin real-time relay)")

	const frameBytes = 160
	buf := make([]byte, 4096)
	partial := make([]byte, 0, frameBytes)
	frameCount := 0
	total := 0

	sendFrame := func(frame []byte) error {
		payload := base64.StdEncoding.EncodeToString(frame)
		msg := map[string]any{
			"event":     "media",
			"streamSid": streamSid,
			"media":     map[string]string{"payload": payload},
		}
		b, _ := json.Marshal(msg)
		return conn.WriteMessage(websocket.TextMessage, b)
	}

	for {
		n, err := rc.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			total += n
			partial = append(partial, chunk...)

			for len(partial) >= frameBytes {
				frame := partial[:frameBytes]
				partial = partial[frameBytes:]
				if err := sendFrame(frame); err != nil {
					log.Printf("[twilio][greeting] write error: %v", err)
					return
				}
				frameCount++
				if frameCount%50 == 0 {
					log.Printf("[twilio][greeting] ▶ sent %d frames (%.2fs)", frameCount, float64(frameCount)*0.02)
				}
			}
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("[twilio][greeting] read error: %v", err)
			break
		}

		select {
		case <-ctx.Done():
			log.Println("[twilio][greeting] context cancelled, stop playback")
			return
		default:
		}
	}

	if len(partial) > 0 {
		if err := sendFrame(partial); err != nil {
			log.Printf("[twilio][greeting] write error: %v", err)
			return
		}
		frameCount++
	}

	log.Printf("[twilio][greeting] ✅ playback complete (total frames=%d, total bytes=%d, duration≈%.2fs)",
		frameCount, total, float64(frameCount)*0.02)
}
