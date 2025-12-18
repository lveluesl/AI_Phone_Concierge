package httpmw

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
)

func TestVerifyTwilioSignature(t *testing.T) {
	// Save original env var
	origToken := os.Getenv("TWILIO_AUTH_TOKEN")
	defer func() {
		if origToken != "" {
			os.Setenv("TWILIO_AUTH_TOKEN", origToken)
		} else {
			os.Unsetenv("TWILIO_AUTH_TOKEN")
		}
	}()

	authToken := "test-auth-token"
	os.Setenv("TWILIO_AUTH_TOKEN", authToken)

	t.Run("returns false when auth token not set", func(t *testing.T) {
		os.Unsetenv("TWILIO_AUTH_TOKEN")
		req := httptest.NewRequest("POST", "/webhook", nil)
		bodyParams := map[string]string{"CallSid": "test-sid"}

		result := VerifyTwilioSignature(req, bodyParams)
		if result {
			t.Error("VerifyTwilioSignature() = true, want false")
		}

		os.Setenv("TWILIO_AUTH_TOKEN", authToken)
	})

	t.Run("returns false when signature header missing", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", nil)
		bodyParams := map[string]string{"CallSid": "test-sid"}

		result := VerifyTwilioSignature(req, bodyParams)
		if result {
			t.Error("VerifyTwilioSignature() = true, want false")
		}
	})

	t.Run("returns false when signature is invalid", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/webhook", nil)
		req.Header.Set("X-Twilio-Signature", "invalid-signature")
		bodyParams := map[string]string{"CallSid": "test-sid"}

		result := VerifyTwilioSignature(req, bodyParams)
		if result {
			t.Error("VerifyTwilioSignature() = true, want false")
		}
	})

	t.Run("validates correct signature for HTTP", func(t *testing.T) {
		req := httptest.NewRequest("POST", "http://example.com/webhook?param=value", nil)
		bodyParams := map[string]string{
			"CallSid": "test-sid",
			"From":    "+1234567890",
		}

		// Generate expected signature
		scheme := "http"
		host := "example.com"
		url := scheme + "://" + host + req.URL.RequestURI()

		// Sort body params
		keys := make([]string, 0, len(bodyParams))
		for k := range bodyParams {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		base := url
		for _, k := range keys {
			base += k + bodyParams[k]
		}

		mac := hmac.New(sha1.New, []byte(authToken))
		mac.Write([]byte(base))
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("X-Twilio-Signature", expectedSig)

		result := VerifyTwilioSignature(req, bodyParams)
		if !result {
			t.Error("VerifyTwilioSignature() = false, want true")
		}
	})

	t.Run("handles HTTPS scheme", func(t *testing.T) {
		req := httptest.NewRequest("POST", "https://example.com/webhook", nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		bodyParams := map[string]string{"CallSid": "test-sid"}

		// Generate expected signature
		scheme := "https"
		host := "example.com" // Port should be dropped for HTTPS
		url := scheme + "://" + host + req.URL.RequestURI()

		keys := make([]string, 0, len(bodyParams))
		for k := range bodyParams {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		base := url
		for _, k := range keys {
			base += k + bodyParams[k]
		}

		mac := hmac.New(sha1.New, []byte(authToken))
		mac.Write([]byte(base))
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("X-Twilio-Signature", expectedSig)

		result := VerifyTwilioSignature(req, bodyParams)
		if !result {
			t.Error("VerifyTwilioSignature() = false, want true")
		}
	})

	t.Run("drops port from host for HTTPS", func(t *testing.T) {
		req := httptest.NewRequest("POST", "https://example.com:443/webhook", nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		bodyParams := map[string]string{"CallSid": "test-sid"}

		// Generate expected signature (port should be dropped)
		scheme := "https"
		host := "example.com"
		url := scheme + "://" + host + "/webhook"

		keys := make([]string, 0, len(bodyParams))
		for k := range bodyParams {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		base := url
		for _, k := range keys {
			base += k + bodyParams[k]
		}

		mac := hmac.New(sha1.New, []byte(authToken))
		mac.Write([]byte(base))
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("X-Twilio-Signature", expectedSig)

		result := VerifyTwilioSignature(req, bodyParams)
		if !result {
			t.Error("VerifyTwilioSignature() = false, want true")
		}
	})

	t.Run("handles empty body params", func(t *testing.T) {
		req := httptest.NewRequest("POST", "http://example.com/webhook", nil)
		bodyParams := map[string]string{}

		// Generate expected signature
		scheme := "http"
		host := "example.com"
		url := scheme + "://" + host + req.URL.RequestURI()

		mac := hmac.New(sha1.New, []byte(authToken))
		mac.Write([]byte(url))
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("X-Twilio-Signature", expectedSig)

		result := VerifyTwilioSignature(req, bodyParams)
		if !result {
			t.Error("VerifyTwilioSignature() = false, want true")
		}
	})

	t.Run("uses constant-time comparison", func(t *testing.T) {
		req := httptest.NewRequest("POST", "http://example.com/webhook", nil)
		bodyParams := map[string]string{"CallSid": "test-sid"}

		// Create signature with wrong length
		req.Header.Set("X-Twilio-Signature", "short")

		result := VerifyTwilioSignature(req, bodyParams)
		if result {
			t.Error("VerifyTwilioSignature() = true, want false")
		}
	})
}

func TestVerifyTwilioSignatureWithHTTPTest(t *testing.T) {
	origToken := os.Getenv("TWILIO_AUTH_TOKEN")
	defer func() {
		if origToken != "" {
			os.Setenv("TWILIO_AUTH_TOKEN", origToken)
		} else {
			os.Unsetenv("TWILIO_AUTH_TOKEN")
		}
	}()

	authToken := "test-token"
	os.Setenv("TWILIO_AUTH_TOKEN", authToken)

	t.Run("works with httptest server", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			bodyParams := map[string]string{"CallSid": "test-sid"}
			if VerifyTwilioSignature(r, bodyParams) {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusUnauthorized)
			}
		})

		req := httptest.NewRequest("POST", "http://example.com/webhook", nil)
		bodyParams := map[string]string{"CallSid": "test-sid"}

		// Generate correct signature
		scheme := "http"
		host := "example.com"
		url := scheme + "://" + host + req.URL.RequestURI()

		keys := make([]string, 0, len(bodyParams))
		for k := range bodyParams {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		base := url
		for _, k := range keys {
			base += k + bodyParams[k]
		}

		mac := hmac.New(sha1.New, []byte(authToken))
		mac.Write([]byte(base))
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("X-Twilio-Signature", expectedSig)

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("handler returned status %d, want %d", rr.Code, http.StatusOK)
		}
	})
}
