package httpmw

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"sf1/voice-agent/backend/config"
)

// VerifyStripeWebhookSignature validates the Stripe-Signature header for webhook requests.
// See: https://stripe.com/docs/webhooks/signatures
func VerifyStripeWebhookSignature(r *http.Request, body []byte) error {
	webhookSecret := config.GetStripeWebhookSecret()
	if webhookSecret == "" {
		return fmt.Errorf("STRIPE_WEBHOOK_SECRET not configured")
	}

	sigHeader := r.Header.Get("Stripe-Signature")
	if sigHeader == "" {
		return fmt.Errorf("missing Stripe-Signature header")
	}

	// Parse signature header (format: "t=timestamp,v1=signature,v1=signature,...")
	// We need to extract the timestamp and signatures
	parts := strings.Split(sigHeader, ",")
	var timestamp string
	var signatures []string

	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		key, value := kv[0], kv[1]
		if key == "t" {
			timestamp = value
		} else if strings.HasPrefix(key, "v1") {
			signatures = append(signatures, value)
		}
	}

	if timestamp == "" || len(signatures) == 0 {
		return fmt.Errorf("invalid signature format")
	}

	// Create signed payload: timestamp + "." + body
	signedPayload := timestamp + "." + string(body)

	// Compute expected signature
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	mac.Write([]byte(signedPayload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	// Compare with provided signatures (constant-time)
	for _, sig := range signatures {
		if hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return nil // Valid signature found
		}
	}

	return fmt.Errorf("signature verification failed")
}
