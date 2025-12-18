package deepgram

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
    "encoding/base64"
)

// Conn wraps a WebSocket connection to Deepgram’s streaming API.
type Conn struct {
	WS *websocket.Conn
}

// Transcript represents the JSON response from Deepgram stream messages.
type Transcript struct {
	Type    string `json:"type"`
	Request struct {
		ID string `json:"id"`
	} `json:"request_id"`
	Channel struct {
		Alternatives []struct {
			Transcript string  `json:"transcript"`
			Confidence float64 `json:"confidence"`
		} `json:"alternatives"`
	} `json:"channel"`
}

// NewConn creates a streaming WebSocket connection to Deepgram.
func NewConn(ephemeralKey string) (*Conn, error) {
	url := "wss://api.deepgram.com/v1/listen?punctuate=true&smart_format=true&language=en&encoding=mulaw&sample_rate=8000"
	header := make(http.Header)
	header.Set("Authorization", "Token "+ephemeralKey)

	ws, _, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Deepgram WS: %w", err)
	}
	log.Println("[Deepgram] Connected to streaming API.")
	return &Conn{WS: ws}, nil
}

// SendAudioFrame sends a chunk of PCM/μ-law audio data to Deepgram.
func (c *Conn) SendAudioFrame(data []byte) error {
	if err := c.WS.WriteMessage(websocket.BinaryMessage, data); err != nil {
		return fmt.Errorf("failed to send audio frame: %w", err)
	}
	return nil
}

// ReadTranscript blocks until a message is received and decodes it.
func (c *Conn) ReadTranscript() (*Transcript, error) {
	_, msg, err := c.WS.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("failed to read message: %w", err)
	}

	var tr Transcript
	if err := json.Unmarshal(msg, &tr); err != nil {
		return nil, fmt.Errorf("invalid transcript JSON: %w", err)
	}

	if tr.Type == "transcript" && len(tr.Channel.Alternatives) > 0 {
		text := tr.Channel.Alternatives[0].Transcript
		if text != "" {
			log.Printf("[Deepgram] %s", text)
		}
	}

	return &tr, nil
}

// Close cleanly closes the connection.
func (c *Conn) Close() error {
	log.Println("[Deepgram] Closing WebSocket stream.")
	return c.WS.Close()
}


func (c *Conn) SendMuLawBase64(b64 string) error {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return fmt.Errorf("deepgram: invalid base64: %w", err)
	}
	return c.SendAudioFrame(data)
}
