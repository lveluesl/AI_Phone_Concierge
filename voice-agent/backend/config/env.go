package config

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
)

// Config holds runtime configuration for the voice agent server.
type Config struct {
	Port            string // HTTP server port, e.g. "8080"
	PublicBaseURL   string // Public HTTPS base URL for Twilio webhook callbacks
	TwilioAuthToken string // Twilio signature validation token
}

// Load reads environment variables into a Config struct.
func Load() Config {
	cfg := Config{
		Port:            GetenvDefault("PORT", "8080"),
		PublicBaseURL:   GetenvDefault("PUBLIC_BASE_URL", ""),
		TwilioAuthToken: GetenvDefault("TWILIO_AUTH_TOKEN", ""),
	}

	if cfg.PublicBaseURL == "" {
		log.Println("[config] Warning: PUBLIC_BASE_URL not set")
	}
	return cfg
}

// GetenvDefault returns value of env or fallback if not set.
func GetenvDefault(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

// ============================
// Deepgram Configuration
// ============================

// GetDeepgramAPIKey returns the Deepgram API key
func GetDeepgramAPIKey() string {
	return strings.TrimSpace(os.Getenv("DEEPGRAM_API_KEY"))
}

// GetDeepgramProjectID returns the Deepgram project ID
func GetDeepgramProjectID() string {
	return strings.TrimSpace(os.Getenv("DEEPGRAM_PROJECT_ID"))
}

// GetDeepgramAPIEndpoint returns the Deepgram API endpoint with fallback
func GetDeepgramAPIEndpoint() string {
	if v := strings.TrimSpace(os.Getenv("DEEPGRAM_API_ENDPOINT")); v != "" {
		return v
	}
	return "https://api.deepgram.com/v1"
}

// GetDeepgramWebSocketEndpoint returns the Deepgram WebSocket endpoint with fallback
func GetDeepgramWebSocketEndpoint() string {
	if v := strings.TrimSpace(os.Getenv("DEEPGRAM_WEBSOCKET_ENDPOINT")); v != "" {
		return v
	}
	return "wss://api.deepgram.com/v1/listen"
}

// ============================
// ElevenLabs Configuration
// ============================

// GetElevenLabsAPIKey returns the ElevenLabs API key
func GetElevenLabsAPIKey() string {
	return strings.TrimSpace(os.Getenv("ELEVENLABS_API_KEY"))
}

// GetElevenLabsVoiceID returns the default ElevenLabs voice ID
func GetElevenLabsVoiceID() string {
	return strings.TrimSpace(os.Getenv("ELEVENLABS_DEFAULT_VOICE_ID"))
}

// ============================
// Twilio Configuration
// ============================

// GetTwilioAccountSID returns the Twilio Account SID
func GetTwilioAccountSID() (string, error) {
	v := strings.TrimSpace(os.Getenv("TWILIO_ACCOUNT_SID"))
	if v == "" {
		return "", errors.New("missing TWILIO_ACCOUNT_SID environment variable")
	}
	return v, nil
}

// GetTwilioAuthToken returns the Twilio Auth Token
func GetTwilioAuthToken() (string, error) {
	v := strings.TrimSpace(os.Getenv("TWILIO_AUTH_TOKEN"))
	if v == "" {
		return "", errors.New("missing TWILIO_AUTH_TOKEN environment variable")
	}
	return v, nil
}

// GetTwilioWebhookBaseURL returns the base URL for Twilio webhooks
func GetTwilioWebhookBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("TWILIO_WEBHOOK_BASE_URL")); v != "" {
		return v
	}
	// Default fallback for local development
	return "http://localhost:8080"
}

// ============================
// Stripe Configuration
// ============================

// GetStripePublicKey returns the Stripe public key
func GetStripePublicKey() string {
	return strings.TrimSpace(os.Getenv("STRIPE_PUBLIC_KEY"))
}

// GetStripeSecretKey returns the Stripe secret key
func GetStripeSecretKey() (string, error) {
	v := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	if v == "" {
		return "", errors.New("missing STRIPE_SECRET_KEY environment variable")
	}
	return v, nil
}

// GetStripeWebhookSecret returns the Stripe webhook signing secret
func GetStripeWebhookSecret() string {
	return strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET"))
}

// ----- Voice Agent Plan -----

// GetStripeVoiceAgentPriceID returns the Stripe Price ID for voice agent plans (deprecated, use GetStripeVoiceAgentPriceIDByPlan)
func GetStripeVoiceAgentPriceID() (string, error) {
	v := strings.TrimSpace(os.Getenv("STRIPE_VOICE_AGENT_PRICE_ID"))
	if v == "" {
		return "", errors.New("missing STRIPE_VOICE_AGENT_PRICE_ID environment variable")
	}
	return v, nil
}

// GetStripeVoiceAgentPriceIDByPlan returns the Stripe Price ID for voice agent plans based on plan type
func GetStripeVoiceAgentPriceIDByPlan(planType string) (string, error) {
	var envKey string
	if planType == "annual" {
		envKey = "STRIPE_VOICE_AGENT_ANNUAL_PRICE_ID"
	} else {
		envKey = "STRIPE_VOICE_AGENT_MONTHLY_PRICE_ID"
	}

	priceID := strings.TrimSpace(os.Getenv(envKey))
	if priceID == "" {
		// Fallback to old STRIPE_VOICE_AGENT_PRICE_ID for backward compatibility
		if planType == "monthly" {
			priceID = strings.TrimSpace(os.Getenv("STRIPE_VOICE_AGENT_PRICE_ID"))
		}
		if priceID == "" {
			return "", fmt.Errorf("%s not configured", envKey)
		}
	}
	return priceID, nil
}

// ============================
// Mongo Configuration
// ============================

// GetMongoURI returns the MongoDB connection URI from environment variables
// Recognized keys: MONGODB_URI, MONGO_URI, MONGO_URL.
func GetMongoURI() (string, error) {
	keys := []string{"MONGODB_URI", "MONGO_URI", "MONGO_URL"}
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if err := validateMongoURI(v); err != nil {
				return "", err
			}
			return v, nil
		}
	}
	return "", errors.New("missing MongoDB URI: set MONGODB_URI (or MONGO_URI/MONGO_URL)")
}

func validateMongoURI(uri string) error {
	if strings.HasPrefix(uri, "mongodb://") || strings.HasPrefix(uri, "mongodb+srv://") {
		return nil
	}
	return fmt.Errorf("invalid MongoDB URI: must start with mongodb:// or mongodb+srv://")
}

// GetMongoDatabaseName determines the database name from the URI path first,
// then falls back to MONGODB_DB, and finally to "sf1" if neither is set.
func GetMongoDatabaseName(uri string) string {
	if name := parseDBNameFromURI(uri); name != "" {
		return name
	}
	if env := strings.TrimSpace(os.Getenv("MONGODB_DB")); env != "" {
		return env
	}
	return "sf1"
}

func parseDBNameFromURI(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return ""
	}
	path := strings.TrimPrefix(strings.TrimSpace(u.Path), "/")
	if path == "" {
		return ""
	}
	if idx := strings.IndexByte(path, '/'); idx >= 0 {
		return path[:idx]
	}
	return path
}

// GetStripeVoiceAgentSuccessURL returns the success URL for voice agent checkout
func GetStripeVoiceAgentSuccessURL() string {
	if v := strings.TrimSpace(os.Getenv("STRIPE_VOICE_AGENT_SUCCESS_URL")); v != "" {
		return v
	}
	return "http://localhost:3000/voice-agent/success"
}

// GetStripeVoiceAgentCancelURL returns the cancel URL for voice agent checkout
func GetStripeVoiceAgentCancelURL() string {
	if v := strings.TrimSpace(os.Getenv("STRIPE_VOICE_AGENT_CANCEL_URL")); v != "" {
		return v
	}
	return "http://localhost:3000/voice-agent/cancel"
}

// ----- Business Plan (PRO Subscription) -----

// GetStripeBusinessPriceID returns the Stripe Price ID for business subscriptions (deprecated, use GetStripeProPriceID)
func GetStripeBusinessPriceID() string {
	return strings.TrimSpace(os.Getenv("STRIPE_BUSINESS_PRICE_ID"))
}

// GetStripeProPriceID returns the Stripe Price ID for PRO subscription based on plan type
func GetStripeProPriceID(planType string) (string, error) {
	var envKey string
	if planType == "annual" {
		envKey = "STRIPE_PRO_ANNUAL_PRICE_ID"
	} else {
		envKey = "STRIPE_PRO_MONTHLY_PRICE_ID"
	}

	priceID := strings.TrimSpace(os.Getenv(envKey))
	if priceID == "" {
		// Fallback to old STRIPE_BUSINESS_PRICE_ID for backward compatibility
		if planType == "monthly" {
			priceID = strings.TrimSpace(os.Getenv("STRIPE_BUSINESS_PRICE_ID"))
		}
		if priceID == "" {
			return "", fmt.Errorf("%s not configured", envKey)
		}
	}
	return priceID, nil
}

// GetStripeBusinessSuccessURL returns the success URL for business checkout
func GetStripeBusinessSuccessURL() string {
	if v := strings.TrimSpace(os.Getenv("STRIPE_BUSINESS_SUCCESS_URL")); v != "" {
		return v
	}
	return "http://localhost:3000/business/success"
}

// GetStripeBusinessCancelURL returns the cancel URL for business checkout
func GetStripeBusinessCancelURL() string {
	if v := strings.TrimSpace(os.Getenv("STRIPE_BUSINESS_CANCEL_URL")); v != "" {
		return v
	}
	return "http://localhost:3000/business/cancel"
}
