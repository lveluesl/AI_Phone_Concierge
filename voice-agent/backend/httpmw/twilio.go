package httpmw

import (
    "crypto/hmac"
    "crypto/sha1"
    "encoding/base64"
    "io"
    "net/http"
    "sort"
    "strings"
	"sf1/voice-agent/backend/config"
)

// VerifyTwilioSignature validates X-Twilio-Signature for x-www-form-urlencoded POST per Twilio docs.
// See: https://www.twilio.com/docs/usage/security#validating-requests
func VerifyTwilioSignature(r *http.Request, bodyParams map[string]string) bool {
    authToken, _ := config.GetTwilioAuthToken()
    if authToken == "" {
        return false
    }
    sig := r.Header.Get("X-Twilio-Signature")
    if sig == "" {
        return false
    }
    scheme := "http"
    if r.TLS != nil || strings.HasPrefix(strings.ToLower(r.Header.Get("X-Forwarded-Proto")), "https") {
        scheme = "https"
    }
    host := r.Host
    // For voice callbacks over HTTPS, Twilio drops the port when computing the signature.
    if scheme == "https" {
        if idx := strings.Index(host, ":"); idx >= 0 {
            host = host[:idx]
        }
    }
    url := scheme + "://" + host + r.URL.RequestURI()

    // Sort body params by key (case-sensitive) and append key+value to URL
    keys := make([]string, 0, len(bodyParams))
    for k := range bodyParams { keys = append(keys, k) }
    sort.Strings(keys)
    base := url
    for _, k := range keys {
        base += k + bodyParams[k]
    }
    mac := hmac.New(sha1.New, []byte(authToken))
    _, _ = io.WriteString(mac, base)
    expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
    // Constant-time compare
    if len(expected) != len(sig) { return false }
    var v byte
    for i := 0; i < len(expected); i++ { v |= expected[i] ^ sig[i] }
    return v == 0
}
