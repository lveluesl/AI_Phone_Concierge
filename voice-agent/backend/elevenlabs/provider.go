package elevenlabs

import (
    "context"
    "io"
    "time"

    Agent "sf1/voice-agent/backend/models"
)

// TTSProvider synthesizes speech from text and returns a streaming reader.
// The returned string is the content type of the audio (e.g., audio/mpeg, audio/wav).
type TTSProvider interface {
    SynthesizeStream(ctx context.Context, text string, voice string) (io.ReadCloser, string, error)
}

// Provider adapts Client as a TTSProvider.
type Provider struct {
    client       *Client
    voiceID      string
    modelID      string
    timeout      time.Duration
    outputFormat string
    agentCfg     *Agent.AgentElevenLabsTTS
}

type ProviderOption func(*Provider)

func WithModelID(m string) ProviderOption      { return func(p *Provider) { p.modelID = m } }
func WithTimeout(d time.Duration) ProviderOption     { return func(p *Provider) { p.timeout = d } }
func WithOutputFormat(f string) ProviderOption { return func(p *Provider) { p.outputFormat = f } }
func WithAgentConfig(cfg *Agent.AgentElevenLabsTTS) ProviderOption { return func(p *Provider) { p.agentCfg = cfg } }

// NewProvider returns a TTS provider backed by ElevenLabs REST API.
func NewProvider(apiKey, voiceID string, opts ...ProviderOption) TTSProvider {
    p := &Provider{
        client:  NewClient(apiKey),
        voiceID: voiceID,
        timeout: 30 * time.Second,
    }
    for _, o := range opts { o(p) }
    return p
}

func (p *Provider) SynthesizeStream(ctx context.Context, text string, voice string) (io.ReadCloser, string, error) {
    timeout := p.timeout
    if timeout <= 0 { timeout = 30 * time.Second }
    
    cctx, _ := context.WithTimeout(ctx, timeout)

    body := TextToSpeechRequest{
        Text:         text,
        ModelID:      "eleven_turbo_v2",
        OutputFormat: p.outputFormat,
    }

    if p.modelID != "" {
        body.ModelID = p.modelID
    }
    if cfg := p.agentCfg; cfg != nil {
        if cfg.OutputFormat != "" { body.OutputFormat = cfg.OutputFormat }
        if cfg.ModelID != "" { body.ModelID = cfg.ModelID }
        if cfg.VoiceSettings != nil {
            body.VoiceSettings = &VoiceSettings{
                Stability:       cfg.VoiceSettings.Stability,
                SimilarityBoost: cfg.VoiceSettings.SimilarityBoost,
                Style:           cfg.VoiceSettings.Style,
                Speed:           cfg.VoiceSettings.Speed,
                UseSpeakerBoost: cfg.VoiceSettings.UseSpeakerBoost,
            }
        }
        if cfg.VoiceID != "" { voice = cfg.VoiceID }
        if cfg.APIKey != nil && *cfg.APIKey != "" {
            p.client = NewClient(*cfg.APIKey, WithBaseURL(p.client.baseURL), WithHTTPClient(p.client.http))
        }
    }

    v := p.voiceID
    if voice != "" { v = voice }

    if body.ModelID == "" {
        body.ModelID = "eleven_turbo_v2"
    }
    if body.OutputFormat == "" {
    body.OutputFormat = "ulaw_8000"
}

    return p.client.TextToSpeechStream(cctx, v, body)
}
